# FUNC-PROD-03: Stage-scoped artifact review chain (second instance on one host)
Hierarchy: Product → ENG-048 final completion → M4 Functions production → production Functions code blocker (found by infra)
- Initiative / feature: ENG-048 (owner-directed, 25 December 2026)
- Status: approval (code and local tests complete; independent review open)
- Priority: high (production code blocker)
- Owner: delegated agent (master integration session)
- Reviewer: open. Independent code review required; the author does not self-approve.
- Branch: prep/functions-artifact-stage-scope (local worktree only, not pushed), from local prep/functions-production-b2 a886e2d
- Scope / file ownership: artifact review chain only. `cmd/functions-artifact-review/*`, `cmd/functions-artifact-scan/*`, `internal/modules/functions/credfile/*`, `internal/modules/functions/supervisorproof/{dispatch.go,policy.go,review_socket_test.go}`, `internal/modules/functions/nativeassembly/{profile.go,review_socket_test.go}`. Not touched: workerengine, observer, authority, `supervisorproof/authority.go` (concurrent P6 work on prep/functions-production-b2).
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

## Production-like configuration (for infra; config, not code)
- Units `superso-artifact-{intake,workload,verify,manifest,observe,scan}-production.service`, `RuntimeDirectory=superso-artifact-review-production` on the intake unit.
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

## Reproducible binaries (linux/amd64, go1.25.0, `CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags='-s -w -buildid='`, built twice, second after `go clean -cache`, identical)
- api `c69419ada1c779d22acd5ae7b042f30232af70579832ecba4b84ffbd073cc8c2`
- functions-artifact-review `e7f556caed30b6b6c13edfa6412de07f29a0a29f66e0a575ae891a07bdcca833`
- functions-artifact-scan `d75e61b3ea42131ea8036b5152500309b8d310c72d5a857e3f1c8cc1aee87eb2`
The api digest differs from FUNC-PROD-02 because of the profile/supervisorproof change and because the base includes later P6 commits.

## Remaining gaps / risks
- Independent review is open. No staging or production run of a second instance has been done. Real systemd units and the tmpfs RuntimeDirectory were not exercised.
- The allowed stage suffixes are a fixed set. Any other instance naming (for example `@production` templates) is refused by design and would need a code change.
- The unscoped default root and unit names remain usable by any stage (previous behaviour). Production should use the scoped names so the stage binding applies.
- The concurrent P6 edits on prep/functions-production-b2 must be merged with this branch. No file overlap is expected.

## Session history
- 25 Dec 2026: pending → in-progress → approval (independent review open).
