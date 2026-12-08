# storage: realtime

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## StorageEventHandler

Root type-only export.

Evidence: `dist/src/storage/realtime.d.ts:9`.

```ts
export type StorageEventHandler = (message: StorageRealtimeMessage) => void;
```

## StorageFileEventHandler

Root type-only export.

Evidence: `dist/src/storage/realtime.d.ts:8`.

```ts
export type StorageFileEventHandler = (file: StorageFile) => void;
```

## StorageRealtimeClient

Root runtime export.

Evidence: `dist/src/storage/realtime.d.ts:28`.

```ts
export declare class StorageRealtimeClient  {
  constructor(client: HttpClient);
  onUploaded(handler: StorageFileEventHandler): Unsubscribe;
  onDeleted(handler: StorageFileEventHandler): Unsubscribe;
  subscribe(handler: StorageEventHandler): Unsubscribe;
  disconnect(): void;
}
```

## StorageRealtimeMessage

Root type-only export.

Evidence: `dist/src/storage/realtime.d.ts:4`.

```ts
export interface StorageRealtimeMessage  {
  event: StorageRealtimeEvent;
  data: StorageFile;
}
```

## Unsubscribe

Root type-only export.

Evidence: `dist/src/storage/realtime.d.ts:11`.

```ts
export type Unsubscribe = () => void;
```
