# database_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## DatabaseBatchOperation

Class from `lib/src/database/database_types.dart:409`.

```dart
class DatabaseBatchOperation {
  const DatabaseBatchOperation({ required this.operation, required this.collection, this.docId, this.data, })
  final DatabaseBatchOperationType operation
  final String collection
  final String? docId
  final Map<String, dynamic>? data
  Map<String, dynamic> toJson()
}
```

- `DatabaseBatchOperation` constructor at line 411
- `operation` field at line 419
- `collection` field at line 422
- `docId` field at line 426
- `data` field at line 429
- `toJson` method at line 432

## DatabaseBatchOperationType

Enum from `lib/src/database/database_types.dart:388`.

```dart
enum DatabaseBatchOperationType {
  create('create')
  update('update')
  patch('patch')
  delete('delete')
  const DatabaseBatchOperationType(this.wireValue)
  final String wireValue
}
```

- `create` enumValue at line 390
- `update` enumValue at line 393
- `patch` enumValue at line 396
- `delete` enumValue at line 399
- `DatabaseBatchOperationType` constructor at line 401
- `wireValue` field at line 404

## DatabaseBatchResult

Class from `lib/src/database/database_types.dart:355`.

```dart
class DatabaseBatchResult {
  const DatabaseBatchResult({ required this.succeeded, required this.failed, this.errors = const <String>[], })
  factory DatabaseBatchResult.fromJson(Map<String, dynamic> json)
  final int succeeded
  final int failed
  final List<String> errors
  String toString()
}
```

- `DatabaseBatchResult` constructor at line 357
- `DatabaseBatchResult.fromJson` constructor at line 364
- `succeeded` field at line 374
- `failed` field at line 377
- `errors` field at line 380
- `toString` method at line 383

## DatabaseBulkUpsertItem

Class from `lib/src/database/database_types.dart:442`.

```dart
class DatabaseBulkUpsertItem {
  const DatabaseBulkUpsertItem({required this.data, this.docId})
  final Map<String, dynamic> data
  final String? docId
  Map<String, dynamic> toJson()
}
```

- `DatabaseBulkUpsertItem` constructor at line 444
- `data` field at line 447
- `docId` field at line 450
- `toJson` method at line 453

## DatabaseCollection

Class from `lib/src/database/database_types.dart:23`.

```dart
class DatabaseCollection {
  const DatabaseCollection({ required this.id, required this.path, required this.name, required this.documentCount, required this.sizeBytes, required this.createdAt, required this.updatedAt, this.parentPath, })
  factory DatabaseCollection.fromJson(Map<String, dynamic> json)
  final String id
  final String path
  final String name
  final int documentCount
  final int sizeBytes
  final String createdAt
  final String updatedAt
  final String? parentPath
  String toString()
}
```

- `DatabaseCollection` constructor at line 25
- `DatabaseCollection.fromJson` constructor at line 37
- `id` field at line 50
- `path` field at line 53
- `name` field at line 56
- `documentCount` field at line 59
- `sizeBytes` field at line 62
- `createdAt` field at line 65
- `updatedAt` field at line 68
- `parentPath` field at line 71
- `toString` method at line 74

## DatabaseCountResult

Class from `lib/src/database/database_types.dart:284`.

```dart
class DatabaseCountResult {
  const DatabaseCountResult({ required this.count, required this.total, required this.collection, required this.executionMs, })
  factory DatabaseCountResult.fromJson(Map<String, dynamic> json)
  final int count
  final int total
  final String collection
  final double executionMs
  String toString()
}
```

- `DatabaseCountResult` constructor at line 286
- `DatabaseCountResult.fromJson` constructor at line 294
- `count` field at line 303
- `total` field at line 306
- `collection` field at line 309
- `executionMs` field at line 312
- `toString` method at line 315

## DatabaseDocument

Class from `lib/src/database/database_types.dart:99`.

```dart
class DatabaseDocument<T> {
  const DatabaseDocument({ required this.id, required this.docId, required this.collection, required this.path, required this.data, required this.version, required this.sizeBytes, required this.createdAt, required this.updatedAt, this.createdBy, this.updatedBy, })
  factory DatabaseDocument.fromJson( Map<String, dynamic> json, T Function(Map<String, dynamic> data) fromData, )
  final String id
  final String docId
  final String collection
  final String path
  final T data
  final int version
  final int sizeBytes
  final String createdAt
  final String updatedAt
  final String? createdBy
  final String? updatedBy
  String toString()
}
```

- `DatabaseDocument` constructor at line 101
- `DatabaseDocument.fromJson` constructor at line 116
- `id` field at line 137
- `docId` field at line 140
- `collection` field at line 143
- `path` field at line 146
- `data` field at line 149
- `version` field at line 152
- `sizeBytes` field at line 155
- `createdAt` field at line 158
- `updatedAt` field at line 161
- `createdBy` field at line 164
- `updatedBy` field at line 167
- `toString` method at line 170

## DatabaseDocumentReference

Class from `lib/src/database/database_types.dart:542`.

```dart
class DatabaseDocumentReference {
  const DatabaseDocumentReference(this.collection, this.docId)
  final String collection
  final String docId
  final String path
  bool operator ==(Object other)
  int get hashCode
  String toString()
}
```

- `DatabaseDocumentReference` constructor at line 544
- `collection` field at line 548
- `docId` field at line 551
- `path` field at line 554
- `==` operator at line 557
- `hashCode` getter at line 562
- `toString` method at line 565

## DatabaseExistsResult

Class from `lib/src/database/database_types.dart:324`.

```dart
class DatabaseExistsResult {
  const DatabaseExistsResult({ required this.exists, required this.collection, this.executionMs, })
  factory DatabaseExistsResult.fromJson(Map<String, dynamic> json)
  final bool exists
  final String collection
  final double? executionMs
  String toString()
}
```

- `DatabaseExistsResult` constructor at line 326
- `DatabaseExistsResult.fromJson` constructor at line 333
- `exists` field at line 341
- `collection` field at line 344
- `executionMs` field at line 347
- `toString` method at line 350

## DatabasePage

Class from `lib/src/database/database_types.dart:177`.

```dart
class DatabasePage<T> {
  const DatabasePage({ required this.items, required this.total, required this.hasMore, this.nextCursor, this.explain, })
  final List<T> items
  final int total
  final bool hasMore
  final String? nextCursor
  final DatabaseQueryExplain? explain
  String toString()
}
```

- `DatabasePage` constructor at line 179
- `items` field at line 188
- `total` field at line 191
- `hasMore` field at line 194
- `nextCursor` field at line 197
- `explain` field at line 200
- `toString` method at line 203

## DatabaseQuery

Class from `lib/src/database/database_types.dart:464`.

```dart
class DatabaseQuery {
  const DatabaseQuery({ required this.collection, this.where = const <WhereFilter>[], this.orderBy = const <OrderBy>[], this.limit, this.offset, this.select, this.startAfter, this.startAt, this.count, this.distinct, this.explain, })
  final String collection
  final List<WhereFilter> where
  final List<OrderBy> orderBy
  final int? limit
  final int? offset
  final List<String>? select
  final String? startAfter
  final String? startAt
  final bool? count
  final String? distinct
  final bool? explain
  Map<String, dynamic> toJson()
}
```

- `DatabaseQuery` constructor at line 466
- `collection` field at line 481
- `where` field at line 484
- `orderBy` field at line 487
- `limit` field at line 490
- `offset` field at line 493
- `select` field at line 496
- `startAfter` field at line 499
- `startAt` field at line 502
- `count` field at line 505
- `distinct` field at line 508
- `explain` field at line 515
- `toJson` method at line 518

## DatabaseQueryExplain

Class from `lib/src/database/database_types.dart:214`.

```dart
class DatabaseQueryExplain {
  const DatabaseQueryExplain({ required this.scanType, required this.estimatedCost, required this.documentsScanned, required this.documentsReturned, required this.planningMs, required this.executionMs, required this.rawPlan, this.indexUsed, this.recommendedIndex, this.warnings = const <String>[], })
  factory DatabaseQueryExplain.fromJson(Map<String, dynamic> json)
  final String scanType
  final double estimatedCost
  final int documentsScanned
  final int documentsReturned
  final double planningMs
  final double executionMs
  final String rawPlan
  final String? indexUsed
  final String? recommendedIndex
  final List<String> warnings
  String toString()
}
```

- `DatabaseQueryExplain` constructor at line 216
- `DatabaseQueryExplain.fromJson` constructor at line 230
- `scanType` field at line 247
- `estimatedCost` field at line 250
- `documentsScanned` field at line 253
- `documentsReturned` field at line 256
- `planningMs` field at line 259
- `executionMs` field at line 262
- `rawPlan` field at line 265
- `indexUsed` field at line 268
- `recommendedIndex` field at line 272
- `warnings` field at line 275
- `toString` method at line 278

## maxBatchOperations

Variable from `lib/src/database/database_types.dart:16`.

```dart
const int maxBatchOperations = 500
```

## serverTimestampSentinel

Variable from `lib/src/database/database_types.dart:19`.

```dart
const String serverTimestampSentinel = '__server_timestamp__'
```
