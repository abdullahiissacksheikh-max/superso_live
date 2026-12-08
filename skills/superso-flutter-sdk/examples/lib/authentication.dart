import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// App-owned storage supplies the credentials, and widgets get an initial
/// snapshot from auth.currentState before listening to the broadcast stream.
Future<AuthUser> restoreAndReadUser(Superso sdk, AuthTokens saved) async {
  sdk.auth.restoreSession(
    accessToken: saved.accessToken,
    refreshToken: saved.refreshToken,
  );
  final response = await sdk.auth.me();
  _check(response);
  return response.data;
}

void _check<T>(ApiResponse<T> response) {
  if (!response.success) throw StateError(response.message);
}

Future<ApiResponse<AuthSession>> register(
  Superso sdk,
  String email,
  String password, {
  String? name,
  RegisterOptions? options,
}) =>
    sdk.auth.register(
      email: email,
      password: password,
      name: name,
      options: options,
    );

Future<ApiResponse<AuthSession>> login(
  Superso sdk,
  String email,
  String password, {
  LoginOptions? options,
}) =>
    sdk.auth.login(email: email, password: password, options: options);

Future<ApiResponse<AuthUser>> readCurrentUser(Superso sdk) => sdk.auth.me();

Future<AuthTokens> refreshSession(Superso sdk) async {
  final response = await sdk.auth.refresh();
  _check(response);
  return response.data;
}

Future<ApiResponse<void>> logout(Superso sdk) => sdk.auth.logout();

Future<ApiResponse<void>> deleteOwnAccount(Superso sdk) =>
    sdk.auth.deleteAccount();

Future<ApiResponse<AuthProfile>> updateProfile(
  Superso sdk,
  UpdateProfileRequest changes,
) =>
    sdk.auth.profile.update(changes);

Future<ApiResponse<AuthSession>> registerEmail(
  Superso sdk,
  String email,
  String password,
) =>
    sdk.auth.email.register(email: email, password: password);

Future<ApiResponse<AuthSession>> loginEmail(
  Superso sdk,
  String email,
  String password,
) =>
    sdk.auth.email.login(email: email, password: password);

Future<ApiResponse<void>> sendVerification(Superso sdk, String email) =>
    sdk.auth.email.sendVerification(email);

Future<ApiResponse<void>> verifyEmail(
  Superso sdk,
  String email,
  String code,
) =>
    sdk.auth.email.verify(email: email, code: code);

Future<ApiResponse<void>> sendEmailOtp(Superso sdk, String email) =>
    sdk.auth.email.sendOtp(email: email, purpose: OtpPurpose.verifyEmail);

Future<ApiResponse<void>> verifyEmailOtp(
  Superso sdk,
  String email,
  String code,
) =>
    sdk.auth.email.verifyOtp(
      email: email,
      code: code,
      purpose: OtpPurpose.verifyEmail,
    );

Future<ApiResponse<void>> startEmailChange(
  Superso sdk,
  String newEmail,
  String password,
) =>
    sdk.auth.email.change(newEmail: newEmail, password: password);

Future<ApiResponse<void>> finishEmailChange(
  Superso sdk,
  String newEmail,
  String code,
) =>
    sdk.auth.email.confirmChange(newEmail: newEmail, code: code);

Future<ApiResponse<void>> forgotPassword(Superso sdk, String email,
        {ForgotPasswordOptions? options}) =>
    sdk.auth.password.forgot(email, options: options);

Future<ApiResponse<void>> resetPassword(
  Superso sdk,
  String email,
  String code,
  String newPassword,
) =>
    sdk.auth.password.reset(email: email, code: code, newPassword: newPassword);

Future<ApiResponse<void>> sendPhoneOtp(Superso sdk, String phone,
        {required bool forLogin}) =>
    sdk.auth.phone.sendOtp(
      phone: phone,
      purpose: forLogin ? OtpPurpose.phoneLogin : OtpPurpose.verifyPhone,
    );

Future<ApiResponse<void>> verifyPhoneOtp(
  Superso sdk,
  String phone,
  String code,
) =>
    sdk.auth.phone.verifyOtp(
      phone: phone,
      code: code,
      purpose: OtpPurpose.verifyPhone,
    );

/// Call after the user supplies the delivered OTP. Read auth.me() after
/// checking this response if the UI listens to the top-level auth stream.
Future<ApiResponse<AuthSession>> loginPhone(
        Superso sdk, String phone, String code,
        {PhoneLoginOptions? options}) =>
    sdk.auth.phone.login(phone: phone, code: code, options: options);

Future<ApiResponse<void>> startPhoneChange(Superso sdk, String newPhone,
        {String? password}) =>
    sdk.auth.phone.change(newPhone: newPhone, password: password);

Future<ApiResponse<void>> finishPhoneChange(
  Superso sdk,
  String newPhone,
  String code,
) =>
    sdk.auth.phone.confirmChange(newPhone: newPhone, code: code);

/// User administration (0.6.0): `admin` is the client of a signed-in app admin
/// whom the project's users.* policies allow (users.read/create/update/
/// disable/delete, set in the dashboard under Authentication -> Settings ->
/// User management access), or a client with a trusted server key on your
/// server.
/// Legacy users:admin keys keep working. Never a public key in a client app.
/// A denial is [PolicyDeniedError].
Future<AuthUser> createUserAsAdmin(Superso admin, String email,
    {String? fullName}) async {
  try {
    // Without a password the new user signs in through OTP or a reset.
    final response = await admin.auth.users
        .create(CreateUserRequest(email: email, fullName: fullName));
    return response.data;
  } on PolicyDeniedError catch (error) {
    throw StateError(
        'Not allowed by the ${error.policy ?? 'users.create'} policy');
  }
}

/// The signed-in user's own devices (0.6.0): trust the current one.
Future<AuthDevice?> trustCurrentDevice(Superso sdk) async {
  final devices = (await sdk.auth.devices.list()).data;
  AuthDevice? current;
  for (final device in devices) {
    if (device.isCurrent) current = device;
  }
  if (current != null && !current.trusted) {
    await sdk.auth.devices.trust(current.id);
  }
  return current;
}

Future<ApiResponse<void>> forgetDeviceTrust(Superso sdk, String id) =>
    sdk.auth.devices.untrust(id);

Future<ApiResponse<UserListResult>> listUsers(Superso admin, String search) =>
    admin.auth.users.list(ListUsersQuery(page: 1, limit: 20, search: search));

Future<ApiResponse<AuthUser>> getUser(Superso admin, String id) =>
    admin.auth.users.get(id);

Future<ApiResponse<AuthUser>> updateUser(
  Superso admin,
  String id,
  UpdateProfileRequest changes,
) =>
    admin.auth.users.update(id, changes);

Future<ApiResponse<void>> deleteUser(Superso admin, String id) =>
    admin.auth.users.delete(id);

Future<ApiResponse<DisabledUserResult>> disableUser(Superso admin, String id) =>
    admin.auth.users.disable(id);

Future<ApiResponse<DisabledUserResult>> enableUser(Superso admin, String id) =>
    admin.auth.users.enable(id);
