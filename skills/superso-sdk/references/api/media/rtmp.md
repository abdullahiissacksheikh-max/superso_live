# media: rtmp

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CreateRtmpSourceBody

Root type-only export.

Evidence: `dist/src/media/rtmp.d.ts:4`.

```ts
export interface CreateRtmpSourceBody  {
  name: string;
}
```

## RtmpModule

Root runtime export.

Evidence: `dist/src/media/rtmp.d.ts:13`.

```ts
export declare class RtmpModule  {
  constructor(client: HttpClient, tokens?: ParticipantTokenStore | undefined);
  create(sessionId: string, body: CreateRtmpSourceBody): Promise<RtmpSourceResponse>;
  list(sessionId: string): Promise<RtmpSourceResponse[]>;
  regenerateKey(sessionId: string, sourceId: string): Promise<RtmpSourceResponse>;
  delete(sessionId: string, sourceId: string): Promise<void>;
}
```
