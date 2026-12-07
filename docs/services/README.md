# Service map

Status: current implementation by static reading. Owner: project owner. Static review: 2026-12-06, revision `c167bce` plus existing worktree; no service execution.

| Service | Doc | Backend modules | State |
|---|---|---|---|
| Platform | [platform.md](platform.md) | admin, project, apikey | implemented |
| Auth | [auth.md](auth.md) | auth, extauth | implemented; vNext in progress |
| Database | [database.md](database.md) | database | implemented |
| Realtime | [realtime.md](realtime.md) | realtime | implemented |
| Storage | [storage.md](storage.md) | storage | implemented; some adapters stubbed |
| Notifications | [notifications.md](notifications.md) | notification | implemented; provider limits |
| Media | [media.md](media.md) | media | implemented |
| Payments | [payments.md](payments.md) | payment, stripe | implemented |
| AI Gateway | [ai.md](ai.md) | ai | implemented |
| Analytics | [analytics.md](analytics.md) | analytics | implemented |
| Functions | [functions.md](functions.md) | none | proposed |

"Implemented" means code and routes exist, not that it was verified live.

## Evidence and lifecycle

Each service links its source registrations, tables, SDK surface and risk acceptance. Source presence is not provider readiness, deployment or complete E2E proof. [AUTH status](../../AUTH_VNEXT_STATUS.md) is the active feature authority and contains newer checkpoints than historical route tables. [Functions](functions.md) remains proposed; no local blueprint is present to import. Do not substitute another BaaS for Superso or add feature implementation during governance work.

A feature/API/data change updates this map and its service document, API/schema reference, SDK compatibility, security/test matrix, task evidence and release manifest as applicable. Use the [living documentation rules](../engineering/sdlc.md); do not close work with stale contracts.
