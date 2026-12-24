package artifactchain

import (
	"path/filepath"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// CheckStage validates a supervisor Stage against its paths and role users.
//
// Absent Stage: the previous staging supervisor. Its unit names, args and
// config bytes are unchanged, but Spool and Proofs must be exactly the
// legacy staging values /run/superso-artifact-review/{private,receipts}.
// A mis-pinned non-staging supervisor.json without Stage therefore exits
// instead of resetting the unscoped staging units.
//
// Set Stage (staging, development or production):
//   - Spool and Proofs must be exactly <root>/private and <root>/receipts of
//     one intake runtime root that serves this stage (sp.ReviewRootScope):
//     /run/superso-artifact-review-<stage>, or the unscoped
//     /run/superso-artifact-review only for staging. A Stage that differs
//     from its intake root's stage is refused.
//   - Users must name exactly the five roles with five distinct accounts.
//     Separation from the OTHER instance's accounts is not visible to one
//     supervisor; it is an enrollment check (each stage gets its own
//     accounts), and the binaries additionally bind every stage-scoped unit
//     to the signed config Stage.
func CheckStage(stage, spool, proofs string, users map[string]string) error {
	roles, e := StageRoles(stage)
	if e != nil {
		return ErrRefused
	}
	if stage == "" {
		if spool != sp.ReviewRuntimeRoot+"/private" || proofs != sp.ReviewRuntimeRoot+"/receipts" {
			return ErrRefused
		}
		return nil
	}
	root := filepath.Dir(proofs)
	if proofs != root+"/receipts" || spool != root+"/private" || !sp.ReviewRootScope(root, stage) {
		return ErrRefused
	}
	if len(users) != len(roles) {
		return ErrRefused
	}
	seen := map[string]bool{}
	for _, r := range roles {
		u, ok := users[r.Name]
		if !ok || u == "" || seen[u] {
			return ErrRefused
		}
		seen[u] = true
	}
	return nil
}
