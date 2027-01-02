//go:build !linux

package hotspot

import (
	"errors"
	"io"
)

// Beside is only needed on Linux: Windows runs the hotspot next to another
// Wi-Fi by itself.
func Beside() bool { return false }

// Quit: the hotspot goes on without SuperSIM.
func Quit() {}

func StartBeside(string, string, func(string) (io.Closer, error), func(Info, error)) (Info, error) {
	err := errors.New("not on this system")
	return Info{State: "Unknown", Msg: err.Error()}, err
}
