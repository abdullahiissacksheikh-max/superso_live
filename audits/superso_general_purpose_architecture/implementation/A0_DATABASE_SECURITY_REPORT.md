# A0 — Database security report (ARCH-03)

Status: **passed — deployed to Production `2438cdd` 2026-12-08 04:28 UTC** (owner approval "Approve A0 release"; [VPS report](VPS_DEPLOYMENT_REPORT.md)). Implementation, tests, independent review and Staging passed. Date 2026-12-08. (Sections below that say "awaits approval"/"not yet deployed" are the pre-release record.)

## Defect

ARCH-F01: `checkRule` wrote `403 ACCESS_DENIED` but returned `nil`; its 11 callers tested only `err` and continued, so database rules were never enforced on SDK document, query, count, exists, bulk, restore and legacy routes. Same pattern in `parseProjectAndID` (dashboard saved queries / query history). Present since `4476499`; in Production `69b62a4`.

## Fix

| File | Change |
|---|---|
| `backend/internal/modules/database/sdk/handler/sdk_collection_handler.go` | `checkRule` returns `(ok bool, err error)`; callers stop on `!ok`; the structured 403 body is preserved (a sentinel/`fiber.NewError` would be rewritten by the global ErrorHandler). Self-heal provisioning only on `create` (review F1). Collection rename needs update+delete rules, delete needs delete (A0b) |
| `sdk_document_handler.go`, `sdk_query_handler.go`, `sdk_batch_handler.go` | 11 call sites use `if ok, err := checkRule(...); !ok { return err }`; `exists` uses `list` for filter probes, `read` for a doc id (review F5); batch self-heal only on create (review R4) |
| `backend/internal/modules/database/service/rules_service.go` | `EnsureDefault` never overrides a deployed project-level default (review F1) |
| `backend/internal/modules/database/handler/saved_query_handler.go`, `query_history_handler.go` | `parseProjectAndID` returns `(projectID, id, ok, err)`; 6 callers stop on `!ok` |

## Tests

| Test | Fixed | Unfixed (`git archive HEAD`) |
|---|---|---|
| `extauth/tests/arch03_database_rules_test.go` — 16 routes × 4 deny cases with database snapshots; allowed cases; batch; invalid/expired/other-project/disabled tokens; project-default case; collection management | PASS (6 tests) | 64 denial failures (data created, overwritten, deleted, restored, leaked) |
| `database/handler/arch03_parse_ids_test.go` | PASS | panic (handler continued to a nil service) |
| Full gate `.run/gate.sh` (disposable PostgreSQL) | 35 packages ok | — |

## Independent review

Reviewer V (AI): first pass PASS-WITH-FINDINGS (F1 High self-heal override, F5 exists op) → fixed; re-verification **PASS, no High findings**, probes: deny-all project default PATCH 403 with no rule row; exists with `list:false` 403. Independent fixed/unfixed reproduction recorded by the reviewer (82 + 6 assertion failures on the unfixed tree).

## Staging (local Staging, Neon `superso-staging`, published `supersosdk@0.5.2`)

22/22 checks pass ([output](evidence/staging_a0_a0b_output.txt), [script](evidence/staging_a0_a0b_verify.mjs)): every denied SDK call returns 403 with the document count unchanged; signed-in access under an `auth` rule works; key-only access under `auth` is denied. A disposable project "ARCH-03 A0 verification <timestamp>" remains in Staging.

## Production

Deployed `2438cdd` (historical note: at the time of writing it was not yet deployed). Read-only impact query prepared: [evidence/production_a0_impact_readonly.sql](evidence/production_a0_impact_readonly.sql) (needs owner sudo). Compatibility guidance: [BACKWARD_COMPATIBILITY_REPORT](BACKWARD_COMPATIBILITY_REPORT.md).
