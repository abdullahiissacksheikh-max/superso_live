# PROG-13 managed collection foundation — implementation evidence

11 December 2026. Implementation author: database specialist AI agent; independent review **pending**. Scope authorized by lead after owner Stage B approval: atomic deny provisioning, managed tombstone storage and runtime guard foundation. This is a local implementation checkpoint, not completion of PROG-13, management integration, SDK acceptance, shared Staging or release.

The existing [rules foundation checkpoint](implementation-PROG-13.md) remains authoritative for the earlier rule revision work. That work was not independently reviewed by its author. This slice preserves its behavior and adds only the requested `RoleSourcesTx` helper to the stable rule service.

## Interfaces and authoritative reuse

[ManagedCollectionService](../../../backend/internal/modules/database/service/collection_service.go) extends the existing collection service through a type assertion:

- `Guard(ctx, projectID, path) error` checks the exact/ancestor managed tombstone and fails closed on storage errors. Blocked runtime access returns existing `COLLECTION_NOT_FOUND`; trusted runtime credentials receive the same fence.
- `ProvisionTx(ctx, tx, projectID, path, name, parentPath, expectedRevision, actor) (*model.Collection, error)` validates/derives path and parent, uses the authoritative metadata repository and existing rule service `SaveDraftTx`/`DeployRevisionTx`, and appends synchronous domain audit in the same transaction. New collections are deny-live immediately at commit; no legacy auth-only initialization is called. A pre-existing hidden rule scope conflicts instead of being overwritten. Matching existing metadata remains unchanged; rule changes on existing collections require a separate approved rule command.
- `SoftDeleteTx(ctx, tx, projectID, path, expectedRevision, confirmationName, actor)` checks exact current name/revision and all live/draft/policy role-source dependencies, then installs a retained-data managed tombstone on the exact metadata row and descendants.
- `RestoreTx(ctx, tx, projectID, path, expectedRevision, actor)` clears only that deletion's group and installs deny-live rules on every restored collection in the same transaction. It does not restore purged documents, deploy prior permissive rules or clear independently deleted descendants.

`expectedRevision` is `*int64` for provision (zero identifies absence) and `int64` for delete/restore. Callers must abort/rollback on any returned error; these methods intentionally do not commit the caller's transaction. Management coordinator owns approval/project revision/operation audit and post-commit notification/outbox integration.

[ManagedCollectionRepository](../../../backend/internal/modules/database/repository/collection_repository.go) supplies `Guard/GuardTx`, `GetManagedTx` (including tombstone metadata), `ProvisionTx`, `MarkTombstoneTx` and `RestoreManagedTx`. Root resolves collection UUID to path before calling domain methods; no user-supplied SQL is accepted.

[Collection model](../../../backend/internal/modules/database/model/collection.go) adds `IsManaged bool`, `ManagedRevision int64` (JSON string), `ManagedTombstone bool`, `ManagedDeleteRoot *string`. Managed revision starts at 1 and increments for managed lifecycle transitions and actual legacy metadata changes. Domain conflict/dependency errors are exported for coordinator mapping. Existing SDK DTO fields remain unchanged.

`RoleSourcesTx(ctx,tx,projectID)` was added narrowly to [TransactionalRulesService](../../../backend/internal/modules/database/service/rules_service.go): shared graph lock, existing repository `ListAllTx`, policy expressions read through the same transaction, canonical parser `RoleCollections` over draft/live rules and policies, sorted unique paths. This reuses the authoritative engine; no duplicate rule SQL or evaluator was introduced.

## Migration and runtime fencing

[database_006_managed_collections](../../../backend/internal/modules/database/migrations/006_managed_collections.sql) is appended through the existing [migration registry](../../../backend/internal/modules/database/migrations/migrations.go). Original SQL migrations are preserved. Existing collection rows receive unmanaged/untombstoned defaults, preserving legacy metadata soft-delete semantics.

Managed tombstones remain separate from historical `is_deleted`. A literal ancestor predicate blocks descendants not yet provisioned. Runtime collection discovery hides managed tombstones; management's transaction getter still returns retained state. Deletion keeps documents, document history, rule history/definitions and index definitions. It does not infer deletion from local configuration omission.

The same database function guards all runtime metadata revival and every `db_documents` INSERT/UPDATE/DELETE through PostgreSQL triggers. Ordinary writers acquire the shared project graph advisory lock; control transactions acquire the matching exclusive lock before metadata/rule/head mutation. This fences current bulk, restore and future TTL writers without serializing every ordinary writer against one another. Trigger failures carry a fixed content-free marker, mapped to `COLLECTION_NOT_FOUND` by document/metadata service error normalization. Existing authorized project deletion's FK cascade is retained explicitly.

[DocumentService](../../../backend/internal/modules/database/service/document_service.go) guards create/get/update/patch/delete/getAny/restore/hardDelete/list/history/restoreVersion. [QueryService](../../../backend/internal/modules/database/service/query_service.go) guards query execution, including query/count/exists callers. The [SDK policy helper](../../../backend/internal/modules/database/sdk/handler/policy.go) guards before trusted-key bypass for document/create/list/manage operations. Narrow changes in [document handler](../../../backend/internal/modules/database/sdk/handler/sdk_document_handler.go), [batch handler](../../../backend/internal/modules/database/sdk/handler/sdk_batch_handler.go) and [collection helper](../../../backend/internal/modules/database/sdk/handler/sdk_collection_handler.go) fence **before** legacy `EnsureDefault`; blocked attempts cannot initialize auth-only rules.

[RoleSource.SetCollectionGuard](../../../backend/internal/modules/database/service/role_source.go) exposes the same Core guard for privileged role-document lookups. Lead must wire it in production DI; synthetic repositories without managed storage remain supported in existing unit fixtures.

## Verification performed

Baseline: main `ceae0d3` plus preserved pre-existing work and previously approved PROG-10/rules changes. Only assigned paths and expressly authorized SDK/rules helper extensions changed. Go auto toolchain `go1.25.0 darwin/arm64`; `GOFLAGS=-mod=readonly`, `GOPROXY=off`, `DATABASE_URL` unset, temporary build files directed to workspace `.run/p10/tmp`. No tool/dependency install, secret retrieval, Neon connection, provider request or shared API startup.

Reused lead-owned disposable PostgreSQL on `.run/p10/socket`, port 55510, local user postgres; dedicated database **prog13_collections**. Test DSN is accepted only for this named fixture through an absolute workspace Unix socket. Each test creates a unique schema, applies existing registered module migrations inside transactions, and drops only its own schema. No shared environment fallback. Cluster remains running at lead request for its other tests.

| Verification | Actual result |
|---|---|
| `go -C backend test -count=1 -run 'TestPROG13Managed' -v ./internal/modules/database/service` with explicit `PROG13_COLLECTIONS_TEST_DSN` | PASS: initial five real-PG tests, zero skips. |
| `go -C backend test -race -count=1 -run 'TestPROG13Managed\|TestPROG13Legacy' ./internal/modules/database/service` with fixture | PASS: six tests, zero skips, after pre-initialization side-effect fix. |
| `go -C backend test -race -count=1 ./internal/modules/database/service ./internal/modules/database/handler ./internal/authz` with fixture | PASS: all three packages, including existing unit/regression tests and six collection fixtures. |
| `go -C backend test -race -count=1 -run TestProg13 ./internal/modules/database/repository` with explicit `PROG13_RULES_TEST_DSN` | PASS: lead's existing two rule migration/draft/CAS/history fixtures remain compatible after migration registry extension. This author rerunning them is regression evidence, not independent review. |
| `go -C backend vet ./internal/modules/database/...` | PASS, exit 0. |
| `git diff --check -- backend/internal/modules/database` | PASS, exit 0. |

[Test source](../../../backend/internal/modules/database/service/prog13_collections_test.go) proves:

1. Atomic new metadata + deny-live initialization; repeat matching definition does not create new rule revisions; pre-existing rule conflict/caller rollback leaves no metadata/rule/history residue.
2. Delete preserves two seeded documents and two history rows; literal-prefix sibling and separate project remain accessible to guard; SQL insert/update/delete fences, implicit and explicit runtime revival denial; stale restore conflicts; restore resets rules to deny and preserves independently tombstoned child group.
3. Rule-draft and policy-only role-source dependencies prevent collection deletion within the same graph transaction.
4. Twenty-six real Fiber SDK-handler requests across ordinary/trusted identities reject get/list/create/replace/patch/delete/restore/query/count/both exists modes/bulk; batch records failure with zero successful mutations. Test identity locals are injected using actual middleware types; this is handler/guard proof, not real login or API-key middleware qualification.
5. Actual concurrent SQL writer waits behind uncommitted control deletion and rejects after the tombstone commits; it cannot use a pre-lock snapshot to bypass the final write fence.
6. Three additional trusted create/bulk/batch HTTP requests against a legacy tombstone with no rule row leave zero documents **and zero rules**, proving guard ordering prevents auth-only side effects.

## Remaining integration and acceptance

- Lead owns realtime integration: every subscription and per-event cached/trusted branch must call the shared guard before returning cached allow. Wiring only the existing rule evaluation callback is insufficient because the hub caches decisions. Realtime acceptance is not claimed here.
- Lead must wire `dbSvcs.Roles.SetCollectionGuard(managed.Guard)` in actual DI. The local fixture explicitly wires it; production wiring was outside this author's main.go ownership.
- Dashboard management state UI, managementcore adapter paths/UUID resolution, project revision/approval/audit integration and post-commit events remain separate. Runtime metadata list hides tombstones; the dashboard needs an authorized management state view to expose restoration and retained-state details.
- Legacy collection create/display-name updates and implicit metadata creation do not yet call a coordinator project mutation hook. A correct adapter/revision strategy must account for this drift; adding an outer exclusive transaction around legacy `EnsureDefault` would create nested transaction lock hazards and was deliberately not introduced. This is an explicit open integration requirement, not passed concurrency acceptance.
- TTL schedulers must check the same collection state before work; the SQL write fence already blocks document deletion under managed tombstones, but no TTL lifecycle implementation or cancellation state is claimed.
- Runtime reads authorize against their request-time guard snapshot; this slice does not promise cancellation of a read already authorized before a concurrent deletion committed. New requests and final writes are fenced; realtime invalidation has its separate pending acceptance.
- Independent security/integration review, whole HTTP authentication chains, released SDKs, same-candidate Development/Staging and owner release gates remain open. No Production deploy, publication, push or completion status change occurred.

SDK impact for this foundation: backend additive managed lifecycle/security behavior; JS SDK and Flutter SDK **No change required for existing runtime method signatures**, while future official management methods still require the separately planned minor additions. JS/Flutter skills unchanged in this source slice and must synchronize to the actual published management package contracts later. No package version changed.

## Independent review corrections — H1/H2, 11 December 2026

Independent security reviewer reproduced two blockers after the initial passing local tests: **H1**, an explicitly pinned REPEATABLE READ snapshot could insert into a collection after managed deletion because advisory locking alone did not refresh its MVCC snapshot; **H2**, deletion between the SDK preflight and `EnsureDefault` could still leave an auth-only rule on a legacy collection. Earlier passes above retain their measured scope; they did not prove these interleavings safe.

Corrections (unreleased migration 006 updated under lead authorization):

- Added durable `db_collection_project_fences`, seeded for existing projects, initialized on new project insertion, and bumped in managed provision/delete/restore transactions. Runtime graph-shared acquisition is followed by `FOR SHARE` on the durable fence tuple; a snapshot older than a committed managed mutation receives PostgreSQL `40001` instead of trusting old tombstone visibility. This also covers metadata first created after the writer pinned its snapshot. Ordinary writers can share fence locks.
- SQL UPDATE guards check both OLD and NEW collection/project identities; moving a retained document to an active collection cannot evade the tombstone fence.
- Exported `repository.GuardCollectionTx` is invoked by `RulesService.EnsureDefault` **inside the same exclusive project graph transaction**, before reading/saving/deploying rules. Handler preflight remains useful but is not the authoritative race barrier. This reuses one Core state guard rather than copying tombstone SQL into the rule engine.

Author verification after correction: reviewer's exact three overlay probes (`-overlay ../.run/prog13-independent-review/overlay.json -run '^TestReview13'`) all PASS; H1 now reports `40001`, H2 leaves zero rules/documents, live role-source replacement test remains safe. Author reproduction is not independent approval; reviewer was asked to reverify separately.

Persistent regressions added to the existing test source: pinned READ COMMITTED / REPEATABLE READ / SERIALIZABLE snapshots, each with collection metadata created before or after snapshot (six cases); exact SDK preflight→delete→initializer interleaving with zero rule/document side effects; and direct SQL relocation from an OLD tombstoned collection. `go -C backend test -race -count=1 -run TestPROG13 -v ./internal/modules/database/service` with the same dedicated fixture PASS: **nine top-level tests, six nested isolation cases, zero skips**. Thirty actual Fiber SDK-handler requests now run across the full persistent suite. These corrections introduce no new release/publication authority or SDK method changes.
