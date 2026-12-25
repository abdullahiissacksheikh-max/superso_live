# FUNC-PROD-04: Build-pool P6 defects found in the staging rerun (R2 candidate c5d6841)

- Status: approval → reviewed (independent review APPROVE WITH NITS, 25 Dec); staging verification pending (P6b package)
- Owner of change: Master Integration (ENG-048). Scope: backend Functions host/engine only.
- Base: prep/functions-production-r2 c5d6841 (frozen R2). Branch: prep/functions-production-r2b.

## Evidence (staging, 25 Dec)
First build under c5d6841 (build f2d29828, lease 353b3cea, pool build): launcher@979 exited 78 ~110 ms after the lease with no launch marker and no stop record; the lease stayed `running`; every 10 s the API logged "reconciliation incomplete physical_blocked=1", the physical authority refused `stopped` and `launcher-eof` (launcher-stop), and the observer signed `recover-unmetered` (69×) without the lease settling. Readiness R3–R6 passed with the same binaries. Root cause traced independently by a code-analysis agent and the infrastructure session (offline repro with the real code).

## Defects and fixes
A. **Launch-marker rounding (hostobservation/start.go).** `Start.valid` required `Deadline-Issued <= 300`, with Issued = launch time rounded down and Deadline = deadline rounded up. A build deadline is admission + exactly 5 min with a sub-second fraction, so a launch in the admission second measures 301 and `PublishStart` refused: no marker, no stop, launcher exit 78. Host check: ceil(deadline) − floor(leased_at) = 301 for lease 353b3cea. Fix: allow one second of rounding (`<= MaxLaunchSeconds+1`); the supervisor still enforces the exact bound at full precision. `ReadStart` (observer) shares `valid`, so writer and reader stay consistent.
B. **Unmetered build settlement asked for launcher log-EOF (workerengine/terminal.go).** Every unmetered settlement (no stop record, P6 NotStarted stop, N1-a sealed-expiry stop) went `finishUnmetered → finishWith → logClosure → VerifyFlush → launcher-eof`; the authority refuses launcher-eof without a measured stop, so the transaction rolled back forever (readiness escaped only via the flush.go readiness early return). Fix: `finishUnmetered` sets `LogsIncomplete = true` (no guest ran, so no launcher drain can exist); the lease closes uncertain/WORKER_LOST, zero usage, logs_incomplete=true. No authority change.

## Tests
- New `hostobservation/start_test.go TestStartRoundingBudget`: a fractional-second build deadline launched in the admission second (301) is accepted, 302 refused. Fails on c5d6841, passes with the fix.
- `workerengine/unmetered_recovery_test.go`: the not-started, unmetered and expired-sealed-lease cases now run with a set LogFinalization that refuses launcher-eof (production wiring) and assert logs_incomplete=true. On c5d6841 the three cases fail with exactly the live symptom (Settled 0, Blocked 1); with the fix all four cases pass (Linux arm64 VM, real PostgreSQL 16).
- Affected packages (Linux VM, PG16, Go 1.25.0): hostobservation, hostworker, observer (incl. real-authority e2e), supervisorproof, workerlogs PASS; workerengine PASS in 3 of 4 full runs — one unnamed transient failure in the first run did not recur (consistent with the timing flakes recorded in FUNC-PROD-02).

## Impact
- JS SDK: no change. Flutter SDK: no change. JS skill: no change. Flutter skill: no change (no API contract change).
- Binaries: launcher (marker writer), observer (marker reader), API (engine) at minimum; final digests from the reproducible recipe.
- Staging: one more P6 package (binaries swap) and the remaining R1/R2/build-pool checks plus one plain build. The stuck lease 353b3cea should settle on the next reconciliation pass after the API swap (recover-unmetered is still being signed).

## Independent review (25 Dec): APPROVE WITH NITS, no blockers
- A: 301 is the tight ceiling (r.Limits.Deadline == b.Deadline; rounding adds < 2 s); Start.Deadline is used only by the observer's recover-unmetered wait (deadline + grace), so +1 s is conservative; the exact 5-minute bound stays enforced at full precision (supervisor/plan.go, guestbridge/protocol.go, guestbridge/artifact.go, observer/build.go); no other check has the floor/ceil mismatch.
- B: unmetered=true only for a zero-meter (NotStarted) stop under "recover" or no stop under "recover-unmetered"; independent decisions unchanged; the flag only moves toward incomplete (settlement ORs it); usage/quota/artifact unchanged. B also unblocks execution NotStarted recovery (same launcher-eof deadlock).
- Nits applied (comments + test only, binaries byte-identical): terminal.go and start.go comments; metered case now runs with a verifier and asserts VerifyFlush is consulted and logs_incomplete=false. Not applied (recorded): execution NotStarted and marker-present unmetered engine cases; idempotency fingerprint hashed before the flag (harmless).
- Live watch items: host vs DB clock against the exact 5-minute build bound (staging/production DB is on the same host, same clock); the build completion path (measured stop → launcher-eof drain) has never run live under the candidate.
