# OPS-04/05 local VCS qualification

Executor: ops_vcs_qualification specialist. Date: 7 December 2026, Africa/Nairobi. Installed bd 1.3.4 and jj 0.48.0. Scope: ignored disposable fixtures in .run/ops-readiness/vcs; synthetic content only. No authoritative Git metadata, global configuration, credential, provider, network or production writes.

## Isolation

Every functional command used sandbox-exec with network denied and all file writes denied except the disposable fixture root and /dev/null. HOME, TMPDIR and JJ_CONFIG pointed inside the fixture; DO_NOT_TRACK=1 and CI=true. Installed help was inspected first. Raw synthetic command outcomes remain in ignored qualification-final.json and bd-workflow.json under the fixture root.

Initial profile omitted /dev/null: Git exited128 before fixture initialization. Corrected only that disposable profile and used fresh fixtures. Initial jj op undo failed because jj0.48 uses jj undo; installed help corrected the invocation. Neither failure changed application or global settings.

Profile rules: version1; allow default; deny network*; deny file-write*; allow file-write* subpath of exact fixture root and literal /dev/null. Functional commands never ran from the authoritative root. No external server or remote was used.

## Jujutsu

Fresh fixture jj-fixture3 qualified existing Git interoperability:

1. git init --quiet returned0.
2. git -c user.name='OPS Fixture' -c user.email='ops@example.invalid' commit --allow-empty -m 'synthetic baseline' returned0, inside fixture only.
3. Created dirty.txt containing original synthetic dirty text before importing jj.
4. jj git init --colocate returned0 and imported existing baseline.
5. jj status and jj diff --git returned0 and displayed the dirty file.
6. Changed synthetic text; jj status returned0, creating its working-copy snapshot.
7. jj undo returned0; Python exact-content assertion proved original dirty text restored.
8. git log --oneline -1 returned0 and showed original fixture Git baseline.

The unconfigured jj author/no-push warning was expected. No global identity was configured. This qualifies local history/diff/dirty preservation/recovery only, not IDE, remote or multi-agent integration. jj status snapshots work and must not be treated as read-only in the real checkout.

## Beads

Fresh bd-fixture2 used git init --quiet then bd init --non-interactive --prefix ops --skip-hooks --skip-agents --sandbox: both returned0. Backend was embedded Dolt. Beads created a fixture Git commit during init; no authoritative repository commit occurred.

The following separate invocations all returned0:

1. bd create 'Fixture prerequisite' --description 'Synthetic OPS qualification only' --json.
2. bd create 'Fixture dependent' --description 'Synthetic OPS qualification only' --deps PREREQUISITE_ID --json.
3. bd ready --json: Python assertion found prerequisite only.
4. bd blocked --json: dependent found.
5. bd show DEPENDENT_ID --json: dependency and description retained in a new process, qualifying resume behavior.
6. bd close PREREQUISITE_ID --reason 'synthetic prerequisite complete' --json.
7. bd ready --json: dependent now eligible.
8. bd export: exactly2 JSONL records; Python reconciled both IDs and preserved dependency.

Native states observed: open and closed. Closed does not automatically map to repository done. JSONL is interchange, not full Dolt backup; no remote sync/push or memory export attempted.

## Decision for independent review

Recommend deferring adoption in authoritative Superso. Git and Markdown remain authoritative. Beads requires approved subordinate synchronization, mapping, owner and conflict rules; jj requires approved snapshot/mutation workflow. Evaluation can close after independent review; integration remains unconfigured. Neither optional tool blocks ordinary product work. No token savings claimed.

Root .beads and .jj remain absent. Fixtures are retained ignored for read-only review and contain synthetic data only. Root manager owns OPS lifecycle and independent decision review.
