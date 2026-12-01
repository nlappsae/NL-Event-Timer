package main

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// capLog is the log file. It never grows past maxSize: when full, the
// current file becomes "<name>.old" and a fresh one is started, even while
// the app keeps running.
type capLog struct {
	mu      sync.Mutex
	path    string
	f       *os.File
	size    int64
	maxSize int64
}

const logMaxSize = 512 * 1024

func openCapLog(path string, maxSize int64) (*capLog, error) {
	c := &capLog{path: path, maxSize: maxSize}
	if err := c.open(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *capLog) open() error {
	f, err := os.OpenFile(c.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	c.f, c.size = f, 0
	if fi, err := f.Stat(); err == nil {
		c.size = fi.Size()
	}
	return nil
}

func (c *capLog) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.f == nil {
		return len(p), nil
	}
	if c.size+int64(len(p)) > c.maxSize {
		c.f.Close()
		_ = os.Remove(c.path + ".old")
		_ = os.Rename(c.path, c.path+".old")
		if err := c.open(); err != nil {
			c.f = nil
			return len(p), nil // logging must never break the app
		}
	}
	n, _ := c.f.Write(p)
	c.size += int64(n)
	return len(p), nil
}

// logEvery logs a message at most once per interval for a given key. If the
// same thing keeps happening (a dead screen can report an error 40 times a
// second) the repeats are counted, not written.
var (
	logEveryMu sync.Mutex
	logEveryAt = map[string]*logEveryEntry{}
)

type logEveryEntry struct {
	last       time.Time
	suppressed int
}

func logEvery(key string, interval time.Duration, format string, args ...any) {
	logEveryMu.Lock()
	en := logEveryAt[key]
	if en == nil {
		if len(logEveryAt) > 500 { // never let the table itself grow forever
			logEveryAt = map[string]*logEveryEntry{}
		}
		en = &logEveryEntry{}
		logEveryAt[key] = en
	}
	if !en.last.IsZero() && time.Since(en.last) < interval {
		en.suppressed++
		logEveryMu.Unlock()
		return
	}
	n := en.suppressed
	en.suppressed, en.last = 0, time.Now()
	logEveryMu.Unlock()
	msg := fmt.Sprintf(format, args...)
	if n > 0 {
		msg += fmt.Sprintf(" (%d similar not shown)", n)
	}
	log.Print(msg)
}
