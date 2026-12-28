package main

import (
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// Windows: a plain solid window; the page paints its own background.
func platformOptions(o *options.App) {
	o.Windows = &windows.Options{Theme: windows.SystemDefault}
}
