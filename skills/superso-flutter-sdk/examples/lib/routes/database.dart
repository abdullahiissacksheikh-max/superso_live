// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// POST /database/collections
Future<ApiResponse<DatabaseCollection>> collectionsModuleCreate(
  CollectionsModule receiver, {
  required String path,
  String? name,
  String? parentPath,
}) =>
    receiver.create(path: path, name: name, parentPath: parentPath);

/// DELETE /database/collections/:path
Future<ApiResponse<void>> collectionsModuleDelete(
        CollectionsModule receiver, String path) =>
    receiver.delete(path);

/// GET /database/collections/:path
Future<ApiResponse<DatabaseCollection>> collectionsModuleGet(
        CollectionsModule receiver, String path) =>
    receiver.get(path);

/// GET /database/collections
Future<ApiResponse<List<DatabaseCollection>>> collectionsModuleList(
        CollectionsModule receiver,
        [String? parentPath]) =>
    receiver.list(parentPath);

/// PATCH /database/collections/:path
Future<ApiResponse<DatabaseCollection>> collectionsModuleRename(
  CollectionsModule receiver,
  String path,
  String newName,
) =>
    receiver.rename(path, newName);

/// POST /database/batch
Future<ApiResponse<DatabaseBatchResult>> databaseModuleBatch(
  DatabaseModule receiver,
  List<DatabaseBatchOperation> operations,
) =>
    receiver.batch(operations);

/// POST /database/bulk
Future<ApiResponse<DatabaseBatchResult>> databaseModuleBulkUpsert(
  DatabaseModule receiver,
  String collection,
  List<DatabaseBulkUpsertItem> items,
) =>
    receiver.bulkUpsert(collection, items);

/// POST /database/query
Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>>
    databaseModuleQuery(DatabaseModule receiver, DatabaseQuery query) =>
        receiver.query(query);

/// POST /database/collections/:collection/documents
Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>>
    documentsModuleCreate(
  DocumentsModule receiver,
  String collection,
  Map<String, dynamic> data, {
  String? docId,
}) =>
        receiver.create(collection, data, docId: docId);

/// DELETE /database/collections/:collection/documents/:docId
Future<ApiResponse<void>> documentsModuleDelete(
        DocumentsModule receiver, String collection, String docId) =>
    receiver.delete(collection, docId);

/// POST /database/exists
Future<bool> documentsModuleExists(
        DocumentsModule receiver, String collection, String docId) =>
    receiver.exists(collection, docId);

/// GET /database/collections/:collection/documents/:docId
Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> documentsModuleGet(
  DocumentsModule receiver,
  String collection,
  String docId,
) =>
    receiver.get(collection, docId);

/// GET /database/collections/:collection/documents
Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>>
    documentsModuleList(
  DocumentsModule receiver,
  String collection, {
  int? limit,
  int? offset,
}) =>
        receiver.list(collection, limit: limit, offset: offset);

/// POST /database/collections/:collection/documents/:docId/restore
Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>>
    documentsModuleRestore(
  DocumentsModule receiver,
  String collection,
  String docId,
) =>
        receiver.restore(collection, docId);

/// PUT /database/collections/:collection/documents/:docId
Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>> documentsModuleSet(
  DocumentsModule receiver,
  String collection,
  String docId,
  Map<String, dynamic> data,
) =>
    receiver.set(collection, docId, data);

/// PATCH /database/collections/:collection/documents/:docId
Future<ApiResponse<DatabaseDocument<Map<String, dynamic>>>>
    documentsModuleUpdate(
  DocumentsModule receiver,
  String collection,
  String docId,
  Map<String, dynamic> data,
) =>
        receiver.update(collection, docId, data);

/// POST /database/count
Future<ApiResponse<DatabaseCountResult>> queryBuilderCount(
        QueryBuilder receiver) =>
    receiver.count();

/// POST /database/exists
Future<ApiResponse<DatabaseExistsResult>> queryBuilderExists(
        QueryBuilder receiver) =>
    receiver.exists();

/// POST /database/query
Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>>
    queryBuilderGet(QueryBuilder receiver) => receiver.get();
