// Package credfile decides whether a systemd credential file is acceptable.
//
// LOOSENED CHECK (S7, stated): systemd 255 presents a LoadCredential= file of
// a User= service as mode 0440, owner root:root, inside the unit's own 0550
// /run/credentials/<unit>/ directory (access is granted to the service user by
// ACL). The artifact binaries used to require exactly 0400 (or no group bit).
// Accepted now: exactly 0400, OR exactly 0440 only when the file is owned by
// root:root AND lies directly in /run/credentials/superso-artifact-<role>.service.
// Everything else stays refused.
package credfile

import (
	"os"
	"path/filepath"
	"regexp"
)

var unitDir = regexp.MustCompile(`^/run/credentials/superso-artifact-[a-z]+[.]service$`)

// Acceptable reports whether path (already Lstat'ed as fi) may be read.
func Acceptable(path string, fi os.FileInfo) bool {
	if fi == nil || !fi.Mode().IsRegular() {
		return false
	}
	switch fi.Mode().Perm() {
	case 0o400:
		return true
	case 0o440:
		dir := filepath.Dir(path)
		return filepath.Clean(path) == path && unitDir.MatchString(dir) && ownedByRoot(fi)
	}
	return false
}
