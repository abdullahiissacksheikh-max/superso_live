# TASK-AUTH-001: AUTH VNEXT (existing feature work, linked not duplicated)
- Initiative: AUTH VNEXT
- Status: in-progress (per-workstream states A01-A12 live only in the canonical file)
- Priority: owner to set; the compile break blocks verification
- Owner: unassigned for the next session
- Reviewer: unassigned
- Branch: uncommitted on `main`
- Target environment: local only
- Dependencies: provider evidence for Hormuud; OAuth clients

## Objective and scope
Canonical: [status](../../AUTH_VNEXT_STATUS.md), [mission](../../work/initiatives/AUTH-VNEXT/mission.md), [handover](../../AUTH_VNEXT_RELEASE_HANDOVER.md). Out of scope for INIT-ENG-GOV-001: any change to this feature.

## Acceptance checklist
Canonical per-workstream criteria are in the status file. Immediate unblock:
- [ ] `go build ./...` passes
- [ ] Migration 020 registration decided and tested on a disposable database
- [ ] Backend suite re-run and AUTH reports updated

## Completed / current / remaining
Completed work: as recorded in the canonical file (not re-verified). Current: OAuth wiring appears partly written. Remaining: the checklist above, then the canonical open items.

## Modified paths
See `git status` and [baseline status](../initiatives/INIT-ENG-GOV-001/baseline.status).

## Decisions
Recorded in the canonical architecture and handover files.

## Test evidence
`cd backend && GOFLAGS=-mod=readonly GOPROXY=off go build ./...`, go1.25.0, local macOS, 2026-12-04, base `c167bce` plus working tree: **fail**, `internal/modules/extauth/routes/extauth_routes.go:65: not enough arguments in call to extHandler.NewOAuthHandler`.

## Observations (read-only)
- The modified handler needs six arguments, including `masterSecret` and `callbackBase`. The config struct has no callback base URL field, so its source must be decided.
- `extauth/handler/oauth_handler.go` (10:06) is newer than the status and test reports (10:05), so their OAuth descriptions and backend pass results do not describe the current tree.
- `auth/migrations/020_oauth_flow.sql` creates `auth_oauth_flows`, which the handler queries, but it is not registered in `migrations.go`.
- Migration 019 is registered; the AUTH handover discusses 015-018.

## Blockers
Compile failure. Development database is at `auth_014`: running the vNext tree against it applies 015 onward and needs owner approval and identity preflight.

## Next action
Owner assigns an executor to finish the OAuth wiring and meet the checklist.

## Verification status
Backend compiles; see ENG-015 for test results. Feature verification remains incomplete.

## Deployment status
Not deployed.

## Session history
- 2026-12-04: record created by INIT-ENG-GOV-001.

## Update 2026-12-04 (local readiness mission)
- Compile break resolved by constructing the OAuth handler fail-closed ([ENG-015](ENG-015.md)). OAuth is still not functional: no callback configuration, Start/Complete routes unregistered, migration 020 unregistered.
- Migrations 015-019 are now applied to Development and Staging. Do not edit them; add new files.
- Open findings: `auth_sms_credit_reservations` uses ON DELETE RESTRICT, so project deletion would fail once reservations exist; identity migration test fixture lacks `public_id`.
- AUTH VNEXT is **not** complete.

## Continuation 2026-12-04
Current detail: [AUTH_VNEXT_STATUS.md](../../AUTH_VNEXT_STATUS.md) and ENG-023 to ENG-030. The two earlier failing tests pass. Stage 1 release gate not met.
