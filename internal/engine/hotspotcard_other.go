//go:build !linux

package engine

import (
	"errors"
	"io"
)

// HotspotCard is only needed on Linux.
func HotspotCard(string) (io.Closer, error) { return nil, errors.New("not on this system") }

func hotspotCardHelper(string, string, string) int { return 2 }
