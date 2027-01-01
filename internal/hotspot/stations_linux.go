package hotspot

import (
	"encoding/binary"
	"net"

	"github.com/mdlayher/netlink"
)

// stations counts the devices joined to the hotspot on card dev, as
// "iw dev <dev> station dump" does. Any user may ask.
func stations(dev string) (int, error) {
	const (
		genlCtrl, getFamily, attrID, attrName = 0x10, 3, 1, 2
		getStation, attrIfindex               = 17, 3
	)
	ifc, err := net.InterfaceByName(dev)
	if err != nil {
		return 0, err
	}
	c, err := netlink.Dial(16 /* NETLINK_GENERIC */, nil)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	ask := func(family uint16, cmd byte, flags netlink.HeaderFlags, attr netlink.Attribute) ([]netlink.Message, error) {
		b, err := netlink.MarshalAttributes([]netlink.Attribute{attr})
		if err != nil {
			return nil, err
		}
		return c.Execute(netlink.Message{
			Header: netlink.Header{Type: netlink.HeaderType(family), Flags: netlink.Request | flags},
			Data:   append([]byte{cmd, 1, 0, 0}, b...),
		})
	}
	msgs, err := ask(genlCtrl, getFamily, 0, netlink.Attribute{Type: attrName, Data: []byte("nl80211\x00")})
	if err != nil {
		return 0, err
	}
	var family uint16
	for _, m := range msgs {
		if len(m.Data) < 4 {
			continue
		}
		as, _ := netlink.UnmarshalAttributes(m.Data[4:])
		for _, a := range as {
			if a.Type == attrID && len(a.Data) >= 2 {
				family = binary.NativeEndian.Uint16(a.Data)
			}
		}
	}
	idx := binary.NativeEndian.AppendUint32(nil, uint32(ifc.Index))
	msgs, err = ask(family, getStation, netlink.Dump, netlink.Attribute{Type: attrIfindex, Data: idx})
	return len(msgs), err
}
