# Remaining Functions dashboard software gaps

Read-only candidate inventory, 2026-12-12. All20 canonical workflows mapped below; this is not20 acceptance passes. Current controls were checked against chapter12, exact OpenAPI/endpoint inventory, actual frontend owner methods and targeted current backend M02/M59 validation/query contracts. No tests, server, provider or held scope inspected/executed.

| Workflow | Actual UI | Remaining software note |
|---|---|---|
| UI01 | Search, create, cursor Load more; parent ProjectLayout environment badge exists | DG01,DG03; no totals/usage overview cards |
| UI02 | Draft create, qualified runtime select, disabled runtimes excluded | DG08; per-runtime guidance/scope confirmation can improve |
| UI03 | State/env/generation/runtime/active deployment and lifecycle links | No missing core control confirmed in this pass |
| UI04 | ZIP/editor save, runtime/source validate, immutable history/download | DG03 direct download failure path; no unsafe archive preview required |
| UI05 | Build request, inspect, cancel, retry acknowledgement and historical logs | No missing core control confirmed; no claimed live tail |
| UI06 | Immutable history/current version inspection | DG04 selected-version deployment handoff absent |
| UI07 | Prepare/config IDs, current details/logs, cancel, explicit-generation activation/rollback | No missing core mutation confirmed; manual IDs remain intentional |
| UI08 | Bounded JSON, sync/async and accepted/completed outcome | No missing core control confirmed |
| UI09 | Status/deployment/exact UTC time filters and cursor/refresh recovery | Recent scoped QA passed; preserve frozen implementation, no rerun |
| UI10 | Metadata/attempt count, result, cancel, duplicate-risk retry | DG03 direct result-read loses ID; no invented attempts endpoint |
| UI11 | Escaped bounded historical pages, complete/truncated flags, refresh/cursor | DG09 polling/follow remains software work, with cursor semantics dependency |
| UI12 | Read/create-disabled/update-enabled/delivery history under mutation flag | DG10 delete control absent; mutation qualification stays gated |
| UI13 | Read/load cron/timezone/revision, overlap/misfire explanation and gated save | DG10 schedule removal absent; qualification stays gated |
| UI14 | Full immutable JSON env/ref/grant configuration editor and history | DG05 load existing full revision / structured nonsecret rows |
| UI15 | Write-only create/rotate, version metadata/revoke/delete operation | Existing controls present; DG05 easier reference binding remains larger follow-up |
| UI16 | Grant JSON, invocation mode/key/rate/limits, explicit unqualified-action note | Structured action/resource chooser needs exact qualification inventory; no candidate action exposure implied |
| UI17 | Time range, usage values, hourly observed table/null quantiles | DG06 exact date validation and explicit resource units/semantics |
| UI18 | Project quota edit/current draft load, paged function retention selection | Existing controls present; actual cleanup/OP evidence separate |
| UI19 | Owner action/outcome/actor/resource/correlation and cursor pages | DG02 existing query filters missing |
| UI20 | Description, enable/disable, typed delete/drain disclosure and operation receipt | No missing core control confirmed |

## Recommended smallest next slices

DG01 overview status filtering is immediately contract-ready: M02/current service/backend already bind exact known status to signed cursor. DG02 audit filtering is independent and also supported today: status means outcome, search means action/audit-ID substring; no actor/request/time query should be invented. Each should have its own exact source release and new mocked tests before implementation. Existing environment badge in ProjectLayout is present; do not recreate it based on stale gap prose.

## DG01 — Overview function-status filter

Actual gap: FunctionsOverview only sends search/limit/cursor; no status control despite existing M02 option

Existing contract: M02 GET /api/v1/projects/{projectId}/functions; functionsService.list FunctionFilters.status; native ListOptions allows draft/enabled/disabled/deleting/deleted and cursor binds status

Smallest proposal: Immediate labeled All states + exact native enum; include status in initial and Load more queries; clear cursor/list and abort/fence prior page when status/search/project changes; no new totals claim

Files for future release: frontend/src/pages/projects/functions/FunctionsOverview.tsx; NEW frontend/tests/functions/overview-status.test.tsx.

Checks: record actual mocked list queries/page2/status transitions; no newfilter+oldcursor; load-more late reply fence; empty/error/scope A-B-A and create-intent compatibility; affected existing mocked suites/appTS.

Dependencies: Exact source release only; no backend/SDK/host dependency.

## DG02 — Audit existing outcome/search/sort filters

Actual gap: AuditPanel calls svc.audit(p,{cursor}) only

Existing contract: M59 GET /api/v1/projects/{projectId}/functions/audit; existing status exact outcome string<=32Unicode codepoints; search<=100 codepoints means action substring OR audit UUID substring; sort created_at/-created_at; signed cursor binds all. No actor/resource/time filter declared

Smallest proposal: Bounded text outcome filter (no invented enum), clearly labeled action-or-audit-ID search, order selector, atomic apply/reset and History scope binding. Do not label search as actor/resource/request-ID. Current env comes from project; no cross-env selector

Files for future release: frontend/src/pages/projects/functions/panels/OperationsPanels.tsx; NEW frontend/tests/functions/audit-filters.test.tsx.

Checks: mock exact status/search/sort wire keys; cursor reset/refresh filters preserved; Unicode codepoint bounds/noNUL/duplicates not generated; scope/late abort/error/request-ID behavior.

Dependencies: Exact source release; existing backend route/cursor semantics already implement fields.

## DG03 — Remaining local error paths discard validated request IDs

Actual gap: Overview catches keep e.message; SourcesPanel.download passes e.message to manual string setter; result read uses action.setError(String(e)). Shared hook captures IDs only when it owns the ApiError catch

Existing contract: Existing additive ApiError.requestId validated transport and local escaped display; no new producer/fallback

Smallest proposal: Separate narrow scopes per local component: preserve actual instanceof ApiError optional ID under existing request/scope fencing, clear on next/success/manual error; no raw details or generated/audit/result-ID fallback. Do not silently expand shared hook setter

Files for future release: frontend/src/pages/projects/functions/FunctionsOverview.tsx; frontend/src/pages/projects/functions/panels/LifecyclePanels.tsx (separate source-download scope); frontend/src/pages/projects/functions/panels/ExecutionPanels.tsx (separate terminal-result scope); NEW targeted mocked tests.

Checks: actual ApiError vs lookalike/no-ID; late-scope error cannot display old ID; existing messages/auth/retry behavior unchanged; fresh applicable request-ID regressions/appTS.

Dependencies: Frozen shared hooks and M33 sources require explicit coordinated release for any touched panel; no backend change.

## DG04 — Prepare deployment from selected retained version

Actual gap: Version list/current inspection exists, but no selected-version handoff; preparation requires manually copied ID

Existing contract: M19/M20 read retained version metadata; existing M24 POST .../deployments with version_id/configuration_id via svc.prepareDeployment

Smallest proposal: A local router-state handoff or within-tab draft-only selection after current version ancestry is checked; visible selected version ID, user supplies configuration and explicitly submits Prepare. No auto activation/preparation, no API query field or endpoint

Files for future release: frontend/src/pages/projects/functions/panels/LifecyclePanels.tsx; NEW frontend/tests/functions/version-prepare-handoff.test.tsx.

Checks: M20/selected row sameproject/env/function/id fencing; wrong/stale route state ignored; prefill is not mutation; explicit prepare exact original ID/config; navigation/reset + duplicate-intent guards.

Dependencies: Root chooses UI-local handoff convention and releases frozen lifecycle panel; no private artifact proof lookup.

## DG05 — Load complete configuration revision as editable draft

Actual gap: Configuration history renders JsonValue only; editor always starts empty/default; no Load revision action or structured env rows

Existing contract: M22 already returns complete Configuration including env/ref/grant/limits/invocation/retry fields; existing create M21 takes complete revision; omission does not inherit. Existing service lacks M23 single-get helper, so do not pretend it exists

Smallest proposal: Load complete currently visible M22 row into unsaved draft, validate same scope and announce no deployment change. Must preserve ALL returned fields; current editor hardcodes safe retry_policy none/1/none, so explicitly resolve full retry preservation/read-only display or deny unsupported loads before code. Never partial-load and silently erase policy

Files for future release: frontend/src/pages/projects/functions/panels/ConfigurationPanels.tsx; NEW frontend/tests/functions/configuration-draft.test.tsx.

Checks: complete roundtrip with omitted-key disclosure; no auto submit/deploy; fullfield preservation incl retry; scope/reset/stale row denial; no secret value extraction; metadata refs only.

Dependencies: Root engineering decision for complete retry-policy draft handling; current unqualified action catalogue must not be exposed by structured editor.

## DG06 — Metrics exact calendar validation and resource-unit explanation

Actual gap: MetricsPanel uses Date.parse/new Date(...).toISOString (milliseconds) and generic key labels; explicit calendar/nanosecond validation is absent

Existing contract: M57/M58 RFC3339 range max31days/function_id and actual returned from/to/usage units/hourly observed nullable quantiles; do not copy M33 no-cap policy

Smallest proposal: Separate strict supported UTC input policy preserving exact precision, reject invalid calendar instead of Date.parse normalization; enforce metrics31day bound exactly, keep DB authoritative time/coverage errors. Label cpu_ms and memory_mib_ms unambiguously; explain storage_bytes according to approved actual charged-byte interval contract, never current gauge/provider invoice

Files for future release: frontend/src/pages/projects/functions/panels/OperationsPanels.tsx; NEW frontend/tests/functions/metrics-range-units.test.tsx.

Checks: invalid date/offset policy/fraction/order/span boundaries; function filter and exact bounds retained; zero vs unavailable preserved; unit labels/coverage503/error correlation; no client-generated zeros.

Dependencies: Targeted actual M57 native semantic document check before wording; no analytics DB tests or host dependency needed for UI tests.

## DG08 — Create runtime guidance and explicit scope recap

Actual gap: Qualified runtime dropdown exists, but selected runtime guidance/entry guidance/scope recap are sparse

Existing contract: M06 registry and FunctionRuntime already expose language/toolchain/arch/protocol/capabilities; M07 exists via svc.runtime but no need extra fetch to display fields already loaded

Smallest proposal: Show actual selected registry facts and safe source-entry/lockfile workflow link; explicit current parent project/environment recap. No guessed entry filenames/version/install commands; do not claim inherited shell environment badge is absent

Files for future release: frontend/src/pages/projects/functions/FunctionsOverview.tsx; NEW focused create guidance mock tests.

Checks: only actual selected qualified registry facts; no disabled runtime selection; missing context honest; existing create/idempotent/body unchanged.

Dependencies: Coordinate with DG01/DG03 overview ownership; project shell already has environment badge.

## DG09 — Explicit bounded log refresh/follow software

Actual gap: Logs explicitly offers historical pages/manual refresh, no sequence polling/follow mode

Existing contract: M36 plus build/readiness log routes; canonical generation/sequence opaque cursor, current line sequence may repeat across leases; no invented websocket or dedup identity

Smallest proposal: First separately verify public cursor continuation at open end and bounded restart semantics. Candidate UI can poll/replace bounded historical page with clear status/stop/visibility abort; do not silently append/dedupe by sequence or claim durable stream. No implementation release in this report

Files for future release: frontend/src/components/functions/shared.tsx (currently frozen; separate release required); NEW bounded-log-refresh mocked tests.

Checks: fake timers only, bounded requests/backoff/stop/unmount; generation repeats preserved; no newframe/provider; no stale tenant data; incomplete/truncated flags retained.

Dependencies: Exact public log cursor contract decision; no native/worker held source/output lookup or real execution logs.

## DG10 — Gated trigger/schedule removal controls

Actual gap: Existing service deleteTrigger/deleteSchedule methods are not used by panels

Existing contract: M43 DELETE .../triggers/{triggerId}; M46 DELETE .../triggers/{triggerId}/schedule; existing idempotency key headers, actual accepted shape

Smallest proposal: Only after root validates mutation qualification gate: destructive acknowledgement and same-intent retry using existing methods; keep default mutation flag disabled and read history available. This report does not enable producers/scheduling

Files for future release: frontend/src/pages/projects/functions/panels/OperationsPanels.tsx; NEW gated trigger/schedule removal tests.

Checks: gatefalse no mutation even eventdispatch; exact scoped method/key; unknown outcome retained; refresh/currentrevision and navigation/reset.

Dependencies: Separate current producer/ingress/scheduler software qualification, not solely host/KVM; no activation in this task.

## Boundaries and review

No missing control above authorizes existing frozen-source edits. Frozen M33/UI/request-ID/shared panels need exact coordinated release. No new endpoints/SDK methods or dynamic service-action inventories are invented. Later service/action policy/trigger activation is separately qualified software work; none is collapsed into an external host blocker. UI11 needs explicit cursor-semantic review rather than worker/native/held output lookup. Full configuration loading needs complete policy preservation, not a shortcut that silently replaces retry settings. Browser responsive/keyboard/theme/device, live Development/Staging workflows and native runtime qualification remain open separately.

Report status: approval requested from root/independent reviewer. No product implementation or acceptance inferred.
