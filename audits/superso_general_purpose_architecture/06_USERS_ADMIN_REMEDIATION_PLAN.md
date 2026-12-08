# 06 — `users:admin` remediation plan

## Inventory

The complete occurrence inventory (47 files: backend validator, middleware, routes and tests; dashboard constant, edit dialog and tests; both SDK comments, READMEs and changelogs; both skills; AUTH VNEXT, security, services, release and status documents) is in AUDIT-01 [USERS_ADMIN_AUTHORIZATION_AUDIT](../superso_core_sdk_architecture/USERS_ADMIN_AUTHORIZATION_AUDIT.md#every-occurrence-47-files-outside-generatedvendored-output). Re-checked on 2026-12-08: unchanged. There are no migrations and no SQL that mention `users:admin`; the value lives only in `api_keys.permissions` JSON. Error surface: `403 INSUFFICIENT_PERMISSIONS`, `details.required_permission = "users:admin"` (`apikey.go:107-123,227-235`).

| Occurrence class | Security responsibility it carries | Replacement |
|---|---|---|
| `PrivilegedUserKey()` on 6 routes | keep a client key from administering users | kept as the gate; it now also admits a trusted server key or a satisfied `users.*` policy |
| validator accepts `users:admin` | lets the owner API create privileged keys | kept for compatibility; the dashboard uses `trusted_server` instead |
| dashboard hides the scope (PLAT-01) | avoids confusing client keys | replaced by the "Trusted server key" toggle (05) |
| SDK/skill/docs text "server-only users:admin key" | guidance | rewritten: "use an app-admin user (policy) or a trusted server key" |
| tests | prove the boundary | kept; extended with policy cases |

## Target behavior of `/v1/users/*`

Request allowed when the key has the action permission (read/write/delete, unchanged) **and** one of:

1. the key is a trusted server key (or legacy `users:admin`), or
2. a valid user token is present **and** the project's policy for the operation evaluates true for that user.

| Operation | Route | Policy name | Default for new and existing projects |
|---|---|---|---|
| list, search, read | `GET /v1/users`, `GET /v1/users/:id` | `users.read` | `false` (deny) |
| update profile fields, metadata | `PATCH /v1/users/:id` | `users.update` | `false` |
| disable / enable | `POST /v1/users/disable|enable` | `users.disable` | `false` |
| delete | `DELETE /v1/users/:id` | `users.delete` | `false` |
| create (new route, ARCH-F08) | `POST /v1/users` | `users.create` | `false` |

Defaults deny, so nothing becomes accessible that is not today; a project opts in by writing, for example, `{"role":{"collection":"members","field":"role","in":["admin","super_admin"]}}`.

## Guardrails (backend-enforced)

- A user cannot disable, delete or downgrade **themselves** through `/v1/users/*` (prevents lock-out loops; explicit 409).
- Target-aware rule: a policy may name a *protected target* expression (e.g. targets holding role `super_admin` in the role source) that only a stronger policy or a trusted key may disable/delete/update — still generic strings, no names in Core.
- User `metadata` is writable by the user (`PATCH /v1/auth/profile`, sign-up) and must **never** be a role source; the evaluator only reads roles from protected collections.
- `/v1/users/*` never changes `role` (the owner-managed label), `verified`, `phone_verified`, provider identities or passwords; those stay owner-API or self-service flows.
- Projects are isolated: the user id must belong to the key's project (already 404 cross-project; fix AUD-019's 422).
- Application administrators are end users: no `/api/v1` access, no project settings, no provider secrets; the dashboard JWT is HMAC-signed with the platform secret (`pkg/auth`), end-user tokens with a per-project key `secret|projectID` (`extauth/service/jwt.go:150-152`), so an end-user token never validates as a dashboard token or for another project (owner verification of this property is part of the C acceptance tests).
- Revocation: role removal applies on the next request (policy re-evaluated); disabling a user revokes sessions (verified, AUDIT-01 matrix).
- Every privileged user operation writes an audit entry: actor user id or key id, operation, target id (no field values).

## Migration

Existing `users:admin` keys keep working unchanged and keep exactly their current scope (`/v1/users/*`); the owner may opt them in to `trusted_server` (requires Allowed IPs). Miftax-like applications can then choose: keep their server gateway with a trusted key, or remove the custom backend and let their admins act with their own tokens after the owner writes a `users.*` policy. No forced change.
