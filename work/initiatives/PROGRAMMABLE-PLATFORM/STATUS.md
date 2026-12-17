# Programmable platform architecture workstream

Stage A approved and done; Stage B implementation in-progress under explicit owner O1–O9 authorization dated 11 December 2026. Conditional release authorization recorded in owner-approval.md and release manifest; no technical gate is implied passed. Baseline main ceae0d3 plus pre-existing changes preserved. Historical Stage A checkpoints below retain their dates.

14 December. [Resume the combined source checkpoint](implementation-checkpoint.md#combined-source-checkpoint). Core 64e13361 and the successor SDKs passed disposable verification. The previous shared inventory is historical. Both latest shared preflight attempts stopped before queries. No protected destination has been activated. See [acceptance by workstream](#candidate-acceptance-by-workstream).

| Task | Responsibility | Status | Evidence |
|---|---|---|---|
| PROG-01 | Lead architect; synthesis and owner gate | done | [task](../../tasks/PROG-01.md) |
| PROG-02 | Database/rules/index/collections | done | [task](../../tasks/PROG-02.md) |
| PROG-03 | Auth/security/policies/payments | done | [task](../../tasks/PROG-03.md) |
| PROG-04 | SDK/skills/DX/release | done | [task](../../tasks/PROG-04.md) |
| PROG-05 | Independent architecture/security QA | done | [task](../../tasks/PROG-05.md) |

Lead alone edits shared entrypoints and synthesis. Specialists have disjoint document ownership. Independent reviewer must differ from design authors. Future implementation is separately tracked after design.

## Proposed implementation tasks

| Task | Work | Status | Record |
|---|---|---|---|
| PROG-10 | Shared-store security prerequisites | in-progress | [task](../../tasks/PROG-10.md) |
| PROG-11 | Management identity and audit | in-progress | [task](../../tasks/PROG-11.md) |
| PROG-12 | Configuration plans and coordinator | in-progress | [task](../../tasks/PROG-12.md) |
| PROG-13 | Rules and atomic collection provisioning | in-progress | [task](../../tasks/PROG-13.md) |
| PROG-14 | All physical indexes and TTL | in-progress | [task](../../tasks/PROG-14.md) |
| PROG-15 | Policies and security enforcement | in-progress | [task](../../tasks/PROG-15.md) |
| PROG-16 | Direct-only provider contract qualification | in-progress | [task](../../tasks/PROG-16.md) |
| PROG-17 | Direct Purchase reliability and dashboard | in-progress | [task](../../tasks/PROG-17.md) |
| PROG-18 | Dashboard convergence | in-progress | [task](../../tasks/PROG-18.md) |
| PROG-19 | JavaScript management client | in-progress | [task](../../tasks/PROG-19.md) |
| PROG-20 | Dart management client | in-progress | [task](../../tasks/PROG-20.md) |
| PROG-21 | Independent same-candidate staging acceptance | in-progress | [task](../../tasks/PROG-21.md) |
| PROG-22 | Skills and fresh-agent acceptance | in-progress | [task](../../tasks/PROG-22.md) |
| PROG-23 | Owner release approval | pending | [task](../../tasks/PROG-23.md) |
| PROG-24 | Authorized release and post-release handover | pending | [task](../../tasks/PROG-24.md) |

## Continuation 005 — historical checkpoint,12 December2026(Nairobi)

[Resume record](implementation-checkpoint.md):317-file baselinea9d37c55…; backend740pass/0fail/160skip, build/vet pass. Private ports/context ownership, structural schema/delete guards, rules UI/CAS and dashboard CORS have scoped independent reviews after preserved findings. Private primitives passed scoped review; real bindings are being authored after the baseline, with no BFF/issuer endpoint/owner write UI enabled and no startup schema registration. Actual nonproduction backup/migration/runtime acceptance and release gates remain open. PROG10–21 in-progress;22–24pending; no whole StageBpassed/done. PublishedSDK0.7.0/skillsr3 unchanged; Functions/provider/restricted-test boundaries preserved.

## Continuation 004 — historical checkpoint

[Canonical resumption index](implementation-checkpoint.md) records209source files, frozen prior inventories, all ownership released, exact physical-phase implementation next action and open verification gates. Optional HPP controls now load only on first expansion and preserve drafts across collapse; independent five-case mock UI review and final frontend build passed after a recorded regression correction. Backend build/vet and final targeted actual workspace PostgreSQL suites passed. No complete task/stage/release gate promoted. Infisical metadata verified; no secret values retrieved.

## Continuation 002 — historical implementation status

All PROG-10…20 remain in-progress and PROG-21…24 pending. [Current checkpoint](implementation-checkpoint.md) supersedes historical statements below. Renewed Infisical authentication verified through project metadata only; no secrets retrieved. Source recovery manifest captures 208 files with prior inventory preserved. All specialist source ownership released. Native collection/document transactions, rule generation, metadata history/evidence, physical index foundation/read adapters and local SDK/UI slices have targeted independent reports. Final backend build and scoped vet passed. Final targeted index race suites passed: managementcore 2.363s, database/service 4.280s, database/repository 4.952s. Composite legacy/native run: 152 test/subtest passes, no failing or skipped tests.

Public index writes/configuration remain unavailable pending durable physical phase orchestration. Earlier authorization/preflight timing concurrency qualification remains open after automatic content review rejected that assignment; no result claimed. Direct-only provider recovery dependency remains open. Real Development/Staging, complete independent/compatibility/fresh-consumer acceptance, skills/release and Production gates remain outstanding. No Stage B task passed/done, no mission push/publication/deployment. Published SDKs remain 0.7.0 and skills revision 3.

## Canonical dossier

| Subject | Authority |
|---|---|
| Owner report and decisions | [architecture approval report](owner-approval.md) |
| Verified baseline, tools, current matrix | [current state](current-state.md) |
| Database current route inventory and gaps | [database investigation](database.md) |
| Identity/policy/payment source inventory | [security and payments](security-payments.md) |
| Published SDKs, artifacts, skills and packaging | [SDK/DX/release investigation](sdk-dx-release.md) |
| Selected design and alternatives | [architecture](architecture.md), [proposed ADR-0004](../../../docs/decisions/ADR-0004-programmable-control-plane.md) |
| Normative proposed routes/DTOs/permissions/SDK mapping | [API contract](api-contract.md) |
| Threat and permission matrices | [security model](security-model.md) |
| Task graph, tests, migrations/release/rollback | [verification roadmap](verification-roadmap.md) |
| Independent AI review, six corrections and PASS | [review](review.md) |

## Verification and limitations

11 December: three scoped specialist source investigations complete; separate independent AI reviewer source-checked security-critical findings, raised six design issues, then verified corrections and returned PASS for Stage A. No external human review/runtime/provider/Production certification implied. Fresh npm/pub.dev 0.7.0 archive comparisons and both r3 ZIP comparisons recorded. Canonical skill validation passes using existing packages-070 inputs. Read-only documentation checker: 355 documents, 2221 relative references, 130 registry tasks, 0 errors/warnings at final checkpoint; 18 checker fixture tests pass. Final read-only checker exit 0; this verifies structure only.

Implementation/verification/deployment remain separate: Stage A documentation/source/artifact verification only; no product implementation, startup/migration, secret retrieval, provider/Production requests, commit, push, publication or deployment. PROG-10…24 are all pending. Owner O1…O9 decisions outstanding; Direct-only provider reconciliation qualification and prior release human/proxy/enforcement/token/payment risk disposition remain future gates. Exact next action: owner reviews owner-approval.md and explicitly accepts/changes architecture; only then assign disjoint implementation files and scoped stage authority.

Final independent AI integration check (11 December): PASS; reviewer verified all 10 frozen dossier file hashes and aggregate a6403048bacc05ace44d4d593dcb03072f8408fde7afec40cec7346decf0b4b0, owner/ADR/task approval boundaries and all six corrections. Independent final checker rerun: 355 documents / 2221 references / 130 tasks, zero errors/warnings. No implementation authority granted.

Snapshot preservation disposition: original owner-approval.md submitted bytes retained at stage-a-submission/owner-approval.md.txt (same SHA-256 as frozen manifest). Text extension prevents resolving historical relative links against the archive subdirectory; current canonical register remains owner-approval.md. No evidence deleted.

## Stage B checkpoint — foundations

PROG10 targeted security slice independently passed (actual workspace PostgreSQL); duplicate-default migration/full HTTP/stage/SDK evidence remain open. PROG11 identity package15 tests incl8PG passes race/vet, integration+independent review pending. PROG12 coordinator currently5tests incl3PG pass, adapter transaction fixture only, not production resource proof. PROG13 rule revision/migration implementation underway; PROG15 transactional shared policy foundation underway. PROG16 official docs found no Direct-only recovery with four values; owner/provider nonsecret specification requested asynchronously. PROG17 payment author tests pass but independent reviewer found terminal-state correlation gaps; corrections required, no passed/done claim. Shared local PG lives under .run/p10, Unix socket only, databases separated per task; no Neon/Production/provider request. Release gates all pending.

## Current recoverable implementation state

[Resume checkpoint](implementation-checkpoint.md) and [37-file source manifest](implementation-manifest.json) are authoritative for interrupted Stage B. Dedicated [PROG12](implementation-PROG-12.md), [PROG13](implementation-PROG-13.md), [PROG15](implementation-PROG-15.md) records supplement existing auth/security/payment evidence. All specialist agents reached usage limit; no active file ownership. Root verified full backend build, scoped vet and local fixture suites; two new real-PG rule migration tests passed. Payment corrections now pass race after root completed interrupted fakes and added contradiction/lookup/minor-unit regressions, but independent CHANGES REQUIRED remains until re-review. No Stage B task passed/done, no main management wiring, no physical index implementation, no shared stage/Production/provider access or SDK release. Latest owner says keep Direct Purchase/HPP unchanged in integration boundary and carry Direct-only reconciliation as provider dependency while other work proceeds.

Final checkpoint validation:365documents/2262refs/130tasks,0errors/warnings; scoped diff check PASS;37source hashes verified. Identity/policy guard rerun PASS with race. All specialist threads stopped at quota; no pending command sessions. No StageB task promoted to passed/done.

## Continuation ownership — secure credential instruction

Resumed main ceae0d3; all37 prior source hashes unchanged. Owner credential-access instruction recorded: reuse existing Infisical CLI/helpers for exact authorized stage/purpose, no credential output or duplicate credential store; paid actions remain separately gated. No credential is needed for current isolated Core adapter work. Lead owns new backend/internal/managementcore plus context propagation in management; existing specialist requested independent coordinator review only. Implement shared rule/policy adapters against existing Tx services, then real fixture acceptance. Other source ownership remains released from quota checkpoint; preserve pre-existing dirty tree.

Continuation: real Core adapter fixture PASS; coordinator fence highfindings corrected in targeted rereview, whole integration incomplete. Collection regressions under correction after independent stale-snapshot/initialization findings. SDK RC clients actively tested, not published. Infisical metadata authentication currently unavailable; no secrets retrieved. See current implementation checkpoint for exact evidence and ownership.

Current continuation: Infisicalmetadata authentication VERIFIED forSupersoLive anddev/staging/prod usingrenewedprofile, no secretsread. Core4actualPG +independent10case slice passed; rootmain nowwired butnewreviewgaps/oplockdelta pending. SDK230/Flutter294 candidate tests reportedpass, nopublication. Physicalindex/TTLauthor developingtestedfoundation, wholephaseincomplete. Accurate activecheckpoint updated; no StageBtaskpassed/done.

12 December software continuation. PROG-22 is in-progress for candidate skills and fresh applications. PROG-23 and PROG-24 remain pending. The implementation capsule records the candidate and disposable results; shared migration awaits future protected storage activation.

### Candidate acceptance by workstream

| Records | Verified local result | Remaining acceptance |
|---|---|---|
| [PROG-10](../../tasks/PROG-10.md), [11](../../tasks/PROG-11.md) | Shared-store changes, owner-confirmed grants and scoped requests have independent fixture evidence. | The rejected timing check remains blocked. Shared isolation and same-release verification remain open. |
| [PROG-12](../../tasks/PROG-12.md), [13](../../tasks/PROG-13.md), [14](../../tasks/PROG-14.md) | Structural schema, coordinator golden, migrated noninitial history, physical recovery and cross-client provisioning. | Approved protected recovery, shared migrations, and actual legacy-project acceptance. |
| [PROG-15](../../tasks/PROG-15.md), [18](../../tasks/PROG-18.md) | Scoped enforcement timestamp/ETag reads and dashboard stale-update controls; disposable policy, Rules and index browser coverage. | Same-candidate shared dashboard and service enforcement acceptance. |
| [PROG-16](../../tasks/PROG-16.md), [17](../../tasks/PROG-17.md) | Direct-only protected order completed against a local provider in both SDKs; incomplete evidence remained unresolved. | Provider-supported Direct-only reconciliation and provider acceptance. |
| [PROG-19](../../tasks/PROG-19.md), [20](../../tasks/PROG-20.md), [21](../../tasks/PROG-21.md), [22](../../tasks/PROG-22.md) | Both candidate management clients, old published runtime clients, fresh disposable apps, paired candidate skills and generic iOS Simulator build. | Mobile device execution, native WebSDK Media, shared-project validation and coordinated release artifacts. |
| [PROG-23](../../tasks/PROG-23.md), [24](../../tasks/PROG-24.md) | Candidate compatibility, dependency, backup and rollback preparations recorded. | Combined Functions candidate, release approval, actual registry publication, Production and post-release verification. |
