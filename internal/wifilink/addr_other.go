//go:build !windows

package wifilink

// Elsewhere joinOS waits until the network is ready, address included.
const ownIP = ""

func cardState() wifiState { return wifiIdle }
func addPhoneAddr() error  { return nil }
func removePhoneAddr()     {}
