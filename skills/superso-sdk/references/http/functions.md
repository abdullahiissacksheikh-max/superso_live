# HTTP routes: functions

Read the [domain guide](../functions.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| POST | `/functions/${id(functionId)}/invoke` | `FunctionsModule.invoke` | `dist/src/functions/functions.js:111` |
| POST | `/functions/${id(functionId)}/invoke` | `FunctionsModule.invokeAsync` | `dist/src/functions/functions.js:118` |
| GET | `/functions/executions/${id(executionId)}` | `FunctionsModule.getExecution` | `dist/src/functions/functions.js:126` |
| GET | `/functions/executions/${id(executionId)}/result` | `FunctionsModule.getResult` | `dist/src/functions/functions.js:130` |
| POST | `/functions/executions/${id(executionId)}/cancel` | `FunctionsModule.cancelExecution` | `dist/src/functions/functions.js:137` |
