package assets

import "embed"

// HasADB: this build brings its own adb.
const HasADB = true

// FS holds Google's adb for macOS and the phone-side helper for each CPU.
//
//go:embed adb/darwin/adb phone/*
var FS embed.FS
