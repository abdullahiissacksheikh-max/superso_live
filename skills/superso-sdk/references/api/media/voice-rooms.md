# media: voice-rooms

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MEDIA_VOICE_HOST_ACTIONS

Root runtime export.

Evidence: `dist/src/media/voice-rooms.d.ts:10`.

```ts
const MEDIA_VOICE_HOST_ACTIONS: readonly ["promote", "demote", "mute", "unmute", "accept-hand", "reject-hand", "add-moderator", "remove-moderator"]
```

## MEDIA_VOICE_SELF_ACTIONS

Root runtime export.

Evidence: `dist/src/media/voice-rooms.d.ts:8`.

```ts
const MEDIA_VOICE_SELF_ACTIONS: readonly ["raise-hand", "lower-hand"]
```

## MediaVoiceAction

Root type-only export.

Evidence: `dist/src/media/voice-rooms.d.ts:11`.

```ts
export type MediaVoiceAction = (typeof MEDIA_VOICE_SELF_ACTIONS)[number] | (typeof MEDIA_VOICE_HOST_ACTIONS)[number];
```

## VoiceRoomsModule

Root runtime export.

Evidence: `dist/src/media/voice-rooms.d.ts:21`.

```ts
export declare class VoiceRoomsModule implements IVoiceRoomsModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  list(params?: ListVoiceRoomsParams): Promise<ListVoiceRoomsResult>;
  create(request: CreateVoiceRoomRequest): Promise<VoiceRoom>;
  get(roomId: string): Promise<VoiceRoom>;
  update(roomId: string, request: UpdateVoiceRoomRequest): Promise<VoiceRoom>;
  start(roomId: string): Promise<VoiceRoom>;
  end(roomId: string): Promise<VoiceRoom>;
  transferHost(roomId: string, participantId: string): Promise<MediaParticipant>;
  join(roomId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>;
  participants(roomId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>;
  raiseHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>;
  lowerHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>;
  promote(roomId: string, participantId: string): Promise<MediaParticipant>;
  demote(roomId: string, participantId: string): Promise<MediaParticipant>;
  mute(roomId: string, participantId: string): Promise<MediaParticipant>;
  unmute(roomId: string, participantId: string): Promise<MediaParticipant>;
  acceptHand(roomId: string, participantId: string): Promise<MediaParticipant>;
  rejectHand(roomId: string, participantId: string): Promise<MediaParticipant>;
  addModerator(roomId: string, participantId: string): Promise<MediaParticipant>;
  removeModerator(roomId: string, participantId: string): Promise<MediaParticipant>;
}
```
