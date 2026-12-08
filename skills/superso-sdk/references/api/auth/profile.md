# auth: profile

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ProfileModule

Root runtime export.

Evidence: `dist/src/auth/profile.d.ts:10`.

```ts
export declare class ProfileModule implements IProfileModule  {
  constructor(client: HttpClient);
  update(body: UpdateProfileRequest): Promise<ApiResponse<AuthProfile>>;
}
```
