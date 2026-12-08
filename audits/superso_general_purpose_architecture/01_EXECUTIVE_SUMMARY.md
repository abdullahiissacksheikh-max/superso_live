# 01 — Executive summary (ARCH-01)

Date 2026-12-08. Task [ARCH-01](../../work/tasks/ARCH-01.md). Planning only: no code, configuration, Production, SDK or skill was changed. Subject: backend `69b62a4` (the Production build, verified in AUDIT-01), `supersosdk` 0.5.2 and `superso_flutter_sdk` 0.5.2 (both still the latest published versions on 2026-12-08), official skills revision 1.

## The most important finding is new and critical

**ARCH-F01 — database security rules are not enforced on the SDK.** `checkRule` (`backend/internal/modules/database/sdk/handler/sdk_collection_handler.go:208-235`) writes a 403 response but returns `nil`; its 11 callers continue and overwrite the response. With rules set to deny everything and only the project API key (no user), a local reproduction created, read, queried and deleted documents (evidence: [`evidence/database_policy_boundary_output.txt`](evidence/database_policy_boundary_output.txt)). The pattern exists since the initial source `4476499` and is in Production. Any holder of a project's API key — which is embedded in every web and mobile app — can read and modify every document of that project. Independent reviewer S reproduced it on all 12 paths (create, get, list, PUT, PATCH, query, count, exists, bulk, legacy shorthand, delete, restore; a row was overwritten). Only `POST /v1/database/batch` evaluates rules per operation (HTTP 200 with per-operation `denied` errors). Related: realtime `database:<collection>` channels need only a key and broadcast full documents, bypassing read rules even after the fix (ARCH-F10). This was not found by AUDIT-01.

Recommendation: an **emergency hotfix (workstream A0)** before any architecture work — make every denial stop the request (`ok, err := checkRule(...); if !ok { return err }`), with tests — deployed under the owner's release approval with **immediate enforcement** (independent security review: a report-only window would keep a public-key exploit open). A0b follows for realtime database channels. Applications that unknowingly depend on the bypass will see 403s; see [16_BACKWARD_COMPATIBILITY_PLAN](16_BACKWARD_COMPATIBILITY_PLAN.md).

## Recommended architecture — "simple outside, strong inside"

| Layer | Role | Change |
|---|---|---|
| Project API key (`read`/`write`/`delete`, domains, IPs, expiry) | **identifies the project** and caps what any caller can attempt | unchanged UI; no new permission catalogue |
| User access token (managed by the SDK) | **identifies the end user** | unchanged |
| Project policies (one small, generic expression language) | **authorize** what a user may do, using application-owned roles stored in the developer's own collections | extend the existing database rules (`owner`, `role` lookup, `any`/`all`) and reuse the same expressions for a handful of privileged platform operations (user management, notification sending, payment management, storage management) |
| Trusted server key (optional) | machine automation, back-office jobs, payment refunds | one switch on a key ("Trusted server", requires Allowed IPs and a configured `TRUSTED_PROXIES`); existing `users:admin` keys keep exactly their current authority unless the owner opts them in |

Nothing application-specific enters Superso Core: role names (`student`, `driver`, `admin`, …) are strings the developer writes in their own collection and in their own policy; Superso only knows "look up this collection, compare this field".

## What this gives the external developer

`SUPERSO_BASE_URL=https://api.superso.live/v1` + `SUPERSO_API_KEY=…`, one SDK client, users sign in, and an application administrator (any user the application marks as admin in its own role collection) can list, update, disable, enable and delete users through the same SDK — **without** a special `users:admin` key or a custom backend. A server key remains available, but optional.

## Other confirmed issues carried into the plan

| Area | Issue | Workstream |
|---|---|---|
| JS SDK | 19 payment/Stripe methods call `/v1/v1/...` (AUD-001) | A |
| Both SDKs | 5 notification methods call dashboard-only routes; Flutter inbox click verb; JS id encoding; weak base-URL validation; backend error codes hidden | A |
| Payments | mutations reachable with a client key; no local transaction/amount check; no idempotency; no webhook receiver; no transaction ownership | B (now, not after the redesign) |
| Notifications | inbox readable for any user id with a read key (`user_id` query, empty = all users); send/broadcast with a client key (bounded by SMS credit/limits) | B/C |
| Users admin | `users:admin` only obtainable through the owner API since PLAT-01 | C (replaced by policy + trusted key) |
| Skills/docs | teach the `/v1/v1` two-client workaround | E |

## Release strategy

1. **A0 hotfix** (backend only) → Staging → owner approval → Production.
2. **0.5.3** for both SDKs: bug fixes only (Workstream A), backward compatible — including apps that used the skill's origin-base payment workaround (0.5.3 keeps their exact wire URLs and warns); optional backend compatibility alias for `/v1/v1/...` so existing 0.5.2 apps recover without an upgrade.
3a. **0.5.4** for both SDKs: client features that depend on backend B (idempotency key, new error codes), after B is in Production.
3. **Backend payment security** (B) with migration and a transition switch.
4. **0.6.0** for both SDKs together with backend workstream C (policies, trusted key, users admin via token, strict base-URL errors, removal of phantom methods), then skills revision for 0.6.0.

Decisions required from the owner are listed in [21_FINAL_IMPLEMENTATION_PLAN](21_FINAL_IMPLEMENTATION_PLAN.md#owner-decisions). Work stops at approval.
