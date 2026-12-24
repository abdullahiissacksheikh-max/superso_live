# ENG-048-DA — Dashboard dependency advisories (react-router, vite, axios)

- Initiative: [ENG-048](ENG-048.md). Follows the remaining gap recorded in [ENG-048-FD](ENG-048-FD.md) ("upgrading the dashboard-wide dependency advisories needs its own task").
- Status: approval. Local work is complete. Independent review has not started.
- Owner: owner-directed preparation agent, 25 December 2026. Reviewer: an independent reviewer, not yet assigned.
- Branch: `prep/dashboard-deps-advisory`, from `prep/functions-dashboard-release` 60eb89c. Local only, not pushed.
- Target environment: local only. No production, staging, SSH, deployment, push, publication, migration or provider call.
- File ownership: `frontend/package.json` (three dependency floors), `frontend/package-lock.json`, this record and its registry row.
- Impact: backend none. JS SDK none. Flutter SDK none. JS skill none. Flutter skill none. Dashboard source is unchanged.

## Acceptance criteria

| # | Criterion | Result |
|---|---|---|
| A1 | Identify the exact advisories (`npm audit --json`) | Done. Table below |
| A2 | Decide whether each advisory applies to how this dashboard uses the package | Done. Table below |
| A3 | Use the smallest safe upgrade that stays in the same major version, through the lockfile, without broad churn | PASS. `npm audit`: 0 vulnerabilities |
| A4 | `npm ci`, `npx tsc -b`, the full frontend suites including `npm run test:functions`, and `npm run build` | PASS (local, mocked). No new failures. Three failures already present before the upgrade are listed below |

## Advisories and applicability (audit of 25 December 2026)

Dashboard router usage: declarative mode only. It uses `BrowserRouter`, `Routes`/`Route`, `Navigate`, `Link`/`NavLink`, `Outlet`, `useParams`, `useNavigate`, `useLocation`, `useSearchParams`, `useOutletContext` and `useMatch`. The dashboard has no framework mode, SSR, data router (`createBrowserRouter`/`RouterProvider`), loaders, actions or `redirect()`, and it never calls `matchPath`/`matchRoutes` directly.

| Package (before → after) | Advisory | Severity | Affected | Applies here? |
|---|---|---|---|---|
| react-router 7.18.2 → 7.18.5 (through react-router-dom) | GHSA-x8j4-g9rr-8j87: polynomial ReDoS in `matchPath`/`matchRoutes` trailing-slash handling | high | <7.18.3 | **Yes, in principle.** `<Routes>` runs `matchRoutes` on the current URL and `useMatch` runs `matchPath`, so a crafted link could freeze the victim's own tab. This is client-side denial of service only. Fixed |
| | GHSA-2rq8-3rm6-2w8f: unbounded route-manifest expansion during SSR document rendering | high | <7.18.5 | No. The dashboard has no SSR or framework server |
| | GHSA-qhgm-jj2j-75wj: prototype pollution in the vendored turbo-stream deserializer | high | <7.18.5 | No. turbo-stream serves framework single-fetch data. The dashboard has no loaders or fetchers |
| | GHSA-mjj8-rxh9-q8f5: XSS through `escapeHtml` in meta-refresh attributes | moderate | 7.11–<7.18.4 | No. This affects server-rendered redirect documents only |
| | GHSA-7m2v-44vx-v55w: open redirect through a tab character in `redirect()` paths | moderate | 6.4–<7.18.3 | No. `redirect()` is not used |
| | GHSA-8wpx-2pj4-ggvx: cross-scheme CSRF bypass in Origin validation | moderate | 7.12–<7.18.3 | No. This affects framework server actions only |
| react-router-dom 7.18.2 → 7.18.5 | No advisory of its own. It was flagged through react-router, and 7.18.5 pins react-router 7.18.5 exactly | moderate | 7.11.0-pre.0–7.18.3 | See the react-router rows |
| vite 8.1.6 → 8.1.7 (dev) | GHSA-p4f5-76q4-ffq7: a network-exposed dev server permits remote code execution | critical | 8.0.0–<8.1.7 | Developer machines only. The risk exists when the dev server listens beyond localhost. `vite.config.ts` does not set `server.host`, but `--host` can still be passed. Vite is not in the production bundle. Fixed |
| axios 1.20.0 → 1.22.0 | GHSA-6746-99mh-37fc: a prototype-polluted unsubscribe crashes fetch-adapter signal cleanup | high | 1.7.6–<1.21.0 | Low. It needs prototype pollution first and the fetch adapter. In the browser the dashboard uses axios' default adapter order, which picks XHR. axios ships in the production bundle. Fixed |
| | GHSA-26pv-57r2-4g6r: `allowAbsoluteUrls` bypass with a slash-only `baseURL` | moderate | 1.0.0–<1.22.0 | No, with the current configuration. `baseURL` is `VITE_API_URL` (`/api/v1` on staging) or an absolute URL, never `/`. `allowAbsoluteUrls` is not set. Fixed anyway, because `VITE_API_URL` can be configured at build time |

The 24 December audit counted four packages: react-router, react-router-dom, vite and axios. The axios advisory was reported then as "one moderate". The audit now rates axios high.

## Change

Each package moved to the lowest release in its current major version that clears every advisory against it. `npm install react-router-dom@7.18.5 vite@8.1.7 axios@1.22.0` raised the `package.json` floors to `^7.18.5`, `^8.1.7` and `^1.22.0`. This stops a later install from resolving back to a vulnerable release.

Lockfile changes:
- the three packages and react-router
- vite's transitive rolldown 1.1.5 → 1.1.8 and its 15 optional platform bindings
- `@tybys/wasm-util` 0.10.4 → 0.10.5
- `@napi-rs/wasm-runtime` 1.2.7 → 1.1.6, pinned by the optional rolldown wasm32 binding (dev only)
- `proxy-from-env` removed (axios 1.22 dropped it)

No other packages changed.

Newer patches (react-router 7.18.8, axios 1.23.0) and vite minors (8.2–8.4) were left out on purpose, to keep churn minimal.

## Test evidence (local, mocked, 25 December 2026)

For the UI suites, `UI_TOOLS` was a scratch install of jsdom 25, esbuild 0.25 and axe-core 4 outside the repository. Baseline means the same commands on `prep/functions-dashboard-release` 60eb89c with the old lockfile.

- `npm ci`: pass. `npm audit`: 0 vulnerabilities (the baseline had 4).
- `npx tsc -b`: no errors.
- `npm run test:functions`: 36 entries, 300 pass, 0 fail, 0 skipped. This matches the baseline.
- Other suites, upgrade and baseline identical:
  - accessibility 4/4
  - admin-access 17/17
  - analytics UI 9/9
  - analyticsModel 6/6
  - API keys UI 22/22
  - apiKeyForm 8/8
  - accessTokenExpiry 8/8
  - database UI 3/3
  - database rules 15/15
  - query-export 6/6
  - management 9/9
  - management-indexes 17/17. It has no committed runner, so it ran under a scratch runner that mocks `services/api` and `database.service`.
  - payment gateway 10/10
  - website-settings 11/11
  - security-conflict 9/9
  - would-deny 6/6
  - policyExpression 10/10
  - securityApi 6/6
  - media actionRunner 7/7
  - notification queue 1/1
- Failures already present before the upgrade (identical on the baseline, not caused by it):
  - auth UI 22/23. "SMS limits: caps and prefixes validate locally and save the exact payload" fails with a null `click` target.
  - analytics `navigation.test.ts` 2/3. This source-regex test does not expect the conditional `Functions` sidebar entry.
- `npm run build`: pass with `VITE_FUNCTIONS_ENABLED=false`, with the flag unset, and with `VITE_FUNCTIONS_ENABLED=true VITE_FUNCTIONS_TRIGGER_MUTATIONS=false`. There is only the existing chunk-size warning. The flag-off bundle still has 0 Functions routes and 0 readiness strings.
- These are local mocked results. They are not browser, live-backend or stage acceptance.

## Remaining

- Independent review of this branch.
- The two failures that were already present need their own fixes (auth SMS-limits fixture; analytics navigation expectation).
- A real browser smoke test of navigation after the router patch, on staging, under the normal promotion gates.
