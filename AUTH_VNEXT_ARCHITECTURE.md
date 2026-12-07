# Auth vNext architecture and baseline

## Baseline

Commit `c167bcec7dc8513112422670799d89e9ddd05414` (2026-12-03). Go/Fiber serves dashboard routes at `/api/v1/projects/:projectId/auth/*` and public SDK routes at `/v1/auth/*` and `/v1/users/*`. PostgreSQL is the system of record. React dashboard pages are in `frontend/src/pages/projects/auth`; SDK source trees are `supersosdk` and `superso_flutter_sdk`. The two supplied v0.5.1 ZIPs are skill references, not SDK source. See [AUTH_SDK_COMPATIBILITY.md](AUTH_SDK_COMPATIBILITY.md).

The baseline `go test ./internal/modules/auth/... ./internal/modules/extauth/...` passed, as did `npm --prefix frontend run build`. These are source/build checks, not live provider or production checks.

## Trust boundaries and decisions

1. **Dashboard owner**: platform JWT plus project ownership check, used for provider settings, user directory, integrations, OTP settings, and usage. Config changes must be persisted and audited.
2. **Public end user**: project API key identifies a project; end-user JWT identifies the account. Public routes must check persisted provider policy at request time. OTP and contact operations require a project, purpose and actor binding.
3. **Privileged user administration**: baseline `/v1/users/*` routes used the same read/write/delete project key classes as public authentication. This was excess authority for a valid key shipped to an untrusted client, not unauthenticated access. The owner approved tightening this boundary after audit on 2026-12-03. The local implementation adds exact `users:admin` to the existing key lifecycle and retains the route's action permission. Existing trusted SDK callers need a newly scoped owner-issued key; browser/mobile apps must not receive it.
4. **Delivery**: email (Resend) and SMS (Africa's Talking or Hormuud) are distinct transports. Migration 018 adds an optional email policy override; NULL retains legacy limits. Transactional OTP admission runs before challenge creation/dispatch and serializes by project. A separate prepaid ledger models reservations and uncertain outcomes, but is not yet connected to a live Hormuud adapter.
5. **Hormuud**: source audit found two independent send adapters: `internal/modules/notification/provider/sms` contained an Africa's Talking placeholder under the Hormuud name, while `pkg/messaging/hormuud.go` contained a live Hormuud HTTP send path used by `MessageLogService` and `event.Engine`. `NotificationServices.resolveSMSProvider` also selected Africa's Talking then Hormuud when no provider was explicitly chosen. All paths need one cost reservation gate or must fail closed. The local credit ledger is an estimate/authorization layer, not evidence of provider balance or successful live delivery.

   Hormuud's [official SMS API PDF](https://business.hormuud.com/Documentation.pdf) documents bearer token and Basic Auth flows, `POST /api/SendSMS`, response codes and `Data.Details.TotalSMS`. Its [generated API reference](https://smsapi.hormuud.com/Help/Api/POST-api-SendSMS) additionally marks `senderid`, `mType`, and `eType` as required, while the PDF's request table calls `senderid` optional. The [business pricing page](https://business.hormuud.com/) lists the prepaid Business Level package. Implementations must account for this documentation discrepancy and still require account-specific credential, tariff, balance and billing verification before a live release. No provider endpoint was called in this worktree.

## Current route baseline

All 28 SDK HTTP method/path pairs from the mission are registered in `backend/internal/modules/extauth/routes/extauth_routes.go`. Core `/auth/register` and `/auth/login` delegate to email handlers. Google and Facebook initiation/callback routes exist as stubs, so their presence is not OAuth readiness. The dashboard has Users, Providers, Integrations, Templates, Usage and Settings. Provider rows persist in `auth_provider_configs`; the baseline public routes did not use these rows for enforcement. OTPs are in `auth_otps`; project policy is `auth_otp_policy`.

## Compatibility and deployment order

Additive migrations must precede backend code that reads new columns/tables. Backend policy and accounting must deploy before dashboard controls advertise enforcement. Existing project policy must be backfilled conservatively; an absent provider row cannot silently disable established users. Keep existing sessions unless an owner explicitly elects revocation. Never change existing unlimited token/session settings as a side effect of this mission; flag them in release review. Public typed additions can use optional fields, while existing 0.5.1 paths, envelopes, OTP string codes and token capture stay stable.

Migrations 015–018 passed fresh disposable PostgreSQL tests, including duplicate-identity preflight behavior and concurrent admission. OTP verification locks its row while enforcing attempt limits and single use. Verified contact linking consumes the actor-bound challenge and updates the email/phone in one database transaction, with conflict rollback. Owner-managed project metadata is validated on registration, first phone login and profile patch; owner-only fields are redacted from public user responses. Role is an owner-managed label and does not authorize requests. Both SDK source trees contain unpublished 0.5.2 candidates. Google/Facebook still return 501, and Hormuud sends fail closed. No production migration, deployment, real OTP dispatch, SDK publication, GitHub push or live provider balance verification was performed in this worktree.

## Update 2026-12-04
Migration 021 keeps SMS credit history after project deletion. Migration 020 is unregistered and the OAuth handler unwired (ADR-0003). With phone registration closed, OTP sends are detached from the request and suppressed for numbers without a usable account. Email OTP identity is ASCII case-folded.
