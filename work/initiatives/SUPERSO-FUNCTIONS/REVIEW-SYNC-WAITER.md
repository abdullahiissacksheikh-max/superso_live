# Independent synchronous waiter review

Reviewer: sdk agent, independent of root-authored waiter/native authority delta. Updated: 2026-12-11T18:46:15.016588+00:00

Scope waiter/**, nativeauth/native.go invoke-status operation addition, corresponding nativeauth/native_test.go and main Polling assembly. Reviewer owns waiter/review_test.go and this record only; no production edits. No review or approval of reviewer's application SDK/client source. Native auth tests use actual disposable PostgreSQL/native key/user boundary; poller tests use trusted state readers only. No handler, runtime, encrypted gateway, provider, worker or stage executes.

## Finding and correction

**SW-01 corrected; independently reproduced/retested:** a reader returning terminal metadata with nil error after wait context expiry caused Polling.Wait to return nil. Reviewer deterministic10ms case waits until ctx.Done then returns a valid terminal projection; initial source returned nil (log .run/functions/sync-waiter-review-regressions.jsonl). Author added ctx.Err check immediately after successful InvocationStatus read, before accepting terminal/shape. Final negative returns context deadline error; no execution timeout or state mutation is fabricated.

## Verification and scoped disposition

Independent go test -race -count=1 -json waiter/nativeauth: {'waiter': Counter({'pass': 12}), 'nativeauth': Counter({'pass': 3})},0fail/skip; matchingvet2packages exit0. Log .run/functions/sync-waiter-reviewed-final.jsonl. No remaining blocking defect found in scoped source; local waiter review PASSED.

Default250ms polling permits configured100ms..1s only; invalid intervals reject before reader call. One<=20s child context preserves a shorter caller deadline/cancel and bounds all polling/timers; trusted readers must honor it. Every poll uses private InvocationStatus with unchanged principal/executionID, validates returned ID/project/environment/nonzero absolute deadline/known state, and propagates current actor denial. Wrong ID/environment/zero deadline/unrecognized state deny. The method never invokes a handler or mutates execution/job state. A nonterminal execution at its own deadline returns ErrPending; caller wait context expiry returns its context error, not a manufactured timed_out state. Terminal metadata alone is a wakeup; application separately rechecks current actor-visible durable state and authenticated retained result before200.

Native invoke-status recheck uses write+exact functions:invoke/current key+subject; it does not widen public A02/A03 read-execution permission. Native transaction fixture verifies invoke-only authority succeeds while status read remains denied. Public resolver accepts only fixed A01–A04 operations; clients cannot choose internal operation name. Main installs Polling on the existing native execution store only when default-off Functions flag is enabled, while Inputs/Results/runtime Qualifier remain nil and invocation safely fails503 until qualified adapters exist.

This bounds the waiter context, not a measured end-to-end HTTP latency SLA including custody/admission/final-result RPCs. Real encrypted input/results, actual terminal worker transitions, runtime readiness, actor/custody adapters, distributed polling load/capacity, npm/Flutter live use and Development/Staging/OP/release acceptance remain mandatory. No fake completion, production API/migration, registry publication or infrastructure action occurred.

## SHA-256 snapshot

- backend/internal/modules/functions/waiter/polling.go: 2ccde0e9326d10009f769e6d1acbe766600e5b97198bc03c08a28e3245216320
- backend/internal/modules/functions/waiter/polling_test.go: 588d001bb4f3f0db7cb339d1fdc02c0b3f97f2f007511855460a7b45a04e2b3c
- backend/internal/modules/functions/waiter/review_test.go: 46c819644b9065d54cf5a31b95283786fe01756de3f24e891184b8a1e22f9f02
- backend/internal/modules/functions/nativeauth/native.go: 918cd7f109092f331d08d538ab4be8c19ea861af66ee1edafa270d6e0e78905e
- backend/internal/modules/functions/nativeauth/native_test.go: 74964f84e0d875f26ff1edf7651f4157b04effad3f82200c458dad384b40af84
- backend/cmd/api/main.go: ba92eb374a29e245d76d4a5c2febffddc46e54a1b1c2e0ca16e9bf1f48580192
