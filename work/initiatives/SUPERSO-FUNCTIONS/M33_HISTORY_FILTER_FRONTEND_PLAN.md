# UI09 M33 filter frontend plan

Source-only proposal; backend8-file scope remains frozen under QA. No frontend implementation release yet.

## Actual interfaces

`ExecutionsPanel` in `frontend/src/pages/projects/functions/panels/ExecutionPanels.tsx` accepts existing PanelProps `{projectId,value:FunctionDefinition,changed}`. It currently has an immediately applied status select. It calls only `svc.executions(p,f.id,{cursor,status?},signal)` and renders actual returned deployment IDs. No deployment list is already loaded here.

`History` in `frontend/src/components/functions/shared.tsx` accepts scope/title/load/render/children/refresh. It owns cursor position tagged by scope; a changed scope immediately derives cursor undefined before requesting, and useResource keys/AbortController suppress prior replies. Refresh/Reconnect fetch first page and preserve caller filters. It has generic empty text `No records have been returned.`; no custom empty-message prop. This shared component is frozen after request-ID display and is NOT proposed for edit.

`frontend/src/services/functions.service.ts`: owner `executions` currently accepts broad FunctionsQuery. Its from/to fields preexist for other APIs, but deployment_id does not. Propose a narrow exported `FunctionsExecutionFilters = FunctionFilters & {deployment_id?:string;from?:string;to?:string}` used only by executions, not broadening FunctionsQuery for unrelated methods. Actual owner route and abort signal unchanged; no SDK method.

## Smallest control/state proposal

Release only ExecutionPanels.tsx, functions.service.ts narrow type/signature, and NEW `frontend/tests/functions/execution-history-filters.test.tsx`. Any pure validation helper stays inside the released panel module with a named export for direct unit cases; no global UIKit/shared transport/request-ID/backend edit.

Keep existing status select immediately applied for compatibility. Add labeled optional text inputs: `Deployment ID`, `From (UTC, inclusive)`, `To (UTC, exclusive)`, an `Apply deployment and time filters` submit button, and `Reset deployment and time filters` button. No fabricated dropdown/options, no extra network deployment load or assumed active deployment. Tell user ID must belong to this function; server remains ancestry authority. Applying the three added values is atomic; invalid drafts leave previous applied values and current page unchanged. Reset clears all three drafts/applied values/error atomically, preserves existing status. Applying/resetting increments a filter visit revision even if values compare equal, so it always fetches first page.

Recommended time-input subset: explicit RFC3339 UTC-Z text (`YYYY-MM-DDTHH:mm:ss[.1..9 digits]Z`), no datetime-local/localtime or Date.parse normalization. Validate actual calendar day/leap year/hour/minute/second/year1..9999 and <=9 fraction digits, paired nonempty values and exact from<to via padded nanosecond lexicographic UTC ordering. Reject derived ceiling overflow at maximum timestamp. Preserve exact valid UTC fractions (or canonicalize trailing zeroes only as explicitly chosen); never collapse nanos to milliseconds. No31day limit/default/future restriction. The backend continues accepting valid numeric offsets; UTC-Z UI is a clearly labeled supported subset. Root may choose full numeric-offset UI input before source release; do not silently reinterpret it.

Canonical nonzero36-character hyphenated deployment UUID, case-insensitive input normalized lowercase; no trim of invalid surrounding text. No generated/current-deployment fallback. Empty added filters omit query keys.

Place draft/applied state in an internal panel component keyed by `{projectId,functionId,environment}`. This is stronger than an effect reset: render remount clears all prior status/deployment/date/error state BEFORE first new-scope request and prevents A→B→A draft resurrection. Parent panel wrapper keeps external export/interface unchanged. Existing History receives a stable serialized tuple of tenant/function/env/status/applied deployment/from/to/filter-visit revision as scope. Changes derive cursor undefined immediately; never send new filters with old cursor. Current scope controls/summary use effective state only. Old requests abort and cannot replace current data.

Preserve Link rendering, status values, refresh/reconnect, existing theme inputs/buttons, alert role for inline validation; no new focus stealing/modal. Existing request-ID error alert remains through History unchanged. Add applied-filter summary/help: `Only executions matching the applied filters are listed. Times filter admission (created_at), from inclusive to exclusive.` The existing generic empty text then truthfully means no matching rows returned; do not claim executions never existed/ran or invent retention reason. If root requires conditional custom `No executions match these filters`, that needs a separately released minimal optional History.emptyMessage prop; not hidden inside this proposal.

## Scoped future verification after release

Mock actual svc.executions query/signal calls under existing jsdom harness. Cases: initial omission; draft edits issue no requests; status still immediately applies; validated apply first page from page2; same-value apply first page; reset added fields while retaining status; paired/exact invalid calendar/precision/order/UUID inline errors do not apply; nanosecond distinction/long-range/future accepted; uppercase UUID normalization; no unsafe HTML interpretation; filtered summary/empty generic wording; refresh/Reconnect preserve filters; project/function/env immediate clearing including A→B→A; late page/draft responses aborted/ignored. Existing affected47author/11reviewer and7request-ID display tests plus appTS, no browser/network/install. Root independently reviews new source; no actual live/platform proof inferred.

## Root release and author freeze

Root approved the exact3-file release after backend functional review: UTC-Z input subset/manual exact validation; immediate status; atomic added-filter Apply and `Clear deployment/time` preserving status; keyed project/function/environment inner state; existing generic empty plus applied-range summary. Those earlier proposed decisions are resolved. Shared request-ID/transport and backend/canonical files remain outside this UI release.

Author implementation is frozen in `.run/functions/m33-history-filter-ui-author/frozen-source.json`. New7mocked tests plus existing47author/11reviewer/7request-ID tests:72pass,0fail/skip. App TypeScript passed with owned output. No browser/network/install/API/backend/SDK operation. Scoped independent review remains required; no complete UI09/stage/platform claim.
