//go:build !linux

package engine

import (
	"errors"
	"io"
)

// HotspotCard and HotspotFirewall are only needed on Linux.
func HotspotCard(string) (io.Closer, error) { return nil, errors.New("not on this system") }

func HotspotFirewall(string) (io.Closer, error) { return nil, errors.New("not on this system") }

func firewallHelper(string, string, string) int { return 2 }

func hotspotCardHelper(string, string, string) int { return 2 }

func keepForwarding() func() { return func() {} }
