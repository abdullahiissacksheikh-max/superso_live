# media: client

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MEDIA_PARTICIPANT_TOKEN_HEADER

Root runtime export.

Evidence: `dist/src/media/client.d.ts:5`.

```ts
const MEDIA_PARTICIPANT_TOKEN_HEADER = "X-Media-Participant-Token"
```

## seg

Root runtime export.

Evidence: `dist/src/media/client.d.ts:9`.

```ts
export declare function seg(value: string): string;
```

## sessionParticipantPath

Root runtime export.

Evidence: `dist/src/media/client.d.ts:13`.

```ts
export declare function sessionParticipantPath(sessionId: string, participantId: string, suffix?: string): string;
```

## sessionPath

Root runtime export.

Evidence: `dist/src/media/client.d.ts:11`.

```ts
export declare function sessionPath(sessionId: string, suffix?: string): string;
```

## toMediaQuery

Root runtime export.

Evidence: `dist/src/media/client.d.ts:7`.

```ts
export declare function toMediaQuery<T extends object>(params?: T): Record<string, string | number | boolean | undefined> | undefined;
```

## voiceRoomPath

Root runtime export.

Evidence: `dist/src/media/client.d.ts:15`.

```ts
export declare function voiceRoomPath(roomId: string, suffix?: string): string;
```
