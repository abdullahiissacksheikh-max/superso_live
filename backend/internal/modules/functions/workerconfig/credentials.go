//go:build linux || darwin

package workerconfig

import (
	"errors"
	"io"
	"os"
	"syscall"
)

const roleCredentialMaxBytes = 64 << 10

var errRoleCredential = errors.New("role credential unavailable")

// readRoleCredential accepts only a trusted, already-opened private directory.
// It never discovers a credential location, opens an ambient path, chooses a
// role, parses a secret or grants authority. The trusted caller owns root's
// lifetime and must not close it concurrently. On success the caller owns the
// returned bytes and must clear them after use, without logging them.
// Unix-only: no insecure special-file/symlink portability fallback is supplied.
func readRoleCredential(root *os.Root, name string, expectedUID uint32, maxBytes int) ([]byte, error) {
	// #nosec G115 -- effective UID is never negative
	if root == nil || !simpleRoleCredentialName(name) || maxBytes < 1 || maxBytes > roleCredentialMaxBytes || expectedUID != uint32(os.Geteuid()) {
		return nil, errRoleCredential
	}
	directory, err := root.Stat(".")
	if err != nil || !privateCredentialDirectory(directory, expectedUID) {
		return nil, errRoleCredential
	}
	// Deny pre-existing aliases/devices/FIFOs before opening them at all. The
	// descriptor check below also binds the opened inode to this observation;
	// NOFOLLOW/NONBLOCK remain required against replacement between checks.
	preopen, err := root.Lstat(name)
	if err != nil || !privateCredentialFile(preopen, expectedUID, maxBytes) {
		return nil, errRoleCredential
	}
	// os.Root confines name resolution. NOFOLLOW denies the final symlink and
	// NONBLOCK prevents a FIFO from blocking before its descriptor type is known.
	file, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, errRoleCredential
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil || !privateCredentialFile(before, expectedUID, maxBytes) || !os.SameFile(preopen, before) || preopen.Size() != before.Size() || preopen.Mode() != before.Mode() || !preopen.ModTime().Equal(before.ModTime()) {
		return nil, errRoleCredential
	}
	// Allocate only after descriptor type/owner/mode/size validation. Keep the
	// entire allocation owned, so failure clears even the overflow sentinel byte.
	buffer := make([]byte, maxBytes+1)
	n, readErr := io.ReadFull(file, buffer)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		clear(buffer)
		return nil, errRoleCredential
	}
	after, statErr := file.Stat()
	current, pathErr := root.Lstat(name)
	directoryAfter, dirErr := root.Stat(".")
	if n < 1 || n > maxBytes || int64(n) != before.Size() || statErr != nil || pathErr != nil || dirErr != nil || !privateCredentialFile(after, expectedUID, maxBytes) || !privateCredentialFile(current, expectedUID, maxBytes) || !os.SameFile(before, after) || !os.SameFile(before, current) || before.Size() != after.Size() || before.Size() != current.Size() || !before.ModTime().Equal(after.ModTime()) || !before.ModTime().Equal(current.ModTime()) || before.Mode() != after.Mode() || before.Mode() != current.Mode() || !privateCredentialDirectory(directoryAfter, expectedUID) || !os.SameFile(directory, directoryAfter) {
		clear(buffer)
		return nil, errRoleCredential
	}
	return buffer[:n:n], nil
}

func simpleRoleCredentialName(name string) bool {
	if len(name) < 1 || len(name) > 64 || name == "." || name == ".." {
		return false
	}
	for _, c := range []byte(name) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func privateCredentialDirectory(info os.FileInfo, uid uint32) bool {
	if info == nil {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uid && info.IsDir() && info.Mode().Perm() == 0700 && info.Mode()&(os.ModeSymlink|os.ModeSetuid|os.ModeSetgid|os.ModeSticky) == 0
}

func privateCredentialFile(info os.FileInfo, uid uint32, limit int) bool {
	if info == nil {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	mode := info.Mode()
	return ok && stat.Uid == uid && stat.Nlink == 1 && mode.IsRegular() && (mode.Perm() == 0400 || mode.Perm() == 0600) && mode&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) == 0 && info.Size() > 0 && info.Size() <= int64(limit)
}
