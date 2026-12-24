# superso_config

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## InterceptedRequest

Class from `lib/src/config/superso_config.dart:56`.

```dart
class InterceptedRequest {
  InterceptedRequest({ required this.method, required this.url, required this.headers, this.body, })
  String method
  String url
  Map<String, String> headers
  Object? body
}
```

- `InterceptedRequest` constructor at line 58
- `method` field at line 66
- `url` field at line 69
- `headers` field at line 72
- `body` field at line 75

## InterceptedResponse

Class from `lib/src/config/superso_config.dart:79`.

```dart
class InterceptedResponse {
  InterceptedResponse({ required this.statusCode, required this.headers, required this.body, required this.url, })
  final int statusCode
  final Map<String, String> headers
  String body
  final String url
}
```

- `InterceptedResponse` constructor at line 81
- `statusCode` field at line 89
- `headers` field at line 92
- `body` field at line 95
- `url` field at line 98

## NormalizedBaseUrl

Class from `lib/src/config/superso_config.dart:322`.

```dart
class NormalizedBaseUrl {
  const NormalizedBaseUrl(this.url, this.versioned)
  final String url
  final bool versioned
}
```

- `NormalizedBaseUrl` constructor at line 324
- `url` field at line 327
- `versioned` field at line 330

## RequestInterceptor

Typedef from `lib/src/config/superso_config.dart:46`.

```dart
typedef RequestInterceptor = Future<InterceptedRequest> Function(
  InterceptedRequest request,
);
```

## ResponseInterceptor

Typedef from `lib/src/config/superso_config.dart:51`.

```dart
typedef ResponseInterceptor = Future<InterceptedResponse> Function(
  InterceptedResponse response,
);
```

## RetryPolicy

Class from `lib/src/config/superso_config.dart:111`.

```dart
class RetryPolicy {
  const RetryPolicy({ this.maxAttempts = 3, this.initialBackoff = const Duration(milliseconds: 300), this.backoffMultiplier = 2.0, this.maxBackoff = const Duration(seconds: 5), this.retryOnStatus = const <int>{408, 429, 500, 502, 503, 504}, this.retryableMethods = const <String>{'GET', 'HEAD', 'PUT', 'DELETE'}, })
  static const RetryPolicy none = RetryPolicy(maxAttempts: 1)
  final int maxAttempts
  final Duration initialBackoff
  final double backoffMultiplier
  final Duration maxBackoff
  final Set<int> retryOnStatus
  final Set<String> retryableMethods
  Duration backoffFor(int attempt)
}
```

- `RetryPolicy` constructor at line 113
- `none` field at line 124
- `maxAttempts` field at line 127
- `initialBackoff` field at line 130
- `backoffMultiplier` field at line 133
- `maxBackoff` field at line 136
- `retryOnStatus` field at line 139
- `retryableMethods` field at line 143
- `backoffFor` method at line 146

## SupersoConfig

Class from `lib/src/config/superso_config.dart:170`.

```dart
class SupersoConfig {
  SupersoConfig({ required String baseUrl, String? apiKey, String? accessToken, String? refreshToken, Map<String, String>? defaultHeaders, this.timeout = const Duration(seconds: 30), this.retryPolicy = const RetryPolicy(), this.logger, this.allowUnversionedBaseUrl = false, })
  bool get isVersioned
  final bool allowUnversionedBaseUrl
  final Duration timeout
  final RetryPolicy retryPolicy
  final SupersoLogger? logger
  String get baseUrl
  String? get apiKey
  Map<String, String> get defaultHeaders
  List<RequestInterceptor> get requestInterceptors
  List<ResponseInterceptor> get responseInterceptors
  void setApiKey(String apiKey)
  void setAccessToken(String accessToken)
  void clearAccessToken()
  String? getAccessToken()
  void setRefreshToken(String refreshToken)
  void clearRefreshToken()
  String? getRefreshToken()
  void setHeader(String name, String value)
  void removeHeader(String name)
  void Function() addRequestInterceptor(RequestInterceptor interceptor)
  void Function() addResponseInterceptor(ResponseInterceptor interceptor)
  void log(SupersoLogLevel level, String message, [Object? error])
  String resolveUrl(String path)
}
```

- `SupersoConfig` constructor at line 181
- `isVersioned` getter at line 219
- `allowUnversionedBaseUrl` field at line 223
- `timeout` field at line 230
- `retryPolicy` field at line 233
- `logger` field at line 236
- `baseUrl` getter at line 243
- `apiKey` getter at line 246
- `defaultHeaders` getter at line 249
- `requestInterceptors` getter at line 253
- `responseInterceptors` getter at line 257
- `setApiKey` method at line 261
- `setAccessToken` method at line 264
- `clearAccessToken` method at line 267
- `getAccessToken` method at line 270
- `setRefreshToken` method at line 273
- `clearRefreshToken` method at line 276
- `getRefreshToken` method at line 279
- `setHeader` method at line 282
- `removeHeader` method at line 285
- `addRequestInterceptor` method at line 288
- `addResponseInterceptor` method at line 294
- `log` method at line 300
- `resolveUrl` method at line 308

## SupersoLogLevel

Enum from `lib/src/config/superso_config.dart:27`.

```dart
enum SupersoLogLevel {
  debug
  info
  warning
  error
}
```

- `debug` enumValue at line 29
- `info` enumValue at line 32
- `warning` enumValue at line 35
- `error` enumValue at line 38

## SupersoLogger

Typedef from `lib/src/config/superso_config.dart:20`.

```dart
typedef SupersoLogger = void Function(
  SupersoLogLevel level,
  String message, [
  Object? error,
]);
```

## normalizeBaseUrl

Function from `lib/src/config/superso_config.dart:338`.

```dart
NormalizedBaseUrl normalizeBaseUrl(String input)
```
