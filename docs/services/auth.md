# Auth service

Status: source overview reviewed 2026-12-06, `c167bce` plus existing uncommitted changes. Owner: project owner. Registration snapshots below are explicitly historical; current source and canonical AUTH records win. No runtime verification in this documentation mission.

## Current evidence boundary — 7 December 2026

The [release registry](../../releases/RELEASE_REGISTRY.md) records release34d0d57 and both SDK0.5.2 publications; these are existing owner release records, not fresh deployment/provider verification here. The source overview and route tables below remain dated static evidence. [Latest AUTH status](../../AUTH_VNEXT_STATUS.md#status-2026-12-07-current-supersedes-earlier-tables) governs acceptance; live billing/delivery and actual OAuth provider sign-in remain unverified.

## Overview
Application end-user identity for each project: email/password, email and phone OTP, sessions, devices, user administration, plus owner configuration (providers, templates, policies, integrations, usage). Platform operators are a separate identity (see [platform](platform.md)).

## Architecture
`auth` is the dashboard/configuration side; `extauth` is the public SDK side. PostgreSQL is the system of record.
Source: [backend/internal/modules/auth](../../backend/internal/modules/auth), [backend/internal/modules/extauth](../../backend/internal/modules/extauth).

## API contract
Dashboard: `/api/v1/projects/:projectId/auth/*`. SDK: `/v1/auth/*`, `/v1/users/*`. Existing reference: [docs/auth.md](../auth.md) (may predate AUTH VNEXT).
The following route tables preserve the 4 December static inventory as historical evidence, including old line numbers. They are not a complete current API contract. Current registrations: [dashboard](../../backend/internal/modules/auth/routes/auth_routes.go) and [SDK](../../backend/internal/modules/extauth/routes/extauth_routes.go).

<details><summary>55 registrations in <code>backend/internal/modules/auth/routes/auth_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/projects/:projectId/auth/integrations/` | 34 |
| GET | `/api/v1/projects/:projectId/auth/integrations/:provider` | 35 |
| PUT | `/api/v1/projects/:projectId/auth/integrations/resend` | 36 |
| PUT | `/api/v1/projects/:projectId/auth/integrations/africastalking` | 37 |
| PUT | `/api/v1/projects/:projectId/auth/integrations/hormuud` | 38 |
| PUT | `/api/v1/projects/:projectId/auth/integrations/google` | 39 |
| PUT | `/api/v1/projects/:projectId/auth/integrations/facebook` | 40 |
| DELETE | `/api/v1/projects/:projectId/auth/integrations/:id` | 41 |
| GET | `/api/v1/projects/:projectId/auth/providers/` | 45 |
| GET | `/api/v1/projects/:projectId/auth/providers/:provider` | 46 |
| PUT | `/api/v1/projects/:projectId/auth/providers/email` | 47 |
| PUT | `/api/v1/projects/:projectId/auth/providers/google` | 48 |
| PUT | `/api/v1/projects/:projectId/auth/providers/facebook` | 49 |
| PUT | `/api/v1/projects/:projectId/auth/providers/phone` | 50 |
| GET | `/api/v1/projects/:projectId/auth/users/` | 54 |
| POST | `/api/v1/projects/:projectId/auth/users/` | 55 |
| GET | `/api/v1/projects/:projectId/auth/users/:userId` | 56 |
| PATCH | `/api/v1/projects/:projectId/auth/users/:userId/role` | 57 |
| PATCH | `/api/v1/projects/:projectId/auth/users/:userId/metadata` | 58 |
| POST | `/api/v1/projects/:projectId/auth/users/:userId/disable` | 59 |
| POST | `/api/v1/projects/:projectId/auth/users/:userId/enable` | 60 |
| POST | `/api/v1/projects/:projectId/auth/users/:userId/reset-password` | 61 |
| DELETE | `/api/v1/projects/:projectId/auth/users/:userId` | 62 |
| GET | `/api/v1/projects/:projectId/auth/users/:userId/sessions` | 64 |
| DELETE | `/api/v1/projects/:projectId/auth/users/:userId/sessions/:sessionId` | 65 |
| GET | `/api/v1/projects/:projectId/auth/users/:userId/devices` | 66 |
| POST | `/api/v1/projects/:projectId/auth/users/:userId/devices/:deviceId/trust` | 67 |
| DELETE | `/api/v1/projects/:projectId/auth/users/:userId/devices/:deviceId/trust` | 68 |
| GET | `/api/v1/projects/:projectId/auth/users/:userId/activity` | 69 |
| GET | `/api/v1/projects/:projectId/auth/users/:userId/security` | 71 |
| PUT | `/api/v1/projects/:projectId/auth/users/:userId/security` | 72 |
| DELETE | `/api/v1/projects/:projectId/auth/users/:userId/security` | 73 |
| GET | `/api/v1/projects/:projectId/auth/identity/fields` | 76 |
| PUT | `/api/v1/projects/:projectId/auth/identity/fields` | 77 |
| GET | `/api/v1/projects/:projectId/auth/templates/` | 81 |
| GET | `/api/v1/projects/:projectId/auth/templates/:type` | 82 |
| PUT | `/api/v1/projects/:projectId/auth/templates/:type` | 83 |
| GET | `/api/v1/projects/:projectId/auth/message-logs` | 86 |
| GET | `/api/v1/projects/:projectId/auth/usage` | 89 |
| GET | `/api/v1/projects/:projectId/auth/usage/credits` | 90 |
| GET | `/api/v1/projects/:projectId/auth/settings/` | 94 |
| PUT | `/api/v1/projects/:projectId/auth/settings/` | 95 |
| GET | `/api/v1/projects/:projectId/auth/settings/security` | 97 |
| PUT | `/api/v1/projects/:projectId/auth/settings/security` | 98 |
| GET | `/api/v1/projects/:projectId/auth/settings/otp` | 100 |
| PUT | `/api/v1/projects/:projectId/auth/settings/otp` | 101 |
| GET | `/api/v1/projects/:projectId/auth/settings/notifications` | 103 |
| GET | `/api/v1/projects/:projectId/auth/settings/notifications/:event` | 104 |
| PUT | `/api/v1/projects/:projectId/auth/settings/notifications/:event` | 105 |
| GET | `/api/v1/projects/:projectId/auth/webhooks/` | 109 |
| POST | `/api/v1/projects/:projectId/auth/webhooks/` | 110 |
| GET | `/api/v1/projects/:projectId/auth/webhooks/:webhookId` | 111 |
| PUT | `/api/v1/projects/:projectId/auth/webhooks/:webhookId` | 112 |
| DELETE | `/api/v1/projects/:projectId/auth/webhooks/:webhookId` | 113 |
| GET | `/api/v1/projects/:projectId/auth/webhooks/:webhookId/deliveries` | 114 |

</details>

Source: [backend/internal/modules/auth/routes/auth_routes.go](../../backend/internal/modules/auth/routes/auth_routes.go)

<details><summary>35 registrations in <code>backend/internal/modules/extauth/routes/extauth_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/v1/auth/register` | 89 |
| POST | `/v1/auth/login` | 90 |
| POST | `/v1/auth/logout` | 91 |
| POST | `/v1/auth/refresh` | 92 |
| GET | `/v1/auth/me` | 95 |
| PATCH | `/v1/auth/profile` | 96 |
| DELETE | `/v1/auth/account` | 97 |
| POST | `/v1/auth/email/register` | 101 |
| POST | `/v1/auth/email/login` | 102 |
| POST | `/v1/auth/email/send-verification` | 103 |
| POST | `/v1/auth/email/verify` | 104 |
| POST | `/v1/auth/email/change` | 105 |
| POST | `/v1/auth/email/confirm-change` | 106 |
| POST | `/v1/auth/email/forgot-password` | 107 |
| POST | `/v1/auth/email/reset-password` | 108 |
| POST | `/v1/auth/email/send-otp` | 109 |
| POST | `/v1/auth/email/verify-otp` | 110 |
| POST | `/v1/auth/phone/send-otp` | 114 |
| POST | `/v1/auth/phone/verify-otp` | 115 |
| POST | `/v1/auth/phone/login` | 116 |
| POST | `/v1/auth/phone/change` | 117 |
| POST | `/v1/auth/phone/confirm-change` | 118 |
| GET | `/v1/auth/google` | 121 |
| GET | `/v1/auth/google/callback` | 122 |
| GET | `/v1/auth/facebook` | 123 |
| GET | `/v1/auth/facebook/callback` | 124 |
| GET | `/v1/auth/devices` | 127 |
| POST | `/v1/auth/devices/:id/trust` | 128 |
| DELETE | `/v1/auth/devices/:id/trust` | 129 |
| GET | `/v1/users/` | 135 |
| POST | `/v1/users/disable` | 136 |
| POST | `/v1/users/enable` | 137 |
| GET | `/v1/users/:id` | 138 |
| PATCH | `/v1/users/:id` | 139 |
| DELETE | `/v1/users/:id` | 140 |

</details>

Source: [backend/internal/modules/extauth/routes/extauth_routes.go](../../backend/internal/modules/extauth/routes/extauth_routes.go)

## Data model
`auth_*` tables and `message_logs`; migrations in [backend/internal/modules/auth/migrations](../../backend/internal/modules/auth/migrations) and [backend/internal/modules/extauth/migrations](../../backend/internal/modules/extauth/migrations). Current source registers auth 015–023, including 020 OAuth, 021 ledger retention, 022 login protection and 023 SMS dispatch limits. This is source registration, not database application proof. Applied shared migrations must not be edited.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `auth_activity` | yes | auth_users, projects |
| `auth_devices` | yes | auth_users, projects |
| `auth_identity_fields` | yes | projects |
| `auth_integrations` | yes | projects |
| `auth_notification_policy` | yes | projects |
| `auth_oauth_flows` | yes | auth_users, projects |
| `auth_otp_policy` | yes | projects |
| `auth_provider_configs` | yes | projects |
| `auth_security_policy` | yes | projects |
| `auth_sessions` | yes | auth_users, projects |
| `auth_settings` | yes | projects |
| `auth_sms_credit_accounts` | no | — |
| `auth_sms_credit_events` | no | auth_sms_credit_accounts, auth_sms_credit_reservations |
| `auth_sms_credit_packages` | no | auth_sms_credit_accounts |
| `auth_sms_credit_project_limits` | yes | auth_sms_credit_accounts, projects |
| `auth_sms_credit_reconciliations` | no | auth_sms_credit_accounts |
| `auth_sms_credit_reservations` | yes | auth_sms_credit_accounts, auth_sms_credit_packages, projects |
| `auth_sms_credit_tariffs` | no | auth_sms_credit_accounts |
| `auth_templates` | yes | projects |
| `auth_user_role_audit` | yes | admins, auth_users, projects |
| `auth_user_security_overrides` | yes | auth_users, projects |
| `auth_users` | yes | projects |
| `auth_webhook_deliveries` | no | auth_webhooks |
| `auth_webhooks` | yes | projects |
| `message_logs` | yes | auth_integrations, auth_users, projects |
| `auth_otps` | yes | auth_users, projects |

## Security
Project API key identifies the project; end-user JWT identifies the user. Working-tree candidate adds exact `users:admin` scope on `/v1/users/*` (valid client keys previously had excess authority; requests were already authenticated). Since PLAT-01 the dashboard no longer offers `users:admin`; enforcement and existing grants are unchanged ([platform](platform.md#dashboard-permission-options)). Details: [security audit](../../AUTH_VNEXT_SECURITY_AUDIT.md), [provider matrix](../../AUTH_PROVIDER_POLICY_MATRIX.md).

## SDK integration
JS: [supersosdk/src/auth](../../supersosdk/src/auth). Flutter: [superso_flutter_sdk/lib/src/auth](../../superso_flutter_sdk/lib/src/auth). Existing reference: [AUTH_SDK_COMPATIBILITY.md](../../AUTH_SDK_COMPATIBILITY.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
Go tests under both modules (several need disposable-database variables), `frontend/tests/auth`, `supersosdk/tests/auth-vnext-contract.test.ts`, `superso_flutter_sdk/test/auth_vnext_candidate_test.dart`, `acceptance/auth`.

Risk-based acceptance required before release: valid and invalid login; disabled providers rejected before side effects; OTP send and verify limits and replay; session expiry, refresh, logout, revocation; ordinary key denied on user administration; cross-project isolation; existing 0.5.1 SDK calls unchanged.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
Chronological feature acceptance: [AUTH_VNEXT_STATUS.md](../../AUTH_VNEXT_STATUS.md) is canonical. The 2026-12-04 compile break was resolved fail-closed (see [ENG-015](../../work/tasks/ENG-015.md)); That fail-closed checkpoint is historical; later source includes the approved redirect/PKCE handoff. Live Google/Facebook verification remains pending.

## Current vNext contract additions (static review, 6 December)

- Google/Facebook owner configuration includes exact application return-URL allowlists and registration policy. SDK `POST /v1/auth/{google,facebook}/start` and `/complete` use the project key; browser redirect/callback legs use persisted one-use state and PKCE handoff, not an embedded privileged key. Callback base configuration must match the stage. Existing URL builders are not proof of live provider readiness. [ADR-0003](../decisions/ADR-0003-oauth-completion-handoff.md) records the approved handoff decision.
- SMS routing (PLAT-02, 2026-12-07): every SMS template, OTP SMS included, is delivered through the integration selected in that template (any SMS provider of the project: Hormuud SMS or Africa's Talking). With "Use provider default" the most recently updated enabled SMS integration is used. A selected integration that is disabled or deleted refuses delivery; there is no fallback to another provider. The Phone provider's own integration field is stored but does not route sends. Saving a template validates that its integration belongs to the project and matches the channel (422 otherwise).
- Hormuud ledger readiness (`send_ready`, `blocked_reason` on the credit account list and detail) uses the same rules as `Store.Reserve`: account enabled with caps enforced, project attached, a started and unexpired package with unreserved credits, and an enabled tariff. Reasons: `no_credit_account`, `credit_account_disabled`, `project_not_attached`, `credit_caps_not_enforced`, `no_package`, `package_not_started`, `package_expired`, `insufficient_credits`, `no_enabled_tariff`. A recorded provider balance stays separate from the local estimate and never creates or removes spendable credits.
- Dashboard statuses show configuration only (Enabled, Disabled, Configured, Credentials failed, Not configured); they never claim a delivered SMS or completed sign-in.
- Account status (PLAT-03, owner API `account_status`/`identity_verified`, list filters, Usage count): phone accounts by `phone_verified`; Google/Facebook by a provider-verified email or a completed provider sign-in; email/password by `verified` (email). Disabled always wins. `/v1` responses are unchanged.
- Owner profile edit (PLAT-03): `PATCH /api/v1/projects/:projectId/auth/users/:userId/profile` accepts only full_name, username, email, phone, country, timezone (strict JSON). A new email/phone is stored unverified; the account's existing sign-in identity cannot be removed; conflicts return 409; each edit is audited as `profile_updated_by_owner` (actor and field names only). An edit does not revoke sessions or pending change codes.
- Provider enforcement: every SDK register/login/OTP route passes `ProviderPolicy` (403 `AUTH_PROVIDER_DISABLED` before any user, OTP, SMS or credit); OAuth start/complete and the browser callback re-check provider and integration. A project without a saved provider row keeps email/phone usable (pre-control default); Google/Facebook need an enabled provider and integration.
- Hormuud send request (PLAT-02 incident, 2026-12-07): `POST /api/SendSMS` with a Bearer token and the body `{mobile, message}` plus `senderid` when one is configured. `mobile` is the 9-digit Somali national number for `+252` destinations (the public API still takes E.164). `refid` and `validity` are not sent: Production requests carrying them were refused with the undocumented code 209 while the minimal documented request delivered. The dashboard "default validity" setting is therefore stored but has no effect; OTP expiry is enforced by Superso. Hormuud's ResponseMessage is kept, sanitized, in the message log for failures.
- Owner routes add `/usage/metrics` and `/sms/limits` plus credit account/package/tariff/reconciliation management. The shared SMS dispatch gate, not a dashboard badge, must govern every paid path. Real Hormuud transport remains fail closed pending account/billing evidence; local reservation and mock success are not live delivery.
- Email policy has separate send/verification limits and optional project hour/day/rolling-30-day quotas. Phone identity uses conservative international canonicalization with legacy compatibility; migration preflight prevents silent duplicate merging.
- Passwordless contact reauthentication is session-bound; verified contact completion is transactional. Password reset policy, session revocation and OTP consumption are covered by later local fixtures. Role is an owner-managed label, not a backend permission grant.

[Canonical status](../../AUTH_VNEXT_STATUS.md), [security findings](../../AUTH_VNEXT_SECURITY_AUDIT.md), [provider matrix](../../AUTH_PROVIDER_POLICY_MATRIX.md), [contract delta](../../AUTH_API_CONTRACT_DIFF.md), [SDK compatibility](../../AUTH_SDK_COMPATIBILITY.md) and [test evidence](../../AUTH_VNEXT_TEST_REPORT.md) retain the actual acceptance history. Old descriptions in those chronological reports must not override their newest checkpoint. Documentation completeness is separate from AUTH implementation and release readiness.
