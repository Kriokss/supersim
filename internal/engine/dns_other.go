//go:build !linux

package engine

// takeDNS: the card brings its own DNS server here.
func takeDNS() (restore func()) { return func() {} }
