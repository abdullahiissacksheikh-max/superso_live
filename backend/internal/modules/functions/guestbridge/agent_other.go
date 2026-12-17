//go:build !linux

package guestbridge

import "context"

func RunGuest(context.Context) error { return ErrUnavailable }
