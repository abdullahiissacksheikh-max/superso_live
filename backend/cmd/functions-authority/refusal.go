package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sync"
	"time"
)

// P12: a refusal still closes the connection with no reply, so a client only
// ever sees a generic failure. The operator log (stderr, journald) receives a
// typed, non-secret reason: a fixed code plus the request purpose, never a
// subject, binding, ticket, path or key material.
type refusal struct{ reason string }

func (r refusal) Error() string        { return "denied: " + r.reason }
func (r refusal) Is(target error) bool { return target == denied }

func refuse(reason string) error { return refusal{reason} }

func reasonOf(e error) string {
	var r refusal
	if errors.As(e, &r) {
		return r.reason
	}
	return ""
}

// refusalNote is shared by one connection's copies of config; the first noted
// reason (the root cause) wins.
type refusalNote struct {
	mu     sync.Mutex
	reason string
}

func (c config) note(reason string) {
	if c.why == nil || reason == "" {
		return
	}
	c.why.mu.Lock()
	if c.why.reason == "" {
		c.why.reason = reason
	}
	c.why.mu.Unlock()
}

var (
	refusalWord = regexp.MustCompile(`^[a-z][a-z0-9:-]{0,63}$`)
	refusalLog  = struct {
		sync.Mutex
		out  io.Writer
		last map[string]time.Time
		held map[string]int
	}{out: os.Stderr, last: map[string]time.Time{}, held: map[string]int{}}
)

// refusalInterval bounds the log to one line per purpose and reason in each
// window; suppressed repeats are counted on the next line.
const refusalInterval = 10 * time.Second

func logRefusal(purpose, reason string) {
	if !refusalWord.MatchString(purpose) {
		purpose = "invalid"
	}
	if reason == "" {
		reason = "denied"
	}
	if !refusalWord.MatchString(reason) {
		reason = "invalid"
	}
	key := purpose + " " + reason
	now := time.Now()
	refusalLog.Lock()
	defer refusalLog.Unlock()
	if last, ok := refusalLog.last[key]; ok && now.Sub(last) < refusalInterval {
		refusalLog.held[key]++
		return
	}
	if len(refusalLog.last) > 4096 {
		refusalLog.last, refusalLog.held = map[string]time.Time{}, map[string]int{}
	}
	refusalLog.last[key] = now
	fmt.Fprintf(refusalLog.out, "functions-authority refused purpose=%s reason=%s suppressed=%d\n", purpose, reason, refusalLog.held[key])
	refusalLog.held[key] = 0
}
