# HTTP endpoint catalog

Paths are relative to the configured base and follow the [shared transport](core-architecture.md). A path containing `/v1` already has that prefix. The rendered catalog records source call sites and their known dynamic dispatches; the [machine-readable catalog](../inventories/http-endpoints.json) retains body, query/options, arguments, original path expressions and source lines. Domain guides map wrappers and aliases to these operations.

- [ai](http/ai.md) — 1 dispatch rows
- [auth](http/auth.md) — 36 dispatch rows
- [database](http/database.md) — 18 dispatch rows
- [functions](http/functions.md) — 5 dispatch rows
- [media](http/media.md) — 143 dispatch rows
- [notification](http/notification.md) — 67 dispatch rows
- [payment](http/payment.md) — 19 dispatch rows
- [realtime](http/realtime.md) — 3 dispatch rows
- [storage](http/storage.md) — 15 dispatch rows

OAuth start/complete implement the PKCE redirect handoff; legacy signIn URL helpers are deprecated and unusable for browser navigation; see [auth](authentication.md). WebSocket upgrades and frame operations are listed in [socket contracts](websocket-events.md). The advanced exported `joinAndStore` accepts a caller-supplied path; the catalog records both shipped callers separately.
