package main

import (
	"net"
	"os"
	"os/exec"
	"strconv"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// holder plays another SuperSIM that owns the lock.
func holder(t *testing.T) *os.File {
	t.Helper()
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	f, err := os.OpenFile(lockPath(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close(); quittingNow.Store(false) })
	return f
}

func TestSecondInstanceShowsTheFirst(t *testing.T) {
	holder(t)
	ln, err := net.Listen("unix", sockPath())
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var shown atomic.Int32
	go serveShow(ln, func() { shown.Add(1) })
	if becomeInstance(time.Second) {
		t.Fatal("two instances")
	}
	if shown.Load() != 1 {
		t.Errorf("window shown %d times", shown.Load())
	}
}

func TestWaitsForAQuittingInstance(t *testing.T) {
	f := holder(t)
	ln, _ := net.Listen("unix", sockPath())
	defer ln.Close()
	go serveShow(ln, func() { t.Error("showed a window that is going away") })
	markQuitting()
	time.AfterFunc(700*time.Millisecond, func() { f.Close() })
	t0 := time.Now()
	if !becomeInstance(5 * time.Second) {
		t.Fatal("gave up although the other one was quitting")
	}
	if d := time.Since(t0); d < 600*time.Millisecond || d > 3*time.Second {
		t.Errorf("waited %v", d)
	}
	instanceLock.Close()
}

// A frozen owner is ended only when it really is a SuperSIM.
func TestEndInstanceChecksTheProgram(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	f, _ := os.Create(t.TempDir() + "/lock")
	defer f.Close()
	f.WriteString(strconv.Itoa(cmd.Process.Pid))
	endInstance(f)
	time.Sleep(100 * time.Millisecond)
	if zombie(cmd.Process.Pid) {
		t.Error("ended a program that is not SuperSIM")
	}
}

func TestWaitForExit(t *testing.T) {
	cmd := exec.Command("sleep", "0.3")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	defer cmd.Wait()
	t0 := time.Now()
	waitForExit(strconv.Itoa(cmd.Process.Pid), 5*time.Second)
	if d := time.Since(t0); d < 200*time.Millisecond || d > 2*time.Second {
		t.Errorf("waited %v", d)
	}
}
