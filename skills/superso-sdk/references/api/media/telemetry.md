# media: telemetry

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## TelemetryModule

Root runtime export.

Evidence: `dist/src/media/telemetry.d.ts:15`.

```ts
export declare class TelemetryModule implements ITelemetryModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  push(participantId: string, payload: TelemetryPayload, options?: ParticipantCallOptions): Promise<MediaParticipant | null>;
  connectionQuality(participant: MediaParticipant): ConnectionQuality;
}
```
