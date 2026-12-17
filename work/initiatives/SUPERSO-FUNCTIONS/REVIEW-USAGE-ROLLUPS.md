# Independent review: durable usage rollups

Updated: 2026-12-11T20:12:44Z. Author: root. Independent reviewer: database specialist. Scope: additive migration005, registration, author/reviewer PostgreSQL tests. Status: PASSED for the local software scope below. No author SQL changes were made by this reviewer.

The review used only independently created disposable Unix-socket PostgreSQL clusters. No shared database, credentials, API process, production service, provider or tenant runtime was accessed. All existing unrelated work remains preserved on feature/superso-functions, base ceae0d3.

## Findings and corrections

- USG01, corrected: physical rollup initially accepted lease/job kind mismatch and a valid same-project execution attempt belonging to another function. Root added lease-kind/execution equality, actual parent scope validation and exact physical attempt worker/generation validation. Reviewer fixtures use existing wrong parents; the resulting failures are SQLSTATE23514. Historical immutable leases remain valid after the job's current attempt/generation advances. Valid wrong-function build, readiness and deployment parents are independently denied by the existing composite FKs functions_c139, functions_c140 and functions_c113, with exact SQLSTATE23503/constraint assertions.
- USG02, corrected: four concurrent distinct meters for one physical lease deadlocked under FOR UPDATE because each insert's FK held KEY SHARE on that lease. Root changed the marker lock to FOR NO KEY UPDATE, preserving serialization while remaining compatible with FK locks. The same four-way real PostgreSQL regression now commits all four meters and preserves the whole marker and daily sum.

## Verification

- `go test -race -count=1 -json ./internal/modules/functions/migrations ./internal/modules/functions/workerengine ./internal/modules/functions/execution`:77 test/subtest passes,0 failures,0 skips. Evidence: `.run/functions/usage-rollups-independent-final.jsonl`.
- After adding the final reviewer parent-FK checks, `go test -race -count=1 -json ./internal/modules/functions/migrations`:26 test/subtest passes,0 failures,0 skips. Evidence: `.run/functions/usage-rollups-independent-expanded.jsonl`.
- `go vet` for all three packages passed; migrations vet repeated after final reviewer fixtures passed.
- Checks include fresh migration, legacy upgrade preserving unknown NULL markers without backfill, transactional rollback, immutable raw meters, UTC day attribution, overflow rollback, concurrent logical admission counts, physical retry exclusion, physical ancestry/worker/generation denial, historical attempt support, concurrent distinct physical meters, raw retention, and actual pg_dump/restore replay denial with retained daily totals.
- An intermediate added parent fixture expected the trigger to run, but existing composite FKs rejected its setup first. The final fixture explicitly verifies those FK constraints. This was a reviewer fixture correction, not an implementation defect or a skipped check.

## Exact reviewed snapshot

| File (relative to backend/internal/modules/functions/migrations) | SHA256 |
|---|---|
| 005_usage_rollups.sql | 762eae58d716fb070bb43e2a7ea660e1439c866c9aa365d405f28d092ac93a5e |
| migrations.go | 2752d079889f96e6c67c73c1af0a7fda59d7f1aeb1e40fa6c573e44ae7f5d935 |
| usage_rollups_test.go | 8144e0af9feb82bcde243729ac4d68812aa8abc1dfe0ef676534868f1fdc8218 |
| usage_rollups_review_test.go | a947879ebe1b2c6c6fa46305377f0f1d96b17cd3b62a17ac5921b71e0fd314a2 |

## Acceptance limits

This approves forward-only transactional reporting for newly known physical leases and logical execution inserts. Existing leases with NULL markers remain deliberately unavailable pending verified reconciliation; historical daily totals are not fabricated. Daily counters survive raw retention and function tombstoning; actual hardware metering accuracy is supplied by separately qualified workers and is not established by SQL rollups. No historical backfill, billing policy, public runtime isolation, live Development/Staging promotion, backup infrastructure qualification, release or complete IMP/platform gate is approved. The actual restore test covers this schema's durable dedup marker and daily records in an owned local cluster only.

Reviewer source is frozen at the hashes above. Next action: root captures the broad candidate regression before assigning guestbridge implementation.
