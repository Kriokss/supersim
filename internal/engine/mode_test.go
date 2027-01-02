package engine

import "testing"

// The app decides by it whether the hotspot may take the Wi-Fi card.
func TestStatusHasMode(t *testing.T) {
	var seen []string
	e := &Engine{status: Status{State: Idle}}
	e.OnStatus = func(s Status) {
		if s.State == Connecting && s.Mode != "" {
			seen = append(seen, s.Mode)
		}
	}
	e.ConnectWifi("", "", false) // no code: ends before the network
	if len(seen) == 0 || seen[0] != "wifi" {
		t.Errorf("connecting over Wi-Fi reports %v", seen)
	}
	if s := e.Status(); s.State != Idle || s.Mode != "" {
		t.Errorf("after it failed: %+v", s)
	}
}
