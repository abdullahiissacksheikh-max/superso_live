# FUNC-PROD-02: Functions production blockers P4, P6, P12 (engineering package, workstream B)
Hierarchy: Product → ENG-048 final completion → M4 Functions production → FUNC-PROD-01 decisions D3, D4, D20
- Initiative / feature: ENG-048 (owner-directed workstream B, 24–25 December 2026)
- Status: approval (code and local tests complete; independent review and a staging rerun are open)
- Priority: high (documented production blockers)
- Owner: workstream B agent (delegated by the master integration session)
- Reviewer: open. Independent code review required; the author does not self-approve.
- Branch: prep/functions-production-b2 (local worktree only, not pushed), from prep/functions-production-candidate b1819e2
- Target environment: none. Local unit tests, a throwaway local PostgreSQL 16 and a local Lima VM only. No staging, production or VDS access.
- Credential reference/purpose: none used
- Backend/API impact: patch (authority, observer, launcher, supervisorproof internals; no public HTTP contract change)
- JS SDK impact: no change. Flutter SDK impact: no change. JS skill impact: no change. Flutter skill impact: no change.
- Dependencies: FUNC-PROD-01 owner decisions D3 (P4), D4 (P6), D20 (P12); staging rerun of the same candidate

## Objective
Permanent correctness fixes for the documented production blockers, without the staging-only observer relaxation 960a8690 (not introduced; no ObjectRecorded check is relaxed).

## What changed
- **P4, per-content custody ticket poisoning (commit 6edc995).** The authority ledger gives each observer ticket a contiguous chain of hold generations (`hold-<ticket>` = generation 0, unchanged format; `hold-<ticket>.<n>`). A new object for the same content may open a new generation only if the latest put was aborted, or its hold is older than 120 s by the authority's own durable record (the hold file's mtime). Earlier generations are never rewritten, so an object that was committed late still verifies stat/open. Reads never create generations. One object per ticket stays in flight. Fixes option (a)/(b) of D3 inside the authority. The observer ticket store is unchanged.
- **P12, typed refusal reasons (commit 9cc578d).** A refusal still closes the connection with no reply, so clients learn nothing. The operator log (stderr/journald) gets one rate-limited line per purpose and reason (10 s window, with a suppressed count). Reason codes: `request`, `subject`, `observer-record:<purpose>`, `ledger-pin|busy|state|hold-mismatch|generations|binding|terminal|aborted|unpublished`, `launcher-stop`, `launcher-pin`, `reply-size`. No subject, binding, ticket, path or key is logged.
- **P6, automatic recovery of stuck build/readiness leases (commits 9cc578d, 3a86091).**
  - Observer `recover` verifier (physical role) for build and readiness. It requires the canonical physical subject without a bearer token, a pinned worker and launcher, an owner-pinned project, and a fresh launcher stop record, signed by the pinned key and matching the subject. The stop record can be measured or NotStarted. It also requires the DB to show the lease open, current and expired (5 s grace, DB clock) for that job, worker and generation. Worker revocation does not block cleanup.
  - Observer `recover-unmetered`, for a lease that no launcher recorded. This covers staging readiness d2dec3ae, where the worker died after claim. It runs the same checks, but no fresh matching stop may exist, and the job deadline + 120 s must have passed by the DB clock. The launcher bounds every guest by that deadline.
  - `supervisorproof.Observe` has two paths. With a stop record: recover + meter. Without one: build/readiness only, recover-unmetered, zero usage. Both paths settle only uncertain/WORKER_LOST. `Verify` refuses a zero-duration meter, so a NotStarted record can never meter a normal completion.
  - Launcher (FUNC-PROD-01 D4(b)). After verifying an assignment, any failure before a guest process can exist publishes a signed `NotStarted` stop record. This includes `supervisor.ErrNotStarted`, which Start returns when the launch step never ran. The record has no VM, zero usage and the requested allocation. An assignment that already has a stop record is never started.
  - The authority refuses `launcher-eof` for a NotStarted stop. `recover-unmetered` is a physical, projected purpose, forwarded exactly and only for build/readiness subjects of a pinned launcher.

## Runtime configuration requirements (config, not code; for the release record)
1. Policy observer record lifetime > 61 s (P1).
2. ReadinessKeys must be physical keys, and the lifetime must be > 61 s (P13).
3. EXECUTE grants on Functions DB functions to the API role, plus a post-migration gate (P5 / D7).
4. CAP_SETUID drop-in for the launcher (P8).
5. The authority unit's ReadWritePaths must include its spool and ledger (`/var/lib/superso-functions-authority-<stage>-policy`). Launcher asset/work-root modes must follow the signed G1 units.
6. **New for P6.** The physical observer manifest must list `recover` and `recover-unmetered` in `Purposes`.
7. **New for P6.** Set the physical observer config `ObservationReaderGID` to the observations reader group, and run the observer process as a member of that group. Without it, `recover` stays refused, but `recover-unmetered` still works after the deadline grace.
8. **New for P6.** Re-run `functions-observer role-sql` for the physical role. It grants SELECT on `functions_job_leases(id, job_id, worker_id, project_id, environment, kind, state, generation, lease_expires_at)` and `functions_jobs(lease_id, worker_id, generation)`. Until then, recovery fails closed with a permission error. CheckReadOnlyRole accepts both the old and the new grant sets.
9. **New for P4.** No ledger migration is needed. Existing `hold-<ticket>` files are generation 0. Staging tickets that were already rotated stay valid.

## Test evidence (real runs, 25 Dec 2026, this branch)
- `go vet` (CGO_ENABLED=0) for cmd/... and for the observer, supervisorproof, hostobservation, workerengine and custody packages. GOOS=linux vet for hostworker, supervisor, functions-launcher and functions-worker. All clean.
- macOS unit run (CGO_ENABLED=0): cmd/functions-authority, cmd/functions-observer, observer, hostobservation, supervisorproof, hostworker, supervisor. 151 passed, 0 failed. The scram test is a documented SKIP, not a pass.
- New tests:
  - `TestQuotaLedgerStaleHoldGenerations`
  - `TestRefusalLogIsTypedAndBounded`
  - `TestRecoverUnmeteredRouting`
  - `TestNotStartedStop`
  - `TestNotStartedStopPublication`
  - `TestRecoverBuildAndReadiness` (positive case, plus 22 refusal cases per kind)
  - `TestRecoverWithPublishedLauncherStop`
  - `TestRecoverUnmeteredWithoutStopRecord`
  - `TestObserveUnmeteredRecovery`
  - an OpenLease section in `TestFactsAgainstMigratedSchema`
- DB-backed, throwaway local PostgreSQL 16.13 (macOS): `cmd/functions-observer` `TestFactsAgainstMigratedSchema` and `TestHiddenFactsMatchAPI` PASS. OpenLease runs as the generated physical role on a real expired lease. The policy role is denied.
- Linux arm64 (local Lima VM `obs-uid`, cross-compiled test binaries, PG16 testutil): observer facts PASS, hostworker PASS.
- Linux arm64 full suites, compared with base b1819e2 built the same way in the same VM.
  - **workerengine:** candidate 70 PASS / 2 FAIL; base 64 PASS / 2 FAIL.
    - `TestSupervisedTerminalAndRestart` fails in both: the VM has no `go` binary.
    - `TestCustodyRecoveryCallbackSnapshotsCannotRewriteAuthority` failed in the candidate's full run. It passed twice in isolation on both the candidate and the base.
  - **custody:** candidate 118 PASS / 42 FAIL. Base, with the base-only hang in `TestOfficialCandidateDualSDKNativeCipherPipeline` skipped, 121 PASS / 38 FAIL.
    - The same 38 tests fail in both. They are environment failures in this VM: no `go` binary, no qualified worker capability, missing `/.run` paths.
    - The candidate fails the skipped test in 0.6 s, where the base hangs.
    - Three tests failed only in the candidate's full run: `TestNativeAssignmentCurrentActorAndUnknownOriginalActorDenied`, `TestRecoveryBrokerFingerprintCannotCommitNativeConfigMutation` and `TestResultsExpiryAndKeyExpiryDuringCipherIO`. Each passed twice in isolation on the candidate, which points to run-order or timing flakes. That is not proven. A CI or Linux host with the full toolchain should rerun both suites before approval.

## Reproducible binaries (linux/amd64, go1.25.0, `CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags='-s -w -buildid='`, built 3 times including once after `go clean -cache`, identical)
- api `7eeb57ee16ce345e61139d6c199b8f83a3df9d492e62acdc2d1ab93fd56326bb`
- functions-authority `14972152567c8f7abc4ff79f975a0bb9455b0e9ac5260203fc6a2a799daa6ee2`
- functions-observer `8dbe13b084d7dfece4aea08c1e981d97a98a055dc58ae397771a5cb03dc3e3e1`
- functions-worker `f6d161fd0eda3a4c93095da2aa4df095a4b3d6b4e025f74424ab37e00f029a2b`
- functions-launcher `258c75f8d6d957cf7acdcd725c3320857756aec6b910320b9160e8e8166992a2`

## Remaining gaps / risks
- Independent review is open. A staging rerun of this exact candidate is open: crash-retry of identical content, a killed worker for build and readiness, and a launcher pre-Start failure.
- P4 bounds re-binding to one new object per content per 120 s. A compromised API could store a duplicate physical copy of identical content after that window. Gateway MaxObjects/MaxStoredBytes bound it, and maintenance reclaims orphans.
- `recover-unmetered` settles with zero usage, so a guest that ran but whose launcher crashed before recording is not metered. The job deadline still bounded it. Physical leftovers remain an operations cleanup item.
- Execution leases without a stop record still need the existing execution path. They are not changed here.
- The custody and workerengine suites have not been run on a fully provisioned Linux host (see the evidence above).
- Linux hostworker launcher integration (a real jailer/VM) was not exercised. Only unit-level publication tests ran.
- `custody/trigger_input_test.go` is not gofmt-formatted. This is pre-existing and was left untouched.

## Session history
- 24 Dec 2026: pending → in-progress. P4/P12/P6 design and implementation.
- 25 Dec 2026: resumed after the usage-limit interruption. Added `recover-unmetered` for the d2dec3ae case (no stop record). Commits 6edc995, 9cc578d, 3a86091. Local and DB-backed tests above. Reproducible binaries. → approval (independent review and staging rerun open).
