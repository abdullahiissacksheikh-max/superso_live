# media: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## extractMediaCode

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:84`.

```ts
export declare function extractMediaCode(details: unknown): string | undefined;
```

## HostAuthorizationError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:74`.

```ts
export declare class HostAuthorizationError extends ModerationError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## isMediaError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:92`.

```ts
export declare function isMediaError(err: unknown, code?: MediaErrorCode | MediaDisconnectCode): err is MediaError;
```

## MEDIA_DISCONNECT_CODES

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:25`.

```ts
const MEDIA_DISCONNECT_CODES: readonly ["MEDIA_KICKED", "MEDIA_BANNED", "MEDIA_SESSION_ENDED", "MEDIA_BREAKOUT_MOVED", "MEDIA_BREAKOUT_CLOSED", "MEDIA_PUBLISH_REVOKED", "MEDIA_LEFT", "MEDIA_SUPERSEDED", "MEDIA_CONNECTION_TIMEOUT"]
```

## MEDIA_ERROR_CODES

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:18`.

```ts
const MEDIA_ERROR_CODES: readonly ["MEDIA_INVALID_REQUEST", "MEDIA_VALIDATION_FAILED", "MEDIA_UNAUTHORIZED", "MEDIA_FORBIDDEN", "MEDIA_PROJECT_ACCESS_DENIED", "MEDIA_NOT_HOST", "MEDIA_INSUFFICIENT_RANK", "MEDIA_PARTICIPANT_MISMATCH", "MEDIA_DISABLED", "MEDIA_MODERATION_DISABLED", "MEDIA_GUESTS_NOT_ALLOWED", "MEDIA_ROOM_LOCKED", "MEDIA_KICKED", "MEDIA_BANNED", "MEDIA_PUBLISH_NOT_ALLOWED", "MEDIA_WAITING_ROOM_REQUIRED", "MEDIA_NOT_ADMITTED", "MEDIA_INVALID_PASSWORD", "MEDIA_IN_BREAKOUT", "MEDIA_SESSION_NOT_FOUND", "MEDIA_PARTICIPANT_NOT_FOUND", "MEDIA_BREAKOUT_NOT_FOUND", "MEDIA_WAITING_ENTRY_NOT_FOUND", "MEDIA_SPEAKER_ENTRY_NOT_FOUND", "MEDIA_REQUEST_NOT_FOUND", "MEDIA_NOT_FOUND", "MEDIA_SESSION_ENDED", "MEDIA_INVALID_STATE", "MEDIA_CONFLICT", "MEDIA_SESSION_FULL", "MEDIA_SESSION_LIMIT_REACHED", "MEDIA_BUDGET_EXHAUSTED", "MEDIA_INTERNAL"]
```

## MediaDisconnectCode

Root type-only export.

Evidence: `dist/src/media/errors.d.ts:26`.

```ts
export type MediaDisconnectCode = (typeof MEDIA_DISCONNECT_CODES)[number];
```

## MediaError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:28`.

```ts
export declare class MediaError extends SupersoError  {
  readonly original?: SupersoError;
  constructor(options: SupersoErrorOptions & {
        original?: SupersoError;
    });
}
```

## mediaErrorCode

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:90`.

```ts
export declare function mediaErrorCode(err: unknown): string | undefined;
```

## MediaErrorCode

Root type-only export.

Evidence: `dist/src/media/errors.d.ts:19`.

```ts
export type MediaErrorCode = (typeof MEDIA_ERROR_CODES)[number];
```

## MediaErrorContext

Root type-only export.

Evidence: `dist/src/media/errors.d.ts:82`.

```ts
export type MediaErrorContext = 'default' | 'voice' | 'telemetry';
```

## MediaResourceNotFoundError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:78`.

```ts
export declare class MediaResourceNotFoundError extends MediaError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## ModerationError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:65`.

```ts
export declare class ModerationError extends MediaError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## ParticipantError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:49`.

```ts
export declare class ParticipantError extends MediaError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## SessionAccessError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:45`.

```ts
export declare class SessionAccessError extends SessionError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## SessionError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:36`.

```ts
export declare class SessionError extends MediaError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## TelemetryError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:61`.

```ts
export declare class TelemetryError extends MediaError  {
  constructor(message: string, status?: number, details?: unknown, code?: string, original?: SupersoError);
}
```

## toMediaError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:86`.

```ts
export declare function toMediaError(err: unknown, context?: MediaErrorContext): unknown;
```

## VoiceRoomError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:53`.

```ts
export declare class VoiceRoomError extends MediaError  {
  constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
}
```

## WebSocketError

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:57`.

```ts
export declare class WebSocketError extends MediaError  {
  constructor(message: string, code?: string, details?: unknown);
}
```

## withMediaErrors

Root runtime export.

Evidence: `dist/src/media/errors.d.ts:88`.

```ts
export declare function withMediaErrors<T>(fn: () => Promise<T>, context?: MediaErrorContext): Promise<T>;
```
