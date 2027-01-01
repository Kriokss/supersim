package wifilink

import (
	"net"
	"testing"
)

func TestNMState(t *testing.T) {
	for _, c := range []struct {
		state            uint32
		onPhone, hasAddr bool
		want             wifiState
	}{
		{20, false, false, wifiIdle}, {30, false, false, wifiIdle}, {120, true, false, wifiIdle},
		{40, false, false, wifiBusy}, {50, true, false, wifiBusy}, {60, true, false, wifiBusy},
		{70, true, false, wifiUp}, {100, true, true, wifiUp},
		{70, false, false, wifiBusy}, {100, false, true, wifiElse},
	} {
		if got := nmState(c.state, c.onPhone, c.hasAddr); got != c.want {
			t.Errorf("nmState(%d, %v, %v) = %d, want %d", c.state, c.onPhone, c.hasAddr, got, c.want)
		}
	}
}

func TestNewestAccessPoint(t *testing.T) {
	if _, ok := newest(nil); ok {
		t.Error("found one in an empty list")
	}
	got, _ := newest([]accessPoint{
		{path: "/old", lastSeen: 10, strength: 90}, {path: "/weak", lastSeen: 50, strength: 20}, {path: "/new", lastSeen: 50, strength: 60},
	})
	if got.path != "/new" {
		t.Errorf("picked %s", got.path)
	}
}

func TestProfileIsForSuperSIMOnly(t *testing.T) {
	p := profile("net", "12345678", "wlan0", net.HardwareAddr{1, 2, 3, 4, 5, 6})
	if p["connection"]["autoconnect"].Value() != false {
		t.Error("the PC would join the phone by itself")
	}
	if p["802-11-wireless"]["powersave"].Value() != uint32(2) || len(p["802-11-wireless"]["bssid"].Value().([]byte)) != 6 {
		t.Error("low latency is not set")
	}
}

func TestParseGateways(t *testing.T) {
	got := parseGateways("Iface\tDestination\tGateway \tFlags\nusb0\t00000000\t8C51A10A\t0003\nusb0\t0051A10A\t00000000\t0001\nSuperSIM\t00000000\t020013AC\t0003\n")
	if len(got) != 1 || got[0] != "10.161.81.140" {
		t.Errorf("got %v", got)
	}
}
