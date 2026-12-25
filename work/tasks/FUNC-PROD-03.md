# FUNC-PROD-03: Stage-scoped artifact review chain (second instance on one host)
Hierarchy: Product → ENG-048 final completion → M4 Functions production → production Functions code blocker (found by infra)
- Initiative / feature: ENG-048 (owner-directed, 25 December 2026)
- Status: approval. Round 2 re-review approved 92fd460 (with nits) and a528711. The nit-1 hardening (round 3) awaits review confirmation.
- Priority: high (production code blocker)
- Owner: delegated agent (master integration session)
- Reviewer: independent security review round 1. cf84971 REQUEST CHANGES (B1 blocking, plus one nit); 1ec02b8 APPROVE WITH NITS. Fixes are new commits; re-review is open.
- Branch: prep/functions-artifact-stage-scope (local worktree only, not pushed), from local prep/functions-production-b2 a886e2d
- Scope / file ownership: artifact review chain only. `cmd/functions-artifact-review/*`, `cmd/functions-artifact-scan/*`, `cmd/functions-artifact-supervisor/*`, `internal/modules/functions/artifactchain/*`, `internal/modules/functions/credfile/*`, `internal/modules/functions/supervisorproof/{dispatch.go,policy.go,review_socket_test.go}`, `internal/modules/functions/nativeassembly/{profile.go,review_socket_test.go}`. Not touched: workerengine, observer, authority, `supervisorproof/authority.go` (concurrent P6 work on prep/functions-production-b2).
- Target environment: none. Local unit tests and the local Lima VM `obs-uid` only. No staging, production, VDS, ssh, deployment, push or secrets.
- Credential reference/purpose: none used
- Backend/API impact: patch (optional pinned config fields; no public HTTP contract change)
- JS SDK impact: no change. Flutter SDK impact: no change. JS skill impact: no change. Flutter skill impact: no change.
- Dependencies: FUNC-PROD-02 candidate (base); infra unit files for a production instance

## Problem
The review chain could not run a second (production) instance on the same host. Unit credential directories, the intake runtime root and the API review socket were constants (`/run/credentials/superso-artifact-<role>.service`, `/run/superso-artifact-review`, `/run/superso-artifact-review/request.sock`, `/run/credentials/superso-artifact-scan.service/`).

## What changed
- **Unit names (credential paths).** Both binaries take the credentials directory from systemd's `CREDENTIALS_DIRECTORY`. `credfile.Unit` accepts only `/run/credentials/superso-artifact-<role>.service` (unchanged staging names) or `/run/credentials/superso-artifact-<role>-<stage>.service`, `<stage>` ∈ {staging, development, production}. Clean path, no traversal, no other prefix. A stage-scoped unit is refused unless the signed `config.json` (review roles, scan) or `intake.json` `Public.Stage` equals `<stage>`. Unscoped names keep the previous behaviour.
  - functions-artifact-review: same five roles (verify, manifest, workload, intake, observe), the same EvalSymlinks check, the same per-file checks.
  - functions-artifact-scan: when `CREDENTIALS_DIRECTORY` is unset it reads the old path `/run/credentials/superso-artifact-scan.service/<name>` unchanged. When set, it must be a scan unit and resolve to itself (EvalSymlinks).
  - `credfile.Acceptable`: the 0440 root:root systemd exception also applies directly inside the stage-scoped unit directory. Same mode, owner and no-nesting rules.
- **Intake runtime root.** New optional `intake.json` field `RuntimeRoot` (`json:",omitempty"`, last field; the exact canonical round trip of an existing intake.json is unchanged). Absent = `/run/superso-artifact-review`. Otherwise it must match `^/run/superso-artifact-review(-(staging|development|production))?$`, be absolute and clean, and a stage suffix must equal `Public.Stage`. The socket (`request.sock`), `private/` spool and `receipts/` view derive from it. The tmpfs check, `0700` spool, `0660` socket chmod, receipt mode/no-follow checks and peer-UID check are unchanged and apply to the configured root.
- **API side.** New optional native profile field `ReviewSocket` (`json:",omitempty"`; covered by the existing raw-file SHA-256 pin). Absent = `sp.ReviewSocket` = `/run/superso-artifact-review/request.sock`. A configured value requires `ReviewTransport`, must be exactly `<valid root>/request.sock`, and a stage suffix must equal the profile stage (`sp.ReviewScope`). `sp.Policy.ReviewSocket` carries it; `RequestReview` re-checks scope before dialling. The peer-UID check before any payload is unchanged.

## Review round 1 fixes
- **B1 (blocking): host supervisor unit names.** The supervisor launched every role as a transient unit with fixed staging names. Its Reset could stop the other instance's units (infra reproduced both with systemd 255.4).
  - New optional supervisor.json `Stage` field. It is the last struct field, marked omitempty.
    - Absent: the unscoped `superso-artifact-<role>.service` names and the same `Args` sandbox properties, byte for byte. An existing pinned config still round-trips exactly.
    - Set to staging, development or production: every `Role.Unit` and every Reset target is `superso-artifact-<role>-<stage>.service` (`artifactchain.UnitName` / `StageRoles`).
  - `SystemdRunner.Args` refuses a role whose unit is not its own stage's name. `Reset` accepts only its own stage's five names, replacing the old global regex. `Daemon.Startup` and the post-failure reset iterate only their own stage's roles. The five roles stay supervisor-created transient units.
  - `artifactchain.CheckStage`, applied by the supervisor at start, checks a set Stage:
    - Spool and Proofs must be exactly `<root>/private` and `<root>/receipts` of one intake root that serves the stage. For production that root is `/run/superso-artifact-review-production`. The unscoped root is accepted only for staging. A Stage that differs from its root's stage is refused.
    - Users must name exactly the five roles, with five distinct accounts.
  - One supervisor cannot see the other instance's accounts. Separating production accounts from staging's is therefore an enrollment check, documented in code, not a runtime check.
- **Nit: unscoped values only for staging.** These now accept an empty suffix only for stage `staging`:
  - `sp.ReviewScope` and the new `sp.ReviewRootScope`
  - the review binary's `unitScope`
  - the scan binary's `stageBound`
  - `intakeConfig.root()`

  Profile `reviewValid` now requires a stage-scoped ReviewSocket for any non-staging stage that has a ReviewTransport, and refuses a socket without a transport. A production profile without ReviewSocket fails closed instead of dialling the staging intake.

## Review round 2 nits
- **Nit 1 (fixed).** Previously, with Stage absent, CheckStage checked nothing. A production supervisor.json mis-pinned without Stage would keep resetting the unscoped staging units. Now an absent Stage requires Spool = `/run/superso-artifact-review/private` and Proofs = `/run/superso-artifact-review/receipts` exactly; anything else exits 78. Users stay unchecked for the legacy supervisor, as before.
  - Assumption: those are the legacy staging values. They match the intake's fixed `private/` and `receipts/` layout, the intake unit's RuntimeDirectory and the supervisor unit's ReadWritePaths in `deploy/functions/artifact/`.
  - Not verified: the installed staging supervisor.json was not read (no VDS access). Before rollout, infra must confirm its Spool/Proofs equal these values. Otherwise the staging supervisor will refuse to start.
- **Nit 2 (documented, operational rule).** A supervisor with explicit `"Stage":"staging"` and a legacy supervisor (Stage absent) must never both run on the unscoped root `/run/superso-artifact-review`. They use different unit names (`-staging` versus unscoped), so neither would reset the other. But both would take pending directories from the same spool and publish into the same receipts view. Run at most one staging supervisor per intake root. An explicit staging supervisor next to a legacy one must use `/run/superso-artifact-review-staging` with its own intake.

## Production-like configuration (for infra; config, not code)
- Intake unit `superso-artifact-intake-production.service` with `RuntimeDirectory=superso-artifact-review-production`. The supervisor creates the transient role units `superso-artifact-{workload,scan,verify,manifest,observe}-production.service` itself.
- supervisor.json: `"Stage":"production"` as the last key. `Spool` = `/run/superso-artifact-review-production/private`, `Proofs` = `/run/superso-artifact-review-production/receipts`. Five dedicated production role accounts. Re-pin its SHA-256.
- intake.json: `"RuntimeRoot":"/run/superso-artifact-review-production"` as the last key; `Public.Stage` = `production`.
- Native profile: `"ReviewSocket":"/run/superso-artifact-review-production/request.sock"` with ReviewTransport and ArtifactReviews; re-pin the profile SHA-256.
- Staging needs no change.

## Test evidence (real runs, 25 Dec 2026, this branch, go1.25.0, CGO_ENABLED=0)
- `go vet`, darwin and GOOS=linux: cmd/functions-artifact-review, cmd/functions-artifact-scan, credfile, supervisorproof, nativeassembly, cmd/api. Clean.
- macOS `go test -count=1` on review, scan, credfile, supervisorproof and nativeassembly: all ok. 20 top-level PASS. SKIPs are pre-existing: TestOverLimitArchiveIsRefused, plus 11 nativeassembly tests that need a DB. cmd/api: ok, 93 PASS, 31 SKIP.
- Linux arm64 (Lima `obs-uid`, cross-compiled test binaries), all PASS:
  - credfile: 2 PASS, including the linux-only stage-scoped 0440 case.
  - functions-artifact-review: 4 PASS (TestIntake included); TestHarness is a SKIP.
  - functions-artifact-scan: 3 PASS.
  - supervisorproof: 8 PASS (TestPeerBeforePayload included).
  - nativeassembly: 5 PASS; the DB tests SKIP.
- New tests:
  - `TestUnit` and the extended `TestCredentialModes`
  - `TestSelectRole` and `TestIntakeRuntimeRoot` (old unit names give the old roles; the default root stays byte-identical; legacy intake.json stays exact; production config accepted; relative, traversal, trailing-slash, wrong-prefix, unknown-suffix and foreign-stage values rejected)
  - `TestCredentialDir` (scan)
  - `TestReviewSocketDefaultsAndValidation`
  - `TestProfileReviewSocket`

## Round 1 fix evidence (real runs, 25 Dec 2026, go1.25.0, CGO_ENABLED=0)
- `go vet`, darwin and GOOS=linux, clean on review, scan, supervisor, artifactchain, credfile, supervisorproof, nativeassembly and cmd/api. gofmt clean.
- macOS `go test -count=1 -v` on those 8 packages: all ok, 132 PASS, 43 SKIP. The SKIPs are pre-existing DB/harness skips.
- Linux arm64 (Lima `obs-uid`), all PASS, 0 FAIL:

  | Package | PASS | SKIP |
  |---|---|---|
  | artifactchain | 18 | 0 |
  | supervisor | 1 | 0 |
  | review | 4 | 1 |
  | scan | 3 | 1 |
  | credfile | 2 | 0 |
  | supervisorproof | 8 | 0 |
  | nativeassembly | 5 | 11 |
- New tests:
  - `TestStageRolesNeverShareUnitNames`: unscoped, staging, development and production sets are pairwise disjoint; absent Stage keeps the old names.
  - `TestRunnerUnitsAreStageBound`: production args equal staging's apart from the unit name; neither runner launches or resets the other's units.
  - `TestDaemonResetsOnlyItsOwnStage`: run, post-failure reset and startup touch only their own stage.
  - `TestCheckStage`: a mismatched Stage versus the Proofs/Spool root is refused.
  - `TestConfigStage` (supervisor): the legacy config stays exact and accepted; production passes; mismatched roots, shared or missing accounts and unknown stages are refused.
  - Updated nit cases: non-staging with unscoped root, socket or unit, or absent values, is refused.
- Reproducible linux/amd64, built twice (second with `-a`), identical:
  - api `17df6d804fe619de8965411877834ce747efa2128f14f1c5bc9d137742c44e31`
  - functions-artifact-review `a61af5426cba2363f840f5d73e7169e37b1daca8a0006ee04a1d6e2c44c7ad03`
  - functions-artifact-scan `f61e2bec7186798abda887dd72771afc8726ab5c4333760afea74e2232137489`
  - functions-artifact-supervisor `3848d78d17ad1dd652c1ff8c04abb541e04f5565a8bfff64d4b1d086a3ad54bf`

  These supersede the round 0 digests below.

## Round 3 evidence (nit 1, 25 Dec 2026)
- `go vet` (darwin and GOOS=linux) is clean for artifactchain and functions-artifact-supervisor.
- macOS tests pass, 19 PASS. Linux arm64 (Lima `obs-uid`): artifactchain 18 PASS, supervisor 1 PASS, 0 FAIL.
- `TestCheckStage` covers the legacy staging paths (accepted) and production, scoped-staging, mixed, arbitrary and trailing-slash paths without Stage (refused).
- `TestConfigStage` covers the legacy-shaped config: exact round trip, no `Stage` key emitted, accepted. A production supervisor.json without Stage is refused.
- functions-artifact-supervisor (linux/amd64, built twice, second with `-a`, identical): `fec7a77019f171f1b42832e2f068a4a90d461fa956c88bbb49846c06ef705160`. This supersedes the round 1 supervisor digest. api, review and scan are unchanged from round 1.

## Reproducible binaries, round 0, superseded (linux/amd64, go1.25.0, `CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags='-s -w -buildid='`, built twice, second after `go clean -cache`, identical)
- api `c69419ada1c779d22acd5ae7b042f30232af70579832ecba4b84ffbd073cc8c2`
- functions-artifact-review `e7f556caed30b6b6c13edfa6412de07f29a0a29f66e0a575ae891a07bdcca833`
- functions-artifact-scan `d75e61b3ea42131ea8036b5152500309b8d310c72d5a857e3f1c8cc1aee87eb2`
The api digest differs from FUNC-PROD-02 because of the profile/supervisorproof change and because the base includes later P6 commits.

## Remaining gaps / risks
- Independent review is open. No staging or production run of a second instance has been done. Real systemd units and the tmpfs RuntimeDirectory were not exercised.
- The allowed stage suffixes are a fixed set. Any other instance naming (for example `@production` templates) is refused by design and would need a code change.
- Unscoped roots, sockets and unit names now serve only staging (round 1). This is a deliberate change: a development deployment that relied on the unscoped defaults must now configure stage-scoped values.
- Cross-instance role-account separation is an enrollment check, not enforced by a single supervisor.
- The concurrent P6 edits on prep/functions-production-b2 must be merged with this branch. No file overlap is expected.

## Session history
- 25 Dec 2026: pending → in-progress → approval (independent review open).
- 25 Dec 2026: review round 1 REQUEST CHANGES (B1 + nit), confirmed by infra in Lima → in-progress. Fixed as new commits to infra's contract → approval (re-review open).
- 25 Dec 2026: round 2 approved 92fd460 (with nits) and a528711. Nit 1 hardened and nit 2 documented as a new commit.
