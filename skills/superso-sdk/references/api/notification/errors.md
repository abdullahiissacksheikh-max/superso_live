# notification: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DeliveryError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:25`.

```ts
export declare class DeliveryError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## EventError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:58`.

```ts
export declare class EventError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## InboxError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:29`.

```ts
export declare class InboxError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## NotificationError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:17`.

```ts
export declare class NotificationError extends SupersoError  {
  constructor(message: string, status?: number, code?: string, details?: unknown);
}
```

## ProviderError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:21`.

```ts
export declare class ProviderError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## ScheduleError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:49`.

```ts
export declare class ScheduleError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## TemplateError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:33`.

```ts
export declare class TemplateError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## TriggerError

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:45`.

```ts
export declare class TriggerError extends NotificationError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## withNotificationErrors

Root runtime export.

Evidence: `dist/src/notification/errors.d.ts:71`.

```ts
export declare function withNotificationErrors<T>(operation: () => Promise<T>, ErrorClass: NotificationErrorConstructor): Promise<T>;
```
