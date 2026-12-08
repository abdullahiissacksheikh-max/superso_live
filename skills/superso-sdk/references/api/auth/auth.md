# auth: auth

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AuthModule

Root runtime export.

Evidence: `dist/src/auth/auth.d.ts:34`.

```ts
export declare class AuthModule implements SdkModule  {
  readonly client: HttpClient;
  readonly profile: ProfileModule;
  readonly password: PasswordModule;
  readonly email: EmailModule;
  readonly phone: PhoneModule;
  readonly google: GoogleModule;
  readonly facebook: FacebookModule;
  readonly users: UserModule;
  readonly devices: AuthDevicesModule;
  readonly tokens: TokensModule;
  constructor(client: HttpClient);
  register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
  login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
  logout(refreshToken?: string): Promise<ApiResponse<null>>;
  refresh(refreshToken?: string): Promise<ApiResponse<AuthTokens>>;
  me(): Promise<ApiResponse<AuthUser>>;
  deleteAccount(): Promise<ApiResponse<null>>;
}
```
