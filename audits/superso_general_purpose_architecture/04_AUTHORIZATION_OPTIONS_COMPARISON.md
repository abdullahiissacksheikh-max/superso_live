# 04 — Authorization options comparison

Scores: ✔ good, ~ acceptable, ✘ poor. "Client" = browser, Flutter mobile or desktop app (the key is extractable).

## Option A — one unrestricted project API key

| Question | Finding |
|---|---|
| Safe in trusted servers only? | Yes — if never shipped to a client, an all-powerful key is a normal server secret. |
| Embedded in React/Flutter/desktop? | Extractable in minutes (bundle, APK, network inspector). The holder becomes the project: reads every user and document, edits or deletes them, sends notifications/SMS to everyone, refunds or reverses payments, deletes storage. One leak = project-wide compromise; rotation breaks every shipped client. |
| Do Allowed Domains help? | Only against other *browsers*: they check `Origin`/`Referer` (`apikey/policy/policy.go` `OriginAllowed`), which any non-browser client sets freely. Not a boundary. |
| Evidence that this is already today's effective behavior | ARCH-F01 (database), F04-F06 (notifications, storage), AUD-006 (payments) |
| Verdict | Acceptable **only** as the optional trusted-server credential (Option D). As the general model: ✘ security. |

## Option B — existing read/write/delete + user identity + server rules

Works when every sensitive route (a) requires the user token and (b) evaluates a server rule. Today that holds for auth (own account) and media; it is meant to hold for the database (rules) but is broken (F01) and too coarse (no ownership, F02/F03). Missing for users admin, notifications, storage, payments. Verdict: the right *shape*, insufficient *expressiveness*.

## Option C — generic project policies (minimal)

Extend the existing database rule expressions with three generic forms and reuse them for a few named platform operations:

```json
{ "read":   { "any": ["owner", { "role": { "collection": "members", "field": "role", "in": ["admin"] } }] },
  "create": "auth",
  "update": "owner",
  "delete": { "role": { "collection": "members", "field": "role", "in": ["admin"] } } }
```

No role names in Core, no permission catalogue, configured per project in the dashboard pages that already exist (Database → Rules; Authentication → User management access; Payments and Notifications settings).

## Option D — optional trusted server credential

A key flagged "Trusted server" (requires Allowed IPs, never Allowed Domains) bypasses user policies inside its project. Needed only for machine jobs, back-office tools, bulk imports and payment operations the application prefers to run server-side. Replaces `users:admin` for new keys; legacy `users:admin` keys are not converted automatically and gain no authority (owner decision 3).

## Comparison

| Criterion | A | B (as is) | C (+B) | D (alone) | **Recommended: B + C + optional D** |
|---|---|---|---|---|---|
| Developer experience | ✔ (one key) | ~ | ✔ (one key + SDK sign-in; policies are a few lines) | ✘ (custom backend for everything) | ✔ |
| Security for client apps | ✘ | ~ (once F01 fixed) | ✔ | ✔ | ✔ |
| Implementation complexity | none | small (F01 fix) | medium (expression evaluator, list filtering, policy hooks on ~25 routes) | small | medium |
| Compatibility | — | breaks apps relying on F01 | additive; enforcement per project | additive | additive with transition |
| Performance | ✔ | ✔ | ~ one indexed document lookup per role check (cacheable per request) | ✔ | ~ |
| Maintenance | ✔ | ✔ | ~ (one evaluator, shared by all services) | ✔ | ~ |
| Scalability across app categories | ✘ (no per-user boundary) | ✘ (no ownership/roles) | ✔ (any role model expressible as "document keyed by user id") | ~ | ✔ |

## Which operations need what (recommended end state)

| Operation class | Public key alone | + user token | Trusted server key |
|---|---|---|---|
| Sign-up, sign-in, OTP, OAuth start/complete, password recovery | ✔ (rate limits, provider policy) | — | ✔ |
| Own profile/account/devices | ✘ | ✔ | n/a |
| Database documents | only where the collection rule says `public` | per rule (`auth`, `owner`, `role`) | ✔ (bypasses rules) |
| Collection create/rename/delete | ✘ | when a `database.manage` policy allows | ✔ |
| Storage files | public-visibility reads only | per storage policy (later: same expressions) | ✔ |
| Realtime/media | media as today (key + token, host/self guards); realtime `database:<collection>` channels must apply the collection's read rule and ownership filter (ARCH-F10, today key-only) | ✔ | ✔ |
| Users list/read/update/disable/enable/delete/create | ✘ | when `users.*` policy allows (e.g. role `admin` in the app's role collection) | ✔ |
| Notification send/broadcast/trigger/schedules | ✘ (enforced mode) | when `notifications.send` allows | ✔ |
| Own inbox | ✘ | ✔ (user id taken from token) | ✔ (any user) |
| Payment gateway info | ✔ (no secrets) | ✔ | ✔ |
| Purchase / preauthorize / HPP purchase | ✘ (enforced mode) | ✔, recorded as the user's transaction; amount from a trusted source when configured | ✔ |
| Own transaction status | ✘ | ✔ (own only) | ✔ |
| Refund, reversal, commit, cancel, capture, Stripe refund | ✘ | only when `payments.manage` allows | ✔ |
| AI chat | ✔ today (bounded by AI limits) | recommended: `ai.chat` policy default `auth` | ✔ |

Decision requested: adopt **B + C + optional D**. Option A is rejected as the general model and kept only as Option D's server credential; this is a deliberate, documented choice, not a silent one.
