# Database investigation and control-plane design

Status: proposed Stage A design, 11 December 2026; PROG-02. Source baseline `ceae0d3` plus preserved pre-existing dirty worktree. Static inspection only: no API startup, migration, database connection, provider call or Production request. “Source verified” below proves implementation shape, never deployment or successful runtime behavior. Independent architecture review remains separate.

## Evidence map and capability classification

Paths refer to repository source; line numbers identify the inspected snapshot.

| Capability | Classification | Evidence and practical meaning |
|---|---|---|
| Explicit collection create/list/get | Existing source verified; public runtime and dashboard contracts | [CollectionService](../../../backend/internal/modules/database/service/collection_service.go), lines 71–117; route inventory below. Metadata is PostgreSQL `db_collections`, not one SQL table per collection. |
| Implicit collection creation | Existing source verified | [DocumentService](../../../backend/internal/modules/database/service/document_service.go), lines 186–204, inserts document then upserts metadata; metadata upsert error is ignored. Provisioning must not duplicate this store. |
| Collection rename | Existing but limited | [SDKCollectionHandler](../../../backend/internal/modules/database/sdk/handler/sdk_collection_handler.go), lines 92–119, changes display `name`, preserving `path`; this is not a collection path/document migration. |
| Collection SDK deletion | Existing but behavior differs from handler comment | [CollectionRepository](../../../backend/internal/modules/database/repository/collection_repository.go), lines 109–117, soft-deletes metadata tree only. It does not delete `db_documents`; SDK handler comment says all documents are removed. Direct document paths do not inherently become inaccessible because metadata is soft-deleted. Do not promise delete semantics without regression evidence. |
| Dashboard permanent collection purge | Existing separate destructive contract | [CollectionHandler](../../../backend/internal/modules/database/handler/collection_handler.go), lines 96–118; [PurgeOwned](../../../backend/internal/modules/database/repository/collection_purge.go) verifies developer ownership, exact name confirmation, transaction/locks, deletes descendant documents/metadata and cascaded history, records content-free audit. It is not safe to expose as a normal desired-state omission. |
| Rules deny/auth/public/owner/owner_field/role/any/all | Existing source verified, runtime re-verification required | [Expression grammar](../../../backend/internal/authz/expr.go), lines 9–29 and 97–203; one authoritative parser/evaluator. `"admin"` is not a valid expression; role names live in project collections. |
| Rule inheritance/operations | Existing source verified | [RulesService](../../../backend/internal/modules/database/service/rules_service.go), lines 114–127, 164–200: absent collection row inherits project default; list falls back to read; create/update/delete fall back to write. `nil` optional override means inherit, not a literal custom `inherit` expression. Missing/undeployed effective row denies. |
| Rules list/get/save/deploy/delete | Existing but dashboard-only supported management surface | Dashboard routes exist; no rules namespace under public database SDK route registration. Do not call dashboard routes from distributed apps. |
| True draft/live separation | Existing but incomplete; architecture blocker DB-01 | [RulesRepository](../../../backend/internal/modules/database/repository/rules_repository.go), lines 33–55, overwrites one row and marks it undeployed; [RulesService.Expr](../../../backend/internal/modules/database/service/rules_service.go), lines 194–200, then denies. Saving a draft removes previous live enforcement rather than preserving it. |
| Rule history/rollback/CAS | Missing | Row version counter exists, immutable revision history and live pointer do not. Deploy SQL lines 120–136 has no expected version and can report success for no matching row. In-process project mutex lines 72–87 is single-instance protection, not transactional multi-process concurrency. |
| Index catalog CRUD/status | Existing internally/dashboard-only; incomplete semantics | [IndexService](../../../backend/internal/modules/database/service/index_service.go), lines 35–57, validates name/path/type/nonempty fields and sets `ready` without creating physical indexes. [Repository](../../../backend/internal/modules/database/repository/index_repository.go) only writes catalog rows. |
| single_field/composite/unique/text/ttl indexes | Existing but incomplete, all five mandatory implementation gaps | UI/model/DDL enumerate all five; none has a developer-managed physical build. No unique constraint enforcement or TTL deletion worker was found in this path. Text search executes PostgreSQL full-text matching but not its advertised text index. |
| string/number/boolean/timestamp, ASC/DESC | Existing UI/DTO metadata, incomplete validation/execution | [Dashboard](../../../frontend/src/pages/projects/database/DatabaseIndexes.tsx), lines 6–8, 139–146; [DTO](../../../backend/internal/modules/database/dto/index_dto.go). Service does not validate each field path/order/type/cardinality or compile typed index expressions. |
| Missing-index error/suggestion | Existing but incomplete | [QueryService](../../../backend/internal/modules/database/service/query_service.go), lines 121–198: above 1,000 metadata-count documents, each filter/sort field must be first field of a `ready` catalog entry; lookup errors fail open. Type/direction/compound ordering are ignored. [Database errors](../../../backend/internal/modules/database/errors/database_errors.go), lines 103–132: `INDEX_REQUIRED` 400 embeds suggested JSON in message text, with field/order but no type. |
| Query execution evidence mechanism | Existing source verified, not executed here | [QueryRepository](../../../backend/internal/modules/database/repository/query_repository.go) supports real EXPLAIN ANALYZE; [QueryService](../../../backend/internal/modules/database/service/query_service.go), lines 201–234, adds recommendations. Catalog `ready` is not performance evidence. |
| Role-source protection/owner integrity | Existing reusable security mechanisms | [Policy helper](../../../backend/internal/modules/database/sdk/handler/policy.go), lines 81–168, rejects self role writes and collection manage on role sources; [Evaluator](../../../backend/internal/authz/eval.go), lines 65–82, binds owner to server `created_by` and checks owner_field remains caller on updates. [Repository updates](../../../backend/internal/modules/database/repository/document_repository.go), lines 126–168, do not update `created_by`. Application data fields are not metadata. |
| Dedicated official management client | Missing in this module | Public route registration has runtime collection/document/query operations, not rules/index infrastructure authorization. Existing `database.manage` allows runtime collection display-name/delete operations; it must never grant authority to configure its own policy or security rules. |

No inspected capability is labelled deprecated. True path rename is missing and intentionally unsupported in the proposed first contract; existing display-name update is retained. Any requested path rename must be a separately approved data migration with complete rule/index/role-source/document impact.

## Existing endpoint inventory

Actual registration authority: [dashboard routes](../../../backend/internal/modules/database/routes/database_routes.go), [public database routes](../../../backend/internal/modules/database/sdk/routes/sdk_routes.go). This table describes existing routes, not proposed `/management` routes.

Dashboard prefix `D = /api/v1/projects/:projectId/database`. All rows require dashboard developer JWT and URL project ownership via [main.go](../../../backend/cmd/api/main.go), lines 375–399, and [ProjectOwner](../../../backend/internal/middleware/project_owner.go). The database group adds JWT again, request IDs and structured logging. Application user tokens and public keys are not dashboard authentication.

| HTTP | Actual route after D | Purpose |
|---|---|---|
| GET | /overview | Overview |
| GET | /collections | List top-level or parent-path children |
| POST | /collections | Create/upsert collection metadata and initial rule hook |
| GET | /collections/* | Collection metadata; wildcard supports path |
| DELETE | /collections/* | Owned permanent purge; exact `confirmation_name` required |
| GET | /collections/:collection/documents/ | List documents |
| POST | /collections/:collection/documents/ | Create document |
| GET | /collections/:collection/documents/:docId | Get document |
| PUT | /collections/:collection/documents/:docId | Replace document |
| PATCH | /collections/:collection/documents/:docId | Patch document |
| DELETE | /collections/:collection/documents/:docId | Delete document |
| POST | /collections/:collection/documents/:docId/restore | Restore document |
| GET | /collections/:collection/documents/:docId/history | Document history |
| POST | /collections/:collection/documents/:docId/history/:version/restore | Restore document version |
| POST | /query | Execute query |
| GET | /query-history | Query history |
| GET | /query-history/:id | Query history entry |
| GET | /indexes | List index catalog |
| POST | /indexes | Create index catalog row |
| GET | /indexes/:indexId | Get index catalog row |
| PATCH | /indexes/:indexId | Rename catalog display name only |
| POST | /indexes/:indexId/enable | Mark catalog row ready |
| POST | /indexes/:indexId/disable | Mark catalog row disabled |
| DELETE | /indexes/:indexId | Delete catalog row |
| POST | /saved-queries | Save query |
| GET | /saved-queries | List saved queries |
| GET | /saved-queries/:id | Get saved query |
| PATCH | /saved-queries/:id | Rename saved query |
| PATCH | /saved-queries/:id/favorite | Favorite saved query |
| POST | /saved-queries/:id/duplicate | Duplicate saved query |
| DELETE | /saved-queries/:id | Delete saved query |
| GET | /rules | List rule rows |
| GET | /rules/default | Get project default |
| GET | /rules/collection/:collection | Get collection effective rules |
| PUT | /rules | Upsert mutable rule row |
| POST | /rules/deploy | Mark current row deployed |
| DELETE | /rules/collection/:collection | Remove collection override; fallback may become more permissive |
| GET | /usage | Usage |
| GET | /settings | Database settings |
| PUT | /settings | Update database settings |
| GET | /logs | Database audit log |

Public prefix `R = /v1/database`. API key carries project scope and required `read`, `write` or `delete` operation; optional end-user JWT is validated after key. Trusted keys bypass document rules; ordinary identities receive authoritative rule evaluation. Exact middleware factories and registration order are in `sdk_routes.go`.

| HTTP | Actual route after R | Required key scope / additional behavior |
|---|---|---|
| POST | /query | read; list rule/ownership filter |
| POST | /count | read; list rule/ownership filter |
| POST | /exists | read; runtime rule checks |
| POST | /batch | write; per-operation runtime rule checks |
| POST | /bulk | write; runtime rule checks |
| GET | /collections | read; collection metadata discovery |
| POST | /collections | write; **no checkManage call** in create handler |
| GET | /collections/:collection | read; collection metadata |
| PATCH | /collections/:collection | write + trusted/runtime `database.manage`; rejects role-source collection |
| DELETE | /collections/:collection | delete + trusted/runtime `database.manage`; rejects role-source collection; metadata soft-delete |
| GET | /collections/:collection/documents/ | read; document list rule |
| POST | /collections/:collection/documents/ | write; create rule |
| GET | /collections/:collection/documents/:docId | read; document read rule |
| PUT | /collections/:collection/documents/:docId | write; update rule |
| PATCH | /collections/:collection/documents/:docId | write; update rule |
| DELETE | /collections/:collection/documents/:docId | delete; delete rule |
| POST | /collections/:collection/documents/:docId/restore | write; update rule |
| GET | /:collection | read; short-form list |
| POST | /:collection | write; short-form create |
| GET | /:collection/:docId | read; short-form get |
| POST | /:collection/:docId | write; short-form create with URL ID |
| PUT | /:collection/:docId | write; short-form replace |
| PATCH | /:collection/:docId | write; short-form patch |
| DELETE | /:collection/:docId | delete; short-form delete |
| POST | /:collection/:docId/restore | write; short-form restore |

Route shapes do not prove every operation's full correctness. Existing runtime collection create is not official infrastructure management authorization and must not be used to infer rules/index/policy authority.

## Architecture blockers and compatibility decisions

**DB-01: saving draft disables live rules.** Source-confirmed behavior above can lock out legitimate application users. Change required: immutable rule revisions, separately referenced draft/live pointers and optimistic concurrency. Reuse the parser/evaluator and row scope resolution; do not introduce a second rules engine. This intentionally corrects draft behavior, requires regression/migration evidence and dashboard update; preserve existing deployed effective expressions exactly on migration. Existing undeployed rows stay non-live/deny; never guess a former live revision because overwritten history cannot be recovered from current tables.

**DB-02: index lifecycle is not implemented.** All five types remain mandatory, separately measured Stage B work, not optional deferrals. API/SDK/docs must expose no readiness/performance/unique/expiry guarantee until actual backend verification. Historical catalog rows need `implementation_state: legacy_definition` disclosure and planned build, not automatic enforcement. In particular, never automatically turn historical unique/TTL metadata into newly destructive constraints or data deletion.

**DB-03: index enable/disable tenant predicate missing.** Source-confirmed chain: attacker owns Project A and has valid developer JWT; URL A passes global owner check. If attacker already knows Project B's index UUID, `POST D/indexes/{B-index-uuid}/enable` or `/disable` parses A and UUID ([handler](../../../backend/internal/modules/database/handler/index_handler.go), lines 150–183), but service Enable/Disable lines 72–78 ignores projectID; repository UpdateStatus lines 112–117 executes `WHERE id = $1` only. Cross-project mutation is therefore supported by the inspected code path, but no HTTP exploit was executed here. Ordinary GET/list remain project-scoped and are not a B-UUID discovery oracle. Required fix in approved implementation: project predicate in every repository mutation/job and affected-row verification, including internal workers; negative two-project test with known foreign UUID. This is a release blocker for promoting the management surface, not authorization to hotfix Production during Stage A.

**DB-04: project default uniqueness is incomplete.** Schema's ordinary `UNIQUE(project_id, collection)` permits multiple NULL default rows; Upsert's conflict target will not coalesce them. GetDefault can select an arbitrary row; Deploy marks all NULL rows. Migration must first inventory duplicates without exposing document content, stop for explicit owner resolution when differing effective values exist, then enforce one default identity through a non-null normalized scope key. No silent deletion of historical rows.

**DB-05: provisioning can expose auth-only initialization.** Current `EnsureDefault` (lines 422–470) auto-deploys read/write `auth` for missing collection rule unless a deployed project default exists; role sources get read auth/write false. Document create invokes it before rule check ([SDKDocumentHandler](../../../backend/internal/modules/database/sdk/handler/sdk_document_handler.go), lines 106–109). This is existing verified source behavior, not universal default-deny. Preserve legacy runtime behavior for existing clients; a management-created collection must insert explicit deny/live initial rule in the same transaction as metadata, before any application can write. Only an explicitly approved deployment changes it. Do not run Collection.Create then install restrictive rules afterward. Role dependencies must be protected before references become live.

**DB-06: collection deletion/initialization semantics require truthful contracts.** Existing SDK soft-delete uses unescaped SQL LIKE on valid path prefixes (`_` may match siblings); permanent purge uses literal prefix checks correctly. Existing document creation upsert can revive metadata. Declarative apply must never interpret omission as deletion, revive a deleted collection implicitly, or claim reversible data rollback from metadata-only recovery. Keep destructive management deletion behind explicit plan, confirmation and data-impact authorization; refuse role-source in use. Preserve dashboard purge as an existing distinct contract, not automatic management API behavior.

**DB-07: initialization error path and audit actor need correction.** `EnsureDefault` lines 456–458 only stops on a successfully read deployed default; a default lookup error can continue into auth-only provisioning if subsequent queries succeed. Management provisioning must fail closed on any default/dependency read error. [RulesHandler](../../../backend/internal/modules/database/handler/rules_handler.go), lines 122–125, reads `admin_id` as string, while ProjectOwner reads it as `uuid.UUID`; deployment actor can therefore be empty. Current rule/index services have no durable revision-linked management audit transaction. Request logging is useful evidence but not a substitute for committed mutation audit. Stage B must use one typed principal identity and durable audit for both dashboard and management adapters; verify no credentials/expression secrets or document bodies enter logs.

## Proposed authoritative database architecture

All proposals require owner architecture approval and Stage B implementation. Dashboard adapters and official management handlers call the same Core services/repositories. A management principal is distinct from API-key users/trusted runtime keys; authorization is enforced before service invocation and project ID is required by every repository method. Root API contract owns canonical endpoint names, authentication, envelope and rate-limit values; this document specifies database semantics.

### Rules

Use logical rule scope `default` or collection ID, avoiding slash-encoding ambiguity. Store immutable `db_rule_revisions(project_id, scope_id, revision, rules, source, author, created_at, hash)` and `db_rule_heads(project_id, scope_id, draft_revision, live_revision, version)`; uniqueness includes project and normalized non-null scope. Append revision + head update + durable management audit in one transaction under project advisory lock; require expected head version. Locks cover rules, policy updates and role-source dependency validation together. Runtime reads only live pointer; draft saves never change live. Inheritance is resolution to project live default, then deny when none exists; never fallback to weaker default on DB error.

Selected semantics for proposed `management.database.rules`:

| Method | Semantics |
|---|---|
| list/get | Return exact scope, explicit/effective source, immutable live/draft revision IDs and head version; `get` must distinguish missing override from inherited effective rules. |
| create | Create logical scope with deny live and candidate draft; fail if scope exists. Does not deploy permissive candidate. |
| update/saveDraft | Same operation: append validated draft against expected version; update is SDK alias only if owner contract accepts it. Live untouched. |
| validate | Pure parse/limits + list-filterability + proposed whole-project role-source graph + dependency existence + effective-diff warnings. No live mutation or pretend runtime proof. |
| deploy | Deploy explicit draft revision with expected head/project version, approved plan hash and deploy scope; atomic pointer update and audit; revalidate role protections against current state. |
| history | Cursor-page immutable revisions and deployment events scoped to project/scope. |
| rollback | Select old immutable rules, validate against today's protected role sources, produce new draft and approved deployment; append new revision, never erase history/reuse old version number. |
| delete | Remove override only via deployment-authorized plan; expose exact resulting inherited/default deny expression and affected role sources. Default scope cannot be deleted. Audit tombstone; inheritance that weakens access requires explicit sensitive-change approval. |

Preserve grammar limits (depth 3, leaves 8, role lookups 4; max 32 role values), authoritative rule fallbacks, default deny, owner metadata and self-role-write prevention. A simulated fixture result is labelled simulation, never a guarantee about unseen application data. Verify multiple users, anonymous users, separate projects, raw HTTP and dashboard visibility. Include owner_field replacement/patch, sentinels, restore, batch/bulk, list/count/exists/query and realtime regression coverage. Rule expression checks and write must not race ownership-field changes; transactional runtime regression review is mandatory.

### Indexes

Use the existing `db_indexes` identity store with additive revision, definition fingerprint, physical generation, lifecycle job and implementation-state metadata. All five types remain scheduled requirements. Keep legacy definitions readable; new management contract requires supported verified capability and validates before enqueueing build. Physical identifiers are generated from internal UUIDs/hashes; users never submit SQL/PG identifiers. Project and collection restrictions are compiled from validated internal identities; lock/statement timeouts and quotas bound resource use.

Initial selected validation: at most 8 fields for composite/unique; exactly 1 for single_field/text/ttl. Reject duplicate field paths, unknown type/order, invalid identifier/path and unsupported expression size. `order` uses canonical lower-case `asc|desc` (UI labels remain ASC/DESC). Require explicit field type for new definitions. TTL requires timestamp field, non-negative integer `expire_after_seconds`, UTC reference semantics and explicit destructive activation approval. Text requires string field and initial fixed `english` analyzer matching existing `text_search`; do not silently change language. Return deterministic field errors, never raw SQL/provider errors or data values.

| Type | Required actual implementation and acceptance |
|---|---|
| single_field | Physical scoped B-tree expression index, ASC/DESC; `ready` only after catalog validity and intended query compatibility checks. |
| composite | Ordered scoped B-tree expressions; leading equality + range/sort compatibility verified, not “field appears somewhere.” Mixed direction, null/missing data and pagination fixtures. |
| unique | Physical unique scoped expression index for active documents; preflight duplicates/malformed types with aggregate counts; DB constraint is final race-safe authority. `UNIQUE_CONSTRAINT` on conflict mapped for all document writers including batch/restore. Missing/null values do not participate; no automatic duplicate cleanup. |
| text | Scoped GIN index on exactly the query compiler's `to_tsvector('english', ...)` expression; actual text_search results and PostgreSQL plan evidence. |
| ttl | Physical expiry lookup plus bounded durable scheduler, not an index alone. Expire only active matching project/collection documents, using soft-delete through authoritative delete/audit/realtime behavior. Re-read current expiration/version before mutation, prevent stale-job delete after extension, retain ordinary recovery window. Explicit activation and pause/recovery control; no immediate unbounded deletion of historical data. |

Index type annotation must not silently alter existing query semantics. Current `=` uses text extraction; numeric range uses guarded numeric expression; custom ordering is lexicographic text (nested order is unsupported). Reuse one expression compiler for query and DDL: build type-compatible predicate expression plus a legacy text/order companion when required, report which operator/order shapes each physical generation supports. A numeric typed range index alone must not satisfy legacy text equality/sort coverage. Timestamp/boolean metadata must not silently introduce typed comparisons into old clients. Add typed sorting only as an explicit separately versioned query option if approved; it is not necessary to preserve existing text sort. Shared generated normalized values may be used where PostgreSQL index-expression immutability requires them, especially UTC timestamps; stage tests must prove mixed/malformed data produces null/exclusion rather than query-wide cast failures. No advertised coverage for unsupported nested sorting.

Create atomically reserves normalized `(project, collection, definition fingerprint)` and quota, then enqueues durable job. Identical definition/name+idempotency request returns same resource; same name/different definition conflicts. Existing schema has no unique index-name constraint, despite repository's `isUniqueViolation` mapping; add explicit safe uniqueness after duplicate disposition. Worker uses leased durable jobs and project fencing; build concurrently outside transaction where necessary, inspect PG catalog validity, persist errors with sanitization, reconcile crashes/orphan invalid physical indexes. Lifecycle: queued → building → ready or error; rebuild creates new generation and swaps only after ready; old generation remains until safe retirement. Tenant predicate applies on every transition. Deletion checks dependency plan and exact current revision; remove physical object in durable job and only finish after reconciliation. Existing enable/disable stays a dashboard compatibility adapter; it must not manufacture ready state. TTL pause disables deletion, not authorization.

Resource defaults proposed for owner approval: 50 logical indexes/project, 2 simultaneous build jobs/project, 8 fields/index, 30-second validation timeout; large build duration is job-managed with explicit cancellation/time limits. Administrative tiers can later change quotas through supported platform configuration. Rate-limit values belong to the shared management contract.

`INDEX_REQUIRED` retains current code/status/message for old SDKs and adds typed `details.suggested_index`, `query_signature`, `capability_version`, `supported`, `reason`, and compatibility requirements. Do not guess field type from its name or one sample; suggestion is incomplete until declared schema/provisioning input supplies type. Query planner evaluates compatible physical ready generations and built-in indexes, not legacy catalog flags. Stage B must record behavior change above the current 1,000 threshold; do not fail previously allowed production queries without compatibility rollout. A suggestion can be pulled into a plan by authorized tooling; ordinary clients never auto-create indexes. EXPLAIN acceptance records actual plan and results on bounded fixtures before/after; no universal latency promise.

### Collections and dependency ordering

Reuse metadata, explicit/implicit paths and existing document store. Management `create` uses exact validated path/name/parent identity with atomic metadata+deny rule head+audit; idempotency matches canonical definition. Management display-name update is not rename of path. `get` returns existence, metadata revision, parent, rule source, index/role dependencies and deletion state. Collection existence can be expressed through `get` typed not-found; no redundant endpoint is necessary.

Plan order: discover and snapshot revision → validate desired whole graph → prepare protected role-source collections and deny live rules atomically → prepare collection metadata → save drafts → create and await verified indexes → approve/deploy coherent rule/policy revision → verify intended runtime operations → transition enforcement under separate compatibility evidence. Partial failure records per-operation status; do not auto-compensate by dropping collections, indexes or documents. Tightening permissions is not “undo” without authorization. Existing protected role-source checks run for both desired and live graphs throughout, not only final state.

Management collection deletion is a separate explicitly authorized operation. Preview affected descendant metadata/documents/history/rules/indexes/role dependencies, exact project/name/revision and recovery limitations. Refuse protected role source unless an approved dependency-removal plan is already applied. Default declarative apply never performs purge or omission deletion. Path rename is rejected with `UNSUPPORTED_OPERATION` and migration guidance. Existing SDK behavior remains unchanged until separately approved compatibility remediation; documentation must accurately disclose it.

## Tests and outstanding evidence

Source-inspected existing tests: [authz tests](../../../backend/internal/authz/authz_test.go) cover grammar, ownership, role lookup limits, list filtering and source protection; [ARCH-08 database tests](../../../backend/internal/modules/extauth/tests/arch08_database_test.go) define real disposable PostgreSQL/HTTP owner, owner_field, roles/revocation, trusted-key, security API and prior finding cases; [ARCH-03](../../../backend/internal/modules/extauth/tests/arch03_database_rules_test.go) covers deny side effects, tokens, batch and project-default preservation; [ARCH-13](../../../backend/internal/modules/extauth/tests/arch13_tenant_isolation_test.go) covers URL tenant checks; [purge integration](../../../backend/internal/modules/database/repository/collection_purge_test.go) defines disposable PG setup. These test files were read, not executed in Stage A. Existing purge fixture creates temporary state under `/tmp`; any future authorized fixture must be adapted/configured to respect this mission's workspace boundary.

Mandatory Stage B acceptance: known-foreign-index UUID mutation rejection; public/trusted/user/app-admin direct HTTP management denial; expected-version conflicts across processes; draft/live continuity; missing default/duplicate default migration disposition; unknown expressions fail closed; ownership invariants; role-source dependency protection including policy-only references; delete fallback impact; all five real index types and typed fields; mixed-data failure; duplicate concurrent unique inserts; TTL extension races/paused activation; job crash/restart/idempotency; query plan compatibility; dashboard pull/write/read consistency; old JS/Flutter 0.7.0 runtime regression. No mandatory index type or security case is silently deferred.

Stage A blockers: owner architecture approval; independent review of this design and cross-domain contracts; no current live runtime/Production compatibility recheck authorized. Production compatibility claims must remain dated release evidence from parent dossier. Backend, JS SDK, Flutter SDK and skills need additive management surface assessment in the root design; no product code or package version changed here.
