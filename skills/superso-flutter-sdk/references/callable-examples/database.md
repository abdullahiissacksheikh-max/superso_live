# database callable examples

## CollectionLimitReachedError.CollectionLimitReachedError

Published `lib/src/database/database_errors.dart:119`; [CollectionLimitReachedError.CollectionLimitReachedError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CollectionLimitReachedError(message, details);
```

## CollectionNotFoundError.CollectionNotFoundError

Published `lib/src/database/database_errors.dart:36`; [CollectionNotFoundError.CollectionNotFoundError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CollectionNotFoundError(message, details);
```

## CollectionsModule.CollectionsModule

Published `lib/src/database/database_module.dart:72`; [CollectionsModule.CollectionsModule declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CollectionsModule(_client);
```

## CollectionsModule.list

Published `lib/src/database/database_module.dart:78`; [CollectionsModule.list declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list(parentPath);
```

## CollectionsModule.create

Published `lib/src/database/database_module.dart:97`; [CollectionsModule.create declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.create(path: path, name: name, parentPath: parentPath);
```

## CollectionsModule.get

Published `lib/src/database/database_module.dart:116`; [CollectionsModule.get declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(path);
```

## CollectionsModule.rename

Published `lib/src/database/database_module.dart:127`; [CollectionsModule.rename declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.rename(path, newName);
```

## CollectionsModule.delete

Published `lib/src/database/database_module.dart:142`; [CollectionsModule.delete declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.delete(path);
```

## DatabaseBatchOperation.DatabaseBatchOperation

Published `lib/src/database/database_types.dart:411`; [DatabaseBatchOperation.DatabaseBatchOperation declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseBatchOperation(operation: operation, collection: collection, docId: docId, data: data);
```

## DatabaseBatchOperation.toJson

Published `lib/src/database/database_types.dart:432`; [DatabaseBatchOperation.toJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## DatabaseBatchOperationType.DatabaseBatchOperationType

Published `lib/src/database/database_types.dart:401`; [DatabaseBatchOperationType.DatabaseBatchOperationType declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseBatchOperationType(wireValue);
```

## DatabaseBatchResult.DatabaseBatchResult

Published `lib/src/database/database_types.dart:357`; [DatabaseBatchResult.DatabaseBatchResult declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseBatchResult(succeeded: succeeded, failed: failed, errors: errors);
```

## DatabaseBatchResult.DatabaseBatchResult.fromJson

Published `lib/src/database/database_types.dart:364`; [DatabaseBatchResult.DatabaseBatchResult.fromJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseBatchResult.fromJson(json);
```

## DatabaseBatchResult.toString

Published `lib/src/database/database_types.dart:383`; [DatabaseBatchResult.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseBulkUpsertItem.DatabaseBulkUpsertItem

Published `lib/src/database/database_types.dart:444`; [DatabaseBulkUpsertItem.DatabaseBulkUpsertItem declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseBulkUpsertItem(data: data, docId: docId);
```

## DatabaseBulkUpsertItem.toJson

Published `lib/src/database/database_types.dart:453`; [DatabaseBulkUpsertItem.toJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## DatabaseCollection.DatabaseCollection

Published `lib/src/database/database_types.dart:25`; [DatabaseCollection.DatabaseCollection declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseCollection(id: id, path: path, name: name, documentCount: documentCount, sizeBytes: sizeBytes, createdAt: createdAt, updatedAt: updatedAt, parentPath: parentPath);
```

## DatabaseCollection.DatabaseCollection.fromJson

Published `lib/src/database/database_types.dart:37`; [DatabaseCollection.DatabaseCollection.fromJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseCollection.fromJson(json);
```

## DatabaseCollection.toString

Published `lib/src/database/database_types.dart:74`; [DatabaseCollection.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseCountResult.DatabaseCountResult

Published `lib/src/database/database_types.dart:286`; [DatabaseCountResult.DatabaseCountResult declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseCountResult(count: count, total: total, collection: collection, executionMs: executionMs);
```

## DatabaseCountResult.DatabaseCountResult.fromJson

Published `lib/src/database/database_types.dart:294`; [DatabaseCountResult.DatabaseCountResult.fromJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseCountResult.fromJson(json);
```

## DatabaseCountResult.toString

Published `lib/src/database/database_types.dart:315`; [DatabaseCountResult.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseDocument.DatabaseDocument

Published `lib/src/database/database_types.dart:101`; [DatabaseDocument.DatabaseDocument declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseDocument(id: id, docId: docId, collection: collection, path: path, data: data, version: version, sizeBytes: sizeBytes, createdAt: createdAt, updatedAt: updatedAt, createdBy: createdBy, updatedBy: updatedBy);
```

## DatabaseDocument.DatabaseDocument.fromJson

Published `lib/src/database/database_types.dart:116`; [DatabaseDocument.DatabaseDocument.fromJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseDocument.fromJson(json, fromData);
```

## DatabaseDocument.toString

Published `lib/src/database/database_types.dart:170`; [DatabaseDocument.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseDocumentReference.DatabaseDocumentReference

Published `lib/src/database/database_types.dart:544`; [DatabaseDocumentReference.DatabaseDocumentReference declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseDocumentReference(collection, docId);
```

## DatabaseDocumentReference.==

Published `lib/src/database/database_types.dart:557`; [DatabaseDocumentReference.== declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver == other;
```

## DatabaseDocumentReference.hashCode

Published `lib/src/database/database_types.dart:562`; [DatabaseDocumentReference.hashCode declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.hashCode;
```

## DatabaseDocumentReference.toString

Published `lib/src/database/database_types.dart:565`; [DatabaseDocumentReference.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseError.DatabaseError

Published `lib/src/database/database_errors.dart:20`; [DatabaseError.DatabaseError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseError(message, errorCode: errorCode, status: status, details: details);
```

## DatabaseExistsResult.DatabaseExistsResult

Published `lib/src/database/database_types.dart:326`; [DatabaseExistsResult.DatabaseExistsResult declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseExistsResult(exists: exists, collection: collection, executionMs: executionMs);
```

## DatabaseExistsResult.DatabaseExistsResult.fromJson

Published `lib/src/database/database_types.dart:333`; [DatabaseExistsResult.DatabaseExistsResult.fromJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseExistsResult.fromJson(json);
```

## DatabaseExistsResult.toString

Published `lib/src/database/database_types.dart:350`; [DatabaseExistsResult.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseModule.DatabaseModule

Published `lib/src/database/database_module.dart:524`; [DatabaseModule.DatabaseModule declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseModule(client);
```

## DatabaseModule.collection

Published `lib/src/database/database_module.dart:538`; [DatabaseModule.collection declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.collection(collection);
```

## DatabaseModule.query

Published `lib/src/database/database_module.dart:545`; [DatabaseModule.query declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.query(query);
```

## DatabaseModule.batch

Published `lib/src/database/database_module.dart:566`; [DatabaseModule.batch declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.batch(operations);
```

## DatabaseModule.bulkUpsert

Published `lib/src/database/database_module.dart:591`; [DatabaseModule.bulkUpsert declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.bulkUpsert(collection, items);
```

## DatabasePage.DatabasePage

Published `lib/src/database/database_types.dart:179`; [DatabasePage.DatabasePage declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabasePage(items: items, total: total, hasMore: hasMore, nextCursor: nextCursor, explain: explain);
```

## DatabasePage.toString

Published `lib/src/database/database_types.dart:203`; [DatabasePage.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseQuery.DatabaseQuery

Published `lib/src/database/database_types.dart:466`; [DatabaseQuery.DatabaseQuery declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseQuery(collection: collection, where: where, orderBy: orderBy, limit: limit, offset: offset, select: select, startAfter: startAfter, startAt: startAt, count: count, distinct: distinct, explain: explain);
```

## DatabaseQuery.toJson

Published `lib/src/database/database_types.dart:518`; [DatabaseQuery.toJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## DatabaseQueryExplain.DatabaseQueryExplain

Published `lib/src/database/database_types.dart:216`; [DatabaseQueryExplain.DatabaseQueryExplain declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseQueryExplain(scanType: scanType, estimatedCost: estimatedCost, documentsScanned: documentsScanned, documentsReturned: documentsReturned, planningMs: planningMs, executionMs: executionMs, rawPlan: rawPlan, indexUsed: indexUsed, recommendedIndex: recommendedIndex, warnings: warnings);
```

## DatabaseQueryExplain.DatabaseQueryExplain.fromJson

Published `lib/src/database/database_types.dart:230`; [DatabaseQueryExplain.DatabaseQueryExplain.fromJson declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseQueryExplain.fromJson(json);
```

## DatabaseQueryExplain.toString

Published `lib/src/database/database_types.dart:278`; [DatabaseQueryExplain.toString declaration](../api/database/database_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DocumentNotFoundError.DocumentNotFoundError

Published `lib/src/database/database_errors.dart:53`; [DocumentNotFoundError.DocumentNotFoundError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DocumentNotFoundError(message, details);
```

## DocumentsModule.DocumentsModule

Published `lib/src/database/database_module.dart:177`; [DocumentsModule.DocumentsModule declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DocumentsModule(_client);
```

## DocumentsModule.create

Published `lib/src/database/database_module.dart:185`; [DocumentsModule.create declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.create(collection, data, docId: docId);
```

## DocumentsModule.set

Published `lib/src/database/database_module.dart:203`; [DocumentsModule.set declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.set(collection, docId, data);
```

## DocumentsModule.update

Published `lib/src/database/database_module.dart:219`; [DocumentsModule.update declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.update(collection, docId, data);
```

## DocumentsModule.patch

Published `lib/src/database/database_module.dart:234`; [DocumentsModule.patch declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.patch(collection, docId, data);
```

## DocumentsModule.delete

Published `lib/src/database/database_module.dart:243`; [DocumentsModule.delete declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.delete(collection, docId);
```

## DocumentsModule.restore

Published `lib/src/database/database_module.dart:251`; [DocumentsModule.restore declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.restore(collection, docId);
```

## DocumentsModule.get

Published `lib/src/database/database_module.dart:264`; [DocumentsModule.get declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(collection, docId);
```

## DocumentsModule.exists

Published `lib/src/database/database_module.dart:281`; [DocumentsModule.exists declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.exists(collection, docId);
```

## DocumentsModule.list

Published `lib/src/database/database_module.dart:294`; [DocumentsModule.list declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list(collection, limit: limit, offset: offset);
```

## IndexRequiredError.IndexRequiredError

Published `lib/src/database/database_errors.dart:139`; [IndexRequiredError.IndexRequiredError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
IndexRequiredError(message, details);
```

## OrderBy.OrderBy

Published `lib/src/database/database_filters.dart:152`; [OrderBy.OrderBy declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
OrderBy(field, direction);
```

## OrderBy.toJson

Published `lib/src/database/database_filters.dart:161`; [OrderBy.toJson declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## OrderBy.toString

Published `lib/src/database/database_filters.dart:167`; [OrderBy.toString declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## OrderByDirection.OrderByDirection

Published `lib/src/database/database_filters.dart:142`; [OrderByDirection.OrderByDirection declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
OrderByDirection(wireValue);
```

## PermissionDeniedError.PermissionDeniedError

Published `lib/src/database/database_errors.dart:68`; [PermissionDeniedError.PermissionDeniedError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PermissionDeniedError(message, details);
```

## QueryBuilder.QueryBuilder

Published `lib/src/database/database_module.dart:364`; [QueryBuilder.QueryBuilder declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
QueryBuilder(_client, _collection);
```

## QueryBuilder.where

Published `lib/src/database/database_module.dart:381`; [QueryBuilder.where declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.where(field, op, value, value2);
```

## QueryBuilder.orderBy

Published `lib/src/database/database_module.dart:392`; [QueryBuilder.orderBy declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.orderBy(field, direction);
```

## QueryBuilder.limit

Published `lib/src/database/database_module.dart:401`; [QueryBuilder.limit declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.limit(n);
```

## QueryBuilder.offset

Published `lib/src/database/database_module.dart:407`; [QueryBuilder.offset declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.offset(n);
```

## QueryBuilder.select

Published `lib/src/database/database_module.dart:413`; [QueryBuilder.select declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.select(fields);
```

## QueryBuilder.startAfter

Published `lib/src/database/database_module.dart:419`; [QueryBuilder.startAfter declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.startAfter(docId);
```

## QueryBuilder.startAt

Published `lib/src/database/database_module.dart:425`; [QueryBuilder.startAt declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.startAt(docId);
```

## QueryBuilder.distinct

Published `lib/src/database/database_module.dart:431`; [QueryBuilder.distinct declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.distinct(field);
```

## QueryBuilder.explain

Published `lib/src/database/database_module.dart:440`; [QueryBuilder.explain declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.explain();
```

## QueryBuilder.toQuery

Published `lib/src/database/database_module.dart:446`; [QueryBuilder.toQuery declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toQuery();
```

## QueryBuilder.get

Published `lib/src/database/database_module.dart:460`; [QueryBuilder.get declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get();
```

## QueryBuilder.count

Published `lib/src/database/database_module.dart:475`; [QueryBuilder.count declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.count();
```

## QueryBuilder.exists

Published `lib/src/database/database_module.dart:491`; [QueryBuilder.exists declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.exists();
```

## QueryPatternInvalidError.QueryPatternInvalidError

Published `lib/src/database/database_errors.dart:104`; [QueryPatternInvalidError.QueryPatternInvalidError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
QueryPatternInvalidError(message, details);
```

## ReservedFieldConflictError.ReservedFieldConflictError

Published `lib/src/database/database_errors.dart:89`; [ReservedFieldConflictError.ReservedFieldConflictError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ReservedFieldConflictError(message, details);
```

## WhereFilter.WhereFilter

Published `lib/src/database/database_filters.dart:108`; [WhereFilter.WhereFilter declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
WhereFilter(field, op, value, value2);
```

## WhereFilter.toJson

Published `lib/src/database/database_filters.dart:123`; [WhereFilter.toJson declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## WhereFilter.toString

Published `lib/src/database/database_filters.dart:131`; [WhereFilter.toString declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## WhereOperator.WhereOperator

Published `lib/src/database/database_filters.dart:95`; [WhereOperator.WhereOperator declaration](../api/database/database_filters.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
WhereOperator(wireValue);
```

## increment

Published `lib/src/database/database_module.dart:46`; [increment declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
increment(n);
```

## mapDatabaseError

Published `lib/src/database/database_errors.dart:157`; [mapDatabaseError declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
mapDatabaseError(error);
```

## parseDocumentReference

Published `lib/src/database/database_module.dart:52`; [parseDocumentReference declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
parseDocumentReference(path);
```

## rawData

Published `lib/src/database/database_module.dart:19`; [rawData declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
rawData(data);
```

## serverTimestamp

Published `lib/src/database/database_module.dart:35`; [serverTimestamp declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
serverTimestamp();
```

## toPage

Published `lib/src/database/database_module.dart:330`; [toPage declaration](../api/database/database_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
toPage(raw);
```

## withDatabaseErrors

Published `lib/src/database/database_errors.dart:201`; [withDatabaseErrors declaration](../api/database/database_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
withDatabaseErrors(operation);
```
