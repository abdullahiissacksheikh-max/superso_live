# auth: password

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PasswordModule

Root runtime export.

Evidence: `dist/src/auth/password.d.ts:10`.

```ts
export declare class PasswordModule implements IPasswordModule  {
  constructor(client: HttpClient);
  forgot(email: string, options?: ForgotPasswordOptions): Promise<ApiResponse<null>>;
  reset(body: ResetPasswordRequest): Promise<ApiResponse<null>>;
}
```
