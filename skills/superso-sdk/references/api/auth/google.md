# auth: google

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## GoogleModule

Root runtime export.

Evidence: `dist/src/auth/google.d.ts:12`.

```ts
export declare class GoogleModule implements IOAuthModule  {
  constructor(client: HttpClient);
  start(body: OAuthStartRequest): Promise<ApiResponse<OAuthStartResponse>>;
  complete(body: OAuthCompleteRequest): Promise<ApiResponse<LoginResponse>>;
  signIn(): string;
}
```
