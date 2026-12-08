// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// GET /auth/devices
Future<ApiResponse<List<AuthDevice>>> deviceModuleList(DeviceModule receiver) =>
    receiver.list();

/// POST /auth/devices/:id/trust
Future<ApiResponse<void>> deviceModuleTrust(DeviceModule receiver, String id) =>
    receiver.trust(id);

/// DELETE /auth/devices/:id/trust
Future<ApiResponse<void>> deviceModuleUntrust(
        DeviceModule receiver, String id) =>
    receiver.untrust(id);

/// POST /auth/email/change
Future<ApiResponse<void>> emailModuleChange(
  EmailModule receiver, {
  required String newEmail,
  String? password,
}) =>
    receiver.change(newEmail: newEmail, password: password);

/// POST /auth/email/confirm-change
Future<ApiResponse<void>> emailModuleConfirmChange(
  EmailModule receiver, {
  required String newEmail,
  required String code,
}) =>
    receiver.confirmChange(newEmail: newEmail, code: code);

/// POST /auth/email/login
Future<ApiResponse<AuthSession>> emailModuleLogin(
  EmailModule receiver, {
  required String email,
  required String password,
  LoginOptions? options,
}) =>
    receiver.login(email: email, password: password, options: options);

/// POST /auth/email/register
Future<ApiResponse<AuthSession>> emailModuleRegister(
  EmailModule receiver, {
  required String email,
  required String password,
  String? name,
  Map<String, dynamic>? metadata,
  RegisterOptions? options,
}) =>
    receiver.register(
        email: email,
        password: password,
        name: name,
        metadata: metadata,
        options: options);

/// POST /auth/email/send-otp
Future<ApiResponse<void>> emailModuleSendOtp(
  EmailModule receiver, {
  required String email,
  String? purpose,
}) =>
    receiver.sendOtp(email: email, purpose: purpose);

/// POST /auth/email/send-verification
Future<ApiResponse<void>> emailModuleSendVerification(
        EmailModule receiver, String email) =>
    receiver.sendVerification(email);

/// POST /auth/email/verify
Future<ApiResponse<void>> emailModuleVerify(
  EmailModule receiver, {
  required String email,
  required String code,
}) =>
    receiver.verify(email: email, code: code);

/// POST /auth/email/verify-otp
Future<ApiResponse<void>> emailModuleVerifyOtp(
  EmailModule receiver, {
  required String email,
  required String code,
  String? purpose,
}) =>
    receiver.verifyOtp(email: email, code: code, purpose: purpose);

/// POST /auth/google/complete, POST /auth/facebook/complete
Future<ApiResponse<AuthSession>> oAuthModuleComplete(
  OAuthModule receiver, {
  required String code,
  required String codeVerifier,
}) =>
    receiver.complete(code: code, codeVerifier: codeVerifier);

/// POST /auth/google/start, POST /auth/facebook/start
Future<ApiResponse<OAuthStartResult>> oAuthModuleStart(
  OAuthModule receiver, {
  required String redirectUri,
  required String codeChallenge,
}) =>
    receiver.start(redirectUri: redirectUri, codeChallenge: codeChallenge);

/// POST /auth/email/forgot-password
Future<ApiResponse<void>> passwordModuleForgot(
  PasswordModule receiver,
  String email, {
  ForgotPasswordOptions? options,
}) =>
    receiver.forgot(email, options: options);

/// POST /auth/email/reset-password
Future<ApiResponse<void>> passwordModuleReset(
  PasswordModule receiver, {
  required String email,
  required String code,
  required String newPassword,
}) =>
    receiver.reset(email: email, code: code, newPassword: newPassword);

/// POST /auth/phone/change
Future<ApiResponse<void>> phoneModuleChange(
  PhoneModule receiver, {
  required String newPhone,
  String? password,
}) =>
    receiver.change(newPhone: newPhone, password: password);

/// POST /auth/phone/confirm-change
Future<ApiResponse<void>> phoneModuleConfirmChange(
  PhoneModule receiver, {
  required String newPhone,
  required String code,
}) =>
    receiver.confirmChange(newPhone: newPhone, code: code);

/// POST /auth/phone/login
Future<ApiResponse<AuthSession>> phoneModuleLogin(
  PhoneModule receiver, {
  required String phone,
  required String code,
  PhoneLoginOptions? options,
  Map<String, dynamic>? metadata,
}) =>
    receiver.login(
        phone: phone, code: code, options: options, metadata: metadata);

/// POST /auth/phone/send-otp
Future<ApiResponse<void>> phoneModuleSendOtp(
  PhoneModule receiver, {
  required String phone,
  String? purpose,
}) =>
    receiver.sendOtp(phone: phone, purpose: purpose);

/// POST /auth/phone/verify-otp
Future<ApiResponse<void>> phoneModuleVerifyOtp(
  PhoneModule receiver, {
  required String phone,
  required String code,
  String? purpose,
}) =>
    receiver.verifyOtp(phone: phone, code: code, purpose: purpose);

/// PATCH /auth/profile
Future<ApiResponse<AuthProfile>> profileModuleUpdate(
        ProfileModule receiver, UpdateProfileRequest request) =>
    receiver.update(request);

/// DELETE /auth/account
Future<ApiResponse<void>> sessionModuleDeleteAccount(SessionModule receiver) =>
    receiver.deleteAccount();

/// POST /auth/login
Future<ApiResponse<AuthSession>> sessionModuleLogin(
  SessionModule receiver, {
  required String email,
  required String password,
  LoginOptions? options,
  RequestOptions? requestOptions,
}) =>
    receiver.login(
        email: email,
        password: password,
        options: options,
        requestOptions: requestOptions);

/// POST /auth/logout
Future<ApiResponse<void>> sessionModuleLogout(SessionModule receiver,
        [String? refreshToken]) =>
    receiver.logout(refreshToken);

/// GET /auth/me
Future<ApiResponse<AuthUser>> sessionModuleMe(SessionModule receiver,
        {RequestOptions? requestOptions}) =>
    receiver.me(requestOptions: requestOptions);

/// POST /auth/refresh
Future<ApiResponse<AuthTokens>> sessionModuleRefresh(SessionModule receiver,
        [String? refreshToken]) =>
    receiver.refresh(refreshToken);

/// POST /auth/register
Future<ApiResponse<AuthSession>> sessionModuleRegister(
  SessionModule receiver, {
  required String email,
  required String password,
  String? name,
  Map<String, dynamic>? metadata,
  RegisterOptions? options,
  RequestOptions? requestOptions,
}) =>
    receiver.register(
        email: email,
        password: password,
        name: name,
        metadata: metadata,
        options: options,
        requestOptions: requestOptions);

/// POST /users
Future<ApiResponse<AuthUser>> userModuleCreate(
        UserModule receiver, CreateUserRequest request) =>
    receiver.create(request);

/// DELETE /users/:id
Future<ApiResponse<void>> userModuleDelete(UserModule receiver, String id) =>
    receiver.delete(id);

/// POST /users/disable
Future<ApiResponse<DisabledUserResult>> userModuleDisable(
        UserModule receiver, String userId) =>
    receiver.disable(userId);

/// POST /users/enable
Future<ApiResponse<DisabledUserResult>> userModuleEnable(
        UserModule receiver, String userId) =>
    receiver.enable(userId);

/// GET /users/:id
Future<ApiResponse<AuthUser>> userModuleGet(UserModule receiver, String id) =>
    receiver.get(id);

/// GET /users
Future<ApiResponse<UserListResult>> userModuleList(UserModule receiver,
        [ListUsersQuery? query]) =>
    receiver.list(query);

/// PATCH /users/:id
Future<ApiResponse<AuthUser>> userModuleUpdate(
  UserModule receiver,
  String id,
  UpdateProfileRequest request,
) =>
    receiver.update(id, request);
