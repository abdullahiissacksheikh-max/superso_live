# Authorization model — superso_flutter_sdk 0.7.0

Since SDK 0.6.0 (backend authorization layer), who may do what is decided by **project policies and data rules that the project owner sets in the dashboard**, evaluated on the server for every request. The SDK only sends the configured key and the signed-in user's access token; it never grants or checks authority itself. Superso has **no built-in application roles**: there is no `admin`, `teacher`, `driver` or similar name in the platform. Your application defines its own roles as data.

## Three kinds of caller

| Caller | Credential | Use it for |
|---|---|---|
| End user in your app | public project key (`SUPERSO_API_KEY`) + the user's access token after sign-in | Everything a user does; policies and rules decide per request |
| Signed-in app admin | same public key + that admin's own access token | Administrative actions the owner's policies allow for an admin role, e.g. `users.*`, `notifications.send`, `database.manage`, `payments.merchant` |
| Trusted server (machine) | a **trusted server key** kept only on your server ("Trusted server key" toggle in the API key create/edit dialogs). Allowed IPs are required and must be public (no loopback/private/CGNAT/link-local; IPv4 ≥ /16, IPv6 ≥ /32), the key may have no Allowed Domains, and the backend must have trusted proxies configured | Jobs with no user: imports, scheduled sends, webhooks, back-office automation |

A public key is **not** authority: it identifies the project, nothing more, and ships inside apps. Allowed Domains on a key are not authentication either. Never put a trusted server key, a legacy `users:admin` key or a `payments:server` key in a browser or mobile app. Legacy `users:admin` and `payments:server` keys keep working on servers.

## Roles live in your own protected collection

1. Choose a collection for role documents, one document per user, with the user's id as the document id: `<collection>/<userId>`, e.g. `{ "role": "manager" }`. The collection and field names are yours.
2. Make it **write-protected**: its create/update/delete rules must be `false` or role-only (for example only users holding the `manager` role may write); `auth`, `public`, `owner` and `owner_field` are not allowed in a role source's write rules. The backend refuses to use a collection as a role source otherwise (`ROLE_SOURCE_NOT_PROTECTED`, 422), never lets a user write their own role document, and refuses to rename/delete a collection that a policy or rule references (`ROLE_SOURCE_IN_USE`, 409).
3. Assign roles from a trusted server or from an admin whose role the rules allow to write that collection. A role takes effect (and a revocation applies) on the next request.

Two unrelated examples show that names are application-defined:

- *Learning app:* `members/<userId>` → `{ "role": "instructor" }`; policy `users.create` = `{ "role": { "collection": "members", "field": "role", "in": ["instructor"] } }` lets instructors enrol students with `auth.users.create(...)`.
- *Delivery app:* `staff/<userId>` → `{ "role": "dispatcher" }`; rule on `deliveries` read = `{ "any": [ { "owner_field": "courier_id" }, { "role": { "collection": "staff", "field": "role", "in": ["dispatcher"] } } ] }` lets a courier read their own deliveries and dispatchers read all.

## Rule and policy expressions

`true` / `false`, `"public"`, `"auth"` (any signed-in user), `"owner"` (the document's creator), `{ "owner_field": "<field>" }` (the field holds the caller's user id), `{ "role": { "collection", "field", "in": [...] } }`, and `{ "any": [...] }` / `{ "all": [...] }` combinations (nesting depth at most 3, at most 8 conditions, at most 4 role lookups per request). Unknown forms are rejected when saved and deny at runtime. Never rely on client-side checks, hidden buttons, query filters or a profile `role` label for security; the server rule is the only boundary.

**Role-only is not admin-only:** a rule such as `{ "role": ... "in": ["editor"] }` admits every user who holds that role, not just the project owner. Grant administrative policies only to roles you assign deliberately. Since the Production backend `b101644`, an app admin allowed `users.update`, `users.disable` or `users.delete` can no longer modify a **peer admin** (403 `PROTECTED_TARGET`, a `PermissionError` whose `backendCode` is `PROTECTED_TARGET`); use a trusted server key for such changes. Actions on their own account remain blocked. Dashboard tokens and end-user tokens are not interchangeable (`aud`/`typ`); the SDK treats tokens as opaque, so apps change nothing. Signed-in users can subscribe to owner-ruled collections and receive only their documents' events; anonymous subscriptions are refused (server behaviour, no SDK change).

## Where the owner configures it (dashboard)

- **Database → Rules:** per-collection read/create/update/delete rules (`owner`, `owner_field`, `role`, `any`/`all`).
- **Authentication → Settings → User management access:** the `users.read`, `users.create`, `users.update`, `users.disable`, `users.delete` policies (all deny by default).
- **Notifications → Settings → Access:** `notifications.send`.
- **Storage → Settings:** `storage.write`, `storage.manage`.
- **Payments → Gateways:** `payments.merchant`.
- **API keys (create/edit dialog):** the "Trusted server key" toggle and its Allowed IPs.
- **Project Settings → Security:** enforcement mode per service, `ai.chat`, `database.manage`, the role-source review list, and links to the other policies.

**Existing projects start in report-only mode** for notifications, storage and AI: a request that would be denied is logged (response header `X-Superso-Policy: would-deny`) and still served until the owner switches that service to enforced. New projects are enforced. Test with enforcement on before relying on it. Some changes apply immediately to every project: project-wide inbox listing needs a trusted key, and SDK collection rename/delete needs `database.manage` or a trusted key.

## Errors to handle

| Backend code (`error.backendCode`) | HTTP | SDK error | Meaning |
|---|---|---|---|
| `POLICY_DENIED` | 403 | `PolicyDeniedError` (a `PermissionError`; `.policy` names the policy) | The signed-in user is not allowed by that policy/rule |
| `TRUSTED_KEY_REQUIRED` | 403 | `TrustedKeyRequiredError` (a `PermissionError`) | Needs a trusted server (or `payments:server`) key, or a policy that admits the user |
| `MISSING_ACCESS_TOKEN` | 401 | `UserTokenRequiredError` (an `AuthenticationError`) | Sign the user in first |
| `POLICY_UNAVAILABLE` | 503 | `ServerError` | Policy could not be evaluated; refused (fail closed); retry later |
| `FORBIDDEN_USER` | 403 | `PermissionError` | An inbox, notification-preferences or device `user_id` differs from the signed-in user (another user's device is a 404) |
| `PROTECTED_TARGET` | 403 | `PermissionError` | A policy admin tried to modify a peer admin; use a trusted server key |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | `NotificationError` | Notification preferences/devices body was not a JSON object (the SDK always sends JSON) |
| `USER_ID_REQUIRED` | 400 | module/validation error | No inbox user known (no token, no `user_id`) |
| `ROLE_SOURCE_NOT_PROTECTED` / `ROLE_SOURCE_IN_USE` | 422 / 409 | — | Role-collection protection (owner configuration) |

`AuthorizationErrorCodes` names all eight codes; `isAuthorizationPolicyError(error)` is true exactly for the three typed classes and a 503 `POLICY_UNAVAILABLE`. These typed errors pass through notification, storage, AI and payment wrappers unchanged.

In Flutter a plain 403 such as `FORBIDDEN_USER` surfaces as `PermissionError` (JS keeps the module error); `AuthorizationErrorCodes.all` lists every code.

```dart
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

String? explainDenial(Object error) => switch (error) {
      PolicyDeniedError(:final policy) => 'not allowed by the ${policy ?? 'project'} policy',
      TrustedKeyRequiredError() => 'run this on your server with a trusted server key',
      UserTokenRequiredError() => 'sign in first',
      _ when isAuthorizationPolicyError(error) => 'authorization temporarily unavailable; retry later',
      _ => null,
    };
```

See [authentication](authentication.md#project-users), [transport and errors](transport-and-errors.md), [database](database.md) and the [0.6.0 migration](migration-0.6.0.md).
