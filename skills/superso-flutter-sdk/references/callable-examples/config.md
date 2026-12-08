# config callable examples

## InterceptedRequest.InterceptedRequest

Published `lib/src/config/superso_config.dart:58`; [InterceptedRequest.InterceptedRequest declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
InterceptedRequest(method: method, url: url, headers: headers, body: body);
```

## InterceptedResponse.InterceptedResponse

Published `lib/src/config/superso_config.dart:81`; [InterceptedResponse.InterceptedResponse declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
InterceptedResponse(statusCode: statusCode, headers: headers, body: body, url: url);
```

## NormalizedBaseUrl.NormalizedBaseUrl

Published `lib/src/config/superso_config.dart:325`; [NormalizedBaseUrl.NormalizedBaseUrl declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
NormalizedBaseUrl(url, versioned);
```

## RetryPolicy.RetryPolicy

Published `lib/src/config/superso_config.dart:113`; [RetryPolicy.RetryPolicy declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RetryPolicy(maxAttempts: maxAttempts, initialBackoff: initialBackoff, backoffMultiplier: backoffMultiplier, maxBackoff: maxBackoff, retryOnStatus: retryOnStatus, retryableMethods: retryableMethods);
```

## RetryPolicy.backoffFor

Published `lib/src/config/superso_config.dart:146`; [RetryPolicy.backoffFor declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.backoffFor(attempt);
```

## SupersoConfig.SupersoConfig

Published `lib/src/config/superso_config.dart:181`; [SupersoConfig.SupersoConfig declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
SupersoConfig(baseUrl: baseUrl, apiKey: apiKey, accessToken: accessToken, refreshToken: refreshToken, defaultHeaders: defaultHeaders, timeout: timeout, retryPolicy: retryPolicy, logger: logger, allowUnversionedBaseUrl: allowUnversionedBaseUrl);
```

## SupersoConfig.isVersioned

Published `lib/src/config/superso_config.dart:220`; [SupersoConfig.isVersioned declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.isVersioned;
```

## SupersoConfig.baseUrl

Published `lib/src/config/superso_config.dart:244`; [SupersoConfig.baseUrl declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.baseUrl;
```

## SupersoConfig.apiKey

Published `lib/src/config/superso_config.dart:247`; [SupersoConfig.apiKey declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.apiKey;
```

## SupersoConfig.defaultHeaders

Published `lib/src/config/superso_config.dart:250`; [SupersoConfig.defaultHeaders declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.defaultHeaders;
```

## SupersoConfig.requestInterceptors

Published `lib/src/config/superso_config.dart:254`; [SupersoConfig.requestInterceptors declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.requestInterceptors;
```

## SupersoConfig.responseInterceptors

Published `lib/src/config/superso_config.dart:258`; [SupersoConfig.responseInterceptors declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.responseInterceptors;
```

## SupersoConfig.setApiKey

Published `lib/src/config/superso_config.dart:262`; [SupersoConfig.setApiKey declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setApiKey(apiKey);
```

## SupersoConfig.setAccessToken

Published `lib/src/config/superso_config.dart:265`; [SupersoConfig.setAccessToken declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setAccessToken(accessToken);
```

## SupersoConfig.clearAccessToken

Published `lib/src/config/superso_config.dart:268`; [SupersoConfig.clearAccessToken declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clearAccessToken();
```

## SupersoConfig.getAccessToken

Published `lib/src/config/superso_config.dart:271`; [SupersoConfig.getAccessToken declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getAccessToken();
```

## SupersoConfig.setRefreshToken

Published `lib/src/config/superso_config.dart:274`; [SupersoConfig.setRefreshToken declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setRefreshToken(refreshToken);
```

## SupersoConfig.clearRefreshToken

Published `lib/src/config/superso_config.dart:277`; [SupersoConfig.clearRefreshToken declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clearRefreshToken();
```

## SupersoConfig.getRefreshToken

Published `lib/src/config/superso_config.dart:280`; [SupersoConfig.getRefreshToken declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getRefreshToken();
```

## SupersoConfig.setHeader

Published `lib/src/config/superso_config.dart:283`; [SupersoConfig.setHeader declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setHeader(name, value);
```

## SupersoConfig.removeHeader

Published `lib/src/config/superso_config.dart:286`; [SupersoConfig.removeHeader declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.removeHeader(name);
```

## SupersoConfig.addRequestInterceptor

Published `lib/src/config/superso_config.dart:289`; [SupersoConfig.addRequestInterceptor declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.addRequestInterceptor(interceptor);
```

## SupersoConfig.addResponseInterceptor

Published `lib/src/config/superso_config.dart:295`; [SupersoConfig.addResponseInterceptor declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.addResponseInterceptor(interceptor);
```

## SupersoConfig.log

Published `lib/src/config/superso_config.dart:301`; [SupersoConfig.log declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.log(level, message, error);
```

## SupersoConfig.resolveUrl

Published `lib/src/config/superso_config.dart:309`; [SupersoConfig.resolveUrl declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.resolveUrl(path);
```

## normalizeBaseUrl

Published `lib/src/config/superso_config.dart:339`; [normalizeBaseUrl declaration](../api/config/superso_config.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
normalizeBaseUrl(input);
```
