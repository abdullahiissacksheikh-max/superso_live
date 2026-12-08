# realtime: protocol

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ConnectedFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:37`.

```ts
export interface ConnectedFrame  {
  type: 'connected';
  data: unknown;
  timestamp: number;
}
```

## CorrelatedFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:97`.

```ts
export type CorrelatedFrame = SubscribedFrame | UnsubscribedFrame | PublishedFrame | PresenceSetFrame | ErrorFrame;
```

## decodeMessage

Root runtime export.

Evidence: `dist/src/realtime/protocol.d.ts:106`.

```ts
export declare function decodeMessage(raw: string): OutboundMessage;
```

## encodeMessage

Root runtime export.

Evidence: `dist/src/realtime/protocol.d.ts:99`.

```ts
export declare function encodeMessage(message: InboundMessage): string;
```

## ErrorFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:88`.

```ts
export interface ErrorFrame  {
  type: 'error';
  code: string;
  message: string;
  id?: string;
  timestamp: number;
}
```

## EventFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:76`.

```ts
export interface EventFrame  {
  type: 'event';
  channel: string;
  event: string;
  data: unknown;
  timestamp: number;
}
```

## InboundMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:36`.

```ts
export type InboundMessage = PingMessage | SubscribeMessage | UnsubscribeMessage | PublishMessage | PresenceMessage;
```

## OutboundMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:95`.

```ts
export type OutboundMessage = ConnectedFrame | SubscribedFrame | UnsubscribedFrame | PublishedFrame | PresenceSetFrame | PresenceFrame | EventFrame | PongFrame | ErrorFrame;
```

## PingMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:8`.

```ts
export interface PingMessage  {
  type: 'ping';
  id?: string;
}
```

## PongFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:83`.

```ts
export interface PongFrame  {
  type: 'pong';
  id?: string;
  timestamp: number;
}
```

## PresenceFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:68`.

```ts
export interface PresenceFrame  {
  type: 'presence';
  event: string;
  channel: string;
  data: unknown;
  timestamp: number;
}
```

## PresenceMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:29`.

```ts
export interface PresenceMessage  {
  type: 'presence';
  channel: string;
  status: PresenceStatus;
  data?: unknown;
  id?: string;
}
```

## PresenceSetFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:61`.

```ts
export interface PresenceSetFrame  {
  type: 'presence_set';
  channel: string;
  id?: string;
  timestamp: number;
}
```

## PublishedFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:54`.

```ts
export interface PublishedFrame  {
  type: 'published';
  channel: string;
  event: string;
  id?: string;
  timestamp: number;
}
```

## PublishMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:22`.

```ts
export interface PublishMessage  {
  type: 'publish';
  channel: string;
  event: string;
  data?: unknown;
  id?: string;
}
```

## SubscribedFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:42`.

```ts
export interface SubscribedFrame  {
  type: 'subscribed';
  channel: string;
  id?: string;
  timestamp: number;
}
```

## SubscribeMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:12`.

```ts
export interface SubscribeMessage  {
  type: 'subscribe';
  channel: string;
  id?: string;
}
```

## UnsubscribedFrame

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:48`.

```ts
export interface UnsubscribedFrame  {
  type: 'unsubscribed';
  channel: string;
  id?: string;
  timestamp: number;
}
```

## UnsubscribeMessage

Root type-only export.

Evidence: `dist/src/realtime/protocol.d.ts:17`.

```ts
export interface UnsubscribeMessage  {
  type: 'unsubscribe';
  channel: string;
  id?: string;
}
```
