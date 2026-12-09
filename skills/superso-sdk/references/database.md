# Database · supersosdk 0.7.0

Start with `new Superso(options).database`. The public root barrel also exports the classes, helpers, constants, errors, and types below. See [database examples](../examples/database.ts) for collection management, a document lifecycle, queries, batches, and bulk writes. Route and behavior claims here are verified against the shipped JavaScript and declarations.

## Transport and identifiers

The database modules use the shared HTTP client. Configure the complete API base including its version prefix if applicable. Paths below append to that base. Requests use JSON, attach `x-api-key` when configured and `Authorization: Bearer …` when an access token is set, and inherit default headers. The client sends either credential based on configuration. The artifact does not specify a separate per-operation permission matrix. Its default fetch timeout is 30,000 ms and it implements zero automatic retries. The timeout is cleared after fetch returns the response, before reading its body. HTTP success generally returns the parsed `ApiResponse<T>` envelope. Document listing and querying normalize `data` and document ID existence returns a bare boolean. Batch results can report failures within a successful response. Evidence: `dist/src/client/HttpClient.js:100–151`, `dist/src/config/SupersoConfig.js:8–57`.

Use `doc_id` from the document response for subsequent operations. `id` is a separate row identifier. Omit `docId` in `create` to request server assignment. For a payable order used with `payment.purchase({ order })` (0.5.4), the order collection must be write-protected from end users and the document written by a trusted server; see [payments](payment-gateways.md#payment-security-model-054-backend-arch-07). Store relationships using an ordinary field in the document `data` or a reference path. Collection paths may be nested, for example `users/alice/comments`. Since 0.5.3 the collection path and document id are each percent-encoded as **one** URL segment (`encodeSegment`): a nested path `users/alice/comments` is sent as `/database/collections/users%2Falice%2Fcomments/...` (0.5.2 interpolated it with literal slashes). Empty, `.` and `..` values throw `ValidationError` before any request. JSON bodies (query/count/exists/batch, `parent_path`) carry the path unchanged. Verify that your backend accepts the encoded nested form before relying on nested collection paths over the per-document REST routes. Evidence: `dist/src/database/documents.js:40–102`, `types.d.ts` (same directory, `DatabaseDocument`).

## Collections and documents

In the tables, `R<T>` means `Promise<ApiResponse<T>>`, `Data` means `Record<string, unknown>`, `C` means `DatabaseCollection`, `D` means `DatabaseDocument`, and `Page` means `DatabasePage<DatabaseDocument>`. Source file paths in the evidence column are relative to the package's `dist/src/database/`.

| `database.collections` operation | HTTP | Inputs and behavior | Evidence |
|---|---|---|---|
| `list(parentPath?: string): R<C[]>` | GET `/database/collections` | Optional `parent_path` query parameter when the argument is truthy. | `collections.js:18–21` |
| `create(body: CreateCollectionRequest): R<C>` | POST `/database/collections` | Forwards `{ path: string, name?: string, parent_path?: string }` as JSON. | `collections.js:27–28` |
| `get(path: string): R<C>` | GET `/database/collections/{path}` | Fetches collection metadata. | `collections.js:31–32` |
| `rename(path: string, newName: string): R<C>` | PATCH `/database/collections/{path}` | Sends `{ new_name: newName }` to rename the display name. | `collections.js:41–42` |
| `delete(path: string): R<null>` | DELETE `/database/collections/{path}` | Collection deletion. Treat it as destructive. | `collections.js:45–46` |

| `database.documents` operation | HTTP | Inputs and behavior | Evidence |
|---|---|---|---|
| `create(collection: string, data: Data, docId?: string): R<D>` | POST `/database/collections/{collection}/documents` | Sends `{ doc_id: docId, data }`. Undefined `docId` is omitted in JSON. | `documents.js:40–45` |
| `set(collection: string, docId: string, data: Data): R<D>` | PUT `/database/collections/{collection}/documents/{docId}` | Full replacement via `{ data }`. | `documents.js:47–48` |
| `update(collection: string, docId: string, data: Data): R<D>` | PATCH `/database/collections/{collection}/documents/{docId}` | Partial merge via `{ data }`. | `documents.js:51–52` |
| `patch(collection: string, docId: string, data: Data): R<D>` | PATCH `/database/collections/{collection}/documents/{docId}` | Delegates to `update`. | `documents.js:55–56` |
| `delete(collection: string, docId: string): R<null>` | DELETE `/database/collections/{collection}/documents/{docId}` | Soft delete per shipped declarations. | `documents.js:59–60` |
| `restore(collection: string, docId: string): R<D>` | POST `/database/collections/{collection}/documents/{docId}/restore` | Empty request body. | `documents.js:72–73` |
| `get(collection: string, docId: string): R<D>` | GET `/database/collections/{collection}/documents/{docId}` | Fetches the document using its `doc_id`. | `documents.js:76–77` |
| `exists(collection: string, docId: string): Promise<boolean>` | POST `/database/exists` | Sends `{ collection, doc_id: docId }` and returns `res.data.exists`. | `documents.js:87–94` |
| `list(collection: string, query?: ListDocumentsQuery): R<Page>` | GET `/database/collections/{collection}/documents` | Optional numeric `limit` and `offset` query parameters. Applies `toPage`. | `documents.js:97–102` |

`DatabaseDocument<T = Record<string, unknown>>` includes `id`, `doc_id`, `collection`, `path`, `data: T`, `version`, `size_bytes`, `created_at`, `updated_at`, and optional nullable `created_by`/`updated_by`. `DatabaseCollection` includes `id`, `path`, `name`, optional nullable `parent_path`, `document_count`, `size_bytes`, `created_at`, and `updated_at`. Exact declarations are in `types.d.ts`.

## Queries, counts, and existence

| Public operation | HTTP | Request and result | Evidence |
|---|---|---|---|
| `database.query(request: DatabaseQuery): R<Page>`, `QueryBuilder.get(): R<Page>` | POST `/database/query` | Sends raw query as JSON. Applies `toPage` to the payload. | `database.js:47–48`, `queries.js:9–14,120–122` |
| `database.count(collection: string, where?: WhereFilter[]): R<DatabaseCountResult>`, `QueryBuilder.count(): R<DatabaseCountResult>` | POST `/database/count` | Flat method sends `{ collection, where }`. Builder forwards its accumulated query. Payload carries `count`, `total`, `collection`, `execution_ms`. | `database.js:59–60`, `queries.js:30–35,123–125` |
| `database.exists(collection: string, where?: WhereFilter[]): R<DatabaseExistsResult>`, `QueryBuilder.exists(): R<DatabaseExistsResult>` | POST `/database/exists` | Flat method sends `{ collection, where, limit: 1 }`. Builder forwards accumulated fields and overrides `limit` with `1`. Payload carries `exists`, `collection`, optional `execution_ms`. | `database.js:69–70`, `queries.js:45–50,132–134` |

`database.collection(collection: string): QueryBuilder` produces a mutable builder scoped to one collection. These methods return `this`. Evidence: `queries.js:67–118`.

| Builder method | JSON field or behavior |
|---|---|
| `where(field: string, op: WhereOperator, value?: unknown, value2?: unknown)` | Appends `{ field, op, value, value2? }` to `where`. Use `value2` as the upper bound for `between`. The declaration says `exists`, `not_exists`, `is_null`, `is_not_null` do not need a value. |
| `orderBy(field: string, direction?: "asc" \| "desc")` | Appends `{ field, direction }` to `order_by`. Default is `"asc"`. |
| `limit(n: number)`, `offset(n: number)` | Sets `limit` or `offset`. |
| `select(fields: string[])` | Sets `select`. |
| `startAfter(docId: string)`, `startAt(docId: string)` | Sets `start_after` or `start_at`. Each setter leaves the other field alone. |
| `distinct(field: string)` | Sets `distinct`. |
| `explain()` | Sets `explain: true`. A returned plan appears at `response.data.explain`. Use for query diagnosis. |

`QueryBuilder.toQuery(): DatabaseQuery` shallow copies the request object. The arrays are shared with the builder. Start a fresh builder for independent queries. `DatabaseQuery` requires `collection` and allows the fields above and an optional boolean `count`. For a count result use the dedicated count method. `toPage(raw)` converts `documents` → `items`, `has_more` → `hasMore`, and `next_cursor` → `nextCursor` (default `null`). It retains `total` and a truthy `explain`. Raw `execution_ms`, `index_used`, and `count` are omitted from the normalized page. Evidence: `queries.js:117–124`, `pagination.js:1–9`, `types.d.ts`.

`nextCursor` is the server-provided `next_cursor` string or `null`. `startAfter(docId)` and `startAt(docId)` send the supplied document ID verbatim. The SDK provides no conversion between these values. Use `offset(n)` when you only know the number of rows already fetched. Use a returned cursor as a document ID only if you have confirmed that the service accepts it as one. See `queries.js:94–100`, `queries.d.ts:64–65`, and `pagination.js:1–9`.

The root exports the 23-entry `WHERE_OPERATORS` and its `WhereOperator` union. The concrete builder takes that union even though `IQueryBuilder.where` declares `op: string`. The runtime appends the provided filter without validating the operator or payload. Evidence: `filters.js:27–51`, `filters.d.ts`, `interfaces.d.ts`.

```text
== != < <= > >= in not_in between contains starts_with ends_with
array_contains array_contains_any exists not_exists is_null is_not_null
matches_regex text_search has_key has_value json_path
```

## Batch and bulk writes

`database.batch(): BatchBuilder` starts an empty write queue. Its mutators return `this` and make no requests. Evidence: `database.js:51–52`, `batch.js:17–54`.

| Builder method | Effect |
|---|---|
| `create(collection: string, data: Data, docId?: string)` | Queues `{ operation: "create", collection, data, doc_id?: string }`. |
| `update(collection: string, docId: string, data: Data)` | Queues `"update"` with `collection`, `doc_id`, and `data`. The shipped comment describes a full replacement. |
| `patch(collection: string, docId: string, data: Data)` | Queues `"patch"` with `collection`, `doc_id`, and `data`. The shipped comment describes a partial merge. |
| `delete(collection: string, docId: string)` | Queues `"delete"` with `collection` and `doc_id`. |
| `size(): number` | Reads the current queue length. |
| `commit(): R<DatabaseBatchResult>` | POST `/database/batch` with `{ operations }`. |

`database.bulkUpsert(collection: string, documents: DatabaseBulkUpsertItem[]): R<DatabaseBatchResult>` sends POST `/database/bulk` with `{ collection, documents }`. Each entry requires `data` and allows `doc_id`. A single collection is shared by all items. Both commit and bulk throw a synchronous `ValidationError` on zero or more than `MAX_BATCH_OPERATIONS` (500) entries. The builder retains its queue after commit, so use a new batch for the next submission. Inspect `data.succeeded`, `data.failed`, and `data.errors: string[]` for per-item results. The SDK exposes no database transaction or rollback API. Evidence: `batch.js:47–74`, `types.js:12`, `types.d.ts`.

## Helpers and public types

| Export | Contract |
|---|---|
| `DatabaseModule(client)`, `CollectionsModule(client)`, `DocumentsModule(client)`, `QueryBuilder(client, collection)`, `BatchBuilder(client)` | Classes accepting the shared `HttpClient`. Typical callers use the instances/factories on `Superso`. The public `database.client` property exposes the shared client to helpers. |
| `executeQuery(client, query: DatabaseQuery): R<Page>`, `executeCount(client, query: Omit<DatabaseQuery, "count">): R<DatabaseCountResult>`, `executeExists(client, query: Omit<DatabaseQuery, "count">): R<DatabaseExistsResult>` | Low-level helpers used by the flat and fluent methods. See query routes above. |
| `bulkUpsert(client, collection: string, documents: DatabaseBulkUpsertItem[]): R<DatabaseBatchResult>` | Low-level helper for the same bulk route and validation. |
| `serverTimestamp(): DatabaseServerTimestamp`, `SERVER_TIMESTAMP` | Produces the literal `"__server_timestamp__"`. Put it in a field inside `data`. |
| `increment(n: number): DatabaseIncrement` | Produces `{ __increment__: n }` for a patch field. The SDK passes it through. Use the partial-merge operations for increment semantics. |
| `documentReference(collection: string, docId: string): DatabaseDocumentReference` | Returns `{ collection, docId, path: collection + "/" + docId }`. Store the path string when a reference is needed. |
| `parseDocumentReference(path: string): DatabaseDocumentReference` | Splits on the last slash. Throws `ValidationError` without a nonempty prefix and final segment. A reference is just a value. Resolve it explicitly with `documents.get`. |
| `toPage<T>(raw: RawDocumentListResult<T> \| DatabaseQueryResult<T>): DatabasePage<DatabaseDocument<T>>` | Pure normalization used by list and query, as described above. |

The root exports the collection, document, query and batch shapes above plus `ListCollectionsQuery`, `CreateDocumentRequest`, `WriteDocumentRequest`, `DatabaseBatchOperationType`, `DatabaseBatchOperation`, `DatabaseBatchRequest`, `DatabaseCursor`, `DatabasePagination`, `DatabaseQueryExplain`, `DatabaseSuccessResponse`, `DatabaseErrorResponse`, `OrderByDirection`, `OrderBy`, and the structural interfaces `ICollectionsModule`, `IDocumentsModule`, `IQueryBuilder`, `IBatchBuilder`. Evidence: `index.d.ts`, `types.d.ts`, `filters.d.ts`, `pagination.d.ts`, `interfaces.d.ts`, `references.js:3–12`, `converters.js:14–24`.

## Error handling and realtime

All database HTTP operations pass failures through `withDatabaseErrors<T>(operation: () => Promise<T>): Promise<T>` and `mapDatabaseError(err: unknown): SupersoError`. Mapping uses the nested `details.error.code` of a shared `SupersoError`. Unknown codes preserve the shared error, including `ValidationError`, `RateLimitError`, and `NetworkError` (also re-exported). A thrown value outside the shared hierarchy becomes a `DatabaseError`. Recognize the mapped cases below. Evidence: `errors.js:14–120`.

| Nested code | Mapped class |
|---|---|
| `COLLECTION_NOT_FOUND` | `CollectionNotFoundError` |
| `DOCUMENT_NOT_FOUND` | `DocumentNotFoundError` |
| `ACCESS_DENIED`, `FORBIDDEN` | `PermissionDeniedError` with normalized `errorCode: "ACCESS_DENIED"` |
| `RESERVED_FIELD_CONFLICT` | `ReservedFieldConflictError` |
| `QUERY_PATTERN_INVALID` | `QueryPatternInvalidError` |
| `COLLECTION_LIMIT_REACHED` | `CollectionLimitReachedError` |
| `INDEX_REQUIRED` | `IndexRequiredError`. The shipped declaration describes a suggestion in the message. |

Keep identity metadata out of your top-level `data` keys. The error declaration lists `id`, `doc_id`, `collection`, `path`, `project_id`, `version`, `size_bytes`, `created_by`, `updated_by`, and `is_deleted` as reserved. `created_at`, `updated_at`, and `deleted_at` can occur inside `data` independently of system metadata. The SDK does not locally enforce the reserved-field rules. Evidence: `errors.d.ts` (`ReservedFieldConflictError`), `documents.js:40–56`.

Watch database changes through `superso.realtime.database.collection(name)` or `.document(collection, docId)`. The handle exposes `document.created/updated/patched/deleted/restored(handler)` and `collection.created/deleted(handler)`. These filter on the exact channel and event name, then forward the frame's `data`. The channel strings are `database:{collection}` and `database:{collection}/{docId}`. Convenience registration adds a listener and returns void. For component-scoped cleanup that needs individual removal, keep a generic event listener reference and remove it with the realtime API. Evidence: `dist/src/realtime/channels.js:43–73`, `types.d.ts` in the same directory.

## Private notes and ownership boundary

A client-side owner field, query filter, channel name, `role` label or `metadata` does not make notes private. For a private-notes application, first verify that your backend enforces authenticated per-user document ownership for create/read/list/query/update/delete and authorizes realtime subscriptions/delivery for the same owner. The SDK only constructs requests; its declarations and mocks do not establish this server policy. If the deployed policy is absent or unverified, do not offer private notes yet: stop that part, file a gap report (see [mandatory integration policy](../MANDATORY_INTEGRATION_POLICY.md)) and request owner approval before any workaround; never ship an admin key to clients.

Acceptance in an authorized isolated backend fixture must use two separate users A/B: B cannot read/list/query A's notes, update/delete A's document ID, overwrite the owner field, or subscribe to/receive A's document and collection events (including broad collection subscriptions and reconnect). Anonymous access must fail as specified by the app. Confirm A's own CRUD/events still work. These are required application security checks, not results asserted by this skill's SDK transport mocks; a mock 403 proves error propagation only.

## Access rules (0.6.0 backend)

Who may read or write a collection is decided by the project's server-side rules (dashboard: Database → Rules), never by client filters. Rule expressions: `true`/`false`, `"public"`, `"auth"`, `"owner"`, `{ "owner_field": "<field>" }`, `{ "role": { "collection", "field", "in": [...] } }` and `any`/`all` combinations. Ownership is checked per document (get/update/delete/restore/exists) and applied as a filter on list/query/count. Roles are documents in your own write-protected collection (`<collection>/<userId>`). Collection rename/delete via the SDK needs the `database.manage` policy or a trusted server key. Denials surface as `PolicyDeniedError`/`PermissionError`. See the [authorization model](authorization.md).
