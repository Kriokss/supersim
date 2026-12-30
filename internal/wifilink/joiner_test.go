package wifilink

import (
	"testing"
	"time"
)

type fakeCard struct {
	st                      wifiState
	onWifi                  bool
	connects, adds, removes int
}

func (f *fakeCard) joiner() *joiner {
	return &joiner{
		onWifi:  func() bool { return f.onWifi },
		state:   func() wifiState { return f.st },
		connect: func(_, _ string) error { f.connects++; return nil },
		setAddr: func() error { f.adds++; f.onWifi = true; return nil },
		delAddr: func() { f.removes++; f.onWifi = false },
		calm:    func() error { return nil },
	}
}

// run calls step every 2 seconds, from second a up to second b.
func run(t *testing.T, j *joiner, a, b int) {
	t.Helper()
	for s := a; s <= b; s += 2 {
		if err := j.step("12345678", time.Unix(int64(1000+s), 0)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSlowAddressIsNotInterrupted(t *testing.T) {
	f := &fakeCard{}
	j := f.joiner()
	run(t, j, 0, 0)
	f.st = wifiUp
	run(t, j, 2, 60)
	if f.connects != 1 {
		t.Errorf("asked to join %d times, want 1", f.connects)
	}
	if f.adds != 1 {
		t.Errorf("set the address %d times, want 1", f.adds)
	}
}

func TestPhoneAddressIsPreferred(t *testing.T) {
	f := &fakeCard{}
	j := f.joiner()
	run(t, j, 0, 0)
	f.st = wifiUp
	run(t, j, 2, 8)
	f.onWifi = true
	run(t, j, 10, 40)
	if f.connects != 1 || f.adds != 0 {
		t.Errorf("connects %d adds %d, want 1 and 0", f.connects, f.adds)
	}
}

func TestJoinIsRetried(t *testing.T) {
	f := &fakeCard{}
	run(t, f.joiner(), 0, 40)
	if f.connects != 3 {
		t.Errorf("asked to join %d times in 40 s, want 3", f.connects)
	}
	f = &fakeCard{st: wifiElse}
	run(t, f.joiner(), 0, 40)
	if f.connects != 3 || f.adds != 0 {
		t.Errorf("on another Wi-Fi: connects %d adds %d, want 3 and 0", f.connects, f.adds)
	}
}

func TestOwnAddressIsReleasedWhenWifiDrops(t *testing.T) {
	f := &fakeCard{}
	j := f.joiner()
	run(t, j, 0, 0)
	f.st = wifiUp
	run(t, j, 2, 20)
	f.st = wifiIdle
	run(t, j, 40, 40)
	if f.removes != 1 || f.connects != 2 {
		t.Errorf("removes %d connects %d, want 1 and 2", f.removes, f.connects)
	}
}

func TestForceJoinsAgain(t *testing.T) {
	f := &fakeCard{}
	j := f.joiner()
	run(t, j, 0, 0)
	f.st, f.onWifi = wifiUp, true // on the Wi-Fi as far as the card knows
	run(t, j, 2, 60)
	if f.connects != 1 {
		t.Fatalf("asked %d times while joined, want 1", f.connects)
	}
	j.force()
	run(t, j, 62, 80)
	if f.connects != 2 {
		t.Errorf("asked %d times after force, want 2", f.connects)
	}
}
