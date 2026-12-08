# HTTP routes for ai

[Domain behavior and usage](../ai-gateways.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/ai.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `AIModule.chat` | `POST /ai/chat` | `ChatResponse` | `lib/src/ai/ai_module.dart:593` |
