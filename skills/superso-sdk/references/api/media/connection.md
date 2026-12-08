# media: connection

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MEDIA_SCREEN_STREAM_SUFFIX

Root runtime export.

Evidence: `dist/src/media/connection.d.ts:59`.

```ts
const MEDIA_SCREEN_STREAM_SUFFIX = "-screen"
```

## MEDIA_TERMINAL_DISCONNECT_CODES

Root runtime export.

Evidence: `dist/src/media/connection.d.ts:8`.

```ts
const MEDIA_TERMINAL_DISCONNECT_CODES: readonly ["MEDIA_KICKED", "MEDIA_BANNED", "MEDIA_SESSION_ENDED", "MEDIA_LEFT", "MEDIA_SUPERSEDED"]
```

## MediaConnection

Root runtime export.

Evidence: `dist/src/media/connection.d.ts:152`.

```ts
export declare class MediaConnection  {
  constructor(client: HttpClient, tokens?: ParticipantTokenStore, tuning?: MediaConnectionTuning);
  connectionState(): MediaConnectionState;
  info(): MediaConnectionInfo;
  isConnected(): boolean;
  mediaConstraints(): MediaConstraints | undefined;
  connect(sessionId: string, roleOrOptions: SignalingRole | MediaConnectOptions): Promise<void>;
  disconnect(): void;
  sendOffer(sdp: string): void;
  sendAnswer(sdp: string): void;
  sendIceCandidate(candidate: IceCandidatePayload): void;
  sendTrackInfo(trackId: string, source: TrackLabelSource): void;
  restartIce(): Promise<void>;
  on<K extends keyof MediaConnectionEventMap>(event: K, handler: (payload: MediaConnectionEventMap[K]) => void): MediaUnsubscribe;
  buildUrl(): string;
}
```

## MediaConnectionEventMap

Root type-only export.

Evidence: `dist/src/media/connection.d.ts:101`.

```ts
export interface MediaConnectionEventMap  {
  open: undefined;
  close: {
        code?: number;
        reason?: string;
        disconnectCode?: string;
    };
  error: WebSocketError;
  disconnect: {
        code: string;
        reason: string;
    };
  terminated: {
        code: string;
        reason?: string;
    };
  reconnecting: {
        attempt: number;
        delayMs: number;
        breakoutRoomId?: string;
    };
  reconnected: undefined;
  reconnect_failed: {
        attempts: number;
    };
  auth_missing: {
        sessionId: string;
        role: SignalingRole;
        reason: 'no_participant_proof';
    };
  ready: MediaReadyInfo;
  offer: SessionDescriptionPayload;
  answer: SessionDescriptionPayload;
  ice_candidate: IceCandidatePayload;
}
```

## MediaConnectionTuning

Root type-only export.

Evidence: `dist/src/media/connection.d.ts:31`.

```ts
export interface MediaConnectionTuning  {
  baseReconnectDelayMs?: number;
  maxReconnectDelayMs?: number;
  maxReconnectAttempts?: number;
}
```

## MediaConnectOptions

Root type-only export.

Evidence: `dist/src/media/connection.d.ts:10`.

```ts
export interface MediaConnectOptions  {
  role: SignalingRole;
  participantToken?: string;
  breakoutRoomId?: string;
  displayName?: string;
  platform?: string;
  sdkVersion?: string;
  appVersion?: string;
  networkType?: string;
  autoReconnect?: boolean;
}
```

## MediaReadyInfo

Root type-only export.

Evidence: `dist/src/media/connection.d.ts:91`.

```ts
export interface MediaReadyInfo  {
  role: SignalingRole;
  iceServers: IceServerConfig[];
  sessionId: string;
  participantId: string;
  participantToken: string;
  breakoutRoomId?: string;
  mediaConstraints?: MediaConstraints;
}
```

## mediaReconnectDecision

Root runtime export.

Evidence: `dist/src/media/connection.d.ts:57`.

```ts
export declare function mediaReconnectDecision(code: string | undefined, role: SignalingRole, reason?: string): MediaReconnectDecision;
```

## MediaReconnectDecision

Root type-only export.

Evidence: `dist/src/media/connection.d.ts:37`.

```ts
export type MediaReconnectDecision = {
    reconnect: false;
} | {
    reconnect: true;
    /** `true` → reconnect immediately (server-driven re-routing), `false` → exponential backoff. */
    immediate: boolean;
    /** `same` keeps the current room, `breakout` switches to `breakoutRoomId`, `main` drops the breakout room. */
    route: 'same' | 'breakout' | 'main';
    breakoutRoomId?: string;
};
```

## parseRemoteStreamId

Root runtime export.

Evidence: `dist/src/media/connection.d.ts:89`.

```ts
export declare function parseRemoteStreamId(streamId: string | undefined | null): RemoteStreamIdentity | null;
```

## RemoteStreamIdentity

Root type-only export.

Evidence: `dist/src/media/connection.d.ts:61`.

```ts
export interface RemoteStreamIdentity  {
  participantId: string;
  stream: 'main' | 'screen';
}
```
