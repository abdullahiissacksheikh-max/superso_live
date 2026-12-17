# Dashboard integration design

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Existing design evidence
E22: ProjectLayout.tsx groups workspace and platform services, supports mobile navigation/focus/inert and themes. `frontend/src/theme/index.css` tokens and ThemeContext.tsx are authoritative; CreateApiKeyModal.tsx uses dialog semantics, --bg-surface, --border-subtle, --radius-xl, --accent-primary and text/status tokens. `frontend/src/services/project.service.ts` demonstrates shared dashboard API client and envelope handling. Supplied screenshots are visual references only: dark shell, sidebar, project badge, card grids, search/filter and primary action; no live behavior inferred.

Add a Functions service nav item to project shell in a future implementation, after AI Gateway or grouped consistently by owner design review; never redesign existing services. Proposed base browser path `/dashboard/projects/:id/functions`. Relative paths in table append after `/dashboard/projects/:id`; router parameter :id refers to project, not function. No separate environment resource: always show project environment snapshot/current mismatch warning.

## Screens and API traceability
| ID | Screen | Relative route | Proposed endpoints | Workflow |
|---|---|---|---|---|
| UI01 | Functions overview/list | `/functions` | M02,M55,M57,M58 | Project/environment badge, counts derived from list/usage; searchable status list; Create action; do not invent live metrics |
| UI02 | Create Function | `/functions/new` | M01,M06,M07,M08 | Name, approved runtime and entry guidance; disabled runtimes omitted; confirm scope |
| UI03 | Function overview/details | `/functions/:functionId` | M03,M19,M25 | Active deployment, state and links to versions/builds/executions |
| UI04 | Source editor/upload/history | `/functions/:functionId/source` | M09,M10,M11,M12,M62 | Bounded editor packages same archive; download owned revision, sanitize preview; new source revision per save |
| UI05 | Build configuration/history/logs | `/functions/:functionId/builds` | M13–M18 | Locked dependencies, fixed runtime builder; build request/status/cancel/retry and bounded tail |
| UI06 | Version details | `/functions/:functionId/versions` | M19,M20 | Immutable digest/runtime/provenance; deploy selected retained version |
| UI07 | Deployments and readiness logs | `/functions/:functionId/deployments` | M24–M29,M61 | Prepare first, show readiness; explicit activation at generation; rollback creates new preparing deployment |
| UI08 | Manual execution | `/functions/:functionId/run` | M32 | JSON input, sync/async; display accepted ID or completed outcome; never bypass policy or quotas |
| UI09 | Execution history | `/functions/:functionId/executions` | M33 | Status/deployment/time filter and cursor navigation |
| UI10 | Execution detail/result | `/functions/:functionId/executions/:executionId` | M34,M35,M37,M38 | Timeline/attempts summarized, safe error/result, cancel/retry with duplicate-risk acknowledgement |
| UI11 | Live/historical execution logs | `/functions/:functionId/executions/:executionId/logs` | M36 | Sequence cursor polling; text escaping; truncation/incomplete flags; owner only |
| UI12 | Triggers and delivery history | `/functions/:functionId/triggers` | M39–M43,M47 | Later capability; disabled controls and honest unavailable state until durable producer integration |
| UI13 | Schedules | `/functions/:functionId/triggers/:triggerId/schedule` | M44–M46 | Later cron/timezone, next UTC occurrence, DST/misfire/overlap explanation |
| UI14 | Environment variables | `/functions/:functionId/configuration` | M21–M23 | Nonsecret key/value rows; editing creates full immutable configuration revision |
| UI15 | Secret references/vault metadata | `/functions/:functionId/configuration/secrets` | M21–M23,M48–M54 | Create/rotate write-only value; bind version; never reveal stored value; deploy to apply |
| UI16 | Permissions/invocation policy | `/functions/:functionId/configuration/permissions` | M21–M23 | Named resources/actions and caller/service mode; default deny; later service adapters marked unavailable |
| UI17 | Metrics/usage | `/functions/:functionId/metrics` | M57,M58 | Bounded time range, units, unknown gaps, no unmeasured latency claims |
| UI18 | Limits/retention | `/functions/settings` | M30,M31,M55,M56 | Retention scoped by function; quota project-wide; operator ceilings visible; no purchase controls |
| UI19 | Audit | `/functions/audit` | M59 | Owner action/outcome/correlation and cursor filters, no payloads |
| UI20 | Settings/disable/delete | `/functions/:functionId/settings` | M03–M05,M60 | Disable immediate admission fence; delete typed name, drain status, irreversible payload purge disclosure |


UI17 function filter requires M57/M58 `function_id` optional UUID query; absent returns project aggregate. UI18 retention M30/M31 includes selected functionId; no redundant project retention endpoint. Execution detail uses status/attempt count in M34; per-attempt full diagnostics are surfaced through structured logs (M36), not an invented separate attempts endpoint.

## Shared screen state contract (applies to every screen)
| State | Required behavior |
|---|---|
| Loading | Labeled skeleton; aria-busy; disable duplicate mutation; maintain layout and previous data if safe |
| Empty | Explain no records; context-relevant create/build/deploy action if authorized; unavailable capability never shown as empty success |
| Success | Refresh exact resource/generation; live region announces outcome; accepted202 shows pending job, not success completion |
| Error | Safe code + request ID; preserve unsaved nonsecret input; inline field errors; retry only idempotent/same-key request |
| Unauthorized |401 sign-in path;403 explain missing access without leaking resource;404 generic unavailable; disable privileged actions |
| Timeout | Show request uncertainty and execution/build ID if known; poll/retry same idempotency key; do not imply canceled |
| Disconnected | Timestamp last refresh, visible reconnect action/backoff; stop claiming log stream is live; no automatic duplicate submissions |

## Navigation and component structure
FunctionsLayout with Overview, Sources, Builds, Versions, Deployments, Executions, Triggers, Configuration, Metrics, Settings; project-level Secrets, Quotas and Audit reachable with clear project scope. FunctionsService uses shared frontend api instance, typed schemas and one idempotency key per user intent retained through retries. Proposed components: FunctionTable, RuntimePicker, SourceRevisionPanel, BuildTimeline, DeploymentActivationDialog, ExecutionOutcome, BoundedLogViewer, TriggerForm, ScheduleForm, ConfigurationRevisionEditor, SecretReferencePicker, GrantEditor and DrainOperationStatus. Use existing UI primitives/modal patterns and tokens.

Flow create → source validate → build → immutable version → config → prepare deployment → readiness → explicit activate → manual run → inspect result/logs. Draft source save never changes live deployment. Config edits create revision and require deploy to take effect; secret revocation is immediate exception. Project environment cannot be relabeled while nondeleted Functions exist: show409 FUNCTIONS_ENVIRONMENT_LOCKED with delete/drain or new-project guidance. An externally detected mismatch blocks activation/invocation and offers restore-label/new-function recovery, never an unsupported environment-move control. Generation conflict shows newer state and requires explicit re-review, never silently overwrite. Rollback dialog names artifact/config version and revoked-secret/runtime blockers. Delete confirm names function and environment, explains cancellation and data purge; future authorization remains server-side despite hidden controls.

## Accessibility and safety
Keyboard operation, focus trap/restoration, clear labels/errors, status text alongside color; both light/dark and 320px–1440px/200% zoom. Lists become stacked cards or horizontally scrollable data region without whole-page overflow. Logs use escaped text and bounded virtual window, no HTML/ANSI execution. Source viewer never executes content or loads remote dependencies in browser. Secret write field clears after submit/navigation/error requiring explicit re-entry; no localStorage/source draft caching of secret fields. Live polling pauses on hidden tabs, resumes cursor without duplicating rows. Full desired state retained server-side, no optimistic activation or delete completion.

Future T-UI covers every state on all screens, one mutation key per intent, generation conflicts, narrow themes, keyboard, escaped hostile logs/source, secret field clearing, polling disconnect/cancel and legacy nav regression. No frontend components were implemented or browser-tested by this mission.

## Final per-screen engineering cards
Canonical per-screen engineering fields are DASHBOARD_SCREEN_INVENTORY.json. Every state below is required, including later gated screens; unavailable must not look like successful empty data.

### UI01 — Functions overview/list
Route: `/functions`. API dependencies: M02,M55,M57,M58. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: FunctionTable, ProjectEnvironmentBadge. Interactions: Project/environment badge, counts derived from list/usage; searchable status list; Create action; do not invent live metrics. Validation: limit1..100, valid status/search/sort and cursor. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Functions overview/list data.
- empty: Explain no functions overview/list data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce functions overview/list outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret functions overview/list intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged functions overview/list data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate functions overview/list mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI02 — Create Function
Route: `/functions/new`. API dependencies: M01,M06,M07,M08. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: CreateFunctionDialog, RuntimePicker. Interactions: Name, approved runtime and entry guidance; disabled runtimes omitted; confirm scope. Validation: function name regex; approved RuntimeKey only. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Create Function data.
- empty: Explain no create function data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce create function outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret create function intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged create function data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate create function mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI03 — Function overview/details
Route: `/functions/:functionId`. API dependencies: M03,M19,M25. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: FunctionSummary, DeploymentBadge. Interactions: Active deployment, state and links to versions/builds/executions. Validation: no editable immutable IDs; current generation. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Function overview/details data.
- empty: Explain no function overview/details data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce function overview/details outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret function overview/details intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged function overview/details data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate function overview/details mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI04 — Source editor/upload/history
Route: `/functions/:functionId/source`. API dependencies: M09,M10,M11,M12,M62. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: SourceRevisionPanel, ArchiveUpload, BoundedEditor. Interactions: Bounded editor packages same archive; download owned revision, sanitize preview; new source revision per save. Validation: 10MiB archive,50MiB extracted,2000files; no links/traversal; safe entry/lockfile. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Source editor/upload/history data.
- empty: Explain no source editor/upload/history data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce source editor/upload/history outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret source editor/upload/history intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged source editor/upload/history data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate source editor/upload/history mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI05 — Build configuration/history/logs
Route: `/functions/:functionId/builds`. API dependencies: M13–M18. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: BuildTimeline, BuildActionBar, BoundedLogViewer. Interactions: Locked dependencies, fixed runtime builder; build request/status/cancel/retry and bounded tail. Validation: validated source, same-family qualified runtime, one build/project. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Build configuration/history/logs data.
- empty: Explain no build configuration/history/logs data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce build configuration/history/logs outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret build configuration/history/logs intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged build configuration/history/logs data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate build configuration/history/logs mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI06 — Version details
Route: `/functions/:functionId/versions`. API dependencies: M19,M20. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: VersionTable, ArtifactDigest. Interactions: Immutable digest/runtime/provenance; deploy selected retained version. Validation: retained signed artifact; digest and runtime key shown. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Version details data.
- empty: Explain no version details data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce version details outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret version details intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged version details data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate version details mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI07 — Deployments and readiness logs
Route: `/functions/:functionId/deployments`. API dependencies: M24–M29,M61. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: DeploymentTable, ActivationDialog, RollbackDialog. Interactions: Prepare first, show readiness; explicit activation at generation; rollback creates new preparing deployment. Validation: ready only activation; expected_generation; rollback target still valid. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Deployments and readiness logs data.
- empty: Explain no deployments and readiness logs data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce deployments and readiness logs outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret deployments and readiness logs intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged deployments and readiness logs data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate deployments and readiness logs mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI08 — Manual execution
Route: `/functions/:functionId/run`. API dependencies: M32. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: JsonInputEditor, InvocationOutcome. Interactions: JSON input, sync/async; display accepted ID or completed outcome; never bypass policy or quotas. Validation: finite JSON input<=256KiB, depth32; mandatory intent key; sync/async. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Manual execution data.
- empty: Explain no manual execution data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce manual execution outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret manual execution intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged manual execution data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate manual execution mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI09 — Execution history
Route: `/functions/:functionId/executions`. API dependencies: M33. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: ExecutionTable, CursorPager. Interactions: Status/deployment/time filter and cursor navigation. Validation: valid cursor/status/deployment filters; no subject leaks. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Execution history data.
- empty: Explain no execution history data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce execution history outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret execution history intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged execution history data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate execution history mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI10 — Execution detail/result
Route: `/functions/:functionId/executions/:executionId`. API dependencies: M34,M35,M37,M38. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: ExecutionTimeline, ResultViewer, CancelRetryDialog. Interactions: Timeline/attempts summarized, safe error/result, cancel/retry with duplicate-risk acknowledgement. Validation: cancel reason<=200; retry duplicate-risk acknowledgment; no stale terminal overwrite. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Execution detail/result data.
- empty: Explain no execution detail/result data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce execution detail/result outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret execution detail/result intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged execution detail/result data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate execution detail/result mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI11 — Live/historical execution logs
Route: `/functions/:functionId/executions/:executionId/logs`. API dependencies: M36. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: BoundedLogViewer, ConnectionStatus. Interactions: Sequence cursor polling; text escaping; truncation/incomplete flags; owner only. Validation: UTF-8 escaped text,64KiB chunks,1MiB stream; generation/sequence cursor. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Live/historical execution logs data.
- empty: Explain no live/historical execution logs data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce live/historical execution logs outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret live/historical execution logs intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged live/historical execution logs data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate live/historical execution logs mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI12 — Triggers and delivery history
Route: `/functions/:functionId/triggers`. API dependencies: M39–M43,M47. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: TriggerTable, TriggerForm, DeliveryTable. Interactions: Later capability; disabled controls and honest unavailable state until durable producer integration. Validation: qualified type/event/filter; signed trigger requires secret-version; revision CAS. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Triggers and delivery history data.
- empty: Explain no triggers and delivery history data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce triggers and delivery history outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret triggers and delivery history intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged triggers and delivery history data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate triggers and delivery history mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI13 — Schedules
Route: `/functions/:functionId/triggers/:triggerId/schedule`. API dependencies: M44–M46. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: ScheduleForm, OccurrencePreview. Interactions: Later cron/timezone, next UTC occurrence, DST/misfire/overlap explanation. Validation: cron/timezone valid; overlap skip/queue; misfire coalesce_latest; revision CAS. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Schedules data.
- empty: Explain no schedules data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce schedules outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret schedules intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged schedules data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate schedules mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI14 — Environment variables
Route: `/functions/:functionId/configuration`. API dependencies: M21–M23. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: ConfigurationRevisionEditor, EnvRows. Interactions: Nonsecret key/value rows; editing creates full immutable configuration revision. Validation: 50env names,4KiB/name,32KiB aggregate; no SUPERSO_. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Environment variables data.
- empty: Explain no environment variables data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce environment variables outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret environment variables intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged environment variables data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate environment variables mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI15 — Secret references/vault metadata
Route: `/functions/:functionId/configuration/secrets`. API dependencies: M21–M23,M48–M54. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: SecretReferencePicker, WriteOnlySecretDialog. Interactions: Create/rotate write-only value; bind version; never reveal stored value; deploy to apply. Validation: 20bindings;16KiB/value,64KiB aggregate; no value reads; exact usable version. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Secret references/vault metadata data.
- empty: Explain no secret references/vault metadata data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce secret references/vault metadata outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret secret references/vault metadata intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged secret references/vault metadata data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate secret references/vault metadata mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI16 — Permissions/invocation policy
Route: `/functions/:functionId/configuration/permissions`. API dependencies: M21–M23. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: GrantEditor, InvocationPolicyForm. Interactions: Named resources/actions and caller/service mode; default deny; later service adapters marked unavailable. Validation: one grant/service,20actions/resources max; approved action/resource; retry_policy safe. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Permissions/invocation policy data.
- empty: Explain no permissions/invocation policy data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce permissions/invocation policy outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret permissions/invocation policy intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged permissions/invocation policy data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate permissions/invocation policy mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI17 — Metrics/usage
Route: `/functions/:functionId/metrics`. API dependencies: M57,M58. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: UsageCharts, DateRangePicker. Interactions: Bounded time range, units, unknown gaps, no unmeasured latency claims. Validation: from/to RFC3339,max31days; function_id optional; nullable quantiles. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Metrics/usage data.
- empty: Explain no metrics/usage data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce metrics/usage outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret metrics/usage intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged metrics/usage data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate metrics/usage mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI18 — Limits/retention
Route: `/functions/settings`. API dependencies: M30,M31,M55,M56. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: QuotaForm, RetentionForm. Interactions: Retention scoped by function; quota project-wide; operator ceilings visible; no purchase controls. Validation: project-wide ceiling/counter checks; retention7..90days/2..20versions. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Limits/retention data.
- empty: Explain no limits/retention data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce limits/retention outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret limits/retention intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged limits/retention data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate limits/retention mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI19 — Audit
Route: `/functions/audit`. API dependencies: M59. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: AuditTable, CursorPager. Interactions: Owner action/outcome/correlation and cursor filters, no payloads. Validation: cursor project-bound; no payload/credential display. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Audit data.
- empty: Explain no audit data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce audit outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret audit intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged audit data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate audit mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.

### UI20 — Settings/disable/delete
Route: `/functions/:functionId/settings`. API dependencies: M03–M05,M60. Permissions: Active dashboard owner session, project ownership, parent ancestry; read or mutation-origin guard per endpoint; no client key bypass.

Components: FunctionSettings, DisableDialog, DeleteDialog, DrainOperationStatus. Interactions: Disable immediate admission fence; delete typed name, drain status, irreversible payload purge disclosure. Validation: current generation; typed function name; deletion drains; no project retention bypass. Responsive/accessibility: Existing token layout;320px stacked panels/cards, contained horizontal log/table scrolling,200%zoom; keyboard focus trap/restoration; light/dark parity.

- loading: Labeled skeleton with aria-busy; preserve safe prior Settings/disable/delete data.
- empty: Explain no settings/disable/delete data; contextual authorized action or honest capability unavailable.
- success: Refresh exact resource/generation;202 stays pending; announce settings/disable/delete outcome.
- error: Safe code/request ID; inline validation; preserve nonsecret settings/disable/delete intent.
- unauthorized: 401sign-in,403access denied,404nonrevealing; never show privileged settings/disable/delete data.
- timeout: Show uncertainty and handle; same-key retry/poll; no implicit cancellation.
- disconnected: Last-refresh timestamp; backoff/reconnect; no duplicate settings/disable/delete mutation.

Verification: T-UI, T-E2E plus API-specific fixtures.
