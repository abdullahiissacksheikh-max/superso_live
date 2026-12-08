package authz

import (
	"errors"
	"fmt"
	"sort"
)

// ErrRoleSourceNotProtected reports a role-source collection that end users
// could write (self-promotion).
var ErrRoleSourceNotProtected = errors.New("ROLE_SOURCE_NOT_PROTECTED")

// RoleSourceViolation names one unprotected operation of a role source.
type RoleSourceViolation struct {
	Collection string
	Operation  string
}

// WriteRule returns the effective expression for a write operation
// (create/update/delete) of a collection, including the write fallback and
// the project default.
type WriteRule func(collection, operation string) *Expr

// CheckRoleSources verifies that every collection referenced by a role
// expression in exprs is write-protected: its effective create, update and
// delete rules may only be satisfied through role checks (or never).
func CheckRoleSources(exprs []*Expr, rule WriteRule) []RoleSourceViolation {
	seen := map[string]bool{}
	var cols []string
	for _, e := range exprs {
		for _, c := range e.RoleCollections() {
			if !seen[c] {
				seen[c] = true
				cols = append(cols, c)
			}
		}
	}
	sort.Strings(cols)
	var out []RoleSourceViolation
	for _, c := range cols {
		for _, op := range []string{"create", "update", "delete"} {
			if e := rule(c, op); e == nil || !e.RoleOnly() {
				out = append(out, RoleSourceViolation{Collection: c, Operation: op})
			}
		}
	}
	return out
}

// ViolationError turns violations into an error (nil when none).
func ViolationError(v []RoleSourceViolation) error {
	if len(v) == 0 {
		return nil
	}
	return fmt.Errorf("%w: collection %q is used as a role source, so its %s rule must be false or role-only",
		ErrRoleSourceNotProtected, v[0].Collection, v[0].Operation)
}
