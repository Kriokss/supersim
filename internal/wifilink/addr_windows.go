package wifilink

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ownIP is the PC's address when the phone's DHCP answer does not arrive.
const ownIP = "192.168.49.250"

var (
	iphlpapi       = windows.NewLazySystemDLL("iphlpapi.dll")
	procInitAddr   = iphlpapi.NewProc("InitializeUnicastIpAddressEntry")
	procCreateAddr = iphlpapi.NewProc("CreateUnicastIpAddressEntry")
	procDeleteAddr = iphlpapi.NewProc("DeleteUnicastIpAddressEntry")
)

// unicastRow is MIB_UNICASTIPADDRESS_ROW.
type unicastRow struct {
	Family            uint16 // SOCKADDR_INET, 28 bytes
	Port              uint16
	IP                [4]byte
	_                 [20]byte
	_                 uint32
	Luid              uint64
	Index             uint32
	PrefixOrigin      uint32
	SuffixOrigin      uint32
	ValidLifetime     uint32
	PreferredLifetime uint32
	PrefixLength      uint8
	SkipAsSource      uint8
	_                 [2]byte
	DadState          uint32
	ScopeID           uint32
	Created           int64
}

// wlanCard returns the first Wi-Fi card (the one joinOS uses first) and its
// WLAN_INTERFACE_STATE. The name of the Wi-Fi is not asked: Windows 11 24H2+
// gives it only when Location is on.
func wlanCard() (windows.GUID, uint32, error) {
	h, _, err := wlanSession()
	if err != nil {
		return windows.GUID{}, 0, err
	}
	defer procCloseHandle.Call(uintptr(h), 0)
	var list unsafe.Pointer
	if err := wlanErr("WlanEnumInterfaces", r1(procEnumInterfaces.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&list))))); err != nil {
		return windows.GUID{}, 0, err
	}
	defer procFreeMemory.Call(uintptr(list))
	if *(*uint32)(list) == 0 {
		return windows.GUID{}, 0, errors.New("no Wi-Fi card")
	}
	info := (*wlanInterfaceInfo)(unsafe.Add(list, 8))
	return info.Guid, info.State, nil
}

// cardIndex finds the network interface of a Wi-Fi card.
func cardIndex(g windows.GUID) (uint32, error) {
	size := uint32(32 << 10)
	for i := 0; i < 4; i++ {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_INET, 0, 0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return 0, err
		}
		for a := first; a != nil; a = a.Next {
			if strings.EqualFold(windows.BytePtrToString(a.AdapterName), g.String()) {
				return a.IfIndex, nil
			}
		}
		break
	}
	return 0, errors.New("the Wi-Fi card has no network interface")
}

func cardState() wifiState {
	g, st, err := wlanCard()
	if err != nil {
		return wifiIdle
	}
	switch st {
	case 1: // connected
	case 5, 6, 7: // associating, discovering, authenticating
		return wifiBusy
	default:
		return wifiIdle
	}
	idx, err := cardIndex(g)
	if err != nil {
		return wifiIdle
	}
	ifc, err := net.InterfaceByIndex(int(idx))
	if err != nil {
		return wifiIdle
	}
	addrs, _ := ifc.Addrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLinkLocalUnicast() && n.IP.String() != ownIP {
			if phoneNet.Contains(n.IP) {
				return wifiUp
			}
			return wifiElse
		}
	}
	return wifiUp
}

func addrRow() (*unicastRow, error) {
	g, _, err := wlanCard()
	if err != nil {
		return nil, err
	}
	idx, err := cardIndex(g)
	if err != nil {
		return nil, err
	}
	r := &unicastRow{}
	procInitAddr.Call(uintptr(unsafe.Pointer(r)))
	r.Family = windows.AF_INET
	copy(r.IP[:], net.ParseIP(ownIP).To4())
	r.Index = idx
	r.PrefixLength = 24
	// Goes away by itself if SuperSIM is killed before it can remove it.
	r.ValidLifetime, r.PreferredLifetime = 86400, 86400
	r.DadState = 4 // IpDadStatePreferred: usable at once
	return r, nil
}

// addPhoneAddr gives the Wi-Fi card ownIP. It is not saved: the card keeps
// using DHCP, and a restart forgets the address.
func addPhoneAddr() error {
	r, err := addrRow()
	if err != nil {
		return err
	}
	c, _, _ := procCreateAddr.Call(uintptr(unsafe.Pointer(r)))
	if e := windows.Errno(c); c != 0 && e != windows.ERROR_OBJECT_ALREADY_EXISTS {
		return fmt.Errorf("set address: %w", e)
	}
	return nil
}

func removePhoneAddr() {
	if r, err := addrRow(); err == nil {
		procDeleteAddr.Call(uintptr(unsafe.Pointer(r)))
	}
}
