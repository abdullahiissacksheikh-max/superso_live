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

## Browser acceptance against a local mock (25 December 2026)

- Branch `prep/functions-dashboard-acceptance`, from `integration/final-completion` c272276. Later commits on that branch (to 5226977) change only `work/tasks/ENG-048.md`, so these frontend results still apply. Not pushed.
- Scope: the deferred "browser acceptance: navigation, permissions, feature flags, API compatibility". Local only. No server, backend, staging, credentials, provider call, deployment or push.
- File ownership: `frontend/src/pages/projects/projects/ProjectLayout.tsx` (one icon entry), `frontend/tests/analytics/navigation.test.ts`, new `frontend/tests/functions/browser-acceptance/{mock-api.mjs,run.mjs,preview.config.mjs}`, the Functions test README, `docs/services/functions.md` (status line) and this section.
- Impact: backend none. JS SDK none. Flutter SDK none. JS skill none. Flutter skill none. The wire contract is unchanged.

### Method

1. `npm ci` (0 vulnerabilities reported), then `npm run test:functions` (UI_TOOLS = scratch jsdom 25, esbuild 0.25, axe-core 4): **36 entries, 300 pass, 0 fail, 0 skipped**, before and after the fix. Neighbours: `tests/analytics/navigation.test.ts` 4/4 before, 5/5 after; API key UI 22/22. `npx tsc -b`: clean. There is no `npm test` script.
2. Two production builds (recipe below), each copied to a scratch dist, and a manifest SHA recorded for each.
3. Headless Chromium (Playwright 1.66.1, chromium-headless-shell installed into a scratch `PLAYWRIGHT_BROWSERS_PATH`; no global or project dependency change) drove `vite preview` of each dist. `/api/v1` was proxied to `tests/functions/browser-acceptance/mock-api.mjs`. The mock returns `{success,data}` envelopes shaped from the generated wire types in `frontend/src/services/functions.service.ts` (function, runtime, source, build, version, configuration, deployments `active` and `preparing`, invocation outcome `completed`, execution, result and log pages), plus `/session`, `/admin/login` (fake token), `/admin/me`, `/projects` and `/projects/:id`. A control route switches every Functions route to 401, 403, 503 `SERVICE_UNAVAILABLE` or a router 404 (`Cannot GET`, code `ERROR`). The only unstubbed call was `GET /website-settings/login` (login page branding, which falls back to defaults). There were no page errors.
4. Screenshots and `results.json` are in `frontend/functions-acceptance.local/` (matched by the existing `*.local` ignore rule; not committed). How to rerun is in the [Functions test README](../../frontend/tests/functions/README.md#browser-acceptance-against-a-local-mock-25-december-2026).

### Results (final run, 31/31 PASS)

| # | Step | Result |
|---|---|---|
| 1 | Flag on: login (mocked) → `/dashboard` | PASS |
| 2 | Project page (`/overview`) shows project and the Functions service card | PASS |
| 3 | Functions entry in the sidebar | PASS |
| 4 | Functions sidebar entry has its icon | PASS after fix (defect D1) |
| 5 | Sidebar → functions list shows `hello-world` | PASS |
| 6 | Create function: form, runtime registry facts, submit → "Created created-fn." | PASS |
| 7 | Function detail overview and the workflow tab bar | PASS |
| 8–13 | Tabs Source, Builds, Versions, Configuration, Deployments, Executions each load their record | PASS |
| 14 | `preparing` deployment shows "Readiness pending" | PASS |
| 15 | Run tab: JSON input → Invoke function → "Execution completed" with output | PASS |
| 16 | Execution detail → Retrieve terminal result shows output | PASS |
| 17 | Execution logs view (`/executions/:id/logs`) shows log lines | PASS |
| 18 | Builds → Inspect build and logs shows build details and log lines | PASS |
| 19–20 | 403 on list and detail: "You do not have permission…" alert, request ID, Reconnect | PASS |
| 21–22 | 503 on list and detail: "temporarily unavailable" guidance; server text kept as reference | PASS |
| 23–24 | Router 404: "Functions is not enabled on this server" | PASS |
| 25 | 503 shows request ID `req-mock-503` | PASS |
| 26 | Retry after 503 recovers the list | PASS |
| 27 | 401 clears the in-memory token and returns to `/login` | PASS |
| 28 | Flag off: login (mocked) | PASS |
| 29 | Flag off: project page has no Functions sidebar entry and no Functions card | PASS |
| 30 | Flag off: direct `/dashboard/projects/:id/functions` redirects to `/dashboard` | PASS |
| 31 | Flag off: direct `/functions/:fid/run` redirects away | PASS |

Earlier runs failed on harness selectors only (sidebar entries are buttons, not links; the result needs the explicit "Retrieve terminal result" action; the 503 guidance intentionally keeps the server text). These were corrected in the script, not the product.

### Defect found and fixed

- **D1. The Functions sidebar entry had no icon.** `NAV_ICONS` in `ProjectLayout.tsx` had no `Functions` key, so the entry rendered an empty icon slot and its label sat out of line with every other entry. This was only visible in a real browser. The fix adds a code-bracket icon, gated by the same `VITE_FUNCTIONS_ENABLED === 'true'` check so a flag-off bundle still carries no Functions label (the flag-off manifest is byte-identical before and after the fix). Test: `navigation.test.ts` now asserts every sidebar label has a `NAV_ICONS` entry. With the original `ProjectLayout.tsx` the new case fails (4 pass, 1 fail). With the fix it passes 5/5.

Observed, not changed (cosmetic, needs a design decision rather than a defect fix): Functions forms use inline native label/input/select layout, unlike the styled forms in other modules.

### Build manifests and string checks

Manifest = `cd dist && find . -type f -print0 | sort -z | xargs -0 shasum -a 256 | shasum -a 256`. Node 24.7.0, npm 11.5.1, 6 files each.

| Build | Manifest SHA-256 |
|---|---|
| Flag unset (current production recipe), before and after the fix, repeated | `82bd1924ef20122967e705c9940a158a37e41ba2b11ab8f1958aba67564b74ea` (reproduced 3 times) |
| Flag on, before the fix (c272276) | `8621ee1803ecc36580cbc8f1814d895f4a67a8cf38cfd500880acb9f8c22c8a4` |
| **Flag on, with the fix (activation candidate)** | `4085bc594739d3101295cfe4c4fafba649d371a32fad12e599248d6e1699a092` |

Flag-on main chunk `assets/index-DxWId5R_.js` sha256 `188166123088ecd06cdb24a7b66000db89b698de913199c397f3af9dc376ec3f`. Flag-off main chunk `assets/index-BUOycJuX.js` sha256 `8f7aa110deb5bceccce749829e66773d4772d9683be88172c5cf2f7ab45ebe8d`. The CSS, `browser-*.js`, favicon and icons are identical in both builds.

Strings `functions/new`, `Function workspace`, `Readiness pending`, `/functions`, `Functions service`, `Manage server functions` and the icon path: 0 files in the flag-off dist, 1 file in the flag-on dist. Both contain only the API key permission constants `functions:invoke` and `functions:read-execution`, which existing keys need.

### Production build recipe for activation (flag on)

From `frontend/` on the commit that will be released, with a clean environment so no stray `VITE_*` value leaks in:

```sh
npm ci
env -i PATH="$PATH" HOME="$HOME" \
  VITE_API_URL=/api/v1 VITE_STORAGE_ENABLED=true VITE_FUNCTIONS_ENABLED=true \
  npm run build
(cd dist && find . -type f -print0 | sort -z | xargs -0 shasum -a 256 | shasum -a 256)
```

Leave `VITE_FUNCTIONS_TRIGGER_MUTATIONS` unset. For the exact tree of this branch the manifest must equal `4085bc59…a092`. Any other commit gives a different value, which must be recorded. Rolling back means rebuilding with the flag unset (`82bd1924…74ea` for this tree). Enable only after backend acceptance and with separate owner release authorization, using the Master Runbook. This record does not authorize deployment.

### Still needs live production verification

- The same steps against the real R2 backend with `FUNCTIONS_CONTROL_PLANE_ENABLED=true`: real session cookie and token, real project ownership (a non-owner gets 404), real 503 conditions (unqualified runtime or worker, custody, readiness), and real invoke, result and log data, including async `accepted` outcomes and incomplete or truncated logs.
- Source upload (multipart) and source download, build and activation mutations against real state. The mock does not exercise upload, validation, prepare or activate.
- Same-origin `/api/v1` proxying and the HttpOnly cookie session restore on the production host. Content Security Policy and caching of the new chunk.
- Keyboard and modal focus, theme, zoom and 320–1440 px layouts in a headed browser.
- Independent review of this branch.
