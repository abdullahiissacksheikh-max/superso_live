# media: e2ee

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AnnounceKeyBody

Root type-only export.

Evidence: `dist/src/media/e2ee.d.ts:4`.

```ts
export interface AnnounceKeyBody  {
  epoch: number;
  public_key: string;
  algorithm?: E2EEAlgorithm;
}
```

## E2EEModule

Root runtime export.

Evidence: `dist/src/media/e2ee.d.ts:19`.

```ts
export declare class E2EEModule  {
  constructor(client: HttpClient);
  announceKey(sessionId: string, body: AnnounceKeyBody): Promise<E2EEKeyResponse>;
  listKeys(sessionId: string): Promise<E2EEKeyResponse[]>;
  generateAndAnnounce(sessionId: string, epoch: number, algorithm?: E2EEAlgorithm): Promise<import('./e2ee-crypto.js').E2EEKeyPair>;
}
```

## verifyMediaMembership

Root runtime export.

Evidence: `dist/src/media/e2ee.d.ts:47`.

```ts
export declare function verifyMediaMembership(row: E2EEKeyResponse, trustedIssuer: Uint8Array, expected: {
    project: string;
    session: string;
    participant: string;
    epoch: number;
}): Promise<boolean>;
```
