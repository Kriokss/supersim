//go:build !darwin

package main

import (
	_ "embed"
	goruntime "runtime"
	"sync"

	"fyne.io/systray"

	"supersim/internal/engine"
)

//go:embed build/tray-on.ico
var trayOn []byte

//go:embed build/tray-off.ico
var trayOff []byte

var trayText = map[string]map[string]string{
	"en": {"show": "Open SuperSIM", "connect": "Connect", "disconnect": "Disconnect",
		"hotspot": "Mobile hotspot", "quit": "Quit", "on": "SuperSIM - connected", "off": "SuperSIM - not connected"},
	"tr": {"show": "SuperSIM'i aç", "connect": "Bağlan", "disconnect": "Bağlantıyı kes",
		"hotspot": "Mobil etkin nokta", "quit": "Çıkış", "on": "SuperSIM - bağlı", "off": "SuperSIM - bağlı değil"},
}

// tray is the notification-area icon. It runs its own message loop on a
// locked OS thread, next to the Wails window loop.
type tray struct {
	mu                          sync.Mutex
	ready                       bool
	state                       engine.State
	lang                        string
	changed                     chan struct{} // wakes paint
	show, toggle, hotspot, quit *systray.MenuItem
}

func startTray(a *App) *tray {
	t := &tray{state: engine.Idle, lang: a.Settings().Language, changed: make(chan struct{}, 1)}
	go t.paint()
	go func() {
		goruntime.LockOSThread()
		systray.Run(func() { t.onReady(a) }, nil)
	}()
	return t
}

func (t *tray) onReady(a *App) {
	systray.SetIcon(trayIcon(trayOff))
	systray.SetOnTapped(a.Show)
	t.mu.Lock()
	t.show = systray.AddMenuItem("", "")
	systray.AddSeparator()
	t.toggle = systray.AddMenuItem("", "")
	t.hotspot = systray.AddMenuItem("", "")
	systray.AddSeparator()
	t.quit = systray.AddMenuItem("", "")
	t.ready = true
	t.mu.Unlock()
	t.update("", "")

	go func() {
		for {
			select {
			case <-t.show.ClickedCh:
				a.Show()
			case <-t.toggle.ClickedCh:
				a.Toggle()
			case <-t.hotspot.ClickedCh:
				go func() {
					if i, err := a.HotspotStatus(); err == nil && i.State == "On" {
						a.HotspotStop()
					} else {
						a.HotspotStart()
					}
				}()
			case <-t.quit.ClickedCh:
				a.Quit()
				return
			}
		}
	}()
}

// update shows a new state and language (empty: unchanged). It never waits
// for Windows to paint the icon, so the tunnel cannot get stuck on it.
func (t *tray) update(state engine.State, lang string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	if state != "" {
		t.state = state
	}
	if lang != "" {
		t.lang = lang
	}
	t.mu.Unlock()
	select {
	case t.changed <- struct{}{}:
	default:
	}
}

func (t *tray) paint() {
	for range t.changed {
		t.mu.Lock()
		ready, state, lang := t.ready, t.state, t.lang
		t.mu.Unlock()
		if ready {
			t.draw(state, lang)
		}
	}
}

func (t *tray) draw(state engine.State, lang string) {
	tx, ok := trayText[lang]
	if !ok {
		tx = trayText["en"]
	}
	t.show.SetTitle(tx["show"])
	t.hotspot.SetTitle(tx["hotspot"])
	t.quit.SetTitle(tx["quit"])
	switch state {
	case engine.Connected:
		systray.SetIcon(trayIcon(trayOn))
		systray.SetTooltip(tx["on"])
		t.toggle.SetTitle(tx["disconnect"])
		t.toggle.Enable()
	case engine.Idle:
		systray.SetIcon(trayIcon(trayOff))
		systray.SetTooltip(tx["off"])
		t.toggle.SetTitle(tx["connect"])
		t.toggle.Enable()
	default:
		t.toggle.Disable()
	}
}
