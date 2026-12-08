# superso_http_client

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## SupersoHttpClient

Class from `lib/src/client/superso_http_client.dart:31`.

```dart
class SupersoHttpClient {
  SupersoHttpClient(this.config, {http.Client? httpClient})
  final SupersoConfig config
  String resolveUrl(String path)
  String? getApiKey()
  void setAccessToken(String accessToken)
  String? getAccessToken()
  void clearAccessToken()
  void setRefreshToken(String refreshToken)
  String? getRefreshToken()
  void clearRefreshToken()
  Future<ApiResponse<T>> get<T>( String path, { RequestOptions? options, T Function(Object? data)? decoder, })
  Future<ApiResponse<T>> post<T>( String path, { Object? body, RequestOptions? options, T Function(Object? data)? decoder, })
  Future<ApiResponse<T>> put<T>( String path, { Object? body, RequestOptions? options, T Function(Object? data)? decoder, })
  Future<ApiResponse<T>> patch<T>( String path, { Object? body, RequestOptions? options, T Function(Object? data)? decoder, })
  Future<ApiResponse<T>> delete<T>( String path, { Object? body, RequestOptions? options, T Function(Object? data)? decoder, })
  Future<ApiResponse<T>> postMultipart<T>( String path, { required List<http.MultipartFile> files, Map<String, String> fields = const <String, String>{}, RequestOptions? options, T Function(Object? data)? decoder, })
  Future<ApiResponse<T>> send<T>( HttpMethod method, String path, { Object? body, RequestOptions? options, T Function(Object? data)? decoder, })
  void dispose()
}
```

- `SupersoHttpClient` constructor at line 36
- `config` field at line 41
- `resolveUrl` method at line 48
- `getApiKey` method at line 56
- `setAccessToken` method at line 64
- `getAccessToken` method at line 67
- `clearAccessToken` method at line 70
- `setRefreshToken` method at line 73
- `getRefreshToken` method at line 77
- `clearRefreshToken` method at line 80
- `get` method at line 85
- `post` method at line 93
- `put` method at line 103
- `patch` method at line 113
- `delete` method at line 123
- `postMultipart` method at line 139
- `send` method at line 178
- `dispose` method at line 424
