//go:build !windows

package engine

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"
)

// startTun creates the SuperSIM card. Creating a network card needs root, so
// the same binary is started again as a small privileged helper
// (--tun-helper). The window and adb stay unprivileged. Even when we are root
// the card lives in the helper: the system removes it for certain when that
// process ends.
func startTun(socksPort int, blockQUIC bool, exclude ...string) (io.Closer, error) {
	return startHelper(socksPort, blockQUIC, offLink(exclude))
}

// offLink returns the addresses that are in none of this PC's own networks.
// On Linux only those need an exclusion: own networks stay outside the card
// anyway, except for DNS. An exclusion splits the card's default route into
// many smaller ones, and those would take the own networks (printers,
// devices on the hotspot) into the tunnel too.
func offLink(ips []string) (off []string) {
	if goruntime.GOOS != "linux" {
		return ips
	}
	addrs, _ := net.InterfaceAddrs()
	for _, s := range ips {
		own, ip := false, net.ParseIP(s)
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.Contains(ip) {
				own = true
			}
		}
		if !own {
			off = append(off, s)
		}
	}
	return off
}

type helper struct {
	conn net.Conn
	cmd  *exec.Cmd
	done chan struct{}
}

// Close drops the control link; the helper removes the card and exits.
func (h *helper) Close() error {
	h.conn.Close()
	select {
	case <-h.done:
	case <-time.After(10 * time.Second):
	}
	return nil
}

func startHelper(socksPort int, blockQUIC bool, exclude []string) (io.Closer, error) {
	args := []string{"--socks", strconv.Itoa(socksPort)}
	if blockQUIC {
		args = append(args, "--block-quic")
	}
	if len(exclude) > 0 {
		args = append(args, "--exclude", strings.Join(exclude, ","))
	}
	return callHelper(args...)
}

// callHelper starts the helper and waits until it is ready. What the helper
// made lives until Close.
func callHelper(extra ...string) (io.Closer, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer ln.Close()

	tok := make([]byte, 16)
	rand.Read(tok)
	token := hex.EncodeToString(tok)
	args := append([]string{"--tun-helper", "--ctl", ln.Addr().String(), "--token", token}, extra...)

	cmd, err := elevate(exe, args)
	if err != nil {
		return nil, err
	}
	if f, err := os.OpenFile(boxLogFile(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		cmd.Stderr = f // what sing-box logs
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return nil, fail("errAuth", err)
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()

	// Wait for the helper to call back. The user may take a while to type
	// the password, so be patient; give up if the helper exits first.
	type accepted struct {
		c   net.Conn
		r   *bufio.Reader
		err error
	}
	acc := make(chan accepted, 1)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				acc <- accepted{err: err}
				return
			}
			c.SetReadDeadline(time.Now().Add(5 * time.Second))
			r := bufio.NewReader(c)
			line, _ := r.ReadString('\n')
			if strings.TrimSpace(line) == token {
				acc <- accepted{c: c, r: r}
				return
			}
			c.Close()
		}
	}()

	var conn net.Conn
	var rd *bufio.Reader
	select {
	case a := <-acc:
		if a.err != nil {
			return nil, a.err
		}
		conn, rd = a.c, a.r
	case <-done:
		return nil, fail("errAuth", errors.New("password prompt was cancelled"))
	case <-time.After(3 * time.Minute):
		cmd.Process.Kill()
		return nil, fail("errAuth", errors.New("no answer from the password prompt"))
	}

	// First answer: "ready" or "error: ...".
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	line, err := rd.ReadString('\n')
	conn.SetReadDeadline(time.Time{})
	line = strings.TrimSpace(line)
	if err != nil || line != "ready" {
		conn.Close()
		if msg, ok := strings.CutPrefix(line, "error: "); ok {
			return nil, errors.New(msg)
		}
		return nil, fmt.Errorf("helper: %v %s", err, line)
	}
	return &helper{conn: conn, cmd: cmd, done: done}, nil
}

// elevate builds the command that runs exe as root with a password prompt.
func elevate(exe string, args []string) (*exec.Cmd, error) {
	if os.Geteuid() == 0 {
		return exec.Command(exe, args...), nil
	}
	if goruntime.GOOS == "darwin" {
		q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
		parts := []string{q(exe)}
		for _, a := range args {
			parts = append(parts, q(a))
		}
		script := fmt.Sprintf(`do shell script %q with administrator privileges`,
			strings.Join(parts, " ")+" >/dev/null 2>&1")
		return exec.Command("osascript", "-e", script), nil
	}
	pk, err := exec.LookPath("pkexec")
	if err != nil {
		return nil, fail("errNoPkexec", err)
	}
	return exec.Command(pk, append([]string{exe}, args...)...), nil
}
