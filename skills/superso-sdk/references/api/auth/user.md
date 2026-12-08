# auth: user

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## UserModule

Root runtime export.

Evidence: `dist/src/auth/user.d.ts:23`.

```ts
export declare class UserModule implements IUserModule  {
  constructor(client: HttpClient);
  list(query?: ListUsersQuery): Promise<ApiResponse<UserListResult>>;
  get(id: string): Promise<ApiResponse<AuthUser>>;
  update(id: string, body: UpdateProfileRequest): Promise<ApiResponse<AuthUser>>;
  delete(id: string): Promise<ApiResponse<null>>;
  disable(userId: string): Promise<ApiResponse<DisabledUserResult>>;
  enable(userId: string): Promise<ApiResponse<DisabledUserResult>>;
  create(body: CreateUserRequest): Promise<ApiResponse<AuthUser>>;
}
```
