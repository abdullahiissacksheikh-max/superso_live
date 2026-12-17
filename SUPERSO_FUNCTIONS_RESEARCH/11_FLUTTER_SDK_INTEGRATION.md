# Flutter SDK Functions integration

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Source baseline
VERIFIED_FROM_SOURCE: authoritative Flutter tree `superso_flutter_sdk/`, not legacy Dart copy under supersosdk. Root lib/superso_flutter_sdk.dart constructs shared config and SupersoHttpClient; types use ApiResponse<T>, RequestOptions/CancelToken, immutable models and Future. `_withCancellation` races response but underlying request can keep running. E25/E26. Package version0.5.2 is a working-tree candidate, not publication evidence. No Flutter implementation was changed.

## Proposed module and mappings
Add future `lib/src/functions/{functions.dart,functions_module.dart,functions_types.dart}`, export from root and instantiate one `FunctionsModule` with shared SupersoHttpClient. Use relative paths `/functions/...` under existing configured `/v1` base. Public module has exactly five methods; admin operations stay in dashboard management API and internal worker APIs are never exported.

| npm / Flutter method | Endpoint | Behavior |
|---|---|---|
| `invoke` / `invoke` | A01: `POST /v1/functions/{functionId}/invoke` | mode=sync; completed or accepted outcome |
| `invokeAsync` / `invokeAsync` | A01: `POST /v1/functions/{functionId}/invoke` | mode=async; accepted handle |
| `getExecution` / `getExecution` | A02: `GET /v1/functions/executions/{executionId}` | actor-owned metadata |
| `getResult` / `getResult` | A03: `GET /v1/functions/executions/{executionId}/result` | actor-owned terminal result;409 pending;410 expired |
| `cancelExecution` / `cancelExecution` | A04: `POST /v1/functions/executions/{executionId}/cancel` | explicit server cancellation;202 pending termination |

```dart
// Proposed signatures; models in09 define complete wire fields.
Future<ApiResponse<InvocationOutcome<T>>> invoke<T>(
  String functionId, Object? input, {required String idempotencyKey,
  T Function(Object?)? decoder, RequestOptions? options});
Future<ApiResponse<AcceptedInvocation>> invokeAsync(
  String functionId, Object? input, {required String idempotencyKey,
  RequestOptions? options});
Future<ApiResponse<FunctionExecution>> getExecution(
  String executionId, {RequestOptions? options});
Future<ApiResponse<FunctionResult<T>>> getResult<T>(
  String executionId, {T Function(Object?)? decoder, RequestOptions? options});
Future<ApiResponse<FunctionExecution>> cancelExecution(
  String executionId, {required String reason, required String idempotencyKey,
  RequestOptions? options});
```

FunctionExecution, FunctionResult<T> and InvocationOutcome<T> immutable, fromJson/toJson where applicable; sealed accepted/completed variants, state enum with unknown fallback for forward compatibility, UTC DateTime RFC3339, optional output distinct from absent. Decoder turns Object? output into T explicitly; casting arbitrary map to T is not validation. Preserve integers within shared JSON safe range (integers above2^53−1 represented by string fields if required); no byte blobs in initial JSON invocation. A runtime JSON serializer rejects unsupported Dart objects/NaN before sending. Error codes remain shared SupersoError with status/retryAfter/details; execution business failure stays in data.

## Authentication, timeout and lifecycle
Reuse transport token store and X-API-Key headers; never retain own key copy or add dashboard credentials. New exact scopes plus legacy hierarchy and actor/subject policy apply identically to npm. Mobile apps containing public keys still require explicit function invoke policy and subject identity by default.

RequestOptions.timeout sets per-request wait; server sync wait20s and admission deadline30s default are independent. Pass options.cancelToken and disableRetry:true for invocation/cancel POST unless same-key retry explicitly requested. Existing cancellation may leave underlying network operation and admitted execution running; document this and use cancelExecution for server cancellation. dispose must cancel module-owned polling timers/listeners only, without disposing shared client twice. No extra polling helper is counted; app can poll getExecution at 1s→5s with mounted/lifecycle checks and stop at terminal.

## Platform behavior
Mobile Android/iOS, web and desktop use the existing HTTP client; no filesystem/process/FFI needed for Functions client. Flutter web needs allowed CORS origin and credentials rules already required by platform; API key/query tokens never added to URL. Browser abort support is transport-dependent, not a server cancel guarantee. Desktop uses same Future/model contract. Dart server applications may invoke with explicit server-only invocation policy but receive no privileged admin methods. Dart function execution in 05 is a separate server runtime and does not run Flutter widgets/plugins.

```dart
// Proposed SDK example, not an existing method.
final response = await superso.functions.invoke<Map<String, Object?>>(
  functionId, {'name': 'Ada'}, idempotencyKey: requestUuid,
  decoder: (value) => Map<String, Object?>.from(value as Map));
// Inspect accepted/completed variant; poll with a bounded timer if accepted.
```

## Compatibility and future tests
Additive module/models, owner-approved minor release after current candidate; no modification/publication during research. Avoid reusing numeric pagination model for later admin APIs. Document scopes,200/202 outcomes, cancellation distinction, expiry and browser-safe methods. Examples use placeholder IDs and public invoke configuration only.

T-FLUTTER: shared-client injected mock test; five exact endpoint/body/header mappings; fromJson/toJson/null/unknown-state/Unicode decoding; typed transport errors and execution failures; idempotency transport uncertainty; CancelToken while waiting and explicit server cancellation; no automatic POST duplication; dispose timer cleanup; auth cross-subject/project; mobile/web/desktop compilation in future CI; integration with future isolated backend and legacy SDK regressions. Current mission ran none of these feature tests.

Final result model is sealed FunctionSuccess<T>(executionId,output including null,expiresAt,state succeeded) or FunctionFailure(executionId,typed terminal state,error,expiresAt), never both output/error. CompletedInvocation requires terminal matching execution/result; AcceptedInvocation is async return type. RuntimeKey is a validated string value object, never registry UUID; full wire schemas are09/OpenAPI. Future version remains additive owner-approved minor with analyzer/build/platform/compatibility/package review and separate publication authorization.
