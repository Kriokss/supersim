package engine

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

// RunHelper is the privileged side of startTun on Linux and macOS: it
// creates the SuperSIM card and keeps it until the app drops the control link.
// main() calls it when the binary is started with --tun-helper.
func RunHelper(args []string) int {
	fs := flag.NewFlagSet("tun-helper", flag.ContinueOnError)
	ctl := fs.String("ctl", "", "control address of the app")
	token := fs.String("token", "", "shared secret")
	socks := fs.Int("socks", 0, "local SOCKS port of the USB link")
	blockQUIC := fs.Bool("block-quic", false, "reject UDP 443")
	exclude := fs.String("exclude", "", "comma-separated IPs kept outside the card")
	card := fs.String("hotspot-card", "", "Linux: only add a virtual Wi-Fi card for the hotspot next to this one")
	rules := fs.String("hotspot-firewall", "", "Linux: only open the firewall for the hotspot on this card")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *card != "" {
		return hotspotCardHelper(*ctl, *token, *card)
	}
	if *rules != "" {
		return firewallHelper(*ctl, *token, *rules)
	}
	var excl []string
	if *exclude != "" {
		excl = strings.Split(*exclude, ",")
	}
	if err := checkHelper(*ctl, *socks, excl); err != nil {
		fmt.Fprintln(os.Stderr, "tun-helper:", err)
		return 2
	}
	// We run as root: write no files for the app. It keeps what we print.
	boxLog = "stderr"

	conn, err := net.Dial("tcp", *ctl)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tun-helper:", err)
		return 1
	}
	defer conn.Close()
	fmt.Fprintln(conn, *token)

	b, err := startBox(*socks, *blockQUIC, excl...)
	if err != nil {
		fmt.Fprintf(conn, "error: %v\n", err)
		return 1
	}
	defer b.Close()
	defer takeDNS()()
	defer keepForwarding()()
	fmt.Fprintln(conn, "ready")
	waitGone(conn, nil)
	return 0
}

// waitGone returns when the app closes the link (disconnect, quit or crash)
// or when end closes.
func waitGone(conn net.Conn, end <-chan struct{}) {
	gone := make(chan struct{})
	go func() {
		bufio.NewReader(conn).ReadString('\n')
		close(gone)
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-gone:
	case <-sig:
	case <-end:
	}
}

// checkHelper refuses arguments the app never sends. An installed package
// may let the signed-in user start the helper without a password, so it must
// not do more than send this PC's traffic to a port of this PC.
func checkHelper(ctl string, socks int, exclude []string) error {
	if a, err := netip.ParseAddrPort(ctl); err != nil || !a.Addr().IsLoopback() {
		return errors.New("the control address must be on this PC")
	}
	if socks < 1 || socks > 65535 {
		return errors.New("bad SOCKS port")
	}
	for _, e := range exclude {
		if a, err := netip.ParseAddr(e); err != nil || !a.Is4() {
			return fmt.Errorf("bad address %q", e)
		}
	}
	return nil
}
