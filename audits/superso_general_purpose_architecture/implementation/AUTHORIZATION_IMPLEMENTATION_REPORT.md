# Authorization policy report — Workstream C (ARCH-08)

Status: **passed — deployed to Production 2026-12-08 13:38 UTC** ([VPS report](VPS_DEPLOYMENT_REPORT.md)); implemented (commit `20b7625`), full suite green, independent security review (AI) round 1 FAIL → fixes → round 2 PASS-WITH-CORRECTIONS (no blocking findings), Staging 27/27. SDK 0.6.0 (published) and the dashboard (deployed `a62c4f7`) followed.

## What changed

| Area | Behaviour |
|---|---|
| Policy grammar (`internal/authz`) | `true/false/"public"/"auth"/"owner"`, `{"owner_field": f}`, `{"role": {collection, field, in}}`, `{"any": [...]}`, `{"all": [...]}`; depth 3, 8 conditions, 4 role lookups per request; unknown forms deny and are rejected at save (`INVALID_RULES`) |
| Roles | stored in the developer's own collection (`<collection>/<userId>`), read with service privilege, scoped to the project, soft-deleted ignored; revocation on the next request |
| Role-source protection | every collection referenced by a role expression (rules or service policies) must have create/update/delete rules that are `false` or role-only (no `auth`/`public`/`owner`/`owner_field`), checked at save, deploy and delete incl. the project default (`ROLE_SOURCE_NOT_PROTECTED` 422); new role sources are provisioned write-protected; a user can never create/update/restore their own role document; role sources cannot be renamed or deleted (`ROLE_SOURCE_IN_USE`); owner review list `GET …/security/role-sources/review` |
| Database | ownership per document (get/put/patch/delete/restore/exists), ownership filters on list/query/count and on query cursors; batch/bulk per operation; `database.manage` (default deny) or trusted key for collection rename/delete; `explain` only for trusted keys |
| Trusted server key | `api_keys.trusted_server` (opt-in); requires public Allowed IPs (no loopback/private/CGNAT/link-local, IPv4 ≥ /16, IPv6 ≥ /32), no Allowed Domains, `TRUSTED_PROXIES` configured; bypasses project policies inside its project; legacy `users:admin` keys are not converted |
| `/v1/users` | trusted key, legacy `users:admin` (unchanged scope) or a signed-in user allowed by `users.read/create/update/disable/delete` (default deny); new `POST /v1/users`; self update/disable/delete 409; unknown/cross-project ids 404 (AUD-019); audit entries |
| Notifications | send/broadcast/trigger/schedules/test/retry → `notifications.send` (default deny); inbox user taken from the token (`FORBIDDEN_USER` for another id), no project-wide list for non-trusted callers |
| Storage / AI | bucket management → `storage.manage` (deny); upload/delete → `storage.write` (`"auth"`); AI chat → `ai.chat` (`"auth"`) |
| Enforcement modes | `project_security_settings`: **existing projects start report-only** for notifications/storage/AI (logged + `X-Superso-Policy: would-deny` header); projects created after the release are enforced; owner switches per service |
| Payments | the `payments:server` gate also accepts trusted keys and the `payments.merchant` policy for signed-in users |
| Owner API | `/api/v1/projects/:id/security/{policies,modes,role-sources/review}` (owner only) |

Migrations (additive): `apikey_003_trusted_server`, `authz_001_policies` (tables + report-only rows for existing projects). Rollback: binary swap; the old binary ignores the new tables/column and evaluates new rule forms as deny (fail closed).

## Verification

| Check | Result |
|---|---|
| Unit + integration tests (`internal/authz`, `extauth/tests/arch08_*`, updated A0 tests) | 18 ARCH08 tests + evaluator tests pass; `-race` clean on touched packages |
| Full Go suite | 37 packages ok |
| Independent review round 1 (AI) | FAIL: F1 self-promotion via a role-only rule containing `owner` (HIGH), F2 cursor oracle, F3 explain leak, F4 planted role documents, F5 save race, F6 default fallback on read error (+ IP validation gaps) — all fixed, regression test `TestARCH08ReviewFindings` |
| Independent review round 2 (AI, reran adversarial tests on fresh copy) | PASS-WITH-CORRECTIONS; remaining Low: R1 role-only ≠ admin-only (document + dashboard warning), R2 review list misses later-updated self-written values and stops at 10 000 documents/collection |
| Staging (`evidence/staging_c_authz_verify.mjs`, binary from `20b7625`) | 27/27 ([result](evidence/staging_c_authz_result.json)); migrations applied; B payment 23/23 and ARCH-13 23/23 re-run on the same binary |

Security criteria (18): 1, 3, 5, 7, 8, 9, 11 verified; 2 verified after F1/F4 fixes; 4 partial (finite end-user tokens elsewhere rely on expiry — unchanged); 6 not separately re-verified; 10 verified after F3.

## Compatibility for existing applications

Immediate on deploy (not covered by report-only):
- `GET /v1/notifications/inbox/all` with a key only → 403 `TRUSTED_KEY_REQUIRED`; `GET /inbox` without `user_id` → 400 (was: every user's notifications).
- SDK collection rename/delete need `database.manage` or a trusted key.
- Saving a rule with an unknown expression → 400 (stored unknown forms already denied at runtime).
- Stored rules that already say `"owner"` (documented in an old model comment, denied until now) start granting access to the document owner; the release pre-check counts such rows.
- Bulk writes under `owner_field` may partly succeed (per-document deny).
- Non-trusted `explain` silently omitted.

Report-only for existing projects (logged, header): key-only notification send, inbox by `user_id`, storage writes/management, AI chat without a user. New projects are enforced.

## Known limitations / open

- F7: realtime subscriptions to collections whose read rule needs ownership are refused (fail closed), not filtered.
- F8: protected targets for `/v1/users` not implemented (an app admin allowed `users.disable` can act on other admins; self-actions blocked).
- R1, R2 above; per-project rules lock is in-process (single API instance).
- Review-S correction 7 (token `aud`/`typ`, HKDF keys) → ARCH-14 (owner decision).

## SDK impact

| Component | Impact |
|---|---|
| Backend | minor (new routes, codes, columns, tables) |
| JS / Flutter SDK | **minor → 0.6.0** (planned): `users.create`, typed policy errors (`POLICY_DENIED`, `ROLE_SOURCE_*`, `FORBIDDEN_USER`, `TRUSTED_KEY_REQUIRED`), inbox without `user_id`, strict base URL, removal of deprecated queue/logs methods |
| JS / Flutter skill | update with 0.6.0 (roles in own collections, policies, trusted keys, report-only) |
