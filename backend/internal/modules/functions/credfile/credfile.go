// Package credfile decides whether a systemd credential file is acceptable.
//
// LOOSENED CHECK (S7, stated): systemd 255 presents a LoadCredential= file of
// a User= service as mode 0440, owner root:root, inside the unit's own 0550
// /run/credentials/<unit>/ directory (access is granted to the service user by
// ACL). The artifact binaries used to require exactly 0400 (or no group bit).
// Accepted now: exactly 0400, OR exactly 0440 only when the file is owned by
// root:root AND lies directly in /run/credentials/superso-artifact-<role>.service
// or its stage-scoped sibling superso-artifact-<role>-<stage>.service, where
// <stage> is staging, development or production. Everything else stays refused.
package credfile

import (
	"os"
	"path/filepath"
	"regexp"
)

var unitDir = regexp.MustCompile(`^/run/credentials/superso-artifact-([a-z]+)(-(staging|development|production))?[.]service$`)

// Unit parses a systemd CREDENTIALS_DIRECTORY of the artifact review chain.
// It returns the fixed role and the stage suffix ("" for the unscoped
// staging-default unit name). Anything that is not exactly
// /run/credentials/superso-artifact-<role>[-<stage>].service is refused.
func Unit(dir string) (role, stage string, ok bool) {
	if filepath.Clean(dir) != dir {
		return "", "", false
	}
	m := unitDir.FindStringSubmatch(dir)
	if m == nil {
		return "", "", false
	}
	return m[1], m[3], true
}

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
