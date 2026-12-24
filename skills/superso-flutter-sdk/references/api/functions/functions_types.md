# functions_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AcceptedInvocation

Class from `lib/src/functions/functions_types.dart:309`.

```dart
final class AcceptedInvocation<T> extends InvocationOutcome<T> {
  const AcceptedInvocation(super.execution)
}
```

- `AcceptedInvocation` constructor at line 311

## CompletedInvocation

Class from `lib/src/functions/functions_types.dart:317`.

```dart
final class CompletedInvocation<T> extends InvocationOutcome<T> {
  factory CompletedInvocation( FunctionExecution execution, FunctionResult<T> result)
  final FunctionResult<T> result
}
```

- `CompletedInvocation` constructor at line 319
- `result` field at line 329

## FunctionExecution

Class from `lib/src/functions/functions_types.dart:105`.

```dart
class FunctionExecution {
  FunctionExecution.fromJson(Map<String, dynamic> j)
  final String id
  final String projectId
  final String environment
  final String functionId
  final String deploymentId
  final DateTime createdAt
  final DateTime deadlineAt
  final FunctionExecutionState state
  final String rawState
  final int attemptCount
  final bool cancelRequested
  final String? errorCode
  final bool? logsIncomplete
  Map<String, dynamic> toJson()
}
```

- `FunctionExecution.fromJson` constructor at line 108
- `id` field at line 124
- `projectId` field at line 124
- `environment` field at line 124
- `functionId` field at line 124
- `deploymentId` field at line 124
- `createdAt` field at line 127
- `deadlineAt` field at line 127
- `state` field at line 130
- `rawState` field at line 133
- `attemptCount` field at line 136
- `cancelRequested` field at line 139
- `errorCode` field at line 142
- `logsIncomplete` field at line 145
- `toJson` method at line 148

## FunctionExecutionState

Enum from `lib/src/functions/functions_types.dart:54`.

```dart
enum FunctionExecutionState {
  queued
  leased
  running
  retryWait
  succeeded
  failed
  timedOut
  canceled
  deadLetter
  unknown
  static FunctionExecutionState parse(String v)
  String get wire
}
```

- `queued` enumValue at line 56
- `leased` enumValue at line 59
- `running` enumValue at line 62
- `retryWait` enumValue at line 65
- `succeeded` enumValue at line 68
- `failed` enumValue at line 71
- `timedOut` enumValue at line 74
- `canceled` enumValue at line 77
- `deadLetter` enumValue at line 80
- `unknown` enumValue at line 83
- `parse` method at line 86
- `wire` getter at line 94

## FunctionFailure

Class from `lib/src/functions/functions_types.dart:236`.

```dart
final class FunctionFailure<T> extends FunctionResult<T> {
  factory FunctionFailure(String executionId, DateTime expiresAt, FunctionExecutionState state, String code, String message)
  final String code
  final String message
  Map<String, dynamic> toJson()
}
```

- `FunctionFailure` constructor at line 238
- `code` field at line 255
- `message` field at line 255
- `toJson` method at line 259

## FunctionResult

Class from `lib/src/functions/functions_types.dart:167`.

```dart
sealed class FunctionResult<T> {
  const FunctionResult(this.executionId, this.expiresAt, this.state)
  final String executionId
  final DateTime expiresAt
  final FunctionExecutionState state
  static FunctionResult<T> fromJson<T>( Map<String, dynamic> j, T Function(Object?) decoder)
  Map<String, dynamic> toJson()
}
```

- `FunctionResult` constructor at line 169
- `executionId` field at line 172
- `expiresAt` field at line 175
- `state` field at line 178
- `fromJson` method at line 181
- `toJson` method at line 209

## FunctionSuccess

Class from `lib/src/functions/functions_types.dart:215`.

```dart
final class FunctionSuccess<T> extends FunctionResult<T> {
  const FunctionSuccess(String executionId, DateTime expiresAt, this.output)
  final T output
  Map<String, dynamic> toJson()
}
```

- `FunctionSuccess` constructor at line 217
- `output` field at line 221
- `toJson` method at line 225

## InvocationOutcome

Class from `lib/src/functions/functions_types.dart:270`.

```dart
sealed class InvocationOutcome<T> {
  const InvocationOutcome(this.execution)
  final FunctionExecution execution
  static InvocationOutcome<T> fromJson<T>( Map<String, dynamic> j, T Function(Object?) decoder)
}
```

- `InvocationOutcome` constructor at line 272
- `execution` field at line 275
- `fromJson` method at line 278
