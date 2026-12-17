/// Admin-level user management.
///
/// Dart port of `supersosdk/src/auth/user.ts`.
library;

import '../client/superso_http_client.dart';
import '../errors/superso_error.dart';
import '../types/common.dart';
import '../utils/url.dart';
import 'auth_decoders.dart';
import 'auth_types.dart';

/// Implements §10 User APIs from `docs/auth.md` — admin-level endpoints for
/// managing users within a project.
///
/// Each call is admitted for one of (backend ARCH-08):
///
///  - a signed-in app admin whom the project's matching policy allows
///    (`users.read`, `users.create`, `users.update`, `users.disable`,
///    `users.delete`; all deny by default — e.g. a role kept in one of your
///    own write-protected collections). The SDK sends the user's access
///    token automatically. A denial is [PolicyDeniedError] (`policy` names
///    the policy). An admin cannot update, disable or delete their own
///    account here (409 `SELF_ACTION_NOT_ALLOWED`).
///  - a trusted server key, or a legacy key with the `users:admin` scope.
///    Keep such keys on your server; never ship them in a mobile or browser
///    app. A key-only caller without either gets [PermissionError]
///    (`INSUFFICIENT_PERMISSIONS`, `requiredPermission` `users:admin`).
///
/// Exposed at `superso.auth.users`.
class UserModule {
  /// Creates a user module bound to `client`.
  const UserModule(this._client);

  final SupersoHttpClient _client;

  /// `GET /users` — paginated, filterable list of users in the project.
  Future<ApiResponse<UserListResult>> list([ListUsersQuery? query]) {
    return _client.get<UserListResult>(
      '/users',
      options: query == null ? null : RequestOptions(query: query.toQuery()),
      decoder: decodeUserList,
    );
  }

  /// `POST /users` — creates an end user in the project (0.6.0).
  ///
  /// Only for a signed-in app admin allowed by the project's `users.create`
  /// policy, or from your server with a trusted server key (or a legacy
  /// `users:admin` key). An invalid email is 422 `INVALID_EMAIL`; an
  /// existing email or phone is [ConflictError]. The created user is not
  /// signed in and the caller's session is unchanged.
  ///
  /// Without a non-empty `email` or `phone` it completes with a
  /// [ValidationError] and sends no request.
  Future<ApiResponse<AuthUser>> create(CreateUserRequest request) {
    bool present(String? v) => v != null && v.trim().isNotEmpty;
    if (!present(request.email) && !present(request.phone)) {
      return Future<ApiResponse<AuthUser>>.error(const ValidationError(
          'Superso: auth.users.create() needs an email or a phone.'));
    }
    return _client.post<AuthUser>(
      '/users',
      body: request.toJson(),
      decoder: decodeAuthUser,
    );
  }

  /// `GET /users/:id`
  Future<ApiResponse<AuthUser>> get(String id) {
    return _client.get<AuthUser>(
      '/users/${encodeSegment(id)}',
      decoder: decodeAuthUser,
    );
  }

  /// `PATCH /users/:id`
  Future<ApiResponse<AuthUser>> update(
    String id,
    UpdateProfileRequest request,
  ) {
    return _client.patch<AuthUser>(
      '/users/${encodeSegment(id)}',
      body: request.toJson(),
      decoder: decodeAuthUser,
    );
  }

  /// `DELETE /users/:id` — soft-deletes the user and revokes all sessions.
  Future<ApiResponse<void>> delete(String id) {
    return _client.delete<void>(
      '/users/${encodeSegment(id)}',
      decoder: decodeVoid,
    );
  }

  /// `POST /users/disable` — prevents login without deleting the account.
  Future<ApiResponse<DisabledUserResult>> disable(String userId) {
    return _client.post<DisabledUserResult>(
      '/users/disable',
      body: <String, dynamic>{'user_id': userId},
      decoder: decodeDisabledUser,
    );
  }

  /// `POST /users/enable` — re-enables a previously disabled account.
  Future<ApiResponse<DisabledUserResult>> enable(String userId) {
    return _client.post<DisabledUserResult>(
      '/users/enable',
      body: <String, dynamic>{'user_id': userId},
      decoder: decodeDisabledUser,
    );
  }
}
