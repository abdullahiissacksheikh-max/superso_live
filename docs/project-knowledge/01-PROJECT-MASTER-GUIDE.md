# Superso Live project master guide

Source baseline **`c26f6ed67fd574a6338808ee75e695e244a01db5`**, inspected November 14, 2026 (Africa/Nairobi). [Production operations and deployment](02-PRODUCTION-DEPLOYMENT-GUIDE.md).

**VERIFIED** means evidenced by repository source or configuration unless a runtime observation is explicitly identified. **REPORTED** identifies operator history. **UNKNOWN** requires independent verification. An implemented route establishes a code contract. Provider availability and current deployment are separate facts.

## 1. Platform and stack

Superso Live gives developers a project workspace for provisioning application services, managing access, and investigating activity. Project application users have their own identity and token model. The platform owner uses Super Admin to provision developers and publish login branding. The Go module and frontend package retain the Superso Core name. Current main integrates the premium UI and Website Settings upload reliability changes.

| Layer | Source-verified implementation |
|---|---|
| Web | React/React DOM 19.2, React Router 7.18, TypeScript 6, Vite 8.1. Axios 1.20 with shared interceptors. `write-excel-file` 4.1.1 supports typed Database Query exports. Manifest ranges and lockfile serve different purposes. [Manifest](../../frontend/package.json) · [Lockfile](../../frontend/package-lock.json) |
| Styling/state | CSS custom properties and theme aliases, local styles and inline styles, shared React primitives, Context for platform identity and theme, hooks and local state for domain screens. [Theme](../../frontend/src/theme/index.css) |
| Backend | Go 1.25, Fiber v2.52.5, pgx v5 through `database/sql`, JWT v5, Fiber/fasthttp WebSockets, Pion WebRTC v3, Stripe Go v85. [Go module](../../backend/go.mod) |
| Data | PostgreSQL with handwritten SQL, embedded migrations and project-scoped repositories. In-process realtime hub and SFU complement durable records. |
| Testing | Go tests and opt-in DB integrations, Node test runner and TypeScript compilation, esbuild/jsdom UI fixtures, Chrome/Playwright acceptance, Nginx TLS proxy fixtures, Media interoperability tests. |
| Delivery | Vite static SPA, Go binary, systemd, Nginx, PostgreSQL. Browser and SDK requests use separate API surfaces. |
| Integrations | Cloudinary, Google and Facebook OAuth, Resend, Africa’s Talking, Hormuud integration code, Firebase push, WaafiPay, Stripe, and multiple AI providers. Inspect the relevant adapter before promising delivery. |

## 2. Repository map

```text
frontend/src/
  main.tsx, app/App.tsx          Bootstrap and providers
  routes/                       Route registration and access gates
  layouts/, pages/, components/ Shells, screens and shared controls
  hooks/, store/, theme/         Local data, session state and visual system
  services/, types/, utils/     API adapters, models and utilities
frontend/tests/                 Unit, API and component regression suites
backend/
  cmd/api/                      Process lifecycle and route composition
  internal/config/              Runtime validation
  internal/database/            PostgreSQL connection
  internal/middleware/          Dashboard identity and browser origin policy
  internal/migrations/          Named SQL migration runner
  internal/modules/             Service routes, handlers, services and repositories
  pkg/                          Shared response, policy, tokens and other helpers
supersosdk/                     JavaScript SDK source and package
superso_flutter_sdk/            Authoritative Flutter SDK source and examples
acceptance/                     Disposable browser, database, proxy and Media runners
deploy/production/              Unit and vhost templates and restore tooling
docs/, design-research/         API specifications, operational history and UI requirements
src/media/                      Media reference documentation
```

Start with [router](../../frontend/src/routes/AppRoutes.tsx), [Go composition](../../backend/cmd/api/main.go), [SDK inventory](../internal/SDK_ROUTE_COMPATIBILITY.md), and [design baseline](../../design-research/README.md). Root `.command` scripts are targeted helpers. Inspect them before running. The root `src/media` directory is not the production SPA.

## 3. Request and process architecture

```mermaid
flowchart LR
    B[Developer or platform owner browser] --> N[Nginx]
    N --> F[Vite SPA assets]
    B -->|Dashboard HTTP and Media admin SSE| N
    S[SDK customer applications] -->|HTTP and WebSockets| N
    N --> G[Go Fiber API]
    G --> P[(PostgreSQL)]
    G --> C[Cloudinary and configured providers]
    G --> H[Realtime hub and Pion SFU]
    H <-->|WebRTC media and ICE| S
    W[Notification queue, scheduler and Media sweep] --> G
```

The frontend hydrates identity using the shared API client. Nginx terminates HTTPS and proxies API and upgraded sockets. Go resolves platform account or SDK project context, checks permissions, and then calls module handlers. Database, Storage, Notifications, and Media use realtime events where wired. Media signaling travels over HTTPS/WSS, while ICE and RTP have distinct networking requirements. Provider-backed operations cross the service boundary only after module validation and authorization.

## 4. Frontend structure

- [Bootstrap](../../frontend/src/main.tsx) sets initial theme from `superso-theme` or OS preference. [App](../../frontend/src/app/App.tsx) composes BrowserRouter, theme and auth providers. The root `src/App.tsx` is a compatibility file.
- [Routes](../../frontend/src/routes/AppRoutes.tsx) cover login, one-time owner setup, registration redirect, Super Admin and guarded developer routes. Project routes use `:id`, then module layouts with an Outlet. Deep links, index redirects, role landing and password enforcement are part of the contract.
- [Dashboard](../../frontend/src/pages/dashboard/Dashboard.tsx) owns project list, search, active/archived/all view and create/edit/archive/delete flows. [Project shell](../../frontend/src/pages/projects/ProjectLayout.tsx) loads the project once and shares it through outlet context. [Project Overview](../../frontend/src/pages/projects/ProjectOverview.tsx) presents actual identity, metadata and existing destinations. Account pages own profile, password and deletion behavior.
- [Admin](../../frontend/src/pages/admin/AdminArea.tsx) covers overview and developer management. [Website Settings](../../frontend/src/pages/admin/WebsiteSettingsPage.tsx) shares rendering with [public login presentation](../../frontend/src/components/website/LoginPresentation.tsx). Published site theme is separate from console theme.
- [Shared UI](../../frontend/src/components/ui) supplies controls, dialogs, status/loading primitives and account menu. The redesign adds semantic surface and accent tokens, responsive workspace navigation and horizontal module tabs. [Accessibility tests](../../frontend/tests/accessibility) give representative component coverage. Recheck actual keyboard focus, responsive widths and rendered contrast after modifying shared styles.
- [Auth store](../../frontend/src/store/authStore.ts) holds bearer state in memory and restores identity through `/admin/me`. [API client](../../frontend/src/services/api.ts) uses credentialed Axios, attaches bearer when present, normalizes structured errors and signals expiry or forced password state. The default timeout is 15 seconds, with operation-specific overrides.
- Forms combine HTML constraints and local React validation with server-authoritative validation. Preserve loading, empty, failure, pending, retry, confirm and success as separate states. Keep secrets out of DOM after key acknowledgment and out of logging and screenshots.

## 5. Backend structure and feature changes

[Application startup](../../backend/cmd/api/main.go) loads [config](../../backend/internal/config/config.go), validates required settings, opens and checks PostgreSQL, applies ordered migrations, constructs services and repositories, then registers scoped routes. Fiber recovery and CORS run before module handling. Request paths flow through route-level authorities and project resolution, DTO/body validation, service rules and repository calls. Some modules arrange these layers differently. Use the nearest sibling implementation.

The notification queue worker and scheduler run alongside the Media lifecycle sweeper. Follow the cancellation context and shutdown order in `main.go`. Shutdown also ends Media sessions as implemented there. `GET /health` reports process availability. [`GET /ready`](../../backend/cmd/api/readiness.go) performs a two-second-context database ping and returns 503 on failure. Go uses structured logging. Preserve error classification and avoid logging provider payloads, request bodies, or tokens.

For a new backend feature, find the existing registrar, relevant service and authorization chain. Add DTO validation and a typed response at that boundary, keep queries project-scoped, preserve database transaction semantics, and register new SQL only when required. Validate denied and successful requests as well as the failure paths. Change SDK and dashboard contracts only as part of an explicitly reviewed compatibility plan.

## 6. Domain inventory

Dashboard groups below use `/api/v1`. Project-owned dashboard actions generally resolve the project and apply dashboard JWT/ownership checks. SDK groups use project API keys and module-specific rights. A provider named in a configuration model is not by itself a working adapter.

| Domain and UI | API, storage and permissions | Coverage and boundaries |
|---|---|---|
| Projects and account. Dashboard, workspace settings, profile, password and deletion | [Project](../../backend/internal/modules/project) owns `/projects`, project ownership, metadata and lifecycle. [Admin](../../backend/internal/modules/admin/routes/admin_routes.go) supplies dashboard identity/account actions. | [Focused acceptance](../../acceptance/focused-tasks) and [admin access](../../acceptance/admin-access). Archive/restore differs from destructive purge. No first-class organization or platform billing lifecycle established. |
| API Keys. [Workspace screen](../../frontend/src/pages/projects/ProjectApiKeys.tsx) | [API key module](../../backend/internal/modules/apikey), `/projects/:projectId/api-keys`. Scope, origin, IP, expiry and project state. Hash validates a key. Encrypted copy and rotation use distinct secret-bearing responses. | [Key acceptance](../../acceptance/api-key-copy). Revocation handling for already-open sockets is a documented limitation. [Lifecycle notes](../internal/API_KEYS_AND_PROJECT_LIFECYCLE.md) |
| Application Auth. [Users and configuration](../../frontend/src/pages/projects/auth) | [Auth](../../backend/internal/modules/auth) manages configuration, templates and policies. [External auth](../../backend/internal/modules/extauth) provides `/v1/auth` and `/v1/users`. PostgreSQL users, sessions, OTPs and devices. Google/Facebook OAuth, email and phone flows. | [Token lifecycle acceptance](../../acceptance/auth). Provider delivery and callbacks require approved configuration. Application users differ from platform operators. |
| Database. [Browser, query, rules and logs](../../frontend/src/pages/projects/database) | [Database](../../backend/internal/modules/database), dashboard and `/v1/database`. JSON document CRUD, collections, batch/query, rules, indexes, history, audit, usage. SDK scopes and applicable optional user JWT/rules. | [Database tests](../../frontend/tests/database). Preserve typed export, project scope, exact-name delete and explicit empty-state semantics. |
| Realtime. [Workspace](../../frontend/src/pages/projects/realtime) | [Realtime](../../backend/internal/modules/realtime), `/v1/realtime` WebSocket plus REST publish/broadcast/presence. In-memory hub with persistent settings/audit and key validation. | [Proxy fixtures](../../acceptance/api-base-url). In-process presence and hub topology affect multi-process deployments. |
| Media. [Sessions and operations](../../frontend/src/pages/projects/media) | [Media](../../backend/internal/modules/media), `/v1/media`, WSS `/v1/media/signal`, admin REST/SSE. Persistent sessions/rooms/admission/audit, Pion SFU, scoped participant/host proof. | [Media acceptance](../../acceptance/media). Physical device tests and public ICE reachability require separate evidence. Flutter signaling leaves capture to the application. |
| Storage. [Files and providers](../../frontend/src/pages/projects/storage) | [Storage](../../backend/internal/modules/storage), `/v1/storage`. Bucket/file metadata, multipart and chunked uploads, signed download and lifecycle. Cloudinary adapter, scoped read/write/delete. | Provider tests include Cloudinary signed deletion. S3 and local adapter source contain stubs. Signed download is distinct from direct browser branding uploads. |
| Notifications. [Delivery workspace](../../frontend/src/pages/projects/notification) | [Notifications](../../backend/internal/modules/notification), `/v1/notifications`. Templates, inbox, schedule, queue, logs, preferences and provider integration. Queue claims use row-locking with skip-locked semantics. | Resend, in-app, SMS and FCM paths have code. SMTP and Hormuud restrictions and absent dedicated APNs adapter require care. [Known SDK wire gaps](../internal/SDK_ROUTE_COMPATIBILITY.md) |
| Payments. [Gateways and transactions](../../frontend/src/pages/projects/payment) | [WaafiPay](../../backend/internal/modules/payment) and [Stripe](../../backend/internal/modules/stripe), `/v1/payment` and `/v1/stripe`. Provider configuration, purchase/holds/status/refund operations, Stripe intent/customer/Checkout flows. Persistent records and project-scoped access. | Use sandbox for testing. Do not infer live settlement, subscription support or incoming webhooks. [Gateway docs](../payment-gateways) |
| AI. [Providers, models and limits](../../frontend/src/pages/projects/ai) | [AI](../../backend/internal/modules/ai), public write-scoped `POST /v1/ai/chat`, dashboard configuration, logs, limits and usage. Provider adapters include OpenAI, Anthropic, Gemini, xAI, DeepSeek, OpenRouter and Ollama/custom. | Public handler returns a JSON envelope. Test limit enforcement and provider errors separately. Usage lookup failures can affect quota enforcement. |
| Analytics. [Project charts](../../frontend/src/pages/projects/analytics/ProjectAnalytics.tsx) | [Analytics](../../backend/internal/modules/analytics), `/projects/:projectId/analytics` overview/activity. Reads existing service data with project owner checks. | [UI tests](../../frontend/tests/analytics) and [retention and index notes](../internal/ANALYTICS.md). Missing measurements stay unavailable. |
| Super Admin and branding | [Developer routes](../../backend/internal/modules/admin/routes/developer_routes.go) and [Website Settings](../../backend/internal/modules/admin/routes/website_settings_routes.go). Owner setup, developer access policy and lifecycle. Revision-controlled draft/live/previous snapshots and asset records. Public login settings use `/api/v1/website-settings/login`. | [Admin fixtures](../../acceptance/admin-access) and [Website Settings suite](../../acceptance/website-settings). Mock results cover publication semantics. Live provider checks require approval. |
| Developer tools and SDKs | [JS](../../supersosdk/package.json) and [Flutter](../../superso_flutter_sdk/pubspec.yaml) declare 0.5.1. Both expose eight services, use caller-supplied base URLs and project keys with optional user tokens. Dashboard derives public URLs from API configuration. | [Route inventory](../internal/SDK_ROUTE_COMPATIBILITY.md) lists five existing Notification mismatches. JS payment and Stripe already include `/v1`. Flutter expects it in the base or an alias proxy. Embedded duplicate Dart sources under JS npm tree do not define the Flutter release. |

## 7. Database, authentication and API contracts

[PostgreSQL adapter](../../backend/internal/database/postgres.go) uses a 25-open, five-idle pool. [Migration runner](../../backend/internal/migrations/runner.go) checks applied names and commits each migration and ledger insert in one serializable transaction. Startup intentionally interposes External Auth between Auth 004 and 005. The historical top-level `make migrate` applies one legacy SQL file and cannot initialize the complete application. Review embedded registrations and namespace/order before any schema change.

Platform `admins` own `projects`, with project-linked `api_keys` and module records. Database service uses `db_collections`, `db_documents` and related history/index/rule/audit/usage tables. Website Settings stores a revisioned singleton and separate CDN references. Tenant identity comes from authenticated server context. Preserve project predicates, foreign keys, pagination/index alignment and transaction boundaries. Review lock duration and old/new schema compatibility before rollout.

Dashboard login sets an HttpOnly SameSite Strict cookie scoped to `/api/v1` and secure in production. JWT middleware revalidates account state and session version. Public developer registration is disabled. Platform owner setup uses an optional one-time proof. SDK keys validate project, scope, expiry, originating domain and IP. Protect user-level JWT, participant proof, provider credentials and signed URLs according to their specific boundary. [Dashboard middleware](../../backend/internal/middleware/auth.go) · [SDK key policy](../../backend/internal/modules/extauth/middleware/apikey.go)

[CORS](../../backend/cmd/api/cors.go) uses approved origins and credentials. Go trusts a forwarded address only from configured proxies. Nginx should overwrite identity headers at ingress. Website Settings consumes PNG, JPEG or WebP, up to 2 MiB input, 4096px per axis and 4 megapixels total. Go sanitizes raster data, caps processed output at 8 MiB and validates Cloudinary URL and upload results. [Handler](../../backend/internal/modules/admin/routes/website_assets.go)

[Response helpers](../../backend/pkg/response) return success/message/data or structured error code/message/details. Some validation endpoints have field errors. Preserve status, methods and body shapes. Pagination varies by route, including offset/limit and cursor patterns. Inspect DTOs rather than imposing one convention. OTP policy and AI usage limits are module-specific. Do not assume an API-wide request limiter. [SDK compatibility inventory](../internal/SDK_ROUTE_COMPATIBILITY.md)

## 8. Local development and testing

Use a version of Node compatible with the locked Vite version. Historical verification used Node 24.7 and npm 11.5. Install Go 1.25 and an isolated PostgreSQL instance. Start from a clean review branch and inspect worktrees before editing shared files.

```bash
npm --prefix frontend ci
(cd backend && go mod download)
```

Example development-only `backend/.env` settings. Replace placeholders privately and confirm the database is disposable before startup.

```dotenv
APP_ENV=development
PORT=8080
DATABASE_URL=postgresql://LOCAL_ROLE@127.0.0.1:5432/LOCAL_DATABASE?sslmode=disable
JWT_SECRET=<local-random-signing-material>
API_KEY_ENCRYPTION_KEY=<base64-encoded-32-byte-local-key>
```

Start `(cd backend && go run ./cmd/api)` and `npm --prefix frontend run dev` in separate terminals. The API runs migrations at startup. The SPA defaults to `http://localhost:8080/api/v1` in development. Use `VITE_API_URL` for an approved alternate local endpoint. Use the owner setup fixture when testing the gated admin lifecycle. Website Settings uses server-side `WEBSITE_CLOUDINARY_*`. Profile and project direct upload use public `VITE_CLOUDINARY_*` build settings. [Config validator](../../backend/internal/config/config.go) · [Frontend setup](../../frontend/README.md)

```bash
(cd backend && go test ./... -count=1 && go build ./...)
(cd frontend && ./node_modules/.bin/tsc -b)
npm --prefix frontend run build
# UI_TOOLS points to the test-only node_modules containing fixture dependencies.
(cd frontend && node --test tests/api-client/api.test.mjs tests/database/query-export.test.mjs)
(cd frontend && node tests/accessibility/run_ui_tests.mjs)
```

[Frontend suites](../../frontend/tests) define their own TypeScript or jsdom runners. Lint configuration is in the frontend checkout where available. Confirm actual lint tooling and versions before claiming a pass. [Acceptance](../../acceptance) uses disposable Go, Chrome and PostgreSQL. Read each runner's required arguments and database safety checks. Website Settings and Media integrations can skip without fixture env. API base URL tests use isolated Nginx, TLS and SDK artifacts. Mock provider tests cannot establish hosted integration success. The repository tracked no GitHub Actions workflow at this baseline.

## 9. Engineering conventions and handoff

Follow module naming and keep route handlers thin where services already own rules. Reuse the common Axios client and response helpers. Keep API route and SDK path conventions separate, keep credentials restricted to intended clients, and do not add fetches or socket reconnections during presentation changes. Reuse theme tokens for light/dark, preserve role guards and native semantics, and test meaningful focus and dismissal paths. Use real-shaped fixture states without live customer data.

A new maintainer should read this guide and [operations](02-PRODUCTION-DEPLOYMENT-GUIDE.md), check branch/worktree and actual sources, then trace the affected UI through route, client, middleware, service and persistence. Consult the nearest tests and existing reports before implementing a feature. Report exact evidence and blockers. Update this guide with new contracts or paths, and record release facts in the operational guide.

> Start with both knowledge guides. Inspect current Git and route/service ownership. Preserve existing behavior and user changes. Trace the requested path end to end, make a scoped change and validate with disposable fixtures. Report source, runtime, and provider evidence separately. Obtain approval for production operations.
