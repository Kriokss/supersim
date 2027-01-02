package engine

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"

	"supersim/internal/nl80211"
)

// HotspotCard adds nl80211.HotspotCard on the radio of card, through the
// root helper. Close removes it; so does the end of the app.
func HotspotCard(card string) (io.Closer, error) { return callHelper("--hotspot-card", card) }

// hotspotCardHelper is the root side. The name of the new card is fixed and
// the old one must be a real Wi-Fi card, so there is nothing to misuse.
func hotspotCardHelper(ctl, token, card string) int {
	bad := func(err error) int { fmt.Fprintln(os.Stderr, "tun-helper:", err); return 2 }
	if a, err := netip.ParseAddrPort(ctl); err != nil || !a.Addr().IsLoopback() {
		return bad(errors.New("the control address must be on this PC"))
	}
	if card == nl80211.HotspotCard || !nl80211.IsCard(card) {
		return bad(errors.New("not a Wi-Fi card"))
	}
	conn, err := net.Dial("tcp", ctl)
	if err != nil {
		return bad(err)
	}
	defer conn.Close()
	fmt.Fprintln(conn, token)
	if err := nl80211.AddHotspotCard(card); err != nil {
		fmt.Fprintf(conn, "error: %v\n", err)
		return 1
	}
	defer nl80211.RemoveHotspotCard()
	fmt.Fprintln(conn, "ready")
	waitGone(conn)
	return 0
}
