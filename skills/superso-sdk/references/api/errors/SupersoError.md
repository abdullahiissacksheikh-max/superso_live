# errors: SupersoError

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AuthenticationError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:52`.

```ts
export declare class AuthenticationError extends SupersoError  {
  constructor(message?: string, details?: unknown);
}
```

## AuthorizationErrorCode

Root type-only export.

Evidence: `dist/src/errors/SupersoError.d.ts:116`.

```ts
export type AuthorizationErrorCode = (typeof AuthorizationErrorCodes)[keyof typeof AuthorizationErrorCodes];
```

## AuthorizationErrorCodes

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:106`.

```ts
const AuthorizationErrorCodes: {
    readonly POLICY_DENIED: "POLICY_DENIED";
    readonly TRUSTED_KEY_REQUIRED: "TRUSTED_KEY_REQUIRED";
    readonly MISSING_ACCESS_TOKEN: "MISSING_ACCESS_TOKEN";
    readonly POLICY_UNAVAILABLE: "POLICY_UNAVAILABLE";
    readonly ROLE_SOURCE_NOT_PROTECTED: "ROLE_SOURCE_NOT_PROTECTED";
    readonly ROLE_SOURCE_IN_USE: "ROLE_SOURCE_IN_USE";
    readonly FORBIDDEN_USER: "FORBIDDEN_USER";
    readonly USER_ID_REQUIRED: "USER_ID_REQUIRED";
}
```

## ConfigurationError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:35`.

```ts
export declare class ConfigurationError extends SupersoError  {
  constructor(message: string);
}
```

## ConflictError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:64`.

```ts
export declare class ConflictError extends SupersoError  {
  constructor(message?: string, details?: unknown);
}
```

## errorFromResponse

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:167`.

```ts
export declare function errorFromResponse(status: number, message: string, details?: unknown): SupersoError;
```

## isAuthorizationPolicyError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:160`.

```ts
export declare function isAuthorizationPolicyError(err: unknown): err is SupersoError;
```

## NetworkError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:72`.

```ts
export declare class NetworkError extends SupersoError  {
  constructor(message?: string, details?: unknown);
}
```

## NotFoundError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:60`.

```ts
export declare class NotFoundError extends SupersoError  {
  constructor(message?: string, details?: unknown);
}
```

## PermissionError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:56`.

```ts
export declare class PermissionError extends SupersoError  {
  constructor(message?: string, details?: unknown);
}
```

## PolicyDeniedError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:122`.

```ts
export declare class PolicyDeniedError extends PermissionError  {
  constructor(message?: string, details?: unknown);
  get policy(): string | undefined;
}
```

## RateLimitError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:68`.

```ts
export declare class RateLimitError extends SupersoError  {
  constructor(message?: string, details?: unknown);
}
```

## ServerError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:76`.

```ts
export declare class ServerError extends SupersoError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## SupersoError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:14`.

```ts
export declare class SupersoError extends Error  {
  readonly status?: number;
  readonly code?: string;
  readonly details?: unknown;
  get backendCode(): string | undefined;
  get retryAfterSeconds(): number | undefined;
  get requiredPermission(): string | undefined;
  constructor(options: SupersoErrorOptions);
}
```

## SupersoErrorOptions

Root type-only export.

Evidence: `dist/src/errors/SupersoError.d.ts:7`.

```ts
export interface SupersoErrorOptions  {
  message: string;
  status?: number;
  code?: string;
  details?: unknown;
}
```

## TrustedKeyRequiredError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:135`.

```ts
export declare class TrustedKeyRequiredError extends PermissionError  {
  constructor(message?: string, details?: unknown);
}
```

## UnsupportedOperationError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:43`.

```ts
export declare class UnsupportedOperationError extends SupersoError  {
  constructor(message: string);
}
```

## UserTokenRequiredError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:142`.

```ts
export declare class UserTokenRequiredError extends AuthenticationError  {
  constructor(message?: string, details?: unknown);
}
```

## ValidationError

Root runtime export.

Evidence: `dist/src/errors/SupersoError.d.ts:47`.

```ts
export declare class ValidationError extends SupersoError  {
  constructor(message: string, details?: unknown, status?: 400 | 422);
}
```
