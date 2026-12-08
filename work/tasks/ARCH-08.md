# ARCH-08: Workstream C — generic authorization (policies, roles, trusted key, users.*)
Hierarchy: Product → Platform → ARCH-01 → ARCH-08
- Initiative / feature: ARCH-01 implementation (owner approval 2026-12-08, master implementation mission)
- Status: passed (deployed 20b7625 to Production 2026-12-08 13:38 UTC; existing projects report-only for notifications/storage/ai)
- Owner: project owner
- Responsible agent: Claude (implementation); independent AI reviewers (verification)
- Dependencies: ARCH-03, ARCH-04
- Affected files: backend/internal/authz (new; `pkg/policy` was taken), database, extauth, apikey, notification, storage, ai, payment gate
- Plan: [ARCH-01 plan](../../audits/superso_general_purpose_architecture/21_FINAL_IMPLEMENTATION_PLAN.md)
- Backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact: recorded in the implementation report for this task

## Acceptance
See the ARCH-01 plan documents (18_TESTING_AND_ACCEPTANCE_PLAN.md) and audits/superso_general_purpose_architecture/implementation/.

## Checkpoint (2026-12-08, uncommitted working tree)

Done (Claude, tested):
- `internal/authz`: expression grammar (true/false/public/auth/owner/owner_field/role/any/all; depth 3, 8 leaves, 4 role lookups), evaluator with memoized role lookups, list scopes → server-side filters, role-source protection check, policy store (`project_policies`, `project_security_settings`; migration `authz_001_policies` with report_only rows for existing projects), `Checker` (report-only logs + allows), process default. Unit tests 5/5.
- `api_keys.trusted_server` (migration `apikey_003_trusted_server`), model/repository scan; `extauth/middleware/policy.go` (IsTrustedServer, PolicySubject, CheckPolicy → 403 POLICY_DENIED / 503 POLICY_UNAVAILABLE, RequirePolicy).
- Database: rules service uses authz (Expr/Allow/Scope, validation INVALID_RULES 400, ROLE_SOURCE_NOT_PROTECTED 422 at save/deploy/delete incl. project default and service policies, EnsureDefault provisions role sources write-protected); SDK handlers: per-document ownership (get/put/patch/delete/restore/exists), create with data, list/query/count ownership filters (SQL), bulk/batch per operation, collection rename/delete → `database.manage` policy or trusted key, role sources cannot be renamed/deleted (409 ROLE_SOURCE_IN_USE); trusted key bypasses rules. Realtime collection subscriptions keep evaluating the read rule without a document (ownership rules fail closed).
- Payments gate also accepts `trusted_server` keys and the `payments.merchant` policy for signed-in users.
- Tests: `extauth/tests/arch08_database_test.go` (5 tests) + updated A0 tests; database/realtime/authz/extauth suites green with -race except the services agent's unfinished file.

In progress (background agents stopped by a usage limit, resume after reset; partial edits present and building):
- Agent "trusted keys and user admin policies": apikey dto/validator/repository (trusted toggle + IP/TRUSTED_PROXIES validation), extauth middleware/apikey.go PrivilegedUserKey, routes/handler/user_admin.go (users.* policies, POST /v1/users, guardrails, AUD-019) — stopped while editing the apikey repository.
- Agent "notification/storage/AI policies": notification/storage/ai SDK routes + inbox guard, tests `arch08_services_test.go` (2 failing: notification_inapp table missing in test env; storage upload test sends JSON instead of multipart).

- Owner API `internal/modules/security` (GET/PUT/DELETE policies, GET/PUT modes; owner-only; INVALID_POLICY, UNKNOWN_POLICY, ROLE_SOURCE_NOT_PROTECTED), wired in cmd/api; test TestARCH08SecurityOwnerAPI.
- Realtime: collection subscriptions need a read rule granting everything (ownership rules fail closed, no leak). Documented limitations: a per-document channel under an "owner" rule is denied even for the owner; trusted keys get no realtime bypass (hub authorizer has no key context).

- Agents completed (2026-12-08): user administration (trusted toggle validation, PrivilegedUserAccess with users.* policies, POST /v1/users, self-action 409, AUD-019 → 404, audit) and services (notifications.send, InboxGuard, storage.manage/write, ai.chat, report-only modes). Full suite 37/37 packages.
- Independent review round 1 (AI): FAIL — F1 self-promotion via role-only rule containing owner (HIGH), F2 cursor oracle, F3 explain leak, F4 planted role documents not listed, F5 EnsureDefault/save race, F6 default fallback on read error, F7 realtime denies ownership rules, F8 protected targets missing; IP validation gaps. Fixed: F1-F6 and IP validation (tests TestARCH08ReviewFindings); recorded: F7 (fails closed), F8 (open, documented), correction 7 → ARCH-14. Round 2: PASS-WITH-CORRECTIONS (R1, R2 Low; deferrals agreed).

- Committed `20b7625`; Staging 27/27 (+ B 23/23, ARCH-13 23/23 on the same binary); report [AUTHORIZATION_IMPLEMENTATION_REPORT](../../audits/superso_general_purpose_architecture/implementation/AUTHORIZATION_IMPLEMENTATION_REPORT.md); release script `release-deploy-20b7625.sh`.

## Evidence
(recorded as work proceeds)

## Session history
- 2026-12-08 Claude: registered.
- 2026-12-08 Claude: C implementation started; checkpoint recorded above.
