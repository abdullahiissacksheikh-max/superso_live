//go:build linux

package guestbuild

import (
	"context"
	"crypto/ed25519"
	"os"
	"time"

	"golang.org/x/sys/unix"
	"superso.io/core/internal/modules/functions/guestbridge"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func verifyNativeBuilderAssignment(ctx context.Context, raw []byte, request fnruntime.BuildRequest, p Policy) error {
	var st unix.Stat_t
	if unix.Fstat(5, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFIFO || unix.SetNonblock(5, true) != nil {
		return ErrUnavailable
	}
	unix.CloseOnExec(5)
	f := os.NewFile(5, "build-original-assignment")
	if f == nil {
		return ErrUnavailable
	}
	defer f.Close()
	if f.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
		return ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { f.Close() })
	defer stop()
	// Read the fixed-size header before allocation so the builder-specific bound
	// is applied before the generic runtime frame reader can allocate its limit.
	signed, e := readBuilderAssignment(f)
	if e != nil {
		return e
	}
	key, e := immutableFile("/superso/boot-authority.pub", ed25519.PublicKeySize)
	if e != nil {
		return ErrUnavailable
	}
	bootRaw, e := immutableFile("/superso/boot-profile.json", 24<<10)
	if e != nil {
		return ErrUnavailable
	}
	var envelope guestbridge.SignedBootProfile
	if decodeEnvelope(bootRaw, &envelope) != nil {
		return ErrPolicy
	}
	boot, e := guestbridge.VerifyBootProfile(envelope, ed25519.PublicKey(key), time.Now())
	if e != nil {
		return ErrPolicy
	}
	return verifyBuilderAssignment(signed, raw, request, p, boot, time.Now())
}
