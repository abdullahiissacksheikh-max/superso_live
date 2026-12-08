# HTTP routes for realtime

[Domain behavior and usage](../realtime.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/realtime.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `RealtimeRestClient.publish` | `POST /realtime/publish` | `RealtimePublishResult` | `lib/src/realtime/realtime_module.dart:87` |
| `RealtimeRestClient.broadcast` | `POST /realtime/broadcast` | `RealtimePublishResult` | `lib/src/realtime/realtime_module.dart:107` |
| `RealtimeRestClient.presence` | `GET /realtime/presence/:channel` | `RealtimePresenceListResult` | `lib/src/realtime/realtime_module.dart:122` |
