# wire

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ManagementHttpRequest

Class from `lib/src/management/wire.dart:2`.

```dart
class ManagementHttpRequest {
  const ManagementHttpRequest( {required this.method, required this.uri, required this.headers, required this.timeout, this.body})
  final String method
  final Uri uri
  final Map<String, String> headers
  final String? body
  final Duration timeout
}
```

- `ManagementHttpRequest` constructor at line 4
- `method` field at line 12
- `uri` field at line 15
- `headers` field at line 18
- `body` field at line 21
- `timeout` field at line 24

## ManagementHttpResponse

Class from `lib/src/management/wire.dart:28`.

```dart
class ManagementHttpResponse {
  const ManagementHttpResponse( {required this.status, required this.body, this.headers = const {}, this.redirected = false})
  final int status
  final String body
  final Map<String, String> headers
  final bool redirected
}
```

- `ManagementHttpResponse` constructor at line 30
- `status` field at line 37
- `body` field at line 40
- `headers` field at line 43
- `redirected` field at line 46

## ManagementSender

Typedef from `lib/src/management/wire.dart:50`.

```dart
typedef ManagementSender = Future<ManagementHttpResponse> Function(
    ManagementHttpRequest request);
```
