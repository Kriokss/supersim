package update

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// On Linux SuperSIM is either a package, which only pacman may change, or a
// single program file somewhere, which is replaced like the exe on Windows.
var (
	packageName = regexp.MustCompile(`^supersim-\d[\w.]*-\d+-x86_64\.pkg\.tar\.zst$`)
	programName = regexp.MustCompile(`^SuperSIM-\d[\w.\-]*-linux-amd64$`)
)

// SetProgram tells the package which program is running, before Latest.
// It reports whether pacman installed it.
func SetProgram(exe string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if exec.CommandContext(ctx, "pacman", "-Qqo", "--", exe).Run() == nil {
		fileName = packageName
		return true
	}
	fileName = programName
	return false
}

// PackageFile is where the package of r is downloaded to, below dir.
func PackageFile(dir string, r Release) string {
	return filepath.Join(dir, "update", filepath.Base(r.URL))
}

// InstallPackage lets pacman install file. It asks for the password.
func InstallPackage(file string) error {
	out, err := exec.Command("pkexec", "pacman", "-U", "--noconfirm", "--", file).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: pacman: %v %s", ErrWrite, err, strings.TrimSpace(string(out)))
	}
	os.RemoveAll(filepath.Dir(file))
	return nil
}

// Start starts the installed new version, which waits for this one to end.
func Start(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%w: %v", ErrStart, err)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		return fmt.Errorf("%w: %v", ErrStart, err)
	case <-time.After(startCheck):
		return nil
	}
}
