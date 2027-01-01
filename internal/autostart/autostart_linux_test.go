package autostart

import (
	"os"
	"strings"
	"testing"
)

func TestReadsXDG(t *testing.T) {
	for d, want := range map[string]bool{
		"GNOME": true, "ubuntu:GNOME": true, "KDE": true, "XFCE": true, "": true,
		"sway": false, "sway:wlroots:swayfx": false, "Hyprland": false, "i3": false,
	} {
		if readsXDG(d) != want {
			t.Errorf("readsXDG(%q) = %v", d, !want)
		}
	}
}

func TestEnableDisable(t *testing.T) {
	for _, c := range []struct{ desktop, has, hasNot string }{
		{"GNOME", entryPath(), wantsPath()}, {"sway", wantsPath(), entryPath()},
	} {
		t.Run(c.desktop, func(t *testing.T) {
			old := configDir()
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			t.Setenv("XDG_CURRENT_DESKTOP", c.desktop)
			t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nowhere") // leave the real systemd alone
			t.Setenv("XDG_RUNTIME_DIR", dir)
			has, hasNot := strings.Replace(c.has, old, dir, 1), strings.Replace(c.hasNot, old, dir, 1)
			for i := 0; i < 2; i++ { // on twice is fine
				if err := Enable(); err != nil {
					t.Fatal(err)
				}
			}
			if !Enabled() || !exists(has) || exists(hasNot) {
				t.Errorf("enabled %v, %s %v, %s %v", Enabled(), has, exists(has), hasNot, exists(hasNot))
			}
			if _, err := os.ReadFile(has); err != nil {
				t.Error(err)
			}
			if err := Disable(); err != nil || Enabled() {
				t.Errorf("still on: %v", err)
			}
		})
	}
}

func TestQuoting(t *testing.T) {
	if s := unit(`/opt/50% $x/supersim`); !strings.Contains(s, `ExecStart="/opt/50%% $$x/supersim" --tray`) {
		t.Error(s)
	}
	if s := entry(`/opt/50%/supersim`); !strings.Contains(s, `Exec="/opt/50%%/supersim" --tray`) {
		t.Error(s)
	}
}
