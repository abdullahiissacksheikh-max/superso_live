# media: moderation

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MEDIA_MODERATION_ACTIONS

Root runtime export.

Evidence: `dist/src/media/moderation.d.ts:6`.

```ts
const MEDIA_MODERATION_ACTIONS: readonly ["approve-camera", "reject-camera", "revoke-camera", "approve-microphone", "reject-microphone", "revoke-microphone", "approve-screen", "reject-screen", "revoke-screen", "mute", "unmute", "force-mute", "clear-force-mute", "hide-video", "show-video", "pin", "unpin", "spotlight", "unspotlight", "approve-stage", "reject-stage", "invite-to-stage", "remove-from-stage", "promote", "demote", "assign-role", "kick", "ban"]
```

## MediaModerationAction

Root type-only export.

Evidence: `dist/src/media/moderation.d.ts:7`.

```ts
export type MediaModerationAction = (typeof MEDIA_MODERATION_ACTIONS)[number];
```

## ModerationModule

Root runtime export.

Evidence: `dist/src/media/moderation.d.ts:23`.

```ts
export declare class ModerationModule implements IModerationModule  {
  constructor(client: HttpClient);
  approveCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  revokeCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  approveMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  revokeMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  approveScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  revokeScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  mute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  unmute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  forceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  clearForceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  hideVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  showVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  pin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  unpin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  spotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  unspotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  approveStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  inviteToStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  removeFromStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  promote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  demote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  assignRole(sessionId: string, participantId: string, request: AssignRoleRequest): Promise<MediaParticipant>;
  kick(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  ban(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
}
```
