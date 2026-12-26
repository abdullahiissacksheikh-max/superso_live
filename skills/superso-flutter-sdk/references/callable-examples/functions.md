# functions callable examples

## AcceptedInvocation.AcceptedInvocation

Published `lib/src/functions/functions_types.dart:311`; [AcceptedInvocation.AcceptedInvocation declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AcceptedInvocation(execution);
```

## CompletedInvocation.CompletedInvocation

Published `lib/src/functions/functions_types.dart:319`; [CompletedInvocation.CompletedInvocation declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CompletedInvocation(execution, result);
```

## FunctionExecution.FunctionExecution.fromJson

Published `lib/src/functions/functions_types.dart:108`; [FunctionExecution.FunctionExecution.fromJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FunctionExecution.fromJson(j);
```

## FunctionExecution.toJson

Published `lib/src/functions/functions_types.dart:148`; [FunctionExecution.toJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## FunctionExecutionState.parse

Published `lib/src/functions/functions_types.dart:86`; [FunctionExecutionState.parse declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.parse(v);
```

## FunctionExecutionState.wire

Published `lib/src/functions/functions_types.dart:94`; [FunctionExecutionState.wire declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.wire;
```

## FunctionFailure.FunctionFailure

Published `lib/src/functions/functions_types.dart:238`; [FunctionFailure.FunctionFailure declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FunctionFailure(executionId, expiresAt, state, code, message);
```

## FunctionFailure.toJson

Published `lib/src/functions/functions_types.dart:259`; [FunctionFailure.toJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## FunctionResult.FunctionResult

Published `lib/src/functions/functions_types.dart:169`; [FunctionResult.FunctionResult declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FunctionResult(executionId, expiresAt, state);
```

## FunctionResult.fromJson

Published `lib/src/functions/functions_types.dart:181`; [FunctionResult.fromJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromJson(j, decoder);
```

## FunctionResult.toJson

Published `lib/src/functions/functions_types.dart:209`; [FunctionResult.toJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## FunctionSuccess.FunctionSuccess

Published `lib/src/functions/functions_types.dart:217`; [FunctionSuccess.FunctionSuccess declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FunctionSuccess(executionId, expiresAt, output);
```

## FunctionSuccess.toJson

Published `lib/src/functions/functions_types.dart:225`; [FunctionSuccess.toJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## FunctionsModule.FunctionsModule

Published `lib/src/functions/functions_module.dart:75`; [FunctionsModule.FunctionsModule declaration](../api/functions/functions_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FunctionsModule(_client);
```

## FunctionsModule.invoke

Published `lib/src/functions/functions_module.dart:80`; [FunctionsModule.invoke declaration](../api/functions/functions_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.invoke(functionId, input, idempotencyKey: idempotencyKey, decoder: decoder, options: options);
```

## FunctionsModule.invokeAsync

Published `lib/src/functions/functions_module.dart:98`; [FunctionsModule.invokeAsync declaration](../api/functions/functions_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.invokeAsync(functionId, input, idempotencyKey: idempotencyKey, options: options);
```

## FunctionsModule.getExecution

Published `lib/src/functions/functions_module.dart:120`; [FunctionsModule.getExecution declaration](../api/functions/functions_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getExecution(executionId, options: options);
```

## FunctionsModule.getResult

Published `lib/src/functions/functions_module.dart:128`; [FunctionsModule.getResult declaration](../api/functions/functions_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getResult(executionId, decoder: decoder, options: options);
```

## FunctionsModule.cancelExecution

Published `lib/src/functions/functions_module.dart:136`; [FunctionsModule.cancelExecution declaration](../api/functions/functions_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.cancelExecution(executionId, reason: reason, idempotencyKey: idempotencyKey, options: options);
```

## InvocationOutcome.InvocationOutcome

Published `lib/src/functions/functions_types.dart:272`; [InvocationOutcome.InvocationOutcome declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
InvocationOutcome(execution);
```

## InvocationOutcome.fromJson

Published `lib/src/functions/functions_types.dart:278`; [InvocationOutcome.fromJson declaration](../api/functions/functions_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromJson(j, decoder);
```
