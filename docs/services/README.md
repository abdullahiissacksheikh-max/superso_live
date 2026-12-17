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
| Functions | [functions.md](functions.md) | native candidate, default off | implementation in progress; runtime blocked |

"Implemented" means code and routes exist, not that it was verified live.

## Evidence and lifecycle

Each service links its source registrations, tables, SDK surface and risk acceptance. Source presence is not provider readiness, deployment or complete E2E proof. [AUTH status](../../AUTH_VNEXT_STATUS.md) is the active feature authority and contains newer checkpoints than historical route tables. [Functions](functions.md) now has an imported blueprint and owner-authorized isolated implementation. Its runtime, stage and release acceptance remain separate; historical governance restrictions do not supersede that mission. Superso remains its own native BaaS.

A feature/API/data change updates this map and its service document, API/schema reference, SDK compatibility, security/test matrix, task evidence and release manifest as applicable. Use the [living documentation rules](../engineering/sdlc.md); do not close work with stale contracts.

## Both official SDKs

Canonical SDK implementation is in [JavaScript/TypeScript](../../supersosdk/README.md) and [Flutter](../../superso_flutter_sdk/README.md); dedicated release-repository mapping and actual publisher observations are in [OPS release evidence](../../work/initiatives/OPS-READINESS/release-automation-evidence.md). Every service/backend change uses the [independent per-SDK impact assessment](../operations/release.md#mandatory-sdk-impact-assessment). Do not publish unnecessary versions, omit supported contract changes silently, or bypass official SDK methods. Package publication and live provider behavior are separate proofs.

Final continuity: [release management](../operations/release.md#flutter--established-publication-automation-optional) documents existing Flutter publication separately from optional automation, and [npm OIDC](../operations/release.md#javascript--configured-npm-oidc-first-genuine-release-pending) awaits first genuine release. No SDK change means no publication; independent implementation/docs/skill/breaking impact remains required. [Master Runbook](../operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) governs backend availability before dependent SDK releases.
