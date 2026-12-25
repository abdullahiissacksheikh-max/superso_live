# Functions

> 2026-12-17. See [current candidate and qualification gates](../../deploy/functions/QUALIFY_CANDIDATE.md) for the Linux worker, launcher, gateway, guest programs and integration boundary. Earlier status and availability statements below are historical. Activation remains closed.

Status: implementation in progress, feature/superso-functions, 2026-12-12. Functions is a candidate native module; it is not released or runtime-qualified. Current authority: [mission status](../../SUPERSO_FUNCTIONS_RESEARCH/MISSION_STATUS.json), [execution checkpoint](../../work/initiatives/SUPERSO-FUNCTIONS/STATUS.md) and [endpoint implementation register](../../work/initiatives/SUPERSO-FUNCTIONS/ENDPOINT_IMPLEMENTATION.json).

The owner imported the existing63-artifact blueprint and authorized this isolated worktree. Historical research-only/path restrictions are superseded for this mission. The concurrent Programmable Backend worktree remains separate. Do not use historical source-preservation reports as current implementation verification.

## Dashboard and backend contract parity — 24 December 2026

The owner OpenAPI operations (62 of 79), the routes registered by `control.RegisterOwner` (local route dump, the same in native mode) and the calls in `frontend/src/services/functions.service.ts` match one to one. Local results: 228/228 mocked dashboard tests and 631 Functions Go test events passed. Remaining gaps are release gates (production builds with the flags off, M2/M4, browser and stage acceptance), not code defects. See [ENG-048-SF](../../work/tasks/ENG-048-SF.md).

## Production enablement switch — 24 December 2026

These two switches are independent. Enable the dashboard only after backend acceptance (M2/M4, F2/F3 in [ENG-048](../../work/tasks/ENG-048.md)). Details are in [ENG-048-FD](../../work/tasks/ENG-048-FD.md).

**Dashboard (build time).** The switch is `VITE_FUNCTIONS_ENABLED=true`, set in the production build environment (`frontend/.env.production` on the build host, or the `npm run build` environment), followed by a rebuild. Any other value, or no value, leaves Functions out of the build: no nav entry, no overview card, no routes, and the `functions:*` scopes are not offered when creating a new API key. When editing a key, the edit dialog still shows any `functions:*` scope the key already holds, so the owner can remove it. Hidden scopes are never stripped from a key. A direct URL falls through to the existing redirect. Keep `VITE_FUNCTIONS_TRIGGER_MUTATIONS` unset or `false` until ingress and scheduling are qualified. Staging already builds with the flag on (`deploy/staging/dashboard.sh`).

**Backend (runtime environment).** These settings are read in `backend/cmd/api`:
- `FUNCTIONS_CONTROL_PLANE_ENABLED=true` mounts the 62 owner routes (`control.RegisterOwner`) and the `/v1/functions` application routes. It also selects the Functions schema catalog. The API only verifies the schema at startup, so `cmd/migrate` must apply migrations 001–010 first.
- `cmd/media-worker` reads the same flag for its schema check. Set it the same way for both processes.
- `FUNCTIONS_NATIVE_RUNTIME_ENABLED=true` also needs the control flag, plus `FUNCTIONS_NATIVE_PROFILE_FILE` and `FUNCTIONS_NATIVE_PROFILE_SHA256`. Any other non-empty value, or this flag without the control flag, makes the API exit at startup.
- The restricted owner profiles (`owner-access`, `owner-projects`) require both flags to be set explicitly to `false`.
- With the control flag unset, the owner routes are not mounted. A dashboard built with Functions on then shows "Functions is not enabled on this server" instead of a raw 404.

**Error guidance.** Owner routes return `503 SERVICE_UNAVAILABLE` "Functions service unavailable" whenever a required authority is unconfirmed. Examples are runtime or worker qualification, custody, and activation of a deployment whose readiness (observer review) has not been confirmed. The dashboard turns this response, and the runtime, result, quota and rate codes, into guidance. The server text and request ID are kept. A `preparing` deployment shows a readiness-pending note.

Local results (mocked, 24 December 2026):
- `npm run test:functions`: 36 entries, 300 pass, 0 fail. That includes 24 axe-core screens with 0 violations.
- `npx tsc -b`: clean.
- `npm run build` passes with the flag on, off and unset.

Browser acceptance against a local contract-shaped mock passed on 25 December 2026 (31/31 steps, flag on and off, 401/403/503 and router 404; see [ENG-048-FD](../../work/tasks/ENG-048-FD.md#browser-acceptance-against-a-local-mock-25-december-2026)). Live-backend and stage acceptance remain open.

## Candidate implementation

The Go module at `backend/internal/modules/functions/` preserves the canonical31 entities/290 constraints and indexes. Registered implementation migrations001–010 add separately inventoried controls, including two forward analytics tables and retained signed version identity; the current isolated schema has33 Functions tables. Proposed011 remains unregistered. Native SQL/cipher slices cover control metadata, immutable configuration, encrypted source/input/results/artifacts, write-only secrets, build/deployment orchestration, durable admission/lease/settlement, logs, exact forward analytics and the guarded four-action database broker. These are candidate software components, not qualified function execution. [Schema extensions](../../work/initiatives/SUPERSO-FUNCTIONS/SCHEMA_EXTENSIONS.json) retain the baseline and implementation inventory separately.

Native API registration is **default off**. `FUNCTIONS_CONTROL_PLANE_ENABLED=true` opts into the migration and current owner routes; starting an API applies migrations. Verify an authorized isolated database first. Current implementation covers metadata/configuration/secret and history candidates; the complete79-operation contract remains the target, not an implementation claim. Missing custody denies secret writes; missing runtime/gateway qualification denies execution. Worker routes are not mounted on the public API.

Owner routes reuse dashboard identity/project ancestry. Functions key scopes are additive: `functions:invoke` plus Write/Delete, and `functions:read-execution` plus Read/Write/Delete. Existing keys inherit neither. Pagination uses current owner/resource checks, signed cursors and logical snapshot boundaries; every response disables caching. The pagination signer derives a separate control-plane purpose key from the existing stage root and is never used for tenant-secret encryption or delivered to guests. Common rate/complete endpoint acceptance remains under implementation.

Project archive/status changes atomically disable/fence Functions authority. Internal physical deletion retains a durable private deletion fence through drain/purge failure and retries; restore/update cannot bypass it. Final native project deletion removes that fence in the same transaction. Missing supervisor/object-erasure authority prevents cleanup completion. The private `internal_project_delete` operation must never be returned through the public Operation projection.

## Dashboard and SDK candidates

Feature-gated dashboard navigation uses `VITE_FUNCTIONS_ENABLED=true`; source lives in existing React project pages/components/services. Candidate screen families call canonical owner contracts and show real errors/unavailable states. An earlier archived dashboard snapshot passed independent review with 47 author mocked React cases, 11 additional reviewer cases and app TypeScript. Those checks do not verify later source changes. Selection/operation response races, expired-cursor recovery and accepted-deletion focus were corrected. See [the scoped review](../../work/initiatives/SUPERSO-FUNCTIONS/REVIEW-DASHBOARD-SOFTWARE-CLOSURE.md). Full 20×7 states, real browser/device/theme and qualified backend journeys remain open.

Both authoritative SDKs implement five application methods through their existing transports: `invoke`, `invokeAsync`, `getExecution`, `getResult`, `cancelExecution`. Candidate wire tests distinguish accepted/completed outcomes, explicit JSON null, execution failures, local abort and server cancellation. These methods are **unpublished candidates**. Versions and official released skills remain unchanged pending combined Programmable Backend integration and coordinated release approval. [External candidate fixtures](../../acceptance/functions-external/README.md) document local package builds without claiming registry verification.

## Evidence and unresolved gates

- Disposable native migration, tenant/CAS/fencing/idempotency/restore and SDK/UI foundation evidence is recorded per scope and exact candidate. Catalog/admission/build changes require their own current review.
- Earlier captured local Development/Staging metadata checks passed98cases with the same historical1349-test candidate. Those hashes predate subsequent code. The current combined run and preserved failures are tracked in the live checkpoint; no full current-stage acceptance is inferred from older counts.
- [Both external SDK candidates](../../work/initiatives/SUPERSO-FUNCTIONS/REVIEW-DUAL-SDK-NATIVE-PIPELINE.md) passed eight scenarios each using actual native API-key authentication, HTTP, PostgreSQL and AES custody with explicitly simulated physical outcomes. These are trusted-server candidate-package fixtures, not React browser/end-user login, device, real runtime, shared-stage or published-package verification.
- All126complete test specifications, allfive-language lifecycles, worker/broker/gateway operations and full service regressions remain separately tracked. Skipped or failed cases are never promoted to passed.
- [VPS compatibility report](../../deploy/functions/INFRASTRUCTURE_COMPATIBILITY.md): VMX/SVM absent on all8vCPUs, KVM modules installed but unloaded, /dev/kvm absent, owner-confirmed Contabo VPS nesting restriction. Runtime qualification is BLOCKED pending a separately authorized isolated target. No Production package/module/kernel/service/network changes occurred.
- No Production deployment/migration, SDK publication, infrastructure purchase or paid provider call is authorized by these implementation results. Coordinate both workstreams and obtain the separate release gate.

Future isolated worker provisioning and migration: [activation runbook](../operations/functions-worker-activation.md). The runbook distinguishes current software prerequisites from KVM/physical qualification and release authorization; it does not claim that the worker bootstrap or runtime fleet is operational.

The optional guest EOF-to-log-capture software integration is independently reviewed: 41 scoped race-test events and changed-package vet passed. It flushes the bounded tail after validated result/EOF, rechecks current authority and aborts capture on failure. It creates no lossless-delivery receipt or physical stop/meter proof. The H01 body-budget primitive is also independently reviewed, but actual ingress authentication/admission/transport remains a separate gate. The disabled worker-plan decoder has author tests; its independent result collection is unresolved and must not be recovered or repeated through another route. See [the exact verification boundary](../../work/initiatives/SUPERSO-FUNCTIONS/WORKER_CONFIG_VERIFICATION_BOUNDARY.json).

Scoped [Storage metadata](../../work/initiatives/SUPERSO-FUNCTIONS/REVIEW-NATIVE-STORAGE-METADATA.md) and [Realtime broker](../../work/initiatives/SUPERSO-FUNCTIONS/REVIEW-REALTIME-RUNTIME-INTEGRATION.md) software integrations also have independent reviews. Realtime queue acceptance does not prove recipient delivery. These slices do not establish complete service, worker or shared-stage acceptance.

The [SDK/skill release addendum](../../work/initiatives/SUPERSO-FUNCTIONS/SDK_SKILL_RELEASE_ADDENDUM.md) passed documentation review. Candidate npm and Flutter manifest versions differ; Functions remains unpublished and coordinated version selection is pending. The [metadata checker](../engineering/tools/README.md#functions-acceptance-metadata-checker) passed its bounded independent review and never infers product acceptance. New positive-only maintenance-reference source is authored but untested; its fixture dependency and custody vet remain unresolved. It grants no erasure authority.

**AI Gateway adapter (16 December 2026, local evidence only).** A `service`-mode grant for `ai.chat` on `ai/chat` routes to the project's AI Gateway: the project's provider key, limits and usage accounting apply, the function receives no credential, the answer is capped by the grant's byte limit and a replay returns the recorded answer. The grant is the authority: the `ai.chat` project route policy for API keys is not consulted. Verified through the native broker pipeline against a local stub provider (`custody/ai_gateway_pipeline_test.go`); **The running server does not assemble this broker** (nothing outside tests
constructs `nativeassembly`), so no deployed function can call it yet.

Software prerequisites remain open independently of KVM: native factory and shared transfer/success dispatch, actual readiness-success/bootstrap/current host providers, dedicated trigger input/admission and event producers/scheduler, signed HTTP durable ingress, remaining service adapters, real browser/platform journeys, programmable integration and coordinated documentation/skill release. See the [acceptance audit](../../work/initiatives/SUPERSO-FUNCTIONS/ACCEPTANCE_RECOVERY_AUDIT.md). The unknown earlier terminal restriction remains unresolved; no affected verification has been identified or approved.


### Current bounded Functions verification — 2026-12-12T14:58:25.277421+00:00

Execution-history deployment and UTC admission-time filtering passed independent backend58-race-event and frontend78-mocked-case reviews; app TypeScript passed. Canonical M33 OpenAPI/rendered contract was amended with independent review while preserving79operations and all126specification records. Request-ID production helpers/owner middleware passed29race events, frontend transport17 in-memory cases, display70 mocked cases, and completion logging16race events. These are exact scoped results, not additional whole-platform acceptance. See [live checkpoint](../../work/initiatives/SUPERSO-FUNCTIONS/RESUME_CHECKPOINT.json) for source manifests, captures, limitations and all held verification boundaries.

A fresh finite current-source regression passed169race events across8selected packages,0failures/skips;127selected Go source hashes were unchanged. Independent capture provenance review passed for that exact archived 169-event scope; see REVIEW-CURRENT-SCOPED-REGRESSION.json. This does not cover all compiled dependencies, held tests, full backend, actual browser, shared Development/Staging, or real Firecracker execution. All17parent tasks and126full specification gates remain open. No Production/sharedDB/publication/parallel-worktree change.

### Candidate dashboard continuation — 2026-12-12T17:21:24.393668+00:00

Source download guards and opt-in bounded historical log refresh have separate independent local mocked reviews. Log refresh replaces the first page every five seconds, at most twelve requests, and stops on completion, failure, hidden document, navigation or explicit Stop. It is not a durable stream or end-of-log follower. Transport-observed response request IDs can accompany otherwise unchanged raw Axios/Blob errors; the UI does not inspect download payloads or headers. The distinct diagnostic review passed72 in-memory checks; whole dashboard TypeScript remains held.

Trigger/schedule removal controls remain off by default. Independent integration found disappearing acceptance feedback during history refresh; the parent-state correction is retained but verification collection is unresolved. Do not enable this feature or treat the correction as approved. External React application and Flutter client tool qualification remain active independent software work. None of these component checks proves Development/Staging or Firecracker execution.

### Application response validation in the private SDK candidate

The JavaScript candidate validates execution metadata and binds returned function and execution IDs to the request. It requires HTTP 202 for accepted invocations and cancellation, and HTTP 200 for completed invocations, execution reads and result reads. A completed result must match the receipt's execution ID and terminal state. Result success preserves a JSON null output. Additive response fields are tolerated. [Independent JavaScript review](../../work/initiatives/SUPERSO-FUNCTIONS/REVIEW-JS-SP03.md)

The isolated JavaScript build and 12 mocked tests passed for the source listed in the review. The unpublished archive uses the existing 0.5.2 candidate version. Flutter response validation is tracked separately, and both candidates require external application and shared-stage acceptance before coordinated release. [SDK parity ledger](../../work/initiatives/SUPERSO-FUNCTIONS/SDK_PARITY_405_TASK.json)

The current Flutter candidate applies the Functions status checks in the shared transport before decoding. Invocation and result decoders validate the returned IDs before passing output to application code. Flutter retains unknown execution metadata states and validates the terminal result against supported terminal states. The four changed files passed static review. The private source archive has 60 verified members, and the nine new tests remain unrun. [Flutter review](../../work/initiatives/SUPERSO-FUNCTIONS/REVIEW-FLUTTER-SP01.md)

The external React fixture used the current JavaScript archive for 23 finite mocked workflows and passed isolated TypeScript and Vite checks. Browser behavior, live login, tenant authorization, shared-stage service compatibility and physical execution still require their separate acceptance evidence. [React fixture evidence](../../work/initiatives/SUPERSO-FUNCTIONS/EXTERNAL_REACT_SP03_EVIDENCE.json)
