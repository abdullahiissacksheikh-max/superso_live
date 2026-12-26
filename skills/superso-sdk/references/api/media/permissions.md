# media: permissions

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MEDIA_SELF_ACTIONS

Root runtime export.

Evidence: `dist/src/media/permissions.d.ts:7`.

```ts
const MEDIA_SELF_ACTIONS: readonly ["request-stage", "cancel-stage-request", "accept-stage-invite", "decline-stage-invite", "request-camera", "request-microphone", "request-screen", "cancel-request", "stop-screen-share", "accept-succession", "decline-succession", "accept-call", "decline-call"]
```

## MediaSelfAction

Root type-only export.

Evidence: `dist/src/media/permissions.d.ts:8`.

```ts
export type MediaSelfAction = (typeof MEDIA_SELF_ACTIONS)[number];
```

## PermissionsModule

Root runtime export.

Evidence: `dist/src/media/permissions.d.ts:22`.

```ts
export declare class PermissionsModule implements IPermissionsModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  requestStage(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  cancelStageRequest(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  acceptStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  declineStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestCamera(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestMicrophone(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestScreen(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  cancelRequest(sessionId: string, participantId: string, request: CancelPermissionRequestRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  stopScreenShare(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  acceptSuccession(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  declineSuccession(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  acceptCall(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  declineCall(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  listRequests(sessionId: string): Promise<ListPermissionRequestsResult>;
  audit(sessionId: string, params?: MediaPageParams): Promise<PermissionAuditResult>;
}
```
