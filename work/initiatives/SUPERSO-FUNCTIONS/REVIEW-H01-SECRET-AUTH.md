# H01 tenant-secret authentication review

Independent reviewer: `qa_recovery`; author: `build_recovery`; 2026-12-12. Status: **in-progress — HA01 correction statically reviewed; independent corrected test outcome UNKNOWN after dispatch interruption; required current custody vet separately UNRESOLVED**. Scope only four files in custody/HTTP_AUTH_IMPLEMENTATION_EVIDENCE.json and the exact new TestHTTPAuth allowlist. All four original and corrected frozen hashes matched at their respective static reviews. No source-bound trigger tests, affected vet, W10/workerengine blocked reads, nativeassembly or broad backend verification was accessed or run.

Static review confirms constructor same-DB/typed-nil checks, receiver/DB/transaction/private active-lifetime binding, owned transaction rollback on callback error/panic/cancellation and bounded contexts. Native authentication uses actual pinned retained secret version, current tenant/function/trigger/secret ancestry, revocation/deletion and purpose-qualified wrapping keys. Native SQL fingerprints include complete relevant state and hashed bounded ciphertext/envelope metadata; callbacks are bracketed by currentness comparisons. Exact raw HMAC and SQL time are verified without parsing JSON or returning secret/plaintext/ciphertext. Caller must reauthenticate in actual admission; this metadata is not an admission capability.

## HA01: incomplete aggregate header accounting

VerifyHTTP accumulates header-name bytes but checks the16KiB total only inside its value loop. An empty/nil value list can therefore add bytes past the cap without a check, depending on map iteration order. Independent actual owned SQL/AES/HMAC fixture with64 headers and16385 aggregate name/value bytes authenticated successfully and reached key custody. This is a helper input-budget failure, not an unbounded allocation or claim of deployed/public-route exploitation.

Preserved failing test: `TestHTTPAuthRecoveryHeaderBudgetCountsNamesWithoutValues` in new custody/http_auth_recovery_review_test.go; `.run/functions/http-auth-independent-header-regression.jsonl` records that failure/package fail. Its repeated ordering checks must all reject before key custody after the author correction. No author source/test was changed by the reviewer.

Two other new independent auth-only cases passed in that same capture: an owned key returned alongside provider error is cleared with no authenticated metadata; cancellation after callback-native writes prevents commit and preserves the original trigger revision. These do not turn the failed package capture into success.

## Author correction and independent outcome gap

Root released a narrow author correction: check aggregate bytes immediately after every name, retaining per-value checks and a final total check. Static inspection confirms this covers nil/empty value lists before key work. Corrected http_auth.go SHA256 is `cb25c6de782b632a76fa94736de43f5de47ec009cf203a03ee973fa0591a3064`; the other three author hashes remain unchanged. Reviewer fixture SHA256 `7de4bf93027ea6942e77a97022bcd8d7eacc91d2010623c85e042b506748e87b` remained unchanged. The original failed capture is preserved.

Author reports exact TestHTTPAuth47 race pass events, zero fail/skip and Go exit0, including the unchanged three reviewer cases; HA01-summary.json and the updated author evidence retain that attribution. It is not independent reviewer execution proof.

The reviewer separately started only `go test -race -count=1 -json ./internal/modules/functions/custody -run '^TestHTTPAuth'`, owned tool session21954, with intended log `.run/functions/http-auth-independent-corrected.jsonl`. A later write_stdin collection call returned **“aborted before dispatch”** with no result. Its independent final outcome is **UNKNOWN**; no pass, package completion or exit code is inferred. No retry/rephrase/reassignment, alternate log/process collection or hidden-cause investigation was attempted. The existing static correction review remains valid within its separate scope. This new dispatch gap must not be collapsed into either historical unknown restriction or the affected source-bound verification/custody-vet restriction.

The separately permitted pure `go vet ./internal/modules/functions/httpingress` exited0, evidence `.run/functions/http-auth-independent-pure-vet.log`. It does not substitute for custody vet. No queued custody vet was started by the reviewer.

## Verification boundary

Author current source evidence retains44 permitted auth race passes and a final package-pass event, but its owned wrapper was terminated143 before blocked custody vet; the separate Go process exit was not captured. Earlier pre-boundary vet passed a different http_auth.go hash and does not verify the late bound/context check. Current custody vet remains mandatory and **UNRESOLVED**, with no retry/rephrase/reassignment or broader suite covering the affected verification. Pure httpingress vet is separately permitted. Any later allowed exact-auth pass must not be described as completed whole-component verification while that gap remains.

The44-event/wrapper143 account above is historical before HA01; the later author47/exit0 record is a distinct corrected-source run. Neither upgrades the reviewer's interrupted independent result or resolves required custody vet. Full component/H01 approval and done status remain withheld.

Public route/transport limits, prebuffer/inflight/attempt budgets, immutable HTTP admission proof, actual durable admission, producer/worker qualification and activation remain absent from this slice. Verify's256KiB bound stays unchanged despite the separate mapper's320KiB raw envelope design. All existing verification restrictions remain distinct and unresolved. No guest/provider/tenant/server/network/shared DB/Production action occurred. This report is not implementation approval or a full H01 pass.
