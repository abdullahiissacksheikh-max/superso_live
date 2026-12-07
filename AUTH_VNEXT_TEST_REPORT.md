# AUTH VNEXT local acceptance report — 4 December 2026

All tests used local source, mock transports and disposable PostgreSQL databases. No production host, paid SMS, real email or OAuth provider was contacted. A green build or mock test is not live delivery proof.

## Executed checks

| Check | Result | Coverage / limit |
| --- | --- | --- |
| `go test ./internal/modules/auth/... ./internal/modules/extauth/... ./internal/modules/apikey/... ./pkg/messaging/... ./internal/modules/notification/...` from `backend/` | Pass | Policy, key, identity, OTP, notification and Hormuud fail-closed unit tests. DB tests skip when their disposable DB variables are absent. |
| `go test ./...` from `backend/` | Pass | Full repository Go regression suite with DB-gated tests skipped unless configured; separate disposable DB runs below exercised the new migrations and key paths. |
| Disposable DB `TestOTPAdmissionPostgres` | Pass | Ten concurrent admissions: one accepted, nine cooldown denied; cross-purpose cooldown, replay/single-use, email override versus SMS policy. |
| Disposable DB `TestOTPAdmissionPostgres` verification race cases | Pass | Ten simultaneous wrong guesses with cap 3: exactly 3 attempts recorded, 7 capped; correct code after cap denied. Ten simultaneous correct submissions: one consumed, nine replay denials. |
| Disposable DB `TestPrepaidLedgerPostgres` | Pass | Shared-account serialization, 1,000-credit package and 142 seven-credit sends, 143rd denied, tariff and cap enforcement, idempotency, expiry, restart and uncertain outcome. Mock-only Dispatcher additionally proves reserve before send, duplicate/no resend, explicit confirmed/released outcomes, timeout hold, missing sender and crash retry. |
| Disposable DB `TestProjectCreditUsagePostgres` | Pass | Owner access, cross-project denial and project-only aggregates. |
| Disposable DB `TestConcurrentLastLoginMethodGuard` | Pass | Concurrent provider disable cannot silently remove the final viable login method. |
| Disposable DB `TestIdentityMigrationRejectsDuplicatesAndScopesUniqueness` | Pass | Auth_001-era row retains ID/email/verification and gets neutral role/metadata defaults; migration aborts atomically on duplicate active identity; same-project uniqueness and separate-project reuse. |
| Local `pg_dump -Fc` → `pg_restore` → migration 017 rehearsal | Pass | Separate disposable source and restored databases; restored legacy user kept email, verified state, neutral role and empty metadata after the additive migration. This is a minimal identity fixture, not a production backup rehearsal. |
| Disposable DB `TestAuthVNextUpgradeFromPre015Postgres` | Pass | Applied all pre-015 platform migrations, inserted an existing verified user and legacy OTP policy, created a `pg_dump -Fc` archive, restored it into a separate disposable DB, then applied 015–018. Original DB stayed on the legacy schema; restored identity, verification and policy stayed intact; migration runner rerun succeeded. Recheck after any later auth migrations. |
| Disposable full-platform migrations and `TestSettingsDefaultsAndFinitePersist|TestUserAdministrationRequiresExplicitServerScope` | Pass | Migrations 001–018; ordinary project keys denied on six user-admin routes; exact scope succeeds; revoked key denied. |
| Disposable full-platform `TestIndependentEmailOTPPolicyPersistsAndIsOwnerScoped` | Pass | Owner GET/PUT/reload of independent email limits, other-owner denial, invalid limit 422. |
| Disposable full-platform `TestDisabledProviderRoutesRejectBeforeSideEffects` | Pass | Eleven direct HTTP paths covering email aliases, phone OTP/login and Google/Facebook initiation/callback all returned 403 `AUTH_PROVIDER_DISABLED`; no users or OTP rows were created. |
| Disposable full-platform `TestProjectKeyNegativeMatrixPostgres` | Pass | Missing, invalid, expired and revoked keys rejected; read-only key denied on login POST; valid key from another project cannot use a user's JWT. |
| Disposable full-platform `TestPublicProfileCannotAssignRolePostgres` | Pass | Public metadata `role=admin` returns 422, end-user JWT cannot call owner role endpoint, and stored role remains `user`. The fixture now injects the production IdentityService. |
| Disposable full-platform `TestVerifiedContactLinkingPostgres|TestContactLinkConflictAndReauthenticationPostgres` | Pass | Independent QA seeded hashed challenges locally, then exercised HTTP linking in both directions: stable user/session, verified flags, cross-user/project denial, wrong code, replay, wrong-password no-send and duplicate conflict 409. The conflict leaves challenge unconsumed after atomic transaction rollback. No provider call. |
| Frontend `npm run build` | Pass | TypeScript + production Vite build. Existing large-chunk warning only. |
| Auth UI harness | 10/10 pass | Provider readiness, lockout confirmation, OTP controls, Hormuud project-ledger display, SMS templates, typed custom-field defaults and owner metadata update. |
| API key UI harness | 21/21 pass | Privileged-scope confirmation, one-time secret copy, rotation and non-persistence. |
| JavaScript SDK `npm run typecheck && npm test -- --runInBand` | 180/180 pass | Existing 175 plus five candidate contract tests for optional email-change password, metadata and error code/retry fields. |
| JavaScript SDK `npm pack --dry-run --json` | Pass | Unpublished 0.5.2 candidate package contents and build. |
| Flutter SDK `flutter test --reporter compact` | 230/230 pass | Existing 225 plus five candidate contract tests, including phone registration metadata. |
| Flutter SDK `flutter analyze --no-pub` | No analyzer errors; exit 1 | 81 existing info-level lints; candidate test info lints were fixed. |
| Flutter SDK `flutter pub publish --dry-run` | Exit 65 | Package validation stopped on checked-in files modified in the intentional uncommitted worktree. It did not publish. |
| `git diff --check` | Pass | No whitespace errors. |

Focused disposable DB commands used `createdb -h /tmp` and `dropdb -h /tmp` with isolated names beginning `superso_otp_test_`, `superso_credit_test_`, `superso_identity_test_` or the full-platform fixture's required prefix. The corresponding `AUTH_OTP_TEST_DATABASE_URL`, `AUTH_CREDIT_TEST_DATABASE_URL`, `AUTH_IDENTITY_TEST_DATABASE_URL` and `MEDIA_TEST_DATABASE_URL` variables pointed to `postgres:///<disposable>?host=%2Ftmp&sslmode=disable`. Those databases were dropped after tests.

## Negative-case evidence and gaps

- Missing, invalid, revoked and expired keys are handled by the existing shared key policy. The privileged-route integration test specifically verifies an ordinary valid key is denied, an exact `users:admin` key is accepted, and revocation then denies it. Shared key policy package tests cover permission hierarchy and project isolation. No browser/mobile client should receive the privileged key.
- Provider unit and disposable HTTP tests verify explicit disable before handler side effects and lookup failure fail-closed. Direct HTTP aliases and both OAuth callback routes are covered. OAuth enabled execution remains a 501 stub and browser navigation cannot supply the required key header.
- Unknown OTP purposes fail before repository/delivery. Local DB tests cover concurrency and single-use; no real SMS/email delivery or provider billing result was tested.
- Identity tests cover reserved privilege fields, owner-only metadata, public redaction and database uniqueness. Role is a display/administration field, not an authorization grant; no new RBAC system is claimed. The phone uniqueness index uses the stored phone text; unified E.164 normalization and an upgrade-safe duplicate review remain unfinished.
- Hormuud remains intentionally unable to send. The ledger is dormant and not connected to an authenticated, billable-response-aware live adapter. Africa's Talking non-OTP notifications are outside the OTP credit gate. This is a release blocker for a claim of complete paid-send cost protection.
- There is no deployed cross-SDK end-to-end run, production migration dry run or real-provider balance/receipt verification. These require owner-controlled release work and cannot be inferred from local mocks.

## Continuation run, 2026-12-04 (supersedes earlier counts)
| Check | Result |
|---|---|
| `.run/gate.sh -v` (full Go suite, disposable local PostgreSQL) | 288 pass, 0 fail, 1 skip (web SDK interop), after two rounds of review fixes |
| Previously failing: SMS ledger project deletion | fixed by migration 021 and retention test |
| Previously failing: identity migration test | fixture was incomplete (missing auth_002 and public_id); product code unchanged; Development has 0 null public_id |
| Dashboard jsdom harnesses and unit tests (tools in ignored `.run/ui-tools`) | 116/116; api-keys, auth, accessibility rerun after the prefix change: 21, 10, 4 pass |
| JS SDK typecheck, build, tests, pack and publish dry run | 180/180; dry runs pass |
| Flutter test / analyze / publish dry run | 230/230; analyze exit 1 (81 info lints); dry run exit 65 (uncommitted files) |
| `local/smoke-auth.mjs` with built JS SDK, both stages | 12/12 each |
| `local/verify-auth.py` | 0 failures |
Not run: real email, SMS, OAuth or payment; Flutter SDK against a live local backend; load; browser screenshots of themes and narrow view.

Regression found and fixed during this run: a repository edit broke the user INSERT; 286 tests passed regardless, and the live SDK smoke test failed on both stages. `TestPublicRegistrationPersistsUserPostgres` now covers it.

`go test -race` (reviewer run, before the last fixes): one race in the `apikey/tests` Fiber shutdown, apparently test-harness code; origin not determined.

## 6 December 2026 continuation — current evidence
- First full `.run/gate.sh` (disposable local PostgreSQL, no shared stages) found two failures: nullable password hash prevented fresh passwordless reauthentication; deletion coverage omitted intentionally retained `auth_sms_audit`. Both repaired, preserving audit retention.
- Focused `.run/gate.sh` with `PKGS='./internal/modules/apikey/tests ./internal/modules/auth/service ./internal/modules/extauth/repository ./internal/modules/extauth/tests ./internal/modules/auth/credit ./pkg/event'`: all six packages passed with DB fixtures enabled. Includes login/session reauthentication, both mock OAuth providers, OTP quotas, identity and paid-dispatch guards.
- JS SDK typecheck and full suite: 187 passed, no failures.
- Frontend production build: passed (existing bundle-size warning). Auth UI: 11/11 passed, including OAuth return allowlist validation.
- Optional email project aggregate hour/day/rolling-30-day quotas persist in `email_policy` JSON; admission counts all email destinations under the project lock. Zero preserves prior aggregate behavior. Test proves changing destination and IP cannot evade a project day quota.
- SMS gate review fixed a real no-cap accounting failure bypass: every SMS now reserves transactionally or rejects before dispatch. Pinned integrations that are unavailable, disabled, cross-project or wrong-channel cannot fall back silently. Focused package and PostgreSQL gate tests passed.

Final 6 December full Go gate passed with disposable DB fixtures. Flutter237/237, JS187/187, frontend build, auth UI11/11 passed. Subsequent reset transaction/policy repair passed focused extauth repository and HTTP suites. Independent review accepted email quotas/SMS/lookup/OAuth UI; found and prompted correction of reset password-policy enforcement. No live delivery or shared-stage migration was performed.

## Candidate 6, 2026-12-07
Go 316 pass / 0 fail / 1 skip; JS SDK 187/187, pack dry run ok; Flutter 237/237; dashboard auth 15/15, api-keys 21/21, accessibility 4/4; smoke 14/14 per stage; account checks 0 failures. OAuth tested only against a fake provider.

## Candidate 7, 2026-12-07
Go 327 pass / 0 fail / 1 skip; dashboard: admin-access 17, analytics 9, api-keys 21, auth 17, database 3, website-settings 11, accessibility 4, api-client and export 10, unit 31 — all pass; production build ok; JS SDK 187/187, npm pack and publish dry runs ok; Flutter 237/237, analyze 81 info (no errors), publish dry run exit 65 (uncommitted files only); smoke 14/14 per stage; account checks 0 failures. Hormuud tested only against a fake gateway; no real provider contacted.
