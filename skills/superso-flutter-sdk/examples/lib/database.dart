import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

typedef TaskDocument = DatabaseDocument<Map<String, dynamic>>;

class Task {
  const Task(this.title, this.done);

  final String title;
  final bool done;

  factory Task.fromData(Map<String, dynamic> data) =>
      Task(data['title'] as String, data['done'] as bool? ?? false);
}

Future<DatabaseCollection> provisionTasks(
  Superso sdk,
  String path,
  String parentPath,
) async {
  final collections = sdk.database.collections;
  final created = await collections.create(
    path: path,
    parentPath: parentPath,
    name: 'Tasks',
  );
  await collections.list(parentPath);
  await collections.get(created.data.path);
  final renamed = await collections.rename(created.data.path, 'Team tasks');
  return renamed.data;
}

Future<ApiResponse<void>> removeTaskCollection(Superso sdk, String path) =>
    sdk.database.collections.delete(path);

Future<Task> taskLifecycle(Superso sdk, String collection) async {
  final documents = sdk.database.documents;
  final created = await documents.create(collection, {
    'title': 'Review draft',
    'done': false,
    'attempts': 0,
    'created_at': serverTimestamp(),
  });
  final reference = DatabaseDocumentReference(collection, created.data.docId);
  final key = parseDocumentReference(reference.path);
  await documents.set(key.collection, key.docId, {
    'title': 'Review draft',
    'done': false,
    'attempts': 0,
  });
  await documents.update(key.collection, key.docId, {
    'attempts': increment(1),
  });
  await documents.patch(key.collection, key.docId, {'done': true});
  final fetched = await documents.get(key.collection, key.docId);
  final exists = await documents.exists(key.collection, key.docId);
  if (!exists) throw StateError('Task is unavailable after the write');
  await documents.delete(key.collection, key.docId);
  await documents.restore(key.collection, key.docId);
  await documents.list(key.collection, limit: 20, offset: 0);
  return Task.fromData(fetched.data.data);
}

Future<DatabasePage<TaskDocument>> queryOpenTasks(
  Superso sdk,
  String collection, {
  String? after,
}) async {
  final query = sdk.database
      .collection(collection)
      .where('done', WhereOperator.equal, false)
      .orderBy('created_at', OrderByDirection.desc)
      .limit(20)
      .select(['title', 'done']);
  if (after != null) query.startAfter(after);
  final result = await query.get();
  return result.data;
}

Future<DatabasePage<TaskDocument>> explainTasks(
  Superso sdk,
  String collection,
  String firstDocId,
) async {
  final request = sdk.database
      .collection(collection)
      .startAt(firstDocId)
      .distinct('done')
      .explain()
      .toQuery();
  final response = await sdk.database.query(request);
  return response.data;
}

Future<({int count, bool exists})> summarizeOpenTasks(
  Superso sdk,
  String collection,
) async {
  final query = sdk.database
      .collection(collection)
      .where('done', WhereOperator.equal, false);
  final count = await query.count();
  final exists = await query.exists();
  return (count: count.data.count, exists: exists.data.exists);
}

Future<DatabaseBatchResult> writeTaskBatch(
  Superso sdk,
  String collection, {
  required String replaceId,
  required String patchId,
  required String removeId,
}) async {
  final result = await sdk.database.batch([
    DatabaseBatchOperation(
      operation: DatabaseBatchOperationType.create,
      collection: collection,
      data: {'title': 'New task', 'done': false},
    ),
    DatabaseBatchOperation(
      operation: DatabaseBatchOperationType.update,
      collection: collection,
      docId: replaceId,
      data: {'title': 'Replace task', 'done': false},
    ),
    DatabaseBatchOperation(
      operation: DatabaseBatchOperationType.patch,
      collection: collection,
      docId: patchId,
      data: {'attempts': increment(1)},
    ),
    DatabaseBatchOperation(
      operation: DatabaseBatchOperationType.delete,
      collection: collection,
      docId: removeId,
    ),
  ]);
  return result.data;
}

Future<DatabaseBatchResult> importTasks(
  Superso sdk,
  String collection,
  String existingDocId,
) async {
  final result = await sdk.database.bulkUpsert(collection, [
    DatabaseBulkUpsertItem(
      docId: existingDocId,
      data: {'title': 'Imported existing task', 'done': false},
    ),
    const DatabaseBulkUpsertItem(
      data: {'title': 'Imported new task', 'done': false},
    ),
  ]);
  return result.data;
}

Future<Task?> findTask(Superso sdk, String collection, String docId) async {
  try {
    final response = await sdk.database.documents.get(collection, docId);
    return Task.fromData(response.data.data);
  } on DocumentNotFoundError {
    return null;
  }
}
