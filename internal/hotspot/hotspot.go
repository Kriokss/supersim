// Package hotspot shares the PC's connection (the SuperSIM card) over Wi-Fi:
// Windows "Mobile hotspot" on Windows, a NetworkManager hotspot on Linux.
package hotspot

import "io"

// Firewall, if set, lets the devices on card's hotspot through this PC's
// firewall until Close. Linux only; the app sets it, as it needs root.
var Firewall func(card string) (io.Closer, error)

// Logf gets what goes wrong without stopping the hotspot.
var Logf = func(string, ...any) {}

type Info struct {
	OK      bool   `json:"ok"`
	State   string `json:"state"` // On, Off, InTransition, Unknown, Unsupported
	SSID    string `json:"ssid"`
	Pass    string `json:"pass"`
	Clients int    `json:"clients"`
	Max     int    `json:"max"`
	Profile string `json:"profile"`
	Msg     string `json:"msg"`
	Hint    string `json:"hint"` // i18n key
	Both    bool   `json:"both"` // Linux: can run next to the phone's Wi-Fi
}
