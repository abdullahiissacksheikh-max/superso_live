# database_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## CollectionLimitReachedError

Class from `lib/src/database/database_errors.dart:110`.

```dart
class CollectionLimitReachedError extends DatabaseError {
  const CollectionLimitReachedError([ super.message = 'Collection has reached its maximum allowed document count.', Object? details, ])
}
```

- `CollectionLimitReachedError` constructor at line 112

## CollectionNotFoundError

Class from `lib/src/database/database_errors.dart:32`.

```dart
class CollectionNotFoundError extends DatabaseError {
  const CollectionNotFoundError([ super.message = 'Collection not found.', Object? details, ])
}
```

- `CollectionNotFoundError` constructor at line 34

## DatabaseError

Class from `lib/src/database/database_errors.dart:18`.

```dart
class DatabaseError extends SupersoError {
  const DatabaseError( String message, { String? errorCode, super.status, super.details, })
}
```

- `DatabaseError` constructor at line 20

## DocumentNotFoundError

Class from `lib/src/database/database_errors.dart:48`.

```dart
class DocumentNotFoundError extends DatabaseError {
  const DocumentNotFoundError([ super.message = 'Document not found.', Object? details, ])
}
```

- `DocumentNotFoundError` constructor at line 50

## IndexRequiredError

Class from `lib/src/database/database_errors.dart:129`.

```dart
class IndexRequiredError extends DatabaseError {
  const IndexRequiredError([ super.message = 'Query requires an index.', Object? details, ])
}
```

- `IndexRequiredError` constructor at line 131

## PermissionDeniedError

Class from `lib/src/database/database_errors.dart:62`.

```dart
class PermissionDeniedError extends DatabaseError {
  const PermissionDeniedError([ super.message = 'This operation was denied.', Object? details, ])
}
```

- `PermissionDeniedError` constructor at line 64

## QueryPatternInvalidError

Class from `lib/src/database/database_errors.dart:96`.

```dart
class QueryPatternInvalidError extends DatabaseError {
  const QueryPatternInvalidError([ super.message = 'Query pattern is invalid.', Object? details, ])
}
```

- `QueryPatternInvalidError` constructor at line 98

## ReservedFieldConflictError

Class from `lib/src/database/database_errors.dart:82`.

```dart
class ReservedFieldConflictError extends DatabaseError {
  const ReservedFieldConflictError([ super.message = 'Payload contains a reserved system field.', Object? details, ])
}
```

- `ReservedFieldConflictError` constructor at line 84

## mapDatabaseError

Function from `lib/src/database/database_errors.dart:148`.

```dart
SupersoError mapDatabaseError(Object error)
```

## withDatabaseErrors

Function from `lib/src/database/database_errors.dart:192`.

```dart
Future<T> withDatabaseErrors<T>(Future<T> Function() operation)
```
