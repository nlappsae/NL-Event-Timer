package main

import (
	"os"
	"time"
)

const (
	appFlag    = "--app"
	singleFlag = "--single"

	exitPanic = 3 // the app caught an unexpected error and asked to be restarted

	maxRestarts   = 5
	restartWindow = 10 * time.Minute
)

func hasArg(flag string) bool {
	for _, a := range os.Args[1:] {
		if a == flag {
			return true
		}
	}
	return false
}

// isCrashExit tells a crash from a normal end. Exit code 0 is a normal
// quit and 1 is what "End task" in Task Manager produces; neither restarts.
func isCrashExit(code int) bool {
	c := uint32(code)
	switch c {
	case 2, exitPanic: // Go runtime fatal error, or our own panic handler
		return true
	case 0xC000013A, 0xC0000142: // closed by Windows at sign-out or shutdown
		return false
	}
	return c >= 0xC0000000 // Windows exception codes (access violation, …)
}
