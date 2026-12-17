//go:build linux

package guestbuild

import (
	"context"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

func nativeAssignment(ctx context.Context) ([]byte, error) {
	var st unix.Stat_t
	if unix.Fstat(5, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFIFO || unix.SetNonblock(5, true) != nil {
		return nil, ErrUnavailable
	}
	unix.CloseOnExec(5)
	f := os.NewFile(5, "build-original-assignment")
	if f == nil {
		return nil, ErrUnavailable
	}
	defer f.Close()
	if f.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
		return nil, ErrUnavailable
	}
	stop := context.AfterFunc(ctx, func() { f.Close() })
	defer stop()
	// Read the fixed-size header before allocation so the builder-specific bound
	// is applied before the generic runtime frame reader can allocate its limit.
	return readBuilderAssignment(f)
}
