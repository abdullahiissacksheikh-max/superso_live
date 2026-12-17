# npm SDK Functions integration

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Source baseline
VERIFIED_FROM_SOURCE: `supersosdk/index.ts` constructs SupersoConfig, HttpClient and each module once; modules receive shared transport. `src/client/HttpClient.ts` performs header/base URL/error handling; `src/types/common.ts` defines ApiResponse<T> and RequestOptions with AbortSignal. Working tree package is 0.5.2, not claimed published. E23/E24/E26 provide audit references. Nothing in SDK was edited.

## Proposed public module and endpoint map
Add future `src/functions/{index.ts,functions.ts,types.ts}`; root `readonly functions: FunctionsModule`, initialized with same client and exported types. Paths relative to configured `/v1` base use `/functions/...`, avoiding duplicated `/v1`. Browser-safe means bounded invocation and own execution access only; no management, build, deploy, arbitrary execution logs, secret or worker methods. Optional administrative SDK is deliberately deferred; use owner-session dashboard service for M01–M62. Exposing admin keys in browser/mobile is prohibited.

| npm / Flutter method | Endpoint | Behavior |
|---|---|---|
| `invoke` / `invoke` | A01: `POST /v1/functions/{functionId}/invoke` | mode=sync; completed or accepted outcome |
| `invokeAsync` / `invokeAsync` | A01: `POST /v1/functions/{functionId}/invoke` | mode=async; accepted handle |
| `getExecution` / `getExecution` | A02: `GET /v1/functions/executions/{executionId}` | actor-owned metadata |
| `getResult` / `getResult` | A03: `GET /v1/functions/executions/{executionId}/result` | actor-owned terminal result;409 pending;410 expired |
| `cancelExecution` / `cancelExecution` | A04: `POST /v1/functions/executions/{executionId}/cancel` | explicit server cancellation;202 pending termination |

There are exactly five proposed public methods. invokeAsync is convenience for the same endpoint, not a fifth route. No list pagination methods are necessary in public client surface; if a future admin package is approved, use new FunctionsCursorPage<T>, not existing numeric PaginatedResult<T> (E03/E23 show heterogeneous conventions).

## Proposed typed surface
```typescript
type JsonValue = null | boolean | number | string | JsonValue[] | {[key: string]: JsonValue};
type ExecutionState = 'queued'|'leased'|'running'|'retry_wait'|'succeeded'|'failed'|'timed_out'|'canceled'|'dead_letter';
interface FunctionCallOptions { idempotencyKey: string; signal?: AbortSignal }
interface FunctionExecution { id: string; function_id: string; deployment_id: string;
  state: ExecutionState; deadline_at: string; attempt_count: number; cancel_requested: boolean }
type RuntimeKey = string; // validated by OpenAPI RuntimeKey; never registry UUID
type FunctionResult<T> = {execution_id:string;state:'succeeded';output:T;expires_at:string}
  | {execution_id:string;state:'failed'|'timed_out'|'canceled'|'dead_letter';error:{code:string;message:string};expires_at:string};
type AcceptedInvocation = {kind:'accepted';execution:FunctionExecution};
type InvocationOutcome<T> = {kind:'completed'; execution:FunctionExecution; result:FunctionResult<T>}
  | {kind:'accepted'; execution:FunctionExecution};
interface FunctionsModule {
  invoke<T=JsonValue>(functionId:string,input:JsonValue,options:FunctionCallOptions):Promise<ApiResponse<InvocationOutcome<T>>>;
  invokeAsync(functionId:string,input:JsonValue,options:FunctionCallOptions):Promise<ApiResponse<AcceptedInvocation>>;
  getExecution(executionId:string,options?:RequestOptions):Promise<ApiResponse<FunctionExecution>>;
  getResult<T=JsonValue>(executionId:string,options?:RequestOptions):Promise<ApiResponse<FunctionResult<T>>>;
  cancelExecution(executionId:string,reason:string,options:FunctionCallOptions):Promise<ApiResponse<FunctionExecution>>;
}
```
Full wire schemas live in 09/OpenAPI; module interfaces reuse or extend these and preserve snake_case conventions. Generic T is a caller expectation, not runtime validation; optionally allow explicit decoder in future without asserting structural safety. IDs encoded as path segments, reject slashes/invalid UUID locally but server remains authoritative. Preserve absence vs null, UTF-8 and finite JSON semantics.

## Transport, authentication, errors and cancellation
Shared client automatically sends X-API-Key and configured access token; module does not build a second fetch client or store tokens. Keys need new exact scope plus existing hierarchy and function policy in 07/09. Transport error objects retain code/status/retry_after/details via shared SupersoError; no error-message parsing. Execution failure is data in completed outcome; HTTP 403 remains auth error, pending result 409 is typed RESULT_NOT_READY, expired410 RESULT_EXPIRED.

Client request timeout defaults to configured value; sync server waits max 20s and returns202 if unfinished, so applications can poll. Existing send chooses caller signal instead of timeout controller (E24): future additive fix must combine timeout and caller signal, remove listeners in finally, and test both. Do not claim current SDK enforces both simultaneously. Aborting client wait does not kill server execution; call cancelExecution separately. No automatic POST retry without caller-supplied idempotency key; retry same key after transport uncertainty, never generate a new key automatically. Poll getExecution with cancellation-aware backoff 1s→5s and stop at terminal/deadline, optionally expose helper later (not counted public method).

## Example (future API only)
```typescript
const response = await superso.functions.invoke<{hello:string}>(functionId,
  {name:'Ada'}, {idempotencyKey: crypto.randomUUID()});
if (response.data.kind === 'accepted') {
  const status = await superso.functions.getExecution(response.data.execution.id);
  // Poll with bounded backoff; result is available only after terminal status.
}
```
Caller chooses a public invocation policy; privileged keys never appear in shipped source. No logs method means user code cannot read other executions or owner build diagnostics.

## Compatibility and verification
Additive module and types, no changes to existing method paths/envelopes/auth. Propose a minor release after current unpublished candidate settles; exact package number owner-approved at release, no publish now. Include migration guide for new scopes and async outcome; do not retroactively grant existing keys Functions rights. Generate types/fixtures from approved contract or verify exact parity in CI.

Future T-NPM: constructor one-client registration; exact five method→route/body/header maps; sync200/async202; failure data vs HTTP error; decoder/JSON edge cases; scope/actor isolation; encoded path IDs; timeout+AbortSignal; same-key transport replay; explicit cancellation semantics; no secret/log/admin exports. Run typecheck, build, package dry-run and existing entire SDK suite; browser bundling and supported Node environments; integration against isolated future API. All pending, not tested in this mission.

Final wire definitions are OpenAPI; completed outcomes are terminal with matching execution/result IDs and states. Async method only returns AcceptedInvocation. Transport400/401/403/409/410 errors remain SupersoError; no runtime registry UUID is accepted as a public runtime key. Future package version is an additive owner-approved minor after current unpublished candidate; release requires typecheck/build/tests/browser bundle/package dry-run/independent API fixtures and separate publication approval.
