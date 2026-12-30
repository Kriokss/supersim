package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"supersim/assets"
)

// DataDir is the per-user cache folder: %LOCALAPPDATA%\SuperSIM on Windows,
// ~/.cache/SuperSIM on Linux, ~/Library/Caches/SuperSIM on macOS.
func DataDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "SuperSIM")
}

// unpack writes the embedded helper files to disk, skipping unchanged ones.
func unpack() (string, error) {
	dir := filepath.Join(DataDir(), "runtime")
	err := fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		want, err := assets.FS.ReadFile(p)
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, filepath.FromSlash(p))
		if have, err := os.ReadFile(dst); err == nil && sha256.Sum256(have) == sha256.Sum256(want) {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, want, 0o755)
	})
	return dir, err
}

// adb runs one adb command on the current phone.
func (e *Engine) adb(timeout time.Duration, args ...string) (string, error) {
	e.mu.Lock()
	serial := e.serial
	e.mu.Unlock()
	return e.runAdb(serial, timeout, args...)
}

// runAdb runs adb and returns its trimmed output. Empty serial = no -s.
func (e *Engine) runAdb(serial string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if serial != "" {
		args = append([]string{"-s", serial}, args...)
	}
	var out bytes.Buffer
	cmd := hidden(exec.CommandContext(ctx, e.adbPath, args...))
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.WaitDelay = 2 * time.Second // the adb server it may start keeps the pipe open
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}
