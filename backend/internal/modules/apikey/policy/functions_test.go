package policy

import "testing"

func TestFunctionsScopesAreExactAndNeedLegacyPermission(t *testing.T) {
	for _, tc := range []struct {
		perms   []string
		scope   string
		allowed bool
	}{
		{[]string{"delete"}, "functions:invoke", false}, {[]string{"users:admin", "write"}, "functions:invoke", false}, {[]string{"functions:invoke"}, "functions:invoke", false}, {[]string{"functions:invoke", "read"}, "functions:invoke", false}, {[]string{"functions:invoke", "write"}, "functions:invoke", true}, {[]string{"functions:invoke", "delete"}, "functions:invoke", true}, {[]string{"functions:read-execution", "write"}, "functions:read-execution", true}, {[]string{"functions:invoke", "write"}, "functions:read-execution", false}, {[]string{"functions:*", "delete"}, "functions:invoke", false},
	} {
		if got := HasPermission(tc.perms, tc.scope); got != tc.allowed {
			t.Fatalf("scope %s permission=%v got=%v", tc.scope, tc.perms, got)
		}
	}
}
