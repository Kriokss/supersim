package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.5.0", "1.4.2", true}, {"v1.10.0", "1.9.9", true}, {"2.0.0", "1.99.99", true},
		{"1.4.2", "1.4.2", false}, {"1.4.0", "1.4.2", false}, {"", "1.4.2", false}, {"junk", "1.4.2", false},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func setup(t *testing.T, h http.Handler) *httptest.Server {
	s := httptest.NewServer(h)
	a, b, c, d := apiURL, siteURL, stallAfter, retryAfter
	apiURL, siteURL, stallAfter, retryAfter = s.URL+"/api", s.URL+"/releases", 300*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() { s.Close(); apiURL, siteURL, stallAfter, retryAfter = a, b, c, d })
	return s
}

func TestLatestFromAPI(t *testing.T) {
	x := strings.Repeat("ab", 32)
	setup(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v1.6.0","assets":[
		 {"name":"SuperSIM-1.6.0.apk","browser_download_url":"apk","digest":"sha256:%[1]s"},
		 {"name":"SuperSIM-1.6.0.exe","browser_download_url":"exe","digest":"sha256:%[1]s"}]}`, x)
	}))
	r, err := Latest(context.Background())
	if err != nil || r.Version != "1.6.0" || r.URL != "exe" || r.SHA256 != x {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestLatestWhenAPIRefuses(t *testing.T) {
	x := strings.Repeat("cd", 32)
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) })
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v1.7.0", 302)
	})
	mux.HandleFunc("/releases/download/v1.7.0/SHA256SUMS.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  SuperSIM-1.7.0.apk\n%s  SuperSIM-1.7.0.exe\n", strings.Repeat("00", 32), x)
	})
	s := setup(t, mux)
	r, err := Latest(context.Background())
	if err != nil || r.Version != "1.7.0" || r.SHA256 != x || r.URL != s.URL+"/releases/download/v1.7.0/SuperSIM-1.7.0.exe" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestOffline(t *testing.T) {
	setup(t, http.NotFoundHandler()).Close()
	if _, err := Latest(context.Background()); !errors.Is(err, ErrOffline) {
		t.Fatal(err)
	}
}

// Every connection breaks after a while; one of them just goes silent.
func TestDownloadGoesOn(t *testing.T) {
	data := bytes.Repeat([]byte("supersim"), 200<<10)
	var n atomic.Int32
	s := setup(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var from int
		fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &from)
		rest := data[from:]
		w.Header().Set("Content-Length", fmt.Sprint(len(rest)))
		if from > 0 {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(data)-1, len(data)))
			w.WriteHeader(206)
		}
		c := n.Add(1)
		if c < 4 {
			w.Write(rest[:len(rest)/4])
			w.(http.Flusher).Flush()
			if c == 2 {
				<-r.Context().Done() // silent
			}
			panic(http.ErrAbortHandler)
		}
		w.Write(rest)
	}))
	file := filepath.Join(t.TempDir(), "x.new")
	var last int64
	err := Download(context.Background(), Release{URL: s.URL, SHA256: sum(data)}, file, func(d, _ int64) { last = d })
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(file); !bytes.Equal(got, data) || last != int64(len(data)) || n.Load() != 4 {
		t.Errorf("wrong file, progress %d, connections %d", last, n.Load())
	}
}

func TestDamagedDownloadIsRefused(t *testing.T) {
	s := setup(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("not it")) }))
	err := Download(context.Background(), Release{URL: s.URL, SHA256: sum([]byte("it"))}, filepath.Join(t.TempDir(), "x"), nil)
	if !errors.Is(err, ErrChecksum) {
		t.Fatal(err)
	}
	if err := Download(context.Background(), Release{URL: s.URL}, "", nil); !errors.Is(err, ErrNoFile) {
		t.Fatal("a file without a checksum was accepted")
	}
}

func TestSwapPutsOldBack(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "app.exe")
	os.WriteFile(exe, []byte("old"), 0o755)
	os.WriteFile(NewFile(exe), []byte("not a program"), 0o755)
	if err := Swap(exe); !errors.Is(err, ErrStart) {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "old" {
		t.Errorf("exe is %q", b)
	}
}
