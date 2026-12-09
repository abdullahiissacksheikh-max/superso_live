# Notification route classification (closure review, 2026-12-08)

Scope: the 12 `/v1/notifications/*` backend routes that SDK 0.6.0 did not cover (parity gate `parity_gate_060`, 12 pending-owner entries). Each route was reviewed on its merits against plan 13, the handler code (`backend/internal/modules/notification/sdk/{routes,handler}`), dashboard needs, both SDKs and developer experience. **Status: classification proposed, owner approval requested.** The parity gate passes only once the owner approves the 4 alias exceptions.

Auth abbreviations:
- **key**: project API key with read/write.
- **user-scoped**: with a user token, the user is taken from the token; another `user_id` gets 403 `FORBIDDEN_USER`. A trusted server key may name any user. Key-only calls are logged in report-only projects and refused in enforced ones.
- **send**: the `notifications.send` policy or a trusted server key.

| # | Method + route | Purpose / consumer | Auth (after this change) | Classification | SDK equivalent (0.7.0, JS / Flutter) |
|---|---|---|---|---|---|
| 1 | GET `/inbox/users/:userId` | A user's inbox | user-scoped (InboxGuard) | **compatibility alias** of GET `/inbox?user_id=` | `inbox.list` (both); not added |
| 2 | POST `/queue/:id/retry` | Retry a failed delivery (support tooling, backend jobs) | key + send | **SDK-facing (server)** | `queue.retry(id)` |
| 3 | GET `/preferences/categories` | A user's per-category preferences (settings screens) | user-scoped | **SDK-facing** | `preferences.categories(userId?)` |
| 4 | GET `/preferences/languages` | Supported languages (reference data, sibling of timezones/frequencies) | key | **SDK-facing** | `preferences.languages()` |
| 5 | POST `/preferences/preview` | Preview which channels a user would receive (settings UX) | user-scoped | **SDK-facing** | `preferences.preview(...)` |
| 6 | GET `/preferences/users/:userId` | A user's preferences | user-scoped | **compatibility alias** of GET `/preferences?user_id=` | `preferences.get` (both); not added |
| 7 | PUT `/events/:id` | Update an event | key (write) | **compatibility alias** of PATCH (same handler) | `updateEvent` (PATCH); not added |
| 8 | GET `/events/:id/templates` | An event's template mapping (admin tooling) | key | **SDK-facing** | `getEventTemplates(id)` |
| 9 | PUT `/events/:id/templates` | Replace the template mapping | key (write) | **compatibility alias** of PATCH (same handler) | existing PATCH method; not added |
| 10 | POST `/events/:id/test` | Test-fire an event. It really delivers unless `dry_run: true`. | key + send | **SDK-facing (server)** | `testEvent(id, …)`; the docs warn about `dry_run` |
| 11 | GET `/channels` | The project's channels: name, description, enabled. No credentials. | key | **SDK-facing** | `channels.list()` |
| 12 | GET `/channels/:channel` | One channel | key | **SDK-facing** | `channels.get(channel)` |

**Result:** 8 routes are added to both SDKs (0.7.0, additive). The 4 aliases are excluded as compatibility aliases and are kept for existing integrations. No privileged route is newly exposed. The two routes that send (2, 10) keep the `notifications.send` gate.

## Security finding fixed by this review

The review found that the notification **preferences** and **devices** routes accepted a caller-chosen `user_id` with only the public key. That let any app user read or change another user's preferences and list their push device tokens. This is the same shape as the inbox issue fixed in ARCH-08.

These routes now use `UserScopeGuard`: preferences (get, update, reset, categories, preview, by-user) and devices (register, list, update, deactivate).
- Update and deactivate also check that the device belongs to the signed-in user.
- `preferences/all` needs a trusted server key (`ProjectWideGuard`).
- In report-only projects, key-only calls still pass but are logged and counted (would-deny counter, see below).

Tests: `backend/internal/modules/extauth/tests/arch08_user_data_test.go`.

## Parity gate after the change

`backend=275 js=260 flutter=260`. 8 failures, all of them the 4 aliases × 2 SDKs. They are recorded in `local/engineering-tools/parity/exceptions.json` as `compatibility-alias`, `pending-owner-decision`. The 16 stale entries for the 8 newly covered routes were removed. When the owner approves, the 4 entries become `approved` and the gate passes. No other discrepancy is hidden.
