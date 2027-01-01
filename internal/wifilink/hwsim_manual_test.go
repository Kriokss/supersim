//go:build manual && linux

// Joining with the real NetworkManager, on two simulated Wi-Fi cards:
// packaging/linux/test-wifi.sh
package wifilink

import (
	"net"
	"os"
	"testing"
	"time"

	"supersim/internal/phonesrv"
	"supersim/internal/wire"
)

func TestJoinSimulatedPhone(t *testing.T) {
	onlyCard = os.Getenv("WIFI_CLIENT")
	if onlyCard == "" {
		t.Skip("run packaging/linux/test-wifi.sh")
	}
	wantOwn := os.Getenv("NO_DHCP") != ""
	pc, err := net.ListenPacket("udp4", ":47102")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if !wantOwn {
		go phonesrv.Answer(pc, wire.WifiPort, "simulated")
	}
	if _, err := JoinAndFind("12345670", 4*time.Second, nil, t.Logf); err == nil && !wantOwn {
		t.Log("the phone answered although the code is wrong: both cards are in this PC")
	}
	time.Sleep(2 * time.Second)
	if st := cardState(); st == wifiUp {
		t.Errorf("joined with a wrong code")
	}
	join.reset(t.Logf)
	t0, logged := time.Now(), ""
	for !OnPhoneWifiCard() && time.Since(t0) < 30*time.Second {
		if err := Rejoin("12345678"); err != nil {
			if err.Error() != logged {
				logged = err.Error()
				t.Log(err)
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !OnPhoneWifiCard() {
		t.Fatalf("no address after %v, state %d", time.Since(t0), cardState())
	}
	t.Logf("address after %v, set by ourselves: %v", time.Since(t0).Round(time.Second), join.ownAddr)
	if join.ownAddr != wantOwn {
		t.Errorf("own address: %v, want %v", join.ownAddr, wantOwn)
	}
	if cardState() != wifiUp || OnOtherWifi() {
		t.Errorf("state %d", cardState())
	}
	Release()
	time.Sleep(time.Second)
	if wantOwn && OnPhoneWifiCard() {
		t.Error("our address is still on the card")
	}
}

// OnPhoneWifiCard looks at the client card only: the simulated phone is in
// this PC too and has an address of the same network.
func OnPhoneWifiCard() bool {
	ifc, err := net.InterfaceByName(onlyCard)
	if err != nil {
		return false
	}
	addrs, _ := ifc.Addrs()
	return hasPhoneAddr(addrs)
}

func init() {
	if os.Getenv("WIFI_CLIENT") != "" {
		join.onWifi = OnPhoneWifiCard
	}
}
