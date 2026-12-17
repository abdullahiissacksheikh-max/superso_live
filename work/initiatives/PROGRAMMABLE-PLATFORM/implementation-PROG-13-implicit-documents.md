# PROG-13 native implicit document / metadata transaction

Date: 2026-12-11. Author: SDK/DX specialist; independent review pending. Continuation of [explicit legacy collection integration](implementation-PROG-13-legacy-collections.md). Root authorized document_service.go/document_repository.go, then the tiny authoritative Rules around-helper, TransactionalDocumentService interface and database-service DI bridge. No main/handler/coordinator edits by this author. Full PROG-13 remains in-progress.

## Implemented native path

`repository.TransactionalDocumentCreateRepository.CreateTx` shares the exact existing insert and typed uniqueness/error mapper with standalone Create. There is one SQL insert implementation. The concrete PostgreSQL service uses one caller-owned collection transaction for metadata/default changes and document insert; a failed metadata recorder, initializer, uniqueness check or commit returns no document and rolls them back together. The prior best-effort postcommit metadata Upsert is removed from that native path.

`SetCollectionInitializer(service.CollectionInitializer)` is an internal factory port, wired by NewDatabaseServices to `TransactionalRulesService.EnsureDefaultAroundTx`. Its callback receives an `around(apply)` function only when the existing authoritative default initializer actually needs to write. Existing public EnsureDefault and EnsureDefaultTx retain their prior behavior; one shared selector preserves auth-only runtime defaults, deployed project-default inheritance, protected role-source initialization and managed deny-live rules. No evaluator, rule-selection SQL copy, credential mechanism or application authorization helper was added.

For missing/legacy-deleted metadata, one outer recorder wraps UpsertTx, native default initialization and CreateTx. Nested collection parent document paths are derived consistently. For active existing metadata, actual default initialization plus the insert uses the recorder only when needed; otherwise the document insert proceeds without the infrastructure busy/head gate. Existing display names/parent metadata are preserved instead of the former accidental rename/parent clearing on every document. An existing-collection no-op initializer permits ordinary data writes during a queued/active infrastructure operation. Genuine new metadata/default changes are fenced by PROJECT_BUSY. Managed tombstone/ancestor checks are repeated inside the transaction.

The native path fails closed on mixed/missing transaction ports; new implicit metadata also requires the installed initializer. Nontransactional in-memory test implementations retain the pre-existing fallback, deliberately excluded from PostgreSQL atomicity claims. No production factory selects that fallback. The internal setter is configured at startup, not exposed through an application SDK or endpoint.

Document IDs, sentinels, ownership, settings/size checks, existing eventually-consistent quota behavior, typed document/managed-unique conflicts and TTL guard triggers remain unchanged. Existing audit/usage/history/realtime side effects still occur after successful commit with their prior asynchronous semantics. This is not a new crash-durable event guarantee for ordinary creates. Tests wait for these hooks rather than treating fixture shutdown warnings as acceptance evidence. Every native create currently takes a brief exclusive project graph transaction; correctness is tested, not throughput/scalability. Stage/load acceptance remains required.

## Verified functional cases

Five focused actual PostgreSQL tests pass race1.981s using the qualified prog12_core fixture, random cleaned-up schemas and actual DI/default engine:

- Recorder storage failure after native insert rolls back document, collection, default rules and management audit/history. Success subsequently produces one infrastructure revision, preserves the auth-only runtime initializer and delivers the ownership-aware create callback. No create event is emitted for the rolled-back attempt.
- Active infrastructure operation denies a genuine first metadata resource with documents0/metadata0. An already active nested collection under a deployed project default remains writable during that operation and preserves custom display name/parent path without advancing configuration revision.
- Existing metadata that genuinely needs default initialization is fenced while busy; after initialization, the same authoritative initializer becomes a no-op and allows ordinary data writes during a later busy operation.
- Duplicate document-ID failure preserves its original document and rolls back otherwise new metadata/default rules, retaining the existing DOCUMENT_EXISTS contract.
- An implicit metadata transaction invalidates an earlier infrastructure plan for an unrelated collection. The stale claim aborts safely with VERSION_CONFLICT or PostgreSQL40001 under Serializable isolation; head/revision/active-operation invariants are checked. This tests metadata CAS ordering, **not** the separately unverified already-authorized-request/changed-rule timing scenario.

Postcommit audit/history/usage counts are awaited and verified; create event callback retains owner, collection and document identity. These are native service/SQL and controlled notifier proofs, not a real browser/SDK/Hub delivery journey.

The first run exposed a fixture multi-statement pgx setup error and an overly narrow expectation that safe PostgreSQL serialization rollback must already be a typed coordinator fault. Setup was split; the test now asserts genuine abort/state invariants. Root separately added safe HTTP serialization/busy classification; this report does not independently certify that boundary. No failed data claim is relabelled as success.

## Earlier preflight and remaining gates

SDK handlers still call EnsureDefault before create-rule evaluation and currently ignore its error. This earlier initialization may precede the document transaction; the native change does not remove it, duplicate authorization or silently break first-write authentication. Already-started request authorization timing and combining that handler authorization/init sequence under a correct same-engine transaction remain **open and unverified**. No replacement security scenario was run on behalf of the stopped reviewer request, and no claim that the timing issue is fixed is made.

The previous explicit-slice busy first-document probe failed with documents1/metadata0. The equivalent new native functional case now proves documents0/metadata0 with an error. That closes the native document/metadata transaction gap at this scope; it does not close earlier handler/preflight timing, full HTTP ownership/session behavior or whole platform acceptance.

Independent source review, actual owner/runtime API paths, SDK0.7 compatibility, complete management phase/index preparation integration, browser/agent E2E, performance/clock/load, same-candidate Development/Staging, owner release gates and production/post-release evidence remain open. No credentials, API startup, shared-stage migration, provider, publication or deployment action. Existing JS and Flutter public method/DTO surfaces independently need no change for this native fix; coordinated future management minor release/skill publication gates remain separate and no versions changed.

## Final author verification and released scope

Full `go test ./internal/managementcore ./internal/modules/database/... -count=1 -race -json` with every designated local fixture variable explicitly supplied:125 test/subtest pass events, zero test skips/failures. Six tested packages passed: Core3.828s, service7.151s, repository3.394s, SDK handler2.343s, indexengine2.254s, dashboard handler1.735s; remaining database packages compile with no tests. Existing synthetic and mutation/error-handler tests are retained. Scoped full database/Core vet passes. No actual browser/application/provider execution is implied.

Raw result `.run/programmable-core-review/implicit-documents-final.jsonl`, SHA-256 `f7fc28fbf25b65026309693edc6ddeb1b948d276d0f299af83b50792a753a7ae`. Six-file native source/test manifest `.run/programmable-implicit-documents/source-manifest.json`, aggregate SHA-256 `a49bba5247121fa4810b965785d070306c9d2abfa4a794230ac2dc5bc3dd7093`. All six hashes stayed unchanged during final checks. This includes the separately authorized tiny Around/interface/DI edits, not main/handler/coordinator changes. Files released for independent review and lead composite verification; no passed/done task claim.
