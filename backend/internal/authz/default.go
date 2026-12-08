package authz

import "sync/atomic"

var defaultChecker atomic.Pointer[Checker]

// SetDefault installs the process-wide policy checker (cmd/api wiring).
func SetDefault(c *Checker) { defaultChecker.Store(c) }

// Default returns the process-wide checker, or nil when none is installed
// (then policy-gated operations fail closed).
func Default() *Checker { return defaultChecker.Load() }
