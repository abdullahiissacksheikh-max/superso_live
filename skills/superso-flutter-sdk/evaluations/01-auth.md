> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Specialist 01 — Authentication and identity

Only the verified pub.dev archive for `superso_flutter_sdk 0.5.1` supplied SDK evidence. Sources include the public barrel `lib/src/auth/auth.dart`, all auth implementation and model files under `lib/src/auth`, shared `lib/src/client/superso_http_client.dart`, and `lib/src/config/superso_config.dart`.

| Check | Result | Evidence |
|---|---|---|
| HTTP dispatch and public method coverage | PASS | 28 concrete requests checked through the examples against mock HTTP method, exact URL, JSON body and common headers. The matrix also checks provider options, path encoding, query serialization, data decoding, logout and account-delete cleanup. |
| OAuth helper scope | PASS | Both providers resolve their URLs without issuing a request. |
| Flutter state and token lifecycle | PASS | Mock tests establish no provider token-capture event, nonreplaying broadcast, current user cache, partial refresh retention, restore behavior, missing-token validation, HTTP error propagation and 2xx logout clearing. |
| Dart analysis and formatting | PASS | `dart analyze lib/authentication.dart test/authentication_test.dart` found no issues. Both files were formatted with `dart format`. |
| Live endpoint authorization, token exchange, OTP delivery, and server-side effects | NOT RUN | The source exposes request contracts and describes the service rules. The tests use fixtures only. |

Run `flutter test --reporter expanded test/authentication_test.dart` from the examples package. Three tests passed against the exact version. The reference distinguishes top-level auth stream behavior from provider-specific token capture and URL resolution from OAuth HTTP dispatch.
