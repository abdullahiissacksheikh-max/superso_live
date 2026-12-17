# PROG-14 management index phase adapter

Date: 2026-12-11. Author: SDK/DX specialist continuing the database specialist's unfinished draft. Independent review pending; this author does not independently approve this new feature. Own source: only `managementcore/indexes.go` and new `indexes_test.go`; shared adapter/read/configuration/coordinator/main and physical foundation files unchanged by this work. Whole PROG-14 remains in-progress.

## Ready internal ports

`NewIndexAdapter(existing IndexService, existing IndexRepository, shared CollectionCursor)` requires the existing managed service/repository contracts and coordinator authenticated cursor. It adds no DDL, rule evaluator, index implementation or credential store. Ports retained for lead integration:

- `ValidateTx(ctx,tx,project,raw) (management.Validation,error)`
- `GetTx(ctx,tx,project,id) (IndexView,error)` and `Status(ctx,tx,project,id) (IndexView,error)`
- `ListTx(ctx,tx,project,url.Values) (page,etag,error)`
- `StageTx(ctx,tx,project,operation,commands) ([]management.Step,error)`
- `Prepare/Retire/Abort(ctx,project,operation) error` and internal `Jobs(...)`
- `ActivateTx(ctx,tx,project,operation,commands,staged) ([]management.Step,error)`
- `PreviewTx(ctx,tx,project,operation,commands) (impact,error)`

Stage commits metadata/jobs before any Prepare call. Prepare delegates the qualified physical lifecycle outside the caller's transaction. Activate delegates the transaction-fenced physical activation or explicit TTL update. Retire/Abort delegate qualified postcommit retirement/candidate cleanup. A TTL-only update has no physical job; phase bridges are deliberate no-ops for that empty-job case, and Activate invokes the authoritative TTL updater. Generic coordinator must validate its durable phase/command records; no-op bridges alone are not evidence a missing/unrecognized operation succeeded.

## Corrected contract and boundaries

Strict IndexSpec accepts definitions only, resolves collection UUID with project scope and active managed collection guard, normalizes ASC/DESC to lowercase Core order and validates all five types/four field types through existing ManagedIndexService.Validate. Unknown nested/server-state fields (physical names, generation, verification, cutoffs) reject. New TTL defaults to paused with86400-second grace; explicit active-at-creation rejects. Existing definition duplicates are diagnosed; validation does not build or prove unique/data compatibility. Warnings disclose unique preparation enforcement and separate TTL activation.

Public generation is a **string**, as required by both RC SDKs. Rebuild expected_generation is also a string; schema error differs from stale CAS. Public views omit physical names, SQL, raw error messages, definitions/jobs/lease secrets. Status checks actual catalog through existing service, then adds latest heartbeat and an allowlisted safe error code. Arrays remain arrays. List supports canonical lifecycle states, collection UUID, limit1–100 and shared authenticated cursor. Cursor binds project/filter/limit/project revision; terminal next_cursor is JSONnull and page includes string project_revision. SQL predicates always retain project scope; exact revision CAS and staged route/resource identity guard writes.

Durable Stage/Activate require authenticated project-bound, unexpired delegation, indexes.write and configuration.apply. Delete and TTL creation/update require resources.delete. Rebuild preserves the existing definition/TTL authority and follows the approved indexes.write rebuild contract; it does not independently enable TTL. Multiple commands modifying the same existing index in one staging phase reject INDEX_COMMAND_CONFLICT rather than guessing revision ordering. Rebuild+TTL update must currently be separate approved operations. This limitation is explicit and must remain discoverable during coordinator/configuration planning.

Preview uses the same staging validator under a savepoint, always rolls metadata/jobs back on success and failure, and performs **no DDL**. It accepts project-bound configuration.plan or configuration.read+indexes.read for inspection, without adding scopes or manufacturing apply authority. Root Plan separately derives command write scopes before invoking it; read validation remains read-only. Impact includes safe existing resource definitions, proposed normalized definitions, unique/TTL/destructive warnings and preview-only candidate IDs. Those random candidate IDs are not durable new-index references or deployment permission.

## Actual local verification

The new tests use the qualified coreFixture's actual registered migrations and designated workspace-only prog12_core database with random cleaned-up schemas. Synthetic authorization supplies an actor context through the real coordinator Plan port; no genuine grant or signed-in HTTP journey is claimed. Physical lifecycle uses actual PostgreSQL/service ports and a deliberately synthetic preparation authorizer, not provider/network calls.

Tests cover all five real physical builds; public safe status/heartbeat/string generation; rebuild and stale CAS; retirement; paused TTL default and separate TTL-only activation; strict server state/foreign collection/active TTL rejection; missing actor/apply scopes; plan-only preview without persistent indexes/jobs; rollback after a partially staged failing preview even when the outer transaction commits; read validation without apply; before-state impact without physical names; authenticated pagination/tamper/filter/project/revision checks; terminal null and string page revision; cross-project resource reads; safe error-code filtering. An initial context-capture fixture omitted required explicit configuration input, correctly failed VALIDATION_FAILED and was corrected; no product authorization fallback was introduced.

## Open integration and release gates

Lead must wire factory/cursor/authorizer/native TTL deleter, public read/validation/command dispatch, coordinator durable preparation phases and recovery, final retirement completion, snapshots/export/capability inventory and configuration planning. Delete retirement increments the resource revision after ActivateTx; the coordinator must refresh final step revisions/snapshot after Retire, rather than reporting activation's intermediate deleting revision as final metadata. Stage retries must consume recorded steps rather than enqueue duplicate jobs. In-flight expiry/revocation needs the qualified root coordinator fences through physical preparation and activation.

New collection reference resolution may be previewed by root inside an outer savepoint to obtain canonical collection IDs, but this file does not implement declarative references/new index IDs, complete dependency scheduling or route binding. No advertised live management capability is inferred from these ports or tests. Native worker/outbox foundation and its independent review are separate records. Full actual HTTP authorization, SDK-to-Core/owner approval journeys, independent review, browser/agent acceptance, Development/Staging and release gates remain open. No API startup, shared-stage migration, credentials, provider, publication or deployment occurred.

SDK impact independently JS and Flutter: implements existing approved RC management index methods (list/get/validate/create/delete/status/rebuild/updateTtl), no extra SDK API or package/version change. Prospective coordinated platform release remains additive minor subject to final assessment and backend availability. Public runtime SDK behavior preserved. Canonical skills must synchronize only after contracts are implemented/verified/released; no skill edits here.

## Final author verification and handoff

Final full managementcore race suite PASS2.696s:14 top-level tests (13 actual PostgreSQL fixture tests and one pure safe-error test), plus six schema subcases, zero skips. This includes both new index adapter actual-PG tests and existing Core regression tests. These are author checks, not independent approval or real HTTP/owner grant proof. Exact command: `go test ./internal/managementcore -count=1 -race -v` with only the designated MGMT_CORE_TEST_DSN fixture supplied, application DATABASE_URL unset and workspace compiler temporary directory.

Two-file manifest `.run/programmable-index-adapter/source-manifest.json`, aggregate SHA-256 `9d2304f8234bba5692842b8f7de07450db589a8c9ce16e5742585bb8215a787f`:

- `backend/internal/managementcore/indexes.go`: `968fc3210de2893ca83958c790485bdb955039cee7ae126b8c17df35ae3c4f6b`
- `backend/internal/managementcore/indexes_test.go`: `7b7f1732a3ab0379d9f6e4f91c8234c308cfe28939c1c5c4c0ea9fa0126e6f74`

Files released for independent review and lead integration. No whole-task completion or public route availability is claimed.
