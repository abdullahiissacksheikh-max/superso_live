# database_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## CollectionsModule

Class from `lib/src/database/database_module.dart:70`.

```dart
class CollectionsModule {
  const CollectionsModule(this._client)
  Future<ApiResponse<List<DatabaseCollection>>> list([String? parentPath])
  Future<ApiResponse<DatabaseCollection>> create({ required String path, String? name, String? parentPath, })
  Future<ApiResponse<DatabaseCollection>> get(String path)
  Future<ApiResponse<DatabaseCollection>> rename( String path, String newName, )
  Future<ApiResponse<void>> delete(String path)
}
```

- `CollectionsModule` constructor at line 72
- `list` method at line 78
- `create` method at line 97
- `get` method at line 116
- `rename` method at line 127
- `delete` method at line 142

## DatabaseModule

Class from `lib/src/database/database_module.dart:522`.

```dart
class DatabaseModule implements SdkModule {
  DatabaseModule(this.client)
  final SupersoHttpClient client
  final CollectionsModule collections
  final DocumentsModule documents
  QueryBuilder collection(String collection)
  Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>> query(DatabaseQuery query)
  Future<ApiResponse<DatabaseBatchResult>> batch( List<DatabaseBatchOperation> operations, )
  Future<ApiResponse<DatabaseBatchResult>> bulkUpsert( String collection, List<DatabaseBulkUpsertItem> items, )
}
```

- `DatabaseModule` constructor at line 524
- `client` field at line 529
- `collections` field at line 532
- `documents` field at line 535
- `collection` method at line 538
- `query` method at line 545
- `batch` method at line 566
- `bulkUpsert` method at line 591

## DocumentsModule

Class from `lib/src/database/database_module.dart:175`.

```dart
class DocumentsModule {
  const DocumentsModule(this._client)
  Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> create( String collection, Map<String, dynamic> data, { String? docId, })
  Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> set( String collection, String docId, Map<String, dynamic> data, )
  Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> update( String collection, String docId, Map<String, dynamic> data, )
  Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> patch( String collection, String docId, Map<String, dynamic> data, )
  Future<ApiResponse<void>> delete(String collection, String docId)
  Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> restore( String collection, String docId, )
  Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> get( String collection, String docId, )
  Future<bool> exists(String collection, String docId)
  Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>> list( String collection, { int? limit, int? offset, })
}
```

- `DocumentsModule` constructor at line 177
- `create` method at line 185
- `set` method at line 203
- `update` method at line 219
- `patch` method at line 234
- `delete` method at line 243
- `restore` method at line 251
- `get` method at line 264
- `exists` method at line 281
- `list` method at line 294

## QueryBuilder

Class from `lib/src/database/database_module.dart:362`.

```dart
class QueryBuilder {
  QueryBuilder(this._client, this._collection)
  QueryBuilder where( String field, WhereOperator op, [ Object? value, Object? value2, ])
  QueryBuilder orderBy( String field, [ OrderByDirection direction = OrderByDirection.asc, ])
  QueryBuilder limit(int n)
  QueryBuilder offset(int n)
  QueryBuilder select(List<String> fields)
  QueryBuilder startAfter(String docId)
  QueryBuilder startAt(String docId)
  QueryBuilder distinct(String field)
  QueryBuilder explain()
  DatabaseQuery toQuery()
  Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>> get()
  Future<ApiResponse<DatabaseCountResult>> count()
  Future<ApiResponse<DatabaseExistsResult>> exists()
}
```

- `QueryBuilder` constructor at line 364
- `where` method at line 381
- `orderBy` method at line 392
- `limit` method at line 401
- `offset` method at line 407
- `select` method at line 413
- `startAfter` method at line 419
- `startAt` method at line 425
- `distinct` method at line 431
- `explain` method at line 440
- `toQuery` method at line 446
- `get` method at line 460
- `count` method at line 475
- `exists` method at line 491

## increment

Function from `lib/src/database/database_module.dart:46`.

```dart
Map<String, dynamic> increment(num n)
```

## parseDocumentReference

Function from `lib/src/database/database_module.dart:52`.

```dart
DatabaseDocumentReference parseDocumentReference(String path)
```

## rawData

Function from `lib/src/database/database_module.dart:19`.

```dart
Map<String, dynamic> rawData(Map<String, dynamic> data)
```

## serverTimestamp

Function from `lib/src/database/database_module.dart:35`.

```dart
String serverTimestamp()
```

## toPage

Function from `lib/src/database/database_module.dart:330`.

```dart
DatabasePage<DatabaseDocument<Map<String, dynamic>>> toPage(
  Map<String, dynamic> raw,
)
```
