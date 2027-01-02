package hotspot

import (
	"io"
	"sync"

	"supersim/internal/nl80211"
)

// wall keeps the firewall open for the running hotspot.
var wall opening

type opening struct {
	mu   sync.Mutex
	card string
	c    io.Closer
}

// set opens the firewall for card and closes it for the one before; "" only
// closes. A hotspot without the opening still runs, so an error is no reason
// to stop it: Status then shows what to do by hand.
func (o *opening) set(card string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.c != nil {
		o.c.Close()
		o.c, o.card = nil, ""
	}
	if card == "" || Firewall == nil || !ufwOn() {
		return
	}
	c, err := Firewall(card)
	if err != nil {
		Logf("hotspot: the firewall stays closed: %v", err)
		return
	}
	o.c, o.card = c, card
}

// open reports whether it is open. The helper closes it by itself when the
// hotspot ends in another way.
func (o *opening) open() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.c != nil && nl80211.IsHotspot(o.card)
}

// Quit turns off a hotspot that cannot go on without SuperSIM.
func Quit() {
	if beside() || wall.open() {
		Stop()
	}
}
