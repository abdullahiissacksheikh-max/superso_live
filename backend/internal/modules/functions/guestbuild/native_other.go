//go:build !linux

package guestbuild

import "context"

// Non-Linux never opens descriptors/source paths or executes a command.
func RunGuest(context.Context) error { return ErrUnavailable }
