> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Evidence map

All SDK source locations in this skill refer to the extracted `supersosdk@0.5.1` npm package; paths are relative to its `package/` root. Verify tarball provenance in [package inventory](PACKAGE_INVENTORY.md).

| Layer | Primary evidence | Output |
|---|---|---|
| Package root | `dist/index.d.ts` symbol graph and `dist/index.js` runtime namespace | [Export inventory](../inventories/public-exports.json) |
| Public class declarations | Declaration AST plus runtime member existence | [Members](../inventories/public-methods.json) |
| Contracts and settings | Root interfaces, types, enums and `SupersoConfigOptions` | [Types](../inventories/types.json) and [config](../inventories/configuration.json) |
| HTTP | Distributed JS call sites, dispatch helpers and shared transport | [Routes](../inventories/http-endpoints.json), [raw calls](../inventories/http-candidates.json) |
| WebSocket | Distributed JS connection, send and dispatch code, declarations | [Socket contracts](../references/websocket-events.md) |
| Usage | Strict TypeScript examples and isolated fetch/socket fixtures | [Final audit](FINAL_AUDIT.md) |

Prefer executable JS for runtime behavior and declarations for supported signatures. Use comments as evidence for documented authorization expectations only; offline tests establish what the client sends and how it reacts, not what a deployed server permits.
