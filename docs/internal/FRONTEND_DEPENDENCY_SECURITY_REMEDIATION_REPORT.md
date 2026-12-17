# Frontend dependency security remediation

## Scope and baseline

Local verification used Node 24.7.0 and npm 11.5.1 on macOS. The original checkout's remote identifies it as the Superso Live repository, but its directory is named `superso_core` and the brief protects that directory. Work took place in a separate local clone of `main` at `44764997e17dcf39f4098cbae340dadf1927a8d4`. The original checkout was clean and remains unchanged.

The original lock reproduced the owner-reported audit results. `npm ci` succeeded. `npm audit --omit=dev` reported 5 high entries and `npm audit` reported 9 high entries. These are package entries, including transitive propagation. The original TypeScript/Vite build also succeeded.

## Dependency findings

| Package and chain | Before → after | Relevant advisories and exposure |
|---|---|---|
| Axios, direct | 1.18.1 → 1.20.0 | [Node data URI ReDoS](https://github.com/advisories/GHSA-c29m-xwm3-cm6r), [redirect proxy normalization](https://github.com/advisories/GHSA-mghh-pgcx-3jjj), [FormData pollution gadget](https://github.com/advisories/GHSA-x97p-jq2g-jp4f). The full baseline JSON lists 12 advisories, including Node HTTP/2 and fetch-adapter paths. The dashboard uses a browser Axios client with an explicit API base; Node-only paths are outside that browser runtime. |
| follow-redirects via Axios | 1.16.0 → 1.16.2 | [Cross-realm credential stripping](https://github.com/advisories/GHSA-mrwp-f3q8-3g9p), [array headers](https://github.com/advisories/GHSA-q3jh-wrc6-jgq8), [sensitive-header escaping](https://github.com/advisories/GHSA-8r9p-f939-6h3c). Node redirect transport. |
| React Router DOM and React Router | both 7.18.0 → 7.18.2 | [RSC action CSRF](https://github.com/advisories/GHSA-qwww-vcr4-c8h2). The app uses BrowserRouter and declarative routes. It has no RSC or SSR action pipeline. |
| Vite, direct dev | 8.1.0 → 8.1.6 | [launch-editor file check](https://github.com/advisories/GHSA-587h-7wmj-h5pm), [dev server allowlist](https://github.com/advisories/GHSA-rq7h-c2jc-7f22). Build/dev tooling. The deployed artifact is static frontend output. |
| PostCSS via Vite | 8.5.15 → 8.5.32 | [source map disclosure](https://github.com/advisories/GHSA-r28c-9q8g-f849) and [follow-up advisory](https://github.com/advisories/GHSA-fxqj-rqcc-2cmp). CSS build processing. |
| nanoid via PostCSS | 3.3.15 → 3.3.20 | [negative length](https://github.com/advisories/GHSA-28wg-ghj8-5hjv) and [zero length](https://github.com/advisories/GHSA-2v37-7h3g-55p8). Build dependency. |
| source-map-js via PostCSS | 1.2.1 → 1.2.2 | [indexed map denial of service](https://github.com/advisories/GHSA-68fv-2mgg-jv7q). Build dependency. |
| xlsx, direct | 0.18.5 removed | [SheetJS prototype pollution](https://github.com/advisories/GHSA-4r6h-8v6p-xvw6) and [SheetJS ReDoS](https://github.com/advisories/GHSA-5pgg-2g8v-p4x9). The existing code only wrote workbooks; these input-parsing paths were not used by the page. |

Axios, React Router and Vite stayed on their original major versions. npm regenerated the lock with matching transitive versions and platform-specific Rolldown binaries. No npm overrides, ignored advisories or audit configuration changes. Both new audits exited 0 and reported zero vulnerabilities at all severities. The historical report records advisory IDs and ranges at the following temporary evidence paths (not portable repository links; not recovered or reverified by final integration): baseline full audit (`/tmp/superso-deps-evidence.WmUf71/baseline-full.json`), baseline production audit (`/tmp/superso-deps-evidence.WmUf71/baseline-prod.json`), final full audit (`/tmp/superso-deps-evidence.WmUf71/remediated-full.json`) and final production audit (`/tmp/superso-deps-evidence.WmUf71/remediated-prod.json`).

## Excel export

The old writer, `xlsx@0.18.5`, has no npm registry fix. The replacement is the MIT-licensed browser export of `write-excel-file@4.1.1` with a single runtime dependency, `fflate@0.8.3`. The audited resolved tree reports no vulnerabilities. ExcelJS was considered but has a larger dependency tree and its additional features were not needed. The writer is lazy-loaded when exporting. The measured Vite main JS bundle was about 1,765 kB before and 1,487 kB after, with a separate approximately 71 kB Excel chunk. [Writer package](https://www.npmjs.com/package/write-excel-file/v/4.1.1)

The export still uses the fetched result page, the existing metadata and first-seen data column ordering, and a single `Results` sheet in `query-results-<timestamp>.xlsx`. Nested values are JSON text. Numeric and boolean cells remain typed, blanks remain blank and JSON timestamps remain text. No-results UI keeps export unavailable. The XLSX writer emits text cells for all string values and headers, preserving literal leading `=`, `+`, `-` and `@` without emitting formula cells. The JSON and CSV UI flows remain separate.

## Verification evidence

| Check | Result |
|---|---|
| `npm ci`, `npm audit --omit=dev`, `npm audit` | PASS. Clean installation, zero findings in both audits. |
| `npm run build` | PASS. TypeScript project build and Vite production output. Existing large-chunk warning remains. |
| Existing frontend tests | PASS. 43 UI tests plus 31 TypeScript tests. |
| Axios regression | PASS. Four loopback tests passed before and after. Verified base URL, headers, credential configuration, structured errors, revoked-session and login behavior, network failure, timeout and cancellation. |
| Admin browser acceptance | PASS. Real Chrome, existing Go API and disposable PostgreSQL. 26 groups plus a backend restart check. Covered login/logout, role restrictions, session invalidation, nested navigation, browser back/forward, unknown-route redirect and uncaught browser errors. |
| Database Query browser acceptance | PASS. Production-mode Vite build served locally. Chrome used the real Go API and disposable PostgreSQL, exercised an anonymous redirect, login, query, XLSX download, nested refresh, and no-results handling. Independent Python ZIP/XML inspection confirmed valid archive, sheet name, first three columns, cell values and types, Unicode and no formula nodes. |

Regression logs are under `/tmp/superso-dep-regression`. The manager's real export browser script, download and ZIP/XML evidence are in `/tmp/superso-frontend-security.0Gmgzt`. No production host or database was contacted by the acceptance runs.

The final command `UI_TOOLS=<existing test tools>/node_modules node --test tests/database/query-export.test.mjs tests/api-client/api.test.mjs` passed 10 tests with zero failures and zero skips. The preceding invocation without `UI_TOOLS` failed on the harness prerequisite. The corrected run used the same source and dependencies. Six workbook tests use an independent Python ZIP/XML parser and cover a 1,000-row query page, empty results, data types, dates, Unicode, literal formulas, blank versus empty text and Excel size limits. The final real Chrome run also downloaded a workbook containing both an explicit empty string and the literal `constructor`; the external parser verified both.

## Independent review and corrections

- The security reviewer reproduced `npm ci`, both zero-finding audits, the build and focused tests in a separate install. They checked all 15 Rolldown platform lock entries and verified a Linux x64/glibc dependency installation on the local host with `npm ci --os=linux --cpu=x64 --libc=glibc`. This was an install check, not a Linux runtime build. Evidence is under `/tmp/superso-independent-security.8ZW1TB`.
- Workbook review found data fidelity issues with the new writer's empty strings, prototype-named shared strings and supplemental Unicode noncharacters. The exporter now preserves explicit empty text separately from missing values, escapes prototype-named strings and preserves the flagged characters through SpreadsheetML escapes. Column and cell limits fail with a visible export error instead of returning an invalid workbook.
- The regression specialist independently reviewed the final XLSX correction and reran all six workbook checks with zero failures. The manager reran the compiled Chrome export against Go and PostgreSQL and re-parsed the resulting workbook. No unresolved blocker or high-severity finding remained in independent review.

## Files and release integrity

- `frontend/package.json`, `frontend/package-lock.json`
- `frontend/src/pages/projects/database/DatabaseQuery.tsx`, `frontend/src/pages/projects/database/queryExport.ts`
- `frontend/tests/api-client/api.test.mjs`, `frontend/tests/database/query-export.test.mjs`
- `acceptance/admin-access/browser.cjs`
- This report

The clone's changes remain uncommitted. The protected source checkout remains clean. Production secrets and services, the VPS, PostgreSQL production data, SDKs and unrelated backend functionality were untouched. No push, publication or deployment was performed. The earlier chunk-size warning remains informational. Production deployment is outside the verification scope.

## Final readiness

**PASS — READY FOR OWNER REVIEW**
