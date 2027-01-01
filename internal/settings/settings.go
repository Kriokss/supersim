// Package settings keeps user choices in %APPDATA%\SuperSIM\settings.json,
// on Linux in ~/.config/SuperSIM/settings.json. The file is the same on both.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Settings struct {
	Language       string `json:"language"` // "en" or "tr"
	AutoConnect    bool   `json:"autoConnect"`
	AutoReconnect  bool   `json:"autoReconnect"`
	CloseToTray    bool   `json:"closeToTray"`
	BlockQUIC      bool   `json:"blockQuic"`
	Device         string `json:"device"` // preferred adb serial, empty = any
	HotspotWithTun bool   `json:"hotspotWithTun"`
	HotspotSSID    string `json:"hotspotSsid"`
	HotspotPass    string `json:"hotspotPass"`

	// Wi-Fi mode: the SuperSIM app on the phone serves the link over Wi-Fi.
	Mode     string `json:"mode"`     // "usb" (default) or "wifi"
	WifiCode string `json:"wifiCode"` // the code the phone app shows
	WifiAddr string `json:"wifiAddr"` // last phone address, tried first
}

func Default() Settings {
	return Settings{Language: "", AutoReconnect: true, CloseToTray: true, BlockQUIC: true, Mode: "usb"}
}

func path() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "SuperSIM", "settings.json")
}

func Load() Settings {
	s := Default()
	if b, err := os.ReadFile(path()); err == nil {
		json.Unmarshal(b, &s)
	}
	return s
}

func Save(s Settings) error {
	p := path()
	os.MkdirAll(filepath.Dir(p), 0o700)
	b, _ := json.MarshalIndent(s, "", "  ")
	os.Chmod(p, 0o600) // it holds the Wi-Fi code; the file may be older than this
	return os.WriteFile(p, b, 0o600)
}
