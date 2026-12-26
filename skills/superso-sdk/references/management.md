# Management entrypoint · supersosdk 0.8.0 (trusted developer tooling)

`import { SupersoManagement } from 'supersosdk/management'` is a separate package export for trusted Node.js developer tooling. It is not re-exported by the package root, it throws `UNSUPPORTED_PLATFORM` outside Node.js (browser `window`/`document` present), and it MUST NOT be imported by application code. End-to-end use against superso.live has not been verified for this release.

`new SupersoManagement(options)` needs an explicit project and a `credentialProvider` that returns an authorized, short-lived, project-bound `ManagementCredential` (`accessToken`, `projectId`, optional `expiresAt`). Application API keys, end-user tokens, application-admin roles and trusted runtime keys are not management authorization. Never persist, embed or log management credentials.

| Namespace | Purpose |
|---|---|
| `database.collections`, `database.rules`, `database.indexes` | List/validate/create/delete/restore collections; rule drafts, deploy, history, rollback; indexes, TTL, status, rebuild |
| `policies`, `security.enforcement`, `security.wouldDeny` | Project policies, enforcement mode, would-deny evidence and summary |
| `configuration` | Discover, pull (export), validate and prepare configuration plans; apply only an owner-confirmed plan with a caller-retained UUID |
| `operations`, `audit`, `authorization` | Observe operations; filtered audit listing; the management authorization start/complete flow |

Owner confirmation happens only in the dashboard; the SDK can read or redeem an existing confirmation but cannot create owner consent. HTTP acceptance and intermediate phases are not completion: observe the operation until a terminal state. Cancellation is best effort, not rollback.

Callable coverage note: these declarations are package subpath exports (deep-only in the [inventory](../inventories/deep-only.json)) and are not part of the root callable denominators in [coverage](coverage.md).
