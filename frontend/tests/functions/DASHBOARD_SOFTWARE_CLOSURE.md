# Dashboard software closure review

This is local software/static review of the existing20 workflows, not browser, backend, Development/Staging or complete20×7-state acceptance. The OS_PERMISSION browser hold remains; no browser/alternative-browser launch, install, account sign-in, provider, worker, migration or deployment was attempted. React/router/jsdom tests use mocked service responses and the existing runner.

## Confirmed defects and corrections

- DUI01, UI05/UI06/UI07: Inspect build/version/deployment directly awaited GET then setSelected. A slower earlier A response replaced later-selected B; a late earlier error also polluted the current view. Six deferred-response/rejection reproductions failed on the old code. Selection now owns project/function/environment/ID; keyed useResource passes AbortSignal, shows loading/error/reconnect, rejects mismatched returned ancestry and loads logs only after valid metadata. Tests include cross-project/function navigation and current errors.
- DUI02, paginated histories: Refresh/Reconnect retained a rejected page2 cursor while the first-page control was inside hidden success content. Three reproductions failed on the old code. History-only recovery now resets cursor to undefined and advances the read generation, preserving the parent filter/scope. Tests cover both recovery controls, same state filter and late in-flight old-page response.
- DUI03, UI15/UI20: concurrent operation refreshes directly setOperation, so older pending/error could replace later terminal metadata. Four reproductions failed on the old code. The new owned OperationStatus uses the real accepted receipt as a clearly labeled seed with no automatic GET/poll, and scopes explicit reads to receipt/project/environment/kind/resource ID. Refresh/Reconnect retire older generations with AbortSignal. Known receipt and returned ancestry are checked. Secret target/environment are captured from known metadata rather than inferred from a later GET. Tests cover both workflow races, late errors, changed receipts/navigation, reconnect and wrong resource.

Only Functions-owned components/panels/tests changed; existing API client/service/router/API-key/backend/SDK and shared modal implementation were not edited. Shared shared.tsx changes are confined to History cursor recovery. Accepted execution/build/deployment/deletion metadata is not completion proof. No fake logs, metrics or drain evidence is introduced.

## Progressive UI01–UI20 mapping

| Workflow | Existing implementation inspected | Software finding / boundary |
|---|---|---|
| UI01 list | FunctionsOverview; owner list/search/runtime catalog | Existing abort/generation reads and create-visit fencing inspected. No API expansion; live tenant/browser acceptance remains open. |
| UI02 create | FunctionsOverview inline create | Existing one-intent idempotency and pending-create tests retained; qualified runtime required; no optimistic deployment. |
| UI03 details | FunctionsWorkspace | Scoped resource and immutable environment mismatch block mutation panels; existing mocked test retained. |
| UI04 source | LifecyclePanels SourcesPanel +sourceArchive | Bounded local ZIP/manifest; no code execution/import/provider; existing exact-path/CRC/duplicate tests retained. |
| UI05 builds | LifecyclePanels BuildsPanel | DUI01 fixed; queue/cancel/retry stay existing API and accepted-state semantics. |
| UI06 versions | LifecyclePanels VersionsPanel | DUI01 fixed; immutable version GET keyed by selected ID. |
| UI07 deployment | LifecyclePanels DeploymentsPanel | DUI01 fixed; readiness logs follow validated selection; existing displayed generation/activation confirmation test retained. |
| UI08 manual run | ExecutionPanels RunPanel | Existing finite/depth/unsafe-integer validation, sync accepted/completed discrimination and uncertain same-key retry retained. |
| UI09 history | ExecutionPanels ExecutionsPanel +History | DUI02 fixed while preserving state filter. Deployment/time filters require M33 contract decision; no unsupported queries added. |
| UI10 result | ExecutionPanels ExecutionDetailPanel | Existing terminal-result/cancel/retry calls and explicit side-effect warning inspected; no invented receipt or execution completion. |
| UI11 logs | shared Logs | Bounded escaped historical pages, opaque cursors and duplicate per-lease sequences retained. No live stream/polling claim. |
| UI12 triggers | OperationsPanels TriggersPanel | Metadata remains readable; mutations default gated pending producer/ingress qualification. DUI02 applies to history. |
| UI13 schedules | OperationsPanels SchedulePanel | Current revision/cron/timezone/overlap wire contract; gated mutations, server due time, no local fabricated schedule result. |
| UI14 environment | ConfigurationPanels ConfigurationPanel | Complete immutable revision editor, explicit noninheritance; no hidden live edit. Server remains deep authority/validation. |
| UI15 secrets | ConfigurationPanels SecretsPanel | DUI03 fixed; password value clearing/submission/navigation/hash visit tests preserved. Only secret version metadata is read. |
| UI16 grants | ConfigurationPanels ConfigurationPanel permissions | Existing explicit grants/key IDs/invocation policy and denied unqualified actions retained; no Auth candidate registration in UI. |
| UI17 metrics | OperationsPanels MetricsPanel | Actual API values; null latency is unavailable, not zero. Validated range; no fake telemetry/provider. |
| UI18 limits | ProjectSettings +ProjectQuotas/FunctionRetention | Existing project quota vs function retention, current revision and scoped picker tests retained. DUI02 applies to history. |
| UI19 audit | OperationsPanels AuditPanel | Owner audit metadata/read-only; no new endpoint or sensitive secret value. DUI02 applies. |
| UI20 settings | OperationsPanels SettingsPanel | DUI03 fixed; exact name/environment/generation and pending drain semantics retained. Physical purge remains backend-qualified. |

Shared dialog/accessibility hook was inspected read-only: it captures/restores focus and traps Tab/Escape, with callback refs. DUI04: accepted deletion disables/removes its prior trigger, so root approved a domain-only focusOnReceipt transition. OperationStatus focuses its own heading once per new accepted receipt; manual GET/data updates do not refocus, and retired tenant requests cannot steal focus. Mocked DOM tests exercise the existing Modal input/confirmation flow and focus a real element; browser keyboard/theme/responsive/zoom acceptance remains pending. The shared modal/hook is unchanged.

## Remaining exact contract/acceptance gaps

- Shared ApiError exposes code/status/message but no request-ID field; do not fabricate a request ID or edit the shared client without coordinated release.
- M33 deployment/time history filters have no currently supported frontend/backend query contract; no guessed parameters.
- UI11 is explicitly historical/manual refresh, not a qualified live delivery transport.
- Trigger/schedule mutation qualification and real host/producer/ingress remain separate from readable metadata/software UI.
- Complete20×7 states, real tenant/session integration, light/dark,320px–1440px,200%zoom and real keyboard/device/browser verification remain open. Mocked focus/navigation tests do not lift OS_PERMISSION.
- Independent review/source freeze is mandatory before software-slice approval. Prior evidence remains historical; final same-source results belong to this task's own capture.
