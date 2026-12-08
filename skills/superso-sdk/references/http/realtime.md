# HTTP routes: realtime

Read the [domain guide](../realtime.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| POST | `/realtime/publish` | `RealtimeRestClient.publish` | `dist/src/realtime/client.js:16` |
| POST | `/realtime/broadcast` | `RealtimeRestClient.broadcast` | `dist/src/realtime/client.js:20` |
| GET | `/realtime/presence/:channel` | `RealtimeRestClient.presence` | `dist/src/realtime/client.js:24` |
