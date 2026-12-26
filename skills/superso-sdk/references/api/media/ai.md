# media: ai

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MediaAIModule

Root runtime export.

Evidence: `dist/src/media/ai.d.ts:14`.

```ts
export declare class MediaAIModule  {
  constructor(client: HttpClient, tokens?: ParticipantTokenStore | undefined);
  request(sessionId: string, body: RequestAIJobBody): Promise<AIJobResponse>;
  list(sessionId: string, state?: AIJobState): Promise<AIJobResponse[]>;
  get(sessionId: string, jobId: string): Promise<AIJobResponse>;
  process(sessionId: string, jobId: string, transcript: string): Promise<AIJobResponse>;
  cancel(sessionId: string, jobId: string): Promise<void>;
}
```

## RequestAIJobBody

Root type-only export.

Evidence: `dist/src/media/ai.d.ts:4`.

```ts
export interface RequestAIJobBody  {
  purpose: AIPurpose;
  provider?: string;
}
```
