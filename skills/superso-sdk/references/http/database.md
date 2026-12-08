# HTTP routes: database

Read the [domain guide](../database.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| POST | `/database/batch` | `BatchBuilder.commit` | `dist/src/database/batch.js:54` |
| POST | `/database/bulk` | `bulkUpsert` | `dist/src/database/batch.js:74` |
| GET | `/database/collections` | `CollectionsModule.list` | `dist/src/database/collections.js:20` |
| POST | `/database/collections` | `CollectionsModule.create` | `dist/src/database/collections.js:29` |
| GET | `/database/collections/:path` | `CollectionsModule.get` | `dist/src/database/collections.js:33` |
| PATCH | `/database/collections/:path` | `CollectionsModule.rename` | `dist/src/database/collections.js:43` |
| DELETE | `/database/collections/:path` | `CollectionsModule.delete` | `dist/src/database/collections.js:47` |
| POST | `/database/collections/:collection/documents` | `DocumentsModule.create` | `dist/src/database/documents.js:42` |
| PUT | `/database/collections/:collection/documents/:docId` | `DocumentsModule.set` | `dist/src/database/documents.js:49` |
| PATCH | `/database/collections/:collection/documents/:docId` | `DocumentsModule.update` | `dist/src/database/documents.js:53` |
| DELETE | `/database/collections/:collection/documents/:docId` | `DocumentsModule.delete` | `dist/src/database/documents.js:61` |
| POST | `/database/collections/:collection/documents/:docId/restore` | `DocumentsModule.restore` | `dist/src/database/documents.js:74` |
| GET | `/database/collections/:collection/documents/:docId` | `DocumentsModule.get` | `dist/src/database/documents.js:78` |
| POST | `/database/exists` | `DocumentsModule.exists` | `dist/src/database/documents.js:90` |
| GET | `/database/collections/:collection/documents` | `DocumentsModule.list` | `dist/src/database/documents.js:100` |
| POST | `/database/query` | `executeQuery` | `dist/src/database/queries.js:11` |
| POST | `/database/count` | `executeCount` | `dist/src/database/queries.js:32` |
| POST | `/database/exists` | `executeExists` | `dist/src/database/queries.js:47` |
