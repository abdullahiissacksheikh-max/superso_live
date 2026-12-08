# auth: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AuthDevice

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:199`.

```ts
export interface AuthDevice  {
  id: string;
  user_id: string;
  project_id: string;
  device_name: string;
  device_type: 'desktop' | 'mobile' | 'tablet' | 'unknown' | string;
  browser: string;
  browser_version: string | null;
  os: string;
  os_version: string | null;
  user_agent: string;
  platform: string | null;
  app_version: string | null;
  sdk_version: string | null;
  last_ip: string | null;
  country: string | null;
  city: string | null;
  timezone: string | null;
  region: string | null;
  asn: string | null;
  isp: string | null;
  is_emulator: boolean;
  trusted: boolean;
  trusted_at: string | null;
  fingerprint: string | null;
  login_count: number;
  is_new_device: boolean;
  first_seen_at: string;
  last_seen_at: string;
  is_current: boolean;
}
```

## AuthProfile

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:43`.

```ts
export interface AuthProfile  {
  id: string;
  full_name?: string | null;
  username?: string | null;
  avatar_url?: string | null;
  country?: string | null;
  timezone?: string | null;
  metadata?: Record<string, unknown>;
  updated_at?: string;
}
```

## AuthSession

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:39`.

```ts
export interface AuthSession extends AuthTokens  {
  user: AuthUser;
}
```

## AuthTokens

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:32`.

```ts
export interface AuthTokens  {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
}
```

## AuthUser

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:8`.

```ts
export interface AuthUser  {
  id: string;
  public_id?: string;
  project_id?: string;
  email?: string | null;
  phone?: string | null;
  full_name?: string | null;
  username?: string | null;
  avatar_url?: string | null;
  country?: string | null;
  timezone?: string | null;
  role?: string;
  metadata?: Record<string, unknown>;
  provider: 'email' | 'phone' | 'google' | 'facebook' | string;
  verified?: boolean;
  phone_verified?: boolean;
  disabled?: boolean;
  last_login_at?: string | null;
  created_at?: string;
  updated_at?: string;
}
```

## ChangeEmailRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:132`.

```ts
export interface ChangeEmailRequest  {
  new_email: string;
  password?: string;
}
```

## ChangePhoneRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:169`.

```ts
export interface ChangePhoneRequest  {
  new_phone: string;
  password?: string;
}
```

## ConfirmEmailChangeRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:137`.

```ts
export interface ConfirmEmailChangeRequest  {
  new_email: string;
  code: string;
}
```

## ConfirmPhoneChangeRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:173`.

```ts
export interface ConfirmPhoneChangeRequest  {
  new_phone: string;
  code: string;
}
```

## CreateUserRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:183`.

```ts
export interface CreateUserRequest  {
  email?: string;
  phone?: string;
  fullName?: string;
  password?: string;
  metadata?: Record<string, unknown>;
}
```

## DisabledUserResult

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:54`.

```ts
export interface DisabledUserResult  {
  id: string;
  disabled: boolean;
}
```

## ForgotPasswordOptions

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:119`.

```ts
export interface ForgotPasswordOptions  {
  sendPasswordResetEmail?: boolean;
  sendPasswordResetSMS?: boolean;
}
```

## ForgotPasswordRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:123`.

```ts
export interface ForgotPasswordRequest  {
  email: string;
  options?: ForgotPasswordOptions;
}
```

## ListUsersQuery

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:191`.

```ts
export interface ListUsersQuery  {
  page?: number;
  limit?: number;
  search?: string;
  provider?: 'email' | 'phone' | 'google' | 'facebook' | string;
  status?: 'active' | 'disabled' | 'unverified' | string;
}
```

## LoginOptions

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:102`.

```ts
export interface LoginOptions  {
  sendLoginAlertEmail?: boolean;
  sendLoginAlertSMS?: boolean;
}
```

## LoginRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:106`.

```ts
export interface LoginRequest  {
  email: string;
  password: string;
  options?: LoginOptions;
}
```

## LoginResponse

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:67`.

```ts
export type LoginResponse = AuthSession;
```

## OAuthCompleteRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:80`.

```ts
export interface OAuthCompleteRequest  {
  code: string;
  code_verifier: string;
}
```

## OAuthStartRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:68`.

```ts
export interface OAuthStartRequest  {
  redirect_uri: string;
  code_challenge: string;
}
```

## OAuthStartResponse

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:74`.

```ts
export interface OAuthStartResponse  {
  authorization_url: string;
  expires_in: number;
}
```

## OtpResponse

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:89`.

```ts
export type OtpResponse = null;
```

## PhoneLoginOptions

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:159`.

```ts
export interface PhoneLoginOptions  {
  sendLoginAlertSMS?: boolean;
}
```

## PhoneLoginRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:162`.

```ts
export interface PhoneLoginRequest  {
  phone: string;
  code: string;
  options?: PhoneLoginOptions;
  metadata?: Record<string, unknown>;
}
```

## RefreshResponse

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:86`.

```ts
export type RefreshResponse = AuthTokens;
```

## RegisterOptions

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:90`.

```ts
export interface RegisterOptions  {
  sendWelcomeEmail?: boolean;
  sendVerificationEmail?: boolean;
  sendWelcomeSMS?: boolean;
}
```

## RegisterRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:95`.

```ts
export interface RegisterRequest  {
  email: string;
  password: string;
  name?: string;
  metadata?: Record<string, unknown>;
  options?: RegisterOptions;
}
```

## RegisterResponse

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:66`.

```ts
export type RegisterResponse = AuthSession;
```

## ResetPasswordRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:127`.

```ts
export interface ResetPasswordRequest  {
  email: string;
  code: string;
  new_password: string;
}
```

## SendEmailOtpRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:141`.

```ts
export interface SendEmailOtpRequest  {
  email: string;
  purpose?: KnownOtpPurpose | string;
}
```

## SendPhoneOtpRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:150`.

```ts
export interface SendPhoneOtpRequest  {
  phone: string;
  purpose?: KnownOtpPurpose | string;
}
```

## UpdateProfileRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:111`.

```ts
export interface UpdateProfileRequest  {
  full_name?: string;
  username?: string;
  avatar_url?: string;
  country?: string;
  timezone?: string;
  metadata?: Record<string, unknown>;
}
```

## UserListResult

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:59`.

```ts
export interface UserListResult  {
  users: AuthUser[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}
```

## VerifyEmailOtpRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:145`.

```ts
export interface VerifyEmailOtpRequest  {
  email: string;
  code: string;
  purpose?: KnownOtpPurpose | string;
}
```

## VerifyPhoneOtpRequest

Root type-only export.

Evidence: `dist/src/auth/types.d.ts:154`.

```ts
export interface VerifyPhoneOtpRequest  {
  phone: string;
  code: string;
  purpose?: KnownOtpPurpose | string;
}
```
