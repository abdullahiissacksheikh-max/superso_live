# Create runtime guidance and scope recap — proposal

Read-only DG08 plan, 2026-12-12. No implementation/test/API action. Exact source release waits for DG04 independent capture freeze and root approval.

## Existing interfaces

**overview:** FunctionsOverview already fetches M02 list +M06 registry in one Promise.all; filters registry to statusqualified; dropdown runtime is RuntimeKey. No need M07/M08 extra request for display

**runtime_dto:** FunctionRuntime already contains id/language/toolchain_version/os/arch/protocol/status/capabilities/family/image_digest/adapter_digest; only requested actualselected facts proposed, no guessed values

**parent:** ProjectLayout renders loading/error instead of Outlet until project exists, then Outlet context={{project,setProject}}. Project has id/name/environment; environment uniondevelopment|production. Parent environment badge exists, includingss-hide-mobile styling

**manifest:** Canonical SourceManifest requires runtime_id/entry_point/dependency_manifest/lockfile/protocol; paths belong to actualarchive. Source pane already provides runtime+manifest validation/source validation/build workflow. No default filenames are specified by this guidance

**canonical:** UI02 M01/M06/M07/M08 needs approvedruntime/entryguidance/confirmscope; UI04 Source route exists. Source/build/preparation/activation are existing distinct workflows, not automaticactions

## Exact proposed scope

frontend/src/pages/projects/functions/FunctionsOverview.tsx; NEW frontend/tests/functions/create-runtime-guidance.test.tsx. No ProjectLayout/context type/service/shared/SDK/backend/canonical or lifecycle/configuration edits.

## Selected registry facts

**selection:** Derive selected row from CURRENT successfully loaded qualifiedregistry array and exactselected runtime.id; hide previousrow facts during stalequery/loading; missingselection gets honest select-qualified-runtime text

**fields:** RuntimeKey id; language; toolchain_version; os andarch; protocol; capabilities as escaped Registry capabilities strings

**empty:** Empty capabilities: No capabilities listed by the registry. Never fabricate capability or infer accepted broker action

**wording:** Registry status: qualified. This describes the registry entry; actual build/readiness/worker availability is checked separately by the server. No host metrics/currentworkerready claim

**render:** Semantic definitionlist and boundedwrapping using existingtokens; capabilities remain plain text, noURLs/HTML/external links/options

## Actual project scope recap

**source:** useOutletContext<{project:Pick<Project,id|name|environment>|null}|undefined>; never use setProject; no newquery

**matching:** Only display parent projectname/environment when context project matches route project and environment is development/production. Compare valid UUID IDs canonically for case; no environment inference fromfunctionlist/runtime/config/host

**valid:** Inside createform: Creating a draft in [actualprojectname] ([actualprojectID]) — [actualenvironment]. This is a form scope recap, not a replacement/global badge

**missing:** Honest local context-unavailable/mismatch message with existing projectreload/navigation guidance; never show stale otherprojectname or guessenv

**recommended_guard:** Disable Create/open/createInitially-submit until matchingknowncontext and currentselectedqualifiedrow exist; enforce same check in handler, not onlydisabledbutton. Existing nativeowner/currentaccount/runtime authority unchanged; no contextfakeowner fallback

**visit:** ProjectID/contextID/environment or scope-validity change must retire createform/pendingintent/result/registryselection before new submit and fence oldsuccess/errors, including A-B-A/unmount. Prefer internal keyed scope child within sameOverviewfile; avoid an effect-only stale recap window. Preserve requestbody{name,description,runtime_id}, nativekey/replay semantics within unchangedintent, no madeupenvironment payload

## Safe on-page guide

- Creating a function saves a draft; open that function and use Source to add an immutable source revision.
- Choose entry point, dependency manifest and lockfile paths that actually exist in your archive. The source manifest uses the selected runtime ID and protocol.
- Validate the runtime/manifest and source revision, then request a build. Inspect the resulting immutable version, explicitly prepare a deployment, inspect readiness and separately activate it.

No guessed filenames/versions/packagecommands/external links. No extra M07/M08 request on selection. Registryqualification is not currentworker/host/buildreadiness proof.

## Proposed isolated checks

- Mock selected qualifiedrows with different actual language/toolchain/arch/protocol/capabilities; displayonlyselected facts, escaped/wrapped; disabled/revoked omitted and cannot be syntheticallysubmitted
- Emptyregistry/missingselection/loading/querychange/staleregistry failures cannot display previousfacts or mutate
- Actual Outlet project/env recap, case-normalizedmatchingIDs; absent/null/mismatch/unknownenv no guessingor mutation; no extralist/runtime/M07/M08requests
- Project/contextenv/A-B-A/unmount during pendingcreate resets/fencesoldrecap/draft/result, never creates underwrongscope; unchangedintent samekey, changedbody/scope newkey
- Guidecontainsactual manifest field labels and distinct existing Source/build/prepare/activate steps, no fabricatedfilenames/links/workerclaims
- FreshaffectedOverview/status/legacy47/appTS afterrootfixturecoordination; no browser/network/install/provider

## Existing fixture dependency

Existing frontend/tests/functions/ui.test.tsx create tests use shared mount with optionalOutletcontext defaultundefined; newmatchingcontext guard will need ROOT-owned realistic context fixture updates for those create cases. Do not weaken scope check or create fakefallback to keep mocks green. Overview-status tests mostly list-only remain unaffected. No existingfixture changed in this plan.

## Root decisions before code

- Approve matching-context +currentqualifiedrow submit guard versus display-only; recommends guard to avoid false scopeconfirmation
- Approve keyedinner scope reset/new-env intent retirement while preserving unchangedintent replay and existingcreatebody
- Release exactOverview/newtest only afterDG04QA capturefreeze, rootowns necessary existingfixture updates

No source edits/tests/browser/network/install/provider or held/runtimeexecution. Existing parent badge is acknowledged; this adds explicit creation intent recap rather than claiming it is missing. Report submitted for rootreview; no productacceptance.
