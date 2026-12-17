# PROG-19: JavaScript management client
Hierarchy: Product → Programmable Platform → Stage B → PROG-19
- Initiative / feature: [PROGRAMMABLE-PLATFORM](../initiatives/PROGRAMMABLE-PLATFORM/STATUS.md)
- Status: in-progress
- Priority: high
- Owner: JS SDK specialist (assignment proposed)
- Reviewer: distinct AI reviewer assigned per implementation report; full acceptance remains open
- Branch: main ceae0d3 plus preserved dirty worktree; mission changes uncommitted
- Target environment: Development then Staging; Production only separately authorized
- Credential reference/purpose: none retrieved; exact stage authority required before runtime actions
- Backend/API impact: approved Stage B additive implementation in progress; source/test/review evidence below, no release claim
- JS SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- Flutter SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- JavaScript skill impact: future targeted version sync, no Stage A source change
- Flutter skill impact: future targeted version sync, no Stage A source change
- Dependencies: PROG-12 contracts stable
## Objective
JavaScript management client, following [approved design when authorized](../initiatives/PROGRAMMABLE-PLATFORM/architecture.md).
## Scope / out of scope
See [measurable acceptance and dependency graph](../initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Implementation authorized by explicit owner O1–O9 approval on 2026-12-11. No secret retrieval, startup/migration, provider call, publication, push or production action without its exact scope authorization.
## Acceptance checklist
- [ ] Separate trusted entrypoint, all contract vectors/types/errors, old imports/clients preserved, artifact/build/type/install tests; no publish
- [ ] Full corresponding acceptance row and domain/common suites pass with evidence
- [ ] Independent review and applicable owner gates recorded
## Completed / current / remaining
Identified only; all implementation and runtime verification remaining.
## Modified paths
None. Lead assigns disjoint file ownership before work; stop on concurrent ownership conflict.
## Decisions
Architecture/API contract snapshot approved by owner O1–O9; implementation must satisfy it. No mandatory criterion deferred to claim done.
## Test evidence
See current implementation checkpoint and linked implementation/review reports; historical empty evidence is superseded only within their measured scope.
## Blockers
Stage A O1–O9 approved 2026-12-11; remaining implementation/review/test dependencies and mandatory technical gates outstanding.
## Next action
Continue approved scope after checking current checkpoint, ownership and dependency acceptance; routine owner reconfirmation is not required.
## Verification status
Partial isolated source/runtime verification; mandatory complete Development/Staging/compatibility gates remain open.
## Deployment status
Not started; tracked independently from task state.
## Session history
- 2026-12-11: registered pending as proposed Stage B task; no implementation.

- 2026-12-11 continuation: SDK specialist assigned disjoint new management client/transport/types/tests. RC only; no version/publication yet.

## Current continuation evidence — 11 December 2026

Local unreleased separate JS management client and package boundary implemented; corrected offline consumer review passes. Actual full Core endpoint/SDK integration, version selection, package/skill release/stage gates remain open. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact tests, reviewer scope, active ownership and next step. Task remains **in-progress**, not passed/done. Source manifest is recovery evidence, not a release candidate.

## Continuation 002 checkpoint

Local unreleased management client and packed runtime consumer targeted review passed, including invalid validation response regression and Node-free runtime bundle. Published baseline 0.7.0 unchanged; real deployed endpoint/consumer acceptance, final version, publication and skill synchronization outstanding. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) and its linked independent reports. Status remains **in-progress**; no complete acceptance or release claim.

### Registered real local SDK consumer qualification subtask

11 December 2026: **pending → in-progress**, root-authorized disjoint functional qualification. SDK/DX specialist owns only new `backend/cmd/api/management_sdk_consumers_test.go` and ignored workspace `.run` consumer scripts/artifacts. Reuse actual composite router/device grant/Core PostgreSQL fixture; listener is ephemeral loopback and designated fixture database only. Fresh JS packed local unreleased management entry and Dart path dependency must plan collection/rules/physical index, await separately simulated Go-owner approval, apply/poll and inspect actual index/configuration/audit/verification. Synthetic grant/project values are process environment inputs only, never files/stdout/docs; no owner JWT is sent to consumers. Worker/listener have bounded joined shutdown. No existing product/test baseline/package source edits, new versions, remote installation, actual stage/provider/secret access, restricted timing probe or released-method claim. Wait for compile-ready maintenance handoff before execution. Author verification is not independent acceptance; root independently reviews/reproduces. Full PROG-19/20/21 stage/release gates remain open.

Real local SDK consumer subtask ready for **approval (independent root review)**, not whole task promotion. Final race-enabled actual loopback/isolated-PG run passed 4.02s: both clean unreleased official SDK consumers planned collection/deployed rules/physical index, awaited separate synthetic Go-owner approval, applied/polled/read status/audit/pull/verify. Completed jobs/owner approvals and generated-file grant/project absence checked. No env files/shared stage/providers/restricted timing probe. [Canonical source/artifact evidence and limits](../initiatives/PROGRAMMABLE-PLATFORM/implementation-PROG-19-20.md#real-local-sdk-consumers-against-fixture-http--author-qualification-2026-12-11). Main task remains in-progress; real stage/published/fresh-agent/release criteria outstanding. Only new Go test and ignored consumers/artifacts authored; all source ownership released.

### Registered optional rule-head adoption input parity

11 December 2026: **pending → in-progress**, root-authorized SDK author slice under PROG-19/20. Ownership: relevant management CollectionSpec/Dart model, existing client validation and focused tests only; root owns Core/native integration. Acceptance: optional positive canonical signed-64 decimal revision stays a string, serializes to adopt_rule_head_revision only when supplied, malformed values fail before transport, ordinary creation payload unchanged. Existing create/configuration plan/owner approval flow reused; adoption preserves live/draft and does not deploy/reset. No new method/credential, versions or released archives. Independent root review required; full task/stage/release gates remain open.

Optional adoption input subtask ready for **approval (independent root review)**. Local JS optional adopt_rule_head_revision and Dart adoptRuleHeadRevision preserve positive canonical signed-64 string precision; create/validate/declarative paths validate before dispatch, omission remains unchanged. Author JS typecheck/build/10 focused tests and Dart analyze/8 focused tests passed. [Canonical source hashes/impact/evidence/limits](../initiatives/PROGRAMMABLE-PLATFORM/implementation-PROG-19-20.md#optional-rule-head-adoption-input--sdk-author-slice-2026-12-11). Mocked wire checks do not establish backend live/draft preservation; root owns independent Core verification. No versions/released skills changed. Full task remains in-progress, all source ownership released.

Root independently reproduced optional adoption input parity checks and full current SDK regression (JS234pass, Flutter298pass). Scope/model/wire slices verified; whole task remains in-progress pending real Core/stage/runtime/published installation and release gates. Published0.7.0/skillsr3 unchanged. Exact evidence in implementation-PROG-19-20.md/current checkpoint.

### Registered final management response model parity — pending → in-progress (2026-12-12)

Root-authorized SDK/DX specialist owns only JS management response types, Dart management model getters and focused existing SDK tests. Dependencies: final canonical Core Plan/IndexView schema and unchanged method/authorization contracts. Acceptance: optional recovery_operation_id survives typed plan reads; physical index status, physical_verified, constraint_enforced and optional safe_error accessible equivalently; missing optional fields remain absent/null, false constraints never become success, no new wire mutation/default/credential. JS and Flutter independently additive local-management model correction within prospective minor; no version assigned. Both skills require future matching released-contract synchronization, unchanged now. No backend/frontend/runtime/version/archive/publication edits. Distinct root review required; full package regression only after this delta, release/stage gates open.

Model parity sub-scope in-progress→approval(root distinct review)→passed for actual Core wire types and full235JS/299Flutter independent suites after the four-file delta. No runtime/default/credential/version/publication change. Backend audit filters now implemented and separately reviewed; combined current candidate/stage/packaging/skills/release requirements remain open. Whole PROG19 stays in-progress.

### Registered unreleased management source examples — pending → in-progress (2026-12-12)

Root-approved SDK/DX scope: existing JS+Flutter README additions and new supersosdk/examples/management.ts +superso_flutter_sdk/example/tool/management.dart only. Preserve published runtime instructions, package versions/pins/archives/portable policies. Acceptance: exact separate management imports, caller credential provider, no embedded/logged authority or top-level network; explicit prepare/read-owner-approval/apply/observe/fresh-cleanup separation, stable caller apply UUID and uncertain outcomes, exact audit filters, deny-live restore then separately approved fresh index plan. Strict external-consumer TypeScript/analyze and meaningful ignored mocked wire checks. No qualifier edits until next ownership/port agreement, no actual stage/fresh-skill claim. Distinct root review required; parent task stays in-progress.

Unreleased README/example sub-scope in-progress→approval(root independent review)→passed for source-only version-accurate guidance and independently reproduced7JS/24Dart mocked wire checks. Exact four-source hashes, clean consumer type/analyze evidence and limitations in PROG19/20 author/review. No published capability/version claim; full external runtime/shared-stage/final skills/package release remain mandatory and open. Parent stays in-progress.


PROG19/20.CURRENT-CONTRACT-DOC registered pending → in-progress, author query_architecture_resume owns only existing implementation-PROG-19-20 report, root independent review. Scope: reconcile actual unreleased JS/Dart management contracts and secure provisioning/runtime instructions with current Core7a499/82synthetic evidence; preserve last-verified published0.7.0/r3 distinction, assess both SDKs/skills separately for internal query/tool changes. No code/version/publication/skill/archive changes, no repeated tests/network/credentials/Functions. Main task stays in-progress; report must not claim released parity/shared-stage/fresh-agent acceptance.


PROG19/20.CURRENT-CONTRACT-DOC in-progress → approval(root distinct review) → passed → done for report-only scope. Root read reconciliation and spot-checked actual JS/Dart alias/bootstrap/TTL and Core audit filtering against accepted82 evidence. Authorhash2b08efe; review record `.run/sdk-readiness/current-contract-doc-root-review.json`. Actual namespaces/errors/preconditions/minimalruntime vs separateprivilegedauth/published-unreleased distinction and eachSDK/skill impact documented. No SDK/skill/source/version/release change; whole PROG19 stays in-progress with shared-stage/publication/fresh-agent criteria open.

PROG-19.BROWSER-BUNDLE entered pending, then in-progress. The SDK specialist owns the private browser-runtime-bundle evidence directory. Build an ordinary browser consumer from the pinned unreleased package offline, verify every output chunk's module graph excludes management code, and exercise a positive detection control. Preserve the public SDK and skills until a verified contract change requires edits. Independent artifact review is required. No credentials, browser navigation, shared APIs or publication are needed.

Author freeze 12a22694 bound actual Vite runtime and positive-control output. The runtime bundle had zero management modules. Root compared the candidate tarball against the exact tarball in the 82-check SDK qualifier. All 740 common package members were byte-identical, but the isolated fixture omitted package/LICENSE, which is present in the canonical 741-member tarball. An exact-tarball browser build is assigned to Release Engineering in a fresh epoch. Preserve both artifacts, use the canonical archive for coordinated acceptance, and retain parent in-progress.

The canonical archive check passed. The retained package used by the 82-check qualifier had 741 members including LICENSE. Release Engineering extracted that exact archive and repeated both browser compilations. All modules and output bytes matched the earlier graph and control results. Root verified all 19 final bindings against source-freeze.json under .run/sdk-readiness/browser-runtime-canonical-79b34a09d8d44bd28ab119db4392349a (072af9a5044b2ea21f57cf34af5bfbbf74f25a02650d8e6e8c5095259a3e1dca). The scoped task moved through approval, passed and done. No registry publication or application execution is included.

Run-ltrjb26m verified the JavaScript consumer on the disposable Development and Staging configurations with exact candidate 7b444a5c. Per configuration, six JavaScript checks observed the saved authenticated policy before browser acknowledgment and nine verified post-reset index metadata, query results, document stability, default policy and authorization. Independent review accepted the complete two-language results and native catalog cross-check. These tests used local release-candidate artifacts. Registry publication, shared-environment qualification and fresh-agent acceptance remain open.

PROG-19.EVIDENCE-SUMMARY pending → in-progress. The SDK specialist owns isolated JS/Dart successor source, typed would-deny summary reads and consumer tests, dependent on the actual Core aggregate contract. The paired patch must apply cleanly to preserved source inputs, keep the approved date-only summary request, and receive independent review. The parent tasks and publication gates remain open.

PROG-19.EVIDENCE-SUMMARY in-progress → approval for independent review. The five-file paired patch is at [continuation-007-sdk-summary.patch](../initiatives/PROGRAMMABLE-PLATFORM/stage-b-checkpoints/continuation-007-sdk-summary.patch); SHA256 b9501c5495d2e87db2d6dea9eca8a0a3b2b6f32e1726d67e8db9d6bb528d4ec4. The existing JS summary interface remains public; the method returns a compatible subtype. Dart adds typed date, project revision, policy/count and coverage accessors. Date-only summary request parameters are preserved. One targeted test per language passed for a nonempty wire vector and large revision. Both separate offline consumer apps compiled and executed. Both external clients then read real empty summaries over their SDK transports against preserved Core 64e13361 and separate disposable project grants limited to security.read. The default observation range, project revision and coverage limitations were verified. No persisted would-deny observations or shared environments were used. Frozen successor inputs, clients, focused qualifier and receipts reside in .run/prog22-summary-typed/. JS tarball 7b0d8828461400ea7013c19872c4f4ea1e36644be76b8264425f157d69fb7ed1; Dart library fingerprint d6fc47d226b993e7988c94e090951255bcc172b99534dd2b38278439f59fb8a1. Canonical integration and matching skills are separately tracked by the lead.

PROG-19.EVIDENCE-SUMMARY approval → passed → done for canonical paired source integration. Distinct reviewer accepted the scoped types, tests and artifacts. The lead authorized applying the reviewed patch. All five applied files matched the isolated tested bytes exactly. The real dual-language read receipt is .run/prog22-summary-typed/live-result.json (7a790fbb3821b21bfad70864d62e40dbc477631ff9130b6728c2d0628c6f7381). Both SDK additions are additive within the pending coordinated minor release; no Core change. See PROG-20 for the paired Dart scope. Parent work and coordinated publication remain open.

PROG-19.SUCCESSOR-WEB pending → in-progress. Assigned SDK specialist owns a private continuation-009 web build using the retained run-npep_nab package. Require management-free ordinary runtime graph and positive detector control, no network or release. Lead independent verification.

PROG-19.CLEAN-PACK pending → in-progress. Lead owns isolated successor npm lockfile install, typecheck and dry-run against the reviewed package contents. No registry or version changes. Independent review required.

PROG-19.CLEAN-PACK in-progress → approval → passed → done for offline preparation. .run/programmable-platform/continuation-009/npm-clean ran Node 24.7.0/npm 11.5.1 under deny-network with an isolated source copy, empty npm configs, offline npm ci, typecheck, pack dry-run with prepack build and actual local pack of the built files. All exited zero. Independent review verified 207 inputs and 741 member names and contents matching 7b0d8828 and a9a32284. The clean archive digest 55548ffdc317c57184804bcd6b68c7c714c2a74145021cd77c151936e4c7199d differs due to file modes. Both local pack reports matched. This does not execute the publishing workflow or assign a release version.

PROG-19.SUCCESSOR-WEB in-progress → approval → passed → done for browser compilation. .run/programmable-platform/continuation-009/js-web/bundle-result.json SHA256 c86ef7003286f7ad047059265b76cd8418da214b00c145b8490f20dad103402c. Author verified all 741 package files of a9a32284 against the typed candidate. Lead rehashed both emitted chunks and examined the module lists. The ordinary import included no management code in 179 parsed and 122 emitted modules. Explicit control included six parsed and four emitted SDK management modules excluding the test entry itself. No browser execution.
