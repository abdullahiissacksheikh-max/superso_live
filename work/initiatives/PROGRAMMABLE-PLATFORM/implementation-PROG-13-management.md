# PROG-13 management collection adapter slice

Date: 2026-12-11. Author: SDK/DX specialist. Independent review pending. Only new `backend/internal/managementcore/collections.go` and `collections_test.go` owned; existing adapter/read/configuration dispatch and main integration belong to coordinator. PROG-13 remains in-progress with integration/runtime/review gates open.

## Contract and reuse

`NewCollectionAdapter(existing CollectionService, existing CollectionRepository, CollectionCursor)` asserts existing managed-service/repository ports and requires the shared coordinator cursor. Coordinator adds `Adapter.Collections` and injects `management.Service`, whose exported resource-cursor methods reuse its existing project/kind-bound HMAC key. No alternate key store, unsigned offset token, rule engine or collection write SQL is introduced.

Root integration helpers:

- `applyCollection(ctx,tx,project,Command) (Step,error)`
- `readCollection(ctx,tx,project,route,url.Values) (any,etag,error)`
- `validateCollection(ctx,tx,project,json.RawMessage) (Validation,error)`
- `collectionImpact(ctx,tx,project,Command) (map[string]any,error)`

Create, soft-delete and restore call existing ManagedCollectionService transaction methods only. The coordinator remains responsible for grant/scopes, approval/digest binding, project-head CAS, audit and atomic commit; helper writes require its authenticated project-bound actor context. Create asserts absent metadata and passes zero expected version, preserving hidden-rule conflict protection and atomic deny-live initialization. Deletion accepts only `mode:soft_delete` plus exact display-name confirmation and resource revision; service protects draft/live/policy role sources, descendants, TTL fencing and retained data. Restore requires body tombstone_revision equal to expected revision and delegates atomic deny-live restoration to Core. No rename, purge or omission deletion is introduced.

Parent contract is now explicit: for `users/<doc>/notes`, optional parent_id identifies the same-project `users` collection metadata. It must agree with the ancestor collection path and be active. The authoritative service continues to receive Core's parent document path `users/<doc>`; provisioning does not require that application document already exists. Omitted parent_id preserves path-derived Core behavior. DTO parent_id is omitted for top-level or unavailable ancestor metadata, matching optional SDK types, never emitted as null.

Metadata reads return exact approved fields: id/path/name/optional parent_id/revision/state/rule_scope/index_ids/role_source_references. States are active, tombstoned and legacy deleted. Rule scope is the stable collection UUID; index IDs are project+path scoped. Role-source references identify canonical policy names and draft/live rule scopes using the existing expression parser's RoleCollections traversal, without evaluating or copying an authorization engine. Expressions/document data are not exposed.

List supports exact path (SDK exists convenience), parent_id, state, bounded limit 1–100 and authenticated cursor. Default discovery includes all metadata states so tombstones remain discoverable. Cursor kind binds collection namespace, filters, limit and project revision. Tampering, cross-project reuse, changed filters and revision drift reject rather than silently restart/overwrite. The token contains a signed bounded offset, not a user-selected raw offset. Reads hold the shared project graph lock for a consistent supported-mutation view. This initial implementation does bounded page-size work; no large-project performance claim or benchmark is made. Per-item dependency enumeration currently adds database work and remains a performance follow-up if measured scale requires it.

Validation strictly decodes CollectionSpec, reuses existing path validation and parent checks, then previews the actual Core ProvisionTx in a savepoint and rolls back every metadata/rule/audit write. Semantic failures return typed diagnostics with valid=false; success includes normalized spec/digest/project revision. Validation grants no mutation authority. Dependency preview includes affected descendant metadata, retained document count, role/index references, exact destructive confirmation name, no-data-deletion statement and restoration/TTL recovery limits. No document contents enter impact.

## Verification and current limits

Two focused actual PostgreSQL tests use the designated workspace `prog12_core` fixture and random cleaned-up schemas. They exercise the helper through an explicit test coordinator dispatcher (synthetic authorization), plus direct read/validation transactions. This demonstrates real Core SQL/services, not production routing/authentication. Tests cover deny-live create/restore, retained documents, tombstone guard, nested-parent compatibility, exact destructive impact, stale CAS, role-source deletion rejection and references, validation rollback, parent mismatch/foreign parent/path/unknown fields, exact-path existence filtering, cursor tamper/filter/project/drift rejection, page nonduplication, foreign get and missing actor rejection. An initial test fixture lacked the coordinator's required authorization callback and correctly returned MANAGEMENT_UNAVAILABLE; fixture corrected, no product fallback added.

Public dispatch, validation impact merge, complete collection/index snapshot export, declarative new-reference provisioning, dashboard convergence, real SDK-to-Core/owner grant E2E, staging, independent review and release remain open until coordinator integration evidence is recorded. Root owns those files. Test dispatcher does not claim the production router is wired. Existing Core capability flags must not advertise collection/declarative support until integrated and verified. No API startup, shared-stage migration, credentials, provider request, version/publish/deployment occurred.

SDK impact: this slice implements already-approved RC collection contracts (list/get/exists/validate/create/delete/restore), no additional SDK surface or version change. JS/Flutter impact remains prospective additive minor for the coordinated platform release, with runtime compatibility to be verified. Skills must document only released management contracts after backend/SDK acceptance; no skill edits here.

Final full managementcore suite: eight actual PostgreSQL tests PASS `-count=1 -race`2.402s, zero skips, including both new collection tests; no existing test removed. Owned file SHA-256:

- `backend/internal/managementcore/collections.go`: `322c3d5b80b8ab1819b9bd3b78cb672a49217c4cc415e11955ffbf73dca19909`
- `backend/internal/managementcore/collections_test.go`: `ae289db6f6f4ce937dfd32e0820446d9608576a876dac3acc8c761b0b2a9130f`

Source ownership released for coordinator integration and independent review; no whole-task passed/done claim.
