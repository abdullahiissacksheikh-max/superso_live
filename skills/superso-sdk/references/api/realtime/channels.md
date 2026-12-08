# realtime: channels

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ChannelsModule

Root runtime export.

Evidence: `dist/src/realtime/channels.d.ts:12`.

```ts
export declare class ChannelsModule implements IChannelsModule  {
  constructor(connection: IRealtimeConnection);
  subscribe(channel: string): Promise<void>;
  unsubscribe(channel: string): Promise<void>;
  subscriptions(): string[];
  isSubscribed(channel: string): boolean;
  channelType(channel: string): RealtimeChannelType;
  reset(): void;
}
```

## createDatabaseChannels

Root runtime export.

Evidence: `dist/src/realtime/channels.d.ts:62`.

```ts
export declare function createDatabaseChannels(channels: ChannelsModule, emitter: IRealtimeEventEmitter): DatabaseChannels;
```

## DatabaseChannelHandle

Root type-only export.

Evidence: `dist/src/realtime/channels.d.ts:38`.

```ts
export interface DatabaseChannelHandle  {
  readonly channel: string;
  subscribe(): Promise<void>;
  unsubscribe(): Promise<void>;
  document: {
        created(handler: (payload: DatabaseEventPayload) => void): void;
        updated(handler: (payload: DatabaseEventPayload) => void): void;
        patched(handler: (payload: DatabaseEventPayload) => void): void;
        deleted(handler: (payload: DatabaseEventPayload) => void): void;
        restored(handler: (payload: DatabaseEventPayload) => void): void;
    };
  collection: {
        created(handler: (payload: DatabaseCollectionEventPayload) => void): void;
        deleted(handler: (payload: DatabaseCollectionEventPayload) => void): void;
    };
}
```

## DatabaseChannels

Root type-only export.

Evidence: `dist/src/realtime/channels.d.ts:55`.

```ts
export interface DatabaseChannels  {
  collection(name: string): DatabaseChannelHandle;
  document(collection: string, docId: string): DatabaseChannelHandle;
}
```
