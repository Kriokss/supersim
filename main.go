// SuperSIM shares an Android phone's mobile data with a computer over USB or Wi-Fi.
package main

import (
	"embed"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"supersim/internal/engine"
)

//go:embed all:frontend/dist
var assets embed.FS

// instanceID lets only one SuperSIM run at a time.
const instanceID = "supersim-6c1e0a52"

var version = "1.5.0"

func main() {
	// Linux/macOS: the same binary, started as root, makes the SuperSIM card.
	if len(os.Args) > 1 && os.Args[1] == "--tun-helper" {
		os.Exit(engine.RunHelper(os.Args[2:]))
	}

	startHidden, resume := false, false
	for _, a := range os.Args[1:] {
		if a == "--tray" {
			startHidden = true
		}
		if a == argReconnect {
			resume = true
		}
		if a == "--wait-desktop" {
			waitDesktop(2 * time.Minute)
		}
		if pid, ok := strings.CutPrefix(a, argAfterUpdate); ok {
			waitForExit(pid, quitWithin+5*time.Second)
		}
	}

	waitForQuitting(quitWithin + 3*time.Second)
	endFrozen()

	app := NewApp()
	app.resume = resume

	opts := &options.App{
		Title:            "SuperSIM",
		Width:            980,
		Height:           660,
		MinWidth:         860,
		MinHeight:        600,
		Frameless:        true,
		StartHidden:      startHidden,
		BackgroundColour: &options.RGBA{R: 22, G: 24, B: 23, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: instanceID,
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				runtime.WindowShow(app.ctx)
				runtime.WindowUnminimise(app.ctx)
			},
		},
		Bind: []interface{}{app},
	}
	platformOptions(opts)

	if err := wails.Run(opts); err != nil {
		println("Error:", err.Error())
	}
}
