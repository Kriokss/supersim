// Package nl80211 asks the Linux kernel about Wi-Fi cards, as the "iw" tool
// does, and adds the virtual card for a hotspot next to the phone's Wi-Fi.
package nl80211

import (
	"encoding/binary"
	"errors"
	"net"
	"os"

	"github.com/mdlayher/netlink"
)

// HotspotCard is the virtual card's name. Firewall rules name it (README).
const HotspotCard = "supersim-ap"

const (
	cmdGetWiphy, cmdGetInterface, cmdNewInterface, cmdDelInterface, cmdGetStation = 1, 5, 7, 8, 17

	attrIfindex, attrIfname, attrIftype, attrMAC, attrBands = 3, 4, 5, 6, 22
	attrFreq, attrCombos, attrSplitDump                     = 38, 120, 174

	typeStation, typeAP = 2, 3
)

type conn struct {
	*netlink.Conn
	family uint16
}

func open() (*conn, error) {
	c, err := netlink.Dial(16 /* NETLINK_GENERIC */, nil)
	if err != nil {
		return nil, err
	}
	nc := &conn{c, 16 /* nlctrl */}
	msgs, err := nc.ask(3 /* getfamily */, 0, attr(2, []byte("nl80211\x00")))
	if err == nil {
		for _, m := range msgs {
			if b := m[1]; len(b) >= 2 {
				nc.family = binary.NativeEndian.Uint16(b)
				return nc, nil
			}
		}
		err = errors.New("no Wi-Fi support in the kernel")
	}
	c.Close()
	return nil, err
}

func attr(t uint16, b []byte) netlink.Attribute { return netlink.Attribute{Type: t, Data: b} }
func num(t uint16, v uint32) netlink.Attribute {
	return attr(t, binary.NativeEndian.AppendUint32(nil, v))
}
func u32(b []byte) uint32 {
	if len(b) < 4 {
		return 0
	}
	return binary.NativeEndian.Uint32(b)
}

// list reads nested attributes in order; fields reads them by type.
func list(b []byte) []netlink.Attribute {
	as, _ := netlink.UnmarshalAttributes(b)
	for i := range as {
		as[i].Type &= 0x3fff
	}
	return as
}

func fields(b []byte) map[uint16][]byte {
	m := map[uint16][]byte{}
	for _, a := range list(b) {
		m[a.Type] = a.Data
	}
	return m
}

func (c *conn) ask(cmd byte, flags netlink.HeaderFlags, as ...netlink.Attribute) ([]map[uint16][]byte, error) {
	b, err := netlink.MarshalAttributes(as)
	if err != nil {
		return nil, err
	}
	msgs, err := c.Execute(netlink.Message{
		Header: netlink.Header{Type: netlink.HeaderType(c.family), Flags: netlink.Request | flags},
		Data:   append([]byte{cmd, 1, 0, 0}, b...),
	})
	if err != nil {
		return nil, err
	}
	var out []map[uint16][]byte
	for _, m := range msgs {
		if len(m.Data) >= 4 {
			out = append(out, fields(m.Data[4:]))
		}
	}
	return out, nil
}

// query sends cmd about one card.
func query(card string, cmd byte, flags netlink.HeaderFlags, as ...netlink.Attribute) ([]map[uint16][]byte, error) {
	ifc, err := net.InterfaceByName(card)
	if err != nil {
		return nil, err
	}
	c, err := open()
	if err != nil {
		return nil, err
	}
	defer c.Close()
	return c.ask(cmd, flags, append(as, num(attrIfindex, uint32(ifc.Index)))...)
}

// Stations counts the devices joined to the hotspot on card.
func Stations(card string) (int, error) {
	msgs, err := query(card, cmdGetStation, netlink.Dump)
	return len(msgs), err
}

// Freq is the frequency in MHz a card is on, 0 when it is on none.
func Freq(card string) int {
	msgs, err := query(card, cmdGetInterface, 0)
	if err != nil || len(msgs) == 0 {
		return 0
	}
	return int(u32(msgs[0][attrFreq]))
}

// IsHotspot reports whether a hotspot runs on card.
func IsHotspot(card string) bool {
	msgs, err := query(card, cmdGetInterface, 0)
	return err == nil && len(msgs) > 0 && u32(msgs[0][attrIftype]) == typeAP
}

// Ability says what a card can do next to the Wi-Fi it is joined to.
type Ability struct {
	Both bool         // be joined to a Wi-Fi and run a hotspot, on one channel
	open map[int]bool // frequencies a hotspot may use
}

// MayUse reports whether the rules of this country let a hotspot use freq.
func (a Ability) MayUse(freq int) bool { return a.open[freq] }

func Abilities(card string) (Ability, error) {
	a := Ability{open: map[int]bool{}}
	msgs, err := query(card, cmdGetWiphy, netlink.Dump, attr(attrSplitDump, nil))
	for _, m := range msgs {
		for _, c := range list(m[attrCombos]) {
			a.Both = a.Both || allowsBoth(c.Data)
		}
		for _, band := range list(m[attrBands]) {
			for _, f := range list(fields(band.Data)[1]) {
				f := fields(f.Data)
				_, off := f[2]
				_, noIR := f[3]
				_, radar := f[5]
				if f[1] != nil && !off && !noIR && !radar {
					a.open[int(u32(f[1]))] = true
				}
			}
		}
	}
	return a, err
}

// allowsBoth reads one NL80211_ATTR_INTERFACE_COMBINATIONS entry: does it
// have room for a station and a hotspot at once?
func allowsBoth(combo []byte) bool {
	c := fields(combo)
	if u32(c[2]) < 2 {
		return false
	}
	station, ap, either := 0, 0, 0
	for _, l := range list(c[1]) {
		f := fields(l.Data)
		types := fields(f[2])
		_, s := types[typeStation]
		_, a := types[typeAP]
		switch n := int(u32(f[1])); {
		case s && a:
			either += n
		case s:
			station += n
		case a:
			ap += n
		}
	}
	return station > 0 && ap > 0 || either > 1 || either > 0 && station+ap > 0
}

// IsCard reports whether name is a Wi-Fi card.
func IsCard(name string) bool {
	if _, err := net.InterfaceByName(name); err != nil {
		return false
	}
	_, err := os.Stat("/sys/class/net/" + name + "/phy80211")
	return err == nil
}

// AddHotspotCard makes HotspotCard on the same radio as card. Needs root.
func AddHotspotCard(card string) error {
	if card == HotspotCard || !IsCard(card) {
		return errors.New("not a Wi-Fi card")
	}
	RemoveHotspotCard() // left over from a helper that was killed
	ifc, err := net.InterfaceByName(card)
	if err != nil {
		return err
	}
	as := []netlink.Attribute{attr(attrIfname, []byte(HotspotCard+"\x00")), num(attrIftype, typeStation)}
	if len(ifc.HardwareAddr) == 6 { // two cards with one address disturb each other
		mac := append(net.HardwareAddr{}, ifc.HardwareAddr...)
		mac[0] = mac[0]&^1 ^ 2
		as = append(as, attr(attrMAC, mac))
	}
	_, err = query(card, cmdNewInterface, netlink.Acknowledge, as...)
	return err
}

// RemoveHotspotCard removes it if it is there. Needs root.
func RemoveHotspotCard() error {
	if !IsCard(HotspotCard) {
		return nil
	}
	_, err := query(HotspotCard, cmdDelInterface, netlink.Acknowledge)
	return err
}
