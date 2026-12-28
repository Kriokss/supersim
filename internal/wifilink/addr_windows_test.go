package wifilink

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The row is passed to Windows as is: its layout must be right.
func TestUnicastRowLayout(t *testing.T) {
	var r unicastRow
	var w windows.MibUnicastIpAddressRow
	if unsafe.Sizeof(r) != unsafe.Sizeof(w) ||
		unsafe.Offsetof(r.Index) != unsafe.Offsetof(w.InterfaceIndex) ||
		unsafe.Offsetof(r.ValidLifetime) != unsafe.Offsetof(w.ValidLifetime) ||
		unsafe.Offsetof(r.DadState) != unsafe.Offsetof(w.DadState) {
		t.Error("unicastRow does not match MIB_UNICASTIPADDRESS_ROW")
	}
}

func TestCardLookup(t *testing.T) {
	g, st, err := wlanCard()
	if err != nil {
		t.Skip(err)
	}
	idx, err := cardIndex(g)
	t.Logf("card state %d, index %d (%v), cardState %d", st, idx, err, cardState())
}
