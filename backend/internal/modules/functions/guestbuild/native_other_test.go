//go:build !linux

package guestbuild

import (
	"context"
	"errors"
	"testing"
)

func TestNonLinuxFailsBeforeSourceOrDescriptorAccess(t *testing.T) {
	if e := RunGuest(context.Background()); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
