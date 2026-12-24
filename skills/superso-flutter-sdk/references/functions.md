# Functions · superso_flutter_sdk 0.8.0 (NOT available on superso.live)

**Functions are NOT available on superso.live.** The five methods below ship in the published package, but calls against `https://api.superso.live` do not work until a later platform release. Do not build hosted production features on them and do not replace them with another backend; use the [gap report](../MANDATORY_INTEGRATION_POLICY.md) instead. No management, secret, log or worker API is exported by the application library.

| Method | HTTP |
|---|---|
| `functions.invoke<T>(functionId, input, idempotencyKey:, decoder:, options:)` | POST `/functions/:functionId/invoke` |
| `functions.invokeAsync(functionId, input, idempotencyKey:, options:)` | POST `/functions/:functionId/invoke` |
| `functions.getExecution(executionId, options:)` | GET `/functions/executions/:executionId` |
| `functions.getResult<T>(executionId, decoder:, options:)` | GET `/functions/executions/:executionId/result` |
| `functions.cancelExecution(executionId, reason:, idempotencyKey:, options:)` | POST `/functions/executions/:executionId/cancel` |

`invoke` returns a `CompletedInvocation` or an `AcceptedInvocation`; a failure result is `FunctionFailure` data, not an exception. `invoke<T>` and `getResult<T>` require an explicit decoder; a successful output can be null. Pending results throw 409 `RESULT_NOT_READY`; expired results 410 `RESULT_EXPIRED`. Mutations require a caller-retained UUID `idempotencyKey` and disable automatic retries; retry an uncertain outcome only with the same key and input. `RequestOptions.cancelToken` cancels the client wait only; use `cancelExecution` for server cancellation. Invocation and cancellation need `functions:invoke` plus legacy write permission; status and results need `functions:read-execution` plus legacy read.

Exact declarations: [API catalog](api/index.md); routes: [HTTP](http/functions.md).
