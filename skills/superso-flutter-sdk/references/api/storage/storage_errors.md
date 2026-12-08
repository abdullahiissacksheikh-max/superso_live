# storage_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## BucketError

Class from `lib/src/storage/storage_errors.dart:30`.

```dart
class BucketError extends StorageError {
  const BucketError([ String message = 'The bucket operation failed.', int? status, Object? details, ])
}
```

- `BucketError` constructor at line 32

## MultipartError

Class from `lib/src/storage/storage_errors.dart:81`.

```dart
class MultipartError extends StorageError {
  const MultipartError([ String message = 'The multipart upload request was malformed.', int? status, Object? details, ])
}
```

- `MultipartError` constructor at line 83

## QuotaExceededError

Class from `lib/src/storage/storage_errors.dart:66`.

```dart
class QuotaExceededError extends StorageError {
  const QuotaExceededError([ String message = 'This upload would exceed the bucket quota.', Object? details, ])
}
```

- `QuotaExceededError` constructor at line 68

## StorageError

Class from `lib/src/storage/storage_errors.dart:18`.

```dart
class StorageError extends SupersoError {
  const StorageError( String message, { int? status, String? code, Object? details, })
}
```

- `StorageError` constructor at line 20

## StorageErrorFactory

Typedef from `lib/src/storage/storage_errors.dart:96`.

```dart
typedef StorageErrorFactory = StorageError Function(
  String message,
  int? status,
  Object? details,
);
```

## StorageProviderError

Class from `lib/src/storage/storage_errors.dart:55`.

```dart
class StorageProviderError extends StorageError {
  const StorageProviderError([ String message = 'The storage provider is unavailable.', int? status, Object? details, ])
}
```

- `StorageProviderError` constructor at line 57

## UploadError

Class from `lib/src/storage/storage_errors.dart:41`.

```dart
class UploadError extends StorageError {
  const UploadError([ String message = 'The file upload failed.', int? status, Object? details, ])
}
```

- `UploadError` constructor at line 43

## bucketError

Function from `lib/src/storage/storage_errors.dart:146`.

```dart
StorageError bucketError(String message, int? status, Object? details)
```

## providerError

Function from `lib/src/storage/storage_errors.dart:154`.

```dart
StorageError providerError(String message, int? status, Object? details)
```

## uploadError

Function from `lib/src/storage/storage_errors.dart:150`.

```dart
StorageError uploadError(String message, int? status, Object? details)
```

## withStorageErrors

Function from `lib/src/storage/storage_errors.dart:111`.

```dart
Future<T> withStorageErrors<T>(
  Future<T> Function() operation,
  StorageErrorFactory errorFactory,
)
```
