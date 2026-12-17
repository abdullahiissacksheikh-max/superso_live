# Independent review: deployment readiness admission

Author: artifact_runtime. Reviewer: database specialist. Updated2026-12-11. Scope: new deployments package and006_readiness_profile.sql only; root owns registration, HTTP, activation and worker consumers. Review status: PASSED for the explicitly bounded local software scope.

The reviewer edited only deployments/review_test.go and this document. Checks use owned disposable Unix-socket PostgreSQL only, synthetic validators/signatures/teardown/meter hooks and trusted fixture bytes. No API startup, shared database, credentials, provider, tenant code or sandbox execution occurred.

## Finding DEP01

CHANGES REQUESTED on initial source: Cancel accepted a signed original all-history teardown plus a faulty settlement hook that cleared the current lease pointer and deleted the original lease without recording any usage. The post-hook query counted only remaining rows; zero rows passed and cancellation committed. This was reproduced by TestReviewCancellationCannotErasePhysicalHistoryInsteadOfMetering, returning state canceled and nil error.

Author correction now explicitly requires every original physical lease ID, worker, generation and token hash still to exist under the original project/environment/job/readiness ancestry, with no execution identity, terminal finite metrics and four matching original physical raw meters. Cardinality must match the original nonempty snapshot. Callback lease slices are copied to prevent a hook mutating the verifier's in-memory authority. Reviewer regressions cover deletion, replacement, changed worker, generation and token, missing meter and wrong metric quantity; their intermediate corrected run passed all12 reviewer cases. The final independent frozen-source full package run passed31 race test/subtest cases,0 failures,0 skips; package vet passed.

An intermediate reviewer immutability fixture used an untyped SQL parameter in an IS NOT NULL expression. It was corrected to an explicit uuid cast before passing; this was a fixture issue, not an implementation failure or skipped check.

## Acceptance boundaries

This is software-only M24/M28/M29 metadata/admission review. No physical readiness, actual trusted artifact/configuration validator/signing custody, native teardown/usage settlement adapter, strict worker profile consumption, guest probe, bounded log persistence or Development/Staging promotion is verified. Candidate fixtures explicitly synthesize charged artifact metadata; they are not actual signed artifact/custody/build proof. Historical NULL profiles remain unknown and are not upgraded or qualified by this review. Full IMP06 and platform acceptance remain open.

## Final verification and exact snapshot

- `go test -race -count=1 -json ./internal/modules/functions/deployments`:31 test/subtest passes,0 failures,0 skips. Evidence: `.run/functions/deployments-independent-final.jsonl`.
- `go vet ./internal/modules/functions/deployments`: passed independently.
- Initial author-only baseline was independently run before reviewer additions;18 cases passed. Final31 comprises19 author cases plus12 reviewer cases.
- Existing author checks cover durable signed prepare/idempotency/no autoactivation, concurrent pending caps, rollback CAS and old-active preservation, current owner/environment/deletion fence, immutable target snapshots, revocation, exact profile limits/deadline/capacity/synthetic-only/no-secret/no-grant/no-network contracts, corrupt replay, profile digest/legacy rejection and bounded callback rollback.
- Independent reviewer additions verify unknown charge denial before validator calls, revoked pinned secret denial, exact006 immutability failure, original physical incarnation preservation and transactional four-meter settlement enforcement. All setup parents actually exist; checks assert the intended failure rather than relying on absent foreign parents.
- All current author source hashes matched its frozen IMPLEMENTATION_EVIDENCE.json at final review. No further blocking source issue found for this bounded scope. No independently verified native qualification or execution is inferred from injected hooks.

| Reviewed file | SHA256 |
|---|---|
| backend/internal/modules/functions/deployments/cancel.go | ef93a0cb8e39ad3f8b944168f6b2c619ffcba173630e35f4a842dfe53f2dd0dd |
| backend/internal/modules/functions/deployments/contracts.go | c6dccf63f0b882587d8f198e1146a0eb0004cd12f98edb29c70b3d25bc5c92b1 |
| backend/internal/modules/functions/deployments/deployments_test.go | a80742ea0ea8f2479785a6ed012caa158a40ea955f2665194e95e59db482d9c1 |
| backend/internal/modules/functions/deployments/prepare.go | adac2b8498bb54813782a62573cee464ae97781433607ada8889a78a39288b0f |
| backend/internal/modules/functions/deployments/profile.go | b8bf9611175193a0e1243e749666ce1c384263d2576156ff5554ceaa5a6d9b5d |
| backend/internal/modules/functions/deployments/store.go | 1a95884a8cdd364aaebd2a57177645505f01d694047c955c5d63b8a9fd57c8b7 |
| backend/internal/modules/functions/migrations/006_readiness_profile.sql | a8f0b3492059d710e6cb5e94943e1550662a450852acb7bcec55aca133f56c82 |
| backend/internal/modules/functions/deployments/review_test.go | 0fad1c65b20992dda5532e75cc16a26ea62d0450926a7bffa6dc5d837f3a56ba |

Reviewer source frozen after final checks. Next: root integrates registration/HTTP and schedules separately reviewed strict signed-profile worker consumption; actual runtime/readiness and stage gates remain open.
