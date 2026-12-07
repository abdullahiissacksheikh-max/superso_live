# Git and collaboration policy

Status: **proposed**; remote branch protection and deployment permissions are unverified. No GitHub setting or branch was changed. Owner: project owner. Last verified: 2026-12-04 (static reading).

- One repository, one codebase. Environments are not branches.
- Short-lived `feature/<task-id>-slug`, `fix/<task-id>-slug`, or agent-prefixed equivalents (existing: `codex/fix/...`, `design/...`).
- Integrate into `main` by reviewed pull request. Release branches only if a hotfix must diverge from `main`.
- Commits: conventional style already used in history (`feat:`, `fix(scope):`, `merge:`); reference the task ID.
- One writer per file set; parallel work uses separate worktrees. Never touch another worktree or discard changes you did not make. No `reset --hard`, `clean`, forced push or stash of others' work.
- Review: at least one reviewer who did not write the change; security review for auth, tenancy, secrets, payments, migrations; owner approval for production.
- Conflicts: stop, identify both owners, resolve on the feature branch, re-run gates. Escalate contract conflicts to architect, scope changes to owner.
- Dependencies: change lockfiles deliberately, in the same commit, with reason.
- Rollback history: revert commits; never rewrite shared history; tag released commits.

## Proposed remote settings (owner to verify)
Protect `main` (PR required, checks required, no force push or deletion); restrict who can merge; protected deployment environment with owner approval; secret scanning.

## Current observations
`main` carries a large uncommitted change set (AUTH VNEXT). Proposed: owner arranges for it to live on its own branch before other implementation starts.
