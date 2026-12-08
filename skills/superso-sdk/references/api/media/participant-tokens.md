# media: participant-tokens

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ParticipantTokenStore

Root runtime export.

Evidence: `dist/src/media/participant-tokens.d.ts:25`.

```ts
export declare class ParticipantTokenStore  {
  constructor(now?: () => number);
  set(entry: StoredParticipantToken): void;
  get(sessionId: string): StoredParticipantToken | undefined;
  validToken(sessionId: string): string | undefined;
  tokenFor(sessionId: string, participantId: string): string | undefined;
  tokenForParticipant(participantId: string): string | undefined;
  setBreakoutRoom(sessionId: string, breakoutRoomId: string | undefined): void;
  clear(sessionId: string): void;
  clearAll(): void;
  headers(token: string | undefined): Record<string, string> | undefined;
}
```

## StoredParticipantToken

Root type-only export.

Evidence: `dist/src/media/participant-tokens.d.ts:16`.

```ts
export interface StoredParticipantToken  {
  sessionId: string;
  participantId: string;
  token: string;
  expiresAt?: string;
  breakoutRoomId?: string;
}
```
