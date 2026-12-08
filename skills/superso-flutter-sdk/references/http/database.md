# HTTP routes for database

[Domain behavior and usage](../database.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/database.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `CollectionsModule.list` | `GET /database/collections` | `List<DatabaseCollection>` | `lib/src/database/database_module.dart:80` |
| `CollectionsModule.create` | `POST /database/collections` | `DatabaseCollection` | `lib/src/database/database_module.dart:103` |
| `CollectionsModule.get` | `GET /database/collections/:path` | `DatabaseCollection` | `lib/src/database/database_module.dart:118` |
| `CollectionsModule.rename` | `PATCH /database/collections/:path` | `DatabaseCollection` | `lib/src/database/database_module.dart:132` |
| `CollectionsModule.delete` | `DELETE /database/collections/:path` | `void` | `lib/src/database/database_module.dart:144` |
| `DocumentsModule.create` | `POST /database/collections/:collection/documents` | `DatabaseDocument<Map<String, dynamic>>` | `lib/src/database/database_module.dart:191` |
| `DocumentsModule.set` | `PUT /database/collections/:collection/documents/:docId` | `DatabaseDocument<Map<String, dynamic>>` | `lib/src/database/database_module.dart:209` |
| `DocumentsModule.update` | `PATCH /database/collections/:collection/documents/:docId` | `DatabaseDocument<Map<String, dynamic>>` | `lib/src/database/database_module.dart:225` |
| `DocumentsModule.delete` | `DELETE /database/collections/:collection/documents/:docId` | `void` | `lib/src/database/database_module.dart:245` |
| `DocumentsModule.restore` | `POST /database/collections/:collection/documents/:docId/restore` | `DatabaseDocument<Map<String, dynamic>>` | `lib/src/database/database_module.dart:256` |
| `DocumentsModule.get` | `GET /database/collections/:collection/documents/:docId` | `DatabaseDocument<Map<String, dynamic>>` | `lib/src/database/database_module.dart:269` |
| `DocumentsModule.exists` | `POST /database/exists` | `Map<String, dynamic>` | `lib/src/database/database_module.dart:283` |
| `DocumentsModule.list` | `GET /database/collections/:collection/documents` | `DatabasePage<DatabaseDocument<Map<String, dynamic>>>` | `lib/src/database/database_module.dart:301` |
| `QueryBuilder.get` | `POST /database/query` | `DatabasePage<DatabaseDocument<Map<String, dynamic>>>` | `lib/src/database/database_module.dart:463` |
| `QueryBuilder.count` | `POST /database/count` | `DatabaseCountResult` | `lib/src/database/database_module.dart:477` |
| `QueryBuilder.exists` | `POST /database/exists` | `DatabaseExistsResult` | `lib/src/database/database_module.dart:494` |
| `DatabaseModule.query` | `POST /database/query` | `DatabasePage<DatabaseDocument<Map<String, dynamic>>>` | `lib/src/database/database_module.dart:548` |
| `DatabaseModule.batch` | `POST /database/batch` | `DatabaseBatchResult` | `lib/src/database/database_module.dart:577` |
| `DatabaseModule.bulkUpsert` | `POST /database/bulk` | `DatabaseBatchResult` | `lib/src/database/database_module.dart:596` |
