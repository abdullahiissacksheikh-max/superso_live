# Shared transport and errors

`dist/index.js` constructs all services over one `SupersoConfig` and `HttpClient`. The classes and interfaces in root barrels are importable. `HttpClient` and URL utilities are not package-root exports. A declared `client` property on module instances (see `SdkModule`) gives structural access to the existing transport; prefer normal service methods to depending on distribution deep imports. See the [subpath inventory](../inventories/subpaths.json) and [deep-only declarations](../inventories/deep-only.json) for the physically importable distribution paths. The published package has no export map or deep-import stability declaration. TypeScript-private members can appear in shipped JS without being supported APIs.

## HTTP pipeline

1. `SupersoConfig.resolveUrl(path)` appends a leading slash as needed and concatenates the normalized versioned base. Endpoint paths are relative and never carry a version (a path starting with `/v1` throws `ConfigurationError`), so every request URL has exactly one `/v1`. For a deprecated unversioned base only, `/payment` and `/stripe` paths are prefixed with `/v1` for 0.5.2 compatibility. Resource ids are percent-encoded per segment; empty, `.` and `..` ids throw `ValidationError` before any request. Query serialization uses `URLSearchParams`, skips nullish values and applies `String(value)`.
2. Starts with JSON Content-Type unless body is FormData, overlays config defaults then per-call headers, then writes configured `x-api-key` and `Authorization` when truthy. The merge uses object keys as written; avoid supplying case variants. Module-specific credential handling is documented in the domain references.
3. Calls global `fetch`; JSON-stringifies a defined body except FormData. The configured timeout aborts its internal controller only. In 0.8.0 a passed signal aborts the internal controller through an abort listener in every runtime (0.7.0 used `AbortSignal.any` where available), and the timeout now also covers reading the response body; the timer and listener are cleared in a `finally` block. Only the application Functions routes bind a success status to a receipt kind; other services keep the established response handling. No shared retries, refresh-on-401, or automatic backoff.
4. Reads the full response as text. Parses JSON; invalid JSON becomes `{ success: false, message: text }`. On successful status, an empty body or JSON null becomes `{ success: true, message: "", data: undefined }`. HTTP success does not guarantee envelope success or validate the payload. Some domains normalize, unwrap or check envelopes.
5. Non-2xx messages prefer a nonempty top-level `message`, then nested `error.message`, then HTTP status text, then `Request failed.`. The parsed payload goes in `details`. Fetch rejection becomes `NetworkError` with the method and resource path in the message and original error in `details`; response-body read errors occur outside that catch.

| Condition | Shared class |
|---|---|
| 400 or 422 | `ValidationError` (status retained) |
| 401 | `AuthenticationError` |
| 403 | `PermissionError` |
| 404 | `NotFoundError` |
| 409 | `ConflictError` |
| 429 | `RateLimitError` |
| >=500 | `ServerError` (status retained) |
| Other non-2xx | `SupersoError` |
| Invalid `baseUrl` (constructor, no request) | `ConfigurationError` (code `CONFIGURATION_ERROR`) |
| Deprecated dashboard-only method (no request) | `UnsupportedOperationError` (code `UNSUPPORTED_OPERATION`) |
| Fetch rejection (including abort or browser blocking) | `NetworkError` (no status) |

Check the domain wrapper before catching a specific class: database, realtime, media, storage, notifications, payment and AI have their own exported errors and translators. Validation can occur before network transport. Code that receives unknown errors should narrow with `instanceof` or another explicit check and preserve safe diagnostics. See [errors and response shapes](errors.md).

Evidence: `dist/src/client/HttpClient.js`, `dist/src/config/SupersoConfig.js`, `dist/src/utils/url.js`, `dist/src/errors/SupersoError.js`.
