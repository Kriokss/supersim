//go:build systemadb

package assets

import "embed"

// HasADB: this build uses the adb of the system (Arch: android-tools).
const HasADB = false

// FS holds the phone-side helper for each CPU.
//
//go:embed phone/*
var FS embed.FS
