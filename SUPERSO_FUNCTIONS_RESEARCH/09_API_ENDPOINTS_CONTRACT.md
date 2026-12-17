# Complete Functions API engineering contract

PROPOSED. Canonical wire schemas/examples: openapi.functions.proposed.json. Identity/audience index: ENDPOINT_INVENTORY.json. Every operation must agree by(operationId,method,path); these paths do not exist yet. Semantic identifier/runtime framing/projection rules are normative in14/24/25/26 and WIRE_DATABASE_PROJECTIONS.json.

## Authentication, authorization and semantics
Management owner routes use existing dashboard cookie superso_session (stage helper suffix) or dashboard JWT, current session/account check, project ownership/ancestor validation and mutation-origin defense. Application uses X-API-Key (no query key), legacy write/read plus exact Functions scope, real subject JWT by default; explicitly configured server policy may omit subject. Anonymous is unavailable in v1. Execution reads/cancel require original key+subject; owner uses management API. Internal routes bind a separate private listener with worker mTLS+pool identity+current lease_id/token/generation; binary headers X-Lease-Id,X-Lease-Generation,X-Lease-Token. Build/readiness never resolve execution secrets/capabilities. H01 verifies raw-body HMAC-SHA256 over timestamp + dot + event_id + dot + exact body,<=300s skew, constant-time compare, unique event+body digest; never trust event ID as auth.

Public runtime_id/runtime_ids/runtime.id/runtimeId values are RuntimeKey strings; DB runtime_id is internal UUID resolved by runtime_key. M04 changes only future-source default within same family; existing immutable bindings stay pinned. RuntimeValidate requires outer key equal manifest key. All resource IDs otherwise UUID. Static segments register before dynamic functionId.

Strict finite JSON/UTF-8/depth<=32. Encoded invocation input/output<=256KiB each; total ordinary HTTP JSON body/frame<=320KiB (envelope overhead included separately). Archive<=10MiB plus64KiB multipart metadata; extracted<=50MiB/2000files/100x/depth20, no links/traversal/devices. Worker artifact binary<=100MiB; internal signed manifest in bundle<=1MiB. Log chunk UTF-8<=64KiB, stream1MiB/16KiB per second. Env<=50names/4096bytes each/32KiB total, no SUPERSO_ reserved names; secret bindings<=20, plaintext aggregate<=64KiB, individual<=16KiB. Bytes limits are checked on encoded bytes, not character count.

Mutation owner/app APIs require Idempotency-Key(UUID), canonical method+path+project/env+actor+body hash;24h replay,409 conflicting hash. Multipart canonicalizes manifest+archive digest. Worker requests use lease-fenced replay, not general idempotency key; H01 uses event+body digest and replay window. GET is read-only; source validation POST may persist bounded diagnostics.

List page limit1..100 default20, signed opaque cursor binds tenant/actor/filter/snapshot boundary; sort created_at or -created_at, query parameters per operation. Unsupported filters400; do not pretend every resource supports arbitrary field search. Logs cursor orders lease generation/sequence. Usage/metrics bounded31days, optional function_id, default24h, hourly metrics; no data yields zero counts and nullable latency quantiles.

Rates: owner reads120/min/project; mutations30/min; builds5/min and1running/project; invokes60/min/project and10/min/subject (server actor key), burst10/3; worker controls600/min/worker and idle claim<=1/s; broker100calls/execution plus smaller underlying-service caps. Quota/concurrency/defaults16 apply.429 returns Retry-After. Cache-Control:no-store for all responses.

Sync200 has completed terminal execution+matching result or202 accepted; async always202 accepted after durable commit. A successful result requires output including explicit null; failure requires error and no output.409 RESULT_NOT_READY before terminal;410 RESULT_EXPIRED after payload retention. Missing nullable DB values are omitted unless schema explicitly permits null. Worker finish discriminates build artifact/execution output/readiness protocol; timeout telemetry grace never authorizes success or effects.

Errors use existing success:false/error code/message/retry_after/details envelope, no internal secret values.400validation,401auth,403permission,404nonrevealing tenant/parent,409state/generation/idempotency/stale-lease/capability,413byte caps,415media,422runtime/artifact validation,429quota,503unavailable; only applicable statuses are returned. Domain codes include ENVIRONMENT_CHANGED,FUNCTIONS_ENVIRONMENT_LOCKED,GENERATION_CONFLICT,IDEMPOTENCY_CONFLICT,STALE_LEASE,RESULT_NOT_READY,RESULT_EXPIRED,CAPABILITY_UNAVAILABLE,ACTOR_CONTEXT_REQUIRED,OUTPUT_TOO_LARGE,USER_ERROR. Request-specific and state-specific codes in semantic rules are tested in each T-API case.

## Exact 79-operation inventory
| ID | Method | Exact path | Audience | Release |
|---|---|---|---|---|
| M01 | POST | `/api/v1/projects/{projectId}/functions` | owner | v1 |
| M02 | GET | `/api/v1/projects/{projectId}/functions` | owner | v1 |
| M03 | GET | `/api/v1/projects/{projectId}/functions/{functionId}` | owner | v1 |
| M04 | PATCH | `/api/v1/projects/{projectId}/functions/{functionId}` | owner | v1 |
| M05 | DELETE | `/api/v1/projects/{projectId}/functions/{functionId}` | owner | v1 |
| M06 | GET | `/api/v1/projects/{projectId}/functions/runtimes` | owner | v1 |
| M07 | GET | `/api/v1/projects/{projectId}/functions/runtimes/{runtimeId}` | owner | v1 |
| M08 | POST | `/api/v1/projects/{projectId}/functions/runtimes/validate` | owner | v1 |
| M09 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/sources` | owner | v1 |
| M10 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/sources` | owner | v1 |
| M11 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/sources/{sourceId}` | owner | v1 |
| M12 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/sources/{sourceId}/validate` | owner | v1 |
| M13 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/builds` | owner | v1 |
| M14 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/builds` | owner | v1 |
| M15 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}` | owner | v1 |
| M16 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}/logs` | owner | v1 |
| M17 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}/cancel` | owner | v1 |
| M18 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}/retry` | owner | v1 |
| M19 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/versions` | owner | v1 |
| M20 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/versions/{versionId}` | owner | v1 |
| M21 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/configurations` | owner | v1 |
| M22 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/configurations` | owner | v1 |
| M23 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/configurations/{configurationId}` | owner | v1 |
| M24 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/deployments` | owner | v1 |
| M25 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/deployments` | owner | v1 |
| M26 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}` | owner | v1 |
| M27 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}/activate` | owner | v1 |
| M28 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/deployments/rollback` | owner | v1 |
| M29 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}/cancel` | owner | v1 |
| M30 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/retention` | owner | v1 |
| M31 | PUT | `/api/v1/projects/{projectId}/functions/{functionId}/retention` | owner | v1 |
| M32 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/invoke` | owner | v1 |
| M33 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/executions` | owner | v1 |
| M34 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}` | owner | v1 |
| M35 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/result` | owner | v1 |
| M36 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/logs` | owner | v1 |
| M37 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/cancel` | owner | v1 |
| M38 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/retry` | owner | v1 |
| M39 | POST | `/api/v1/projects/{projectId}/functions/{functionId}/triggers` | owner | later |
| M40 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/triggers` | owner | later |
| M41 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}` | owner | later |
| M42 | PATCH | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}` | owner | later |
| M43 | DELETE | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}` | owner | later |
| M44 | PUT | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/schedule` | owner | later |
| M45 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/schedule` | owner | later |
| M46 | DELETE | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/schedule` | owner | later |
| M47 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/deliveries` | owner | later |
| M48 | GET | `/api/v1/projects/{projectId}/functions/secrets` | owner | v1 |
| M49 | POST | `/api/v1/projects/{projectId}/functions/secrets` | owner | v1 |
| M50 | GET | `/api/v1/projects/{projectId}/functions/secrets/{secretId}` | owner | v1 |
| M51 | POST | `/api/v1/projects/{projectId}/functions/secrets/{secretId}/versions` | owner | v1 |
| M52 | GET | `/api/v1/projects/{projectId}/functions/secrets/{secretId}/versions` | owner | v1 |
| M53 | POST | `/api/v1/projects/{projectId}/functions/secrets/{secretId}/revoke` | owner | v1 |
| M54 | DELETE | `/api/v1/projects/{projectId}/functions/secrets/{secretId}` | owner | v1 |
| M55 | GET | `/api/v1/projects/{projectId}/functions/quotas` | owner | v1 |
| M56 | PUT | `/api/v1/projects/{projectId}/functions/quotas` | owner | v1 |
| M57 | GET | `/api/v1/projects/{projectId}/functions/usage` | owner | v1 |
| M58 | GET | `/api/v1/projects/{projectId}/functions/metrics` | owner | v1 |
| M59 | GET | `/api/v1/projects/{projectId}/functions/audit` | owner | v1 |
| M60 | GET | `/api/v1/projects/{projectId}/functions/operations/{operationId}` | owner | v1 |
| A01 | POST | `/v1/functions/{functionId}/invoke` | invoke | v1 |
| A02 | GET | `/v1/functions/executions/{executionId}` | read | v1 |
| A03 | GET | `/v1/functions/executions/{executionId}/result` | read | v1 |
| A04 | POST | `/v1/functions/executions/{executionId}/cancel` | invoke | v1 |
| W01 | POST | `/internal/v1/functions/jobs/claim` | worker | v1 |
| W02 | POST | `/internal/v1/functions/jobs/{jobId}/heartbeat` | worker | v1 |
| W03 | POST | `/internal/v1/functions/jobs/{jobId}/logs` | worker | v1 |
| W04 | POST | `/internal/v1/functions/jobs/{jobId}/complete` | worker | v1 |
| W05 | POST | `/internal/v1/functions/jobs/{jobId}/artifacts` | build_worker | v1 |
| W06 | GET | `/internal/v1/functions/jobs/{jobId}/source` | build_worker | v1 |
| W07 | GET | `/internal/v1/functions/jobs/{jobId}/artifact` | worker | v1 |
| W08 | PUT | `/internal/v1/functions/jobs/{jobId}/artifact` | build_worker | v1 |
| W09 | POST | `/internal/v1/functions/broker/call` | broker | v1 |
| M61 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}/logs` | owner | v1 |
| M62 | GET | `/api/v1/projects/{projectId}/functions/{functionId}/sources/{sourceId}/content` | owner | v1 |
| W10 | GET | `/internal/v1/functions/jobs/{jobId}/assignment` | worker | v1 |
| W11 | POST | `/internal/v1/functions/jobs/{jobId}/secrets/resolve` | execution_worker | v1 |
| W12 | POST | `/internal/v1/functions/jobs/{jobId}/capability` | execution_worker | v1 |
| H01 | POST | `/v1/functions/triggers/{triggerId}/events` | signed_http | later |

### M01 — Create function draft
`POST /api/v1/projects/{projectId}/functions`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: insert function and initial generation. Release: v1. See chapter09 common contracts and T-API-M01.
Parameters: path projectId (required); header Idempotency-Key (required).
Request schema: FunctionCreate. Response schema: Function. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: insert function and initial generation. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M01. Required future test: T-API-M01 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"name": "xxxxxxx", "runtime_id": "node-js-qualified-v1-linux-amd64"}
```
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "name": "xxxxxxx", "runtime_id": "node-js-qualified-v1-linux-amd64", "enabled": false, "state": "draft", "generation": 0, "updated_at": "2026-12-06T14:00:00Z"}}
```

### M02 — List functions
`GET /api/v1/projects/{projectId}/functions`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M02.
Parameters: path projectId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Function[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M02. Required future test: T-API-M02 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M03 — Get function
`GET /api/v1/projects/{projectId}/functions/{functionId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M03.
Parameters: path projectId (required); path functionId (required).
Request schema: none. Response schema: Function. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M03. Required future test: T-API-M03 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "name": "xxxxxxx", "runtime_id": "node-js-qualified-v1-linux-amd64", "enabled": false, "state": "draft", "generation": 0, "updated_at": "2026-12-06T14:00:00Z"}}
```

### M04 — Update description or enable/disable
`PATCH /api/v1/projects/{projectId}/functions/{functionId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: CAS generation; disabled increments epoch and requests cancellation. Release: v1. See chapter09 common contracts and T-API-M04. Optional runtime_id changes future-source default within same family only.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: FunctionUpdate. Response schema: Function. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: CAS generation; disabled increments epoch and requests cancellation. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M04. Required future test: T-API-M04 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"expected_generation": 0, "description": "xxxxxxx"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "name": "xxxxxxx", "runtime_id": "node-js-qualified-v1-linux-amd64", "enabled": false, "state": "draft", "generation": 0, "updated_at": "2026-12-06T14:00:00Z"}}
```

### M05 — Drain and delete function
`DELETE /api/v1/projects/{projectId}/functions/{functionId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: tombstone and enqueue purge; disable all triggers. Release: v1. See chapter09 common contracts and T-API-M05.
Parameters: path projectId (required); path functionId (required); query expected_generation (required); header Idempotency-Key (required).
Request schema: none. Response schema: Operation. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: tombstone and enqueue purge; disable all triggers. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M05. Required future test: T-API-M05 plus linked category tests. Phase:v1.
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "kind": "function_delete", "resource_id": "00000000-0000-4000-8000-000000000001", "state": "pending"}}
```

### M06 — List qualified runtimes
`GET /api/v1/projects/{projectId}/functions/runtimes`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M06.
Parameters: path projectId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Runtime[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M06. Required future test: T-API-M06 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M07 — Get runtime capabilities
`GET /api/v1/projects/{projectId}/functions/runtimes/{runtimeId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M07.
Parameters: path projectId (required); path runtimeId (required).
Request schema: none. Response schema: Runtime. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M07. Required future test: T-API-M07 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "node-js-qualified-v1-linux-amd64", "language": "xxxxxxx", "toolchain_version": "xxxxxxx", "image_digest": "0000000000000000000000000000000000000000000000000000000000000000", "adapter_digest": "0000000000000000000000000000000000000000000000000000000000000000", "os": "linux", "arch": "amd64", "protocol": "superso.functions/1", "status": "qualified", "capabilities": [], "family": "node"}}
```

### M08 — Validate runtime configuration
`POST /api/v1/projects/{projectId}/functions/runtimes/validate`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: bounded validation only. Release: v1. See chapter09 common contracts and T-API-M08.
Parameters: path projectId (required); header Idempotency-Key (required).
Request schema: RuntimeValidate. Response schema: Validation. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: bounded validation only. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M08. Required future test: T-API-M08 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"runtime_id": "node-js-qualified-v1-linux-amd64", "manifest": {"runtime_id": "node-js-qualified-v1-linux-amd64", "entry_point": "xxxxxxx", "dependency_manifest": "xxxxxxx", "lockfile": "xxxxxxx", "protocol": "superso.functions/1"}}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"valid": true, "diagnostics": []}}
```

### M09 — Upload immutable source
`POST /api/v1/projects/{projectId}/functions/{functionId}/sources`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: quarantined object and revision; validate archive. Release: v1. See chapter09 common contracts and T-API-M09.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: SourceUpload. Response schema: Source. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: quarantined object and revision; validate archive. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M09. Required future test: T-API-M09 plus linked category tests. Phase:v1.
Multipart body: archive(binary)+manifest(application/json)+sha256; exact schema/encoding in OpenAPI.
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "sha256": "0000000000000000000000000000000000000000000000000000000000000000", "manifest": {"runtime_id": "node-js-qualified-v1-linux-amd64", "entry_point": "xxxxxxx", "dependency_manifest": "xxxxxxx", "lockfile": "xxxxxxx", "protocol": "superso.functions/1"}, "size_bytes": 0, "state": "quarantined"}}
```

### M10 — List source revisions
`GET /api/v1/projects/{projectId}/functions/{functionId}/sources`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M10.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Source[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M10. Required future test: T-API-M10 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M11 — Get source metadata
`GET /api/v1/projects/{projectId}/functions/{functionId}/sources/{sourceId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M11.
Parameters: path projectId (required); path functionId (required); path sourceId (required).
Request schema: none. Response schema: Source. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M11. Required future test: T-API-M11 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "sha256": "0000000000000000000000000000000000000000000000000000000000000000", "manifest": {"runtime_id": "node-js-qualified-v1-linux-amd64", "entry_point": "xxxxxxx", "dependency_manifest": "xxxxxxx", "lockfile": "xxxxxxx", "protocol": "superso.functions/1"}, "size_bytes": 0, "state": "quarantined"}}
```

### M12 — Validate stored source
`POST /api/v1/projects/{projectId}/functions/{functionId}/sources/{sourceId}/validate`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: persist validation state. Release: v1. See chapter09 common contracts and T-API-M12.
Parameters: path projectId (required); path functionId (required); path sourceId (required); header Idempotency-Key (required).
Request schema: none. Response schema: Validation. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: persist validation state. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M12. Required future test: T-API-M12 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"valid": true, "diagnostics": []}}
```

### M13 — Create isolated build
`POST /api/v1/projects/{projectId}/functions/{functionId}/builds`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: build and durable job insert. Release: v1. See chapter09 common contracts and T-API-M13.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: BuildCreate. Response schema: Build. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: build and durable job insert. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M13. Required future test: T-API-M13 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"source_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "source_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "cancel_requested": false}}
```

### M14 — List builds
`GET /api/v1/projects/{projectId}/functions/{functionId}/builds`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M14.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Build[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M14. Required future test: T-API-M14 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M15 — Get build
`GET /api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M15.
Parameters: path projectId (required); path functionId (required); path buildId (required).
Request schema: none. Response schema: Build. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M15. Required future test: T-API-M15 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "source_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "cancel_requested": false}}
```

### M16 — Read build logs
`GET /api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}/logs`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M16.
Parameters: path projectId (required); path functionId (required); path buildId (required); query limit (optional); query cursor (optional); query after_sequence (optional).
Request schema: none. Response schema: LogPage. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M16. Required future test: T-API-M16 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "next_cursor": "xxxxxxx", "complete": false, "truncated": false}}
```

### M17 — Cancel build
`POST /api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}/cancel`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: request kill and revoke build lease. Release: v1. See chapter09 common contracts and T-API-M17.
Parameters: path projectId (required); path functionId (required); path buildId (required); header Idempotency-Key (required).
Request schema: Cancel. Response schema: Build. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: request kill and revoke build lease. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M17. Required future test: T-API-M17 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"reason": "xxxxxxx"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "source_id": "00000000-0000-4000-8000-000000000001", "state": "canceled", "cancel_requested": true}}
```

### M18 — Create retry build
`POST /api/v1/projects/{projectId}/functions/{functionId}/builds/{buildId}/retry`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: new build linked to terminal failed build. Release: v1. See chapter09 common contracts and T-API-M18.
Parameters: path projectId (required); path functionId (required); path buildId (required); header Idempotency-Key (required).
Request schema: Retry. Response schema: Build. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: new build linked to terminal failed build. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M18. Required future test: T-API-M18 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"acknowledge_duplicate_risk": true}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "source_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "cancel_requested": false}}
```

### M19 — List immutable versions
`GET /api/v1/projects/{projectId}/functions/{functionId}/versions`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M19.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Version[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M19. Required future test: T-API-M19 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M20 — Get version metadata
`GET /api/v1/projects/{projectId}/functions/{functionId}/versions/{versionId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M20.
Parameters: path projectId (required); path functionId (required); path versionId (required).
Request schema: none. Response schema: Version. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M20. Required future test: T-API-M20 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "build_id": "00000000-0000-4000-8000-000000000001", "number": 0, "artifact_id": "00000000-0000-4000-8000-000000000001", "runtime_id": "node-js-qualified-v1-linux-amd64", "sha256": "0000000000000000000000000000000000000000000000000000000000000000"}}
```

### M21 — Create immutable configuration
`POST /api/v1/projects/{projectId}/functions/{functionId}/configurations`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: validate references and grants; increment configuration revision. Release: v1. See chapter09 common contracts and T-API-M21. Draft only; no immediate live grant change. Activation reductions fence running authority; emergency M04 disable or M53 revoke acts immediately.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: ConfigurationCreate. Response schema: Configuration. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: validate references and grants; increment configuration revision. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M21. Required future test: T-API-M21 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"environment_variables": {}, "secrets": [], "grants": [], "limits": {"memory_mib": 256, "cpu_millis": 500, "deadline_seconds": 30, "tmp_mib": 64}, "invocation_policy": {"mode": "authenticated", "allowed_key_ids": [], "max_per_minute": 1}, "retry_policy": {"mode": "none", "max_attempts": 1, "side_effects": "none"}}
```
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "revision": 0, "environment_variables": {}, "secrets": [], "grants": [], "limits": {"memory_mib": 256, "cpu_millis": 500, "deadline_seconds": 30, "tmp_mib": 64}, "invocation_policy": {"mode": "authenticated", "allowed_key_ids": [], "max_per_minute": 1}, "retry_policy": {"mode": "none", "max_attempts": 1, "side_effects": "none"}}}
```

### M22 — List config revisions
`GET /api/v1/projects/{projectId}/functions/{functionId}/configurations`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M22.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Configuration[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M22. Required future test: T-API-M22 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M23 — Get configuration
`GET /api/v1/projects/{projectId}/functions/{functionId}/configurations/{configurationId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M23.
Parameters: path projectId (required); path functionId (required); path configurationId (required).
Request schema: none. Response schema: Configuration. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M23. Required future test: T-API-M23 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "revision": 0, "environment_variables": {}, "secrets": [], "grants": [], "limits": {"memory_mib": 256, "cpu_millis": 500, "deadline_seconds": 30, "tmp_mib": 64}, "invocation_policy": {"mode": "authenticated", "allowed_key_ids": [], "max_per_minute": 1}, "retry_policy": {"mode": "none", "max_attempts": 1, "side_effects": "none"}}}
```

### M24 — Prepare deployment
`POST /api/v1/projects/{projectId}/functions/{functionId}/deployments`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: readiness job; never auto-activate. Release: v1. See chapter09 common contracts and T-API-M24.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: DeploymentCreate. Response schema: Deployment. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: readiness job; never auto-activate. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M24. Required future test: T-API-M24 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"version_id": "00000000-0000-4000-8000-000000000001", "configuration_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "version_id": "00000000-0000-4000-8000-000000000001", "configuration_id": "00000000-0000-4000-8000-000000000001", "state": "preparing", "cancel_requested": false}}
```

### M25 — List deployments
`GET /api/v1/projects/{projectId}/functions/{functionId}/deployments`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M25.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Deployment[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M25. Required future test: T-API-M25 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M26 — Get deployment
`GET /api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M26.
Parameters: path projectId (required); path functionId (required); path deploymentId (required).
Request schema: none. Response schema: Deployment. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M26. Required future test: T-API-M26 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "version_id": "00000000-0000-4000-8000-000000000001", "configuration_id": "00000000-0000-4000-8000-000000000001", "state": "preparing", "cancel_requested": false}}
```

### M27 — Activate ready deployment
`POST /api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}/activate`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: atomic active pointer CAS and audit. Release: v1. See chapter09 common contracts and T-API-M27. Grant reductions increment epoch and cancel affected old executions; increases apply only to new admissions.
Parameters: path projectId (required); path functionId (required); path deploymentId (required); header Idempotency-Key (required).
Request schema: Activation. Response schema: Deployment. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: atomic active pointer CAS and audit. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M27. Required future test: T-API-M27 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"expected_generation": 0}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "version_id": "00000000-0000-4000-8000-000000000001", "configuration_id": "00000000-0000-4000-8000-000000000001", "state": "active", "cancel_requested": false}}
```

### M28 — Create rollback deployment
`POST /api/v1/projects/{projectId}/functions/{functionId}/deployments/rollback`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: new deployment with target snapshots; pending readiness; explicit M27 activation required. Release: v1. See chapter09 common contracts and T-API-M28.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: Rollback. Response schema: Deployment. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: new deployment with target snapshots; pending readiness; explicit M27 activation required. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M28. Required future test: T-API-M28 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"target_deployment_id": "00000000-0000-4000-8000-000000000001", "expected_generation": 0}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "version_id": "00000000-0000-4000-8000-000000000001", "configuration_id": "00000000-0000-4000-8000-000000000001", "state": "preparing", "cancel_requested": false}}
```

### M29 — Cancel preparing deployment
`POST /api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}/cancel`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: cancel readiness; active deployment cancellation forbidden. Release: v1. See chapter09 common contracts and T-API-M29.
Parameters: path projectId (required); path functionId (required); path deploymentId (required); header Idempotency-Key (required).
Request schema: Cancel. Response schema: Deployment. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: cancel readiness; active deployment cancellation forbidden. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M29. Required future test: T-API-M29 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"reason": "xxxxxxx"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "version_id": "00000000-0000-4000-8000-000000000001", "configuration_id": "00000000-0000-4000-8000-000000000001", "state": "canceled", "cancel_requested": true}}
```

### M30 — Get retention policy
`GET /api/v1/projects/{projectId}/functions/{functionId}/retention`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M30.
Parameters: path projectId (required); path functionId (required).
Request schema: none. Response schema: Retention. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M30. Required future test: T-API-M30 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"unreferenced_days": 7, "successful_versions": 2}}
```

### M31 — Set retention policy
`PUT /api/v1/projects/{projectId}/functions/{functionId}/retention`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: enqueue safe reachability-based cleanup. Release: v1. See chapter09 common contracts and T-API-M31.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: RetentionPut. Response schema: Retention. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: enqueue safe reachability-based cleanup. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M31. Required future test: T-API-M31 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"unreferenced_days": 7, "successful_versions": 2}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"unreferenced_days": 7, "successful_versions": 2}}
```

### M32 — Manual dashboard invocation
`POST /api/v1/projects/{projectId}/functions/{functionId}/invoke`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: durable execution admission; sync may return200. Release: v1. See chapter09 common contracts and T-API-M32.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: Invoke. Response schema: InvocationOutcome. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503, 200. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: durable execution admission; sync may return200. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M32. Required future test: T-API-M32 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"input": {"hello": "Ada"}, "mode": "sync"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"kind": "accepted", "execution": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}}}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"kind": "completed", "execution": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "succeeded", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}, "result": {"execution_id": "00000000-0000-4000-8000-000000000001", "expires_at": "2026-12-06T14:00:00Z", "state": "succeeded", "output": {"hello": "Ada"}}}}
```

### M33 — List owner execution history
`GET /api/v1/projects/{projectId}/functions/{functionId}/executions`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M33. M33-only execution-history filters: optional deployment_id binds a canonical hyphenated nonzero UUID (case-insensitive input normalized lowercase) to the same current project/environment/function and may name any historical deployment state; nonexistent or foreign ancestry returns nonrevealing 404. Optional from and to must appear together and filter execution admission created_at in [from,to), not start or terminal time. Accept only strict representable RFC3339 with Z or valid numeric offset and at most 9 fractional digits, normalized to exact UTC; validate exact from<to before rounding. Ceil BOTH SQL bounds to microseconds using overflow-safe operations and reject unrepresentable derived bounds; do not use UnixNano outside its representable range. Equal ceiled bounds form a valid empty interval: authenticate and validate every ancestor, then return truthful empty 200. No maximum span, default window or future-bound rejection is introduced; future intervals are allowed, and the existing initial SQL insertion-time snapshot still excludes later admissions. That snapshot does not freeze mutable execution status. Signed cursor binding includes canonical lowercase deployment identity and exact normalized nanosecond UTC from/to values, not rounded SQL values; changing a filter rejects the cursor. When filters are absent, new cursor fields must be actually omitted (not zero UUID/time structs), preserving legacy no-filter cursor compatibility. Keep all existing six query options, owner authorization, ancestry, rates, no-store and pagination behavior; reject duplicate, wrong-type and unknown query keys. Reject empty limit and empty new deployment_id/from/to fields; preserve baseline empty cursor/status/search/sort/environment values as absence. These three filters are not accepted by other catalog/management operations.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional); query deployment_id (optional); query from (optional); query to (optional).
Request schema: none. Response schema: Execution[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M33. Required future test: T-API-M33 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M34 — Get owner execution status
`GET /api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M34.
Parameters: path projectId (required); path functionId (required); path executionId (required).
Request schema: none. Response schema: Execution. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M34. Required future test: T-API-M34 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}}
```

### M35 — Get owner result
`GET /api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/result`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M35.
Parameters: path projectId (required); path functionId (required); path executionId (required).
Request schema: none. Response schema: ExecutionResult. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503, 410. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M35. Required future test: T-API-M35 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"execution_id": "00000000-0000-4000-8000-000000000001", "expires_at": "2026-12-06T14:00:00Z", "state": "succeeded", "output": {"hello": "Ada"}}}
```

### M36 — Read owner execution logs
`GET /api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/logs`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M36.
Parameters: path projectId (required); path functionId (required); path executionId (required); query limit (optional); query cursor (optional); query after_sequence (optional).
Request schema: none. Response schema: LogPage. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M36. Required future test: T-API-M36 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "next_cursor": "xxxxxxx", "complete": false, "truncated": false}}
```

### M37 — Cancel execution
`POST /api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/cancel`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: fenced cancellation, epoch revocation and quota release after termination. Release: v1. See chapter09 common contracts and T-API-M37.
Parameters: path projectId (required); path functionId (required); path executionId (required); header Idempotency-Key (required).
Request schema: Cancel. Response schema: Execution. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: fenced cancellation, epoch revocation and quota release after termination. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M37. Required future test: T-API-M37 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"reason": "xxxxxxx"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "canceled", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": true}}
```

### M38 — Retry eligible terminal execution
`POST /api/v1/projects/{projectId}/functions/{functionId}/executions/{executionId}/retry`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: new linked execution after current admission checks. Release: v1. See chapter09 common contracts and T-API-M38.
Parameters: path projectId (required); path functionId (required); path executionId (required); header Idempotency-Key (required).
Request schema: Retry. Response schema: Execution. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: new linked execution after current admission checks. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M38. Required future test: T-API-M38 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"acknowledge_duplicate_risk": true}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}}
```

### M39 — Create trigger
`POST /api/v1/projects/{projectId}/functions/{functionId}/triggers`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: insert disabled-until-qualified trigger. Release: later. See chapter09 common contracts and T-API-M39.
Parameters: path projectId (required); path functionId (required); header Idempotency-Key (required).
Request schema: TriggerCreate. Response schema: Trigger. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: insert disabled-until-qualified trigger. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M39. Required future test: T-API-M39 plus linked category tests. Phase:later.
Request example (application/json):
```json
{"name": "xxxxxxx", "type": "event", "enabled": false}
```
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "revision": 0, "name": "xxxxxxx", "type": "event", "enabled": false}}
```

### M40 — List triggers
`GET /api/v1/projects/{projectId}/functions/{functionId}/triggers`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: later. See chapter09 common contracts and T-API-M40.
Parameters: path projectId (required); path functionId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Trigger[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M40. Required future test: T-API-M40 plus linked category tests. Phase:later.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M41 — Get trigger
`GET /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: later. See chapter09 common contracts and T-API-M41.
Parameters: path projectId (required); path functionId (required); path triggerId (required).
Request schema: none. Response schema: Trigger. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M41. Required future test: T-API-M41 plus linked category tests. Phase:later.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "revision": 0, "name": "xxxxxxx", "type": "event", "enabled": false}}
```

### M42 — Update/enable/disable trigger
`PATCH /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: CAS revision, mark suppressed deliveries. Release: later. See chapter09 common contracts and T-API-M42.
Parameters: path projectId (required); path functionId (required); path triggerId (required); header Idempotency-Key (required).
Request schema: TriggerUpdate. Response schema: Trigger. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: CAS revision, mark suppressed deliveries. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M42. Required future test: T-API-M42 plus linked category tests. Phase:later.
Request example (application/json):
```json
{"expected_revision": 1, "enabled": false}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "revision": 0, "name": "xxxxxxx", "type": "event", "enabled": false}}
```

### M43 — Delete trigger
`DELETE /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: disable and tombstone trigger; retain delivery audit. Release: later. See chapter09 common contracts and T-API-M43.
Parameters: path projectId (required); path functionId (required); path triggerId (required); header Idempotency-Key (required).
Request schema: none. Response schema: Ack. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: disable and tombstone trigger; retain delivery audit. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M43. Required future test: T-API-M43 plus linked category tests. Phase:later.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```

### M44 — Set schedule
`PUT /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/schedule`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: validate cron/timezone; CAS occurrence cursor. Release: later. See chapter09 common contracts and T-API-M44.
Parameters: path projectId (required); path functionId (required); path triggerId (required); header Idempotency-Key (required).
Request schema: SchedulePut. Response schema: Schedule. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: validate cron/timezone; CAS occurrence cursor. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M44. Required future test: T-API-M44 plus linked category tests. Phase:later.
Request example (application/json):
```json
{"cron": "xxxxxxx", "timezone": "xxxxxxx", "overlap": "skip", "misfire": "coalesce_latest", "expected_revision": 0}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "trigger_id": "00000000-0000-4000-8000-000000000001", "cron": "xxxxxxx", "timezone": "xxxxxxx", "overlap": "skip", "misfire": "coalesce_latest", "next_due_at": "2026-12-06T14:00:00Z", "revision": 1}}
```

### M45 — Get schedule
`GET /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/schedule`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: later. See chapter09 common contracts and T-API-M45.
Parameters: path projectId (required); path functionId (required); path triggerId (required).
Request schema: none. Response schema: Schedule. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M45. Required future test: T-API-M45 plus linked category tests. Phase:later.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "trigger_id": "00000000-0000-4000-8000-000000000001", "cron": "xxxxxxx", "timezone": "xxxxxxx", "overlap": "skip", "misfire": "coalesce_latest", "next_due_at": "2026-12-06T14:00:00Z", "revision": 1}}
```

### M46 — Remove schedule
`DELETE /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/schedule`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: disable schedule, preserve occurrence records. Release: later. See chapter09 common contracts and T-API-M46.
Parameters: path projectId (required); path functionId (required); path triggerId (required); header Idempotency-Key (required).
Request schema: none. Response schema: Ack. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: disable schedule, preserve occurrence records. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M46. Required future test: T-API-M46 plus linked category tests. Phase:later.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```

### M47 — Inspect deliveries
`GET /api/v1/projects/{projectId}/functions/{functionId}/triggers/{triggerId}/deliveries`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: later. See chapter09 common contracts and T-API-M47.
Parameters: path projectId (required); path functionId (required); path triggerId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Delivery[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M47. Required future test: T-API-M47 plus linked category tests. Phase:later.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M48 — List secret metadata
`GET /api/v1/projects/{projectId}/functions/secrets`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M48.
Parameters: path projectId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Secret[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M48. Required future test: T-API-M48 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M49 — Create write-only secret
`POST /api/v1/projects/{projectId}/functions/secrets`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: encrypt secret version and audit metadata only. Release: v1. See chapter09 common contracts and T-API-M49.
Parameters: path projectId (required); header Idempotency-Key (required).
Request schema: SecretCreate. Response schema: Secret. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: encrypt secret version and audit metadata only. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M49. Required future test: T-API-M49 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"name": "EXAMPLE", "value": "x"}
```
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "name": "xxxxxxx", "revoked": false}}
```

### M50 — Get secret metadata
`GET /api/v1/projects/{projectId}/functions/secrets/{secretId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M50.
Parameters: path projectId (required); path secretId (required).
Request schema: none. Response schema: Secret. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M50. Required future test: T-API-M50 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "name": "xxxxxxx", "revoked": false}}
```

### M51 — Rotate secret value
`POST /api/v1/projects/{projectId}/functions/secrets/{secretId}/versions`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: new encrypted immutable version; does not auto-redeploy. Release: v1. See chapter09 common contracts and T-API-M51.
Parameters: path projectId (required); path secretId (required); header Idempotency-Key (required).
Request schema: SecretRotate. Response schema: SecretVersion. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: new encrypted immutable version; does not auto-redeploy. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M51. Required future test: T-API-M51 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"value": "x"}
```
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "secret_id": "00000000-0000-4000-8000-000000000001", "number": 0, "revoked": false, "purged_at": null}}
```

### M52 — List secret version metadata
`GET /api/v1/projects/{projectId}/functions/secrets/{secretId}/versions`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M52.
Parameters: path projectId (required); path secretId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: SecretVersion[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M52. Required future test: T-API-M52 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M53 — Revoke secret version
`POST /api/v1/projects/{projectId}/functions/secrets/{secretId}/revoke`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: increment epochs and cancel affected jobs. Release: v1. See chapter09 common contracts and T-API-M53.
Parameters: path projectId (required); path secretId (required); header Idempotency-Key (required).
Request schema: SecretRevoke. Response schema: Ack. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: increment epochs and cancel affected jobs. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M53. Required future test: T-API-M53 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"version_id": "00000000-0000-4000-8000-000000000001", "reason": "xxxxxxx"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```

### M54 — Drain and delete secret
`DELETE /api/v1/projects/{projectId}/functions/secrets/{secretId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: reject referenced secret409; otherwise purge operation. Release: v1. See chapter09 common contracts and T-API-M54.
Parameters: path projectId (required); path secretId (required); header Idempotency-Key (required).
Request schema: none. Response schema: Operation. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: reject referenced secret409; otherwise purge operation. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M54. Required future test: T-API-M54 plus linked category tests. Phase:v1.
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "kind": "secret_delete", "resource_id": "00000000-0000-4000-8000-000000000001", "state": "pending"}}
```

### M55 — Get project limits
`GET /api/v1/projects/{projectId}/functions/quotas`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M55.
Parameters: path projectId (required).
Request schema: none. Response schema: Quotas. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M55. Required future test: T-API-M55 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"max_concurrency": 1, "max_queue": 1, "max_storage_bytes": 1048576, "revision": 0, "running": 0, "queued": 0, "storage_bytes": 0}}
```

### M56 — Lower/set owner limits within operator ceiling
`PUT /api/v1/projects/{projectId}/functions/quotas`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: CAS quota revision; cannot reduce below active reservations. Release: v1. See chapter09 common contracts and T-API-M56.
Parameters: path projectId (required); header Idempotency-Key (required).
Request schema: QuotaPut. Response schema: Quotas. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: CAS quota revision; cannot reduce below active reservations. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M56. Required future test: T-API-M56 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"max_concurrency": 1, "max_queue": 1, "max_storage_bytes": 1048576, "expected_revision": 1}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"max_concurrency": 1, "max_queue": 1, "max_storage_bytes": 1048576, "revision": 0, "running": 0, "queued": 0, "storage_bytes": 0}}
```

### M57 — Get bounded usage
`GET /api/v1/projects/{projectId}/functions/usage`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M57.
Parameters: path projectId (required); query from (optional); query to (optional); query function_id (optional).
Request schema: none. Response schema: Usage. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M57. Required future test: T-API-M57 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"from": "2026-12-06T14:00:00Z", "to": "2026-12-06T14:00:00Z", "execution_count": 0, "cpu_ms": 0, "memory_mib_ms": 0, "storage_bytes": 0, "broker_calls": 0}}
```

### M58 — Get bounded metrics
`GET /api/v1/projects/{projectId}/functions/metrics`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M58.
Parameters: path projectId (required); query from (optional); query to (optional); query function_id (optional).
Request schema: none. Response schema: Metrics. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M58. Required future test: T-API-M58 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"from": "2026-12-06T14:00:00Z", "to": "2026-12-06T14:00:00Z", "buckets": []}}
```

### M59 — Read owner audit history
`GET /api/v1/projects/{projectId}/functions/audit`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M59.
Parameters: path projectId (required); query limit (optional); query cursor (optional); query status (optional); query search (optional); query sort (optional); query environment (optional).
Request schema: none. Response schema: Audit[]. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M59. Required future test: T-API-M59 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "page": {"next_cursor": "xxxxxxx", "has_more": false}}}
```

### M60 — Get purge/retention operation
`GET /api/v1/projects/{projectId}/functions/operations/{operationId}`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M60.
Parameters: path projectId (required); path operationId (required).
Request schema: none. Response schema: Operation. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M60. Required future test: T-API-M60 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "kind": "function_delete", "resource_id": "00000000-0000-4000-8000-000000000001", "state": "pending"}}
```

### A01 — Invoke from application
`POST /v1/functions/{functionId}/invoke`
Authorization: legacy write + exact functions:invoke + function policy + JWT by default; cancel additionally same key/subject. PROPOSED. legacy write + exact functions:invoke + function policy + JWT by default; cancel additionally same key/subject. Side effects: durable admission; sync terminal200. Release: v1. See chapter09 common contracts and T-API-A01.
Parameters: path functionId (required); header Idempotency-Key (required).
Request schema: Invoke. Response schema: InvocationOutcome. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503, 200. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: durable admission; sync terminal200. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: invoke / invokeAsync. DB/UI mapping: TRACEABILITY_MATRIX.json API:A01. Required future test: T-API-A01 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"input": {"hello": "Ada"}, "mode": "sync"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"kind": "accepted", "execution": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}}}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"kind": "completed", "execution": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "succeeded", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}, "result": {"execution_id": "00000000-0000-4000-8000-000000000001", "expires_at": "2026-12-06T14:00:00Z", "state": "succeeded", "output": {"hello": "Ada"}}}}
```

### A02 — Read own execution status
`GET /v1/functions/executions/{executionId}`
Authorization: legacy read + exact functions:read-execution + same project/key/subject. PROPOSED. legacy read + exact functions:read-execution + same project/key/subject. Side effects: none. Release: v1. See chapter09 common contracts and T-API-A02.
Parameters: path executionId (required).
Request schema: none. Response schema: Execution. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: getExecution. DB/UI mapping: TRACEABILITY_MATRIX.json API:A02. Required future test: T-API-A02 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "queued", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": false}}
```

### A03 — Read own execution result
`GET /v1/functions/executions/{executionId}/result`
Authorization: legacy read + exact functions:read-execution + same project/key/subject. PROPOSED. legacy read + exact functions:read-execution + same project/key/subject. Side effects: none. Release: v1. See chapter09 common contracts and T-API-A03.
Parameters: path executionId (required).
Request schema: none. Response schema: ExecutionResult. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503, 410. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: getResult. DB/UI mapping: TRACEABILITY_MATRIX.json API:A03. Required future test: T-API-A03 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"execution_id": "00000000-0000-4000-8000-000000000001", "expires_at": "2026-12-06T14:00:00Z", "state": "succeeded", "output": {"hello": "Ada"}}}
```

### A04 — Cancel own execution
`POST /v1/functions/executions/{executionId}/cancel`
Authorization: legacy write + exact functions:invoke + function policy + JWT by default; cancel additionally same key/subject. PROPOSED. legacy write + exact functions:invoke + function policy + JWT by default; cancel additionally same key/subject. Side effects: cancel only actor-owned execution. Release: v1. See chapter09 common contracts and T-API-A04.
Parameters: path executionId (required); header Idempotency-Key (required).
Request schema: Cancel. Response schema: Execution. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: cancel only actor-owned execution. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: cancelExecution. DB/UI mapping: TRACEABILITY_MATRIX.json API:A04. Required future test: T-API-A04 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"reason": "xxxxxxx"}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "created_at": "2026-12-06T14:00:00Z", "function_id": "00000000-0000-4000-8000-000000000001", "deployment_id": "00000000-0000-4000-8000-000000000001", "state": "canceled", "attempt_count": 0, "deadline_at": "2026-12-06T14:00:00Z", "cancel_requested": true}}
```

### W01 — Claim one job or return204
`POST /internal/v1/functions/jobs/claim`
Authorization: private worker mTLS + assigned pool + lease proof for existing job. PROPOSED. private worker mTLS + assigned pool + lease proof for existing job. Side effects: reserve quota and issue fenced lease. Release: v1. See chapter09 common contracts and T-API-W01. Lost-response replay uses sealed claim response, available at most60s and never beyond lease expiry; expired replay409, never a different assigned job.
Parameters: .
Request schema: Claim. Response schema: Lease. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503, 204. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: reserve quota and issue fenced lease. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W01. Required future test: T-API-W01 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"pool": "build", "claim_request_id": "00000000-0000-4000-8000-000000000001", "runtime_ids": ["node-js-qualified-v1-linux-amd64"]}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"job_id": "00000000-0000-4000-8000-000000000001", "kind": "build", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development", "function_id": "00000000-0000-4000-8000-000000000001", "resource_id": "00000000-0000-4000-8000-000000000001", "generation": 1, "lease_token": "xxxxxxx", "expires_at": "2026-12-06T14:00:00Z", "deadline_at": "2026-12-06T14:00:00Z", "lease_id": "00000000-0000-4000-8000-000000000001", "execution_attempt_id": null}}
```

### W02 — Extend current lease
`POST /internal/v1/functions/jobs/{jobId}/heartbeat`
Authorization: private worker mTLS + assigned pool + lease proof for existing job. PROPOSED. private worker mTLS + assigned pool + lease proof for existing job. Side effects: extend no later than absolute deadline. Release: v1. See chapter09 common contracts and T-API-W02.
Parameters: path jobId (required).
Request schema: Heartbeat. Response schema: LeaseStatus. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: extend no later than absolute deadline. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W02. Required future test: T-API-W02 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"lease_token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "generation": 1, "phase": "leased", "lease_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"expires_at": "2026-12-06T14:00:00Z", "cancel_requested": false, "policy_epoch": 0}}
```

### W03 — Append bounded log chunk
`POST /internal/v1/functions/jobs/{jobId}/logs`
Authorization: private worker mTLS + assigned pool + lease proof for existing job. PROPOSED. private worker mTLS + assigned pool + lease proof for existing job. Side effects: idempotent sequence/digest append. Release: v1. See chapter09 common contracts and T-API-W03.
Parameters: path jobId (required).
Request schema: LogAppend. Response schema: Ack. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: idempotent sequence/digest append. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W03. Required future test: T-API-W03 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"lease_token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "generation": 1, "sequence": 0, "sha256": "0000000000000000000000000000000000000000000000000000000000000000", "content": "xxxxxxx", "lease_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```

### W04 — Commit fenced completion
`POST /internal/v1/functions/jobs/{jobId}/complete`
Authorization: private worker mTLS + assigned pool + lease proof for existing job. PROPOSED. private worker mTLS + assigned pool + lease proof for existing job. Side effects: terminal CAS, usage and reservation settlement. Release: v1. See chapter09 common contracts and T-API-W04. Execution effects stop at deadline. Reconciler owns timeout;5s telemetry-only grace never accepts success or extends authority.
Parameters: path jobId (required).
Request schema: Finish. Response schema: Ack. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: terminal CAS, usage and reservation settlement. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W04. Required future test: T-API-W04 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"lease_token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "generation": 1, "lease_id": "00000000-0000-4000-8000-000000000001", "kind": "execution", "duration_ms": 0, "cpu_ms": 0, "peak_memory_bytes": 0, "logs_incomplete": false, "outcome": "succeeded", "output": {"hello": "Ada"}, "cold_start_ms": 0}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```

### W05 — Register quarantined artifact
`POST /internal/v1/functions/jobs/{jobId}/artifacts`
Authorization: private build-pool mTLS + assigned build lease proof. PROPOSED. private build-pool mTLS + assigned build lease proof. Side effects: verify staged object/digest before promotion. Release: v1. See chapter09 common contracts and T-API-W05.
Parameters: path jobId (required).
Request schema: ArtifactRegister. Response schema: Artifact. Statuses: 201, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: verify staged object/digest before promotion. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W05. Required future test: T-API-W05 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"lease_token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "generation": 1, "sha256": "0000000000000000000000000000000000000000000000000000000000000000", "size_bytes": 1, "manifest_sha256": "0000000000000000000000000000000000000000000000000000000000000000", "sbom_sha256": "0000000000000000000000000000000000000000000000000000000000000000", "lease_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP201 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"id": "00000000-0000-4000-8000-000000000001", "sha256": "0000000000000000000000000000000000000000000000000000000000000000", "size_bytes": 0, "state": "quarantined"}}
```

### W06 — Stream assigned source
`GET /internal/v1/functions/jobs/{jobId}/source`
Authorization: private build-pool mTLS + assigned build lease proof. PROPOSED. private build-pool mTLS + assigned build lease proof. Side effects: authorized byte read. Release: v1. See chapter09 common contracts and T-API-W06.
Parameters: path jobId (required); header X-Lease-Token (required); header X-Lease-Generation (required); header X-Lease-Id (required).
Request schema: none. Response schema: Binary. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: authorized byte read. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W06. Required future test: T-API-W06 plus linked category tests. Phase:v1.
Response example HTTP200 (application/octet-stream):
```text
"<verified assigned bytes>"
```

### W07 — Stream assigned verified artifact
`GET /internal/v1/functions/jobs/{jobId}/artifact`
Authorization: private worker mTLS + assigned pool + lease proof for existing job. PROPOSED. private worker mTLS + assigned pool + lease proof for existing job. Side effects: authorized byte read. Release: v1. See chapter09 common contracts and T-API-W07.
Parameters: path jobId (required); header X-Lease-Token (required); header X-Lease-Generation (required); header X-Lease-Id (required).
Request schema: none. Response schema: Binary. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: authorized byte read. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W07. Required future test: T-API-W07 plus linked category tests. Phase:v1.
Response example HTTP200 (application/octet-stream):
```text
"<verified assigned bytes>"
```

### W08 — Upload quarantined artifact bytes
`PUT /internal/v1/functions/jobs/{jobId}/artifact`
Authorization: private build-pool mTLS + assigned build lease proof. PROPOSED. private build-pool mTLS + assigned build lease proof. Side effects: bounded staged write keyed by job; W05 verifies metadata. Release: v1. See chapter09 common contracts and T-API-W08.
Parameters: path jobId (required); header X-Lease-Token (required); header X-Lease-Generation (required); header X-Lease-Id (required).
Request schema: Binary. Response schema: Ack. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: bounded staged write keyed by job; W05 verifies metadata. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W08. Required future test: T-API-W08 plus linked category tests. Phase:v1.
Request example (application/octet-stream):
```text
"<binary bytes>"
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```

### W09 — Perform scoped service action
`POST /internal/v1/functions/broker/call`
Authorization: execution-pool mTLS + short-lived execution capability + live fence + exact service grant. PROPOSED. execution-pool mTLS + short-lived execution capability + live fence + exact service grant. Side effects: validate capability, fence and service idempotency before action. Release: v1. See chapter09 common contracts and T-API-W09.
Parameters: .
Request schema: BrokerCall. Response schema: BrokerResult. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: validate capability, fence and service idempotency before action. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W09. Required future test: T-API-W09 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"execution_id": "00000000-0000-4000-8000-000000000001", "lease_generation": 1, "operation_id": "00000000-0000-4000-8000-000000000001", "service": "database", "action": "database.document.get", "resource": "database/collections/notes/documents/example", "input": {}, "execution_attempt_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"operation_id": "00000000-0000-4000-8000-000000000001", "output": {"hello": "Ada"}}}
```

### M61 — Read readiness/deployment logs
`GET /api/v1/projects/{projectId}/functions/{functionId}/deployments/{deploymentId}/logs`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M61.
Parameters: path projectId (required); path functionId (required); path deploymentId (required); query limit (optional); query cursor (optional); query after_sequence (optional).
Request schema: none. Response schema: LogPage. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M61. Required future test: T-API-M61 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"items": [], "next_cursor": "xxxxxxx", "complete": false, "truncated": false}}
```

### M62 — Download owned source revision
`GET /api/v1/projects/{projectId}/functions/{functionId}/sources/{sourceId}/content`
Authorization: active owner dashboard identity + project/parent ownership + mutation origin check. PROPOSED. active owner dashboard identity + project/parent ownership + mutation origin check. Side effects: none. Release: v1. See chapter09 common contracts and T-API-M62.
Parameters: path projectId (required); path functionId (required); path sourceId (required).
Request schema: none. Response schema: Binary. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: none. Retry/idempotency: 24h required key and body hash for mutations; no key for GET. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:M62. Required future test: T-API-M62 plus linked category tests. Phase:v1.
Response example HTTP200 (application/octet-stream):
```text
"<verified assigned bytes>"
```

### W10 — Get assigned immutable runtime/config/input metadata
`GET /internal/v1/functions/jobs/{jobId}/assignment`
Authorization: private worker mTLS + assigned pool + lease proof for existing job. PROPOSED. private worker mTLS + assigned pool + lease proof for existing job. Side effects: lease-scoped bounded metadata read; build omits execution config/input. Release: v1. See chapter09 common contracts and T-API-W10.
Parameters: path jobId (required); header X-Lease-Token (required); header X-Lease-Generation (required); header X-Lease-Id (required).
Request schema: none. Response schema: Assignment. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: lease-scoped bounded metadata read; build omits execution config/input. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W10. Required future test: T-API-W10 plus linked category tests. Phase:v1.
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"job_id": "00000000-0000-4000-8000-000000000001", "kind": "build", "runtime": {"id": "node-js-qualified-v1-linux-amd64", "language": "xxxxxxx", "toolchain_version": "xxxxxxx", "image_digest": "0000000000000000000000000000000000000000000000000000000000000000", "adapter_digest": "0000000000000000000000000000000000000000000000000000000000000000", "os": "linux", "arch": "amd64", "protocol": "superso.functions/1", "status": "qualified", "capabilities": [], "family": "node"}, "context": {"function_id": "00000000-0000-4000-8000-000000000001", "project_id": "00000000-0000-4000-8000-000000000001", "environment": "development"}, "manifest_sha256": "0000000000000000000000000000000000000000000000000000000000000000"}}
```

### W11 — Resolve assigned secret versions into supervisor memory
`POST /internal/v1/functions/jobs/{jobId}/secrets/resolve`
Authorization: execution-pool supervisor mTLS + assigned execution lease proof; forbidden to build/readiness jobs. PROPOSED. execution-pool supervisor mTLS + assigned execution lease proof; forbidden to build/readiness jobs. Side effects: online lease/epoch/grant validation; no-store and no logging. Release: v1. See chapter09 common contracts and T-API-W11.
Parameters: path jobId (required).
Request schema: LeaseProof. Response schema: SecretMaterial. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: online lease/epoch/grant validation; no-store and no logging. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W11. Required future test: T-API-W11 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"lease_token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "generation": 1, "lease_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"bindings": []}}
```

### W12 — Issue short-lived broker capability
`POST /internal/v1/functions/jobs/{jobId}/capability`
Authorization: execution-pool supervisor mTLS + assigned execution lease proof; forbidden to build/readiness jobs. PROPOSED. execution-pool supervisor mTLS + assigned execution lease proof; forbidden to build/readiness jobs. Side effects: bind principal to current attempt/fence/config/epoch; no admin or provider credentials. Release: v1. See chapter09 common contracts and T-API-W12.
Parameters: path jobId (required).
Request schema: LeaseProof. Response schema: Capability. Statuses: 200, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: bind principal to current attempt/fence/config/epoch; no admin or provider credentials. Retry/idempotency: lease-fenced protocol with request/sequence/operation deduplication. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:W12. Required future test: T-API-W12 plus linked category tests. Phase:v1.
Request example (application/json):
```json
{"lease_token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "generation": 1, "lease_id": "00000000-0000-4000-8000-000000000001"}
```
Response example HTTP200 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"token": "xxxxxxx", "expires_at": "2026-12-06T14:00:00Z", "policy_epoch": 0}}
```

### H01 — Durably ingest signed HTTP event
`POST /v1/functions/triggers/{triggerId}/events`
Authorization: HMAC-SHA256 raw-body signature using trigger-bound secret version; timestamp within300seconds; unique trigger/event ID; no API key or dashboard token. PROPOSED. HMAC-SHA256 raw-body signature using trigger-bound secret version; timestamp within300seconds; unique trigger/event ID; no API key or dashboard token. Side effects: verify raw-body signature/timestamp/event ID; dedupe delivery; enqueue through trigger policy; no execution details leaked. Release: later. See chapter09 common contracts and T-API-H01.
Parameters: path triggerId (required); header X-Superso-Event-Id (required); header X-Superso-Timestamp (required); header X-Superso-Signature (required).
Request schema: SignedEvent. Response schema: Ack. Statuses: 202, 400, 401, 403, 404, 409, 413, 415, 422, 429, 503. Full required fields/nullability/enums/validation in OpenAPI components.
Effects: verify raw-body signature/timestamp/event ID; dedupe delivery; enqueue through trigger policy; no execution details leaked. Retry/idempotency: trigger event ID + body digest,300s signature replay window. Limits/security: common profile above + SEC01–SEC12 applicable controls,14/25/26. SDK mapping: —. DB/UI mapping: TRACEABILITY_MATRIX.json API:H01. Required future test: T-API-H01 plus linked category tests. Phase:later.
Request example (application/json):
```json
{"event_type": "xxxxxxx", "data": {"hello": "Ada"}}
```
Response example HTTP202 (application/json):
```json
{"success": true, "message": "xxxxxxx", "data": {"accepted": false}}
```
