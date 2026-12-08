# Configuration

| Constructor option | Type and default | Behavior |
|---|---|---|
| `baseUrl` | required `String` | Trimmed and validated by `normalizeBaseUrl` (http/https with host, or a same-origin path starting with `/`; no credentials, query, fragment, empty/`.`/`..` segments or repeated version segment); trailing slashes removed. Invalid input throws `ConfigurationError` (a `ValidationError`). `SupersoConfig.isVersioned` reports whether it ends in `/v1`-style segment; unversioned bases log a deprecation warning. Paths are joined by concatenation and never carry a version themselves. |
| `apiKey` | `String?` | Nonempty value is sent as `x-api-key`. |
| `accessToken` | `String?` | Nonempty value is sent as a Bearer token. |
| `refreshToken` | `String?` | In-memory initial refresh token. It is not a shared HTTP header. |
| `defaultHeaders` | `Map<String, String>?` | Copied by config. Update through `setHeader` and `removeHeader`. |
| `timeout` | `Duration`, 30 seconds | Default timeout per transport attempt. |
| `retryPolicy` | `RetryPolicy`, const defaults | Three total attempts on configured verbs. Set `RetryPolicy.none` for one attempt. |
| `allowUnversionedBaseUrl` | `bool`, false | 0.6.0. Without it a base lacking an API version segment throws `ConfigurationError`. Set only for a reverse proxy that adds the version itself; the base is used exactly as given (no `/v1` added). |
| `logger` | `SupersoLogger?` | Optional diagnostics callback. Sanitize URLs, messages and errors before forwarding. |
| `httpClient` | `SupersoHttpClient?` | Façade-only injection. Its own config controls all modules. |

`SupersoConfig.addRequestInterceptor` and `addResponseInterceptor` register callbacks in order and return removal functions. Request interceptors can replace method, URL, headers and body for JSON calls. They are bypassed by multipart uploads. Shared response interceptors run before decoding for both. `RequestOptions` carries query values, headers, timeout and cancellation where the caller or wrapper accepts it. See [API signatures](api/config/index.md) and [transport details](transport-and-errors.md).

The realtime transport debug log can include the entire upgrade URI, including `api_key` and `token`. HTTP diagnostics may include sensitive paths, queries and server messages. Redact before recording or transmitting logs. Keep privileged project keys and administrator tokens in trusted environments.

Evidence is in `lib/src/config/superso_config.dart`, `lib/src/client/superso_http_client.dart` and `lib/src/realtime/realtime_socket.dart`.
