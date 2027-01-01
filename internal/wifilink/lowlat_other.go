//go:build !windows

package wifilink

// LowLatency and Normal only do something on Windows. On Linux the profile
// joinOS makes does the same for as long as the PC is on the phone's Wi-Fi.
func LowLatency() error { return nil }
func Normal()           {}
