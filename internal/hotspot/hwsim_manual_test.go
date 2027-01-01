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
	Stop()
}
