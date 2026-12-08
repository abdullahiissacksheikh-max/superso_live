# Security: threat model, access, secrets, tenant isolation

Status: current controls and open items. This document does **not** enforce anything. Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree). Evidence: [auth security audit](../../AUTH_VNEXT_SECURITY_AUDIT.md), [VPS security and backup history](../internal/VPS_SECURITY_BACKUP_REPORT.md), [deployment guide §10](../project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md).

## Assets and actors
Tenant data, user credentials and sessions, API keys, provider credentials, signing secret. Actors: anonymous internet, holder of a client project key, end user, developer, Super Admin, operator.

## Authentication and authorization model
| Caller | Credential | Authorizes | Source |
|---|---|---|---|
| Public (no identity) | none | health, readiness, dashboard login/logout, gated owner setup, disabled registration, published login branding | [admin routes](../../backend/internal/modules/admin/routes/admin_routes.go) |
| Developer | session cookie / JWT, account state rechecked per request | own projects and their services | [middleware](../../backend/internal/middleware/auth.go) |
| Super Admin | same, role `super_admin` | developer management, developer login policy, website settings | `SuperAdminOnly` in the same file |
| App client or server | project API key: read/write/delete, expiry, IP, origin | `/v1` for that project; working-tree candidate adds `users:admin` | [key middleware](../../backend/internal/modules/extauth/middleware/apikey.go) |
| End user | user JWT bound to a project | own profile, sessions, devices; database rules | [extauth routes](../../backend/internal/modules/extauth/routes/extauth_routes.go) |
| Media participant / host | participant proof, host or moderator rank | session actions | [media routes](../../backend/internal/modules/media/api/routes.go) |

## Token contexts (ARCH-14, working tree, not deployed)
Every signed token carries `typ` and `aud` and is signed with its own key derived by HKDF-SHA256 from `JWT_SECRET` ([tokenkeys](../../backend/pkg/tokenkeys/tokenkeys.go)); validators require their own typ/aud and key.

| Token | aud / typ | Lifetime | Validators |
|---|---|---|---|
| Dashboard (developer, Super Admin) JWT | `superso:dashboard` / `access` | 24 h, session version rechecked | `middleware.JWTProtected`, admin logout |
| End-user access JWT | `superso:project:<id>` / `access` | project policy (finite minutes, or unlimited bound to its session) | extauth user middleware, API-key middleware, Database SDK, Realtime WS/REST, Media, Payment SDK, all via `JWTService.ValidateAccessToken*` |
| Media participant token `mpt2.` | `superso:project:<id>:media` / `media-participant` | 24 h | Media participant routes |
| End-user refresh token, OAuth state/app code, OTP links, API keys | opaque random, stored hashed, project-checked | per setting | their repositories (not signed tokens) |

Legacy tokens (no aud/typ, pre-ARCH-14 key: raw secret, `secret|projectId`, `mpt1.`) are accepted only if `iat` < `TOKEN_LEGACY_CUTOFF` (RFC 3339; default: process start) and, when `TOKEN_LEGACY_UNTIL` is set, before that instant. Without a deadline they live until natural expiry: dashboard ≤ 24 h, Media ≤ 24 h, end-user finite tokens ≤ the project access lifetime, end-user **unlimited** tokens until their session ends (logout, revocation, idle/absolute session expiry). Refresh always issues new-format tokens. Setting the deadline forces dashboard users and end users still holding a legacy access token to refresh (end users with a valid refresh token migrate silently; dashboard users sign in again).

## Main threats and controls
| Threat | Current control | Open item |
|---|---|---|
| Cross-tenant access | project resolved from key/session; project predicates | isolation tests uneven across services |
| Excess authority of client keys | scopes, IP/domain limits; `users:admin` in uncommitted candidate | not deployed |
| OTP abuse / SMS cost | admission limits in candidate; Hormuud fails closed | latest candidate includes shared SMS dispatch gate; live billing remains unverified; consult canonical AUTH evidence |
| Secret exposure | `.gitignore` covers env and key files; key hashing | rotation procedure unexercised |
| Credentials in URLs | ingress template disables access logs | verify on host |
| Provider secrets at rest | AES key derived from `JWT_SECRET` | one secret has two duties; rotation breaks stored credentials |
| Cross-stage database access | separate Neon projects, verified 2026-12-04 | owner-level roles; credentials appeared in chat |

**Accepted risk, still unverified:** Owner decision 2026-12-04: keep the current Development `JWT_SECRET` (option B). It came from outside this repository and may be shared with another environment. Production isolation is pending owner verification; see [environments](../environments/environments.md).

## Access control
Least privilege: separate DB roles per environment; operator-only SSH; owner-only production approval. Document actual grants after verification.

## Secrets
- Never in Git, docs, logs, tickets or chat. Examples hold placeholders.
- Server env file mode 0600, owned by the service user; prefer a secret manager if the owner adopts one.
- Public build values (`VITE_*`) are visible to everyone; mobile apps cannot keep secrets.
- Rotation: inventory consumers → issue new → deploy → verify → revoke old → record. For `JWT_SECRET`, plan re-encryption of stored provider credentials first. For `API_KEY_ENCRYPTION_KEY`, check key re-copy behaviour first.
- **Owner action:** the Development and Staging connection strings were pasted into an AI chat session on 2026-12-04; rotate both passwords in Neon and update the two ignored files. Earlier note: the mission refers to owner-supplied Neon connection strings and asks that any exposed credential be rotated; whether one was exposed is for the owner to judge. A historical review also flagged a credential-shaped value in a tracked example; verify privately.

## Ignore-rule audit (2026-12-04)
`.env`, `.env.*`, key and dump patterns are ignored; `.env.example` and `.env.*.example` are allowed. `frontend/.env.production` exists locally and is ignored (not opened). No rule change required for this mission.

## Tenant isolation test rule
Every new route needs a negative test with a second project's key, user and resource ID.

## Central secret resources

Infisical Cloud US is the selected resource registry. The [Infisical runbook](../engineering/tools/infisical-and-clipboard.md) maps names to actual code and distinguishes scoped machine access from owner sessions. Historical Development20/20 presence is not access-denial proof or credential validity. Autonomous access stays blocked until production/write/cross-project denial is demonstrated with the intended identity. Clipboard masks terminal output, not OS-level access; it is not isolation. [MailSlurp](../engineering/tools/mailslurp-testing.md) access is distinct from application test-account credentials. Never run secret-injecting launchers merely to discover their help.
