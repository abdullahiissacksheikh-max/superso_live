# media: publishers

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PublishersModule

Root runtime export.

Evidence: `dist/src/media/publishers.d.ts:20`.

```ts
export declare class PublishersModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore, permissions: PermissionsModule);
  join(sessionId: string, options?: Omit<MediaConnectOptions, 'role'>): Promise<WebSocketModule>;
  leave(): void;
  requestScreen(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  stopScreenShare(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestCamera(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestMicrophone(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
}
```
