> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Specialist 09 — Independent core, exports and compatibility review

Reviewed the verified pub.dev extraction and staged Flutter skill. The resolved export check used the Dart analyzer's semantic export namespace, independently of the inventory generator's syntax-tree export traversal. Source dispatch counts came from a separate line scan of the SDK libraries, with manual review of transport and dynamic wrapper exceptions.

| Check | Result | Evidence |
|---|---|---|
| Package root namespace | PASS | Dart analyzer resolved all 328 root-exported names from `lib/superso_flutter_sdk.dart`. Set difference against `public-api.json` was empty in both directions. |
| Shipped library boundary | PASS | The archive has 52 Dart libraries under `lib/`, exactly matching `libraries.json`. The root barrel is the sole entrypoint outside `lib/src/`. |
| HTTP dispatch inventory | PASS | Independently counted and matched verb, source path and line for 194 service calls through `SupersoHttpClient` and the direct CDN GET in `FileModule.download`. The two underlying `_http.send` calls are transport plumbing. OAuth resolves a URL without dispatch. WebSocket connect is tracked separately. |
| Route expansion and counts | PASS | The 195 direct sites yield 247 fixed dispatch rows and one dynamic absolute CDN row. Nine sites expand through wrappers with variant counts 2, 2, 2, 2, 3, 7, 8, 9 and 27. All 105 Media method/path variants exactly match the separately published Media test matrix, including path parameter names. The fixed rows normalize to 244 verb/path shapes. Shared shapes are POST `/database/exists`, POST `/database/query`, and GET `/notifications/preferences`. |
| HTTP and configuration guidance | PASS | Checked base URL concatenation, injected client ownership, shared token/header order, JSON and multipart behavior, retry status/method selection, pre-buffering timeout and cancellation, envelope decoders, and HTTP status mapping against the published implementation. Clarifications below were reported to the manager. |
| Core example execution | PASS | `flutter test --no-pub --reporter expanded test/core_test.dart` passed all three tests covering auth-to-database token propagation, logout and disposal, retries, interceptors, cancellation, and the Flutter widget's auth lifecycle. |
| Platform statements | PASS | The manifest declares Flutter >=3.19.0 and Dart >=3.3.0 <4.0.0. No library under `lib/` imports `dart:io` or a device/WebRTC plugin. The audit runtime is Flutter 3.38.5 with Dart 3.10.4 on macOS arm64. |
| Minimum versions, mobile or browser execution | NOT RUN | Manifest bounds and portable transport code are source evidence. The audit exercised the current Flutter VM toolchain only. |

Two transport details matter when building wrappers. `RetryPolicy.retryableMethods` contains HEAD, but the SDK's `HttpMethod` enum exposes GET, POST, PUT, PATCH and DELETE. Errors thrown by app interceptors or decoder callbacks can propagate as their own types. The request interceptor and encoding run before the attempt's transport catch, and response decoding is returned as a Future without awaiting inside that catch. These details follow `lib/src/config/superso_config.dart`, `lib/src/types/common.dart:142–160`, and `lib/src/client/superso_http_client.dart:149–170,230–330`.

No blocking discrepancy was found in the independently reconciled counts or core source descriptions. The domain audits and the final skill audit track example and runtime scope separately.
