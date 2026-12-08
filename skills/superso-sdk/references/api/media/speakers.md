# media: speakers

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SpeakersModule

Root runtime export.

Evidence: `dist/src/media/speakers.d.ts:10`.

```ts
export declare class SpeakersModule implements ISpeakersModule  {
  constructor(client: HttpClient);
  list(sessionId: string): Promise<ActiveSpeakersResult>;
}
```
