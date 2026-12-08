# HTTP routes: ai

Read the [domain guide](../ai-gateways.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| POST | `/ai/chat` | `createChatModule` | `dist/src/ai/chat.js:30` |
