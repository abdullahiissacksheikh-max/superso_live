# Quality gates

Status: **specification only; not automated.** Owner: project owner. Last verified: 2026-12-04 (static reading). A missing or unevidenced mandatory gate blocks promotion. Task status, test verification and deployment status are tracked separately.

## Development gate
- [ ] Scope implemented and compiles
- [ ] Unit and static checks pass
- [ ] Contract and SDK impact checked
- [ ] Documentation updated
- [ ] Independent review

## Staging gate
- [ ] Isolated configuration proven ([checklist](../environments/provisioning-checklist.md))
- [ ] Identifiable candidate: commit and artifact digests
- [ ] Integration, JS and Flutter compatibility
- [ ] Security and tenant isolation
- [ ] Migration and restore rehearsal
- [ ] E2E acceptance

## Production gate
- [ ] All prior gates passed; blockers resolved
- [ ] Deployed artifact digest equals verified digest
- [ ] Backup verified; recovery and rollback plan approved
- [ ] Explicit owner authorization recorded in the manifest

## Post-release
Health, readiness, smoke, monitoring watch window; roll back on sustained 5xx, readiness failure, auth failure spike, cross-tenant exposure, data integrity error, or unexpected provider cost.

## Service risk criteria
Each [service document](../services/README.md) lists its acceptance focus. Auth minimum: valid/invalid login, disabled providers, OTP limits, session lifecycle, privilege boundaries, cross-project isolation, existing SDK compatibility. OAuth, Hormuud and live delivery remain pending, not passed.

## Operational qualification boundary (OPS-11, 7 December2026)

Required promotion is Development → Staging → Owner Release Approval → Production. Passing a disposable local fixture qualifies that fixture, not the shared Development/Staging environment. The release manifest identifies the exact candidate and both SDK compatibility evidence before owner approval. No test failure may be repaired by changing product code under an operational-verification-only task; record a separate feature/security defect and preserve its failing evidence.

Gate outcomes record implementation, verification and deployment separately. Runtime identities, provider quotas, shared migrations and production deployment each need their specific authority. CI and branch-protection enforcement remain unverified/proposed implementation; these Markdown rules do not create technical protection.
