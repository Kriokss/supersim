// Package update finds a newer SuperSIM on GitHub, downloads it, checks it
// against the checksum of the release, and puts it in place of the running exe.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Where releases live. Only tests change these (with -ldflags -X).
var (
	apiURL  = "https://api.github.com/repos/Kriokss/supersim/releases/latest"
	siteURL = "https://github.com/Kriokss/supersim/releases"
)

// sumsName is a release file with "<sha256>  <file>" lines. It is used when
// GitHub's API refuses to answer: it allows 60 questions an hour per IP
// address, and on mobile data many people share one.
const sumsName = "SHA256SUMS.txt"

const maxSize = 300 << 20

var (
	ErrOffline  = errors.New("no answer from GitHub")
	ErrNoFile   = errors.New("the release has no file for this system")
	ErrChecksum = errors.New("the download is damaged")
	ErrWrite    = errors.New("the program file cannot be replaced")
	ErrStart    = errors.New("the new version did not start")
)

// Release is the newest published version.
type Release struct {
	Version string
	URL     string // of the file for this system; empty when there is none
	SHA256  string
}

var exeName = regexp.MustCompile(`(?i)^SuperSIM[\w.\-]*\.exe$`)

// fileName matches the release file this system needs.
var fileName = exeName

// Newer reports whether version a comes after b ("1.10.0" after "1.9.2").
func Newer(a, b string) bool {
	x, y := parts(a), parts(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func parts(v string) (p [3]int) {
	v, _, _ = strings.Cut(strings.TrimPrefix(strings.TrimSpace(v), "v"), "-")
	for i, s := range strings.SplitN(v, ".", 3) {
		p[i], _ = strconv.Atoi(s)
	}
	return p
}

func get(ctx context.Context, c *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SuperSIM")
	return c.Do(req)
}

// Latest asks GitHub for the newest release.
func Latest(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	r, err := fromAPI(ctx)
	if err == nil {
		return r, nil
	}
	if r, err2 := fromSite(ctx); err2 == nil {
		return r, nil
	}
	return Release{}, fmt.Errorf("%w: %v", ErrOffline, err)
}

func fromAPI(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	resp, err := get(ctx, http.DefaultClient, apiURL)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("http %d", resp.StatusCode)
	}
	var j struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&j); err != nil {
		return Release{}, err
	}
	if j.Tag == "" {
		return Release{}, errors.New("no release")
	}
	r := Release{Version: strings.TrimPrefix(j.Tag, "v")}
	for _, a := range j.Assets {
		sum, ok := strings.CutPrefix(a.Digest, "sha256:")
		if ok && len(sum) == 64 && fileName.MatchString(a.Name) {
			r.URL, r.SHA256 = a.URL, strings.ToLower(sum)
			break
		}
	}
	return r, nil
}

// fromSite reads the version from where ".../releases/latest" leads to, and
// the checksum from the release's sums file.
func fromSite(ctx context.Context) (Release, error) {
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := get(ctx, noFollow, siteURL+"/latest")
	if err != nil {
		return Release{}, err
	}
	resp.Body.Close()
	tag := path.Base(resp.Header.Get("Location"))
	if !strings.HasPrefix(tag, "v") {
		return Release{}, errors.New("no release")
	}
	r := Release{Version: strings.TrimPrefix(tag, "v")}
	base := siteURL + "/download/" + tag + "/"
	resp, err = get(ctx, http.DefaultClient, base+sumsName)
	if err != nil {
		return r, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return r, nil
	}
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 64<<10))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && len(f[0]) == 64 && fileName.MatchString(f[1]) {
			r.URL, r.SHA256 = base+f[1], strings.ToLower(f[0])
			break
		}
	}
	return r, nil
}

// Timing of downloads, shorter in tests.
var (
	stallAfter = 25 * time.Second // no data for this long: start a new connection
	retryAfter = 2 * time.Second
	tries      = 12 // connections in a row that bring nothing
)

// Download saves the exe of r as file and checks it. A connection that
// breaks is opened again and goes on where it stopped.
func Download(ctx context.Context, r Release, file string, progress func(done, total int64)) error {
	if r.URL == "" || len(r.SHA256) != 64 {
		return ErrNoFile
	}
	f, err := os.Create(file)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrWrite, err)
	}
	defer f.Close()
	var done int64
	for left := tries; ; {
		before := done
		finished, err := fetch(ctx, r.URL, f, &done, progress)
		if finished {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrWrite) {
			return err
		}
		if done > before {
			left = tries
		} else if left--; left <= 0 {
			return fmt.Errorf("%w: %v", ErrOffline, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryAfter):
		}
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("%w: %v", ErrWrite, err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != r.SHA256 {
		return ErrChecksum
	}
	return nil
}

func fetch(ctx context.Context, url string, f *os.File, done *int64, progress func(done, total int64)) (bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stall := time.AfterFunc(stallAfter, cancel)
	defer stall.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", "SuperSIM")
	if *done > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", *done))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusPartialContent && *done > 0 &&
		strings.HasPrefix(resp.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", *done)):
	case resp.StatusCode == http.StatusOK:
		*done = 0 // from the start
	default:
		*done = 0
		return false, fmt.Errorf("http %d", resp.StatusCode)
	}
	if err := f.Truncate(*done); err != nil {
		return false, fmt.Errorf("%w: %v", ErrWrite, err)
	}
	if _, err := f.Seek(*done, io.SeekStart); err != nil {
		return false, fmt.Errorf("%w: %v", ErrWrite, err)
	}
	total := int64(-1)
	if resp.ContentLength >= 0 {
		total = *done + resp.ContentLength
	}
	if total > maxSize {
		return false, errors.New("too big")
	}
	buf := make([]byte, 128<<10)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			stall.Reset(stallAfter)
			if _, werr := f.Write(buf[:n]); werr != nil {
				return false, fmt.Errorf("%w: %v", ErrWrite, werr)
			}
			if *done += int64(n); *done > maxSize {
				return false, errors.New("too big")
			}
			if progress != nil {
				progress(*done, total)
			}
		}
		if err == io.EOF {
			return total < 0 || *done == total, io.ErrUnexpectedEOF
		}
		if err != nil {
			return false, err
		}
	}
}

// NewFile and oldFile sit next to the exe, so that putting one in place is a
// rename on the same disk.
func NewFile(exe string) string { return exe + ".new" }
func oldFile(exe string) string { return exe + ".old" }

// Swap puts the downloaded file in place of the running exe and starts it.
// When the new one ends at once, the old one is put back.
func Swap(exe string, args ...string) error {
	os.Remove(oldFile(exe))
	if err := rename(exe, oldFile(exe)); err != nil {
		return fmt.Errorf("%w: %v", ErrWrite, err)
	}
	back := func() {
		os.Remove(exe)
		rename(oldFile(exe), exe)
	}
	if err := rename(NewFile(exe), exe); err != nil {
		back()
		return fmt.Errorf("%w: %v", ErrWrite, err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		back()
		return fmt.Errorf("%w: %v", ErrStart, err)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		back()
		return fmt.Errorf("%w: %v", ErrStart, err)
	case <-time.After(startCheck):
		return nil // it waits for us to end
	}
}

var startCheck = 2 * time.Second

// rename tries for a few seconds: a virus scanner may hold a new file.
func rename(from, to string) (err error) {
	for i := 0; i < 20; i++ {
		if err = os.Rename(from, to); err == nil || errors.Is(err, os.ErrNotExist) {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

// CleanUp removes what an update left next to exe.
func CleanUp(exe string) {
	for i := 0; i < 20; i++ {
		a, b := os.Remove(oldFile(exe)), os.Remove(NewFile(exe))
		if (a == nil || errors.Is(a, os.ErrNotExist)) && (b == nil || errors.Is(b, os.ErrNotExist)) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}
