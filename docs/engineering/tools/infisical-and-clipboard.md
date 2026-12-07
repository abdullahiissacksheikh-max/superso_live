# Infisical and credential entry

Status: documentation verified against source and local CLI help, 6 December 2026. Owner: project owner; maintainer: engineering lead. Runtime integration and access isolation remain pending. This runbook grants no secret access.

Infisical Cloud US (`https://app.infisical.com`, CLI API domain `https://app.infisical.com/api`) is the selected central resource. Organization: **Personal Engineering Center**. Application project: **Superso Live**. Dedicated inbox tooling uses a different project, **Global Engineering Tools**; see [MailSlurp](mailslurp-testing.md). These projects must not be interchanged.

## Resource map and actual application contract

The supplied 5 December note reports seven folders, 20 keys and Development presence 20/20. That is historical owner-reported presence, not fresh credential validation. Environment slugs `dev`, `staging`, `prod` must be confirmed by the owner; Production is denied to agents. Use the same names with distinct values per environment. Optional keys count in the historical 20.

The names below are **Infisical resource names**, not automatically loaded backend environment variables. `backend/internal/config/config.go` does not consume these provider names. Provider configuration is entered through owner-authorized dashboard forms and persisted per project through the existing integration service; do not overwrite `.env` files or build a second integration.

| Path | Resource key | Actual request field / consumer |
|---|---|---|
| `/resend` | `RESEND_API_KEY` | Auth integration `api_key` → encrypted `api_key_enc` |
| `/resend` | `RESEND_FROM_EMAIL` | `from_email` |
| `/resend` | `RESEND_REPLY_TO` (optional) | `reply_to` |
| `/africas-talking` | `AFRICAS_TALKING_API_KEY` | `api_key` → encrypted `api_key_enc` |
| `/africas-talking` | `AFRICAS_TALKING_USERNAME` | `username` |
| `/africas-talking` | `AFRICAS_TALKING_SENDER_ID` (optional) | `sender_id` |
| `/hormuud` | `HORMUUD_USERNAME` | `username` |
| `/hormuud` | `HORMUUD_PASSWORD` | `password` → encrypted `password_enc` |
| `/google` | `GOOGLE_CLIENT_ID` | `client_id` |
| `/google` | `GOOGLE_CLIENT_SECRET` | `client_secret` → encrypted `client_secret_enc` |
| `/facebook` | `FACEBOOK_APP_ID` | `app_id` |
| `/facebook` | `FACEBOOK_APP_SECRET` | `app_secret` → encrypted `app_secret_enc` |
| `/waafipay` | `WAAFIPAY_MERCHANT_UID` | Payment gateway `merchant_uid` |
| `/waafipay` | `WAAFIPAY_API_USER_ID` | `api_user_id` |
| `/waafipay` | `WAAFIPAY_API_KEY` | `api_key`, encrypted before database write |
| `/waafipay` | `WAAFIPAY_API_URL` | `api_url`; endpoint must be approved sandbox |
| `/test-accounts` | `SUPER_ADMIN_EMAIL` | Admin sign-in email; select account from [stage mapping](../../environments/accounts.md) |
| `/test-accounts` | `SUPER_ADMIN_PASSWORD` | Admin sign-in password |
| `/test-accounts` | `DEVELOPER_EMAIL` | Developer sign-in email |
| `/test-accounts` | `DEVELOPER_PASSWORD` | Developer sign-in password |

Source: [Auth integration DTO](../../../backend/internal/modules/auth/dto/integration_dto.go), [integration service](../../../backend/internal/modules/auth/service/integration_service.go), [payment DTO](../../../backend/internal/modules/payment/dto/dto.go), [configuration loader](../../../backend/internal/config/config.go). Hormuud sender ID, validity and authentication type are separate nonsecret form settings, absent from the supplied two-key resource inventory. OAuth redirect allowlists and provider enablement are separate policy controls. Resource presence does not make a provider ready or authorize a paid send.

| Stage | Application files | Resource access target | Evidence / gap |
|---|---|---|---|
| Development | `backend/.env`, designated local accounts | Scoped `dev` test-only resources | Historical 20/20 presence; identity restrictions and actual validity unverified |
| Staging | `backend/.env.staging`, separate accounts | Separately scoped `staging` | Presence and actual denial tests pending |
| Production | Existing VPS, not accessed | `prod` denied | Isolation pending owner verification; do not request access |

## Access gate before any future retrieval

Owner provisions a separate short-lived machine identity for each agent and approved environment, with read access only to exact test paths. Deny Production, secret writes, unrelated projects, unapproved folders, live payment resources and owner session access. Verify actual allowed reads and explicit 403 denials with that identity, recording only key names, stage, status and timestamp. An owner session's successful request proves no machine-identity restriction. If the plan or runner cannot enforce this scope, autonomous retrieval is blocked; an isolated trusted runner or separately isolated test project is required.

Keep bootstrap credentials inaccessible to the agent and out of command arguments, shell history, logs and task memory. A shared unrestricted OS account is not a strong boundary. Record token expiration and revocation ownership without recording token values. Never use an owner/admin login session to bypass a failed machine identity.

The historical owner session had inherited `TOKEN`/`INFISICAL_TOKEN` conflicts; unsetting them fixed that owner's check. **Do not copy that workaround into agent commands:** removing a scoped token can fall back to a broader owner session. Confirm the actual credential source and project before proceeding; do not print the environment.

## Safe discovery and presence-only verification

Fresh local checks in this mission: `/opt/homebrew/bin/infisical`, version **0.45.19**; `infisical run --help` and `infisical secrets get --help` succeed. Help confirms `--plain`, `--projectId`, `--path`, `--env`, `--token` and US API default. Help is not proof that a project or identity works. No login, initialization, secret read or presence request was performed.

Owner-operated nonsecret discovery:

```sh
infisical --version
infisical run --help
infisical secrets get --help
```

After separate authorization, an owner may use an approved scoped runner to inject one approved folder and run a presence-only check. The runner must pin project ID, stage and identity; no fallback login, recursive imports or personal overrides. Check only the explicit allowlist, never `env` or `printenv`. Example payload **inside that approved runner**, not a new repository script:

```sh
node -e 'for (const k of ["SUPER_ADMIN_EMAIL","SUPER_ADMIN_PASSWORD","DEVELOPER_EMAIL","DEVELOPER_PASSWORD"]) console.log(k+": "+(process.env[k]?"PRESENT":"MISSING"))'
```

A presence pass does not prove correct account, environment routing, provider connectivity or permission denial. Process injection exposes values to the receiving process; use only reviewed scripts under an approved test task.

## Credential entry through the macOS clipboard

This is a future authorized workflow, not a completed integration. Prefer reviewed process injection or manual owner entry; use clipboard only under explicit approval. Verify local browser origin, stage, intended form and least privileged account before retrieval. Local Development is normally `http://localhost:5173`; Staging is `http://localhost:5174` per [environment matrix](../../environments/environments.md), but confirm the current task's actual origin. Never use credentials on an unexpected page. Focus the intended field before copying. Disable clipboard history/sync where possible; clearing cannot erase previous history.

1. Verify scoped identity, exact project/path/key and retrieval syntax. Only an explicitly user-initiated helper may replace clipboard content; clearing must be conditional on retaining ownership of its own copied value. Use `set -o pipefail`; prohibit shell tracing and secret output.
2. Retrieve exactly one approved test value with pinned identity/project/stage into a trusted in-memory validator, then `pbcopy`. The validator must reject failed retrieval, empty output, multiple values or unexpected format **before** handing any bytes to the clipboard. Recheck retrieval process exit status; on failure clear only its own unchanged copied content and stop. A plain unchecked `get | pbcopy` is insufficient because an empty or partial value can replace the clipboard before failure is noticed.
3. Paste using Command+V only after sanitized success. Clear its own content immediately only if the clipboard change counter/value ownership still matches; preserve later user content. Repeat independently for the next field, then submit only if the task authorizes that write/sign-in.
4. Stop on MFA/CAPTCHA, unexpected origin, permission denial or resource mismatch. Do not inspect populated secret fields, use `pbpaste`, take sensitive screenshots, or retrieve another credential to guess a fix.

Clipboard masking is not isolation: another local app or unrestricted agent can read it. A cloud browser may not share the host clipboard. Strict nondisclosure requires a separately isolated trusted runner. Application test credentials are not inbox-access credentials; OTP retrieval uses the separate [MailSlurp gate](mailslurp-testing.md).

## Proposed `secret-copy` interface and recovery

`secret-copy` is **proposed, not verified installed or implemented**. A future interface could be `secret-copy superso dev test-accounts SUPER_ADMIN_EMAIL`. The nonsecret registry must map alias → project ID → allowed stage/path/key; deny unknown inputs and Production, validate short-lived identity and endpoint, clear stale data, retrieve one value, reject empty/partial output, copy without logging, and return sanitized success/failure only. Staging requires separate scope. Global skills are guidance, not enforcement.

On a missing command or expired session, report only command/key name and stage; owner repairs installation or identity in a separate authorized task. On suspected exposure, stop and follow [incident response](../../operations/incidents.md); rotation needs owner approval and encryption-impact review. Do not reinstall, recover values from old projects, copy from Production, or edit global tools in a documentation mission.

Remaining owner gates: confirm slugs/project IDs; provision scoped identities and deny evidence; verify clipboard behavior/local browser sharing; approve future test quotas; verify provider credentials and accepted Development signing risk separately. No credentials were read, hashed, copied or changed here.

## Operational qualification — 7 December2026

OPS-01 rechecked CLI0.45.19 and local help only. Scoped identity and allowed/denied resource access remain unverified: a present generic TOKEN variable does not prove machine identity or scope and was never printed or unset. Help indicates imported secrets and expansion default on; a future scoped runner must explicitly restrict both. No secret requests were sent.

OPS-03 passed in-memory synthetic policy checks for denied references, empty/failed retrieval, allowlisted copy, and conditional clear preserving later user content. This did not access macOS clipboard or qualify an installed helper. Prefer reviewed process injection or manual owner entry; actual helper and real-secret clipboard tests need explicit authorization. See [operational evidence](../../../work/initiatives/OPS-READINESS/verification.md).
