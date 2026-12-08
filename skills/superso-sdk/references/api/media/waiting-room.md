# media: waiting-room

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## WaitingRoomModule

Root runtime export.

Evidence: `dist/src/media/waiting-room.d.ts:19`.

```ts
export declare class WaitingRoomModule implements IWaitingRoomModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  queue(sessionId: string): Promise<WaitingRoomQueue>;
  status(sessionId: string, entryId: string, options?: ParticipantCallOptions): Promise<WaitingRoomEntry>;
  admitAll(sessionId: string): Promise<AdmitAllResult>;
  admit(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
  reject(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
  ban(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
}
```
