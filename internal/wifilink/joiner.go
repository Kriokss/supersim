package wifilink

import (
	"sync"
	"time"

	"supersim/internal/wire"
)

// wifiState is what the PC's Wi-Fi card is doing.
type wifiState int

const (
	wifiIdle wifiState = iota // not on a Wi-Fi
	wifiBusy                  // looking for one or logging in
	wifiUp                    // on a Wi-Fi, but without an IPv4 address
	wifiElse                  // on another network, with an address
)

const (
	joinPatience = 15 * time.Second // a join that did not get through is asked again after this
	joinSettle   = 5 * time.Second  // the card may still report its old state this long
	addrPatience = 6 * time.Second  // then the PC takes an address itself
)

// joiner brings the PC onto the phone's Wi-Fi step by step. Asking Windows
// to connect again drops a running connection, and with it the wait for an
// address. Some phones and cards need up to a minute for that address (the
// phone answers, the PC does not hear it), so a join that got through is left
// alone, and when no address comes the PC sets one itself: the phone is
// always 192.168.49.1/24.
type joiner struct {
	mu      sync.Mutex
	asked   time.Time // last connect request
	upSince time.Time // on the Wi-Fi without an address since
	ownAddr bool      // we set the address
	forced  bool      // ask again even though the card says it is joined
	logf    func(string, ...any)

	// The system calls, replaced in tests.
	onWifi  func() bool
	state   func() wifiState
	connect func(ssid, pass string) error
	setAddr func() error
	delAddr func()
	calm    func() error
}

var join = &joiner{
	onWifi: OnPhoneWifi, state: cardState, connect: joinOS,
	setAddr: addPhoneAddr, delAddr: removePhoneAddr, calm: LowLatency,
}

func (j *joiner) log(format string, a ...any) {
	if j.logf != nil {
		j.logf(format, a...)
	}
}

// reset forgets earlier joins: the next step asks for a new one.
func (j *joiner) reset(logf func(string, ...any)) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.asked, j.upSince, j.forced, j.logf = time.Time{}, time.Time{}, false, logf
}

// force makes the next step ask for the Wi-Fi again even when the card says
// it is on it: after the phone went out of reach the card can keep the old
// connection and address while nothing gets through.
func (j *joiner) force() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.forced = true
}

func (j *joiner) quiet() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.logf = nil
}

func (j *joiner) isUp() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return !j.upSince.IsZero()
}

func (j *joiner) step(code string, now time.Time) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.forced {
		j.release()
		if err := j.connect(wire.WifiSSID, code); err != nil {
			return err
		}
		j.forced, j.asked, j.upSince = false, now, time.Time{}
		return nil
	}
	if j.ownAddr {
		if j.state() == wifiUp {
			return nil
		}
		j.release() // it stays on the card when the Wi-Fi is gone
	}
	if j.onWifi() {
		j.upSince = time.Time{}
		return nil
	}

	st, age := j.state(), now.Sub(j.asked)
	if !j.asked.IsZero() {
		if age < joinSettle {
			return nil
		}
		if st == wifiUp {
			if j.upSince.IsZero() {
				j.upSince = now
				j.calm() // a card that scans other channels misses the phone's answer
				j.log("wifi join: on the phone's Wi-Fi, waiting for an address")
				return nil
			}
			if now.Sub(j.upSince) < addrPatience {
				return nil
			}
			if err := j.setAddr(); err != nil {
				return err
			}
			j.ownAddr, j.upSince = true, time.Time{}
			j.log("wifi join: no address from the phone, using %s", ownIP)
			return nil
		}
		j.upSince = time.Time{}
		if age < joinPatience {
			return nil
		}
	}
	if err := j.connect(wire.WifiSSID, code); err != nil {
		return err
	}
	j.asked, j.upSince = now, time.Time{}
	return nil
}

func (j *joiner) release() {
	if j.ownAddr {
		j.delAddr()
		j.ownAddr = false
	}
}

// Release takes back the address the PC set itself, if any.
func Release() {
	join.mu.Lock()
	defer join.mu.Unlock()
	join.release()
}
