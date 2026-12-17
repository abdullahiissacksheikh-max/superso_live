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
Historical4December observation: `main` carried uncommitted AUTH VNEXT work; the owner was advised to isolate it. Current Git/release state is recorded in the active task checkpoint, not inferred from this dated observation.

## Persistent authentication and release authority

Use existing account `abdullahiissacksheikh-max`, GitHub CLI and SSH configuration. [Read-only qualification](../../work/initiatives/OPS-READINESS/release-automation-evidence.md) separates CLI/SSH authentication, workflow configuration and actual release execution. A successful existing session should be reused; do not recreate keys, reset credentials, reinstall tools or request login again without an actual failure. Status output must be sanitized; never use token-print commands or put private keys in evidence. Missing/different scope is not permission to fall back to owner credentials.

A push does not authorize a production deployment or SDK publication. Preserve reviewed-PR/branch policy and record exact approved commit. Remote protections/environment reviewers must be observed separately; documented rules are not enforcement. No push, dispatch or remote setting was changed by this mission.
