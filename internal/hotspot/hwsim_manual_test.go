//go:build manual && linux

// The hotspot with the real NetworkManager, on two simulated Wi-Fi cards:
// packaging/linux/test-wifi.sh
package hotspot

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestSimulatedHotspot(t *testing.T) {
	onlyCard = os.Getenv("WIFI_AP")
	client := os.Getenv("WIFI_CLIENT")
	if onlyCard == "" || client == "" {
		t.Skip("run packaging/linux/test-wifi.sh")
	}
	if exec.Command("nmcli", "connection", "show", conName).Run() == nil {
		t.Skip(conName + " exists on this PC; it is not ours to change")
	}
	defer exec.Command("nmcli", "connection", "delete", conName).Run()

	i, err := Start("Test: net", "parola: 123")
	if err != nil || i.State != "On" || i.SSID != "Test: net" || i.Pass != "parola: 123" || i.Clients != 0 {
		t.Fatalf("%+v %v", i, err)
	}
	// A fixed address: a firewall on this PC may block the one that
	// NetworkManager's dnsmasq hands out.
	out, err := exec.Command("nmcli", "connection", "add", "save", "no", "type", "wifi", "con-name", "supersim-test", "ifname", client,
		"autoconnect", "no", "ssid", "Test: net", "wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.psk", "parola: 123",
		"ipv4.method", "manual", "ipv4.addresses", "10.42.0.77/24", "ipv4.never-default", "yes", "ipv6.method", "disabled").CombinedOutput()
	if err != nil {
		t.Fatalf("%s", out)
	}
	defer exec.Command("nmcli", "connection", "delete", "supersim-test").Run()
	for try := 0; try < 3; try++ {
		exec.Command("nmcli", "device", "wifi", "rescan", "ifname", client).Run()
		time.Sleep(2 * time.Second)
		if out, err = exec.Command("nmcli", "-w", "8", "connection", "up", "supersim-test").CombinedOutput(); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatalf("a device could not join: %s", out)
	}
	if i, err = Status(); err != nil || i.Clients != 1 {
		t.Errorf("one device joined, but: %+v %v", i, err)
	}
	if i, err = Stop(); err != nil || i.State != "Off" {
		t.Errorf("stop: %+v %v", i, err)
	}
	// Empty name and password keep the last ones.
	if i, err = Start("", ""); err != nil || i.SSID != "Test: net" || i.Pass != "parola: 123" {
		t.Errorf("again: %+v %v", i, err)
	}
	// Another name replaces the old one, also while the hotspot is on.
	if i, err = Start("Other", "parola: 456"); err != nil || i.State != "On" || i.SSID != "Other" || i.Pass != "parola: 456" {
		t.Errorf("renamed: %+v %v", i, err)
	}
	if _, old, err := current(); err != nil || len(old) != 0 {
		t.Errorf("leftovers: %+v %v", old, err)
	}
	Stop()
}

// Needs the real NetworkManager but no Wi-Fi card: nothing is turned on.
func TestRename(t *testing.T) {
	was := conName
	conName = "supersim-test-hotspot"
	defer func() { conName = was }()
	clean := func() {
		for exec.Command("nmcli", "connection", "delete", conName).Run() == nil {
		}
	}
	clean()
	defer clean()
	if uuid, err := configure("simnone", "A", "password1", 0); uuid != "" || err != nil {
		t.Fatalf("no profile yet: %q %v", uuid, err)
	}
	freqs := []int{5745, 0, 2437, 5180}
	// As 1.5.0-1 left them: several profiles, one with the names joined.
	for _, ssid := range []string{"SuperSIM", "First", "SuperSIM\n\nFirst"} {
		if out, err := exec.Command("nmcli", "connection", "add", "save", "no", "type", "wifi", "con-name", conName, "ifname", "simnone",
			"autoconnect", "no", "ssid", ssid, "802-11-wireless.mode", "ap", "wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.psk", "password0",
			"ipv4.method", "shared").CombinedOutput(); err != nil {
			t.Fatalf("%s", out)
		}
	}
	for n, c := range []struct{ ssid, pass, wantSSID, wantPass string }{
		{"Kafe: \u00fc 0x41", "parola: 1", "Kafe: \u00fc 0x41", "parola: 1"},
		{"", "", "Kafe: \u00fc 0x41", "parola: 1"}, // empty keeps the last ones
		{"0x4142", "", "0x4142", "parola: 1"},
		{"", "password3", "0x4142", "password3"},
	} {
		if uuid, err := configure("simnone", c.ssid, c.pass, freqs[n]); uuid == "" || err != nil {
			t.Fatalf("%+v: %q %v", c, uuid, err)
		}
		_, ch := channel(freqs[n])
		if got, _ := nmcli("-g", "802-11-wireless.channel", "connection", "show", conName); got != ch && !(ch == "" && got == "0") {
			t.Errorf("channel %q, want %q", got, ch)
		}
		i, err := Status()
		if err != nil || i.SSID != c.wantSSID || i.Pass != c.wantPass {
			t.Errorf("%+v: got %+v %v", c, i, err)
		}
		if _, old, _ := current(); len(old) != 0 {
			t.Errorf("%+v: leftovers %+v", c, old)
		}
	}
}
