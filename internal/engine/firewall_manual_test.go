//go:build manual && linux

package engine

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Run by packaging/linux/test-tunnel.sh in a network of its own.
func TestHotspotFirewall(t *testing.T) {
	if os.Getenv("NETNS_TEST") == "" {
		t.Skip("run packaging/linux/test-tunnel.sh")
	}
	list := func() string {
		out, err := exec.Command("iptables", "-S").CombinedOutput()
		if err != nil {
			t.Fatalf("%s", out)
		}
		return string(out)
	}
	if out, err := exec.Command("iptables", "-A", "INPUT", "-i", "hs", "-p", "udp", "--dport", "67", "-j", "ACCEPT").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	before := list()         // with a rule of the user's own, which must stay
	for i := 0; i < 2; i++ { // twice, as after a helper that was killed
		if err := openFirewall("hs"); err != nil {
			t.Fatal(err)
		}
	}
	if n := strings.Count(list(), "supersim-hotspot"); n != 8 {
		t.Errorf("%d rules:\n%s", n, list())
	}
	closeFirewall("hs")
	if after := list(); after != before {
		t.Errorf("before:\n%s\nafter:\n%s", before, after)
	}
	if code := firewallHelper("127.0.0.1:1", "x", "hs"); code != 2 {
		t.Errorf("a card without a hotspot was not refused: %d", code)
	}
	if list() != before {
		t.Error("the refused helper changed the firewall")
	}
}
