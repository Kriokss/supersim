package wifilink

import (
	"errors"
	"net"
	"time"

	"supersim/internal/wire"
)

// phoneNet is the network of every Android Wi-Fi Direct group: the phone is
// always 192.168.49.1 in it.
var phoneNet = net.IPNet{IP: net.IPv4(192, 168, 49, 0).To4(), Mask: net.CIDRMask(24, 32)}

const phoneIP = "192.168.49.1"

// OnPhoneWifi reports whether this PC has an address in the phone's Wi-Fi.
func OnPhoneWifi() bool {
	addrs, _ := net.InterfaceAddrs()
	return hasPhoneAddr(addrs)
}

func hasPhoneAddr(addrs []net.Addr) bool {
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && phoneNet.Contains(n.IP) {
			return true
		}
	}
	return false
}

// Rejoin brings the PC onto the phone's Wi-Fi, unless it is on it. Call it
// again and again until OnPhoneWifi: it does not disturb a join that is
// still going on.
func Rejoin(code string) error {
	if !validCode(code) {
		return ErrNoWifi
	}
	return join.step(code, time.Now())
}

// ForceRejoin makes the next Rejoin ask for the phone's Wi-Fi again even if
// the PC seems to be on it.
func ForceRejoin() { join.force() }

// OnOtherWifi reports whether the PC is on a working Wi-Fi that is not the
// phone's: joining the phone would take that one away.
func OnOtherWifi() bool { return cardState() == wifiElse }

// SilentFor is how long the phone may stay silent on a joined Wi-Fi before
// the PC joins it again.
const SilentFor = 12 * time.Second

// ErrNoWifi means the PC could not join the phone's Wi-Fi.
var ErrNoWifi = errors.New("phone Wi-Fi not joined")

// validCode reports whether code can be a Wi-Fi password: the phone app
// uses it as one, so it must be 8 digits.
func validCode(code string) bool {
	if len(code) != wire.CodeLen {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// JoinAndFind joins the phone's Wi-Fi (named wire.WifiSSID, password =
// code) and waits up to wait for the phone app to answer discovery.
// It retries the join while waiting: right after the phone opens its
// Wi-Fi, the PC may not have seen it in a scan yet.
// A close of abort stops it at once.
func JoinAndFind(code string, wait time.Duration, abort <-chan struct{}, logf func(string, ...any)) ([]Phone, error) {
	if !validCode(code) {
		return nil, ErrNoWifi
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	join.reset(logf)
	defer join.quiet()
	lastErr, logged := ErrNoWifi, ""
	var silent time.Time // joined with an address, but no answer since
	for end := time.Now().Add(wait); time.Now().Before(end); {
		if err := Rejoin(code); err != nil {
			lastErr, silent = err, time.Time{}
		} else {
			if ps, err := Discover(1500 * time.Millisecond); err == nil && len(ps) > 0 {
				return ps, nil
			}
			switch {
			case OnPhoneWifi():
				lastErr = errors.New("joined, but no answer from the phone app")
				if silent.IsZero() {
					silent = time.Now()
				} else if time.Since(silent) > SilentFor {
					silent = time.Time{}
					logf("wifi join: the phone stays silent, joining again")
					join.force()
				}
			case join.isUp():
				lastErr = errors.New("joined, but the phone gave no address yet")
			default:
				lastErr = errors.New("the phone's Wi-Fi is not in reach, or the code is wrong")
			}
		}
		if m := lastErr.Error(); m != logged {
			logged = m
			logf("wifi join: %v", lastErr)
		}
		if !sleep(500*time.Millisecond, abort) {
			return nil, errAborted
		}
	}
	return nil, lastErr
}

var errAborted = errors.New("cancelled")

// sleep waits d; it returns false when abort closes first.
func sleep(d time.Duration, abort <-chan struct{}) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-abort:
		return false
	}
}
