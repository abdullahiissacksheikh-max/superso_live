# realtime: websocket

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## createWebSocket

Root runtime export.

Evidence: `dist/src/realtime/websocket.d.ts:34`.

```ts
export declare function createWebSocket(url: string): WebSocketLike;
```

## WEBSOCKET_READY_STATE

Root runtime export.

Evidence: `dist/src/realtime/websocket.d.ts:27`.

```ts
const WEBSOCKET_READY_STATE: {
    readonly CONNECTING: 0;
    readonly OPEN: 1;
    readonly CLOSING: 2;
    readonly CLOSED: 3;
}
```

## WebSocketLike

Root type-only export.

Evidence: `dist/src/realtime/websocket.d.ts:12`.

```ts
export interface WebSocketLike  {
  readyState: number;
  onopen: ((event: unknown) => void) | null;
  onmessage: ((event: {
        data: unknown;
    }) => void) | null;
  onclose: ((event: {
        code?: number;
        reason?: string;
    }) => void) | null;
  onerror: ((event: unknown) => void) | null;
  send(data: string): void;
  close(code?: number, reason?: string): void;
}
```
