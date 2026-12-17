# Independent review: native owner deployment routes

Updated2026-12-11. Author: root. Independent reviewer: database specialist. Status: PASSED for local owner HTTP/SQL integration only. Ownership reviewed: control/deployments_http.go and author test, deployment DI branch in control/http.go and Store field, migrations.go006 registration. Reviewer edited only control/deployments_http_review_test.go and this record. This does not review or approve the reviewer's readiness worker implementation.

The checks used actual Fiber native dashboard JWT/account middleware and native deployment services against self-owned disposable PostgreSQL. Dedicated profile signatures and validator authority were explicitly synthetic. No adapter, handler, sandbox, shared database, secret, provider, Production or runtime qualification was accessed.

## Finding DH01 and correction

Static review identified a new startup panic for Handler.Service containing a typed nil *control.Store: the DI type assertion succeeded before dereferencing native.DeploymentPlane. Root added native!=nil before that dereference. Root corrected this before the first independent test binary compiled, so no executed pre-correction panic is claimed. TestReviewTypedNilDeploymentHandlerDoesNotPanic now verifies registration succeeds without panic.

## Independent evidence

`go test -race -count=1 -json ./internal/modules/functions/control -run 'TestNativeDeploymentHTTP|TestNativeActivation|TestReview(Deployment|TypedNilDeployment)'`:31 test/subtest passes,0 failures/skips. Evidence: `.run/functions/deployments-http-independent-final.jsonl`. Package vet passed independently.

The three independent reviewer cases verify:

- Actual native M24 prepare202, same-key exact replay, M28 rollback202 to a retained active snapshot, bounded pending readiness admission429 with Retry-After60, and pristine M29 cancellation202/replay. SQL confirms exactly two readiness jobs, one prepare audit, no physical lease and the unchanged active deployment/generation. Artifact charge was created using the real native direct ledger fixture; actual artifact/build/validator qualification remains synthetic.
- An explicitly injected deployment plane with a different actual *sql.DB pool fails503 rather than using that foreign database or silently falling back to the live primary plane. Both primary cancellation intent and foreign audit state remain unchanged.
- Typed-nil handler registration no longer panics.

Author cases independently rerun cover missing qualification503 for prepare/rollback, rollback CAS conflict, malformed/unknown/duplicate/null/case-alias bodies, required idempotency/owner, origin/query/encoded-body denial, current owner project ancestry, active deployment cancellation409 and no-store responses. Existing activation tests verify the working pointer survives rejected replacement and concurrent CAS.

006 registration follows005 in the existing module migration list; no competing identifier or shared migration application was introduced. The underlying006 SQL and deployment service review remain separately recorded in REVIEW-DEPLOYMENTS.md. This review does not authorize startup or migration of any shared environment.

## Exact reviewed snapshot

| File | SHA256 |
|---|---|
| control/deployments_http.go | cd4d3a38741bf14d69909990f6af53b8e22cf2d4cf430b3c604936c1ea023b19 |
| control/deployments_http_test.go | 4211b3634b04462f0af5ed3d4b62d87d20ea1ca7711717f14837e6e2d298668e |
| control/deployments_http_review_test.go | 4f8ed28ab1203731270f1609ba8f6a6fd1594f948e84e30d29fda9c22a9bfe80 |
| control/http.go | ea9d4ca423d3288adf68f1ec3388ad5e1df673f40736e61fc0eea89b5ab55345 |
| control/store.go | c2d47efd0be8dac4982d6b613a8d833f09ca51d6f2f230e785a1d4a5d5ef9b1c |
| migrations/migrations.go | 26013a32a7abc854a73e2d103183d4aada4c8e09fef80babf52701e3124afe5b |

Paths are relative to backend/internal/modules/functions. Reviewer source is frozen after these checks. Native trusted signer/validator, private worker/guest probe, physical readiness, native logs/accounting/teardown adapters, actual language lifecycle and integrated Development/Staging/production/release acceptance remain open. No full IMP06/platform approval is implied.
