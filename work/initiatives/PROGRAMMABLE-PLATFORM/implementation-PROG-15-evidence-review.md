# PROG-15 persisted would-deny evidence independent review

11 December 2026; reviewer `/root/consumer_review` (AI), distinct from author. Existing PROG-15 review pending → in-progress → corrected evidence slice independently reviewed. **PASS within this source and isolated PostgreSQL scope after one wire correction.** PROG-15 whole-task, real application-flow coverage, Development/Staging and release gates remain open.

## Scope and ownership

Reviewed new authz persisted evidence store, management evidence list/summary, initial Read dispatch, Cursor port/coordinator wiring, shared authenticated cursor methods and outer resource authorization. Also inspected the new Fault.HTTPStatus/ErrorCode accessors for compatibility with the existing security error interface. Reviewer changed no product source. Owned files: this report and ignored `.run/programmable-sdk-review/evidence/` probes. No secrets, provider/shared-stage request, API startup or Production action. Root provided an already-qualified passwordless workspace Unix-socket synthetic PostgreSQL fixture; only isolated generated schemas in `/prog12_core` were used and cleaned by existing fixture code. No environment files were read.

## Finding and correction

**Medium SDK wire compatibility, corrected by root:** initial would-deny list omitted the common page `project_revision`. Both SDKs declare that field, and Dart ManagementPage.fromJson requires a String, so actual list decoding would fail. Root added same-transaction COALESCE management-head revision query, formatted as a decimal string, and an existing-fixture assertion. Independent real PostgreSQL probe confirms `project_revision == "0"` for a project with no head and confirms that the read did not create a head row. Both zero and revisions beyond JS precision retain string semantics. No SDK shape workaround or fabricated revision write was added.

No further blocker found within this evidence slice. Evidence routing/Adapter freeze was released to root after probes; additive collection dispatch/impact integration is separate work and requires renewed compile/hash reconciliation.

## Authority, data and coverage assessment

Evidence comes only from existing persisted project_policy_would_deny aggregates. SQL predicates project UUID and inclusive UTC date bounds; no request/event rows, user identities, document content or SQL bodies are synthesized. The read does not call existing flush methods, consume in-memory buffers or mutate counters. A separate SELECT reads project revision in the same transaction; routed resource reads use coordinator serializable transaction semantics. The independent test checks that reading missing revision state performs no INSERT.

Only existing storage.write/storage.manage/notifications.send/ai.chat policies map to the three established storage/notifications/ai services. Unknown stored identifiers and supported policies from other services are not advertised. Query service and policy inputs are exact allowlists; unrecognized or repeated/unknown keys reject. Incompatible valid filters yield an honest empty set. From/to parse calendar dates, default to current seven UTC days, reject future end/reversed intervals and allow at most 30 inclusive dates. Thirty dates accepted and 31 rejected in independent actual-PG probes. Retention and application test coverage are not inferred from absent rows.

Coverage explicitly states best_effort:true, request_logs:false, tested_flows:[], buffered counts may be absent, empty counts do not prove flows, and retention is not inferred. Summary totals aggregate observed persisted buckets only; missing policies do not become fabricated zero-coverage success. Counts are aggregate observations, not a proof that an application policy was tested or that management is enforcing it.

Outer resource routes require security.read and project-bound recognized management identity before invoking Read, retain established rate limits and refuse project mismatch through scoped authorization. This review statically traced that authorization path; it did not execute a new live HTTP grant-denial matrix. Direct adapter probes intentionally bypass HTTP identity and therefore prove persistence/shape/filtering only.

## Cursor and wire review

List limit defaults50/max100 and uses authenticated coordinator cursor. MAC uses project UUID, namespace and payload; namespace binds normalized dates, filtered dataset digest, service and policy. Dataset changes, project/filter changes or forged cursor reject rather than silently skipping rows. Offset parse rejects nonpositive/malformed values and adapter rejects offsets beyond current filtered length. Changing page size does not change authority. Cursors carry offsets only, not documents or secrets. Main derives a dedicated stage-specific key before routing and assigns coordinator to Adapter.Cursor. A missing Cursor denies list availability, no unsigned fallback. Summary refuses pagination inputs.

Stable sorted persistence query and canonical dataset hash support cursor binding; ordinary counter flush can invalidate a cursor, requiring a fresh list. The returned digest ETag represents evidence dataset/version, not evidence runtime quality or receipt. The list now supplies common page fields plus explicit from/to/coverage; summary remains totals plus coverage and string project revision. Canonical bucket field is day, matching the corrected JS/Dart models.

Fault.HTTPStatus and ErrorCode simply expose stored status/code through the existing coded-error interface; no new authentication/privilege path or raw error message forwarding is introduced by these accessors. Specific security/dashboard mutation mappings are separately owned; this review only checks accessor shape and compilation.

## Independently executed verification

| Check | Actual result |
|---|---|
| Existing TestPGWouldDenyEvidenceScopePaginationAndCoverage under race | PASS using actual isolated workspace PostgreSQL, no skip |
| Independent TestIndependentEvidenceBoundariesAndReadonlyRevision under race | PASS using actual isolated workspace PostgreSQL, no skip |
| Independent probe scope | 30-day inclusive accepted/31-day rejected; future date, unsupported/duplicate policy, unknown key and bad limits reject; only four supported persisted policy buckets emitted; revision string0 returned without head INSERT; filter-changed/forged cursors reject; summary pagination rejects; empty historic interval has no invented buckets/flows |
| Existing fixture scope | Cross-project data/cursor isolation, pagination, changed-dataset cursor invalidation, malformed service/date/limit/policy/repeated service, empty summary coverage |
| Shared Fault accessor/security/coordinator/cmd compile check | PASS `go test ./internal/modules/security ./internal/management ./cmd/api -run '^$'`: compile-only, zero tests executed |

Command from backend: `MGMT_CORE_TEST_DSN=<owner-provided workspace Unix-socket fixture> go test -race -overlay=<absolute workspace evidence overlay> ./internal/managementcore -run 'TestPGWouldDenyEvidence|TestIndependentEvidence' -count=1 -v`. Actual output: two tests passed, package1.707s, no skip/fail. The ignored overlay injects a dedicated review test filename without editing product tests. No API process started; isolated fixture schema migrations are local synthetic test setup, not shared-stage migration.

Mandatory remaining proof: actual report-only application operations in all three services, enforcement/weakening/security matrix, complete scope/expiry/revocation/rate/HTTP metadata denial checks, real JS/Dart consumption against the same Core candidate, dashboard evidence consistency, Development then same-candidate Staging, independent full integration and owner release/promotion gates. This report does not equate persisted counts or empty rows with those gates. SDK method availability and the corrected local SDK package remain unreleased.

## Exact reviewed hashes

SHA-256 at evidence probe completion. Read/Adapter/factory are shared integration files and may subsequently change for collection wiring; dedicated evidence source changes require renewed review.

| Path | SHA-256 |
|---|---|
| `backend/internal/authz/evidence.go` | `8ce3629bb109d1811398f7189510b7ab6f39c35e2da5f66f482244520b84825a` |
| `backend/internal/managementcore/evidence.go` | `77daebf944a48a8db6069b5c47541161294c89a58f66b09efa9d058daa4a0e73` |
| `backend/internal/managementcore/evidence_test.go` | `341154f31d4abb0148777301f4d2c98cf65c465850039c5e71771ef4166c6e4b` |
| `backend/internal/managementcore/read.go` | `f06d1782630da2ffa86e1ee36aa550947df6824a8208c235ad8e6985e240ebd2` |
| `backend/internal/managementcore/adapter.go` | `eedf08969c1fddca5d71d660ec1276ca381523b1d631a18f5b849452564f7139` |
| `backend/internal/management/history_http.go` | `f5ffecb109c9a25b074c676d2233a3ae869e9a99ea499e1a134d640241d1124f` |
| `backend/internal/management/model.go` | `f8d2c44e57fd399c3497dde911181fea3304b4e9c4888acc9704cbff6cf1642c` |
| `backend/internal/management/resources_http.go` | `5f5547deb75725f4f4ea76547fbb2308b0984a3ec24abd47825103c06b41b4a7` |
| `backend/cmd/api/management.go` | `d8f9428cef7b86647acb13fdc214101cf24d2426db346791f9ff0083f1a051f9` |
