# media: participants

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ParticipantsModule

Root runtime export.

Evidence: `dist/src/media/participants.d.ts:18`.

```ts
export declare class ParticipantsModule implements IParticipantsModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  list(params?: ListParticipantsParams): Promise<ListParticipantsResult>;
  get(participantId: string): Promise<MediaParticipantDetail>;
  leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>;
  updateMediaState(sessionId: string, participantId: string, request: MediaStateRequest, options?: ParticipantCallOptions): Promise<MediaParticipant>;
}
```
