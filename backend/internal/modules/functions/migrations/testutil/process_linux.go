//go:build linux

package testutil

import (
	"errors"
	"io"
	"os"
	"strconv"
	"syscall"
)

func processInspectionSupported() bool { return true }
func kernelExecutablePath(pid int) (string, error) {
	// Only used after owner validation by the Linux observation seam.
	if pid <= 1 {
		return "", errors.New("invalid proc PID")
	}
	return os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe")
}
func inspectPlatformPostmaster(pid int, expected string) (processObservation, error) {
	return observeProcPostmaster(pid, expected, uint32(os.Geteuid()), readProcBounded, os.Readlink)
}
func readProcBounded(path string, limit int) ([]byte, error) {
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, errors.New("proc read unavailable")
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() {
		return nil, errors.New("proc file type")
	}
	raw, e := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if e != nil || len(raw) > limit {
		return nil, errors.New("proc read bound")
	}
	return raw, nil
}

func controlledPostgresBin() string { return "/usr/lib/postgresql/16/bin" }
