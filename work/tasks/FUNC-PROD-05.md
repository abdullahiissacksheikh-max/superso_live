# FUNC-PROD-05: R2 release branch that contains R1 (prep/functions-production-r2-release)

- Status: passed (local merge and verification). Independent review: pending. Staging/production: not done, not authorized by this task.
- Owner of change: AGENT 02 under Master Integration (ENG-048). Scope: a merge only. No new code. Files changed by this task: the merge resolution and this record.
- Purpose: R2 deployed alone would revert the R1 storage fix (PR #17). This branch is R1 plus R2b, so deploying it cannot revert R1.
- Base: `integration/final-completion` c272276 (R1 / PR #17 head; 3b1b400 + 204 commits, 198 non-merge). Merged: `prep/functions-production-r2b` 4d949dd (3b1b400 + 63). Then `integration/final-completion` a8e41f3, which moved while this task ran. a8e41f3 only adds lines to work/tasks/ENG-048.md and merged without conflict.
- Commits: 2f93171 (merges r2b), 52aaf95 (merges a8e41f3), 01e385d (this record); update 2: 001350f (merges 88a1f3b), 2702c79 (merges 61230e6).

## Merge resolution (reproducible)
`git switch -c prep/functions-production-r2-release c272276 && git merge --no-ff --no-commit 4d949dd` conflicts in exactly six files. All were resolved to the integration side (`git checkout --ours`):

| File | Why integration's side is right |
|---|---|
| frontend/src/pages/projects/storage/StorageProviders.tsx | Superset. It has r2b's `endpoint`/`use_path_style` fields, field order, placeholder and path-style checkbox. It also adds a "Saved (leave blank to keep it…)" placeholder for the stored secret (R1). Every line r2b added is present except the one placeholder line, which integration extends. |
| supersosdk/CHANGELOG.md, supersosdk/README.md, superso_flutter_sdk/CHANGELOG.md, superso_flutter_sdk/README.md | The only difference is the 0.8.0 availability notice and heading levels. Integration imported r2b's notice (c16566f) and then corrected it to verified scope (f9c0e53, published with 0.8.0). r2b's other entries (Flutter Realtime redaction under Security; JS `StorageActionResult`/`cdn_url`) are already in integration's text. Keeping both notices would put two contradictory banners in one file. |
| work/initiatives/SUPERSO-FUNCTIONS/DUAL_SDK_NATIVE_PIPELINE.json | r2b's record is byte-identical to `DUAL_SDK_NATIVE_PIPELINE_REALTIME_080.json` on integration. Integration's record lists it as `previous_record`, so both histories stay in the chain. |

Checks after the merge:
- No Go file conflicted.
- Backend tree compared with r2b: only `backend/internal/modules/storage/{errors,handler,service}` differ, plus the R1 tests.
- Storage package, `go.mod` and `go.sum` are byte-identical to integration. Present: `keepStoredSecrets` (storage_service.go), `ErrProviderSecretRequired` (errors.go, storage_handler.go, provider_secret_test.go).
- The dependency upgrades are integration's frontend ones (34d073e: react-router, vite, axios; frontend/package.json). They match integration exactly. Neither side changed backend go.mod.

**Merging a later r2b head.** Run `git merge <new r2b head>` on this branch. The six files above already hold the resolved text, so new conflicts can only come from new r2b changes. If r2b edits the same SDK notice or pipeline record again, resolve it the same way. The integration notice stays authoritative. A new r2b pipeline record goes into the `previous_record` chain, or replaces the current one if it is a real regeneration. After every incremental merge, rebuild and confirm that the Functions binaries equal the new r2b digests.

## Verification (macOS arm64, Go 1.25.0, local only)
- `CGO_ENABLED=0 go build ./...` passed. `go vet` on `./internal/modules/storage/... ./internal/modules/functions/... ./cmd/...` passed.
- `CGO_ENABLED=0 go test ./internal/modules/storage/... ./internal/modules/functions/...` gave 1516 pass, 1064 skip, 2 fail.
  - Skips are tests that need PostgreSQL or Linux (most of custody, workerengine, control, execution, accounting, etc.). Packages with no test files: `functions/limits` and most storage packages (`errors`, `handler`, `migrations`, `model`, `provider`, `provider/local`, `repository`, `routes`, `sdk/*`, `uploadhttp`). Storage tests that ran: `provider/s3` 24 pass 1 skip; `service` 2 pass 1 skip.
  - Failure 1: `custody TestDualSDKRecoveryFrozenPackagesAndExternalBindings` ("candidate parent is not private"). The test needs the local evidence directory `.run/functions/external-npm-native-*`, which is untracked and missing in a fresh worktree. It fails the same way on both parents (c272276 and 4d949dd). Environmental, not caused by the merge.
  - Failure 2: `custody TestDetachedRedactedExecution` ("socket not ready" after its 4 s wait). It failed only once, under the full multi-package parallel run. It skipped in four reruns: three with `-run`, one full custody package run. Both parents skipped it in isolation. This is a timing flake under load, like the flakes recorded in FUNC-PROD-02/04.
- Frontend: `npm ci` passed. `npm test --if-present` did nothing (no test script).
- `node tests/functions/run-all.mjs` used the documented scratch `UI_TOOLS` (jsdom@25, esbuild@0.25, axe-core@4, outside the repo). Result: 36 entries, 300 pass, 0 fail, 0 skip, both with `VITE_FUNCTIONS_ENABLED` unset and with it `=true`. Mocked tests only.
- `npm run build` passed both with the flag unset and `=true`. Only the chunk-size warning appeared. dist is not committed.

## Reproducible linux/amd64 digests
Env: `unset CGO_LDFLAGS CGO_CFLAGS; GOTOOLCHAIN=go1.25.0 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOFLAGS=-mod=readonly`. Recipe: `go build -trimpath -buildvcs=false -ldflags='-s -w -buildid='`. Built twice with `go clean -cache` in between, outside the repo. Both rounds were identical.

| Binary | sha256 | Compared with r2b |
|---|---|---|
| api | ec6b8273d6a2153c3a05bf6f7c69948472f66738dac0735a638986cfa9b4707e | changed (adds R1) |
| functions-authority | 29aafcbc91361ac6300a4dbbde02497b7fe8066916ba80b07079aef77ce79079 | identical |
| functions-observer | 9a8a6c1fd4487f6ee677842735fcb714f8c1fb8c27667e49eafec203b2bb319a | identical |
| functions-worker | 8b02be8e8248be402802fd8beaee525781702f2dd37d20bd0470d191d660de68 | identical |
| functions-launcher | cf46288268a79cda8e312c7017d3f3637c6560e9ebaa5ff108b8abe2b812f064 | identical |
| functions-artifact-review | a61af5426cba2363f840f5d73e7169e37b1daca8a0006ee04a1d6e2c44c7ad03 | identical |
| functions-artifact-scan | f61e2bec7186798abda887dd72771afc8726ab5c4333760afea74e2232137489 | identical |
| functions-artifact-supervisor | fec7a77019f171f1b42832e2f068a4a90d461fa956c88bbb49846c06ef705160 | identical |
| functions-gateway | ecd23311d8a6dc7145e093f1cb1b351f6fe264d3bf68b5b4466bb48153c03394 | identical |

**Production-recipe API.** This follows R1's recipe: plain `-trimpath`, which keeps vcs.*; same env and ldflags. At 52aaf95 it is `51f49655276a10aa50a51548447c2d72bfa50c4fea985fcd52f0595e39975dd7` (vcs.revision=52aaf95, vcs.modified=false), identical across two builds. This digest depends on the commit: any later commit, including this record, changes vcs.revision/vcs.time. Rebuild it at the exact commit that is deployed.

**Do not build the production-recipe API from a git worktree.** A linked worktree's `.git` is a file, and Go does not use it as the VCS root. Go keeps walking up and stamps the enclosing main checkout instead. Here it stamped vcs.revision=1339630 with vcs.modified=true, which gave the wrong digest fca280c6…. Build from a plain clone (`git clone` + `checkout <commit>`). The `-buildvcs=false` digests do not depend on location; the API built from the clone gave the same ec6b8273….

## Impact
- Backend: no new change. R1 (storage) and R2b (Functions) are combined unchanged.
- JS SDK: no change. Flutter SDK: no change. JS skill: no change. Flutter skill: no change. This is beyond what PR #17 already records. The SDK docs conflict was resolved to the already-published 0.8.0 text.
- Deployment: R2 deployment should use this branch, not r2b. Functions binaries equal r2b, so the r2b Functions qualification still applies to them. The API binary is new (R1 + R2b) and needs its own staging check before production.

## Update 2 (25 Dec): r2b final candidate 88a1f3b and dashboard acceptance 61230e6
Base: this branch at 01e385d. Applies review nits N1 and N2. No blanket `--ours`: neither merge conflicted, so no file needed resolving and StorageProviders.tsx was not touched.

- `git merge --no-ff 88a1f3b` gave commit 001350f. Contents: 4d949dd + 6304d6d (build-completion fix: same-lease requests wait behind artifact Register, expired review receipts replaced) + 7473e28 (OD-14 observer production grant, pending owner approval). No conflicts.
- `git merge --no-ff 61230e6` (prep/functions-dashboard-acceptance: Functions sidebar icon fix, browser acceptance harness, ENG-048-FD record; branched from c272276). No conflicts. Head: 2702c79.
- N2 checks:
  - `git diff 88a1f3b HEAD -- backend/` lists only storage files: `storage/errors/errors.go`, `storage/handler/storage_handler.go`, `storage/service/storage_service.go`, and tests `storage/provider/s3/private_endpoint_test.go`, `storage/service/{provider_http,provider_secret,storage_integration}_test.go`.
  - `git show --remerge-diff` is empty for both new merges. For 2f93171 it lists only the six known files from the table above.
  - Functions `migrations.All` still registers 10 entries (001–007, AnalyticsExtension as 008, 009, 010). The 011–013 SQL files are present but unregistered, as on 88a1f3b.

Verification (macOS arm64, Go 1.25.0):
- `go build ./...` and the vet set pass.
- Storage + functions tests: 1519 pass, 1065 skip, 2 fail. The two failures are the same two as before:
  - `TestDualSDKRecoveryFrozenPackagesAndExternalBindings`: needs the missing local `.run` evidence directory.
  - `TestDetachedRedactedExecution`: socket-ready timeout under the full parallel run. It skips in a custody-only rerun.
- Frontend:
  - `npm ci --prefer-offline` passed.
  - `npm run test:functions`: 36 entries, 300 pass, 0 fail, 0 skip, with the flag unset and `=true`.
  - `tests/analytics/ui/run_ui_tests.mjs` (covers 61230e6's navigation test): 9 pass, 0 fail.
  - The browser acceptance harness was not run; it needs a browser.

Dist manifests: `cd dist && find . -type f -print0 | sort -z | xargs -0 shasum -a 256 | shasum -a 256`, built with `env -i PATH=$PATH HOME=$HOME VITE_API_URL=/api/v1 VITE_STORAGE_ENABLED=true [VITE_FUNCTIONS_ENABLED=true] npm run build`. Six files each.
- Functions off: `82bd1924ef20122967e705c9940a158a37e41ba2b11ab8f1958aba67564b74ea`
- Functions on: `4085bc594739d3101295cfe4c4fafba649d371a32fad12e599248d6e1699a092`. A rebuild gave the same digest.

Reproducible linux/amd64 `-buildvcs=false` digests, same recipe as above. Built twice, both rounds identical. Every Functions binary equals r2b 88a1f3b; only api changes.

| Binary | sha256 |
|---|---|
| api | 9d8f688bd09048b69cd977d947b0b4dc043c856ab07653690220b7c10528925e (R1 + r2b final) |
| functions-authority | 29aafcbc91361ac6300a4dbbde02497b7fe8066916ba80b07079aef77ce79079 |
| functions-observer | 4b2900d551f228f21ff3ec3e80d54592cc779b8400a311c73b04d7baece2a06b |
| functions-worker | 7eb32984d904e9f4cca22363e491ecfb2f7b3e21b6c89388e7adb0c9a16ab3aa |
| functions-launcher | cf46288268a79cda8e312c7017d3f3637c6560e9ebaa5ff108b8abe2b812f064 |
| functions-artifact-review | a61af5426cba2363f840f5d73e7169e37b1daca8a0006ee04a1d6e2c44c7ad03 |
| functions-artifact-scan | f61e2bec7186798abda887dd72771afc8726ab5c4333760afea74e2232137489 |
| functions-artifact-supervisor | 9fd46e44d6066afac14ce1759cd14e327b92391351c8171bc6b5b96230fa676e |
| functions-gateway | ecd23311d8a6dc7145e093f1cb1b351f6fe264d3bf68b5b4466bb48153c03394 |

Impact is unchanged: no JS SDK, Flutter SDK, JS skill or Flutter skill change. OD-14 (7473e28) remains pending owner approval, as recorded in its own task.
