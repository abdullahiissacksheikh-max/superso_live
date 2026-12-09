# Errors and response shapes

Use [the shared error mapping](core-architecture.md#http-pipeline) for bare shared HTTP calls. Each domain reference explains which requests wrap errors and how to narrow them. All declared error constructors, translators, status and details fields can be found in the [API index](api/index.md) under the domain's `errors` source, or [shared errors](api/errors/SupersoError.md).

`ApiResponse<T>` declares `success`, `message`, `data`, and optional `meta`. `ApiError` is a separate declared shape. Neither is a general runtime validator. Check the operation's actual return type: some return an envelope, some unwrap or normalize it, some return an acknowledgment or `void`, and some are synchronous local helpers. For exact shared shapes (`RequestOptions`, `Pagination`, etc.) see [common types](api/types/common.md).

```ts
import { AuthenticationError, NetworkError, Superso, SupersoError } from "supersosdk";

export async function getIdentity(sdk: Superso) {
  try {
    return await sdk.auth.me();
  } catch (error: unknown) {
    if (error instanceof AuthenticationError) return undefined;
    if (error instanceof NetworkError) throw new Error("Could not contact the API", { cause: error });
    if (error instanceof SupersoError && error.status === 429) {
      throw new Error("Identity request rate limited", { cause: error });
    }
    throw error;
  }
}
```

Since 0.5.3 these getters read the real backend envelope `{ success: false, error: { code, message, retry_after, policy, details } }` stored in `details`:

- `backendCode` — the backend's own code from `error.code` (for example `INSUFFICIENT_PERMISSIONS`, `ACCESS_DENIED`, `ORIGIN_NOT_ALLOWED`); falls back to a legacy flat string `details.error`. `code` remains the SDK's generic class code (`PERMISSION_ERROR`, ...).
- `retryAfterSeconds` — finite nonnegative `error.retry_after` (or legacy top-level `retry_after`).
- `requiredPermission` (new) — for `INSUFFICIENT_PERMISSIONS`, the API key permission named in `error.details.required_permission`.

Missing or malformed values are `undefined`. Two new `SupersoError` subclasses are thrown without a request: `ConfigurationError` (`CONFIGURATION_ERROR`) for an invalid `baseUrl`, synchronously from the constructor, and `UnsupportedOperationError` (`UNSUPPORTED_OPERATION`, still exported; its 0.5.3 dashboard-only callers were removed in 0.6.0). Since 0.6.0 an unversioned `baseUrl` also throws `ConfigurationError`. An empty, `.` or `..` resource id throws `ValidationError`.

## Notification user-scope errors (0.7.0 backend)

403 `FORBIDDEN_USER` (another user's `user_id`), 404 (another user's device) and 415 `UNSUPPORTED_MEDIA_TYPE` on notification preferences/devices stay in the module error class (`ProviderError`) with `status` and `backendCode` set; `TRUSTED_KEY_REQUIRED` and `MISSING_ACCESS_TOKEN` still pass through as typed errors. 403 `PROTECTED_TARGET` (policy admin modifying a peer admin) is a plain `PermissionError` with `backendCode`.

## Authorization errors (0.6.0)

The shared HTTP client maps 403 `POLICY_DENIED` to `PolicyDeniedError` (`error.policy` from `error.details.policy`), 403 `TRUSTED_KEY_REQUIRED` to `TrustedKeyRequiredError` (both extend `PermissionError`) and 401 `MISSING_ACCESS_TOKEN` to `UserTokenRequiredError` (extends `AuthenticationError`); 503 `POLICY_UNAVAILABLE` stays a `ServerError`. `isAuthorizationPolicyError(err)` is true exactly for those cases, and notification, storage, AI and payment wrappers rethrow them unchanged. `err.name` is the new class name, so compare with `instanceof` or `backendCode`. `AuthorizationErrorCodes` names `POLICY_DENIED`, `TRUSTED_KEY_REQUIRED`, `MISSING_ACCESS_TOKEN`, `POLICY_UNAVAILABLE`, `ROLE_SOURCE_NOT_PROTECTED`, `ROLE_SOURCE_IN_USE`, `FORBIDDEN_USER` and `USER_ID_REQUIRED`. In JS a plain 403 such as `FORBIDDEN_USER` stays wrapped in the module error (`InboxError`); check `backendCode`. See the [authorization model](authorization.md).

Payment backend codes (0.5.4) such as `TRUSTED_KEY_REQUIRED`, `ORDER_NOT_PAYABLE`, `IDEMPOTENCY_KEY_REUSED`, `IN_PROGRESS` and `REFUND_EXCEEDS_ORIGINAL` are named by the root export `PaymentErrorCodes`; compare them with `error.backendCode`. A purchase failure re-thrown as `PurchaseError` keeps the real HTTP status since 0.5.4 (404/503 were reported as 402). See [payment codes](payment-gateways.md#payment-backend-codes-054).

```ts
import { PermissionError } from "supersosdk";

export function describeDenied(error: unknown): string | undefined {
  if (error instanceof PermissionError && error.backendCode === "INSUFFICIENT_PERMISSIONS") {
    return `API key lacks ${error.requiredPermission ?? "the required permission"}`;
  }
  return undefined;
}
``` Auth requests, including single-use OAuth completion, are never automatically retried.
