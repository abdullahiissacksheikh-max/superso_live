# Index adapter/read and recorder independent review

11 December 2026; reviewer `/root/consumer_review` (AI), independent of SDK-author adapter and root wiring/correction. Existing Stage B review pending → in-progress → corrected slice independently reviewed. **PASS for corrected internal index ports, public read/validation wiring and recorder no-op delta within the tested synthetic scope.** Physical write orchestration is unimplemented; PROG-14, full integration, live-stage and release gates remain open.

## Scope and ownership

Reviewed SDK-author managementcore/indexes.go/tests and [author evidence](implementation-PROG-14-management.md), root index_read dispatch/factory, new root binding correction and canonical job read, plus the small external mutation recorder delta. Original author two source hashes exactly matched its manifest (indexes.go968fc321…/indexes_test.go7b7f1732…). Reviewer changed no product source. Owned this report and ignored `.run/programmable-sdk-review/index-adapter/` Go overlays only. Separately owned legacy collection/service/repository/rules refactor is excluded from this review.

Qualified workspace Unix-socket `/prog12_core` and `/prog12_coordinator` PostgreSQL fixtures used isolated generated schemas; no environment/secret retrieval, shared data, API listener, provider/paid call or Production action. Preparation authority in physical port fixtures is deliberately synthetic; real opaque grant/owner approval for physical writes is not claimed. Existing native fence foundation has separate independent evidence and is not newly approved wholesale here.

## Finding and correction

**Medium internal phase correctness, corrected by root:** create ActivateTx trusted supplied staged ResourceID without binding it to the operation's durable job. Independent actual-PG reproduction staged/prepared indexA, substituted an existing same-project legacyB ID, and received nil error plus an activated step reporting unrelatedB. Root's service activated its real A job while result identity could misreport B. This was an internal port defect, not a current public HTTP write bypass: writes are not wired.

Root added canonical same-transaction IndexJobsTx and preactivation binding validation. It matches physical commands/steps bijectively to durable project+operation jobs; validates step ID/state/revision/resource, create normalized definition/name/path/TTL/fingerprint and stored project/ID, rebuild/delete action/route/source revision/generation, rejects swapped/omitted/duplicate mappings, and runs before any Service.ActivateTx. TTL-only updates retain existing route/resource/CAS binding without inventing a DDL job.

Original independent unrelatedB negative now passes. Root's permanent unrelated/same-operation swap/changed-definition/omitted-command cases independently pass, leave prepared jobs unchanged on rejection and allow the untouched valid operation to activate/retire. No further blocker found in this corrected port/read slice. Future coordinator persistence/digest/phase authority remains mandatory.

## Internal index port assessment

Strict definition decoding reuses native ManagedIndexService validation rather than implementing SQL/index policy in the SDK adapter. Project-qualified collection lookup and active collection guard precede normalization. Server fields/unknown nested fields/foreign collection/active-at-creation TTL reject; public orders normalize to Core lowercase. New TTL defaults paused/86400-second grace. Preview stages metadata under a savepoint and rolls it back on success and failure, even when the caller subsequently commits; no preparation DDL or persistent job is performed by preview/validate. Read/plan inspection does not create apply authority.

Existing actual-PG port lifecycle test reproduced all five physical types through Stage→Prepare→Activate→Retire, rebuild/stale CAS, delete retirement and TTL-only activation. Public generation/revision are strings; TTL-only phase bridges need no physical job. Independent destructive-scope probe confirms resources.delete is required for TTL creation, deletion and TTL changes at both staging and activation. Native lifecycle/authorization callback retains physical fencing responsibility; internal ActorFromContext checks are not a replacement for persisted real grant/owner approval.

Public views omit physical names/SQL/job definitions/lease secrets/raw storage messages, retain allowlisted safe error code and heartbeat, and keep nil arrays as arrays. Actual status queries existing catalog authority; a legacy catalog row never becomes physical_verified merely from status='ready'. Root read layer supports list/get/status/validate only. Pagination is authenticated project/filter/limit/project-revision bound, terminal cursor null and common project revision string. These tests do not establish exhaustive query performance, every document data/constraint race or physical failure recovery.

## Actual root HTTP read-only check

Independent ignored cmd/api overlay reused the reviewed real composite fixture: root registerManagement + S256 device grant + actual identity/router/Core, with no synthetic management authorizer. List/get/status of a legacy row return generation"0", physical_verified:false, legacy_definition, no SQL-name field, terminal null cursor and string project revision. Actual /indexes/validate succeeds and creates no jobs. An otherwise properly scoped real grant submits an index command plan and gets explicit422 CAPABILITY_UNSUPPORTED, still jobs0. This proves current read/validation wiring and write-orchestration absence through the actual route, not by helper association. No API listener or network server started.

## Recorder no-op addendum

Root RecordExternalMutationTx now captures canonical authoritative before/after configuration hashes. Existing baseline/drift and active-operation gates execute first. Equal hashes return without a new revision, mutation audit or new revision snapshot; first baseline0 snapshot/head creation remains intentional. Changed resource revisions/state still change the authoritative hash and produce ordinary audit/snapshot/history.

Independent actual-PG probes verify JSON object key reordering produces the same canonical no-op, module callback still executes, initial no-op leaves revision0/baseline1/audit0, genuine change increments once, subsequent no-op preserves counts, drift rejects before callback and busy rejects before callback. An already owner-confirmed plan remains applicable at original base0 after an idempotent ensure. Existing atomic mutation fixture still rolls failed callbacks/history back. Caller owns transaction rollback on error; recorder does not grant caller authority or infer authorization from no-op status.

No recorder defect found. This addendum does not certify the separately changing legacy collection transaction refactor or future physical-index snapshot/export integration.

## Independently executed verification

| Check | Actual result |
|---|---|
| Original unrelated staged create negative | FAIL before correction, reproduced nil-error unrelatedB result; expected independent finding, not retained as a passing check |
| Corrected focused index/read/binding/error suite +2 independent probes | PASS17 test/subtest results under race; actual PostgreSQL for lifecycle/boundary tests plus existing pure safe-error test; no skip |
| Independent resources.delete Stage/Activate probe | PASS for TTL create, delete and TTL change; no apply authority from plan-only context |
| Existing physical/schema/read fixtures reproduced | Five types, rebuild/delete/TTL-only, preview-only rollback including partial failure, no persistent validation jobs, server-field/foreign project rejection, safe wire fields/cursor/string generations |
| Independent actual root HTTP read-only fixture | PASS under race1.720s, real opaque grant; read/validate succeed, physical plan explicitly unsupported, jobs0 |
| Recorder targeted existing atomic +2 independent probes | PASS3/3 actual PostgreSQL under race1.655s |
| Recorder full package with overlay | PASS9 tests under race:7 actual PostgreSQL tests including independent probes +2 pure tests, no skips |

Commands used explicit owner-qualified fixture DSNs and absolute workspace overlay paths. Index run: `go test -race -overlay=<absolute index overlay> ./internal/managementcore -run 'TestPGIndexAdapter|TestPGIndexRead|TestPGIndexActivation|TestIndexPublicError|TestIndependentCreateActivation|TestIndependentIndexDestructive' -count=1 -v`. Recorder run: `go test -race -overlay=<absolute recorder overlay> ./internal/management -count=1 -v`. HTTP run: `go test -race -overlay=<absolute HTTP overlay> ./cmd/api -run TestIndependentIndexReadOnlyActualManagementHTTP -count=1 -v`. No unstable legacy collection probes authored or modified.

## Mandatory open work and impact

Generic durable write orchestration remains absent: persist staging exactly once; prepare outside transaction; recheck real grant/approval/worker lease; activate transactionally; retire/cleanup; refresh final step revision/snapshot after retirement; restart/cancel/expiry/revocation/residual recovery. Preparation authorizer and durable phase/command binding must be qualified through actual root coordinator/HTTP and SDK apps. Empty-job bridges are suitable for known TTL-only operations, not proof unknown operations succeeded. Stage retry must consume persisted steps rather than enqueue duplicates.

Root additionally identified unbounded background cleanup/lock reset/failure-record operations in the physical foundation as hardening required before generic worker integration; that work is separate and not passed here. Existing physical_indexes/declarative indexes capability flags remain false. Snapshot/export/declarative planning and exact new-index references, full Core+SDK+dashboard integration, five-index full acceptance, legacy adoption, Development→same-candidate Staging, owner release and separately scoped publication/deployment/post-release gates remain open.

Backend additive implementation of already approved RC methods; JS/Flutter independently remain prospective minor management releases, no extra SDK API/version/publication in this review. Recorder-only delta requires no SDK contract change independently. Both skills require targeted exact released-contract synchronization/archive review before release closure. No source/skill/package change by reviewer and no whole-task completion inferred.

## Exact reviewed source hashes

SHA-256 after correction; shared root dispatch/factory files may contain unrelated additions not certified beyond the stated slice. Source manifest retained in `.run/programmable-sdk-review/index-adapter/source-manifest.json`.

| Path | SHA-256 |
|---|---|
| `backend/internal/managementcore/indexes.go` | `1d2361bd4593e52a3350738452b7b1a6e9fbdbe2d1b30d8a50ac3257c473e7c7` |
| `backend/internal/managementcore/indexes_test.go` | `7b7f1732a3ab0379d9f6e4f91c8234c308cfe28939c1c5c4c0ea9fa0126e6f74` |
| `backend/internal/managementcore/index_binding.go` | `b341c794a1d49b2f47748791cd58d16676705e3d608984d401bddeda6ad2815e` |
| `backend/internal/managementcore/index_binding_test.go` | `12c71226bccbf0489dae5b47b335396e4c25c3a54d22f4282f8fc86b69a28326` |
| `backend/internal/modules/database/repository/index_job_read.go` | `c097eb7b4c4475a8508d738a07ceb2137d77a79a96b1aa6e0a43a3ea4f460e52` |
| `backend/internal/managementcore/index_read.go` | `8a2fce8972d088f3186df3a0512f6e237f764fe5f045c80c0a67398fe163e80c` |
| `backend/internal/managementcore/index_read_test.go` | `4d04719da92ad41af6d4da4ebdc1e0be095128dae26cee6707ac9931b9db6a24` |
| `backend/internal/managementcore/adapter.go` | `2d556c2fcf9a5900aed27cafbd3e2aa95960f9351a1ff2f785712877277e8177` |
| `backend/internal/managementcore/read.go` | `2009fe6480625fbaa3c6043878289051069362555c26ce09f19d4a2b704672b3` |
| `backend/cmd/api/management.go` | `aa6e76dc2066c5a73dcb3385b159d3cb0cd06d10c4c3ca222706fdff161d8dcc` |
| `backend/internal/management/project.go` | `6f6f5c6958a6f23a925391458853a26aeb7027fdafb948fba8a254ce94808d10` |
| `backend/internal/management/external_mutation_test.go` | `3f43537673e86bb0d247dd863dda9cc4fdc3d59506f23f237bd4bb317a8aa76b` |
| `backend/internal/management/management_test.go` | `1d6c9b1096324e3b8eef0a13be5e6e160572abc4a1bde084ecd7a897f49fbf5f` |

## Independent addendum — session cleanup and index resource ETag (2026-12-11)

Root-authored delta review: **PASS within the five-file scope below**, with no blocking finding. Every lifecycle session unlock/reset call now uses the shared helper with a fresh background-derived two-second timeout. Cleanup errors invoke `sql.Conn.Raw` returning `driver.ErrBadConn`, so the underlying session cannot be pooled with retained session locks/settings. Deferred reset runs before deferred unlock/Close; discarding at reset also makes subsequent use fail closed. The installed `database/sql.Conn.Raw` contract was checked. Prepare failure-state marking and retirement failure marking use independent bounded contexts and `ExecContext`; original job/graph fences and lifecycle state checks remain intact. Abort's ordinary transactional marking continues to use its caller context, rather than constituting a new detached recovery operation.

Resource index GET now returns the string revision as ETag, matching mutation `If-Match`; status GET retains its separate content digest. Safe DTO and existing unverified legacy-index behavior remain unchanged. This is a review of root's cleanup/read delta, not independent approval of the underlying adapter initially authored by this reviewer.

Independent `-race -count=1` verification, application `DATABASE_URL` unset, no API startup, dedicated workspace PostgreSQL with isolated schemas:

- Repository fake-driver scenarios: healthy session reused; unlock failure, reset failure and two-second deadline discard the session; plus actual PostgreSQL lease heartbeat/loss/storage-failure checks. PASS 3.371s.
- Actual PostgreSQL management index resource/status read, no-side-effect validation, adapter physical lifecycle/TTL and schema/pagination boundary regressions. PASS 1.811s.
- Actual PostgreSQL all five physical index types, unique failure cleanup, rebuild retaining old generation, deletion retirement, and revoked preparation cleanup/residual recovery regressions. PASS 1.678s.

No failures or skipped selected tests. The fake-driver deadline is a deterministic transport test; actual PostgreSQL success/failure lifecycle regressions are separate evidence. No claim of driver-independent hard cancellation for drivers that ignore contexts, live API/Staging or production cleanup proof is made.

Five-file source manifest `.run/index-cleanup-review/source-manifest.json` was unchanged after verification; manifest SHA-256 `89e378fafc9a1684cf22a52acf0325c33bd81d3fa00998022feff3fa1026162c`.

| Root-owned reviewed file | SHA-256 |
| --- | --- |
| `backend/internal/modules/database/repository/index_cleanup.go` | `a6e55346def92166cefdb8298feacc97e53d7507a8de0a531c36d81f385c9ec5` |
| `backend/internal/modules/database/repository/index_cleanup_test.go` | `777e6bf68d952526ff5f25577f9317fbc8177d58b2dc1eeca6b4a281cd9e2a1a` |
| `backend/internal/modules/database/repository/index_lifecycle.go` | `ce6f16204420222f9e19e30aaa91b1383e532f7710c9bf3f6a9c1ebbbb10626e` |
| `backend/internal/managementcore/index_read.go` | `f82750a3a3a45a2e4d5a6b71617d5034cf84800d92104241a1820e462830c293` |
| `backend/internal/managementcore/index_read_test.go` | `c939865cda93d7cda8e24e2009f89a91dcfdaa5e9a2c55ce6dc7d7bdadf56380` |

No product edits, blocked authorization timing scenario, credential retrieval, shared-stage/provider/network operation, SDK/skill version change, publication or deployment occurred. Earlier open authorization/preflight and full mission/release gates remain open. Review ownership released for the stable checkpoint; no follow-up implementation started.

## Independent recovery review — continuation 002 (2026-12-11)

Documentation-only recovery review: **PASS**, no blocking discrepancy in the captured checkpoint. All 208 current-manifest paths exist and match their recorded SHA-256 values. Its canonical sorted compact-JSON aggregate recomputes to `2c96f504e0f6900e297c4277c5be8151b8b45cb942c01e1d64ab648b020f5c7c`. Core and nested JavaScript Git HEADs match the manifest. The archived continuation-001 inventory remains present with 186 entries and a valid aggregate `4521bcc5cc2c0456a03c606115ae690425bf821d59a44e1189cae07500ab60d6`; its file SHA-256 is `fac125509c341dbc1bdf49a4b377191a033904ec5654376a3360bc980764a1c0`. Twenty archived entries differ from the present source, as expected for a historical inventory, rather than a current release manifest. This review verifies the preserved archive and its internal integrity, not an independently retained pre-archive byte copy.

Current checkpoint index, initiative STATUS, PROJECT_STATUS, ACTIVE_WORK, HANDOVER, task registry and individual PROG-10…24 records consistently retain PROG-10…20 **in-progress** and PROG-21…24 **pending**; none promotes targeted reviews into complete Stage B acceptance. Current pointers explicitly supersede chronological historical ownership/wiring statements. Exact next action is to reconcile live ownership, implement durable physical phase orchestration from the prepared constraints, then integrate indexes/configuration and independent tests. Public index writes remain deliberately unavailable. Provider Direct-only recovery, unavailable authorization/preflight timing qualification, actual Development/Staging, financial/security/full external SDK/agent/browser acceptance and release gates remain open with limitations consistent with the scoped review reports. Conditional owner release authority is recorded without falsely treating an unqualified candidate as approved/released.

Read-only documentation checker: 389 documents, 2,349 relative links, 130 registry tasks; no errors or warnings. No product tests, source edits, secret/provider/remote calls or authorization-timing probes were performed. Only this existing review document was extended. Source ownership remains released/frozen; any subsequent dashboard source edits require a later manifest rather than retroactively changing continuation 002's captured claim.

## Independent prepared Core wrapper and coordinator integration review — continuation 004

2026-12-11. Reviewer: phase_review (AI), distinct from SDK author of preparation.go/preparation_test.go/indexes.go and root author of prepared_coordinator_test.go. **PASS within these four frozen files and the ordinary staging/activation/retirement invariants measured below.** No blocking finding. Existing factory/main remains unwired; this is not public physical enablement, complete physical/security acceptance or whole-task/release approval. Root's new declarative configuration/index export work is excluded.

Reviewed the wrapper, planned-collection resolver/index stage changes, seven native-port tests, combined real-coordinator test and reused index-binding helper. Planned collections use the authoritative collection Apply under a savepoint and roll back metadata/rules/history/fences before durable job staging. The planned map remains internal to staging; ordinary normalization still rejects absent collections. Activation applies metadata through existing Core ports and then validates durable project/operation/resource/definition binding before native activation in the same transaction. Finalize requires all jobs completed, reuses binding validation, checks ready+physically verified or deleted state and refreshes the final revision. Failed activation rolls metadata back and retains cancelled definition reservation for explicit reuse. Nested parent-document paths retain their existing representation.

Independent backend command: DATABASE_URL unset, GOPROXY=off, GOFLAGS=-mod=readonly, MGMT_CORE_TEST_DSN selecting the existing workspace Unix socket `.run/p10/socket`, port55510, synthetic postgres user and prog12_core; `go test -race -count=1 -v ./internal/managementcore -run '^TestPGPrepared'`. **8 top-level tests passed, zero failures/skips, package2.070s.** Seven port tests cover no early collection/rules/fence effects, durable job presence, metadata+deny initialization on activation, finalization refusal before retirement, final delete revision advancement, activation rollback, strict absent-collection normalization/collision refusal, preview without persisted effects, explicit cancelled-definition reuse and nested planned-collection binding.

The eighth test composes the actual coordinator with Core and PostgreSQL DDL: create verifies a valid/ready pg_index artifact and ready/verified generation1; rebuild reaches generation2 and removes old-generation relations before terminal success; delete leaves no matching artifacts, no incomplete jobs and reports the authoritative final revision. Every operation is succeeded/retired with empty residuals; collection live rules retain deny initialization. This test uses synthetic delegation and is not a real grant/account/HTTP/stage journey. It exercises single-field DDL; all-five-type/TTL and other wider tests retain their separately dated evidence and are not newly claimed here. Comprehensive crash, cancellation and long-operation acceptance remains open.

Four SHA256 hashes matched before and after execution:

- preparation.go: `e1f34b59f390278edb1c2c5f810296c52746bd7691347dfd4970d9e500836b3e`
- preparation_test.go: `04709c82a82a8ded15693e5a2ac15eeb131d3d469e6f1a278509a3f61b963ad4`
- indexes.go: `7ee075fab6b39fce2b329ec2a57d1cb311e0ceab5d5e37d442ea044c7078f0c1`
- prepared_coordinator_test.go: `abf6be793bb957323709e127613ea1ea9afad9e9e2f61b80605a2488a465b93d`

No product source edits, restricted authorization/preflight timing verification, secrets, shared stages, providers, external worktrees, publication or deployment. Review ownership released for root integration; later source changes require their own review evidence.

## Independent declarative index and worker selection review — continuation 004

2026-12-11. Reviewer: phase_review (AI), distinct from root author. **PASS for the scoped frozen deltas below; no blocking finding.** Reviewed new configuration_indexes.go/tests, shared configuration.go index export/planning/deletion plumbing and legacy_collections_test.go fixture adaptation. Definitions normalize through existing Core validation; collection refs resolve under the existing rolled-back collection preview. Existing matching fingerprints converge; incompatible definitions conflict; omitted declarations never delete. Only explicit deletion commands carry resource CAS. Pull includes managed ready indexes as desired and retains legacy/pending/cancelled/deleted inventory as observed. Catalog checks expose only readiness booleans, never physical SQL names. TTL creation remains paused and a later state change produces its own scoped command. Fixtures now record direct synthetic index setup through the established external-mutation snapshot boundary, preserving purge assertions.

Independent actual workspace prog12_core PostgreSQL command, DATABASE_URL unset, GOPROXY=off, GOFLAGS=-mod=readonly, same MGMT_CORE_TEST_DSN as above: `go test -race -count=1 -v ./internal/managementcore -run '^TestPGDeclarative'`. **6 tests passed**, zero failures/skips, package2.322s: three existing declarative/ref/drift cases and three new index cases. New cases run real five-type physical creation through coordinator/Core; check export/replan/no-op, omission safety, separate TTL activation and active-TTL pull convergence, observed-only legacy inventory, definition conflict, and immutable deletion snapshots at revisions2/deleting and3/deleted. The new five-type check asserts stored ready/physical_verified; actual pg_index artifact verification is separately covered by the prior independently executed combined test and native lifecycle evidence. Adapted fixture `TestPGLegacyCollectionRepositoryDefaultsAndPurgeDependencies` independently passed race1.739s. No full suite rerun is claimed here.

Also reviewed background_workers.go/tests and only worker-policy integration in main.go. Parser defaults all workers enabled, permits exact selection/none only for development/staging/test, rejects malformed/duplicate selections and production/unknown-environment overrides with fixed errors. Main parses before database startup; start guards cover all five listed workers and disabled management/infrastructure goroutines close their completion channels. Shutdown calls media Stop/EndAllForShutdown only when its sweeper was enabled, preserving normal default behavior. This selects background startup; request handlers, existing persisted jobs, provider egress and actual server lifecycle remain separate controls/qualification. `go test -race -count=1 -v ./cmd/api -run '^TestWorkerPolicy'` independently passed **3 tests**, zero failures/skips, package2.566s. No server was started and runtime shutdown behavior was source-inspected only; unrelated main integration is not newly approved.

SHA256 stable before/after checks:

- configuration_indexes.go: `269b089988c46fabcc6caaa3441c3b59b6a72d66f107fbb511917c3f645ffdfd`
- configuration_indexes_test.go: `3e67d6f1749fac51846c26e3e45ae5c7ca7dacb75943fd3bb15d541a936e5dda`
- configuration.go: `ae9c5106bce77877f68e5502549b926311adf351ee32c2a744d47096c0960f3e`
- legacy_collections_test.go: `37e138995a902aa4c0671f496a4a249f08adab96f0a9e0cc61d63f0d0a303a50`
- background_workers.go: `fc43a5c99ff58ca66f1f676fb6e849c9fcb03b3c7ca01c8f14401a6834dc75f5`
- background_workers_test.go: `6e254973817c92f9b75883cdece3001d8b8d4825581c167c9edf07d1a79971fb`
- main.go (worker-policy integration only): `945a3c4ba84740dc39bf31926a555d97f282714475e1cc574f9f27586de36b5f`

No product edits or legacy-index agent source touched. Factory/main physical enablement, full worker runtime/lease/cancel/crash/security acceptance, restricted timing qualification, shared-stage and release gates remain open. No secrets, provider/remote/shared-stage/publication/deployment access. Review ownership released for integration; subsequent deltas require separate evidence.

## Independent legacy index mutation review — continuation 005

2026-12-11. Reviewer: phase_review (AI), distinct from legacy-index author. **PASS for the six-file released delta below, no blocking finding.** Source-only inspection plus independent scoped actual-PG/mock-transport race checks. Shared coordinator recorder installation, project-head/snapshot/audit integration and main wiring remain root-owned and outside this result.

Public legacy Create/UpdateStatus/Rename/Delete hold the established project graph transaction and authoritative resource-row/revision fences. Recorder callback receives the same transaction as domain SQL; recorder failure rolls domain/audit writes back together. Matching rename/status+error returns before recording and preserves revision/timestamp. Query counters remain outside configuration recording; native lifecycle Tx ports intentionally bypass legacy recording. Managed status/delete fail with typed409 before recording, preserving physical artifacts. Managed metadata rename requires ready/verified state and no unfinished/recovery job, changes only name/revision/timestamp, and leaves the physical fingerprint binding valid because the compiler fingerprint excludes display name. Repository supplies fixed action/target while preserving incoming actor honestly; five handlers require nonzero UUID admin context and do not trust body actor fields. Handler conflict/error mapping retains safe coded errors without wrapped private diagnostics.

Independent `go test -race -count=1` commands used DATABASE_URL unset, GOPROXY=off, GOFLAGS=-mod=readonly and only existing designated workspace Unix-socket fixtures:

- Repository/handler `-run 'TestLegacyIndex|TestPROG10IndexStatusRejectsKnownForeignUUID'`, explicit PROG13_COLLECTIONS_TEST_DSN=prog13_collections and PROG10_TEST_DATABASE_URL=prog10_security: PASS repository1.511s/handler1.538s. Three new PG tests cover callback rollback for all four mutations, no-op/counter exclusion, actor/action/target, foreign UUID rejection and managed lifecycle/rename guards; existing tenant-status test remains passing. Mock HTTP matrix covers5 mutation routes ×8 actor/error cases. No real account/listener used.
- Service `-run '^TestPROG14AllFivePhysicalTypesAndNoFakeReady$|^TestPROG14RebuildPreservesOldGoodAndDeleteRetiresAfterActivation$'`, explicit PROG14_INDEXES_TEST_DSN=prog14_indexes: PASS1.489s, checking compatibility with actual native five-type DDL and rebuild/delete retirement. No restricted timing/concurrency assignment was executed. No selected test skipped or failed.

All six hashes match author handoff before/after:

- repository/index_repository.go: `732aeb8afa6f9d8e064d5e3771b8d0524b91b3f54a58588a0f195e8ff2e53ea3`
- repository/legacy_index_mutation.go: `6bd90301f7d0c1e058feda45a255c038e6606de58f22e2d27f7d30449ef64362`
- repository/legacy_index_mutation_test.go: `1b88541b233d08abd478ef4adcdf9220a7f8b2a4308416bf663a7eba07e7dfbb`
- service/index_service.go: `bb5c73a9358c90c119216b0fa7aa0ae186ac0a064eaf007985444784c1832f4e`
- handler/index_handler.go: `2e4f68de13fdd1eaebf2650e162fdde4d74fd9c4d1431847625721f40da8c58b`
- handler/legacy_index_mutation_test.go: `022de8d6dc77687cdc2a816eeb234a67dc6aa79ef1133e894bcbe47341b3cff2`

No source edits, credentials, shared-stage/provider/remote/worktree access, API startup, release or deployment. Synthetic ready-managed catalog in the new repository test is metadata guard evidence only; physical lifecycle evidence is the separate service run above. No full task or live compatibility claim. Review ownership released for root recorder wiring and its distinct integration test.
