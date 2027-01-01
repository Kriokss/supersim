//go:build !systemadb

package assets

import "embed"

// HasADB: this build brings its own adb.
const HasADB = true

// FS holds Google's adb for Linux and the phone-side helper for each CPU.
//
//go:embed adb/linux/adb phone/*
var FS embed.FS
