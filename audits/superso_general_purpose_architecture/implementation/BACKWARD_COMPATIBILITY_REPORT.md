# Backward compatibility report

## A0 / A0b (owner decision 1: immediate enforcement)

Applications that relied on the bypass will see these changes after deployment:

| Change | Who is affected | What the developer does |
|---|---|---|
| SDK database calls denied by the collection's rules now return `403 ACCESS_DENIED` (JS `PermissionError`, Flutter `PermissionError`) and do nothing | apps that read/write collections with only the API key while the rules say `auth` (the default for collections created through the SDK) or `false`; apps whose project default denies | sign the user in (the SDK sends the access token), or deliberately set that collection's rule to `public` in Database → Rules if the data is meant to be public |
| `exists` with filters follows the `list` rule | apps with `list:false, read:true` | use a doc id lookup or allow `list` |
| Collection rename/delete via the SDK need the collection's update/delete rules | apps managing collections from clients with only the key | do it from the dashboard, or sign in under rules that allow it |
| Realtime `database:*` subscriptions follow the read rule | apps subscribing without sign-in to non-public collections | subscribe with a signed-in user, or make the collection public |
| Realtime now authenticates genuine end-user tokens; dashboard tokens are no longer accepted | apps that passed an owner/dashboard token to realtime (unsupported) | use the end-user access token |
| Authenticated sockets close with `SESSION_ENDED` within ~60 s after logout/revocation/disable or token expiry; rule changes apply within 2 s | all realtime apps (SDKs reconnect automatically) | reconnect with a fresh token (existing SDK reconnect behavior) |

Impact sizing in Production: read-only query [production_a0_impact_readonly.sql](evidence/production_a0_impact_readonly.sql) (counts per project/collection/operation of the last 30 days that would be denied). Result: see the Production impact assessment below (v2 query run with owner sudo)

Removal/transition: none — critical vulnerability, enforced immediately (owner decisions 1 and 7).

## Production impact assessment (2026-12-08, read-only, owner sudo)

Script: [release-impact-v2-2438cdd.sh](evidence/release-impact-v2-2438cdd.sh) + [production_a0_impact_v2_readonly.sql](evidence/production_a0_impact_v2_readonly.sql) (v1 overstated read/query impact because `db_audit_logs` never records the user for reads and queries — `document_service.go:223`, `query_service.go:113`; v2 uses writes, which do record it). Full counts-only report kept on the VPS at `/home/deploy/impact-2438cdd.txt` (mode 600).

| Finding | Result |
|---|---|
| `TRUSTED_PROXIES` | set, loopback only, header `X-Real-IP` — correct for the Nginx loopback proxy (owner decision 8 verified) |
| Projects with SDK database traffic in 30 days | **1** (`<project A>`) |
| Does it send user tokens? | yes — 4,657 signed-in writes on 60 collections |
| Historical test traffic | 229 `zz_*` collections, 35,519 requests, last seen 2026-11-23 — no action |
| Stale key-only traffic | `commerce_frames` 36,948 key-only creates and 2.2 M reads, last seen 2026-11-17; `users`, `user_access_frames` reads last seen 2026-11-12/17 — no current use |
| **Recent key-only writes (2026-12-07)** | `<application collections>` 7, `<application collections>` 4, `miftax_website_revisions` 4, `<application collections>` 3, `<application collections>` 2, `<application collections>` 1 — consistent with a server-side administration path that writes with the API key and no user token |
| Other key-only writes | small create/delete pairs on 2026-11-17…23 (verification probes), `notification_dispatches` 2026-12-02 |
| Reads/queries | identity not recorded (2.5 M in 30 days, mostly stale `commerce_frames`); since the application signs users in, current reads are expected to carry tokens |
| Collections with no deployed rules (e.g. `user_access_frames`, `trading_accounts`, `subscriptions`) | will deny all SDK access (last use mostly 2026-11-08…12) |

### Guidance for the affected application (Superso-side; Miftax not modified)

- The application's normal flows already send user tokens and keep working under the `auth` rules.
- The server-side subscription/website administration writes (2026-12-07) will receive `403 ACCESS_DENIED` after the release. Secure options that need no rule weakening: (1) the server forwards the acting staff member's access token (`superso.setAccessToken(token)` per request) so `auth` rules apply — available today; (2) after workstream C, use a trusted server key or a role-based policy. Making these collections `public` is **not** recommended.
- Collections without deployed rules must get explicit rules in Database → Rules if they are still used.
- No collection was made public and no rule was weakened to preserve the old behavior (owner decisions 1 and 7).
