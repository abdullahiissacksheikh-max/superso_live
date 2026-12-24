# superso_flutter_sdk

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## Superso

Class from `lib/superso_flutter_sdk.dart:75`.

```dart
class Superso implements Disposable {
  Superso({ required String baseUrl, String? apiKey, String? accessToken, String? refreshToken, Map<String, String>? defaultHeaders, Duration timeout = const Duration(seconds: 30), RetryPolicy retryPolicy = const RetryPolicy(), SupersoLogger? logger, bool allowUnversionedBaseUrl = false, SupersoHttpClient? httpClient, })
  final SupersoConfig config
  late final SupersoHttpClient client
  late final AuthModule auth
  late final DatabaseModule database
  late final StorageModule storage
  late final RealtimeModule realtime
  late final MediaModule media
  late final NotificationModule notification
  late final PaymentModule payment
  late final AIModule ai
  late final FunctionsModule functions
  void setApiKey(String apiKey)
  void setAccessToken(String accessToken)
  String? getAccessToken()
  void clearAccessToken()
  void setRefreshToken(String refreshToken)
  String? getRefreshToken()
  void clearRefreshToken()
  Future<void> dispose()
}
```

- `Superso` constructor at line 94
- `config` field at line 131
- `client` field at line 136
- `auth` field at line 139
- `database` field at line 142
- `storage` field at line 146
- `realtime` field at line 149
- `media` field at line 155
- `notification` field at line 159
- `payment` field at line 162
- `ai` field at line 165
- `functions` field at line 168
- `setApiKey` method at line 171
- `setAccessToken` method at line 174
- `getAccessToken` method at line 177
- `clearAccessToken` method at line 180
- `setRefreshToken` method at line 183
- `getRefreshToken` method at line 187
- `clearRefreshToken` method at line 190
- `dispose` method at line 200
