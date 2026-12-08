# auth: email

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## EmailModule

Root runtime export.

Evidence: `dist/src/auth/email.d.ts:11`.

```ts
export declare class EmailModule implements IEmailModule  {
  constructor(client: HttpClient);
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
