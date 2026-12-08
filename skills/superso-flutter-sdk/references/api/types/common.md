# common

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ApiResponse

Class from `lib/src/types/common.dart:20`.

```dart
class ApiResponse<T> {
  const ApiResponse({ required this.success, required this.message, required this.data, this.meta, })
  factory ApiResponse.fromJson( Map<String, dynamic> json, T Function(Object? data) fromData, )
  final bool success
  final String message
  final T data
  final Map<String, dynamic>? meta
  String toString()
}
```

- `ApiResponse` constructor at line 22
- `ApiResponse.fromJson` constructor at line 33
- `success` field at line 46
- `message` field at line 49
- `data` field at line 52
- `meta` field at line 55
- `toString` method at line 58

## CancelToken

Class from `lib/src/types/common.dart:204`.

```dart
class CancelToken {
  CancelToken()
  bool get isCancelled
  String? get reason
  void cancel([String reason = 'Request cancelled by caller.'])
  void addListener(void Function(String reason) listener)
  void removeListener(void Function(String reason) listener)
}
```

- `CancelToken` constructor at line 206
- `isCancelled` getter at line 213
- `reason` getter at line 216
- `cancel` method at line 221
- `addListener` method at line 233
- `removeListener` method at line 243

## HttpMethod

Enum from `lib/src/types/common.dart:142`.

```dart
enum HttpMethod {
  get('GET')
  post('POST')
  put('PUT')
  patch('PATCH')
  delete('DELETE')
  const HttpMethod(this.value)
  final String value
}
```

- `get` enumValue at line 144
- `post` enumValue at line 147
- `put` enumValue at line 150
- `patch` enumValue at line 153
- `delete` enumValue at line 156
- `HttpMethod` constructor at line 158
- `value` field at line 161

## PaginatedResult

Class from `lib/src/types/common.dart:108`.

```dart
class PaginatedResult<T> {
  const PaginatedResult({required this.items, required this.pagination})
  factory PaginatedResult.fromJson( Map<String, dynamic> json, T Function(Map<String, dynamic> item) fromItem, )
  final List<T> items
  final Pagination pagination
  String toString()
}
```

- `PaginatedResult` constructor at line 110
- `PaginatedResult.fromJson` constructor at line 113
- `items` field at line 131
- `pagination` field at line 134
- `toString` method at line 137

## Pagination

Class from `lib/src/types/common.dart:64`.

```dart
class Pagination {
  const Pagination({ required this.total, required this.page, required this.limit, required this.totalPages, })
  factory Pagination.fromJson(Map<String, dynamic> json)
  final int total
  final int page
  final int limit
  final int totalPages
  Map<String, dynamic> toJson()
  String toString()
}
```

- `Pagination` constructor at line 66
- `Pagination.fromJson` constructor at line 74
- `total` field at line 82
- `page` field at line 85
- `limit` field at line 88
- `totalPages` field at line 91
- `toJson` method at line 94
- `toString` method at line 102

## RequestOptions

Class from `lib/src/types/common.dart:169`.

```dart
class RequestOptions {
  const RequestOptions( {this.headers, this.query, this.cancelToken, this.timeout, this.disableRetry = false})
  final bool disableRetry
  final Map<String, String>? headers
  final Map<String, Object?>? query
  final CancelToken? cancelToken
  final Duration? timeout
}
```

- `RequestOptions` constructor at line 171
- `disableRetry` field at line 179
- `headers` field at line 182
- `query` field at line 185
- `cancelToken` field at line 188
- `timeout` field at line 191
