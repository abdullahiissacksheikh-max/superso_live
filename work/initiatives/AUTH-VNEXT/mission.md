# SUPERSO AUTH vNext — Master Engineering Mission

## 1. Authority, objective and boundaries
You are the lead engineer and independent verification coordinator for Superso Live. Upgrade the existing authentication platform end to end: backend, persistence, dashboard, integrations, public API, JavaScript/TypeScript and Flutter SDK compatibility. Work in the existing repository and follow its CLAUDE.md/AGENTS.md and architecture. Use specialist agents where available (backend/security, persistence, frontend UX, SDK contracts, independent QA); otherwise perform these reviews separately. The lead owns integration and evidence. Do not create a parallel auth system, external backend, Firebase or Supabase. Preserve unrelated services and existing users. No production SSH, deployment, GitHub push, package publication, real SMS/email dispatch, or production database changes. Owner will perform release and VPS deployment separately. Local commits only if authorized. Never expose credentials. Stop for approval before destructive changes, breaking contracts or irreversible migrations; continue independent safe work.

## 2. Inputs and baseline discovery
Read both supplied skill archives: `superso-flutter-sdk-v0.5.1(8).zip` and `superso-sdk-v0.5.1(20261203-135723).zip`. Inspect `references/authentication.md`, `references/http/auth.md`, inventories, examples, types, transport/error references and evaluation reports. Treat these as SDK contract evidence, not proof of deployed backend behavior. Locate actual SDK source repositories; do not mistake skill archives for publishable source. If unavailable, record blocker and prepare exact patches/specifications without claiming SDK builds passed. Inspect current Go/backend routes, middleware, schema, migrations, OTP dispatchers, jobs, auth settings, project authorization, frontend routes and tests. Record baseline commit, route matrix, current behavior and baseline tests before editing. Do not assume a feature exists merely because dashboard displays Active.

Dashboard evidence: Note_project Authentication has Users (15 registered in screenshot), Providers (Email & Password, Google, Facebook, Phone Number OTP), Integrations (Resend, Africa's Talking, Hormuud SMS not configured, Google), Templates, Usage, Settings. Settings include General, Session Policy, Password Change, Trusted Devices, Fingerprinting, New Device, Impossible Travel, Risk Engine, Login Alerts, Refresh Tokens, OTP Policy, Notifications, Webhooks. Preserve navigation and unrelated settings. Current screenshot shows unlimited token/session settings; flag risks, do not silently change existing policy.

## 3. Baseline public SDK contract — preserve all paths
Relative to configured versioned base URL. Both skills list 28 HTTP dispatches and two OAuth URL builders. Route parity is not proof of runtime or type parity.

| Method | Path |
|---|---|
| POST | /auth/email/register |
| POST | /auth/email/login |
| POST | /auth/email/send-verification |
| POST | /auth/email/verify |
| POST | /auth/email/change |
| POST | /auth/email/confirm-change |
| POST | /auth/email/send-otp |
| POST | /auth/email/verify-otp |
| POST | /auth/email/forgot-password |
| POST | /auth/email/reset-password |
| POST | /auth/phone/send-otp |
| POST | /auth/phone/verify-otp |
| POST | /auth/phone/login |
| POST | /auth/phone/change |
| POST | /auth/phone/confirm-change |
| PATCH | /auth/profile |
| POST | /auth/register |
| POST | /auth/login |
| POST | /auth/logout |
| POST | /auth/refresh |
| GET | /auth/me |
| DELETE | /auth/account |
| GET | /users |
| GET | /users/:id |
| PATCH | /users/:id |
| DELETE | /users/:id |
| POST | /users/disable |
| POST | /users/enable |
| GET | /auth/google (URL builder) |
| GET | /auth/facebook (URL builder) |

Flutter: `auth.phone.sendOtp(phone: number, purpose: OtpPurpose.phoneLogin)`, `auth.phone.login(phone: number, code: code)`, `auth.me()`. JS: `auth.phone.sendOTP({phone, purpose: OtpPurpose.PhoneLogin})`, `auth.phone.login({phone, code})`. Verification without login uses matching purpose and does not capture a session. Unknown-phone auto-registration is documented; verify actual backend and gate it by registration policy. Preserve leading zeroes in OTP strings. OAuth builders do not send HTTP; initial request requires project key per docs; verify secure browser initiation and callbacks without putting privileged keys in URLs or clients. JS docs note no automatic refresh on 401, in-memory tokens and envelope handling caveats; verify Flutter behavior separately. Preserve response envelopes, method signatures, optional fields, token behavior and errors unless an explicitly reviewed change is necessary.

## 4. Provider enforcement — server is authority
Implement or repair per-project enabled/disabled policy for email/password, phone OTP, Google, Facebook. Distinguish login method, registration policy, delivery integration and contact verification capability. Define an explicit operation-to-policy matrix covering every route, aliases, OAuth initiation AND callback, OTP purposes, recovery, contact linking, admin creation and background dispatch. Disabled provider must reject new sign-in/registration and relevant OTP requests before database side effects, queueing or paid delivery. Direct HTTP cannot bypass SDK/dashboard policy. Core `/auth/register` and `/auth/login` must obey same rules as email aliases. OAuth disabled during in-flight flow must not issue session. Recheck policy at OTP consumption and worker dispatch. Existing sessions: preserve by default; offer explicit revocation only if supported and approved. Logout, account deletion and legitimate recovery must not be accidentally blocked; define explicit recovery/contact-verification policy and safe lockout prevention. Do not permit recovery to become alternate login bypass. Prevent disabling last viable method accidentally, warn owner and require confirmation. Enforce project ownership and admin authorization on settings changes. Separate configured, enabled, ready, unhealthy and disabled states. Never treat a missing integration as ready. Use stable machine-readable errors, compatible envelopes and HTTP 403 for disabled methods, 429 for throttling with Retry-After when safe. Do not leak account existence or internal budget details to anonymous callers. Persist and audit changes; enforce across processes without stale-cache bypass.

## 5. Integrations and OTP delivery architecture
Use existing provider adapters and secret storage. Hormuud SMS and Africa's Talking are SMS transports; Resend is email transport. Email OTP is not SMS. Inspect all dispatch paths including verification, resend, login, registration, password reset, contact change, admin actions and queued jobs. Route through a shared server-side policy and accounting layer; no bypass by alternate endpoint, purpose or provider. Keep email and SMS policy independent, with optional aggregate project limits. Explicit routing by channel, country/network and configured priority; no silent paid fallback. Provider-specific failures, timeouts, callbacks and idempotency must be handled. Verify official Hormuud contract before implementing undocumented endpoints, authentication, balance queries or delivery receipts; if missing use mock adapter and mark live integration blocked. Encrypt credentials, mask dashboard values, restrict access, redact logs and audit rotation. Never send real OTPs in tests.

### 5.1 Configurable policy controls
Expose settings per project/channel, with provider overrides bounded by project-wide caps. Owner chooses limits and durations (minutes/hours/days); validate units, ranges, timezone and window semantics. Suggested initial values for review, not silently imposed on existing projects:

| Control | SMS proposal | Email proposal |
|---|---|---|
| OTP lifetime | 5 min | 10 min |
| Resend cooldown | 60 sec | 30 sec |
| Sends per normalized destination/hour | 3 | 6 |
| Sends per destination/24h | 5 | 15 |
| Verification attempts per challenge | 5 | 5 |
| Temporary abuse block | 24h | 1h |
| Project daily credits/messages | 100 credits | configurable |
| Low balance threshold | 20% | configurable quota warning |

Support configurable IP, device/session signal, authenticated user, normalized destination, project, provider and global limits. Aggregate across purposes to prevent switching bypass. Device signals are supplemental, not trusted identity; avoid punishing shared school networks with permanent blocks. Distinguish rolling windows from calendar windows and show reset time. Normalize E.164 numbers with explicit country policy; normalize emails consistently with existing identity rules without unsafe alias merging. Apply cheap validation before costly operations. Use atomic distributed counters or transactional persistence; survive restarts and multiple instances. Fail closed for paid dispatch when limiter/accounting unavailable. Allow temporary block expiry, authorized audited unblock, and clear retry time. Never let unblock erase accounting or budget caps. Avoid account enumeration through responses/timing. Rate-limit verification and login separately; prevent attackers from locking victims indefinitely. Optional progressive challenge/CAPTCHA only if existing architecture supports it; not a substitute for server limits.

### 5.2 OTP lifecycle
Cryptographically secure generation, short lifetime, purpose/project/destination binding, authenticated actor binding for linking, protected storage (keyed digest or equivalent), constant-time comparison, atomic single-use consumption, attempt limit, replay prevention and explicit resend semantics. Do not store plaintext OTP in logs, analytics or client-visible records. New challenge invalidates prior challenge or safely reuses an existing valid challenge without extra delivery according to documented policy. Prevent concurrent sends, duplicate queue jobs, verification races and stale OTP use. Do not consume verification attempt on transport error. Validate purpose allowlist; SDK accepts arbitrary strings but server must reject unsupported purposes without sending. Preserve documented phone login vs verify_phone semantics. Do not claim email OTP login exists unless actual contract supports it; implement only after contract review if needed.

## 6. Hormuud prepaid cost protection
Owner-supplied business package: $15 for 1,000 credits, $0.015 nominal per credit, 90-day expiry, package range 1,000–9,999, API only. International destination reportedly 7 credits, non-Hormuud reportedly 1; these are unverified assumptions, configurable and subject to provider confirmation. Do not hardcode tariff or invent balance API. Prepaid is not pay-as-you-go; expired unused credits are sunk cost. Example: 200 one-credit messages consume 200 credits; 800 unused credits represent $12 nominal value at expiry. 1,000 credits permit at most 142 seven-credit messages with 6 credits remaining. Account for segmentation/encoding and destination tariffs if documented. Default unknown tariff to conservative rejection or approved maximum reservation, never undercharge.

Implement package ledger with provider account/project scope, purchased credits, currency, purchase/expiry timestamps, tariff version, reserved/confirmed/uncertain/released credits, remaining usable credits and audit history. If provider account is shared across projects enforce account-level budget too. Support manual verified balance reconciliation when no provider API exists; distinguish estimated local balance from provider-confirmed balance. No automatic purchase. Expired packages cannot send. Configurable daily/hourly/monthly/package caps, warning thresholds, hard stop, optional international allowlist, per-destination cap. Require atomic credit reservation BEFORE dispatch; reject if insufficient credits or limit exceeded. Reconcile provider response with unique request IDs and idempotency. On definitive non-billable failure release reservation; on timeout/unknown delivery retain uncertain reservation until reconciliation, do not blindly retry. Handle duplicate callbacks, crash between dispatch and recording, concurrency, package expiry during queueing and provider failure. Never exceed configured budget via fallback, parallel requests or multiple projects. Use integer credits and exact monetary representation. Dashboard shows consumed/reserved/uncertain/available credits, estimated spend, expiry, rejected sends, low balance, reconciliation timestamp and confidence. Do not label estimated spend as actual invoice. Email gets separate message quotas, abuse prevention and provider usage metrics; no invented Resend tariff.

## 7. Identity, profile, custom fields and roles
Audit existing AuthUser/AuthProfile/RegisterRequest/PhoneLoginOptions/UpdateProfileRequest and database constraints. Design additive schema using existing architecture. Support registration with allowed name, username, phone/email where appropriate, and project-defined custom metadata. Distinguish canonical identity fields, verification status, user-editable metadata and server-managed authorization attributes. Never accept client-supplied role/admin/verified/status/project_id/user_id as trusted. Project owner defines field name, type, required/optional, default, visibility, writable actor, validation, size limits and uniqueness where needed. Reject unknown or reserved fields according to documented compatibility policy; prevent mass assignment, nested privilege escalation and cross-project reads. Do not store passwords/OTP/secrets in metadata. Roles assigned only by authorized server/admin or safe server-configured default/allowlist workflow; public registration cannot select privileged role. Role changes audit and enforce immediately or through documented token invalidation. If roles are merely profile labels, clearly separate from permissions. User list/detail and `/auth/me` expose only appropriate fields; never return sensitive internal fields. Preserve stable user ID and existing references.

### 7.1 Existing account linking
Email user can add phone later, phone user can add email later if policy allows. Reuse `/auth/phone/change` + `/auth/phone/confirm-change` and email equivalents if semantics safely support first-time addition; otherwise design additive endpoints and document need. Require authenticated session, recent reauthentication appropriate to original method (do not require nonexistent password for passwordless accounts), OTP sent to new contact, challenge bound to actor/project/new contact/purpose. Do not mark verified until success. Atomic uniqueness check on normalized identity; if already belongs to another user reject without leaking details; never silently merge or transfer accounts. Preserve old contact until successful confirmation, maintain user ID, roles, data and session policy. Test concurrent linking, expired/replayed OTP, cross-user challenge, disabled provider, wrong project, duplicate phone, account takeover and recovery after contact change. Define login by linked verified contact only when enabled. Support phone auto-registration with server defaults and safe optional metadata if contract permits. No duplicate accounts or orphan records. Dashboard admin contact edits cannot bypass verification except explicit separately authorized audited policy, if already supported.

## 8. Frontend dashboard implementation
Use existing design system, dark/light themes, responsive layouts, accessibility, consistent spacing and navigation. Do not redesign unrelated platform services. Users: searchable/paginated directory, detail/edit drawer, verified email/phone badges, linked providers, roles and custom fields with permissions, clear pending verification, disable/enable confirmation, no secrets. Providers: real persisted enable toggle, status/config readiness, dependency warning, last-method warning, save/loading/error states, explain existing-session policy. Integrations: Resend, Africa's Talking, Hormuud cards; configuration and separate OTP policy panels, masked secrets, budget/expiry/limits, test via mock/local only, explicit save and validation. Settings > OTP Policy: central shared rules and links to integration overrides; one source of truth, no conflicting duplicate settings. Usage: accepted/rejected/blocked/failed/uncertain sends, verification outcomes, credits and expiry, filters by period/channel/provider/project, privacy-safe aggregate metrics. Show retry/cooldown and block management to authorized owner. Handle empty/loading/error states, unsaved changes, optimistic update rollback, keyboard navigation, mobile layout. No fake metrics, fake Active badges or frontend-only enforcement. Templates and existing settings remain functional; test both themes and narrow viewport.

## 9. SDK decision and compatibility
Audit actual published/source contracts against backend and both skills. Keep 0.5.1 if existing public methods/types/envelopes already support the required behavior and no SDK code changes are necessary. Backend-only provider/OTP enforcement does not automatically require SDK release. If additive typed fields, linking methods, error metadata or other public SDK changes are necessary, prepare 0.5.2 for affected SDK(s), maintain parity and explain any independent version choice. Never modify already published 0.5.1 artifacts or publish automatically. If genuinely breaking changes are unavoidable, stop for owner approval and appropriate semantic version rather than disguising them as patch. Preserve old clients and optional fields; test strict Dart decoding, TS types, error mapping (403/429, retry metadata), token capture, secure persistence guidance, account linking, profile fields and old response shapes. No automatic retries of OTP send or credential submission. Do not expose privileged user administration key in mobile/web. Inspect actual key scoping and authorization; documentation alone is insufficient. If current key architecture cannot safely separate public and admin capabilities, block unsafe exposure and propose scoped remediation for approval. Update SDK docs, examples, route inventories, skill references, changelog, version manifests and acceptance fixtures consistently; do not fabricate published provenance. Build/package locally, run analyzers/typechecks/tests, install local candidate in isolated fixtures. Do not change Miftax application code unless explicitly authorized; provide integration examples for Flutter and JS.

## 10. Persistence, migration and rollout safety
Use existing DB and migration conventions. Add indexes/constraints and atomic transactions appropriate to actual database. Backfill safely without resetting users, credentials, verification or policies. Detect existing duplicates before uniqueness migrations; report, never silently merge. Test migration from representative sanitized old schema and fresh install, rollback/forward recovery, concurrent writes and multi-project isolation. Avoid destructive migration; document backup and deployment ordering, compatibility window, rollback implications and feature flags. No production execution. Preserve unrelated database, realtime, media, storage, notifications, payments and AI behavior.

## 11. Mandatory end-to-end acceptance matrix
Use isolated local environment, fake clock, mocked providers and test database. Record command, expected/actual, result and evidence. Cover at minimum:
- Every enabled/disabled provider via SDK and direct API, aliases, OAuth callbacks, policy change mid-flow; no side effects when rejected.
- SMS/email independent limits, cooldown boundaries, minute/hour/day expiry, destination normalization, purpose switching, shared IP, project/provider aggregate limits, restart persistence, distributed concurrency and limiter failure.
- 1,000-credit package, 1/7-credit tariffs, insufficient balance, expiry, daily cap, simultaneous sends, duplicate request, uncertain timeout, definitive failure, callback replay, no paid fallback, reconciliation and shared provider account cap.
- OTP expiry, wrong code, max attempts, single-use, replay, purpose mismatch, account enumeration, unauthorized project and disabled user.
- Email registration, phone registration/login, verified contact addition both directions, conflict, reauthentication, stable user ID, metadata validation, role escalation rejection, admin-only changes and tenant isolation.
- Dashboard save/reload reflects persisted settings; actual SDK/direct requests obey them; user list/detail reflects verified updates; Usage reflects real test ledger; dark/light, responsive, error/loading states.
- Both v0.5.1 SDKs against upgraded backend; candidate 0.5.2 if required; all 28 HTTP routes and OAuth initiation compatibility, token lifecycle, response decoding and error mapping. Run full existing backend/frontend/SDK regression suites; distinguish baseline failures from new failures.
- Security review of secret handling, public vs privileged keys, audit logs, access control, no OTP leakage, abuse bypasses and cost race conditions. Independent reviewer reproduces critical tests rather than trusting implementation agent.

## 12. Status workflow and deliverables
Create `AUTH_VNEXT_STATUS.md` at start. Each task has ID, owner, dependencies, status, acceptance criteria, evidence, blockers and next action. Allowed statuses exactly `pending`, `in-progress`, `approval`, `passed`, `done`. pending = not started; in-progress = implementation/testing; approval = waiting for actual review or owner decision (never self-approve owner-only decisions); passed = acceptance tests evidenced; done = reviewed, documented and integrated. Failed tests remain in-progress with failure recorded; blocked tasks retain appropriate status and explicit blocker. Do not mark done on partial tests or mocked live claims.

| ID | Workstream | Initial status |
|---|---|---|
| A01 | Baseline repository and SDK audit | pending |
| A02 | Provider policy matrix and enforcement | pending |
| A03 | OTP lifecycle and distributed abuse protection | pending |
| A04 | Hormuud ledger and budget enforcement | pending |
| A05 | Email policy and provider routing | pending |
| A06 | Identity schema, roles and metadata | pending |
| A07 | Verified account linking | pending |
| A08 | Dashboard Users/Providers/Integrations/Settings/Usage | pending |
| A09 | Migration and compatibility | pending |
| A10 | SDK version decision and candidate builds | pending |
| A11 | Independent security and E2E QA | pending |
| A12 | Final handover | pending |

Produce `AUTH_VNEXT_ARCHITECTURE.md`, `AUTH_PROVIDER_POLICY_MATRIX.md`, `AUTH_API_CONTRACT_DIFF.md`, `AUTH_OTP_COST_POLICY.md`, `AUTH_VNEXT_TEST_REPORT.md`, `AUTH_SDK_COMPATIBILITY.md`, `AUTH_VNEXT_RELEASE_HANDOVER.md` (or existing equivalent docs with links). Final handover includes changed files, migration IDs, config defaults and decisions, test counts/commands, screenshots or local UI evidence, SDK version rationale, unresolved blockers, exact local release artifacts, owner-only GitHub/VPS deployment checklist, backup/rollback and post-deploy smoke tests. Distinguish offline mocked provider tests from real delivery; no claim of live Hormuud success without actual authorized evidence. If production-only verification remains, explicitly label it pending and do not call production ready unconditionally.

## 13. Start now
Inspect repository and both archives, create status board, establish baseline and report architecture decisions. Then implement safe workstreams end to end, not merely a proposal. Ask only for genuinely blocking approvals; continue safe independent work. Finish with a concise evidence-based report. Owner handles GitHub push, SDK publication approval and VPS update. Do not deploy, push or publish.
