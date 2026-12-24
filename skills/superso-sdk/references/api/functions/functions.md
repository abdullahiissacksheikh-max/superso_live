# functions: functions

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## FunctionsModule

Root runtime export.

Evidence: `dist/src/functions/functions.d.ts:5`.

```ts
export declare class FunctionsModule  {
  constructor(client: HttpClient);
  invoke<T = FunctionJsonValue>(functionId: string, input: FunctionJsonValue, options: FunctionCallOptions): Promise<ApiResponse<InvocationOutcome<T>>>;
  invokeAsync(functionId: string, input: FunctionJsonValue, options: FunctionCallOptions): Promise<ApiResponse<AcceptedInvocation>>;
  getExecution(executionId: string, options?: RequestOptions): Promise<ApiResponse<FunctionExecution>>;
  getResult<T = FunctionJsonValue>(executionId: string, options?: RequestOptions): Promise<ApiResponse<FunctionResult<T>>>;
  cancelExecution(executionId: string, reason: string, options: FunctionCallOptions): Promise<ApiResponse<FunctionExecution>>;
}
```
