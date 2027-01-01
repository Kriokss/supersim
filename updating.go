package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"supersim/internal/engine"
	"supersim/internal/update"
)

// Arguments an updated SuperSIM is started with.
const (
	argAfterUpdate = "--after-update=" // + process ID of the old one
	argReconnect   = "--reconnect"     // the tunnel was up before the update
)

// UpdateInfo tells the UI about the newest release.
type UpdateInfo struct {
	Version string `json:"version"`
	Newer   bool   `json:"newer"`
	Auto    bool   `json:"auto"`  // SuperSIM can install it by itself
	Error   string `json:"error"` // i18n key
}

// CheckUpdate asks GitHub for the newest release.
func (a *App) CheckUpdate() UpdateInfo {
	if exe, err := programFile(); err == nil {
		a.packaged.Store(update.SetProgram(exe))
	}
	r, err := update.Latest(context.Background())
	if err != nil {
		a.eng.Logf("update check: %v", err)
		return UpdateInfo{Error: "upErrOffline"}
	}
	a.mu.Lock()
	a.release = r
	a.mu.Unlock()
	i := UpdateInfo{Version: r.Version, Newer: update.Newer(r.Version, version),
		Auto: goruntime.GOOS != "darwin" && r.URL != ""}
	a.eng.Logf("update check: newest is %s, this is %s", r.Version, version)
	return i
}

// InstallUpdate downloads the release CheckUpdate found, puts it in place of
// this exe and restarts. It returns an i18n key when that did not work;
// this SuperSIM then simply goes on.
func (a *App) InstallUpdate() string {
	if !a.updating.CompareAndSwap(false, true) {
		return ""
	}
	defer a.updating.Store(false)
	a.mu.Lock()
	r := a.release
	a.mu.Unlock()
	if !update.Newer(r.Version, version) || goruntime.GOOS == "darwin" {
		return "upErrFile"
	}
	if err := a.installUpdate(r); err != nil {
		a.eng.Logf("update: %v", err)
		switch {
		case errors.Is(err, update.ErrChecksum):
			return "upErrDamaged"
		case errors.Is(err, update.ErrWrite):
			return "upErrWrite"
		case errors.Is(err, update.ErrStart):
			return "upErrStart"
		case errors.Is(err, update.ErrNoFile):
			return "upErrFile"
		}
		return "upErrOffline"
	}
	return ""
}

func (a *App) installUpdate(r update.Release) error {
	exe, err := programFile()
	if err != nil {
		return err
	}
	packaged, file := a.packaged.Load(), update.NewFile(exe)
	if packaged {
		file = update.PackageFile(engine.DataDir(), r)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
	}
	a.eng.Logf("update: downloading %s", r.Version)
	var last time.Time
	err = update.Download(a.ctx, r, file, func(done, total int64) {
		if done != total && time.Since(last) < 150*time.Millisecond {
			return
		}
		last = time.Now()
		runtime.EventsEmit(a.ctx, "update", map[string]int64{"done": done, "total": total})
	})
	if err != nil {
		os.Remove(file)
		return err
	}
	a.eng.Logf("update: checksum is right, restarting as %s", r.Version)
	runtime.EventsEmit(a.ctx, "update", map[string]int64{"done": -1})
	args := []string{argAfterUpdate + strconv.Itoa(os.Getpid())}
	if a.eng.Status().State == engine.Connected {
		args = append(args, argReconnect)
	}
	if packaged {
		if err := update.InstallPackage(file); err != nil {
			return err
		}
		err = update.Start(exe, args...)
	} else {
		err = update.Swap(exe, args...)
	}
	if err != nil {
		return err
	}
	a.Quit()
	return nil
}

// programFile is this program on disk, links followed.
func programFile() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return exe, nil
}

// cleanUpdate removes the old exe once this one runs well.
func cleanUpdate() {
	if exe, err := programFile(); err == nil {
		update.CleanUp(exe)
	}
}
