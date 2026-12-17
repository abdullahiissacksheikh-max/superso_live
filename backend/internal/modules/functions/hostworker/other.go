//go:build !linux

package hostworker

import "context"

func Run(context.Context, string, bool) error { return denied }

// Non-Linux builds support argument validation only. There is no local Jailer fallback.
func ServeLauncher(context.Context, uint32) error { return denied }
