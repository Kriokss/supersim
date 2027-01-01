package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Wails has its own single-instance lock, but on Linux it starts the app
// before it looks for another one. A second SuperSIM would already have
// replaced the log and looked for phones. So SuperSIM keeps a lock file of
// its own, taken before anything else, and a socket to talk to its owner.
// The system drops the lock with the process, however it ends.
const exeWord = "supersim" // in the file name of every SuperSIM program

var (
	instanceLock *os.File // kept open: closing it gives the lock away
	quittingNow  atomic.Bool
	answerWithin = 8 * time.Second // a SuperSIM that takes longer is frozen
)

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return d
	}
	d := filepath.Join(os.TempDir(), fmt.Sprintf("supersim-%d", os.Getuid()))
	os.Mkdir(d, 0o700)
	return d
}

func lockPath() string { return filepath.Join(runtimeDir(), instanceID+".lock") }
func sockPath() string { return filepath.Join(runtimeDir(), instanceID+".sock") }

func markQuitting() { quittingNow.Store(true) }

// waitForQuitting makes this the only SuperSIM. One that is quitting gets
// max to end; one that runs shows its window, and this one ends.
func waitForQuitting(max time.Duration) {
	if becomeInstance(max) {
		return
	}
	os.Exit(0)
}

// becomeInstance reports false when another SuperSIM runs and has shown its
// window.
func becomeInstance(max time.Duration) bool {
	f, err := os.OpenFile(lockPath(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return true // no lock possible: better two than none
	}
	for end := time.Now().Add(max); ; time.Sleep(200 * time.Millisecond) {
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			f.Truncate(0)
			f.WriteAt([]byte(strconv.Itoa(os.Getpid())), 0)
			instanceLock = f
			return true
		}
		answer, err := askInstance()
		if err == nil && answer == "ok" {
			f.Close()
			return false
		}
		if errors.Is(err, os.ErrDeadlineExceeded) || time.Now().After(end) {
			endInstance(f)
			end = time.Now().Add(5 * time.Second)
		}
	}
}

// askInstance asks the running SuperSIM to show its window. The answer is
// "ok" or "quitting". No answer in time means that it is frozen.
func askInstance() (string, error) {
	c, err := net.DialTimeout("unix", sockPath(), answerWithin)
	if err != nil {
		return "", err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(answerWithin))
	io.WriteString(c, "show\n")
	line, err := bufio.NewReader(c).ReadString('\n')
	return strings.TrimSpace(line), err
}

// endInstance ends the SuperSIM that holds the lock but does not answer.
func endInstance(f *os.File) {
	b := make([]byte, 16)
	n, _ := f.ReadAt(b, 0)
	pid, err := strconv.Atoi(strings.TrimSpace(string(b[:n])))
	if err != nil || pid <= 1 || pid == os.Getpid() {
		return
	}
	// The number is from our own file, but look at the program too.
	exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil || !strings.Contains(strings.ToLower(filepath.Base(exe)), exeWord) {
		return
	}
	syscall.Kill(pid, syscall.SIGKILL)
}

func endFrozen() {} // waitForQuitting does it

// serveInstance answers later SuperSIMs.
func serveInstance(a *App) {
	if instanceLock == nil {
		return
	}
	os.Remove(sockPath()) // the lock is ours, so it is a leftover
	ln, err := net.Listen("unix", sockPath())
	if err != nil {
		return
	}
	go serveShow(ln, func() {
		// Goes through the window's own loop: no answer when that is stuck.
		runtime.ScreenGetAll(a.ctx)
		a.Show()
	})
}

func serveShow(ln net.Listener, show func()) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			c.SetDeadline(time.Now().Add(10 * time.Second))
			if line, _ := bufio.NewReader(c).ReadString('\n'); strings.TrimSpace(line) != "show" {
				return
			}
			if quittingNow.Load() {
				io.WriteString(c, "quitting\n")
				return
			}
			show()
			io.WriteString(c, "ok\n")
		}()
	}
}

// waitForExit waits until the process pid is gone, at most max.
func waitForExit(pid string, max time.Duration) {
	id, err := strconv.Atoi(pid)
	if err != nil || id <= 1 {
		return
	}
	for end := time.Now().Add(max); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if syscall.Kill(id, 0) != nil || zombie(id) {
			return
		}
	}
}

// zombie: ended, but its parent has not noticed yet.
func zombie(pid int) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return true
	}
	_, rest, _ := strings.Cut(string(b), ") ")
	return strings.HasPrefix(rest, "Z")
}

func killSelf() { os.Exit(0) }

// desktopVars is what a program needs to open a window.
var desktopVars = []string{"WAYLAND_DISPLAY", "DISPLAY", "SWAYSOCK", "XDG_CURRENT_DESKTOP", "XAUTHORITY"}

// waitDesktop is for a start by systemd at sign-in, which comes before the
// desktop is up: it waits for the desktop and takes over its variables.
func waitDesktop(max time.Duration) {
	for end := time.Now().Add(max); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		out, _ := exec.Command("systemctl", "--user", "show-environment").Output()
		env := parseEnv(string(out))
		if env["WAYLAND_DISPLAY"] == "" {
			env["WAYLAND_DISPLAY"] = os.Getenv("WAYLAND_DISPLAY")
		}
		if !waylandUp(env["WAYLAND_DISPLAY"]) {
			continue
		}
		for _, k := range desktopVars {
			if env[k] != "" {
				os.Setenv(k, env[k])
			}
		}
		os.Setenv("XDG_SESSION_TYPE", "wayland") // else Wails asks for X11
		return
	}
}

func parseEnv(s string) map[string]string {
	m := map[string]string{}
	for _, ln := range strings.Split(s, "\n") {
		if k, v, ok := strings.Cut(ln, "="); ok {
			m[k] = v
		}
	}
	return m
}

// waylandUp checks the display itself: the variable can be left over from
// an earlier session.
func waylandUp(display string) bool {
	if display == "" {
		return false
	}
	if !filepath.IsAbs(display) {
		display = filepath.Join(runtimeDir(), display)
	}
	c, err := net.Dial("unix", display)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// hideToMinimise: Sway has no minimised windows and ignores the request, so
// there the minimise button sends the window to the tray.
func hideToMinimise() bool { return os.Getenv("SWAYSOCK") != "" && trayVisible() }
