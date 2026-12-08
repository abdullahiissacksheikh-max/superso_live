# auth: tokens

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## TokensModule

Root runtime export.

Evidence: `dist/src/auth/tokens.d.ts:11`.

```ts
export declare class TokensModule implements ITokensModule  {
  constructor(client: HttpClient);
  setAccessToken(token: string): void;
  getAccessToken(): string | undefined;
  clearAccessToken(): void;
  setRefreshToken(token: string): void;
  getRefreshToken(): string | undefined;
  clearRefreshToken(): void;
}
```
