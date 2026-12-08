import {
  OtpPurpose,
  PolicyDeniedError,
  createPkcePair,
  Superso,
  type ApiResponse,
  type AuthTokens,
  type ForgotPasswordOptions,
  type LoginRequest,
  type RegisterRequest,
  type UpdateProfileRequest,
} from "supersosdk";

function requireSuccess<T>(response: ApiResponse<T>): T {
  if (!response.success) throw new Error(response.message);
  return response.data;
}

export function createAuthClient(baseUrl: string, apiKey: string, saved?: AuthTokens) {
  return new Superso({
    baseUrl,
    apiKey,
    accessToken: saved?.access_token,
    refreshToken: saved?.refresh_token,
  });
}

export function register(sdk: Superso, request: RegisterRequest) {
  return sdk.auth.register(request);
}

export async function signInAndReadProfile(sdk: Superso, request: LoginRequest) {
  const session = requireSuccess(await sdk.auth.login(request));
  // The shared client has captured the session's Bearer token.
  const profile = requireSuccess(await sdk.auth.me());
  return { session, profile };
}

export async function refreshStoredSession(sdk: Superso) {
  // Serialize refresh operations when sharing the client in an application.
  return requireSuccess(await sdk.auth.refresh());
}

export function signOut(sdk: Superso) {
  return sdk.auth.logout();
}

export function restoreSdkTokens(sdk: Superso, tokens: AuthTokens) {
  sdk.auth.tokens.setAccessToken(tokens.access_token);
  sdk.auth.tokens.setRefreshToken(tokens.refresh_token);
  return {
    accessToken: sdk.auth.tokens.getAccessToken(),
    refreshToken: sdk.auth.tokens.getRefreshToken(),
  };
}

export function clearSdkTokens(sdk: Superso): void {
  sdk.auth.tokens.clearAccessToken();
  sdk.auth.tokens.clearRefreshToken();
}

export async function deleteOwnAccount(sdk: Superso) {
  const response = await sdk.auth.deleteAccount();
  requireSuccess(response);
  clearSdkTokens(sdk);
  return response;
}

export function updateOwnProfile(sdk: Superso, changes: UpdateProfileRequest) {
  return sdk.auth.profile.update(changes);
}

export function registerByEmail(sdk: Superso, request: RegisterRequest) {
  return sdk.auth.email.register(request);
}

export function loginByEmail(sdk: Superso, request: LoginRequest) {
  return sdk.auth.email.login(request);
}

export function requestEmailVerification(sdk: Superso, email: string) {
  return sdk.auth.email.sendVerification(email);
}

export function verifyEmailAddress(sdk: Superso, email: string, code: string) {
  return sdk.auth.email.verify(email, code);
}

export function requestEmailOtp(sdk: Superso, email: string) {
  return sdk.auth.email.sendOTP({ email, purpose: OtpPurpose.VerifyEmail });
}

export function verifyEmailOtp(sdk: Superso, email: string, code: string) {
  return sdk.auth.email.verifyOTP({ email, code, purpose: OtpPurpose.VerifyEmail });
}

export function startEmailChange(sdk: Superso, newEmail: string, password: string) {
  return sdk.auth.email.change({ new_email: newEmail, password });
}

export function finishEmailChange(sdk: Superso, newEmail: string, code: string) {
  return sdk.auth.email.confirmChange({ new_email: newEmail, code });
}

export function requestPasswordReset(sdk: Superso, email: string, options?: ForgotPasswordOptions) {
  return sdk.auth.password.forgot(email, options);
}

export async function resetPassword(sdk: Superso, email: string, code: string, newPassword: string) {
  const response = await sdk.auth.password.reset({ email, code, new_password: newPassword });
  requireSuccess(response);
  clearSdkTokens(sdk);
  return response;
}

export function requestPhoneOtp(sdk: Superso, phone: string, forLogin: boolean) {
  return sdk.auth.phone.sendOTP({
    phone,
    purpose: forLogin ? OtpPurpose.PhoneLogin : OtpPurpose.VerifyPhone,
  });
}

export function verifyPhoneNumber(sdk: Superso, phone: string, code: string) {
  return sdk.auth.phone.verifyOTP({ phone, code, purpose: OtpPurpose.VerifyPhone });
}

export function loginByPhone(sdk: Superso, phone: string, code: string) {
  return sdk.auth.phone.login({ phone, code });
}

export function startPhoneChange(sdk: Superso, newPhone: string, password?: string) {
  return sdk.auth.phone.change({ new_phone: newPhone, ...(password === undefined ? {} : { password }) });
}

export function finishPhoneChange(sdk: Superso, newPhone: string, code: string) {
  return sdk.auth.phone.confirmChange({ new_phone: newPhone, code });
}

// Persist verifier securely for this initiating session; return only the URL to navigation.
export async function beginOAuth(sdk: Superso, provider: "google" | "facebook", redirectUri: string) {
  const pair = await createPkcePair();
  const result = requireSuccess(await sdk.auth[provider].start({
    redirect_uri: redirectUri, code_challenge: pair.code_challenge,
  }));
  return { authorizationUrl: result.authorization_url, verifier: pair.code_verifier };
}

// Validate callback error/correlation first, then consume the stored verifier exactly once.
export async function finishOAuth(sdk: Superso, provider: "google" | "facebook", code: string, verifier: string) {
  return requireSuccess(await sdk.auth[provider].complete({ code, code_verifier: verifier }));
}

export function updateProjectMetadata(sdk: Superso) {
  return sdk.auth.profile.update({ metadata: { theme: "dark" } });
}

export function changePhoneOnlyEmail(sdk: Superso, newEmail: string) {
  return sdk.auth.email.change({ new_email: newEmail });
}

// User administration (0.6.0): `admin` is either the client of a signed-in app
// admin whom the project's users.* policies allow (users.read/create/update/
// disable/delete, set in the dashboard under Authentication -> Settings -> User
// management access), or a trusted server key on your server; legacy users:admin keys keep
// working. Never a public key in a client app. A denial is PolicyDeniedError.
export async function createUserAsAdmin(admin: Superso, email: string, fullName?: string) {
  try {
    // Without `password` the new user signs in through OTP or a password reset.
    return requireSuccess(await admin.auth.users.create({ email, fullName }));
  } catch (error: unknown) {
    if (error instanceof PolicyDeniedError) {
      throw new Error(`Not allowed by the project's ${error.policy ?? "users.create"} policy`, { cause: error });
    }
    throw error;
  }
}

export function listActiveUsers(admin: Superso, search: string) {
  return admin.auth.users.list({ page: 1, limit: 20, search, status: "active" });
}

export function getUser(admin: Superso, userId: string) {
  return admin.auth.users.get(userId);
}

export function updateUser(admin: Superso, userId: string, changes: UpdateProfileRequest) {
  return admin.auth.users.update(userId, changes);
}

export function deleteUser(admin: Superso, userId: string) {
  return admin.auth.users.delete(userId);
}

export function disableUser(admin: Superso, userId: string) {
  return admin.auth.users.disable(userId);
}

export function enableUser(admin: Superso, userId: string) {
  return admin.auth.users.enable(userId);
}

// Signed-in user's own devices (0.6.0): list, then trust or untrust one.
export async function trustCurrentDevice(sdk: Superso) {
  const devices = requireSuccess(await sdk.auth.devices.list());
  const current = devices.find((device) => device.is_current);
  if (current && !current.trusted) await sdk.auth.devices.trust(current.id);
  return current;
}

export function forgetDeviceTrust(sdk: Superso, deviceId: string) {
  return sdk.auth.devices.untrust(deviceId);
}
