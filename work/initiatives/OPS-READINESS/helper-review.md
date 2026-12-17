# Independent helper review — 2026-12-07

Reviewer: separate `ops_helpers_review` agent. Scope: repository-local `mailslurp.mjs`, `identity-policy.mjs`, `clipboard.mjs` and associated Node tests. No application changes, provider calls, credentials, OS clipboard, shared data, production access or global configuration used. Source was read before tests; the tested transports were injected mocks/in-memory adapters.

## Initial result: in-progress

`node --test local/engineering-tools/tests/*.test.mjs`: **27 passed, 0 failed**. These are offline helper checks, not live provider or OS clipboard proof.

Actionable defects supplied to the implementation lead:

1. **Run-plan wait/OTP freshness reference:** the JSON plan is prepared before inbox creation, but `wait` requires `policy.since >= createdAt`. Reproduction through exported `main` with `Readable.from` and `{create},{otp}` using a precreation timestamp returned `INVALID_WAIT_POLICY`. Add a safe run-owned creation/trigger reference and an actual offline CLI plan regression test.
2. **Uncertain create cleanup:** `call` uses `Promise.race`; a timed-out create continues. Injected client resolving after 20 ms against a 5 ms deadline produced `REQUEST_TIMEOUT`, then a remote synthetic inbox remained alive with zero tracked inboxes after plan finalization. Abort/drain or bounded late-result cleanup is needed; no automatic retry. Unknown transport outcomes still need explicit TTL/owner follow-up limitations.
3. **Rejected response cleanup and expiry evidence:** a created UUID is tracked only after response/address/expiry validation. Valid returned owned UUIDs with rejected metadata can evade cleanup. Missing returned expiry is currently replaced by requested TTL; this does not prove provider expiry as required by the canonical runbook.

Additional coverage gap: macOS adapter is not exercised by the current tests; an injected executor can verify its argument construction and counter-ownership handling without touching the OS clipboard.

Verified favorable properties: no owner-session fallback in new helpers; placeholder identity cannot authorize; exact Development test-account allowlist; paid provider paths and Production/Staging references denied; no OTP/body output in CLI result construction; leading-zero code preserved; ambiguous/stale/wrong-recipient messages rejected; 429 stops polling; conditional in-memory clear preserves later writes; retrieval timeout does not write a late result.

Independent reviewer has not marked the work done. Implementation lead must correct and request repeat review. Real scoped identity/provider/OS behavior remains separately gated.

## Corrections prepared for lead review

At the lead's explicit follow-up, this reviewer implemented the MailSlurp corrections and offline regressions in its assigned helper files: safe omitted `since` from the run-owned creation timestamp; late known-UUID cleanup after timed-out creation; ownership retained before metadata rejection; missing returned expiry fails closed; CLI reports `validated-extracted` when its callback merely discards the OTP. Added helper README documenting safe use and unavoidable unknown-outcome/process-termination cleanup limits. These changes require the lead's independent review because their author cannot independently approve them.

Repeated full offline suite: **33 passed, 0 failed**. Four new MailSlurp regressions cover complete JSON plan flow, late create cleanup/no retries, rejected metadata cleanup and explicit unknown timed-out outcome. Independently reviewed the lead's clipboard change and two injected-executor tests: empty/malformed change counters now fail closed; fixed executable, no pasteboard reads and generation-owned clearing are covered without OS access. No actionable defect found in those clipboard corrections. No real provider, secret, host clipboard or shared-stage operation was performed.
