# auth: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IAuthDevicesModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:65`.

```ts
export interface IAuthDevicesModule  {
  list(): Promise<ApiResponse<AuthDevice[]>>;
  trust(deviceId: string): Promise<ApiResponse<null>>;
  untrust(deviceId: string): Promise<ApiResponse<null>>;
}
```

## IEmailModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:29`.

```ts
export interface IEmailModule  {
  register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
  login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
  sendVerification(email: string): Promise<ApiResponse<null>>;
  verify(email: string, code: string): Promise<ApiResponse<null>>;
  change(body: ChangeEmailRequest): Promise<ApiResponse<null>>;
  confirmChange(body: ConfirmEmailChangeRequest): Promise<ApiResponse<null>>;
  sendOTP(body: SendEmailOtpRequest): Promise<ApiResponse<null>>;
  verifyOTP(body: VerifyEmailOtpRequest): Promise<ApiResponse<null>>;
}
```

## IOAuthModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:48`.

```ts
export interface IOAuthModule  {
  start(body: OAuthStartRequest): Promise<ApiResponse<OAuthStartResponse>>;
  complete(body: OAuthCompleteRequest): Promise<ApiResponse<LoginResponse>>;
  signIn(): string;
}
```

## IPasswordModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:24`.

```ts
export interface IPasswordModule  {
  forgot(email: string, options?: ForgotPasswordOptions): Promise<ApiResponse<null>>;
  reset(body: ResetPasswordRequest): Promise<ApiResponse<null>>;
}
```

## IPhoneModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:40`.

```ts
export interface IPhoneModule  {
  sendOTP(body: SendPhoneOtpRequest): Promise<ApiResponse<null>>;
  verifyOTP(body: VerifyPhoneOtpRequest): Promise<ApiResponse<null>>;
  login(body: PhoneLoginRequest): Promise<ApiResponse<LoginResponse>>;
  change(body: ChangePhoneRequest): Promise<ApiResponse<null>>;
  confirmChange(body: ConfirmPhoneChangeRequest): Promise<ApiResponse<null>>;
}
```

## IProfileModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:20`.

```ts
export interface IProfileModule  {
  update(body: UpdateProfileRequest): Promise<ApiResponse<AuthProfile>>;
}
```

## ISessionModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:11`.

```ts
export interface ISessionModule  {
  register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
  login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
  logout(refreshToken?: string): Promise<ApiResponse<null>>;
  refresh(refreshToken?: string): Promise<ApiResponse<AuthTokens>>;
  me(): Promise<ApiResponse<AuthUser>>;
  deleteAccount(): Promise<ApiResponse<null>>;
}
```

## ITokensModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:72`.

```ts
export interface ITokensModule  {
  setAccessToken(token: string): void;
  getAccessToken(): string | undefined;
  clearAccessToken(): void;
  setRefreshToken(token: string): void;
  getRefreshToken(): string | undefined;
  clearRefreshToken(): void;
}
```

## IUserModule

Root type-only export.

Evidence: `dist/src/auth/interfaces.d.ts:55`.

```ts
export interface IUserModule  {
  list(query?: ListUsersQuery): Promise<ApiResponse<UserListResult>>;
  get(id: string): Promise<ApiResponse<AuthUser>>;
  update(id: string, body: UpdateProfileRequest): Promise<ApiResponse<AuthUser>>;
  delete(id: string): Promise<ApiResponse<null>>;
  disable(userId: string): Promise<ApiResponse<DisabledUserResult>>;
  enable(userId: string): Promise<ApiResponse<DisabledUserResult>>;
  create(body: CreateUserRequest): Promise<ApiResponse<AuthUser>>;
}
```
