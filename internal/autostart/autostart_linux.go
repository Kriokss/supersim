package autostart

// Linux: an XDG autostart entry on the desktops that read those. Sway and
// other plain window managers do not; there a systemd user service starts
// SuperSIM, without touching the window manager's own config.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const unitName = "supersim.service"

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return dir
}

func entryPath() string { return filepath.Join(configDir(), "autostart", "supersim.desktop") }
func unitPath() string  { return filepath.Join(configDir(), "systemd", "user", unitName) }
func wantsPath() string {
	return filepath.Join(configDir(), "systemd", "user", "default.target.wants", unitName)
}

// plainWMs do not read XDG autostart entries.
var plainWMs = []string{"sway", "wlroots", "hyprland", "river", "niri", "labwc", "dwl", "i3", "bspwm"}

func readsXDG(desktop string) bool {
	for _, d := range strings.Split(strings.ToLower(desktop), ":") {
		for _, w := range plainWMs {
			if d == w {
				return false
			}
		}
	}
	return true
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func Enabled() bool { return exists(entryPath()) || exists(wantsPath()) }

func Enable() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// Never both: the second start would open the window.
	if err := Disable(); err != nil {
		return err
	}
	if _, err := exec.LookPath("systemctl"); err == nil && !readsXDG(os.Getenv("XDG_CURRENT_DESKTOP")) {
		if err := write(unitPath(), unit(exe)); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(wantsPath()), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(unitPath(), wantsPath()); err != nil {
			return err
		}
		reload()
		return nil
	}
	return write(entryPath(), entry(exe))
}

func Disable() error {
	had := exists(unitPath())
	for _, p := range []string{wantsPath(), unitPath(), entryPath()} {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if had {
		reload()
	}
	return nil
}

// reload tells systemd about the changed files. It reads them at the next
// sign-in anyway, so a failure does not matter.
func reload() { exec.Command("systemctl", "--user", "daemon-reload").Run() }

func write(p, s string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(s), 0o644)
}

func unit(exe string) string {
	q := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(exe)
	return fmt.Sprintf(`[Unit]
Description=Start SuperSIM at sign-in

[Service]
ExecStart="%s" --tray --wait-desktop

[Install]
WantedBy=default.target
`, q)
}

func entry(exe string) string {
	// Quoting inside Exec, then once more for the string itself.
	q := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(exe)
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=SuperSIM
Comment=Start SuperSIM at sign-in
Exec="%s" --tray
Icon=supersim
Terminal=false
X-GNOME-Autostart-enabled=true
`, q)
}
