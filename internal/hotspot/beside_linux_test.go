package hotspot

import "testing"

func TestChannel(t *testing.T) {
	for freq, want := range map[int][2]string{
		2412: {"bg", "1"}, 2472: {"bg", "13"}, 2484: {"bg", "14"}, 5180: {"a", "36"}, 5745: {"a", "149"}, 5825: {"a", "165"}, 0: {"", ""},
	} {
		if b, c := channel(freq); b != want[0] || c != want[1] {
			t.Errorf("%d: %s %s", freq, b, c)
		}
	}
}

func TestFollowPhone(t *testing.T) {
	f := follower{freq: 5745, on: true}
	step := func(now int, want action) {
		t.Helper()
		if got := f.next(now); got != want {
			t.Fatalf("at %d: got %v, want %v (%+v)", now, got, want, f)
		}
	}
	step(5745, stay)
	step(0, stay) // one odd reading
	step(5745, stay)
	step(0, stay)
	step(0, goDown) // the phone is gone
	step(0, stay)
	step(5180, stay)
	step(5180, goUp) // back, on another channel
	// That start failed: f.on is still false.
	for i := 0; i < 9; i++ {
		step(5180, stay)
	}
	step(5180, goUp)
	f.freq, f.on = 5180, true
	step(5180, stay)
	step(5745, stay)
	step(5745, goDown) // moved without dropping
}
