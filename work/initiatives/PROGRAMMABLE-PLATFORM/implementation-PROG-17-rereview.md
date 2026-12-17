# PROG-17 correction re-review

Date: 2026-12-11. Reviewer: SDK/DX specialist. Scope: coordinator-completed corrections to the original [CHANGES REQUIRED review](implementation-PROG-17-review.md), which is preserved unchanged. Targeted correction verdict: PASS after the additional exact-precision correction below. Full payment/provider mission acceptance is **not** granted.

Independence qualification: this reviewer authored an earlier payment hardening baseline and some interrupted work before the coordinator recovered/completed it. This is an independent re-review of the coordinator's later corrections and additional tests, not sole independent acceptance of the reviewer's own earlier implementation. Original independent review remains part of the evidence; whole-payment independent security/financial/integration gates remain open. No product source edited for this re-review.

## Findings disposition

| Finding | Current source / verification | Disposition within correction scope |
|---|---|---|
| PAY-IR-01 lookup correlation | TransactionLookup first validates matching local requested IDs, restricts unmatched lookup to explicitly trusted merchant context, then correlates every supplied requested ID and local original reference/transaction/amount/currency. Missing/conflicting required evidence becomes unknown; lookup does not mutate the row. Independent public-method matrix covers valid evidence and each missing/foreign reference, transaction, amount and currency (9 cases). | Corrected locally; authenticated handler ownership/merchant journey remains separate. |
| PAY-IR-02 negative terminal contradictions | Original and child outcome helpers reject supplied contradictory reference/amount/currency before returning any terminal state. Existing table covers approved/declined/failed/cancelled. Independent full Purchase/replay probes for contradictory declined/failed/cancelled retain the reservation and dispatch no second request (3 cases). | Corrected locally. Documented rejection without optional evidence still follows the qualified conservative rejection path. |
| PAY-IR-03 child correlation/identity | Reversal/Commit/Cancel/Refund use child evidence matching rather than equating a new child transaction ID to the original. Child results persist the returned provider child ID; ParentTransactionID retains local parent and raw original_transaction_id retains the original provider ID. Independent full workflow probes cover four methods with valid and foreign-reference responses (8 cases), not merely calling a shared status helper. | Corrected within fixture/source scope. Refund still uses existing HPP operation/credentials; no unsupported Direct refund/recovery was added. |
| PAY-IR-04 persistence | finalize now returns persistence failure, re-reads the project-scoped row to detect successful UPDATE with no persisted match, and caller returns unknown/error rather than approved. tryReconcile reports success only when finalize succeeds. Independent failure-injection purchase probes cover repository error and zero-row/no-write success; reservation remains held (2 cases). | Corrected source/fixture paths; no real PostgreSQL payment concurrency or durable-process restart claim. |
| PAY-IR-05 exact cents | Initial correction retained a tolerance accepting 1.00999999999, 10.9999999999 and 0.009999999999. Independent almost-cent test reproduced this remaining gap. Coordinator replaced tolerance with finite/range-checked exact cent round-trip equality; established values such as0.29 remain accepted. Caller validation precedes reservation/provider dispatch. | Corrected after second probe. The client already formats %.2f, so the initial gap was silent rounding acceptance, **not** demonstrated provider truncation, undercharge or real financial loss. |

Unknown/pending/timeout outcomes remain held; request-processing responseCode2001 is not charge approval. HPP session creation preserves its usable-page response while persisting pending payment state. Direct execution remains independent of HPP setup. No invented enquiry/provider fallback exists. Earlier provider research remains the authority for the documented recovery limitation; this review made no new external provider calls or fresh claims about provider availability.

## Independent checks

Ignored Go overlay probes are retained in `.run/programmable-payment-rereview/probe_test.go`, mapped to a virtual service test file by overlay.json. They add child workflow fake readers/reservation methods and explicit persistence failure injection; all provider traffic is loopback httptest with synthetic merchant/key values. Repository behavior is in memory, so these tests do not prove SQL locking, settlement or provider reconciliation. No actual credentials, paid transactions, SMS/provider requests, API startup, shared database or Production action.

First expanded overlay race run failed solely at the almost-cent acceptance test; existing tests and the other new workflow probes passed. Original source report's earlier failures and hashes are historical. Final execution and reviewed hashes are recorded below after the coordinator's exact precision fix.

## Remaining mandatory gates

Direct-only uncertain-result recovery is still blocked on a qualified provider contract using the actual Direct credential model. HPP_GETTRANINFO remains the existing HPP-qualified lookup; no Direct-credential substitution or endpoint is invented. This is still PROG-16/full PROG-17 scope, not waived by local hardening.

Server-authoritative order pricing/amounts, transaction ownership through authenticated HTTP, trusted merchant restrictions, real durable reservation/concurrent ceiling checks, old JS/Flutter consumers, sandbox/provider contract behavior, subscription activation, same-candidate Development/Staging E2E, independent full security review, authorized release and post-release verification remain their own mandatory evidence. Comparing a response to a caller's amount does not prove trusted pricing. No task is marked done here.

JS and Flutter SDK public DTO/method surface remains unchanged by these corrections, independently no package implementation/version change required for this slice; existing unknown/status handling still needs integration compatibility evidence for each SDK. Skills/release notes must accurately describe unknown/hold behavior and the unresolved recovery boundary without advertising unavailable operations. No packages, skills or deployment changed during this review.

## Final frozen evidence

Full payment package race run with independent overlay: PASS, service1.617s,117 test/subtest pass events, zero skips; other payment packages compile with no test files. Exact command uses `go test -overlay <workspace>/overlay.json ./internal/modules/payment/... -count=1 -race -json`, cached Go toolchain, application DATABASE_URL unset and compiler temporary files inside workspace. Full structured result retained at `.run/programmable-payment-rereview/final-test.jsonl`.

Four-file manifest `.run/programmable-payment-rereview/source-manifest.json`, aggregate SHA-256 `23add1ec6a44413bb1c2e41f0861d4e84cc183974bd408001ee32e6382082375`. All four reviewed source/test hashes stayed unchanged during the final run:

- `backend/internal/modules/payment/service/payment_service.go`: `ed2683af18314d5c9359c3d23b74eaa3429d58f4c194bad84296ea8c2498ccbd`
- `backend/internal/modules/payment/service/payment_security.go`: `5e7ef9c1cc50f2306108cb5dcc1464bf59daa8984294d294ec9bd16c84331956`
- `backend/internal/modules/payment/service/programmable_outcome_test.go`: `c566c0e5ba26ad9961df94d9d8d75e33873f7700175cae0d463edbb182c6ef84`
- `backend/internal/modules/payment/service/save_gateway_test.go`: `8e1bbc7a6fcf58290e5731de303e4cab5489fe943a76b45a95d61c8a8b164d25`

Targeted coordinator corrections accepted at these hashes, with the independence qualification and remaining gates above. Review source ownership released.
