# Independent worker request-rate and additive migration review

Reviewer: sdk agent, independent of artifact_runtime-authored workerrate and migration002. Updated: 2026-12-11T17:57:00.816614+00:00

Scope workerrate/**, migrations/002_worker_request_rate.sql and root registration. Reviewer-only review_test.go tests native migration runner fresh and existing-worker upgrade, with repeated same-candidate run; preserves worker ID/pool/fingerprint and initializes empty timestamp history/null claim time, then proves Consume works. No production edits by reviewer; fixtures create private disposable PostgreSQL/native admin/project/Functions schema, with synthetic registered certificates only.

Independent final go test -race -count=1 -json execution/workerrate/control run: workerrate9test/subtest passes,0fail/skip; matching go vet exit0. Log .run/functions/execution-worker-rate-http-reviewed.jsonl. Initial author6cases independently passed separately; final9includes reviewer parent+fresh/upgrade. No blocking defect found in reviewed counter/migration snapshot; scoped local source/migration review PASSED.

The bounded array lives in existing worker row, max600finite/non-null single-dimension timestamps with first index1 and finite optional last-claim field. No new tenant entity or public replay collision. Native verified mTLS identity must precede Consume; it relocks current worker and revalidates ID/pool/certificate/active/revoked state, reads DB wall time after lock, rejects future/zero/unordered/invalid state, keeps rolling60s and exact positive-ceiling backoff. Concurrent599→600 allows exactly one; full window does not extend. Every claim (conservatively including active/replay/empty polls) is1s apart; rejected fast claim still consumes request budget but does not shift last admitted claim. Certificate rotation in same worker ID preserves budget; stale certificate after lockwait is denied. Short transaction commits before domain handler locks; missing DB/schema and bounded lock wait fail closed. No raw credentials/payload are stored.

Three additive constraints functions_wr001..003 are implementation constraints separate from canonical research C001–C290; canonical31entity/290constraint research inventory is not silently rewritten. Registered functions_002_worker_request_rate follows001 and native runner owns transaction/idempotence. Fresh/upgrade tests do not authorize migration on shared Development/Staging/Production.

Private HTTP central limiter integration changed while workerengine was actively incomplete; the earlier combined run could not compile workerapi because of undefined active workerengine settle. That is not a failed counter test or an integrated transport pass. RealTLS+SQL600/1s429 follow-up remains required in REVIEW-PRIVATE-TRANSPORT.md after stable engine compilation. No host/runtime/guest/lease-result/encryption/Development/Staging/OP gate is approved here.

## SHA-256 snapshot

- backend/internal/modules/functions/workerrate/README.md: ce0a1c774111905e1b25344b53a8afe1b83b6cb12e85d2c9ded029eeca7d99d7
- backend/internal/modules/functions/workerrate/review_test.go: 7ed754772746ef2c8f6b0112dc27d08bfdd8133f809baa6d027b180579ffd8b4
- backend/internal/modules/functions/workerrate/store.go: 9185ebcf1cc5e0fff4ddaa044cd0a88d036a32df6282d15fdf6ecbcfdd04043c
- backend/internal/modules/functions/workerrate/store_test.go: 3cdae3b1a9242fd90a414db13fa4a96d1cefbd5c9ed4eb26589b61e0fc467e2a
- backend/internal/modules/functions/migrations/002_worker_request_rate.sql: 8d392ff84dcfce362f65f8886288a8f5aafca708cd90181b8ae0e7421a7ddc44
- backend/internal/modules/functions/migrations/migrations.go: 90da649b3826aedc7bdd18933c9898851295651a5fad8dc8ffc4843105a55517

## Integrated private transport follow-up

Independent final workerapi25/workerrate9/migrations10/testutil2racecases passed,0fail/skip; matchingvet exit0. Log .run/functions/private-rate-migration-reviewed.jsonl. RealTLS+SQL600/1s429/header integration now passed within local transport scope, as recorded REVIEW-PRIVATE-TRANSPORT.md. Prior blocked active-engine compile is historical; no current compile blocker remains for this snapshot. Counter/migration source hashes above remain current. No runtime/stage/infrastructure/release acceptance added.
