# database_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## CollectionLimitReachedError

Class from `lib/src/database/database_errors.dart:117`.

```dart
class CollectionLimitReachedError extends DatabaseError {
  const CollectionLimitReachedError([ String message = 'Collection has reached its maximum allowed document count.', Object? details, ])
}
```

- `CollectionLimitReachedError` constructor at line 119

## CollectionNotFoundError

Class from `lib/src/database/database_errors.dart:34`.

```dart
class CollectionNotFoundError extends DatabaseError {
  const CollectionNotFoundError([ String message = 'Collection not found.', Object? details, ])
}
```

- `CollectionNotFoundError` constructor at line 36

## DatabaseError

Class from `lib/src/database/database_errors.dart:18`.

```dart
class DatabaseError extends SupersoError {
  const DatabaseError( String message, { String? errorCode, int? status, Object? details, })
}
```

- `DatabaseError` constructor at line 20

## DocumentNotFoundError

Class from `lib/src/database/database_errors.dart:51`.

```dart
class DocumentNotFoundError extends DatabaseError {
  const DocumentNotFoundError([ String message = 'Document not found.', Object? details, ])
}
```

- `DocumentNotFoundError` constructor at line 53

## IndexRequiredError

Class from `lib/src/database/database_errors.dart:137`.

```dart
class IndexRequiredError extends DatabaseError {
  const IndexRequiredError([ String message = 'Query requires an index.', Object? details, ])
}
```

- `IndexRequiredError` constructor at line 139

## PermissionDeniedError

Class from `lib/src/database/database_errors.dart:66`.

```dart
class PermissionDeniedError extends DatabaseError {
  const PermissionDeniedError([ String message = 'This operation was denied.', Object? details, ])
}
```

- `PermissionDeniedError` constructor at line 68

## QueryPatternInvalidError

Class from `lib/src/database/database_errors.dart:102`.

```dart
class QueryPatternInvalidError extends DatabaseError {
  const QueryPatternInvalidError([ String message = 'Query pattern is invalid.', Object? details, ])
}
```

- `QueryPatternInvalidError` constructor at line 104

## ReservedFieldConflictError

Class from `lib/src/database/database_errors.dart:87`.

```dart
class ReservedFieldConflictError extends DatabaseError {
  const ReservedFieldConflictError([ String message = 'Payload contains a reserved system field.', Object? details, ])
}
```

- `ReservedFieldConflictError` constructor at line 89

## mapDatabaseError

Function from `lib/src/database/database_errors.dart:157`.

```dart
SupersoError mapDatabaseError(Object error)
```

## withDatabaseErrors

Function from `lib/src/database/database_errors.dart:201`.

```dart
Future<T> withDatabaseErrors<T>(Future<T> Function() operation)
```
