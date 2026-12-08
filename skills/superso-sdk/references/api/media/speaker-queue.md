# media: speaker-queue

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SpeakerQueueModule

Root runtime export.

Evidence: `dist/src/media/speaker-queue.d.ts:13`.

```ts
export declare class SpeakerQueueModule implements ISpeakerQueueModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  list(sessionId: string): Promise<SpeakerQueueResult>;
  join(sessionId: string, participantId: string, request?: JoinSpeakerQueueOptions, options?: ParticipantCallOptions): Promise<SpeakerQueueEntry>;
  leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>;
  promote(sessionId: string, request?: PromoteSpeakerRequest): Promise<SpeakerQueueEntry>;
  endTurn(sessionId: string, entryId: string): Promise<void>;
  remove(sessionId: string, entryId: string): Promise<void>;
  setPriority(sessionId: string, entryId: string, priority: number): Promise<void>;
}
```
