# Auth vNext provider policy matrix

> Historical local policy snapshot: the 501/OAuth and disabled-provider descriptions below predate the released handoff. Use [auth service current evidence](docs/services/auth.md#current-evidence-boundary--7-december-2026), [release registry](releases/RELEASE_REGISTRY.md) and [post-release provider handover](AUTH_VNEXT_RELEASE_HANDOVER.md#live-provider-verification-still-open-after-release-34d0d57) for later state. These dated rows are preserved; live provider sign-in/delivery remains unverified.

This describes the implemented local route behavior. All `/v1` routes first require a valid project key with the route's read, write or delete permission. JWT-protected routes additionally require an end-user token in the same project. An absent provider config keeps legacy behavior for an upgrade; an explicit disabled config denies the covered operation with HTTP 403 `AUTH_PROVIDER_DISABLED` before the handler.

| Operation | Routes | Persisted gate | Notes |
| --- | --- | --- | --- |
| Email registration | `POST /auth/register`, `/auth/email/register` | Email enabled and `allow_registration` | Both aliases use the same handler. |
| Email sign-in | `POST /auth/login`, `/auth/email/login` | Email enabled and `allow_login` | Existing sessions are not revoked by a settings edit. |
| Email verification/OTP | `send-verification`, `verify`, `send-otp`, `verify-otp` | Email enabled | Independent email OTP limits apply at admission and verification. |
| Email contact linking | `change`, `confirm-change` | Email enabled and end-user JWT | Actor-bound, purpose-bound challenge and reauthentication. |
| Email recovery | `forgot-password`, `reset-password` | Recovery exception | Recovery remains available for existing accounts and cannot itself create an alternate session. |
| Phone OTP | `send-otp`, `verify-otp` | Phone enabled | Destination/purpose/IP/device admission precedes send. |
| Phone sign-in | `login` | Phone enabled | Unknown-phone creation additionally follows `allow_registration`. |
| Phone contact linking | `change`, `confirm-change` | Phone enabled and end-user JWT | Actor-bound verification. |
| Google OAuth | `/auth/google`, `/auth/google/callback` | Google enabled | Both handlers still return 501. SDK browser navigation cannot attach `x-api-key`; not operational. |
| Facebook OAuth | `/auth/facebook`, `/auth/facebook/callback` | Facebook enabled | Same limitation as Google. |
| Session/profile/device/account | logout, refresh, me, profile, devices, account deletion | Key/JWT as specified, no new provider gate | Avoid accidental lockout after a provider is disabled. |
| Privileged user directory | `/v1/users/*` | Key permission plus exact `users:admin` | Scoped owner-issued key only; ordinary read/write/delete does not imply this scope. |

Provider disable, phone registration, lockout confirmation and integration readiness are distinct states. The dashboard uses persisted backend state; readiness is conservative where OAuth and Hormuud delivery are unimplemented. No production provider behavior was tested.
