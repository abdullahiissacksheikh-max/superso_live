//go:build linux

package guestbridge

import (
	"context"
	"os"

	"golang.org/x/sys/unix"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// Plaintext source exists only in the fresh, bounded guest scratch disk. This
// stager cannot be configured with host/caller paths and never extracts archives.
type guestSourceStager struct{}
type guestSourceStage struct {
	file          *os.File
	root          int
	inode, device uint64
	closed        bool
}

func (guestSourceStager) Begin(ctx context.Context, r fnruntime.BuildRequest) (sourceStage, error) {
	if ctx.Err() != nil || r.SourceSizeBytes <= 0 || r.SourceSizeBytes > 10<<20 {
		return nil, ErrUnavailable
	}
	p, e := guestBoot()
	if e != nil || p.Kind != "build" {
		return nil, ErrUnavailable
	}
	root, e := openDirectory("/workspace")
	if e != nil {
		return nil, ErrUnavailable
	}
	var st unix.Stat_t
	if unix.Fstat(root, &st) != nil || st.Uid != 10000 || st.Mode&0022 != 0 {
		unix.Close(root)
		return nil, ErrUnavailable
	}
	fd, e := unix.Openat(root, "source.zip", unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if e != nil {
		unix.Close(root)
		return nil, ErrUnavailable
	}
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 || st.Uid != 10000 {
		unix.Close(fd)
		unix.Close(root)
		return nil, ErrUnavailable
	}
	return &guestSourceStage{file: os.NewFile(uintptr(fd), "guest-source.zip"), root: root, inode: st.Ino, device: uint64(st.Dev)}, nil
}
func (s *guestSourceStage) Write(b []byte) (int, error) { return s.file.Write(b) }
func (s *guestSourceStage) Seal(ctx context.Context) error {
	if ctx.Err() != nil {
		return ErrUnavailable
	}
	if s.file.Sync() != nil {
		return ErrUnavailable
	}
	if s.file.Close() != nil {
		return ErrUnavailable
	}
	if unix.Fsync(s.root) != nil {
		return ErrUnavailable
	}
	// Receiver performs its final deadline check before release. Keep the root
	// descriptor/inode available so a late seal can still abort its own file.
	if ctx.Err() != nil {
		return ErrUnavailable
	}
	return nil
}
func (s *guestSourceStage) Abort(context.Context) error {
	if s.closed {
		return nil
	}
	_ = s.file.Close()
	defer unix.Close(s.root)
	s.closed = true
	var st unix.Stat_t
	if e := unix.Fstatat(s.root, "source.zip", &st, unix.AT_SYMLINK_NOFOLLOW); e == unix.ENOENT {
		return nil
	} else if e != nil || st.Ino != s.inode || uint64(st.Dev) != s.device || st.Mode&unix.S_IFMT != unix.S_IFREG {
		return ErrUnavailable
	}
	if unix.Unlinkat(s.root, "source.zip", 0) != nil || unix.Fsync(s.root) != nil {
		return ErrUnavailable
	}
	return nil
}

func (s *guestSourceStage) release() {
	if !s.closed {
		_ = unix.Close(s.root)
		s.closed = true
	}
}
