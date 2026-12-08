# media: signaling

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## candidateOf

Root runtime export.

Evidence: `dist/src/media/signaling.d.ts:88`.

```ts
export declare function candidateOf(frame: SignalingIceFrame): IceCandidatePayload | undefined;
```

## ClientSignalingMessage

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:14`.

```ts
export type ClientSignalingMessage = {
    type: 'offer';
    data: SessionDescriptionPayload;
} | {
    type: 'answer';
    data: SessionDescriptionPayload;
} | {
    type: 'ice_candidate';
    data: IceCandidatePayload;
} | {
    type: 'ping';
} | {
    type: 'track_info';
    track_id: string;
    source: TrackLabelSource;
};
```

## decodeSignalingMessage

Root runtime export.

Evidence: `dist/src/media/signaling.d.ts:84`.

```ts
export declare function decodeSignalingMessage(raw: string): ServerSignalingMessage;
```

## encodeSignalingMessage

Root runtime export.

Evidence: `dist/src/media/signaling.d.ts:83`.

```ts
export declare function encodeSignalingMessage(message: ClientSignalingMessage): string;
```

## sdpOf

Root runtime export.

Evidence: `dist/src/media/signaling.d.ts:86`.

```ts
export declare function sdpOf(frame: SignalingSdpFrame): SessionDescriptionPayload;
```

## ServerSignalingMessage

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:80`.

```ts
export type ServerSignalingMessage = SignalingReadyFrame | SignalingSdpFrame | SignalingIceFrame | SignalingErrorFrame | SignalingDisconnectFrame | {
    type: 'pong';
};
```

## SignalingDisconnectFrame

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:74`.

```ts
export interface SignalingDisconnectFrame  {
  type: 'disconnect';
  code: string;
  reason: string;
}
```

## SignalingErrorFrame

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:64`.

```ts
export interface SignalingErrorFrame  {
  type: 'error';
  code: string;
  error: string;
}
```

## SignalingIceFrame

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:54`.

```ts
export interface SignalingIceFrame  {
  type: 'ice_candidate';
  candidate?: IceCandidatePayload;
  data?: {
        candidate?: string;
        sdpMid?: string | null;
        sdpMLineIndex?: number | null;
    };
}
```

## SignalingReadyFrame

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:31`.

```ts
export interface SignalingReadyFrame  {
  type: 'ready';
  role: SignalingRole;
  ice_servers?: IceServerConfig[];
  session_id: string;
  participant_id: string;
  participant_token: string;
  breakout_room_id?: string;
  media_constraints?: MediaConstraints;
  timestamp?: number;
}
```

## SignalingSdpFrame

Root type-only export.

Evidence: `dist/src/media/signaling.d.ts:44`.

```ts
export interface SignalingSdpFrame  {
  type: 'offer' | 'answer';
  sdp?: string;
  sdp_type?: string;
  data?: {
        type?: string;
        sdp?: string;
    };
}
```
