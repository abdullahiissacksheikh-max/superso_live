# auth: facebook

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## FacebookModule

Root runtime export.

Evidence: `dist/src/auth/facebook.d.ts:12`.

```ts
export declare class FacebookModule implements IOAuthModule  {
  constructor(client: HttpClient);
  start(body: OAuthStartRequest): Promise<ApiResponse<OAuthStartResponse>>;
  complete(body: OAuthCompleteRequest): Promise<ApiResponse<LoginResponse>>;
  signIn(): string;
}
```
