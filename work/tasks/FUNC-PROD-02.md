# FUNC-PROD-02: Functions production blockers P4, P6, P12 (engineering package, workstream B)
Hierarchy: Product → ENG-048 final completion → M4 Functions production → FUNC-PROD-01 decisions D3, D4, D20
- Initiative / feature: ENG-048 (owner-directed workstream B, 24–25 December 2026)
- Status: approval (re-review: 06f0423 APPROVE, b1ab93b APPROVE WITH NITS, e554abb APPROVE WITH NITS; N1-a 3e7eca7 pending review; staging rerun open)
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
  - **N1 hardening (re-review nit).**
    - The launch packet now carries `LeaseExpiresAt`, covered by the launch seal: the lease expiry current at issuance (heartbeat-extended), capped by the job deadline.
    - Immediately before writing `launcher-start-<lease>`, the launcher refuses a packet whose sealed lease expiry has passed, or which has none (`observer.begin`, `Packet.LeaseLive`).
    - So a packet can never start a guest after the lease it was issued under expired, even if a manipulated `lease_expires_at` let `recover-unmetered` settle that lease.
    - N1-a (3e7eca7): the existing stop/marker guard runs first. Then, when observation is configured and the sealed expiry has passed or is missing, the launcher writes a signed, exclusive, lease-keyed NotStarted stop and refuses; it never writes `launcher-start`. No guest exists and the lease can never launch afterwards, so recovery settles it as WORKER_LOST with zero usage. Build and readiness leases settle via `recover` plus the zero NotStarted meter. Execution leases, which have no unmetered path, settle via `execution-recover` plus the NotStarted stop.
    - N1-b: `Issuer.sign`, which seals a synthetic expiry of min(deadline, now + 15 s), is unexported and is called only from `internal/modules/functions/launch/launch_test.go`. Production packets come only from `Issuer.Issue`, which uses `signEnvelope` with the expiry read from the database. This is documented on the function in `launch.go`.
    - Scope: this protects against database-fact manipulation while the assignment key holder (the API process, which seals packets) is honest. A fully compromised API process can seal any packet; that is outside what the launcher can check.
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
   - The API carries the new `Observe`/`Verify` logic and seals `LeaseExpiresAt` into launch packets (N1). A new launcher refuses packets from an old API (no sealed expiry), so the API and launcher must be swapped together.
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
8. **Launcher unit (N3, deployment requirement).** The launcher unit must use `KillMode=control-group`, the systemd default; never `process`, `mixed` or `none`. The VM cgroup is a leaf under the launcher unit's cgroup, so stopping or killing the launcher unit must kill every guest of every lease. This guarantee, together with each guest's run deadline, is what `recover-unmetered` relies on for a launcher that died mid-run. Verify it with `systemctl show -p KillMode <launcher unit>` in hostcheck.
9. **Stuck-lease alert and runbook (N4, operations requirement).** A lease whose measured stop record went stale (more than 300 s old) before recovery ran stays leased by design: both `recover` and `recover-unmetered` refuse it (fail closed). Required:
   - An alert on any build/readiness/execution lease that is still `leased` or `running` more than 10 minutes after `lease_expires_at`. Also alert on repeated observer `refused` lines for `recover` or `recover-unmetered`, and on authority `launcher-stop` refusals.
   - A runbook: confirm on the host that no guest of the lease exists (the cgroup is gone). Then use the owner-authorized, audited break-glass settlement (finish WORKER_LOST, mirroring recoverOne), with before/after evidence. Production allows no ad-hoc DML outside that runbook.
10. **Unchanged.** Policy observer, ticket store, gateway, API configuration and DB migrations. Execution recovery (`execution-recover`) is unchanged.
11. **Rerun checks.**
   - (a) Interrupt an upload after the gateway publish, then re-upload identical bytes: refused for ≤120 s, then succeeds, and the earlier object stays readable if it was committed.
   - (b) Kill a build worker and a readiness worker after the VM started: settles WORKER_LOST with metered usage via `recover`.
   - (c) Kill a worker after claim, before launch (the d2dec3ae case): there is no marker, and it settles WORKER_LOST unmetered via `recover-unmetered` about 65 s after lease expiry.
   - (c2) Kill a launcher mid-run (after the guest starts, before any stop): it settles unmetered after the marker's signed deadline + 120 s.
   - (d) Force a launcher failure before start: a NotStarted stop is published, then settles via `recover`.
   - (e) No break-glass DML is used.
   - (f) N1: a packet held past its sealed lease expiry is refused by the launcher, and no launch marker is written.

## Test evidence (real runs, 25 Dec 2026, this branch at b1ab93b)

### Static checks and unit tests
- `go vet` (CGO_ENABLED=0) for cmd/... and for the observer, supervisorproof, hostobservation, workerengine, custody and nativeassembly packages. GOOS=linux vet for hostworker, supervisor, functions-launcher and functions-worker. All clean.
- macOS unit run (CGO_ENABLED=0): cmd/functions-authority, cmd/functions-observer, observer, hostobservation, supervisorproof, hostworker, supervisor. 152 passed, 0 failed. The scram test is a documented SKIP, not a pass.

### New tests
- `TestQuotaLedgerStaleHoldGenerations` (includes the superseded-generation, abort-only rule)
- `TestRefusalLogIsTypedAndBounded`
- `TestRecoverUnmeteredRouting`
- `TestNotStartedStop`
- `TestNotStartedStopPublication` (includes the launch marker and one stop per lease)
- `TestRecoverBuildAndReadiness`: positive case plus 22 refusal cases per kind
- `TestRecoverWithPublishedLauncherStop`
- `TestRecoverUnmeteredWithoutStopRecord`: unmarked/quiet, marker deadline + grace, plus 14 refusal cases per kind
- `TestDirStopsLeaseIndexed`
- `TestObserveUnmeteredRecovery`: ObserveRecovery for measured, NotStarted and unmetered
- An OpenLease section in `TestFactsAgainstMigratedSchema`
- **Engine level (B1):** `TestRecoverExpiredWithSupervisorProof`. It runs `RecoverExpired` with the real `supervisorproof.Authority` as RecoveryAuthority, Metering and Teardown, on a real lease, for the metered, NotStarted and unmetered cases. It asserts the build fails, the lease is uncertain, the job is terminal, the reservation is released, running = 0, and the duration is metered or 0. It also asserts there is no replay.

### DB-backed runs
- **Throwaway local PostgreSQL 16.13 (macOS):** cmd/functions-observer `TestFactsAgainstMigratedSchema` and `TestHiddenFactsMatchAPI` PASS, on the a886e2d code. OpenLease ran as the generated physical role on a real expired lease, and the policy role was denied.
- **Linux arm64, b1ab93b code** (local Lima VM `obs-uid`, cross-compiled test binaries, PG16 testutil): observer facts PASS (OpenLease with the quiet window), hostworker PASS, `TestRecoverExpiredWithSupervisorProof` PASS (all 3 subtests; also PASS in both full workerengine runs).

### N1 (e554abb)
- **New tests:**
  - `TestSealedLeaseExpiry`: launch package. The seal covers `LeaseExpiresAt`; the live window; legacy/zero packets refused; a stale packet can never launch.
  - `TestBeginRefusesExpiredSealedLease`: hostworker. No launch marker is written for a refused packet; one launch per lease; enforced even without observation.
- **macOS:** the eight touched packages report 113 top-level tests passed, 0 failed, 7 skipped. The skips are DB/Linux-only tests.
- **Linux arm64:** launch PASS (4 tests), hostworker PASS.
- **Linux custody suite with N1** (hanging test skipped): 120 PASS / 39 FAIL. Two tests failed here that had passed in every earlier run:
  - `TestNativeAssignmentBuildCallbackMutationAndProofFailClosed`: 10/10 at count=10 on N1.
  - `TestNativeLaunchFromStoredVersion`, which exercises the new `Issue` lease query: 9/10 at count=10 and 20/20 at count=20 on N1. Base was 19/20 and b1ab93b 19/20, with the same `ErrUnavailable` "issue qualified functions worker capability unavailable" message. The new N1 query can only return `ErrStale`.
  - Conclusion: a timing flake that already exists in base, not N1.

### N1-a (3e7eca7)
- **Tests:**
  - `TestBeginRefusesExpiredSealedLease`, extended: missing, expired and expiring-now sealed expiries each produce a verified NotStarted stop for that lease, no marker, and the lease stays unlaunchable afterwards.
  - `TestMeasuredNotStartedStop`, new (authority): for execution and build, the authority answers `stopped` and a zero meter from the NotStarted record, and refuses `launcher-eof`.
  - `TestRecoverExpiredWithSupervisorProof/expired-sealed-lease`, new (engine): the launcher-format NotStarted stop is published and verified with `obs.Read` and `Matches`, the authority statements are derived from it, and `RecoverExpired` settles uncertain/WORKER_LOST with zero usage and the reservation released.
- **macOS:** 114 top-level tests passed, 0 failed, 7 skipped (DB/Linux-only).
- **Linux arm64:** the engine test passed 3 of 3 runs (count=3, all 4 subtests each run), and hostworker and launch pass.

### Flake settlement (coordinator request)
Same VM, same build method. "old" = a886e2d candidate, "new" = b1ab93b candidate, base = b1819e2.

| Test | count=10 old | count=10 new | count=10 base | full runs old (2) | full runs new (2) | full runs base |
|---|---|---|---|---|---|---|
| custody `TestNativeAssignmentCurrentActorAndUnknownOriginalActorDenied` | 9/10 | 10/10 | 8/10 | PASS, PASS | PASS, PASS | PASS, PASS, FAIL |
| custody `TestRecoveryBrokerFingerprintCannotCommitNativeConfigMutation` | 10/10 | 10/10 | 10/10 | PASS, PASS | PASS, PASS | PASS, PASS, PASS |
| custody `TestResultsExpiryAndKeyExpiryDuringCipherIO` | 10/10 | 9/10, then 10/10 | 10/10 | PASS, PASS | PASS, PASS | PASS, PASS, PASS |
| workerengine `TestCustodyRecoveryCallbackSnapshotsCannotRewriteAuthority` | 10/10 | 10/10 | 10/10 | PASS, PASS | PASS, PASS | PASS, PASS |

Further results:
- **Rare one-offs.** These first failed in the new candidate's full run 1, and each was then run count=10:
  - `TestResultsRecoveryPhysicalCancellationCannotMasqueradeAsUnstarted`: 9/10 new, 10/10 base.
  - `TestPreparationReadinessDeadline` (workerengine): 9/10 new, 10/10 base.
  - `TestNativeAssignmentCombinedValidFieldsCannotOverflowOrdinaryFrame`: 10/10 new, 10/10 base.
  - `TestWorkerTLSProjectAIChat`: 10/10 new, 9/10 base.
- **Root-cause finding.** None of these failures is caused by P4, NotStarted or the recover changes.
  - The custody and workerengine fixtures never touch the authority ledger (cmd/functions-authority) or the launcher markers.
  - The only workerengine change on these paths is `finish` → `finishWith(..., unmetered=false)`. It is behaviourally identical: the unmetered branches are not taken.
  - `TimeoutPreparations` and the custody read paths are unchanged.
  - Every failure message is a timing symptom in a 2-CPU VM. Examples:
    - "functions worker lease stale" at fixture claim (15 s lease);
    - "qualified application/functions worker capability unavailable" (short-lived qualification);
    - `TestPreparationReadinessDeadline` sleeping only 20 ms past a DB-clock deadline;
    - the 250 ms key-expiry race in `TestResultsExpiryAndKeyExpiryDuringCipherIO`.
  - The same failures occur on base at similar rates.
- **Not fixed.** These are timing-tolerance issues in pre-existing fixtures, outside this task's scope. They are not skipped.
- **Full-package totals.**
  - workerengine new: 71/2 and 72/1. The persistent failure is `TestSupervisedTerminalAndRestart`, because the VM has no `go` binary.
  - custody new: 119/41 and 112/9; old: 121/39 and 111/10; base: 120/39 and 119/40.
  - About 38 custody failures are environmental in every run: no `go` binary, no qualified worker capability, missing `/.run`.
  - `TestOfficialCandidateDualSDKNativeCipherPipeline` intermittently hangs on base and on the candidate. The second custody run of each candidate stopped there (it was killed or timed out), which is why its counts are lower.

## Reproducible binaries (3e7eca7; linux/amd64, go1.25.0, `CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags='-s -w -buildid='`, built twice, the second after `go clean -cache`, identical)
- api `4a9368ff2c66267e5f7ea5ad40871e8e098d271b07c8b99f845065c3a1d217c6`: changed only by line-number shifts. The N1-b doc comment moved code lines in launch.go, and -trimpath binaries embed line tables. No code change.
- functions-authority `4b999ecf138eed506f591d67a98faff658da5b7a162f3e400b23304b4533b444` (unchanged since b1ab93b)
- functions-observer `30355ce42e4c6090583eae5a8daca71f76c8d9bb1ecc8cacad3cb61c22c9a141` (unchanged since b1ab93b)
- functions-worker `8b02be8e8248be402802fd8beaee525781702f2dd37d20bd0470d191d660de68` (links hostworker)
- functions-launcher `3af44301696a4c71087eadfa9423a1cb3c29132ff557c053e32de3e665aa313d` (N1-a)
- Superseded, do not deploy:
  - e554abb: api 412bde51…, worker 9953fa70…, launcher 8bb3dd75…
  - b1ab93b: api 8da7a280…, worker 49c0cdea…, launcher 0ad1448a…
  - 3a86091: api 7eeb57ee…, authority 14972152…, observer 8dbe13b0…, worker f6d161fd…, launcher 258c75f8…

## Remaining gaps / risks
- Independent review is open. A staging rerun of this exact candidate is open: crash-retry of identical content, a killed worker for build and readiness, and a launcher pre-Start failure.
- P4 bounds re-binding to one new object per content per 120 s. A compromised API could store a duplicate physical copy of identical content after that window. Gateway MaxObjects/MaxStoredBytes bound it, and maintenance reclaims orphans.
- `recover-unmetered` settles with zero usage, so a guest that ran but whose launcher crashed before recording is not metered. Its signed launch deadline still bounded it. Physical leftovers remain an operations cleanup item.
- A stop record that went stale before recovery ran (more than 300 s, for example with the observer down) blocks both paths (fail closed, as the review requested). That lease needs an operator decision; see the alert and runbook requirement (N4, infrastructure change list item 9).
- Under a compromised API role, DB facts such as lease_expires_at stay mutable. The unmarked quiet window relies on them only to know that no launch can begin any more. Marked leases rely only on launcher-signed evidence.
- Execution leases without any stop record still need the existing execution path (`recover-unmetered` is build/readiness only). An execution with a NotStarted stop now settles through `execution-recover` plus that stop, with zero usage.
- The custody and workerengine suites have not been run on a fully provisioned Linux host (see the evidence above).
- Linux hostworker launcher integration (a real jailer/VM) was not exercised. Only unit-level publication tests ran.
- `custody/trigger_input_test.go` is not gofmt-formatted. This is pre-existing and was left untouched.

## Session history
- 24 Dec 2026: pending → in-progress. P4/P12/P6 design and implementation.
- 25 Dec 2026: resumed after the usage-limit interruption. Added `recover-unmetered` for the d2dec3ae case (no stop record). Commits 6edc995, 9cc578d, 3a86091. Local and DB-backed tests. Reproducible binaries. → approval.
- 25 Dec 2026: N1 reviewed: e554abb APPROVE WITH NITS, 36610f2 APPROVE. Added N1-a (a NotStarted stop for an expired sealed lease) and the N1-b note (3e7eca7).
- 25 Dec 2026: security re-review: 06f0423 APPROVE, b1ab93b APPROVE WITH NITS, records APPROVE. Added the N1 sealed lease expiry, plus the N3 (KillMode) and N4 (stale-stop alert/runbook) requirements.
- 25 Dec 2026: independent security review. P4, P12 and the records were APPROVED WITH NITS. P6 got REQUEST CHANGES (B1: no settlement for NotStarted/unmetered; B2: recover-unmetered rested on API-controlled facts). Fixed in b1ab93b (engine unmetered route, lease-keyed launch markers and stops) and 06f0423 (P4/P12 nits). Flake settlement above. → approval (re-review and staging rerun open).
