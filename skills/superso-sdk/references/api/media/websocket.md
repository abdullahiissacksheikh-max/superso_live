# media: websocket

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## createMediaSocket

Root runtime export.

Evidence: `dist/src/media/websocket.d.ts:40`.

```ts
export declare function createMediaSocket(url: string): MediaSocketLike;
```

## MEDIA_SOCKET_READY_STATE

Root runtime export.

Evidence: `dist/src/media/websocket.d.ts:33`.

```ts
const MEDIA_SOCKET_READY_STATE: {
    readonly CONNECTING: 0;
    readonly OPEN: 1;
    readonly CLOSING: 2;
    readonly CLOSED: 3;
}
```

## MediaSocketLike

Root type-only export.

Evidence: `dist/src/media/websocket.d.ts:18`.

```ts
export interface MediaSocketLike  {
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

## WebSocketModule

Root runtime export.

Evidence: `dist/src/media/websocket.d.ts:49`.

```ts
export declare class WebSocketModule  {
  constructor(client: HttpClient, tokens?: ParticipantTokenStore, tuning?: MediaConnectionTuning);
  connect(sessionId: string, roleOrOptions: SignalingRole | MediaConnectOptions): Promise<void>;
  disconnect(): void;
  restartIce(): Promise<void>;
  isConnected(): boolean;
  info(): MediaConnectionInfo;
  mediaConstraints(): MediaConstraints | undefined;
  sendOffer(sdp: string): void;
  sendAnswer(sdp: string): void;
  sendIceCandidate(candidate: IceCandidatePayload): void;
  sendTrackInfo(trackId: string, source: TrackLabelSource): void;
  onOpen(handler: () => void): MediaUnsubscribe;
  onReady(handler: (payload: MediaConnectionEventMap['ready']) => void): MediaUnsubscribe;
  onClose(handler: (info: MediaConnectionEventMap['close']) => void): MediaUnsubscribe;
  onError(handler: (error: MediaConnectionEventMap['error']) => void): MediaUnsubscribe;
  onDisconnect(handler: (payload: MediaConnectionEventMap['disconnect']) => void): MediaUnsubscribe;
  onTerminated(handler: (payload: MediaConnectionEventMap['terminated']) => void): MediaUnsubscribe;
  onReconnecting(handler: (info: MediaConnectionEventMap['reconnecting']) => void): MediaUnsubscribe;
  onReconnected(handler: () => void): MediaUnsubscribe;
  onReconnectFailed(handler: (info: MediaConnectionEventMap['reconnect_failed']) => void): MediaUnsubscribe;
  onAuthMissing(handler: (info: MediaConnectionEventMap['auth_missing']) => void): MediaUnsubscribe;
  onOffer(handler: (payload: MediaConnectionEventMap['offer']) => void): MediaUnsubscribe;
  onAnswer(handler: (payload: MediaConnectionEventMap['answer']) => void): MediaUnsubscribe;
  onIceCandidate(handler: (payload: MediaConnectionEventMap['ice_candidate']) => void): MediaUnsubscribe;
}
```
