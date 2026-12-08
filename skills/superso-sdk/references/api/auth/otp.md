# auth: otp

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## KnownOtpPurpose

Root type-only export.

Evidence: `dist/src/auth/otp.d.ts:15`.

```ts
export type KnownOtpPurpose = (typeof OtpPurpose)[keyof typeof OtpPurpose];
```

## OtpPurpose

Root runtime export.

Evidence: `dist/src/auth/otp.d.ts:10`.

```ts
const OtpPurpose: {
    readonly PhoneLogin: "phone_login";
    readonly VerifyPhone: "verify_phone";
    readonly VerifyEmail: "verify_email";
}
```

## OtpResult

Root type-only export.

Evidence: `dist/src/auth/otp.d.ts:17`.

```ts
export type OtpResult = null;
```
