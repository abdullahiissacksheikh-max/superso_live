# functions_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## FunctionsModule

Class from `lib/src/functions/functions_module.dart:73`.

```dart
class FunctionsModule {
  FunctionsModule(this._client)
  Future<ApiResponse<InvocationOutcome<T>>> invoke<T>( String functionId, Object? input, {required String idempotencyKey, required T Function(Object?) decoder, RequestOptions? options})
  Future<ApiResponse<AcceptedInvocation<Object?>>> invokeAsync( String functionId, Object? input, {required String idempotencyKey, RequestOptions? options})
  Future<ApiResponse<FunctionExecution>> getExecution(String executionId, {RequestOptions? options})
  Future<ApiResponse<FunctionResult<T>>> getResult<T>(String executionId, {required T Function(Object?) decoder, RequestOptions? options})
  Future<ApiResponse<FunctionExecution>> cancelExecution(String executionId, {required String reason, required String idempotencyKey, RequestOptions? options})
}
```

- `FunctionsModule` constructor at line 75
- `invoke` method at line 80
- `invokeAsync` method at line 98
- `getExecution` method at line 120
- `getResult` method at line 128
- `cancelExecution` method at line 136
