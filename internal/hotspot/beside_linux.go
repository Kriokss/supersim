package hotspot

import (
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"supersim/internal/nl80211"
)

// In Wi-Fi mode the PC's card is joined to the phone. Many cards can run a
// hotspot at the same time, on a second, virtual card, as long as both are on
// one channel. Windows does this by itself; here the channel must be set.

// The phone's Wi-Fi Direct network, see wifilink.
var phoneNet = net.IPNet{IP: net.IPv4(192, 168, 49, 0).To4(), Mask: net.CIDRMask(24, 32)}

var side struct {
	sync.Mutex
	stop chan struct{} // closed to end the running one; nil: none
	done chan struct{}
}

// Beside reports whether the hotspot runs (or waits for the phone) next to
// the phone's Wi-Fi.
func Beside() bool { return beside() }

func beside() bool {
	side.Lock()
	defer side.Unlock()
	return side.stop != nil
}

func endBeside() {
	side.Lock()
	stop, done := side.stop, side.done
	side.stop, side.done = nil, nil
	side.Unlock()
	if stop != nil {
		close(stop)
		<-done
	}
}

// phoneCard is the card joined to the phone's Wi-Fi and its frequency.
func phoneCard() (card string, freq int) {
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Name == nl80211.HotspotCard || !nl80211.IsCard(i.Name) {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && phoneNet.Contains(n.IP) {
				return i.Name, nl80211.Freq(i.Name)
			}
		}
	}
	return "", 0
}

// StartBeside turns the hotspot on without taking the card from the phone.
// newCard makes the virtual card. When the phone moves to another channel or
// drops out, the hotspot goes off, so that the card can look for the phone,
// and comes back with it; changed is told each time.
func StartBeside(ssid, pass string, newCard func(card string) (io.Closer, error), changed func(Info, error)) (Info, error) {
	if err := available(); err != nil {
		return Info{State: "Unsupported", Msg: err.Error()}, err
	}
	if cur, err := Status(); err == nil && cur.State == "On" && beside() &&
		(ssid == "" || ssid == cur.SSID) && (pass == "" || pass == cur.Pass) {
		return cur, nil
	}
	endBeside()
	i, freq, vc, err := openBeside(ssid, pass, newCard)
	if vc == nil {
		return i, err
	}
	stop, done := make(chan struct{}), make(chan struct{})
	side.Lock()
	side.stop, side.done = stop, done
	side.Unlock()
	go func() {
		defer close(done)
		follow(stop, freq, vc, newCard, changed)
	}()
	return i, nil
}

// openBeside makes the card and starts the hotspot on it. vc is nil when it
// did not work; the card is gone again then.
func openBeside(ssid, pass string, newCard func(string) (io.Closer, error)) (i Info, freq int, vc io.Closer, err error) {
	no := func(hint string, err error) (Info, int, io.Closer, error) {
		i, serr := Status()
		if serr != nil {
			i = Info{State: "Unknown"}
		}
		if i.Hint = hint; err != nil {
			i.Msg = err.Error()
		}
		return i, 0, nil, err
	}
	card, freq := phoneCard()
	if card == "" || freq == 0 {
		return no("hsWifiWait", nil)
	}
	can, err := nl80211.Abilities(card)
	if err != nil {
		return no("", err)
	}
	if !can.Both {
		return no("hsWifiMode", nil)
	}
	if !can.MayUse(freq) {
		return no("hsChannel", nil)
	}
	if vc, err = newCard(card); err != nil {
		return no("", err)
	}
	if err = waitCard(nl80211.HotspotCard, 10*time.Second); err == nil {
		if i, err = turnOn(nl80211.HotspotCard, ssid, pass, freq); err == nil {
			return i, freq, vc, nil
		}
	}
	turnOff()
	vc.Close()
	return no("", err)
}

// waitCard waits until NetworkManager can use a new card.
func waitCard(card string, limit time.Duration) error {
	for end := time.Now().Add(limit); ; time.Sleep(200 * time.Millisecond) {
		// Without this it could join one of the user's own Wi-Fis first.
		_, err := nmcli("device", "set", card, "managed", "yes", "autoconnect", "no")
		if err == nil {
			st, _ := nmcli("-g", "GENERAL.STATE", "device", "show", card)
			n, _, _ := strings.Cut(st, " ")
			if s, _ := strconv.Atoi(n); s >= 30 { // disconnected, or further
				return nil
			}
		}
		if time.Now().After(end) {
			return errors.New("NetworkManager does not take the second Wi-Fi card")
		}
	}
}

var followEvery = 2 * time.Second

// follow keeps the hotspot on the phone's channel until stop closes.
func follow(stop chan struct{}, freq int, vc io.Closer, newCard func(string) (io.Closer, error), changed func(Info, error)) {
	down := func() {
		if vc != nil {
			turnOff()
			vc.Close()
			vc = nil
		}
	}
	defer down()
	f := follower{freq: freq, on: true}
	for {
		select {
		case <-stop:
			return
		case <-time.After(followEvery):
		}
		_, now := phoneCard()
		switch f.next(now) {
		case goDown:
			down()
			i, err := Status()
			i.Hint = "hsWifiWait"
			changed(i, err)
		case goUp:
			i, got, c, err := openBeside("", "", newCard)
			if c != nil {
				vc = c
				f.freq, f.on = got, true
			}
			changed(i, err)
		}
	}
}

type action int

const (
	stay action = iota
	goDown
	goUp
)

// follower decides what to do with the phone's frequency (0: not joined).
// One odd reading is not enough, and a start that fails is not repeated
// at once.
type follower struct {
	freq  int
	on    bool
	count int
	wait  int
}

func (f *follower) next(now int) action {
	if f.on {
		if now == f.freq {
			f.count = 0
			return stay
		}
		if f.count++; f.count < 2 {
			return stay
		}
		f.on, f.count, f.wait = false, 0, 2
		return goDown
	}
	if now == 0 {
		f.count, f.wait = 0, 2
		return stay
	}
	if f.count++; f.count < f.wait {
		return stay
	}
	f.count, f.wait = 0, 10
	return goUp
}
