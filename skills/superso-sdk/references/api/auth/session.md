# auth: session

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SessionModule

Root runtime export.

Evidence: `dist/src/auth/session.d.ts:11`.

```ts
export declare class SessionModule implements ISessionModule  {
  constructor(client: HttpClient);
  register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
  login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
  logout(refreshToken?: string): Promise<ApiResponse<null>>;
  refresh(refreshToken?: string): Promise<ApiResponse<AuthTokens>>;
  me(): Promise<ApiResponse<AuthUser>>;
  deleteAccount(): Promise<ApiResponse<null>>;
}
```
