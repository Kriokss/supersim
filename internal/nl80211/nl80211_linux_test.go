package nl80211

import (
	"testing"

	"github.com/mdlayher/netlink"
)

func nest(t *testing.T, as ...netlink.Attribute) []byte {
	b, err := netlink.MarshalAttributes(as)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAllowsBoth(t *testing.T) {
	limit := func(max uint32, types ...uint16) netlink.Attribute {
		var ts []netlink.Attribute
		for _, x := range types {
			ts = append(ts, attr(x, nil))
		}
		return attr(1, nest(t, num(1, max), attr(2, nest(t, ts...))))
	}
	combo := func(total uint32, ls ...netlink.Attribute) []byte {
		return nest(t, attr(1, nest(t, ls...)), num(2, total), num(4, 1))
	}
	for name, c := range map[string]struct {
		combo []byte
		want  bool
	}{
		"MT7921, normal":       {combo(3, limit(2, 2, 8), limit(1, 3), limit(1, 10)), true},
		"MT7921, Wi-Fi Direct": {combo(3, limit(2, 2, 8), limit(1, 9), limit(1, 10)), false},
		"one of either":        {combo(2, limit(1, 2, 3)), false},
		"two of either":        {combo(2, limit(2, 2, 3)), true},
		"only one at a time":   {combo(1, limit(1, 2), limit(1, 3)), false},
	} {
		if got := allowsBoth(c.combo); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestHelperRefuses(t *testing.T) {
	for _, card := range []string{"", "lo", HotspotCard, "../../etc", "no-such-card"} {
		if AddHotspotCard(card) == nil {
			t.Errorf("made a hotspot card on %q", card)
		}
	}
}
