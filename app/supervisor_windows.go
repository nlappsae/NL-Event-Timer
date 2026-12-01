//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// NL Event Timer normally runs as two processes of the same exe. The first one
// (the supervisor) does nothing but start the second (the app) and wait.
// If the app ever dies from a crash, the supervisor starts it again within
// a second, and the saved run state puts the countdown back where it was.
//
// Start the exe with --single to switch this off and run as one process.

// supLog appends one line to the log without keeping the file open, so the
// app process stays free to rotate it.
func supLog(format string, args ...any) {
	p := filepath.Join(filepath.Dir(NewStore().Path()), logFileName)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s supervisor: %s\r\n", time.Now().Format("2006/01/02 15:04:05.000000"), fmt.Sprintf(format, args...))
}

// supervise runs the supervisor loop. It returns false if this process
// should run the app itself (it is the app process, supervision is switched
// off, or the app process could not be started), and true when the
// supervisor's work is finished.
func supervise() bool {
	if hasArg(appFlag) || hasArg(singleFlag) || os.Getenv("NLTIMER_SINGLE") != "" {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	args := append([]string{appFlag}, os.Args[1:]...)
	var restarts []time.Time
	for first := true; ; first = false {
		cmd := exec.Command(exe, args...)
		if err := cmd.Start(); err != nil {
			supLog("could not start the app process: %v", err)
			if first {
				return false // fall back to running everything in this process
			}
			messageBox(0, "NL Event Timer stopped and could not be restarted.\n\n"+err.Error(), "NL Event Timer", mbOK|mbIconError)
			return true
		}
		code := 0
		if err := cmd.Wait(); err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				code = ee.ExitCode()
			} else {
				supLog("lost track of the app process: %v", err)
				return true
			}
		}
		if !isCrashExit(code) {
			return true
		}
		now := time.Now()
		kept := restarts[:0]
		for _, t := range restarts {
			if now.Sub(t) < restartWindow {
				kept = append(kept, t)
			}
		}
		restarts = append(kept, now)
		if len(restarts) > maxRestarts {
			supLog("the app stopped %d times in %s (last exit code %#x); giving up", len(restarts), restartWindow, uint32(code))
			messageBox(0, "NL Event Timer keeps stopping unexpectedly, so it was not restarted again.\n\n"+
				"Details are in \""+logFileName+"\" next to the settings file.", "NL Event Timer", mbOK|mbIconError)
			return true
		}
		supLog("the app stopped unexpectedly (exit code %#x); restarting it (%d of %d)", uint32(code), len(restarts), maxRestarts)
		time.Sleep(400 * time.Millisecond)
	}
}
