# HTTP routes for functions

[Domain behavior and usage](../functions.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/functions.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `FunctionsModule.invoke` | `POST /functions/:functionId/invoke` | `Uint8List` | `lib/src/functions/functions_module.dart:90` |
| `FunctionsModule.invokeAsync` | `POST /functions/:functionId/invoke` | `Uint8List` | `lib/src/functions/functions_module.dart:106` |
| `FunctionsModule.getExecution` | `GET /functions/executions/:executionId` | `Uint8List` | `lib/src/functions/functions_module.dart:122` |
| `FunctionsModule.getResult` | `GET /functions/executions/:executionId/result` | `Uint8List` | `lib/src/functions/functions_module.dart:130` |
| `FunctionsModule.cancelExecution` | `POST /functions/executions/:executionId/cancel` | `Uint8List` | `lib/src/functions/functions_module.dart:145` |
