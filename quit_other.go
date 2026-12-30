//go:build !windows

package main

import (
	"os"
	"time"
)

func markQuitting()                     {}
func waitForQuitting(time.Duration)     {}
func endFrozen()                        {}
func waitForExit(string, time.Duration) {}
func killSelf()                         { os.Exit(0) }
