# auth: phone

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PhoneModule

Root runtime export.

Evidence: `dist/src/auth/phone.d.ts:10`.

```ts
export declare class PhoneModule implements IPhoneModule  {
  constructor(client: HttpClient);
  sendOTP(body: SendPhoneOtpRequest): Promise<ApiResponse<null>>;
  verifyOTP(body: VerifyPhoneOtpRequest): Promise<ApiResponse<null>>;
  login(body: PhoneLoginRequest): Promise<ApiResponse<LoginResponse>>;
  change(body: ChangePhoneRequest): Promise<ApiResponse<null>>;
  confirmChange(body: ConfirmPhoneChangeRequest): Promise<ApiResponse<null>>;
}
```
