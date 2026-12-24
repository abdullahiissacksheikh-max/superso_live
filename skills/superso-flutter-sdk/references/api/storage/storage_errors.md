# storage_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## BucketError

Class from `lib/src/storage/storage_errors.dart:30`.

```dart
class BucketError extends StorageError {
  const BucketError([ super.message = 'The bucket operation failed.', int? status, Object? details, ])
}
```

- `BucketError` constructor at line 32

## MultipartError

Class from `lib/src/storage/storage_errors.dart:80`.

```dart
class MultipartError extends StorageError {
  const MultipartError([ super.message = 'The multipart upload request was malformed.', int? status, Object? details, ])
}
```

- `MultipartError` constructor at line 82

## QuotaExceededError

Class from `lib/src/storage/storage_errors.dart:66`.

```dart
class QuotaExceededError extends StorageError {
  const QuotaExceededError([ super.message = 'This upload would exceed the bucket quota.', Object? details, ])
}
```

- `QuotaExceededError` constructor at line 68

## StorageError

Class from `lib/src/storage/storage_errors.dart:18`.

```dart
class StorageError extends SupersoError {
  const StorageError( String message, { super.status, super.code, super.details, })
}
```

- `StorageError` constructor at line 20

## StorageErrorFactory

Typedef from `lib/src/storage/storage_errors.dart:94`.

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
  const StorageProviderError([ super.message = 'The storage provider is unavailable.', int? status, Object? details, ])
}
```

- `StorageProviderError` constructor at line 57

## UploadError

Class from `lib/src/storage/storage_errors.dart:41`.

```dart
class UploadError extends StorageError {
  const UploadError([ super.message = 'The file upload failed.', int? status, Object? details, ])
}
```

- `UploadError` constructor at line 43

## bucketError

Function from `lib/src/storage/storage_errors.dart:144`.

```dart
StorageError bucketError(String message, int? status, Object? details)
```

## providerError

Function from `lib/src/storage/storage_errors.dart:152`.

```dart
StorageError providerError(String message, int? status, Object? details)
```

## uploadError

Function from `lib/src/storage/storage_errors.dart:148`.

```dart
StorageError uploadError(String message, int? status, Object? details)
```

## withStorageErrors

Function from `lib/src/storage/storage_errors.dart:109`.

```dart
Future<T> withStorageErrors<T>(
  Future<T> Function() operation,
  StorageErrorFactory errorFactory,
)
```
