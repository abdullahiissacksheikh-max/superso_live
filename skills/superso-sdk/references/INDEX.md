# Superso JavaScript SDK reference index

Start with the installed exact version; these references describe supersosdk 0.8.0.

**Availability on superso.live (0.8.0):** Auth, Database and Realtime are the services exercised with the SDKs against `https://api.superso.live`; production Storage acceptance passed on 24 December 2026 (resumable uploads, signed download tokens) for a project with a configured storage provider. Notifications, Payments and AI keep their 0.7.0 behaviour. **Functions and Media are NOT available on superso.live**: their methods ship in the package but calls do not work there. Do not build hosted production features on Functions or Media; write a gap report (policy rule 9) instead. The `supersosdk/management` entrypoint is trusted developer tooling only, never application code, and its end-to-end use against superso.live is not yet verified.

**Read first:** [MANDATORY_INTEGRATION_POLICY.md](../MANDATORY_INTEGRATION_POLICY.md) (mandatory rules, decision checklist, gap report).

| Need | Reference | Example |
|---|---|---|
| Initialization and URL selection | [Initialization](initialization.md), [compatibility](compatibility.md) | [Integration](../examples/integration.ts) |
| Auth, OTP, OAuth PKCE, metadata, devices and users administration | [Authentication](authentication.md) | [Authentication](../examples/authentication.ts) |
| Collections/documents, CRUD, query and transactions | [Database](database.md) | [Database](../examples/database.ts) |
| Realtime/presence/broadcast and database events | [Realtime](realtime.md) | [Realtime](../examples/realtime.ts) |
| Media REST, signaling, WebRTC and controls (NOT available on superso.live) | [Media](media.md) | [REST](../examples/media-rest.ts), [media](../examples/media.ts) |
| Buckets/files/upload, resumable parts and signed download tokens | [Storage](storage.md) | [Storage](../examples/storage.ts) |
| Notifications/inbox/preferences/devices | [Notifications](notifications.md) | [Notifications](../examples/notifications.ts) |
| WaafiPay and Stripe | [Payments](payment-gateways.md) | [Payments](../examples/payments.ts) |
| Chat/conversations and local provider/model catalogs | [AI](ai-gateways.md) | [AI](../examples/ai-gateways.ts) |
| Exact signatures/types | [API catalog](api/index.md) | [Every callable recipe](callable-examples.md) |
| Wire routes/events and errors | [HTTP](endpoints.md), [WebSocket](websocket-events.md), [errors](errors.md), [transport](core-architecture.md) | service mocks in scripts/ |
| Roles, rules, policies, trusted server keys and policy errors | [Authorization model](authorization.md) | [Authentication](../examples/authentication.ts) |
| Upgrading from 0.7.x, 0.6.x or 0.5.x | [Migration to 0.8.0](migration-0.8.0.md), [to 0.7.0](migration-0.7.0.md), [to 0.6.0](migration-0.6.0.md) | — |
| Functions runtime methods (NOT available on superso.live) | [Functions](functions.md) | — |
| Trusted developer tooling (`supersosdk/management`) | [Management](management.md) | — |
| Security/debugging | [Security](security.md), [troubleshooting](troubleshooting.md) | — |
| Provenance, compatibility and maintenance | [Delta](version-delta.md), [coverage](coverage.md), [updates](version-updates.md) | [Machine coverage](../inventories/coverage-manifest.json) |
