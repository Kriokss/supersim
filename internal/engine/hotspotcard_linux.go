package engine

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"time"

	"supersim/internal/nl80211"
)

// HotspotCard adds nl80211.HotspotCard on the radio of card, through the
// root helper. Close removes it; so does the end of the app.
func HotspotCard(card string) (io.Closer, error) { return callHelper("--hotspot-card", card) }

// HotspotFirewall lets the devices on card's hotspot through a firewall like
// ufw until Close, the end of the app or the end of the hotspot. The saved
// firewall settings stay as they are.
func HotspotFirewall(card string) (io.Closer, error) { return callHelper("--hotspot-firewall", card) }

// helperFor is the root side of both: it checks the arguments, calls do and
// keeps what do made until the app or end is gone. undo may be nil.
func helperFor(ctl, token string, ok bool, do func() error, undo func(), end <-chan struct{}) int {
	bad := func(err error) int { fmt.Fprintln(os.Stderr, "tun-helper:", err); return 2 }
	if a, err := netip.ParseAddrPort(ctl); err != nil || !a.Addr().IsLoopback() {
		return bad(errors.New("the control address must be on this PC"))
	}
	if !ok {
		return bad(errors.New("not a card for this"))
	}
	conn, err := net.Dial("tcp", ctl)
	if err != nil {
		return bad(err)
	}
	defer conn.Close()
	fmt.Fprintln(conn, token)
	defer undo()
	if err := do(); err != nil {
		fmt.Fprintf(conn, "error: %v\n", err)
		return 1
	}
	fmt.Fprintln(conn, "ready")
	waitGone(conn, end)
	return 0
}

// The name of the new card is fixed and the old one must be a real Wi-Fi
// card, so there is nothing to misuse.
func hotspotCardHelper(ctl, token, card string) int {
	return helperFor(ctl, token, card != nl80211.HotspotCard && nl80211.IsCard(card),
		func() error { return nl80211.AddHotspotCard(card) },
		func() { nl80211.RemoveHotspotCard() }, nil)
}

// firewallHelper only opens a card while a hotspot runs on it, never one that
// is joined to somebody's Wi-Fi.
func firewallHelper(ctl, token, card string) int {
	end := make(chan struct{})
	ok := nl80211.IsCard(card) && nl80211.IsHotspot(card)
	if ok {
		go func() {
			for off := 0; off < 2; time.Sleep(time.Second) {
				if off++; nl80211.IsHotspot(card) {
					off = 0
				}
			}
			close(end)
		}()
	}
	return helperFor(ctl, token, ok,
		func() error {
			closeFirewall(card) // left over from a helper that was killed
			return openFirewall(card)
		},
		func() { closeFirewall(card) }, end)
}

// hotspotRules is what joined devices need: an address (DHCP), names (DNS)
// and the way to the internet. Nothing else on this PC opens to them.
func hotspotRules(card string) [][]string {
	mark := []string{"-m", "comment", "--comment", "supersim-hotspot", "-j", "ACCEPT"}
	var rules [][]string
	for _, r := range [][]string{
		{"INPUT", "-i", card, "-p", "udp", "--dport", "67"},
		{"INPUT", "-i", card, "-p", "udp", "--dport", "53"},
		{"INPUT", "-i", card, "-p", "tcp", "--dport", "53"},
		{"FORWARD", "-i", card},
	} {
		rules = append(rules, append(r, mark...))
	}
	return rules
}

func iptables(op string, rule []string) error {
	out, err := exec.Command("/usr/bin/iptables", append([]string{"-w", "5", op}, rule...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("iptables: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func openFirewall(card string) error {
	for _, r := range hotspotRules(card) {
		if err := iptables("-I", r); err != nil {
			return err
		}
	}
	return nil
}

func closeFirewall(card string) {
	for _, r := range hotspotRules(card) {
		for i := 0; i < 5 && iptables("-D", r) == nil; i++ {
		}
	}
}

// keepForwarding lets answers from the SuperSIM card go on to the devices on
// the hotspot, until the returned func is called. Newer NetworkManager turns
// forwarding on per card and leaves out the ones it did not make. It looks
// again now and then, as something else may reset it. The setting goes away
// with the card.
func keepForwarding() func() {
	const file = "/proc/sys/net/ipv4/conf/SuperSIM/forwarding"
	set := func() {
		if b, err := os.ReadFile(file); err == nil && strings.TrimSpace(string(b)) == "0" {
			if err := os.WriteFile(file, []byte("1"), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "tun-helper: forwarding:", err)
			}
		}
	}
	set()
	stop := make(chan struct{})
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				set()
			}
		}
	}()
	return func() { close(stop) }
}
