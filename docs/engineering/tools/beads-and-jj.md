# Beads and Jujutsu integration policy

Status: installed CLI availability verified; project integration unqualified. Owner: project owner; last checked: 6 December 2026. Evidence: bounded `bd --version`, `bd --help`, `bd statuses --help`, `jj --version`, `jj --help`. No project initialization, task database access/write, snapshot or Git mutation occurred.

## Current authority

[Markdown task registry](../../../work/TASK_REGISTRY.md) and each referenced record govern project work. Git governs source history. Beads and jj are optional; neither is a prerequisite for ordinary work. Their availability cannot create a second truth or bypass the lifecycle `pending → in-progress → approval → passed → done`. Blockers are separate fields, not a sixth repository task status.

## Beads

Fresh evidence: `bd` 1.3.4 at `/opt/homebrew/bin/bd`. Historical dependency records report Dolt 2.8.0 and ICU 79.1; these were not rechecked. `bd statuses --help` documents built-ins `open`, `in_progress`, `blocked` and custom categories `active`, `wip`, `done`, `frozen`. No actual project-native status set was queried because no database integration was authorized. Native labels are not assumed to equal Superso's five states.

| Intended operation | Discover syntax safely | Future use after project integration approval |
|---|---|---|
| Learn workflow | `bd --help`, `bd quickstart --help` | Read quickstart, inspect existing project integration and storage first. |
| Ready/blocked work | `bd ready --help`, `bd blocked --help` | Find eligible task; resolve blockers through canonical record. |
| Task evidence | `bd show --help`, `bd update --help` | Reference task ID, acceptance, sanitized tests, dependencies and reviewer. |
| Dependencies | `bd dep --help` | Map dependency graph to approved registry IDs. |
| Native statuses | `bd statuses --help` | Query actual statuses read-only in approved project before mapping. |
| Close/review | `bd close --help` | Close only after accepted checks and independent review; retain history. |

Proposed mapping for a later approved integration: repository pending→native open plus repository-state label; in-progress→native in_progress; approval/passed→review/verified labels or approved custom states; done→the verified native terminal state. This is a design sketch, not configured behavior. Validate native terminal states and their semantics first. A native blocked issue must still retain its canonical repository lifecycle plus explicit blocker.

Before `bd init/setup/remember`, the owner must approve storage, task ID mapping, one authoritative record, synchronization direction, conflict resolution, writer ownership, backup, visibility and secret exclusions. Recommended initial qualification is a separate disposable clone under an approved task; do not initialize this checkout as documentation work. If sync disagrees, stop writes, preserve both versions, and let the assigned owner reconcile from timestamped evidence. Never auto-close Markdown tasks from a Beads state change. Never put tokens, passwords, OTPs or production identifiers in issue memory.

## Jujutsu

Fresh evidence: jj 0.48.0 at `/opt/homebrew/bin/jj`, superseding historical unknown installation/version. `jj --help` was read; no repository integration or sandbox test was run. Git remains authoritative. jj can snapshot work automatically, including accidentally present secrets; an apparently read-only repository command may record a working-copy snapshot. Do not run `jj status/log/diff` in this checkout until integration is separately approved.

A later qualification task should use an explicitly approved disposable clone, exclude secrets before snapshots, inspect installed `jj help` for version-specific behavior, verify Git interoperability and IDE/tool behavior, then define one mutation workflow and ownership of references. Test change IDs/bookmarks, operation history, restore behavior and conflict review in that disposable environment. Do not infer that operation history is a backup or that local undo reverses a remote push. Never run colocated `jj git init` here, delete `.git`/`.jj`, rewrite shared history or push as part of qualification without specific authorization.

The future commands `jj status`, `jj log`, `jj diff`, `jj show`, `jj bookmark list`, `jj op log`, `jj new`, `jj describe`, `jj commit`, `jj undo` and `jj git fetch` are references only; inspect their installed help and authorization before use. Git read-only inspection and Markdown records remain the fallback. Neither tool has proven token savings or project multi-agent coordination in this mission.

Official references (not fetched in this offline review): [Beads](https://github.com/steveyegge/beads), [jj documentation](https://docs.jj-vcs.dev/latest/), [Git policy](../git-policy.md). Verify upstream/version compatibility before a future installation or integration change.

## Operational qualification — 7 December2026

[OPS-04/05 evidence](../../../work/initiatives/OPS-READINESS/vcs-evidence.md) records actual network-denied disposable fixture tests, not integration in Superso. Beads1.3.4 embedded init/task dependency/ready/blocked/new-process resume/close-unblock/2record export reconciliation passed. jj0.48.0 existing-Git import/dirty diff and snapshot/undo recovery/history preservation passed. Initial sandbox `/dev/null` denial and incorrect `jj op undo` attempt are recorded; installed help corrected the fixture command to `jj undo`.

Evaluation decision: defer adoption in the authoritative checkout. Git and Markdown remain canonical; root `.beads`/`.jj` absent. Beads native open/closed state does not mean repository done. jj status snapshots are mutations and must not be treated as read-only. Any future integration needs separate scope, subordinate synchronization/conflict policy and approved mutation workflow. Disposable fixture qualification does not establish remote/IDE/multi-agent behavior or token savings.
