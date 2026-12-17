# Concurrent workstream compatibility register

Updated: 2026-12-11. Functions base ceae0d3; feature/superso-functions. Other session checkpoint is not yet supplied. Never inspect or alter its uncommitted files, processes, database, ports, binaries or credentials.

| Surface | Functions owner/change boundary | Integration dependency |
|---|---|---|
| Migrations | database, functions_ prefix, registration by root | Confirm IDs against verified programmable checkpoint before shared application |
| Main assembly/project lifecycle | root | Management configuration, deletion, relabel transactions |
| API key middleware/policy/UI | root, additive exact functions scopes | Shared scope validator and programmable management credential separation |
| npm/Flutter exports/transport | sdk | Merge verified checkpoint; one coordinated release/version; no publication here |
| Database rules/broker | root | Current actual subject/rule guard; never bypass domain authorization |
| Dashboard router/navigation | root until UI specialist assigned | Platform services and shared permissions |
| Programmable configuration | root | Missing actual Functions plan/apply/snapshot contracts remain gap; do not invent |
| External resources | root | Use only verified isolated disposable DB, unique .run/functions outputs and 18xxx ports, no shared startup |

No shared Development/Staging migration or SDK publication occurs before controlled integration/isolation verification. This register records overlap, not coordination confirmation from the other session.

Additional contract gap (UI09): dashboard inventory asks execution deployment/time filters, but canonical M33 OpenAPI currently permits only limit/cursor/status/search/sort/environment. UI implements supported status filtering only. Deployment/time filters remain pending coordinated contract change; no unsupported query is shipped.

Recovery addition (2026-12-12): native API-key SQL lookup now uses an independent3second standard UserContext child rather than reusable fasthttp RequestCtx. Actual local external npm/native API race check exposed SQL awaitDone versus HTTP shutdown. Scope/key/current-project policy is unchanged. Independent scoped review passed (REVIEW-APIKEY-LOOKUP-CONTEXT.md); this shared middleware delta must be included in programmable integration/regression. No other worktree accessed.

Current additive overlap (12December): Functions010 retains exact signed artifact identity in3nullable columns; no newentity/publicwire orlegacybackfill. Native Storage gains bounded sameproject activebucket/file metadata methods in3new files, without changing existinginterfaces/DTOs/endpoints. Broker optionalstorage dispatch remains unassembled; coordinated nativeStorage regression and otherworkstream integration required. No otherworktree accessed.

Request-ID investigation (12December, source-only): proposed additive optional
ApiError request-ID preservation touches shared frontend/src/services/api.ts and
frontend/src/types/admin.types.ts, with a new isolated API-client test. These
transport/error/envelope files overlap the parallel workstream; its verified
checkpoint and exact shared-file ownership are still required before code/merge.
No parallel worktree was accessed. Existing Database error.details.request_id /
X-Request-Id can be preserved when actually present; current Functions producer
and cross-origin header exposure do not supply a universal request-ID guarantee.
No new header, client-generated ID, backend/CORS change or frozen dashboard-six
file edit is authorized by this record. See DASHBOARD_REQUEST_ID_GAP_FINDINGS.md
for the source evidence and root release decisions.


## Correlation changes in isolated Functions candidate — 2026-12-12T13:35:02.097519+00:00

Shared backend surfaces: pkg/response/response.go plus new opt-in request_id.go, cmd/api/cors.go, and Functions control/http.go NoStore. Existing nonopted response envelopes are preserved; only Functions owner opt-in adds backend UUID details/header, and CORS exposes X-Request-ID without origin/credential/request-header changes. Independent scope: REVIEW-FUNCTIONS-REQUEST-ID-PRODUCER.md,29race events +response-packagevet. These source paths may overlap the parallel platform mission; that worktree/checkpoint has not been inspected, integrated or modified. Reconcile exact changes before coordinated release.

Shared frontend transport/types now preserve optional validated actual response IDs;17in-memory cases/appTypeScript independently passed. Functions shared component display is a later two-file candidate under separate review, superseding only its previous shared.tsx hash. No SDK/package version, release archive, publication, main merge, active process, database or external environment was changed. Full request-log/browser/shared-stage tracing is not claimed.


## Current candidate integration deltas — 2026-12-12T15:08:11.107660+00:00

The earlier UI09 contract-gap paragraph is historical. The isolated M33 candidate now adds optional deployment_id and paired from/to admission-time filters, with reviewed typed query/SQL/cursor behavior and canonical OpenAPI/09 amendment. Existing six options remain compatible, including old optional empty values; no new endpoint, entity, migration or application SDK method. Backend58race events/frontend78mocks/appTS passed scoped independent review; no coordinated workstream integration or shared-stage acceptance is inferred. Preserve the old-encoder fixture and original canonical snapshots.

Shared main registration now adds one request-completion middleware after logger.Init and before existing recovery; new pkg/logger/request_completion.go uses private server-issued correlation only. REVIEW-REQUEST-ID-LOGGING.json covers16race events/logger vet, not live log durability. Frontend shared error display independently passed70mocked cases; old source manifests are historical. These shared main/logger/response/CORS/transport surfaces require reconciliation with the other mission's verified checkpoint.

DG01 Overview and DG02 AuditPanel owner UI filters are new isolated two-file slices awaiting independent review. They use existing M02/M59 contracts, add no SDK/export/API/migration change. The archive-preparer hardening owns acceptance/functions-external only and will not rebuild/publish either SDK. No other worktree was accessed; all production and coordinated release gates remain closed.

### INT-PATCH-01 — 2026-12-14T03:57:25.119403+00:00

Private software2 under .run/functions/integration-candidate-iydnq3h2/freeze-hqeieusz/ with manifest.json, functions-89ccf181e9bf1e22b360a207226d13888d88c3d99decd6f1654f10c60bd78d59.patch (405 paths, 2689058 bytes). Base ceae0d359e3d7c0721fc16dd54b6307204ed96dd. Includes extauth context and project handler corrections. Author replay and redacted scanner pass. Partial independent digest/manifest review only. Do not promote or apply. See REVIEW-INTEGRATION-PATCH-01.md for new held operation. Excludes Go tests, testutil and activation runbook after full draft scanner alerts, later workerpool claim integration and release/version changes. No whole-tree coverage claim. Reconcile middleware, project lifecycle, SQL 001–011 (011 not registered), dashboard and both SDK transports against verified programmable checkpoint only after review and authorization.

### Changes after the 405-file integration candidate

The immutable 405-file candidate remains anchored at its recorded base and SHA. Scoped dashboard and dual-SDK reviews identified gaps after the freeze. The JavaScript successor adds Functions-only success status, receipt and ID checks to the existing transport and module. Preserve the Programmable Backend transport changes and rerun its existing services plus the Functions checks after reconciliation. The dashboard successor adds the four owner detail reads M11, M23, M41 and M50 and makes project layout state local to a project visit. Merge the latter with any shared route or project layout changes and check project navigation for both initiatives. No new endpoint or default activation is introduced by these fixes.

The expected-tree verification remains held. The four owner getters and JavaScript fixes have scoped mock evidence, with a separate review for each. Flutter and project layout evidence remain tracked in the live task records. See the handover for the successor source and private package paths.
