# user_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## UserModule

Class from `lib/src/auth/user_module.dart:31`.

```dart
class UserModule {
  const UserModule(this._client)
  Future<ApiResponse<UserListResult>> list([ListUsersQuery? query])
  Future<ApiResponse<AuthUser>> create(CreateUserRequest request)
  Future<ApiResponse<AuthUser>> get(String id)
  Future<ApiResponse<AuthUser>> update( String id, UpdateProfileRequest request, )
  Future<ApiResponse<void>> delete(String id)
  Future<ApiResponse<DisabledUserResult>> disable(String userId)
  Future<ApiResponse<DisabledUserResult>> enable(String userId)
}
```

- `UserModule` constructor at line 33
- `list` method at line 38
- `create` method at line 56
- `get` method at line 70
- `update` method at line 78
- `delete` method at line 90
- `disable` method at line 98
- `enable` method at line 107
