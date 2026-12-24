# media: sip

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DialOutBody

Root type-only export.

Evidence: `dist/src/media/sip.d.ts:4`.

```ts
export interface DialOutBody  {
  phone_number: string;
  display_name?: string;
  provider?: string;
}
```

## SipModule

Root runtime export.

Evidence: `dist/src/media/sip.d.ts:17`.

```ts
export declare class SipModule  {
  constructor(client: HttpClient, tokens?: ParticipantTokenStore | undefined);
  dial(sessionId: string, body: DialOutBody): Promise<SipLegResponse>;
  listLegs(sessionId: string): Promise<SipLegResponse[]>;
  hangup(sessionId: string, legId: string): Promise<void>;
}
```
