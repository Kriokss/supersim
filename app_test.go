package main

import (
	"testing"

	"supersim/internal/engine"
)

func TestCardTaken(t *testing.T) {
	for _, c := range []struct {
		goos       string
		state      engine.State
		used, mode string
		recovering bool
		want       bool
	}{
		{"linux", engine.Connected, "wifi", "wifi", false, true},
		{"linux", engine.Connecting, "wifi", "wifi", false, true},
		{"linux", engine.Idle, "wifi", "wifi", true, true}, // between two tries after a drop
		{"linux", engine.Idle, "wifi", "wifi", false, false},
		{"linux", engine.Connected, "usb", "usb", false, false},
		{"linux", engine.Connected, "usb", "wifi", false, false}, // mode changed for the next connect
		{"windows", engine.Connected, "wifi", "wifi", false, false},
	} {
		if got := cardTaken(c.goos, engine.Status{State: c.state, Mode: c.used}, c.mode, c.recovering); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}
