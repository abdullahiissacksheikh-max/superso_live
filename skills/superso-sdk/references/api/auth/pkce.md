# auth: pkce

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## createPkcePair

Root runtime export.

Evidence: `dist/src/auth/pkce.d.ts:14`.

```ts
export declare function createPkcePair(): Promise<PkcePair>;
```

## PkcePair

Root type-only export.

Evidence: `dist/src/auth/pkce.d.ts:2`.

```ts
export interface PkcePair  {
  code_verifier: string;
  code_challenge: string;
}
```
