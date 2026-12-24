//go:build !linux

package credfile

import "os"

// Non-Linux has no systemd credentials: 0440 is never accepted.
func ownedByRoot(os.FileInfo) bool { return false }
