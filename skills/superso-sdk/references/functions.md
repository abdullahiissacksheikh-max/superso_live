# Functions · supersosdk 0.8.0 (NOT available on superso.live)

**Functions are NOT available on superso.live.** The five runtime methods below ship in the published package, but calls against `https://api.superso.live` do not work until a later platform release. Do not build hosted production features on them and do not replace them with another backend; use the [gap report](../MANDATORY_INTEGRATION_POLICY.md) instead. No management, secret, log or worker API is exported by the runtime package.

| Method | HTTP | Notes |
|---|---|---|
| `functions.invoke<T>(functionId, input, options)` | POST `/functions/:functionId/invoke` | Returns `InvocationOutcome<T>`: `kind: 'completed'` with a `FunctionResult<T>`, or `kind: 'accepted'` with an execution to poll |
| `functions.invokeAsync(functionId, input, options)` | POST `/functions/:functionId/invoke` | Returns `AcceptedInvocation` |
| `functions.getExecution(executionId, options?)` | GET `/functions/executions/:executionId` | `FunctionExecution` status |
| `functions.getResult<T>(executionId, options?)` | GET `/functions/executions/:executionId/result` | 409 `RESULT_NOT_READY` until terminal, 410 `RESULT_EXPIRED` |
| `functions.cancelExecution(executionId, reason, options)` | POST `/functions/executions/:executionId/cancel` | Explicit server cancellation |

`options.idempotencyKey` is a caller-supplied UUID and is required for every mutation; the SDK never generates a replacement key and never retries these POST requests automatically. After an uncertain transport outcome, retry only with the same key and input. A successful output may be `null`; a terminal failure is `FunctionResult` data, not an HTTP exception. Aborting the HTTP wait does not stop an admitted execution. Paths are UUID-validated and input must be bounded, finite JSON. Invocation and cancellation need the exact `functions:invoke` scope plus legacy write permission; status and results need `functions:read-execution` plus legacy read. Existing keys do not gain these scopes automatically.

Exact declarations: [API catalog](api/functions/index.md); routes: [HTTP](http/functions.md).
