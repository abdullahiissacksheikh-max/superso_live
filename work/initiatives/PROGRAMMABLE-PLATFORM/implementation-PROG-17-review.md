# PROG-17 payment hardening — independent review

Reviewer: independent AI `/root/independent_review`, 11 December 2026; not implementation author. **CHANGES REQUIRED.** Existing tests pass, but response correlation remains incomplete at publicly exposed lookup and terminal-operation boundaries. No product/test file edited by this reviewer; no provider API, real-money, Neon, credential, application startup or Production action. Only this review document is written.

Scope: [implementation/provider evidence](implementation-PROG-16.md), changed payment_service.go/payment_security.go, new programmable_outcome_test.go, plus related handler/repository call paths. Main baseline ceae0d3 plus preserved dirty worktree; exact inspected SHA-256 values match the author's frozen hashes below.

## Blocking findings

| ID | Priority | Evidence / failure path | Required correction and acceptance |
|---|---|---|---|
| PAY-IR-01 | high | payment_service.go TransactionLookup builds status using generic waafiStatusToTxStatus, requiring explicit state and a nonzero transaction ID but never comparing provider referenceId/transactionId with requested identifiers or local reserved amount/currency. payment/handler/sdk_handler.go GetStatus authorizes a local original then calls this method and returns its result directly. tryReconcile performs correlation only for its own callers. Thus a syntactically approved response for a different reference/transaction may be returned as approved live status for an authorized local order. Raw provider values are trusted evidence, not guaranteed correct correlation. | Correlate lookup evidence before any caller receives a terminal status. Verify every supplied requested reference/transaction ID; when a matching local original exists also compare required amount/currency/reference/state. Missing/conflicting required evidence remains unknown and cannot finalize/release the original. Preserve explicitly authorized trusted merchant lookup semantics without making ordinary user ownership a provider-wide oracle. Add direct public TransactionLookup/GetStatus cases for foreign/missing identity, amount/currency mismatch and valid complete evidence, not only tryReconcile tests. |
| PAY-IR-02 | high | payment_service.go waafiOriginalStatus returns immediately whenever generic status is not approved. Therefore `2001` plus DECLINED/FAILED/CANCELLED with a supplied foreign reference or contradictory processed amount is accepted as a non-charge final outcome. payment_security.go finalize then sets ReleaseKey=true, so a contradictory response can free the order reference for a new provider dispatch. Existing tests cover correlation only for approved original outcomes. | Validate supplied contradictory identity/reference/amount/currency for all terminal outcomes, including rejection paths and known-code envelopes; preserve an unknown/held reservation when supplied evidence disagrees. Missing fields in a documented rejection may follow that qualified contract, but supplied conflicting fields cannot be ignored. Add rejected-outcome mismatch tests proving key retained and replay sends no second charge. |
| PAY-IR-03 | high | Reversal, Commit, Cancel and Refund still use generic waafiStatusToTxStatus without correlating returned reference/amount with reserved original/child intent. Results then expose the request's original transaction ID rather than the returned provider child transaction ID. The generic test named approved hold/commit/cancel/refund does not execute any child workflow. A nonzero transaction ID plus APPROVED can approve a mismatched child response. | Qualify operation-specific evidence/correlation and preserve original-versus-provider-child identity correctly. Do not require provider child transaction ID to equal original transaction ID: official reversal/refund examples show child-operation IDs. Correlate documented reference and supplied amount/currency with reserved operation; reject contradictory evidence, hold uncertain reservations, and test full reversal/commit/cancel/refund paths plus HPP regressions. If an exact child provider contract is unqualified, keep it explicitly unresolved rather than inventing equivalence. |

These are source-confirmed acceptance gaps; the reviewer did not modify product tests or fabricate a new runtime reproduction. Existing green tests do not exercise these contradictory paths. Author must correct and submit revised hashes plus regression evidence for independent re-review.

## Further mandatory financial gaps retained

These pre-existing gaps are not claimed as newly introduced regressions, but must remain tracked before the complete mission/payment requirement can pass:

- **PAY-IR-04 — finalization durability:** payment_security.go finalize logs repository FinalizeTransaction failure and returns no error; purchase/child callers can return approved while durable row remains pending/unknown. tryReconcile also returns true after that swallowed failure. Persisted intent prevents blind duplicate dispatch, but durable verified outcome/recovery evidence can be lost. Require an explicit error/uncertain response and retained key on failed persistence, with failure-injection tests; do not report reconciliation success when storage rejected it. Repository zero-affected-row behavior should also be qualified before treating finalization as persisted.
- **PAY-IR-05 — amount precision:** outgoing Purchase/Preauthorize/Refund validate positivity but not finite two-decimal precision. Official provider processing truncates excess decimals; sameAmount tolerance can accept some subcent discrepancies, while other values charge successfully then become unknown. Validate/canonicalize exact supported monetary precision before dispatch/reservation and consistently compare processed amount. Keep server-authoritative pricing/order ownership separately qualified; comparing against caller-provided amount does not itself prove trusted pricing.
- Direct-only uncertain-result recovery remains blocked: current enquiry requires HPP credentials. Neither stricter local state interpretation nor mocks establish a Direct-credential recovery contract. PROG-16 and complete PROG-17 stay open.

## Positive observations and compatibility

The patch correctly removes generic responseCode=2001 approval, rejects non-2xx/conflicting/malformed states and nonfinite/contradictory amount aliases, retains uncertain idempotency reservations, and requires explicit reference/amount for approved original purchase/preauthorization. HPP session creation deliberately preserves the existing successful-session response while persisting its transaction pending; a usable checkout page is not charge proof. Preauthorization remains an approved hold distinguished by operation, not capture. No guessed Direct enquiry/webhook method was added.

The unchanged finalized status/error DTOs may need no SDK implementation change, independently assessed for JS and Flutter, but this runtime behavior correction still requires both packages' positive/negative compatibility tests and release/skill guidance. Direct provider/sandbox/live behavior is not verified here.

## Independent executed verification

From backend/, cached Go 1.25 auto toolchain, no dependency/tool installation, application DATABASE_URL unset, temporary compiler files within workspace:

```sh
env -u DATABASE_URL GOPROXY=off GOTOOLCHAIN=auto GOFLAGS=-mod=readonly \
  GOTMPDIR=/Users/abdullahi/Desktop/superso_live/.run/p10/tmp \
  go test ./internal/modules/payment/... -count=1 -race
```

Result: PASS; service package 1.346s, no race detected. Other payment packages compile and report no test files. Tests use in-memory repositories and loopback HTTP fixtures, not real PostgreSQL concurrency/provider settlement. Existing focused tests cover state envelope rejection, approved-original correlation, ambiguous replay suppression, tryReconcile identity/amount/currency and HPP session compatibility. They do not cover the blocking paths above. No complete real payment, authenticated HTTP ownership journey or shared-stage claim.

| Reviewed file under backend/internal/modules/payment/service/ | SHA-256 |
|---|---|
| payment_service.go | 667fa7434117c523134238dbe3a2e972ae1fab7755c4759e35356a42306926dc |
| payment_security.go | 3d6ad313dd7187620359cab85a278b05e4bedab82cf4bf75a296dc73e78a3823 |
| programmable_outcome_test.go | 0ae489a32ae84f9d8c5ac074db4ce14bad1dca3e6b81e7d4c6e688f47975b706 |

## Independent public documentation check

Read-only official documentation opened again by this reviewer; no provider API contacted. [API introduction](https://docs.waafipay.com/api-introduction) distinguishes request processing success from transaction completion and documents two-decimal truncation. [Purchase/reversal contract](https://docs.waafipay.com/purchase-api) supplies original reference and processed amount for purchase and a distinct transaction identifier/reference in the reversal example. [HPP contract](https://docs.waafipay.com/hpp-api) documents HPP-specific enquiry credentials and returned transaction/reference/amount/currency fields; refund approval is an operation-specific result. These pages support conservative evidence correlation, not guessed undocumented provider operations or numeric-status mappings.

## Gate

Review fails pending PAY-IR-01…03 correction/re-review. PAY-IR-04…05 and provider qualification remain mandatory tracked evidence for full payment completion. Do not mark PROG-16/17 passed/done, publish, deploy or claim provider success from this local suite. Independent shared-stage, old-client, transaction ownership/merchant restriction, finalization/reconciliation persistence, Direct-only recovery and release authorization remain separate gates.
