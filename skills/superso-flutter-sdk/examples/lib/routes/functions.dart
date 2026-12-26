// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// POST /functions/executions/:executionId/cancel
Future<ApiResponse<FunctionExecution>> functionsModuleCancelExecution(
        FunctionsModule receiver, String executionId,
        {required String reason,
        required String idempotencyKey,
        RequestOptions? options}) =>
    receiver.cancelExecution(executionId,
        reason: reason, idempotencyKey: idempotencyKey, options: options);

/// GET /functions/executions/:executionId
Future<ApiResponse<FunctionExecution>> functionsModuleGetExecution(
        FunctionsModule receiver, String executionId,
        {RequestOptions? options}) =>
    receiver.getExecution(executionId, options: options);

/// GET /functions/executions/:executionId/result
Future<ApiResponse<FunctionResult<T>>> functionsModuleGetResult<T>(
        FunctionsModule receiver, String executionId,
        {required T Function(Object?) decoder, RequestOptions? options}) =>
    receiver.getResult<T>(executionId, decoder: decoder, options: options);

/// POST /functions/:functionId/invoke
Future<ApiResponse<InvocationOutcome<T>>> functionsModuleInvoke<T>(
        FunctionsModule receiver, String functionId, Object? input,
        {required String idempotencyKey,
        required T Function(Object?) decoder,
        RequestOptions? options}) =>
    receiver.invoke<T>(functionId, input,
        idempotencyKey: idempotencyKey, decoder: decoder, options: options);

/// POST /functions/:functionId/invoke
Future<ApiResponse<AcceptedInvocation<Object?>>> functionsModuleInvokeAsync(
        FunctionsModule receiver, String functionId, Object? input,
        {required String idempotencyKey, RequestOptions? options}) =>
    receiver.invokeAsync(functionId, input,
        idempotencyKey: idempotencyKey, options: options);
