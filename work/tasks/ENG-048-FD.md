# ENG-048-FD — Functions dashboard production readiness (workstream C)

- Initiative: [ENG-048](ENG-048.md), workstream C (owner-directed). Follows the parity audit in [ENG-048-SF](ENG-048-SF.md).
- Status: approval. Local work is complete. Independent review has not started. The owner decides when to enable the dashboard flag, after backend acceptance.
- Owner: master integration (preparation agent, 24 December 2026). Reviewer: an independent reviewer, not yet assigned.
- Branch: `prep/functions-dashboard-release`, from `integration/final-completion` 22bcedc. Not pushed.
- Target environment: local only. No production, staging, SSH, deployment, push, publication, migration or provider call.
- File ownership: `frontend/src/components/functions/shared.tsx`, `frontend/src/pages/projects/functions/panels/LifecyclePanels.tsx`, `frontend/src/types/api-key.types.ts`, the two API key modals (a one-line change each), `frontend/package.json` (scripts only), new `frontend/tests/functions/{error-guidance.test.tsx,accessibility.test.tsx,run-all.mjs}`, the Functions test README, `docs/services/functions.md` and this record.
- Impact: backend none. JS SDK none. Flutter SDK none. JS skill none. Flutter skill none. The wire contract is unchanged.

## Acceptance criteria

| # | Criterion | Result |
|---|---|---|
| A1 | Document the exact enablement switch for the dashboard and the backend | Done. See [Functions service: production enablement](../../docs/services/functions.md#production-enablement-switch--24-december-2026) |
| A2 | Functions stays hidden while disabled, with no broken navigation entry | PASS (local). Details below |
| A3 | Navigation, routes, owner gating, API integration, all states and the full lifecycle UI | PASS (mocked). One defect fixed, one gap closed |
| A4 | Map the 503 "Functions service unavailable" and observer-pending states to clear guidance | PASS (mocked) |
| A5 | `npm ci`, the tests, `npm run build` with the flag on and off, `npx tsc -b`, and an accessibility check | PASS (local) |

## Findings and changes

1. **Defect: raw backend errors were shown to the user.** `problem()` showed `SERVICE_UNAVAILABLE: Functions service unavailable` as raw text. The backend returns this 503 whenever an authority it needs is unconfirmed. Examples are an unqualified runtime or worker, missing custody, and activation of a deployment whose readiness has not been confirmed (`persistence.ErrNotReady` maps to `ErrUnavailable` and then to 503, in `control/activation.go`). The owner now sees guidance, with the server text kept as a reference and the request ID still shown. The following are mapped by backend code:
   - `SERVICE_UNAVAILABLE`
   - `RUNTIME_UNSUPPORTED` (422)
   - `RESULT_NOT_READY` (409). This was previously shown as a revision conflict, which was misleading.
   - `RESULT_EXPIRED` (410)
   - `QUOTA_EXCEEDED` (429)
   - `RATE_LIMIT_EXCEEDED` and `RATE_LIMITED` (429)

   Two other cases are also mapped:
   - A router 404 (`Cannot GET …`, code `ERROR`) means the Functions routes are not mounted on this server. It now reads "Functions is not enabled on this server". A Functions `NOT_FOUND` keeps its existing text.
   - Axios failures with no response (`ERR_NETWORK`, `ECONNABORTED`, `ETIMEDOUT`) and Axios' own generic 502/503/504 message now show reconnect or unavailable guidance. Other raw messages are unchanged, so the reviewed raw-error/request-ID contract (`observed-raw-error-display`) still holds. Other 503 codes keep their existing `CODE: message` form.
2. **Observer-pending state.** A deployment in `preparing` now shows a "Readiness pending" note. The note says the server has not yet confirmed readiness, that worker readiness or the deployment review may still be running, and that activation appears once the state is `ready`. The Activate button is still offered only for `ready`.
3. **Gap: Functions was visible while disabled.** The API key create/edit modals offered the `functions:invoke` and `functions:read-execution` scopes even with `VITE_FUNCTIONS_ENABLED` off. `offeredPermissions()` now hides them while the flag is off. The edit modal still shows a scope that the key already holds, and hidden scopes are never removed from a key. The backend policy is unchanged.
4. **Disabled build verified.** With the flag off (or unset, which is the default), the bundle has no Functions nav label, routes, pages or guidance strings. Searches of the built assets for the overview, workspace, readiness and guidance strings all return 0. A direct visit to `/dashboard/projects/:id/functions` falls through to the existing `*` redirect. The only Functions string left is the API key permission constant, which existing keys still need.
5. **Owner gating.** The backend scopes every owner route to `projects.developer_id = admin_id` (for example in `control/activation.go`). A non-owner therefore gets `404 NOT_FOUND`, which the UI shows as "This Functions resource is unavailable". A browser-origin or execution denial (403) shows the permission message, and 401 shows a sign-in link. No client-side role check is needed or added.
6. **Suites wired.** `npm run test:functions` (`tests/functions/run-all.mjs`) runs every Functions UI entry and every `tests/api-client` suite, and fails on any failure. It needs `UI_TOOLS` (jsdom 25, esbuild 0.25 and axe-core 4, which are not project dependencies).

## Test evidence (local, 24 December 2026)

- `npm ci`: pass. 4 audit advisories are present in the existing lockfile: vite 8.0.0–8.1.6 (dev server, critical), react-router/react-router-dom 7.11–7.18.3 (high) and axios (high, corrected by the independent review). This branch does not change them. They are patched on `prep/dashboard-deps-advisory` (34d073e, built on this branch): react-router 7.18.5, vite 8.1.7, axios 1.22.0.
- Baseline before the changes: 228/228 Functions plus 39/39 api-client, 0 fail.
- `npm run test:functions` after the changes: 36 entries, **300 pass, 0 fail, 0 skipped**. That is 228 existing, 9 new error/readiness/permission cases, 24 new axe screens and 39 api-client.
- Mutation check: disabling the `SERVICE_UNAVAILABLE` mapping and the readiness note makes 4 of the 9 new cases fail.
- Unchanged neighbours: API key UI 22/22, dashboard accessibility suite 4/4, `apiKeyForm` 8/8.
- `npx tsc -b`: no errors.
- `npm run build`: pass with `VITE_FUNCTIONS_ENABLED=false`, with the flag unset, and with `VITE_FUNCTIONS_ENABLED=true VITE_FUNCTIONS_TRIGGER_MUTATIONS=false`. There is only the existing chunk-size warning. The bundle string checks are described above.
- Accessibility: axe-core 4.14.1 under jsdom on all 24 Functions screens (overview, create, settings, project audit/secrets/metrics, and the 18 function workspace routes). There were 0 violations, and every input, select and textarea has a label. A probe (an unlabelled input plus an empty button) confirmed that axe catches both on every screen. Colour contrast, zoom, 320–1440 px layout and visual focus cannot be checked under jsdom and remain manual.
- These are mocked local results. They are not browser, live-backend or stage acceptance.

## Remaining gaps (not code defects found here)

- Backend acceptance for production (M2/M4, F2/F3 in ENG-048). Enabling the flag before that only produces the guided 503 or not-enabled states.
- A real browser pass against a live or staging backend: create → upload → validate → build → version → configure → prepare → activate → invoke → result → logs. This includes keyboard and modal focus, theme, zoom and 320–1440 px.
- The dashboard-wide dependency advisories (vite, react-router, axios) are fixed on the separate branch `prep/dashboard-deps-advisory` (34d073e). That branch needs its own review and merge.
- Trigger mutations stay off (`VITE_FUNCTIONS_TRIGGER_MUTATIONS`) until ingress and scheduling are qualified. Finding DG10-R01 is still unresolved (see the Functions test README).
- Independent review of this branch.

## Independent review follow-up (25 December 2026)

Independent review of 263bab2 and 60eb89c returned APPROVE WITH NITS for both commits. All nits are applied in new commits:
- The `isAxiosError` import is now at the top of the file.
- `RESULT_NOT_READY` and `RESULT_EXPIRED` keep the server reference, like the other codes.
- The generic gateway guidance now includes the HTTP status, for example `(HTTP 502)`.
- The test compares strings with `equal`.
- The service doc wording about scopes for new keys is corrected.
- The axios advisory severity is corrected.
- The README `UI_TOOLS` path now points at a scratch install.

Two test failures that predate this branch are also fixed:
- **Auth UI "SMS limits".** The failure came from the test environment, not the product. jsdom 25's selector engine (nwsapi 2.2.28) returns null for `button[aria-label="Remove prefix +252"]` because of the `+`, so the test now uses an exact `getAttribute` match and an explicit existence assert. The component is unchanged. Auth UI now passes 23/23.
- **`tests/analytics/navigation.test.ts`.** The test now asserts that the Functions entry exists only inside the `VITE_FUNCTIONS_ENABLED === 'true'` spread, that it appears exactly once, that it is first, and that there is no unconditional copy. The full exact list of the remaining labels is unchanged. A mutation that makes the entry unconditional fails the test. The suite passes 4/4, and analyticsModel passes 6/6.
