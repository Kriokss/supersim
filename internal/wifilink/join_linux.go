package wifilink

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"net"
	"sync"

	"github.com/godbus/dbus/v5"

	"supersim/internal/nl80211"
	"supersim/internal/wire"
)

// Linux joins through NetworkManager's D-Bus API. Unlike "nmcli device wifi
// connect" it returns at once, so the joiner can watch the join and Cancel
// works, and the code never shows up in the process list.
const (
	nmName   = "org.freedesktop.NetworkManager"
	nmPath   = "/org/freedesktop/NetworkManager"
	nmDev    = nmName + ".Device"
	nmWifi   = nmDev + ".Wireless"
	nmAP     = nmName + ".AccessPoint"
	typeWifi = 2
)

// ownIP is the PC's address when the phone's DHCP answer does not arrive.
const ownIP = "192.168.49.250"

var (
	errNoNM      = errors.New("NetworkManager is not running")
	errNoCard    = errors.New("no Wi-Fi card")
	errWifiOff   = errors.New("Wi-Fi is turned off on this PC")
	errNotInView = errors.New("the phone's Wi-Fi is not in reach")
)

var (
	cardMu   sync.Mutex
	lastCard string // the card joinOS used last
	onlyCard string // tests: use just this card
)

type nmSettings map[string]map[string]dbus.Variant

func nmProp[T any](o dbus.BusObject, name string) (v T, err error) {
	err = o.StoreProperty(name, &v)
	return v, err
}

type wifiCard struct {
	name string
	obj  dbus.BusObject
	bus  *dbus.Conn
}

// wifiCards lists the Wi-Fi cards NetworkManager manages, last used first.
func wifiCards() ([]wifiCard, error) {
	bus, err := dbus.SystemBus()
	if err != nil {
		return nil, errNoNM
	}
	root := bus.Object(nmName, nmPath)
	var paths []dbus.ObjectPath
	if err := root.Call(nmName+".GetDevices", 0).Store(&paths); err != nil {
		return nil, errNoNM
	}
	cardMu.Lock()
	defer cardMu.Unlock()
	var cards []wifiCard
	for _, p := range paths {
		o := bus.Object(nmName, p)
		if t, err := nmProp[uint32](o, nmDev+".DeviceType"); err != nil || t != typeWifi {
			continue
		}
		if m, _ := nmProp[bool](o, nmDev+".Managed"); !m {
			continue
		}
		name, _ := nmProp[string](o, nmDev+".Interface")
		if name == nl80211.HotspotCard || onlyCard != "" && name != onlyCard {
			continue
		}
		c := wifiCard{name, o, bus}
		if name == lastCard {
			cards = append([]wifiCard{c}, cards...)
		} else {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return nil, errNoCard
	}
	return cards, nil
}

type accessPoint struct {
	path     dbus.ObjectPath
	bssid    net.HardwareAddr
	lastSeen int32
	strength byte
}

// newest picks the access point seen last. The phone makes up a new address
// each time it opens its Wi-Fi, and the old one stays in the list for a while.
func newest(aps []accessPoint) (best accessPoint, ok bool) {
	for i, a := range aps {
		if i == 0 || a.lastSeen > best.lastSeen || a.lastSeen == best.lastSeen && a.strength > best.strength {
			best = a
		}
	}
	return best, len(aps) > 0
}

func (c wifiCard) find(ssid string) (accessPoint, bool) {
	var paths []dbus.ObjectPath
	c.obj.Call(nmWifi+".GetAllAccessPoints", 0).Store(&paths)
	var aps []accessPoint
	for _, p := range paths {
		o := c.bus.Object(nmName, p)
		if s, err := nmProp[[]byte](o, nmAP+".Ssid"); err != nil || !bytes.Equal(s, []byte(ssid)) {
			continue
		}
		mac, _ := nmProp[string](o, nmAP+".HwAddress")
		hw, err := net.ParseMAC(mac)
		if err != nil {
			continue
		}
		a := accessPoint{path: p, bssid: hw}
		a.lastSeen, _ = nmProp[int32](o, nmAP+".LastSeen")
		a.strength, _ = nmProp[byte](o, nmAP+".Strength")
		aps = append(aps, a)
	}
	return newest(aps)
}

// profile is the connection for the phone's Wi-Fi.
//
//   - autoconnect off: only SuperSIM joins it, so the PC never leaves the
//     user's own Wi-Fi by itself.
//   - the access point is fixed and power saving is off: then the card does
//     no background scans and stays on the phone's channel. Otherwise ping
//     jumps every few seconds. (LowLatency does this on Windows.)
//   - no DHCP limit: some phones need up to a minute, and NetworkManager
//     would drop the Wi-Fi after 45 seconds.
func profile(ssid, pass, card string, bssid net.HardwareAddr) nmSettings {
	v := dbus.MakeVariant
	return nmSettings{
		"connection": {
			"id": v(ssid), "type": v("802-11-wireless"), "interface-name": v(card), "autoconnect": v(false),
		},
		"802-11-wireless": {
			"ssid": v([]byte(ssid)), "bssid": v([]byte(bssid)), "mode": v("infrastructure"), "powersave": v(uint32(2)),
		},
		"802-11-wireless-security": {"key-mgmt": v("wpa-psk"), "psk": v(pass)},
		"ipv4":                     {"method": v("auto"), "dhcp-timeout": v(int32(math.MaxInt32))},
		"ipv6":                     {"method": v("disabled")},
	}
}

// joinOS asks NetworkManager to connect to ssid and does not wait for it.
// The connection is "volatile": it is not saved and is gone once it ends.
// While the phone is not in sight the PC stays on the Wi-Fi it is on.
func joinOS(ssid, pass string) error {
	cards, err := wifiCards()
	if err != nil {
		return err
	}
	bus := cards[0].bus
	root := bus.Object(nmName, nmPath)
	if on, err := nmProp[bool](root, nmName+".WirelessEnabled"); err == nil && !on {
		return errWifiOff
	}
	lastErr := errNotInView
	for _, c := range cards {
		ap, ok := c.find(ssid)
		// Look again in any case: an old entry may be all we have.
		c.obj.Call(nmWifi+".RequestScan", 0, map[string]dbus.Variant{"ssids": dbus.MakeVariant([][]byte{[]byte(ssid)})})
		if !ok {
			continue
		}
		call := root.Call(nmName+".AddAndActivateConnection2", 0, profile(ssid, pass, c.name, ap.bssid),
			c.obj.Path(), ap.path, map[string]dbus.Variant{"persist": dbus.MakeVariant("volatile")})
		if call.Err != nil {
			lastErr = fmt.Errorf("NetworkManager: %w", call.Err)
			continue
		}
		cardMu.Lock()
		lastCard = c.name
		cardMu.Unlock()
		return nil
	}
	return lastErr
}

// nmState translates NM_DEVICE_STATE. onPhone: the card is on (or joining)
// the phone's Wi-Fi; hasAddr: it has an address other than our own.
func nmState(state uint32, onPhone, hasAddr bool) wifiState {
	switch {
	case state >= 40 && state <= 60: // prepare, config, need-auth
		return wifiBusy
	case state >= 70 && state <= 100: // ip-config ... activated
		if onPhone {
			return wifiUp
		}
		if hasAddr {
			return wifiElse
		}
		return wifiBusy
	}
	return wifiIdle
}

func cardState() wifiState {
	cards, err := wifiCards()
	if err != nil {
		return wifiIdle
	}
	c := cards[0]
	st, err := nmProp[uint32](c.obj, nmDev+".State")
	if err != nil {
		return wifiIdle
	}
	onPhone := false
	if p, err := nmProp[dbus.ObjectPath](c.obj, nmWifi+".ActiveAccessPoint"); err == nil && p != "/" {
		s, _ := nmProp[[]byte](c.bus.Object(nmName, p), nmAP+".Ssid")
		onPhone = string(s) == wire.WifiSSID
	}
	hasAddr := false
	if ifc, err := net.InterfaceByName(c.name); err == nil {
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLinkLocalUnicast() && n.IP.String() != ownIP {
				hasAddr = true
			}
		}
	}
	return nmState(st, onPhone, hasAddr)
}

// addPhoneAddr gives the card ownIP next to DHCP, which goes on. Only the
// running connection is changed; nothing is saved.
func addPhoneAddr() error {
	cards, err := wifiCards()
	if err != nil {
		return err
	}
	o := cards[0].obj
	var s nmSettings
	var version uint64
	if err := o.Call(nmDev+".GetAppliedConnection", 0, uint32(0)).Store(&s, &version); err != nil {
		return fmt.Errorf("set address: %w", err)
	}
	if s["ipv4"] == nil {
		s["ipv4"] = map[string]dbus.Variant{"method": dbus.MakeVariant("auto")}
	}
	// The old forms of address-data and route-data. NetworkManager does not
	// take them back the way the D-Bus library reads them.
	for _, ip := range []string{"ipv4", "ipv6"} {
		delete(s[ip], "addresses")
		delete(s[ip], "routes")
	}
	s["ipv4"]["address-data"] = dbus.MakeVariant([]map[string]dbus.Variant{
		{"address": dbus.MakeVariant(ownIP), "prefix": dbus.MakeVariant(uint32(24))},
	})
	if err := o.Call(nmDev+".Reapply", 0, s, version, uint32(0)).Err; err != nil {
		return fmt.Errorf("set address: %w", err)
	}
	return nil
}

// removePhoneAddr puts the running connection back to its profile.
func removePhoneAddr() {
	if cards, err := wifiCards(); err == nil {
		cards[0].obj.Call(nmDev+".Reapply", 0, nmSettings{}, uint64(0), uint32(0))
	}
}
