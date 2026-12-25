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
- **P4, per-content custody ticket poisoning (commits 6edc995, 06f0423).**
  - The authority ledger gives each observer ticket a contiguous chain of hold generations: `hold-<ticket>` is generation 0 (unchanged format), then `hold-<ticket>.<n>`.
  - A new object for the same content may open a new generation only if the latest put was aborted, or if its hold is older than 120 s by the authority's own durable record (the hold file's mtime).
  - Earlier generations are never rewritten, so an object that was committed late still verifies stat/open. Reads never create generations.
  - A superseded generation whose put never finished can only be aborted (`ledger-superseded`). So at most one put per ticket can still publish: the latest generation. (Correction: the previous text said "one object per ticket stays in flight". Before 06f0423, a stale unfinished put and its successor could both proceed.)
  - Known limit: after 4096 generations the content is refused with `ledger-generations`, and recovery is an operator action on the ledger.
  - The observer ticket store is unchanged.
- **P12, typed refusal reasons (commits 9cc578d, 06f0423).**
  - A refusal still closes the connection with no reply, so clients learn nothing.
  - The operator log (stderr/journald) gets one rate-limited line per purpose and reason: a 10 s window, with a suppressed count.
  - Reason codes: `request`, `subject`, `observer-record:<purpose>`, `ledger-pin|busy|state|hold-mismatch|superseded|generations|binding|terminal|aborted|unpublished`, `launcher-stop`, `launcher-pin`, `reply-size`.
  - A purpose that has no role is logged as `invalid`, never echoed. No subject, binding, ticket, path or key is logged.
- **P6, automatic recovery of stuck build/readiness leases (commits 9cc578d, 3a86091, b1ab93b).** Commit 3a86091 alone did NOT settle the NotStarted or unmetered cases (review B1), and its `recover-unmetered` rested on API-controlled facts (review B2). Both are fixed in b1ab93b.
  - **Engine (B1).** New `workerengine.UnmeteredRecovery`.
    - `supervisorproof.ObserveRecovery` reports `unmetered=true` only after a proof. Either an approved `recover`, plus `stopped`, plus an all-zero NotStarted meter; or an approved `recover-unmetered`.
    - `recoverOne` then uses `finishUnmetered`: uncertain/WORKER_LOST with zero usage only. The allocation comes from the engine's own immutable profile: canonical for build, the retained profile for readiness, the configuration for execution. It skips `Metering.Verify` and `Teardown.Stop`, which cannot exist for these cases.
    - A metered stop still goes through `Verify` and `Teardown.Stop`. `Observe` is metered-only.
    - `Verify` refuses a zero-duration meter, so a NotStarted record can never meter a normal completion.
  - **Observer `recover` (build/readiness).** Requires all of:
    - the canonical physical subject, with no bearer token;
    - a pinned worker and launcher, and an owner-pinned project;
    - a fresh stop, signed by the pinned launcher key, that matches the subject (measured or NotStarted);
    - the DB showing the lease open, current and expired (5 s grace, DB clock) for that job, worker and generation.
  - **Observer `recover-unmetered` (build/readiness; staging readiness d2dec3ae).** Every lookup is keyed by the DB-anchored lease ID, never only by the API-presented subject hash (B2a).
    - Requires an observations reader (B2d).
    - Refused if ANY stop exists for the lease or the binding, fresh or stale (B2b).
    - If the launcher's signed launch marker exists, the observer clock must be past its signed deadline + 120 s. The marker deadline is the later of the assignment deadline and the supervisor run deadline, at most 300 s after launch.
    - If no marker exists, no launch ever began, and the lease must have been expired for 60 s by the DB clock. The mutable `functions_jobs.deadline_at` is no longer used (B2c).
    - Clock-skew bounds (B2e): launcher host vs observer host must stay under 120 s; DB vs launcher host must stay under 60 s.
  - **Launcher (FUNC-PROD-01 D4(b), b1ab93b).** After verifying an assignment:
    - It refuses any lease that already has a stop record or a launch marker.
    - It writes an exclusive, signed `launcher-start-<lease>` marker before any step that could create a guest. A lease launches at most once.
    - Any failure before a guest process can exist publishes a signed NotStarted stop. This includes `supervisor.ErrNotStarted`, which Start returns when the launch step never ran.
    - Every stop is also linked as `launcher-stop-lease-<lease>`, exclusively, so there is one stop per lease.
  - **Authority.** It refuses `launcher-eof` for a NotStarted stop. `recover-unmetered` is a physical, projected purpose, forwarded exactly and only for build/readiness subjects of a pinned launcher.

## Runtime configuration requirements (config, not code; for the release record)
1. Policy observer record lifetime > 61 s (P1).
2. ReadinessKeys must be physical keys, and the lifetime must be > 61 s (P13).
3. EXECUTE grants on Functions DB functions to the API role, plus a post-migration gate (P5 / D7).
4. CAP_SETUID drop-in for the launcher (P8).
5. The authority unit's ReadWritePaths must include its spool and ledger (`/var/lib/superso-functions-authority-<stage>-policy`). Launcher asset/work-root modes must follow the signed G1 units.
6. **New for P6.** The physical observer manifest must list `recover` and `recover-unmetered` in `Purposes`.
7. **New for P6.** Set the physical observer config `ObservationReaderGID` to the observations reader group, and run the observer process as a member of that group. Without it, both `recover` and `recover-unmetered` are refused (fail closed), and stuck build/readiness leases are not recovered. This corrects the earlier text, which said `recover-unmetered` would still work.
8. **New for P6.** Re-run `functions-observer role-sql` for the physical role. It grants SELECT on `functions_job_leases(id, job_id, worker_id, project_id, environment, kind, state, generation, lease_expires_at)` and `functions_jobs(lease_id, worker_id, generation)`. Until then, recovery fails closed with a permission error. CheckReadOnlyRole accepts both the old and the new grant sets.
9. **New for P4.** No ledger migration is needed. Existing `hold-<ticket>` files are generation 0. Staging tickets that were already rotated stay valid.

## Exact infrastructure change list for the staging rerun package (P4/P6/P12)
Placeholders: `<stage>` (staging), `<deployment>` (the stage deployment UUID), `<phys_role>` (physical observer DB role), `<db>` (stage database), `<reader_gid>` (launcher observations reader group, the same GID as the physical authority's `ReaderGID`).

1. **Binaries (all five change; swap together).** api, functions-authority, functions-observer, functions-worker and functions-launcher, at the digests listed below.
   - The API carries the new `Observe`/`Verify` logic.
   - The worker and launcher share hostworker (launch marker, NotStarted publication, already-recorded/started guard).
   - The authority carries P4, P12 and the `recover-unmetered` route.
   - The observer carries the verifiers.
2. **Physical observer owner manifest.** Add `"recover"` and `"recover-unmetered"` to `Purposes`, then re-pin the manifest SHA-256 in the observer config (`ManifestSHA256`). `Launchers` must pin every build and readiness launcher certificate with pool, runtime and observation key, exactly as in the physical authority profile. The `Workers` and `Projects` pins are unchanged.
3. **Physical observer config (JSON, exact field).** Add `"ObservationReaderGID": <reader_gid>`, then re-pin the config SHA-256 on the observer command line.
   - Allowed only for role `physical`; the observer exits 78 for any other role.
   - The observer opens `/var/lib/superso-functions/observations/<deployment>`. That directory and every parent must be root-owned, with no group or world write. The directory itself must be mode `02750`, group `<reader_gid>`.
4. **Physical observer unit.** Add the observer's service user to group `<reader_gid>` (for example `SupplementaryGroups=` with that group). Add `ReadOnlyPaths=/var/lib/superso-functions/observations/<deployment>`, or make sure the path is not hidden by `ProtectSystem` or `InaccessiblePaths`.
   - Without these, both `recover` and `recover-unmetered` are refused (fail closed).
   - The launcher writes two new kinds of file, `launcher-start-<lease>.json` and `launcher-stop-lease-<lease>.json` (mode 0640). They go in the same directory, and through the same code path and permissions, as the existing `launcher-stop-<binding>.json` (`ReadWritePaths` for observations in the launcher unit), so no permission change is expected. Verify this in the rerun. The observer only reads these files.
5. **Physical observer DB role (incremental; run as postgres, one transaction).** The role already exists, so this is a grant delta, not the full `role-sql` script (which starts with `CREATE ROLE`):
   ```sql
   BEGIN;
   GRANT SELECT(lease_id,worker_id,generation) ON public.functions_jobs TO <phys_role>;
   GRANT SELECT(id,job_id,worker_id,project_id,environment,kind,state,generation,lease_expires_at) ON public.functions_job_leases TO <phys_role>;
   COMMIT;
   ```
   - Rollback: `REVOKE SELECT(lease_id,worker_id,generation) ON public.functions_jobs FROM <phys_role>; REVOKE SELECT(id,job_id,worker_id,project_id,environment,kind,state,generation,lease_expires_at) ON public.functions_job_leases FROM <phys_role>;`.
   - Verify by starting the observer with `check`: CheckReadOnlyRole must pass. It rejects any column outside `observer.AllowedColumns(<stage>, "physical")`, and these columns are inside it.
   - No token hash, sealed claim reply or claim key column is granted.
   - A new role built with `functions-observer role-sql <phys_role> <db> <stage> physical` already includes these grants.
6. **Policy authority ledger.** No migration. The directory `/var/lib/superso-functions-authority-<stage>-policy` keeps its pin. Existing `hold-<ticket>` files are generation 0, and new `hold-<ticket>.<n>` files are created there. The authority unit's `ReadWritePaths` must already include it (item 5 of the requirements above).
7. **Operator logs (P12).** No config change. Watch the authority's journal for `functions-authority refused purpose=... reason=...`. On the policy authority, during an identical-content crash retry, expect `reason=ledger-hold-mismatch` for at most 120 s after the interrupted put, then success.
8. **Unchanged.** Policy observer, ticket store, gateway, API configuration and DB migrations. Execution recovery (`execution-recover`) is unchanged.
9. **Rerun checks.**
   - (a) Interrupt an upload after the gateway publish, then re-upload identical bytes: refused for ≤120 s, then succeeds, and the earlier object stays readable if it was committed.
   - (b) Kill a build worker and a readiness worker after the VM started: settles WORKER_LOST with metered usage via `recover`.
   - (c) Kill a worker after claim, before launch (the d2dec3ae case): there is no marker, and it settles WORKER_LOST unmetered via `recover-unmetered` about 65 s after lease expiry.
   - (c2) Kill a launcher mid-run (after the guest starts, before any stop): it settles unmetered after the marker's signed deadline + 120 s.
   - (d) Force a launcher failure before start: a NotStarted stop is published, then settles via `recover`.
   - (e) No break-glass DML is used.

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
