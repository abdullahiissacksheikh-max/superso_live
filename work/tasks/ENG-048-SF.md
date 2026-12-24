# ENG-048-SF — Storage final acceptance and Functions dashboard/backend readiness (parallel preparation)

- Initiative: [ENG-048](ENG-048.md) workstreams S (Storage, milestone M5) and F (Functions production dashboard/backend)
- Status: approval. Local work is complete. Waiting on the owner actions below and on independent review, which has not started.
- Owner: master integration (preparation agent, 24 December 2026). Reviewer: an independent reviewer, not yet assigned.
- Branch: `prep/storage-functions-readiness`, from `integration/final-completion` 7c45551. Not pushed.
- Target environment: local only. No production, staging, Neon, SSH, deployment, push, publication or provider call.
- Dependencies: storage acceptance depends on owner action O-S1. Functions production depends on M2/M4 (ENG-048).

## Scope / out of scope
In scope:
- the Storage acceptance checklist and the evidence for each item
- local fixes and tests for Storage
- a parity check between the Functions dashboard and the backend contract, plus local tests
- the records for this work

Out of scope: live runs, deployment, SDK publication, optional features.

## Storage final acceptance checklist (M5 / S1)

Evidence labels: **historical** means it was recorded in ENG-048 by other sessions and was not rerun here. **local** means this task ran it on 24 December 2026.

| # | Requirement | Status | Evidence |
|---|---|---|---|
| G1–G9 | Garage matrix checks 1–9 on the production host | PASS (historical, 23 Dec) | ENG-048 "Matrix (matrix.py on host)". Three deviations were accepted: check 6 (an expired presigned URL returns 400, which is still a denial), check 8 (a wrong region is accepted; hardening is open) and check 9 (Garage has no public-read, so public files use signed URLs or the API). |
| G11 | restic backup and restore of Garage | PASS (historical, 23 Dec) | ENG-048 "STORAGE GO-LIVE executed": restored data digest 362c0d20…, nightly timer enabled. |
| Live | `SUPERSO_STORAGE_ENABLED=true` and storage routes registered | PASS (historical, 23 Dec) | ENG-048 go-live: `/v1/storage/buckets` returns 401 without a key. |
| UI | Production dashboard has the Storage UI and the S3 endpoint/path-style fields | Deployed (historical, 23 Dec) | `3b1b400-ui-storage2`, built from d27c4350 on `integration/functions-production`. **Gap found:** `integration/final-completion` did not contain d27c4350. A dashboard rebuilt from it would lose the endpoint and path-style fields. This branch cherry-picks it as 6d3a35d. |
| G10 | A tenant endpoint pointing at 127.0.0.1 is refused | Local PASS. Live check open. | Local: new `TestTenantEndpointCannotReachPrivateAddress` (s3 provider). Endpoints on 127.0.0.1 and `localhost` were refused as non-public, and the loopback server received 0 requests. The opt-in control request does reach the server. A mutation run (guard disabled) fails the test. Infra review says check 10 holds by configuration (flag absent). Live check: O-S2. |
| G12 | `SUPERSO_STORAGE_ENABLED=false` gives storage-disabled and the delete fence holds | Local PASS. Live check open. | Local: `TestStorageGate` passes (gate parsing, plus cleanup refused without a database). Live check needs a production restart: owner decision O-S3. |
| SDK | 36 checks per SDK (JS and Dart) on `eng048-acceptance` against `https://api.superso.live` | FAIL (historical, run 20261224t011155z-da222e) | Each SDK: 27 pass, 8 fail, 1 skip. All 8 failures are storage: "storage provider not configured" (file upload) and "upload destination unavailable" (resumable upload). Same root cause: the project has no `storage_provider_configs` row, because the S3 form was never saved. Skip: `isolation.foreign_key` (no foreign key supplied). |
| Engine | Storage engine with the dual-SDK resumable client | Local PASS | Disposable PostgreSQL 16 on a scratchpad socket. `go test ./internal/modules/storage/...` gave 29 pass, 0 fail and 2 skips (both need a loopback MinIO). `TestStorageEngineIntegration/dual-sdk` passed with `SUPERSO_STORAGE_CLIENTS=1`, using the JS 0.8.0 build and Flutter 0.8.0. |

Storage is accepted when the SDK row passes (36/36, or 35/36 plus the foreign-key skip if the owner accepts that skip) and G10 and G12 are each passed live or explicitly risk-accepted.

## Defect fixed: re-saving the provider form wiped the stored secret

The provider list scrubs `secret_access_key` and `api_secret` (`providerConfigToResponse`). Before this fix, the dashboard reloaded the form with an empty secret, and any later save overwrote the stored secret with an empty string. Storage then failed with "provider not configured".

- Fix 3848197 (backend): `UpsertProviderConfig` keeps the stored secret when the incoming secret is empty or absent. A non-empty secret still replaces it (rotation). There is a unit test, plus a database test in `TestStorageEngineIntegration` covering first save, empty, absent and rotated. Disabling the fix makes the integration test fail.
- Fix 02a955e (dashboard): when an S3 configuration is already saved, the secret field's placeholder reads "Saved (leave blank to keep it)". **Deploy this together with 3848197.** The deployed production API (3b1b400) does not have the backend fix.
- SDK impact: JS none, Flutter none. The wire contract is unchanged. Skills: none.

## Functions dashboard and backend parity (workstream F)

- Contract parity: the canonical OpenAPI file (`SUPERSO_FUNCTIONS_RESEARCH/openapi.functions.proposed.json`) defines 79 operations, 62 of them owner operations. The local route dump of `control.RegisterOwner` lists 62 routes. The dashboard service `frontend/src/services/functions.service.ts` calls 62 method/path pairs. All three sets match exactly. They cover:
  - functions, runtimes and validation
  - sources (upload, validate, content)
  - builds (logs, cancel, retry)
  - versions and configurations
  - deployments (prepare, activate, rollback, cancel, logs)
  - invoke, executions (result, logs, cancel, retry)
  - triggers, schedule, deliveries and secrets
  - quotas, retention, usage, metrics, audit and operations

  The native path (`nativeassembly/runtime.go`) uses the same `RegisterOwner` and the same `*control.Store` type, so the optional activate and validate routes are present there too. The route dump was a temporary test and was removed (not committed).
- Not part of the dashboard: the 17 remaining operations, which are `/v1/functions/*` application calls and `/internal/v1/functions/*` worker calls. `POST /v1/functions/triggers/{id}/events` is served by the separate `httpingress` transport, not by the main API. Trigger mutations in the UI stay gated by `VITE_FUNCTIONS_TRIGGER_MUTATIONS=false` until ingress and scheduling are live.
- Remaining gaps are release gates, not code defects:
  1. The production dashboard is built with `VITE_FUNCTIONS_ENABLED=false`.
  2. The backend owner routes register only when `FUNCTIONS_CONTROL_PLANE_ENABLED` or native mode is set.
  3. Production Functions waits on M2/M4 and F2/F3 (ENG-048).
  4. Browser, 20-screen × 7-state, accessibility and live-stage dashboard acceptance remain open (frontend/tests/functions/README.md).

No Functions code defect was found, so no Functions code changed.

## Test evidence (local, 24 December 2026, branch above)
- `go test ./internal/modules/storage/... ./internal/netguard/... ./internal/config/...` without a database: 48 pass, 2 skip.
- With a disposable PostgreSQL 16 database, after the fixes: storage 29 pass, 0 fail, 2 skip (MinIO). The dual-SDK client subtest passed.
- `local/go.sh test -run TestStorageGate ./cmd/api`: PASS. `local/go.sh vet` (storage, media tests, cmd/api): clean. `local/go.sh build ./...`: clean.
- Functions Go packages (control, application, deployments, execution, logs, catalog, buildplane, triggers): 631 pass events, 0 fail, 0 skip.
- Functions dashboard: 28 jsdom test entries (shared `tests/api-keys/ui/run_ui_tests.mjs` harness, plus `run-layout.mjs` for the layout entry): 228 pass, 0 fail, 0 skip. jsdom 25 and esbuild 0.25 were installed in the scratchpad.
- Dashboard `npm run build` (tsc -b plus Vite): pass. A Vite build with Functions and Storage enabled also passes.
- `python3 local/engineering-tools/check-docs.py`: 1 error, which was present before this change (a broken anchor at `work/tasks/ENG-048.md:5`, in a record this task does not own). The checker's own synthetic tests passed 18/18.
- These are mocked or disposable local results. They are not live, browser or stage acceptance.

## Owner actions
- **O-S1 (required, unblocks storage and both SDK publications).** Sign in to the production dashboard and open project `eng048-acceptance` → Storage → Providers → S3. Enter all of these in **one** save:
  - Bucket `superso-prod`
  - Region `superso-vds`
  - Endpoint `https://superso.live:8443`
  - Access Key ID and Secret Access Key, from `/etc/garage/keys/superso-prod.txt` using the clipboard commands already verified in ENG-048
  - tick "Use path-style addressing"

  Then click Save Configuration. Two cautions:
  - Bucket, endpoint and region cannot change once files exist (database trigger `storage_guard_destination`), so enter them exactly.
  - The deployed API does not have fix 3848197. Until it is deployed, never re-save this form without re-entering the secret.

  After saving, the master reruns `./run.sh` once (full mode).
- **O-S1b (optional).** Supply `SUPERSO_ACCEPTANCE_FOREIGN_API_KEY` (a read key of another project) so that `isolation.foreign_key` runs. Otherwise, accept the skip explicitly; the wrong-key isolation checks still run.
- **O-S2 (live check 10).** In an owner session, on a throwaway project (not `eng048-acceptance`), save an S3 configuration with endpoint `https://127.0.0.1:3900` and try one upload. It must fail. Alternatively, accept the local test plus the infra configuration review.
- **O-S3 (decision, live check 12).** Either approve one production window to set `SUPERSO_STORAGE_ENABLED=false`, restart, verify storage is disabled and the delete fence holds, then restore `true` and restart (single live operator, existing rollback), or risk-accept using the local `TestStorageGate` evidence and the documented rollback.

## 24 December 2026, evening: owner save and review follow-up

- **The owner saved the S3 configuration for `eng048-acceptance`** in the production dashboard on 24 December 2026 at about 20:50 local time. It has both Garage credentials and path-style addressing. This completes owner action O-S1. Live acceptance is still pending: the full `./run.sh` must be rerun before the SDK row, or Storage acceptance as a whole, can be marked passed. This task did not contact production and has not verified the saved row.
- Independent review of this branch: 6d3a35d and 02a955e approved. 3848197 and 1e895d5 approved with nits. The nits are fixed in new commits; earlier history was not rewritten:
  - **c600d7a (backend).** A blank secret now keeps the stored one only while the secret's identity is unchanged: `endpoint` and `access_key_id` for S3, `cloud_name` and `api_key` for Cloudinary. If any of these change, the request is refused with 400 `VALIDATION_ERROR` "secret required when the endpoint or access key changes". A non-empty secret always replaces the stored one. An upsert cannot clear a secret; deleting the provider configuration is the only way to remove it. Only a missing row (`sql.ErrNoRows`) leads to a fresh save. Any other lookup error aborts, so a transient failure cannot write a blank secret.
  - New tests: repo-mock unit tests for `UpsertProviderConfig` (no database) and an HTTP check of the 400 contract against a real database. Two separate mutation runs (identity guard disabled, error fall-through restored) each fail the tests.
  - **ef5f85f (dashboard).** The secret placeholder now says to re-enter the secret if the endpoint or key ID changes.
- Results after the follow-up (local): `local/go.sh vet` for the storage packages and media tests is clean. `go test ./internal/modules/storage/...` on a disposable PostgreSQL 16 database gave 30 pass, 0 fail, 2 skip (both need MinIO), with the dual-SDK subtest passing. Dashboard `npm run build` and `tsc -b` pass. No dashboard unit test covers this page.
- The deployed production API (3b1b400) has none of these backend fixes. The owner's warning still applies: do not re-save the S3 form without re-entering the secret.

## Next action
Independent review of 3848197, 6d3a35d and 02a955e, then merge into the integration branch. Wait for O-S1 before the SDK acceptance rerun.
