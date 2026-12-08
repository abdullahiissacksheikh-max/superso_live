# Database · superso_flutter_sdk 0.5.1

Access the module through `Superso(baseUrl: ..., apiKey: ...).database`. Import from `package:superso_flutter_sdk/superso_flutter_sdk.dart`. The [Dart examples](../examples/lib/database.dart) show collection and document lifecycle, typed decoding, raw and fluent queries, batch writes, and bulk upserts. The [mock tests](../examples/test/database_test.dart) verify HTTP requests and decoded results.

## HTTP and identity

Database paths below append to the configured base, which normally includes `/v1` when the API is versioned. The shared client sends the configured `x-api-key` and optional user token in `Authorization: Bearer …`. It serializes bodies as JSON and omits null query parameters. The module does not declare per-operation credential scopes. It uses the default shared timeout of 30 seconds per attempt until response headers, and the configured retry policy. By default eligible GET, PUT, and DELETE calls can retry transport errors and configured statuses (408, 429, 500, 502, 503, 504), up to three attempts. POST and PATCH do not retry under that policy. Use `RetryPolicy.none` for single-attempt fixtures. The high-level database methods take no per-call `RequestOptions` or `CancelToken`. Evidence is in `lib/src/client/superso_http_client.dart:181–317`, `lib/src/config/superso_config.dart:111–150`, and `lib/src/database/database_module.dart`.

Use the returned `DatabaseDocument.docId` (`doc_id` on the wire) for document operations. The record's separate `id` identifies the internal row. Leave `docId` unset on create to let the service assign one. For nested collections, pass the logical path as one string, for example `users/alice/tasks`. The client encodes the entire path as a single segment (`users%2Falice%2Ftasks`) and also encodes document IDs. Supply raw identifiers and let the SDK encode them. The request bodies carry logical names and IDs without URL encoding. Evidence is in `database_module.dart:185–199,281–322`, `database_types.dart:74–132`, and `lib/src/utils/url.dart`.

## Collections and documents

`R<T>` denotes `Future<ApiResponse<T>>`. `D` is `DatabaseDocument<Map<String, dynamic>>`, `Page` is `DatabasePage<D>`, and `Data` is `Map<String, dynamic>`. Below, source line references are to `lib/src/database/database_module.dart`.

| Operation on `database.collections` | HTTP | Input and result | Source lines |
|---|---|---|---|
| `list([String? parentPath]): R<List<DatabaseCollection>>` | GET `/database/collections` | Optional `parent_path` query value. Decodes collection maps and skips nonmap list entries. | 78–91 |
| `create({required String path, String? name, String? parentPath}): R<DatabaseCollection>` | POST `/database/collections` | Sends `path`, optional `name` and `parent_path`. | 97–112 |
| `get(String path): R<DatabaseCollection>` | GET `/database/collections/{path}` | Returns collection metadata. | 116–122 |
| `rename(String path, String newName): R<DatabaseCollection>` | PATCH `/database/collections/{path}` | Sends `{ "new_name": newName }`. | 127–137 |
| `delete(String path): R<void>` | DELETE `/database/collections/{path}` | Deletes a collection and its documents per the shipped source comment. No request body. | 140–148 |

| Operation on `database.documents` | HTTP | Input and result | Source lines |
|---|---|---|---|
| `create(String collection, Data data, {String? docId}): R<D>` | POST `/database/collections/{collection}/documents` | Sends `data` and optional `doc_id`. | 185–199 |
| `set(String collection, String docId, Data data): R<D>` | PUT `/database/collections/{collection}/documents/{docId}` | Sends `{ "data": data }` for full replacement. | 203–214 |
| `update(String collection, String docId, Data data): R<D>` | PATCH `/database/collections/{collection}/documents/{docId}` | Sends `{ "data": data }` for partial merge. | 219–230 |
| `patch(String collection, String docId, Data data): R<D>` | Same PATCH | Delegates to `update`. | 234–239 |
| `delete(String collection, String docId): R<void>` | DELETE `/database/collections/{collection}/documents/{docId}` | Soft delete with no body. | 241–246 |
| `restore(String collection, String docId): R<D>` | POST `/database/collections/{collection}/documents/{docId}/restore` | Restore with no body. | 249–260 |
| `get(String collection, String docId): R<D>` | GET `/database/collections/{collection}/documents/{docId}` | Returns a single document record. | 264–273 |
| `exists(String collection, String docId): Future<bool>` | POST `/database/exists` | Sends `collection` and `doc_id`. Returns the boolean from the payload and defaults to false if absent. | 281–290 |
| `list(String collection, {int? limit, int? offset}): R<Page>` | GET `/database/collections/{collection}/documents` | Optional query `limit` and `offset`. Applies `toPage`. | 294–309 |

`DatabaseDocument<T>.fromJson(Map<String, dynamic> json, T Function(Map<String, dynamic>) dataDecoder)` supports custom data decoding. High-level methods always return documents with a raw JSON map in `data`; map the returned document's `data` into your model when using those methods. The document metadata includes `id`, `docId`, `collection`, `path`, `version`, `sizeBytes`, `createdAt`, `updatedAt`, and nullable `createdBy` and `updatedBy`. Date fields are strings. `DatabaseCollection` carries `id`, `path`, `name`, `documentCount`, `sizeBytes`, `createdAt`, `updatedAt`, and nullable `parentPath`. See `database_types.dart:23–167`.

## Queries and pagination

| Operation | HTTP | Wire data and result |
|---|---|---|
| `database.query(DatabaseQuery query): R<Page>`, `QueryBuilder.get(): R<Page>` | POST `/database/query` | Sends `query.toJson()` and decodes through `toPage`. |
| `QueryBuilder.count(): R<DatabaseCountResult>` | POST `/database/count` | Sends the complete accumulated query JSON. Returns `count`, `total`, `collection`, and `executionMs`. |
| `QueryBuilder.exists(): R<DatabaseExistsResult>` | POST `/database/exists` | Sends the complete query JSON with `limit` overridden to 1. Returns `exists`, `collection`, and nullable `executionMs`. |

Create a builder with `database.collection(String collection): QueryBuilder`. Its mutators return the same builder. `where(String field, WhereOperator op, [Object? value, Object? value2])` appends a filter. `orderBy(String field, [OrderByDirection direction = OrderByDirection.asc])` appends a sort. The other mutators are `limit(int)`, `offset(int)`, `select(List<String>)`, `startAfter(String)`, `startAt(String)`, `distinct(String)`, and `explain()`. Offset pagination uses `limit` and `offset`. For cursor-based flows, inspect `page.nextCursor` and use `startAfter` when advancing with that cursor. Use fresh builders for independent queries. Calling both cursor setters on one builder retains both values in the request. `toQuery(): DatabaseQuery` copies the filter and sort lists into unmodifiable lists and retains the supplied select list reference. Evidence is in `database_module.dart:362–501`.

`DatabaseQuery` requires `collection` and allows optional `where`, `orderBy`, `limit`, `offset`, `select`, `startAfter`, `startAt`, `count`, `distinct`, and `explain`. It emits `order_by`, `start_after`, and `start_at` for camelCase fields and omits null optionals and empty filter/sort lists. The raw `count` flag serializes, but the query result decoder returns a page and drops a raw `count` field. Use the dedicated builder count method to read a count. The page decoder reads `documents` → `items`, `total` (fallback to decoded length), `has_more` → `hasMore` (default false), `next_cursor` → `nextCursor`, and object `explain` → `DatabaseQueryExplain`. It drops other raw result fields. Set explain for diagnostics and inspect the optional `page.explain` model. Evidence is in `database_types.dart:177–347,464–530` and `database_module.dart:330–346,459–501,545–555`.

`WhereFilter(field, op, [value, value2])` serializes to `field`, `op.wireValue`, and any non-null `value` and `value2`. Use both values for `between` and use the presence/null operators without a value. `OrderBy(field, [direction])` emits `field` and `direction.wireValue`. Exact `WhereOperator` names and wire values from `database_filters.dart`:

| Dart | Wire | Dart | Wire |
|---|---|---|---|
| `equal` | `==` | `notEqual` | `!=` |
| `lessThan` | `<` | `lessThanOrEqual` | `<=` |
| `greaterThan` | `>` | `greaterThanOrEqual` | `>=` |
| `whereIn` | `in` | `notIn` | `not_in` |
| `between` | `between` | `contains` | `contains` |
| `startsWith` | `starts_with` | `endsWith` | `ends_with` |
| `arrayContains` | `array_contains` | `arrayContainsAny` | `array_contains_any` |
| `exists` | `exists` | `notExists` | `not_exists` |
| `isNull` | `is_null` | `isNotNull` | `is_not_null` |
| `matchesRegex` | `matches_regex` | `textSearch` | `text_search` |
| `hasKey` | `has_key` | `hasValue` | `has_value` |
| `jsonPath` | `json_path` | | |

## Batch writes and errors

- `database.batch(List<DatabaseBatchOperation> operations): R<DatabaseBatchResult>` posts `{ "operations": [...] }` to `/database/batch`. Each operation requires an enum value (`create`, `update`, `patch`, or `delete`) and a collection string, and optionally serializes `doc_id` and `data`. The operation meanings are create, full replacement, merge, and soft delete. An over-500 list synchronously throws `ValidationError` before a request is made. An empty list is sent as supplied.
- `database.bulkUpsert(String collection, List<DatabaseBulkUpsertItem> items): R<DatabaseBatchResult>` posts `{ "collection": collection, "documents": [...] }` to `/database/bulk`. Each item requires a `data` map and supports optional `doc_id`. The Dart method does not locally validate list size.
- Inspect `DatabaseBatchResult.succeeded`, `failed`, and `errors` even after successful transport. The shipped comments describe independent application of batch operations. The Dart API exposes no rollback or transaction method.

All database HTTP calls apply `withDatabaseErrors<T>(Future<T> Function() operation)`. Its mapper reads `details.error.code` and nested message when `details.error` is a map, or flat `details.code` otherwise. Mapped errors retain details. Unknown codes preserve the shared `SupersoError`. Values outside that hierarchy become `DatabaseError`. Read the error's inherited `code`, `status`, and `details`. See `database_errors.dart`.

| Wire code | Dart type |
|---|---|
| `COLLECTION_NOT_FOUND` | `CollectionNotFoundError` |
| `DOCUMENT_NOT_FOUND` | `DocumentNotFoundError` |
| `ACCESS_DENIED` or `FORBIDDEN` | `PermissionDeniedError` with code `ACCESS_DENIED` |
| `RESERVED_FIELD_CONFLICT` | `ReservedFieldConflictError` |
| `QUERY_PATTERN_INVALID` | `QueryPatternInvalidError` |
| `COLLECTION_LIMIT_REACHED` | `CollectionLimitReachedError` |
| `INDEX_REQUIRED` | `IndexRequiredError`. The source comments describe an index suggestion in the message. |

Keep the documented identity fields (`id`, `doc_id`, `collection`, `path`, `project_id`, `version`, `size_bytes`, `created_by`, `updated_by`, `is_deleted`) outside the application data map. The shipped comments allow application timestamp fields `created_at`, `updated_at`, and `deleted_at` inside `data`. These rules are not locally enforced.

## Local helpers and realtime

- `rawData(Map<String, dynamic> data)` returns the map unchanged. `toPage(Map<String, dynamic> raw)` implements the page normalization above.
- `serverTimestamp()` returns the `serverTimestampSentinel` string `__server_timestamp__`. `increment(num n)` returns `{ "__increment__": n }`. Use the increment value in a partial update, where the service interprets it.
- `DatabaseDocumentReference(String collection, String docId)` constructs the reference path by joining the two strings with a slash. `parseDocumentReference(String path)` splits on the last slash and throws `ValidationError` if either side is missing. The reference is a local value. If a document ID itself contains a slash, keep collection and ID as separate values because the parser always splits at the last slash. Fetch through `documents.get(reference.collection, reference.docId)`.
- Listen through `sdk.realtime.databaseCollection(name)` or `sdk.realtime.databaseDocument(collection, docId)`. The handle exposes `subscribe()`, `unsubscribe()`, and typed streams `onDocumentCreated`, `onDocumentUpdated`, `onDocumentPatched`, `onDocumentDeleted`, `onDocumentRestored`, `onCollectionCreated`, and `onCollectionDeleted`. Cancel your stream subscriptions and unsubscribe when the view or owner is done. Evidence is in `lib/src/realtime/realtime_module.dart:141–200,457–463`.

## Private notes and cross-user access

A mobile `where('owner_id', WhereOperator.equal, user.id)` filter selects results; it does not authorize access. Neither caller-supplied owner fields, profile metadata nor role labels enforce privacy. Before shipping private notes, configure and verify server-enforced ownership based on the authenticated identity for create/read/update/delete, queries/batch operations and realtime subscriptions. Do not embed a privileged users-admin or unrestricted server key in the app. This SDK does not provision or demonstrate backend ownership policies.

For a UI query, obtain the authenticated identity with `auth.me()` and use its `data.id` for the owner filter. Treat that as presentation/query behavior only; the server must still reject a forged owner field and direct cross-user document access. See [the integration recipe](private-notes.md) for the required negative checks. Existing published-notes example is a public-content query, not evidence of private-note isolation.

## Access rules (0.6.0 backend)

Who may read or write a collection is decided by the project's server-side rules (dashboard: Database → Rules), never by client filters. Rule expressions: `true`/`false`, `"public"`, `"auth"`, `"owner"`, `{ "owner_field": "<field>" }`, `{ "role": { "collection", "field", "in": [...] } }` and `any`/`all` combinations. Ownership is checked per document and applied as a filter on list/query/count. Roles are documents in your own write-protected collection (`<collection>/<userId>`). Collection rename/delete via the SDK needs the `database.manage` policy or a trusted server key. Denials surface as `PolicyDeniedError`/`PermissionError`. See the [authorization model](authorization.md).
