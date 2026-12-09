# Transport, cancellation and errors

## Requests

`SupersoHttpClient` exposes typed `get<T>`, `post<T>`, `patch<T>`, `put<T>`, `delete<T>`, generic `send<T>`, and `postMultipart<T>`. The caller supplies the path for these generic APIs. Query serialization skips nulls and encodes each key and stringified value with `Uri.encodeQueryComponent`. Module path segments use `encodeSegment` (`Uri.encodeComponent`); since 0.5.3 an empty, `.` or `..` id makes the returned Future fail with `ValidationError` before any request (it is not a synchronous throw) (domain wrappers such as notifications may re-wrap it, for example as `NotificationError` with code `VALIDATION_ERROR`). The [route inventory](../inventories/http-routes.json) records exact expressions.

JSON requests merge content type, config defaults, and per-request headers, then add configured project key and bearer token. JSON is encoded only for a non-null body. Multipart delegates content type and boundary creation to `package:http`. Keep global and per-request Content-Type clear for uploads. CDN download uses a separate plain absolute URL GET with no shared header or retry machinery.

`RetryPolicy` defaults to GET, HEAD, PUT and DELETE, three total attempts, 300 ms initial backoff, factor two and 5 s ceiling. HEAD is present in the retry policy set. The public `HttpMethod` enum exposes GET, POST, PUT, PATCH and DELETE. Default retry statuses are 408, 429, 500, 502, 503 and 504. Eligible transport or other statusless SDK errors can retry. Cancellation, validation, auth, permission, not-found and conflict bypass the retry loop. Multipart performs one attempt. Request interceptors execute for each JSON attempt, after retry eligibility is selected from the original verb.

A timeout or `CancelToken` bounds the wait for the send future, before buffering the response stream. Underlying network I/O can continue. The SDK starts the underlying send before checking whether its token was already cancelled. Check the token before calling the SDK if the app needs to avoid dispatch. Cancellation races the result and cannot stop a request the server has received. A retry delay can finish before cancellation is observed on the next attempt.

## Responses and failures

A JSON object goes through `ApiResponse<T>.fromJson`. The decoder converts `data` to the requested type. Inspect `success` separately from HTTP status. Empty or non-object 2xx bodies use the bare success path and still must satisfy the decoder or the requested type. Without a decoder, a raw payload assignable to `T` is returned unchanged. A type mismatch yields null when `T` accepts null, or `SupersoError` with code `DECODE_ERROR` otherwise. Non-JSON text is converted to a failure-shaped map before envelope handling.

| Condition | Shared result |
|---|---|
| 400 or 422 | `ValidationError` |
| 401 | `AuthenticationError`; `MISSING_ACCESS_TOKEN` → `UserTokenRequiredError` (0.6.0) |
| 403 | `PermissionError`; `POLICY_DENIED` → `PolicyDeniedError`, `TRUSTED_KEY_REQUIRED` → `TrustedKeyRequiredError` (0.6.0) |
| 404 | `NotFoundError` |
| 409 | `ConflictError` |
| 429 | `RateLimitError` |
| >=500 | `ServerError` |
| Other non-2xx | `SupersoError` |
| Transport failure or timeout | `NetworkError` |
| Caller cancellation | `CancelledError` |
| Shared-client requests after disposal | `SupersoError` with `CLIENT_DISPOSED` |
| Invalid or (0.6.0) unversioned `baseUrl` (constructor, no request) | `ConfigurationError` (extends `ValidationError`) |
| `UnsupportedOperationError` (code `UNSUPPORTED_OPERATION`) | Still exported; its 0.5.3 dashboard-only callers were removed in 0.6.0 |

## Notification user-scope errors (0.7.0 backend)

403 `FORBIDDEN_USER` → `PermissionError`; another user's device → 404 (`NotificationError`); 415 `UNSUPPORTED_MEDIA_TYPE` → `NotificationError` with `status` 415 and `backendCode`; 403 `PROTECTED_TARGET` (policy admin changing a peer admin) → `PermissionError` with `backendCode`. `TRUSTED_KEY_REQUIRED` and `MISSING_ACCESS_TOKEN` pass through as their typed errors.

## Authorization errors (0.6.0)

`PolicyDeniedError.policy` reads `error.details.policy`. `POLICY_UNAVAILABLE` (503) stays a `ServerError`. `isAuthorizationPolicyError(error)` is true for the three typed classes and a 503 `POLICY_UNAVAILABLE`; these pass through Notification, Storage, AI and Payment wrappers unchanged (`POLICY_UNAVAILABLE` and `PermissionError` also through Media). `AuthorizationErrorCodes` names `POLICY_DENIED`, `TRUSTED_KEY_REQUIRED`, `MISSING_ACCESS_TOKEN`, `POLICY_UNAVAILABLE`, `FORBIDDEN_USER`, `USER_ID_REQUIRED`, `ROLE_SOURCE_NOT_PROTECTED`, `ROLE_SOURCE_IN_USE` (`all` lists them); `backendCodeOf(error)` reads a backend code from any error. In Flutter a plain 403 `FORBIDDEN_USER` is rethrown as `PermissionError`. See the [authorization model](authorization.md).

Request interception and JSON encoding run before the transport catch. Errors thrown by custom interceptors or decoders can propagate in their original type.

Modules may translate shared errors and code-specific responses. Since 0.5.4 the payment module keeps the backend envelope when it re-wraps an error as `PaymentError`, so `backendCode` can be compared with `PaymentErrorCodes`; payment methods that take `idempotencyKey` send it as the `Idempotency-Key` header (see [payments](payments.md#payment-security-model-054-backend-arch-07)). Read the domain guide for its mapping. The [exact error API](api/errors/index.md) lists constructor arguments and status fields. Evidence is in `lib/src/client/superso_http_client.dart`, `lib/src/config/superso_config.dart`, `lib/src/types/common.dart`, `lib/src/errors/superso_error.dart`, and `lib/src/utils/url.dart`.

## Retry overrides and policy details (0.5.2, envelope reading updated in 0.5.3)

`RequestOptions.disableRetry` defaults to false; true forces one transport attempt regardless of configured retryable methods. OAuth start/complete set it true internally. Since 0.5.3 the shared client records the backend envelope `{success:false, error:{code, message, retry_after, policy, details}}` on each thrown error. `SupersoError.backendCode` returns `error.code` (for example `INSUFFICIENT_PERMISSIONS`, `ACCESS_DENIED`; legacy fallback: a string `details['error']`), `retryAfterSeconds` returns a nonnegative integer `error.retry_after` (or `details['retry_after']`), and the new `requiredPermission` returns `error.details.required_permission` for `INSUFFICIENT_PERMISSIONS`. `code` remains the SDK class code (`PERMISSION_ERROR`, ...) and `SupersoError.details` keeps its 0.5.2 shape. None of these causes scheduling or retry; missing or differently typed values return null. The root export `attachErrorEnvelope` is SDK-internal; do not call it from apps. Model role labels do not grant authorization.
