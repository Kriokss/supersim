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
func serveInstance(*App)                {}
func waitDesktop(time.Duration)         {}
func hideToMinimise() bool              { return false }
