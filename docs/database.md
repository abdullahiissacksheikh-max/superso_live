# SuperDatabase — Database API Reference

> **Version:** 1.0  
> **Base URL (Development):** `http://localhost:8080/v1`  
> **Base URL (Production):** `https://api.superso.live/v1`

SuperDatabase is a production-grade Backend-as-a-Service (BaaS) Database Platform. External applications store, retrieve, and query structured documents using a standard REST API or one of the official SDKs — without building or managing any database infrastructure themselves.

Every database operation passes through a unified engine that enforces security rules, respects project settings, validates indexes, logs to the audit trail, and meters usage — automatically, on every request.

---

## Architecture Principles

Read this before anything else in this document. Every other section — SDK examples, REST examples, the dashboard, error codes — is written to be consistent with the principle below, and any code that isn't should be treated as a bug.

### Principle 1 — The Backend is the single source of truth for Document IDs

```
────────────────────────────────────────────────────────────
  THE BACKEND IS THE SINGLE SOURCE OF TRUTH FOR DOCUMENT IDS.
────────────────────────────────────────────────────────────
```

This is the foundational rule of SuperDatabase's data model. Everything else in this section follows from it.

- **The backend is the only component that assigns a document's permanent identity.** On every `create` request that omits `doc_id`, the server generates the ID (per the project's **Default ID Type** setting — see §9) and that ID, and only that ID, is correct from that point forward.
- **The SDK never invents an ID on the client and treats it as final.** SDK methods (`documents.create()`, `batch().create()`, etc.) send whatever `doc_id` the developer explicitly passed — or nothing at all — and return exactly what the server assigned. No SDK in this repository (`supersosdk/src/database/`) contains any UUID/NanoID/random-string generation logic; confirmed by direct audit, not assumption.
- **The dashboard's "Generate" button is a convenience for humans, not a hidden default.** It lets a developer preview a UUID/NanoID/prefixed ID *before* submitting, but the Document ID field is blank by default and the request omits `doc_id` unless a human typed or generated one — the server still assigns the ID in the overwhelming majority of real traffic (SDK/REST calls from an application, which never fabricate an ID unless the application developer explicitly means to use a custom one).
- **Every subsequent operation on that document — get, update, patch, delete, restore, history, realtime events, and any relationship a consumer application builds on top (comments, bookmarks, likes, follows, messages, whatever your app needs) — must reference the exact `doc_id` the create response returned.** Storing and reusing that value is the caller's responsibility; the platform cannot protect you from bugs in your own application state management, only from ever needing to guess or fabricate an ID in the first place.
- **Relationships are modeled in document *fields*, never encoded into document *IDs*.** A bookmark, like, or comment should be its own document with its own server-generated ID and a field like `{"user_id": "...", "post_id": "...", "created_at": "..."}` — not a composite ID like `user123_post456`. Composite IDs create fragile 1:1 mapping assumptions, can't express many-to-many relationships (a user bookmarking the same post twice, a like being toggled off and back on), and defeat automatic ID generation entirely. This platform's document model is a flat `{doc_id, data}` pair by design — nothing prevents a consumer application from putting relationship keys in `data`, which is the documented pattern (see the `references.md` / Data Types §8 "reference" field type: a field holding another document's path, not an ID smuggled into the current document's own identity).

### The canonical lifecycle

```
Application
     │
     ▼
SDK: db.documents.create("posts", { title: "Hello" })
     │   (no doc_id → nothing generated client-side)
     ▼
POST /v1/database/collections/posts/documents
     │
     ▼
Backend
     │  1. Validate collection path
     │  2. doc_id provided?  NO → generate one (Default ID Type)
     │                       YES → validate format, check uniqueness
     │  3. Persist document
     ▼
Backend returns the created document, including its doc_id
     │
     ▼
SDK returns that document to the application, unchanged
     │
     ▼
Application stores { doc_id, data, ... } in its own state
     │
     ├──▶ update(collection, doc_id, data)      — same doc_id
     ├──▶ patch(collection, doc_id, data)       — same doc_id
     ├──▶ delete(collection, doc_id)            — same doc_id
     ├──▶ restore(collection, doc_id)           — same doc_id
     ├──▶ realtime.database.document(collection, doc_id) — same doc_id
     └──▶ any relationship document's own `data` field    — same doc_id,
          stored as a value, e.g. { "post_id": doc_id }
```

### REST example

```bash
# Create — no doc_id in the body
curl -X POST "https://api.superso.live/v1/database/collections/posts/documents" \
  -H "x-api-key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"data": {"title": "Hello World"}}'
```
```json
{
  "success": true,
  "data": {
    "id": "b3f1...",
    "doc_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "collection": "posts",
    "path": "posts/018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "data": { "title": "Hello World" },
    "version": 1,
    "created_at": "2026-07-22T10:00:00.000Z",
    "updated_at": "2026-07-22T10:00:00.000Z"
  }
}
```

Every future call for this document uses `data.doc_id` (`018e8f2a-...`) verbatim — never a value the client invented.

### SDK example

```ts
// The SDK never generates this ID. It's whatever the backend assigned.
const post = await superso.database.documents.create("posts", { title: "Hello World" });
const postId = post.data.doc_id;

// Every future operation reuses postId exactly as returned.
await superso.database.documents.update("posts", postId, { title: "Updated" });
await superso.database.documents.delete("posts", postId);

// A relationship document gets its OWN server-generated ID — it is not
// named after postId, it just references it in a field.
const bookmark = await superso.database.documents.create("bookmarks", {
  user_id: currentUserId,
  post_id: postId,        // ← the relationship lives here, in data
  created_at: new Date().toISOString(),
});
// bookmark.data.doc_id is a brand-new server-generated ID, unrelated to postId.
```

### Best practices

- Treat the `doc_id` in a create response as the only correct identity for that document from then on — don't derive a "nicer" ID for display; store it and use it.
- If you need a human-readable identifier (a slug, a username), pass it explicitly as a custom `doc_id` on create (§9 "Custom IDs") — that's an intentional, supported override, not a workaround.
- Model many-to-many relationships as their own collection of small documents (`bookmarks`, `likes`, `follows`) with server-generated IDs and foreign-key-style fields, exactly like you would in a relational table — never by concatenating two IDs into one.

### Common mistakes

- **Generating a "temporary" ID on the client for optimistic UI, then forgetting to swap it for the server's real ID once the create response arrives.** This produces exactly the `404 DOCUMENT_NOT_FOUND` / "ghost document" symptom described in §24 Troubleshooting — the fix is always to update local state from the create response, never to keep the client-side placeholder.
- **Encoding a relationship into an ID** (`"user123_post456"`) instead of a field. Besides the modeling problems above, it also breaks server-side ID validation the moment either half of the composite contains a character the other party didn't expect.
- **Assuming the dashboard's "Generate" button reflects what the API does by default.** It doesn't — it's there for the rare case a human wants to preview a specific ID pattern before creating a document by hand. Applications calling the API normally should simply omit `doc_id` and let the server assign one.

### Migration guidance

If existing application code generates its own document IDs client-side today (via `crypto.randomUUID()`, `uuid`, `nanoid`, or similar) and passes them as `doc_id`:

1. This still works — custom IDs remain a fully supported feature (§9, §19.7) and this is not a breaking change.
2. If you'd rather the platform manage identity going forward, simply stop passing `doc_id` on new `create()` calls; existing documents keep their current IDs.
3. There is no bulk "re-ID" operation, by design — a document's `doc_id` is permanent once assigned (by the server or by you), since every reference to it (realtime subscriptions, other documents' relationship fields, external systems) depends on it never changing silently.

### Principle 2 — System Metadata and Application Data are structurally separate

```
──────────────────────────────────────────────────────────────────────
  A DOCUMENT IS TWO THINGS: BACKEND-OWNED METADATA, AND YOUR OWN DATA.
──────────────────────────────────────────────────────────────────────
```

Every document has two logically distinct parts, and the platform never lets them mix.

**System metadata** — generated and maintained exclusively by the backend, exposed as top-level sibling fields on every document response: `id`, `doc_id`, `collection`, `path`, `version`, `size_bytes`, `created_by`, `updated_by`, `created_at`, `updated_at`. (`project_id` and the soft-delete flag are tracked internally too, but are not currently included in API responses.) None of these are derived from anything inside your `data` — they live in their own database columns, set exclusively by the server on create/update/patch/delete.

**Application data** — everything you send, stored verbatim under the `data` key. `title`, `status`, `priority`, `user_id`, `tags`, nested objects, arrays, whatever your schema needs — the platform imposes no shape on it beyond the total size limit (§14) and JSON validity.

- **Every write is already wrapped in a `data` field — this is not optional.** `POST .../documents`, `PUT .../documents/:docId`, and `PATCH .../documents/:docId` all require the request body to be `{ "data": { ... } }` (`doc_id` is a sibling key on create only, for an explicit custom ID). There is no flat/unwrapped body format — a request missing the `data` wrapper entirely is simply an empty document, not a metadata/data collision.
- **Reserved field names are rejected, not silently allowed** — with one deliberate exception for timestamps (below). If your `data` payload contains a top-level key matching a system *identity* field name — `id`, `doc_id`, `collection`, `path`, `project_id`, `version`, `size_bytes`, `created_by`, `updated_by`, `is_deleted` — the request fails with `400 RESERVED_FIELD_CONFLICT` naming the specific key, rather than storing a confusingly-named field that shadows (without ever actually overwriting) real system metadata. This check only applies to **top-level** keys in `data` — a nested field with the same name, e.g. `{"data": {"address": {"doc_id": "some-external-id"}}}`, is a legitimate application field and is untouched.
- **`created_at`, `updated_at`, and `deleted_at` are NOT reserved inside `data`.** Unlike the identity fields above, these three are common, legitimate application concepts — "when did the *user* send this message," not "when did the *server* insert this row." Since `data` is a structurally separate JSONB column from the real `created_at`/`updated_at` metadata columns, a client-supplied `data.created_at` can never overwrite server metadata; it simply coexists alongside it. Send `created_at`/`updated_at`/`sent_at`/`edited_at`/`published_at`/`deleted_at` (or any other timestamp-shaped field name) inside `data` exactly as your application computes them — they are stored verbatim and returned verbatim, right next to the server's own top-level `created_at`/`updated_at` (server insertion time), which is unaffected and always still present.
- **The response shape is flat, not nested under a `metadata` key.** A document response looks like `{ id, doc_id, collection, path, data: {...}, version, size_bytes, created_by, updated_by, created_at, updated_at }` — metadata fields are direct siblings of `data`, not wrapped in their own `metadata` object. This is a deliberate, currently-stable wire format; every SDK type and dashboard view is built against it.

### Principle 3 — Document Data Transparency

```
──────────────────────────────────────────────────────────────────────
  THE SDK IS A TRANSPARENT TRANSPORT LAYER FOR YOUR DOCUMENT DATA.
──────────────────────────────────────────────────────────────────────
```

The Database SDK (`supersosdk/src/database/`) intentionally behaves as a transparent transport layer for the `data` you pass to `create()`, `set()`, `update()`, `patch()`, batch operations, and `bulkUpsert()`. Every one of those methods accepts a plain object and forwards it into the request body exactly as given — the SDK does not maintain a whitelist, blocklist, or schema of "known" document fields, does not rename or reshape keys, and does not drop anything it doesn't recognize.

- **The backend — not the SDK — decides what's persistable.** Field-level validation (the reserved *identity* fields in Principle 2, document size limits per §14, JSON validity) is enforced exactly once, server-side. The SDK never second-guesses or duplicates that decision by silently filtering a payload before sending it; if a field is going to be rejected, it's the server that rejects it, with a real `400 RESERVED_FIELD_CONFLICT` the caller can see and handle — never a field that quietly never arrives.
- **Timestamp fields are never hardcoded or special-cased.** `created_at`, `updated_at`, `deleted_at`, `published_at`, `edited_at`, `sent_at`, `received_at`, `expires_at`, `scheduled_at`, `last_login_at`, `last_seen_at` — and any timestamp-shaped field name your application invents tomorrow — are all just ordinary keys in `data` as far as the SDK is concerned. There is no internal list of "known timestamp fields" to keep in sync; every string, and every field name, passes through unchanged.
- **Unknown and future fields require no SDK update.** If your schema grows a new field next month (`ai_score`, `risk_level`, or anything else), it reaches the backend today, with the SDK version you already have installed. Compatibility with new document shapes is a consequence of the SDK not modeling document contents at all — `data: Record<string, unknown>` end-to-end — not something that needs to be added per field.
- **This guarantee is scoped to document *payloads*, not SDK configuration.** `apiKey`, `accessToken`, and `refreshToken` remain protected exactly as before (attached to request headers by the shared `HttpClient`, never read from or written into a document's `data`) — transparency applies to what you asked the database to store, not to how the SDK authenticates its own requests.
- **JSON fidelity is exact.** The shared `HttpClient` sends every request body through a single, unmodified `JSON.stringify()` call (`src/client/HttpClient.ts`) — strings, integers, floats, booleans, `null`, arrays, and arbitrarily nested objects all survive intact, in the same key order they were given, with no type coercion. (Standard JSON semantics still apply, as they would for any HTTP client in any language — `undefined` values have no JSON representation and are omitted, exactly as `JSON.stringify` behaves natively; this is not SDK-specific filtering.)

### REST example

```bash
curl -X POST "https://api.superso.live/v1/database/collections/todos/documents" \
  -H "x-api-key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "text": "Galab karin",
      "done": true,
      "priority": 1,
      "category": "Home",
      "user_id": "user_xxxxx"
    }
  }'
```
```json
{
  "success": true,
  "data": {
    "id": "5f2c...-uuid",
    "doc_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "collection": "todos",
    "path": "todos/018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "data": {
      "text": "Galab karin",
      "done": true,
      "priority": 1,
      "category": "Home",
      "user_id": "user_xxxxx"
    },
    "version": 1,
    "size_bytes": 104,
    "created_by": null,
    "updated_by": null,
    "created_at": "2026-07-22T10:00:00.000Z",
    "updated_at": "2026-07-22T10:00:00.000Z"
  }
}
```

Sending a reserved *identity* field inside `data` — `{"data": {"doc_id": "some-other-id", "text": "Galab karin"}}` — returns:

```json
{
  "success": false,
  "error": {
    "code": "RESERVED_FIELD_CONFLICT",
    "message": "\"doc_id\" is a reserved system field and cannot be set inside the data payload"
  }
}
```

Sending your own event-time timestamps, on the other hand, is fully supported — `{"data": {"text": "Galab karin", "created_at": "2026-07-29T17:06:00+03:00"}}` is stored and returned exactly as sent, alongside (not instead of) the server's own top-level `created_at`:

```json
{
  "success": true,
  "data": {
    "id": "5f2c...-uuid",
    "doc_id": "018e...",
    "collection": "todos",
    "path": "todos/018e...",
    "data": {
      "text": "Galab karin",
      "created_at": "2026-07-29T17:06:00+03:00"
    },
    "version": 1,
    "created_at": "2026-07-29T20:06:00.000Z",
    "updated_at": "2026-07-29T20:06:00.000Z"
  }
}
```

Note the two `created_at` values above are deliberately different: `data.created_at` is the client's own event time (`17:06`, in the client's local offset); the top-level `created_at` is when the server actually inserted the row (`20:06 UTC`). Neither overwrites the other.

### SDK example

```ts
// Application fields go straight into create() — no wrapping, no special
// mapping, no reserved-field bookkeeping required on your end. Your own
// created_at/updated_at (or sent_at, edited_at, published_at, deleted_at —
// any timestamp-shaped field name) are stored exactly as given.
const todo = await sdk.database.collection("todos").create({
  text: "Galab karin",
  done: true,
  priority: 1,
  category: "Home",
  user_id: user.id,
  created_at: new Date().toISOString(), // your event time — optional
});

todo.data.doc_id;             // system metadata — assigned by the backend
todo.data.created_at;         // system metadata — server insertion time
todo.data.data.text;          // "Galab karin" — your application data
todo.data.data.created_at;    // your own event time, preserved verbatim
```

### Best practices

- Never try to read or write `id`, `doc_id`, `collection`, `path`, `version`, `size_bytes`, `created_by`, `updated_by`, or `is_deleted` through `data` — these are true system identity fields; read them from the document's top level, where the backend puts the real values.
- `created_at`/`updated_at`/`deleted_at` (and other timestamp-shaped fields — `sent_at`, `edited_at`, `published_at`, etc.) are the one deliberate exception: send them inside `data` whenever your application needs to record its own event time distinct from server insertion time. They will never be rejected and will never be silently dropped.
- If your application model happens to use a field name that collides with a reserved *identity* word (e.g. you want a business field literally called `version`), nest it inside an object instead of putting it at the top level of `data` — `{"data": {"app": {"version": "2.3.0"}}}` is unaffected by this check.

### Principle 4 — Database Time Architecture

```
──────────────────────────────────────────────────────────────────────
  ONE TIME ARCHITECTURE. UTC ON THE WIRE. ONE CONVERSION AT THE EDGE.
──────────────────────────────────────────────────────────────────────
```

Every timestamp in this module falls into exactly one of the two categories from Principle 2 — **system metadata** or **application data** — and each category has its own, deliberately different, rules. Confusing the two (or applying the same rule to both) is the single most common timestamp bug across distributed systems, so this section states the rules explicitly enough that no SDK, dashboard, or REST client can get them wrong.

**Metadata timestamps** — `created_at`, `updated_at`, `deleted_at` (and the equivalent fields on collections, indexes, audit logs, rules, saved queries, and query history: `last_used_at`, `deployed_at`, etc.) — are **server timestamps only**. They are generated exclusively by the backend at the moment of insertion/mutation, are never accepted from a client, and are never derived from anything inside `data`. Internally they are stored as PostgreSQL `TIMESTAMPTZ` (see below) and manipulated in Go exclusively as UTC.

**Document Data timestamps** — any timestamp-shaped field inside `data` (`client_created_at`, `device_time`, `event_time`, `recorded_at`, `submitted_at`, `sent_at`, or literally `created_at`/`updated_at` if your schema uses those names — see Principle 2) — belong entirely to the client. The backend stores whatever string you send, in `data`'s JSONB column, with no rename, conversion, normalization, rejection, or move into metadata. It is not the server's place to decide what "correct" means for an event that happened on the client's device.

**Why the same field name can mean two different things at once:** a document can legitimately have both a metadata `created_at` (`"2026-07-29T20:06:00.000Z"` — when the server's `INSERT` ran) and a `data.created_at` (`"2026-07-29T17:06:00.000+03:00"` — when the user's app generated the event, in the user's own timezone). These are not a bug or a disagreement — they answer two different questions ("when did the row land in Postgres" vs. "when did the user's action happen"), and the platform never tries to reconcile them.

**Storage — UTC internally, `TIMESTAMPTZ` always.** Every timestamp column in this module's schema (`migrations/001_database_core.sql`, `003_saved_queries.sql`, `004_query_history.sql`) is `TIMESTAMPTZ NOT NULL DEFAULT NOW()` (or a nullable `TIMESTAMPTZ` for optional fields like `deleted_at`/`last_used_at`/`deployed_at`) — never `TIMESTAMP WITHOUT TIME ZONE`. Postgres stores `TIMESTAMPTZ` as an absolute UTC instant regardless of any session or server `TimeZone` setting, and the Go backend's driver (`pgx/v5`, via the `database/sql` stdlib adapter) receives that instant over the wire in binary format — which encodes microseconds since a fixed UTC epoch, unaffected by the session `TimeZone` GUC. This means **the server OS's local timezone can never affect a stored or retrieved timestamp's correctness**: changing the Linux box's timezone changes nothing about what's in Postgres or what the API returns.

**Formatting — one canonical function, one canonical shape.** Every metadata timestamp that reaches JSON goes through a single function, `model.FormatTimestamp` (`backend/internal/modules/database/model/timeformat.go`), which always normalizes to UTC (`.UTC()`) before formatting with a real ISO-8601 layout: `"2006-01-02T15:04:05.000Z07:00"` — three fractional digits, and a genuine timezone verb (`Z07:00`) rather than a literal, hardcoded `"Z"` character. A canonical example: `2026-07-29T19:29:22.748Z`. Concentrating this in one function — rather than one `.Format()` call per handler — means there is exactly one place in the entire module where the UTC/format guarantee could ever be wrong, not fifteen.

**Rendering — convert exactly once, and only for metadata.** The Admin Dashboard's Data Explorer treats the two timestamp categories completely differently, by design:
- The **Metadata panel** (`Created`, `Updated`, `Deployed`, etc.) takes the server's UTC ISO-8601 string and converts it to the browser's local timezone exactly once, via `new Date(str).toLocaleString(undefined, {...})` (`DatabaseData.tsx`'s `fmtDate`) — `undefined` locale/timezone args mean "use whatever this browser is set to," so a developer in Nairobi, Mogadishu, London, or Tokyo each see the same instant correctly localized, with no manual offset math anywhere in the frontend.
- The **Document Data panel** renders whatever is in `data` completely raw — `DocViewer`'s `renderValue` prints a string value exactly as received, with no `new Date()`, no `toLocaleString()`, no reformatting of any kind. A `client_created_at` inside `data` is displayed as the literal string the client sent, because it is application data, not metadata — reformatting it would be the platform silently editing the client's own record of what happened.

**Future-proof by construction, not by special-casing.** None of the above depends on any particular client SDK, framework, or language. A REST caller in Python, a mobile app in Flutter, a browser app in React/Vue/Angular, or any future SDK all receive the same UTC ISO-8601 metadata strings and the same untouched `data` payload — there is no per-platform timestamp logic anywhere in the backend to keep in sync as new clients are added.

#### Do

- Do store metadata timestamps as `TIMESTAMPTZ` and generate them server-side with `NOW()` / `time.Now()`, never from client input.
- Do send your own event timestamps inside `data`, in whatever format your application already uses (ISO-8601 is recommended for interoperability, but the backend does not require or enforce a shape on `data` fields).
- Do convert a metadata timestamp to a display timezone exactly once, at the point you render it to a human — and do it from the UTC value the API gives you.
- Do treat `data.created_at` and the top-level `created_at` as two independent, equally valid facts about a document.

#### Don't

- Don't accept a client-supplied value for a metadata timestamp field, ever.
- Don't reformat, re-parse, or timezone-shift a `data` field on the way in or out — it is not metadata, and it is not the platform's place to edit it.
- Don't call `.toLocaleString()` (or any timezone conversion) more than once on the same value — converting an already-local string again silently double-shifts it.
- Don't rely on the server process's OS/session timezone for anything — `TIMESTAMPTZ` plus UTC-internal handling makes the platform's behavior independent of it by design, and no code path should be written to assume otherwise.

### Best practices

- Read metadata timestamps (`created_at`, `updated_at`, `deleted_at`, `deployed_at`, `last_used_at`, ...) from the document/collection/index/rule's top level, exactly as Principle 2 already describes — they are always UTC ISO-8601 strings with millisecond precision.
- Convert to a local display timezone in exactly one place in your application — as close to the UI as possible — and only for metadata. Never convert `data` fields; display them as received.
- If you need to compare two metadata timestamps (e.g. "is this document newer than that one"), parse both as instants and compare the instants directly — don't compare formatted strings, and don't assume any particular server-local timezone.

---

## Table of Contents

**→ [Architecture Principles](#architecture-principles) — read this first. The backend is the single source of truth for document IDs (Principle 1) and for system metadata, kept structurally separate from your application data (Principle 2); every official SDK is a transparent transport layer that forwards your document data unchanged (Principle 3); and the entire module follows one time architecture — server metadata in UTC, client timestamps in `data` untouched, converted for display exactly once (Principle 4); everything below assumes all four.**

1. [Overview](#1-overview)
2. [Architecture](#2-architecture)
3. [API Base URL](#3-api-base-url)
4. [API Keys](#4-api-keys)
5. [Database Engine](#5-database-engine)
6. [Collections](#6-collections)
7. [Documents](#7-documents)
8. [Data Types](#8-data-types)
9. [Automatic Document IDs](#9-automatic-document-ids)
10. [Batch Operations](#10-batch-operations)
11. [Query System](#11-query-system)
12. [Rules Engine](#12-rules-engine)
13. [Database Settings](#13-database-settings)
14. [Index Engine](#14-index-engine)
15. [Usage Meter](#15-usage-meter)
16. [Audit Logs](#16-audit-logs)
17. [Response Format](#17-response-format)
18. [Error Codes](#18-error-codes)
19. [REST API Reference](#19-rest-api-reference)
20. [SDK Examples](#20-sdk-examples)
21. [Authentication Integration](#21-authentication-integration)
22. [Performance Tips](#22-performance-tips)
23. [Best Practices](#23-best-practices)
24. [Troubleshooting](#24-troubleshooting)
25. [Migration Guide](#25-migration-guide)
26. [Admin Dashboard API](#26-admin-dashboard-api)

---

## 1. Overview

SuperDatabase is the data layer of the Superso Backend-as-a-Service platform. It behaves like a cloud document store — similar to Firebase Firestore, Supabase, or MongoDB Atlas — but runs entirely on your own infrastructure with full control over rules, settings, and data residency.

### What SuperDatabase Provides

| Feature | Details |
|---|---|
| Document Store | JSON documents backed by PostgreSQL JSONB |
| Collections | Logical groupings of related documents |
| Automatic IDs | UUID or NanoID generated server-side, never client-side |
| Security Rules | Per-collection read/write/create/update/delete/list policies |
| Query Engine | Filtering, sorting, pagination, cursor-based traversal, aggregation |
| Index Engine | Validated query execution with structured index suggestions |
| Batch Operations | Up to 500 operations in a single API call |
| Audit Logging | Full record of every read, write, and delete with actor, IP, and result |
| Usage Metering | Real-time counters for reads, writes, deletes, storage, and bandwidth |
| Database Settings | Per-project policy for document size, collection size, history, and realtime |
| Version History | Optional per-document version snapshots for full change tracking |
| Soft Delete | Documents are soft-deleted by default; hard deletion requires explicit opt-in |
| Authentication Integration | Works natively with SuperAuth user JWTs for row-level security |

### What Your Application Does

| Concern | Managed by Your App |
|---|---|
| Sending `x-api-key` on every request | ✅ |
| Sending `Authorization: Bearer <user_jwt>` for authenticated reads/writes | ✅ |
| Choosing which collection and document to target | ✅ |
| Choosing what data to store | ✅ |

Everything else — ID generation, rule evaluation, index validation, audit logging, usage tracking, version history, size enforcement — is handled by SuperDatabase on every request.

---

## 2. Architecture

```
External Application
        │
        │  x-api-key: superso_dev_xxxx
        │  Authorization: Bearer <user_jwt>  (optional)
        ▼
┌──────────────────┐
│   API Key        │  Validates key, resolves project, checks permission level
│   Middleware     │
└────────┬─────────┘
         │
         ▼
┌──────────────────┐
│   Optional       │  Validates user JWT when present; passes through if absent
│   User JWT       │  (anonymous requests use API key identity only)
└────────┬─────────┘
         │
         ▼
┌──────────────────────────────────────────────────────────┐
│                    Database Engine                        │
│                                                          │
│  ① Database Settings  — max size, history, realtime     │
│  ② Security Rules     — default + collection-level      │
│  ③ Rate Limits        — per-project, per-key            │
│  ④ Input Validation   — types, field paths, operators   │
│  ⑤ Index Validation   — query can execute without scan  │
│  ⑥ Database Operation — create / read / update / delete │
│  ⑦ Audit Log          — async, non-blocking             │
│  ⑧ Usage Meter        — async, non-blocking             │
└────────┬─────────────────────────────────────────────────┘
         │
         ▼
┌──────────────────┐
│   PostgreSQL     │  JSONB document storage with full ACID guarantees
│   (Neon)         │
└──────────────────┘
```

### Request Pipeline

Every SDK call and REST request travels this exact pipeline in order. No step can be skipped.

```
Request Received
      │
      ▼
  API Key Valid? ──── No ──▶ 401 Unauthorized
      │
      Yes
      ▼
  Permission OK? ──── No ──▶ 403 Forbidden
      │
      Yes
      ▼
  User JWT Valid? ─── No (if provided) ──▶ 401 Unauthorized
      │
      Yes / Absent (anonymous)
      ▼
  Settings Loaded (max_document_size_kb, max_collection_size, etc.)
      │
      ▼
  Security Rule Evaluated ──── Denied ──▶ 403 ACCESS_DENIED
      │
      Allowed
      ▼
  Input Validated ──── Invalid ──▶ 400 QUERY_INVALID / DOCUMENT_ID_INVALID
      │
      Valid
      ▼
  Index Checked (query) ──── Missing ──▶ 400 INDEX_REQUIRED
      │
      OK
      ▼
  Database Operation Executed
      │
      ▼
  Audit Log Written (async)
  Usage Meter Updated (async)
      │
      ▼
  Response Returned
```

---

## 3. API Base URL

### Development

```
http://localhost:8080/v1
```

### Production

```
https://api.superso.live/v1
```

For self-hosted deployments, substitute your configured API origin.

### URL Structure

```
https://api.superso.live  /v1       /database  /collections/:collection/documents
└── host + port ──────┘ └─ ver ─┘ └─ module ─┘ └─────────── resource ──────────────┘
```

All database endpoints are versioned under `/v1/database`. A future breaking change would be introduced under `/v2` while `/v1` remains active.

---

## 4. API Keys

Every request to SuperDatabase must carry a valid API Key. The key identifies the project and controls which operations are permitted.

### Key Format

```
superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
└─ prefix ─┘└──────────── 32 hex characters ──────────────┘
```

- `superso_dev_` → development key
- `superso_live_` → production key

### Creating API Keys

API Keys are created in the Superso dashboard under **Project → API Keys**.

### Permission Hierarchy

| Permission | Database Access |
|---|---|
| `read` | List collections, list documents, get document, execute query |
| `write` | `read` + create document, update document, patch document, batch write |
| `delete` | `write` + delete collection, delete document |

### Sending the API Key

```http
GET /v1/database/collections
x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
```

### Authenticated Requests (User-scoped)

When a user is logged in through SuperAuth, pass their access token alongside the API key. The rules engine uses the user's identity for row-level security.

```http
POST /v1/database/collections/posts/documents
x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

---

## 5. Database Engine

The Database Engine is the single, centralized execution layer for every database operation. No endpoint — regardless of SDK or REST method — bypasses this pipeline.

### Unified Execution Model

```
Every Request
      ▼
  [1] Resolve Project from API Key
  [2] Load Database Settings
  [3] Evaluate Security Rules (default + collection-level)
  [4] Validate Input Data
  [5] Check Index Requirements (queries only)
  [6] Execute Operation (PostgreSQL JSONB)
  [7] Write Audit Log  ──▶ async goroutine, never blocks response
  [8] Update Usage     ──▶ async goroutine, never blocks response
      ▼
  Return Standard Response
```

### Centralized Services

| Service | Responsibility |
|---|---|
| `CollectionService` | Collection lifecycle: create, list, get, delete, count refresh |
| `DocumentService` | Document CRUD, versioning, history, soft delete, restore |
| `QueryService` | Query parsing, filter conversion, cursor support, execution |
| `RulesService` | Rule storage, deployment, evaluation per operation |
| `SettingsService` | Project database configuration (size limits, ID policy, etc.) |
| `IndexService` | Index creation, enable/disable, query plan validation |
| `AuditService` | Async audit log writes |
| `UsageService` | Async usage counter increments |

All SDK routes and admin dashboard routes call the same underlying services. There is no duplicated business logic.

---

## 6. Collections

A **Collection** is a named group of documents. Collections are identified by a path string such as `users`, `posts`, or `users/alice/comments`. Top-level collections have no parent; subcollections are addressed via their full path.

Collections are created automatically when the first document is inserted, or explicitly via the API.

### Collection Object

```json
{
  "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
  "path": "users",
  "name": "users",
  "parent_path": null,
  "document_count": 142,
  "size_bytes": 204800,
  "created_at": "2024-06-01T08:00:00.000Z",
  "updated_at": "2024-06-15T10:30:00.000Z"
}
```

| Field | Type | Description |
|---|---|---|
| `id` | `string (UUID)` | Internal collection identifier |
| `path` | `string` | Full collection path (e.g. `users` or `users/alice/comments`) |
| `name` | `string` | Last segment of the path |
| `parent_path` | `string \| null` | Parent document path for subcollections; `null` for top-level |
| `document_count` | `integer` | Active (non-deleted) document count |
| `size_bytes` | `integer` | Total serialized size of all active documents |
| `created_at` | `string (ISO 8601)` | Creation timestamp |
| `updated_at` | `string (ISO 8601)` | Last modification timestamp |

---

## 7. Documents

A **Document** is a JSON object stored inside a collection. Documents are identified by a `doc_id` — a string generated server-side (UUID or NanoID) or provided by the caller.

### Document Object

```json
{
  "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
  "doc_id": "KdX7mNpQ9vRw2sTu",
  "collection": "users",
  "path": "users/KdX7mNpQ9vRw2sTu",
  "data": {
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "age": 29,
    "verified": true,
    "created": "2024-06-01T08:00:00Z"
  },
  "version": 3,
  "size_bytes": 128,
  "created_by": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
  "updated_by": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
  "created_at": "2024-06-01T08:00:00.000Z",
  "updated_at": "2024-06-15T10:30:00.000Z"
}
```

| Field | Type | Description |
|---|---|---|
| `id` | `string (UUID)` | Internal database row UUID |
| `doc_id` | `string` | Developer-facing document identifier |
| `collection` | `string` | Collection path |
| `path` | `string` | Full document path (`collection/doc_id`) |
| `data` | `object` | All developer-defined fields as JSONB |
| `version` | `integer` | Monotonically increasing version counter |
| `size_bytes` | `integer` | Serialized byte size of `data` |
| `created_by` | `string \| null` | User ID of the creator (when user JWT is present) |
| `updated_by` | `string \| null` | User ID of the last modifier |
| `created_at` | `string (ISO 8601)` | Creation timestamp |
| `updated_at` | `string (ISO 8601)` | Last modification timestamp |

### Soft Delete vs Hard Delete

By default, `DELETE` operations soft-delete the document: the row is marked `is_deleted = true` and excluded from all list and query results, but the data is preserved for audit and history. Hard deletion permanently removes the row and is available via the admin API only.

---

## 8. Data Types

SuperDatabase stores all document data as PostgreSQL JSONB, which natively supports the following types.

### Supported Types

| Type | JSON Representation | Example |
|---|---|---|
| `String` | `string` | `"Alice Johnson"` |
| `Integer` | `number` (no decimal) | `42` |
| `Float` | `number` (with decimal) | `3.14159` |
| `Number` | `number` | `1000000` |
| `Boolean` | `boolean` | `true` |
| `Null` | `null` | `null` |
| `Date` | `string (ISO 8601)` | `"2024-06-15"` |
| `Time` | `string (ISO 8601)` | `"10:30:00"` |
| `Timestamp` | `string (ISO 8601)` | `"2024-06-15T10:30:00Z"` |
| `UUID` | `string (UUID v4)` | `"018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a"` |
| `Object / Map` | `object` | `{"lat": 2.046, "lng": 45.341}` |
| `Array` | `array` | `["admin", "editor"]` |
| `Nested Array` | `array` | `[[1, 2], [3, 4]]` |
| `Nested Object` | `object` | `{"address": {"city": "Mogadishu"}}` |
| `Mixed Array` | `array` | `[1, "two", true, null]` |
| `GeoPoint` | `object` | `{"latitude": 2.046, "longitude": 45.341}` |
| `Binary / Bytes` | `string (base64)` | `"SGVsbG8gV29ybGQ="` |
| `Reference` | `string (path)` | `"users/KdX7mNpQ9vRw2sTu"` |
| `JSON` | `object \| array` | Any valid JSON value |
| `Custom` | Any of the above | Developer-defined |

### Type Notes

- **Timestamps** — always store in UTC ISO 8601 format with the `Z` suffix. All SDK examples follow this convention.
- **GeoPoint** — use `{"latitude": float, "longitude": float}`. The query engine supports bounding-box and proximity queries when an appropriate index exists.
- **Binary** — encode raw bytes as base64 strings before storing. The backend stores and returns the base64 string as-is.
- **References** — store a `collection/doc_id` path string. There is no automatic relationship enforcement; your application resolves references.
- **ServerTimestamp** — to set a field to the server's current UTC time at write time, use the special value `"__server_timestamp__"`. The engine replaces this sentinel with the actual timestamp before writing.
- **Increment** — to atomically increment a numeric field, use `{"__increment__": N}` as the field value in a PATCH request. The engine adds `N` to the current value atomically.

### ServerTimestamp Example

```json
{
  "data": {
    "name": "Alice",
    "last_seen": "__server_timestamp__"
  }
}
```

The response will contain:

```json
{
  "data": {
    "name": "Alice",
    "last_seen": "2024-06-15T10:30:45Z"
  }
}
```

### Atomic Increment Example

```json
PATCH /v1/database/collections/counters/documents/page_views
{
  "data": {
    "count": { "__increment__": 1 }
  }
}
```

---

## 9. Automatic Document IDs

The backend generates document IDs on every create operation that does not supply an explicit `doc_id`. SDKs **never** generate IDs themselves — the server is the sole authority.

### ID Policies

The active ID policy is configured per-project in **Database Settings → Default ID Type**.

| Policy | Format | Example | Notes |
|---|---|---|---|
| `uuid` | UUID v4 | `018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a` | Default. Globally unique. |
| `nanoid` | 20 char base62 | `KdX7mNpQ9vRw2sTuAb3Z` | URL-safe. Compact. Collision-resistant. |

### Custom IDs

Pass a `doc_id` in the request body to override the auto-generated ID. Custom IDs must:

- Contain only letters, digits, hyphens (`-`), underscores (`_`), and dots (`.`)
- Be between 1 and 128 characters
- Be unique within the collection

```json
{
  "doc_id": "alice-johnson",
  "data": {
    "name": "Alice Johnson"
  }
}
```

If the `doc_id` already exists in the collection, the server returns `409 DOCUMENT_EXISTS`.

### SDK ID Generation

When SDK developers call the equivalent of `collection.doc()` or `createDocument()` without a `doc_id`, the client sends a create request with no `doc_id` field. The backend generates and assigns the ID, which is returned in the response. The client reads the `doc_id` from the response.

```dart
// Flutter — no ID provided; backend generates one
final doc = await db.collection('users').add({
  'name': 'Alice',
  'email': 'alice@example.com',
});
print(doc.id); // "KdX7mNpQ9vRw2sTuAb3Z" — assigned by server
```

---

## 10. Batch Operations

The batch endpoint executes multiple write operations in a single HTTP request, with individual per-operation rule checking.

**`POST /v1/database/batch`**

- Maximum **500 operations** per request
- Supported operations: `create`, `update`, `patch`, `delete`
- Each operation is rule-checked independently
- Failed operations are reported in the result; other operations continue

### Request Body

```json
{
  "operations": [
    {
      "operation": "create",
      "collection": "users",
      "doc_id": "alice",
      "data": { "name": "Alice", "email": "alice@example.com" }
    },
    {
      "operation": "update",
      "collection": "users",
      "doc_id": "bob",
      "data": { "name": "Bob Updated", "verified": true }
    },
    {
      "operation": "patch",
      "collection": "counters",
      "doc_id": "totals",
      "data": { "users": { "__increment__": 1 } }
    },
    {
      "operation": "delete",
      "collection": "sessions",
      "doc_id": "expired-session-abc"
    }
  ]
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `operations` | `array` | ✅ | Array of operations (max 500) |
| `operations[].operation` | `string` | ✅ | `create`, `update`, `patch`, or `delete` |
| `operations[].collection` | `string` | ✅ | Target collection path |
| `operations[].doc_id` | `string` | ❌ on create | Document ID (auto-generated if omitted on create) |
| `operations[].data` | `object` | ✅ on create/update/patch | Document data |

### Success Response `200`

```json
{
  "success": true,
  "message": "batch complete",
  "data": {
    "succeeded": 3,
    "failed": 1,
    "errors": [
      "op[2]: patch on \"counters\" denied by security rules"
    ]
  }
}
```

| Field | Type | Description |
|---|---|---|
| `succeeded` | `integer` | Number of operations that completed successfully |
| `failed` | `integer` | Number of operations that failed |
| `errors` | `array<string>` | Human-readable error per failed operation (indexed by `op[N]`) |

### Error Responses

| Status | Code | Cause |
|---|---|---|
| `400` | `QUERY_INVALID` | Missing required fields or invalid body |
| `400` | `QUERY_LIMIT_EXCEEDED` | More than 500 operations |
| `401` | `UNAUTHORIZED` | Missing or invalid API key |
| `403` | `FORBIDDEN` | Insufficient permission level |

### Operation-Level vs Request-Level Errors

**Request-level errors** (400, 401, 403) abort the entire batch — no operations run.

**Operation-level errors** (rule denied, document not found, document too large) record a failure for that operation and continue with the next. The overall HTTP status is always `200` when the batch completes, regardless of how many individual operations failed.

### cURL

```bash
curl -X POST https://api.superso.live/v1/database/batch \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "operations": [
      { "operation": "create", "collection": "users", "data": { "name": "Alice" } },
      { "operation": "delete", "collection": "sessions", "doc_id": "old-session" }
    ]
  }'
```

### Related: Bulk Upsert

This section describes `/database/batch` — best-effort, partial-success semantics. A related but distinct endpoint exists for another multi-document use case:

- **`POST /database/bulk`** — mass upsert of `{doc_id, data}` items into a single named collection, with one rule check for the whole request instead of per-operation. See [19.15 Bulk Upsert](#1915-bulk-upsert).

---

## 11. Query System

The query engine executes structured filter, sort, and aggregation queries against a collection. All query parameters are sent as a JSON body to `POST /v1/database/query`.

### Query Object

```json
{
  "collection": "users",
  "where": [
    { "field": "age", "op": ">=", "value": 18 },
    { "field": "verified", "op": "==", "value": true }
  ],
  "order_by": [
    { "field": "created_at", "direction": "desc" }
  ],
  "limit": 20,
  "offset": 0,
  "select": ["name", "email", "age"],
  "start_after": "KdX7mNpQ9vRw2sTu"
}
```

### Query Fields

| Field | Type | Description |
|---|---|---|
| `collection` | `string` | **Required.** Target collection path |
| `where` | `array` | Filter conditions — all conditions are ANDed |
| `order_by` | `array` | Sort fields in priority order |
| `limit` | `integer` | Max results (default: 50, max: 1000) |
| `offset` | `integer` | Skip N results (for page-based pagination) |
| `select` | `array<string>` | Field projection — return only these top-level fields |
| `start_after` | `string` | Cursor — return results after this `doc_id` |
| `start_at` | `string` | Cursor — return results starting at this `doc_id` |
| `count` | `boolean` | Return total count only (no documents) |
| `distinct` | `string` | Return unique values for this field |
| `explain` | `boolean` | Run a real Postgres `EXPLAIN (ANALYZE, FORMAT JSON)` alongside this query and return it as `explain` (see "Query Explain" below). Adds one extra database round trip — only set this when diagnosing a query, not on every request. |

### Where Operators

| Operator | Meaning | Example |
|---|---|---|
| `==` | Equal | `{ "field": "status", "op": "==", "value": "active" }` |
| `!=` | Not equal | `{ "field": "status", "op": "!=", "value": "deleted" }` |
| `<` | Less than | `{ "field": "age", "op": "<", "value": 30 }` |
| `<=` | Less than or equal | `{ "field": "age", "op": "<=", "value": 30 }` |
| `>` | Greater than | `{ "field": "score", "op": ">", "value": 90 }` |
| `>=` | Greater than or equal | `{ "field": "score", "op": ">=", "value": 90 }` |
| `in` | Value in list | `{ "field": "role", "op": "in", "value": ["admin", "editor"] }` |
| `not_in` | Value not in list | `{ "field": "status", "op": "not_in", "value": ["banned"] }` |
| `array_contains` | Array field contains value | `{ "field": "tags", "op": "array_contains", "value": "featured" }` |
| `array_contains_any` | Array field contains any of | `{ "field": "tags", "op": "array_contains_any", "value": ["sale", "new"] }` |
| `between` | Value between two bounds (inclusive) | `{ "field": "age", "op": "between", "value": 18, "value2": 65 }` |
| `starts_with` | String starts with (case-sensitive) | `{ "field": "name", "op": "starts_with", "value": "Ali" }` |
| `ends_with` | String ends with (case-sensitive) | `{ "field": "email", "op": "ends_with", "value": "@example.com" }` |
| `contains` | String contains substring (case-insensitive) | `{ "field": "bio", "op": "contains", "value": "developer" }` |
| `exists` | Field is present, with any value — including an explicit JSON `null` | `{ "field": "verified_at", "op": "exists" }` |
| `not_exists` | Field is absent entirely | `{ "field": "deleted_at", "op": "not_exists" }` |
| `is_null` | Field is present AND its value is JSON `null` (stricter than `not_exists` — a missing field does not match this) | `{ "field": "cancelled_at", "op": "is_null" }` |
| `is_not_null` | Field is present with a non-null value (a missing field does not match this either) | `{ "field": "email", "op": "is_not_null" }` |
| `matches_regex` | Field's text matches a POSIX regular expression (case-sensitive) | `{ "field": "sku", "op": "matches_regex", "value": "^[A-Z]{3}-[0-9]+$" }` |
| `text_search` | Full-text word search (Postgres `to_tsvector`/`plainto_tsquery`, English) | `{ "field": "bio", "op": "text_search", "value": "backend engineer" }` |
| `has_key` | Object field contains this top-level key | `{ "field": "settings", "op": "has_key", "value": "darkMode" }` |
| `has_value` | Object field contains this exact value among its top-level values | `{ "field": "settings", "op": "has_value", "value": "dark" }` |
| `json_path` | Arbitrary PostgreSQL jsonpath expression matches the sub-document at `field` (`""`/`"$"` = document root) | `{ "field": "$", "op": "json_path", "value": "$.items[*] ? (@.price > 100)" }` |

**`exists`, `not_exists`, `is_null`, and `is_not_null` do not use `value` at all** — any value sent for them is ignored. These four are deliberately distinct: in a schemaless JSONB store, a key can be (a) entirely absent, (b) present holding a literal JSON `null`, or (c) present with a real value. `exists`/`not_exists` test (a) vs. not-(a); `is_null`/`is_not_null` test (b) vs. (c) — a missing field matches neither `is_null` nor `is_not_null`.

**`has_key` and `has_value` operate on nested objects, not arrays** — use `array_contains`/`array_contains_any` for array membership. `has_value` only matches a scalar value among an object's own top-level values; it does not recurse into nested sub-objects.

**`text_search` runs unindexed today.** The `text` index type described in §14 is not currently backed by a PostgreSQL GIN/tsvector index, so this operator performs a genuine full-text match on every call rather than faking the result — it is correct, just not yet accelerated by an index.

**`json_path` and `matches_regex` validate their pattern at the database level.** A syntactically invalid jsonpath expression or regular expression returns `400 QUERY_PATTERN_INVALID` rather than a raw database error or a silent no-match.

**Numeric comparisons (`<`, `<=`, `>`, `>=`, `between`) are NULL-safe.** Because collections are schemaless, it's normal for documents in the same collection to store different types under the same field name. A document where the filtered field is missing, or holds a non-numeric value (a string, bool, object, etc.), is simply excluded from the match — it does not cause the query to error.

### Query Response

```json
{
  "success": true,
  "message": "query executed",
  "data": {
    "documents": [
      {
        "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "doc_id": "alice",
        "collection": "users",
        "path": "users/alice",
        "data": { "name": "Alice Johnson", "email": "alice@example.com", "age": 29 },
        "version": 3,
        "size_bytes": 128,
        "created_at": "2024-06-01T08:00:00.000Z",
        "updated_at": "2024-06-15T10:30:00.000Z"
      }
    ],
    "total": 1,
    "has_more": false,
    "next_cursor": null,
    "execution_ms": 4,
    "index_used": null
  }
}
```

| Field | Type | Description |
|---|---|---|
| `documents` | `array` | Matching document objects |
| `total` | `integer` | Total matching documents (ignoring limit/offset) |
| `has_more` | `boolean` | More results exist beyond current page |
| `next_cursor` | `string \| null` | `doc_id` to pass as `start_after` for the next page |
| `execution_ms` | `integer` | Query execution time in milliseconds |
| `index_used` | `string \| null` | Reserved for a future query-plan/explain feature. The field and its wire format are stable, but no code path currently populates it — every response returns `null` today. Do not build on this field expecting a real index name. **Not the same as `explain.index_used` below**, which is populated whenever `explain: true` is set. |
| `explain` | `object \| omitted` | Present only when the request set `explain: true`. See "Query Explain" below. |

### Cursor-Based Pagination

For large datasets, cursor-based pagination is more efficient than offset pagination.

```json
// First page
{
  "collection": "users",
  "order_by": [{ "field": "created_at", "direction": "asc" }],
  "limit": 20
}

// Second page — use next_cursor from previous response
{
  "collection": "users",
  "order_by": [{ "field": "created_at", "direction": "asc" }],
  "limit": 20,
  "start_after": "alice-johnson"
}
```

**Always repeat the same `order_by` on every page.** The cursor (`start_after`/`start_at`) is resolved against whatever `order_by` you send — pass a different sort on page 2 than you used on page 1 and you'll get an inconsistent, undefined page, since the cursor and the sort would no longer agree on what "after" means. `start_after` (exclusive) and `start_at` (inclusive of the cursor document) cannot both be set on the same request — a `400 QUERY_INVALID` is returned if you do. Passing a `doc_id` that doesn't exist (or has been deleted) as either cursor also returns `400 QUERY_INVALID`, rather than silently returning an empty page.

### Count Query

```json
{
  "collection": "users",
  "where": [{ "field": "verified", "op": "==", "value": true }],
  "count": true
}
```

Response:

```json
{
  "data": {
    "documents": [],
    "total": 0,
    "count": 847
  }
}
```

### Query Explain

Setting `"explain": true` on a query runs a real PostgreSQL `EXPLAIN (ANALYZE, FORMAT JSON)` against the exact same SQL, and returns the plan alongside the normal results as `data.explain`. This is a genuine query-plan diagnostic — every field is read directly off Postgres's own plan output; nothing here is estimated, mocked, or faked. Because `EXPLAIN ANALYZE` actually re-executes the statement to gather real timing and row-count facts, this adds one extra round trip to the database — only set `explain: true` when you're actively diagnosing a query, not on every request.

Request:

```json
{
  "collection": "users",
  "where": [{ "field": "email", "op": "==", "value": "alice@example.com" }],
  "explain": true
}
```

Response:

```json
{
  "data": {
    "documents": [ /* ... */ ],
    "total": 1,
    "has_more": false,
    "next_cursor": null,
    "execution_ms": 6,
    "explain": {
      "scan_type": "Seq Scan",
      "index_used": null,
      "estimated_cost": 182.35,
      "documents_scanned": 4200,
      "documents_returned": 1,
      "planning_ms": 0.4,
      "execution_ms": 3.1,
      "raw_plan": "[{\"Plan\": {...}, \"Planning Time\": 0.4, \"Execution Time\": 3.1}]",
      "recommended_index": "{\"collection\":\"users\",\"name\":\"idx_users_email\",\"index_type\":\"single_field\",\"fields\":[{\"field\":\"email\",\"order\":\"asc\"}]}",
      "warnings": ["Sequential scan with no index covering \"email\" — consider creating the suggested index."]
    }
  }
}
```

| Field | Type | Description |
|---|---|---|
| `scan_type` | `string` | The Postgres plan node type that scans the documents table, e.g. `"Seq Scan"`, `"Index Scan"`, `"Index Only Scan"`, `"Bitmap Heap Scan"` |
| `index_used` | `string \| null` | The real Postgres index name the planner actually used, or `null` for a sequential scan |
| `estimated_cost` | `number` | Postgres's planner cost estimate for the scan node |
| `documents_scanned` | `integer` | Rows the scan node examined (returned rows plus any filtered out) |
| `documents_returned` | `integer` | Rows the scan node returned after filtering |
| `planning_ms` | `number` | Time Postgres spent planning the query |
| `execution_ms` | `number` | Time Postgres spent executing the query (distinct from the top-level `execution_ms`, which times this SDK/REST call as a whole) |
| `raw_plan` | `string` | The complete `EXPLAIN (ANALYZE, FORMAT JSON)` output, verbatim, for developers who want the full plan tree |
| `recommended_index` | `string \| null` | A ready-to-submit index-creation JSON body (same shape as the `INDEX_REQUIRED` error's suggestion in §14), present only when the plan shows a sequential scan on a field with no covering index |
| `warnings` | `array<string> \| omitted` | Human-readable notes about the plan — currently only the missing-index warning that accompanies `recommended_index` |

`recommended_index` and `warnings` are the one part of this response not read directly off the Postgres plan — the backend derives them by correlating the real scan type against the same index catalog used to enforce `INDEX_REQUIRED` (§14). Everything else is unmodified Postgres output.

### cURL

```bash
curl -X POST https://api.superso.live/v1/database/query \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "collection": "users",
    "where": [
      { "field": "verified", "op": "==", "value": true },
      { "field": "age", "op": ">=", "value": 18 }
    ],
    "order_by": [{ "field": "created_at", "direction": "desc" }],
    "limit": 10
  }'
```

---

## 12. Rules Engine

The Rules Engine enforces access control on every database operation. Rules are configured per-collection in the Superso dashboard under **Database → Security Rules**, then deployed to take effect.

### How Rules Work

Every collection either has explicit rules or falls back to the project-level default rule. The default rule denies all access until you explicitly allow it.

### Rule Structure

```json
{
  "rules": {
    "read":   true,
    "write":  false,
    "create": "auth",
    "update": "auth",
    "delete": false,
    "list":   true
  }
}
```

| Field | Applies To | Override Priority |
|---|---|---|
| `read` | `get` operations | Base read rule |
| `write` | All write operations | Base write rule |
| `create` | `POST` (create document) | Overrides `write` if set |
| `update` | `PUT` and `PATCH` | Overrides `write` if set |
| `delete` | `DELETE` | Overrides `write` if set |
| `list` | `GET` (list documents, query) | Overrides `read` if set |

### Rule Expressions

| Expression | Meaning |
|---|---|
| `true` | Allow all requests (public access) |
| `false` | Deny all requests |
| `"auth"` | Allow only authenticated users (user JWT must be valid) |
| `"public"` | Alias for `true` |
| `"deny"` | Alias for `false` |

### Default Rules (Project-Level)

```json
{
  "collection": null,
  "rules": {
    "read":  false,
    "write": false
  }
}
```

All collections inherit this deny-all default until collection-specific rules are deployed.

### Common Patterns

**Public read, authenticated write:**
```json
{
  "rules": {
    "read":   true,
    "write":  "auth",
    "delete": false
  }
}
```

**Fully public (development only):**
```json
{
  "rules": {
    "read":  true,
    "write": true
  }
}
```

**Fully private (admin only via dashboard):**
```json
{
  "rules": {
    "read":  false,
    "write": false
  }
}
```

**Allow authenticated list and read, deny create/update/delete via SDK:**
```json
{
  "rules": {
    "list":   "auth",
    "read":   "auth",
    "create": false,
    "update": false,
    "delete": false
  }
}
```

### Draft vs Deployed

Rules have two states:
- **Draft** — editable, not yet active. Changes to rules are always saved as drafts first.
- **Deployed** — live and enforced on all incoming requests. Deployment is atomic; requests in-flight at deploy time complete under the previous rules.

When a collection has no deployed rules, the project-level default applies.

### Rule Evaluation Sequence

```
Incoming Request (collection: "posts", operation: "create")
      │
      ▼
  Collection "posts" has deployed rules?
      │
  Yes ───────────────────────────────────────────────────────▶ Evaluate collection rules
  No  ──────────────────────────────────────────────────────▶ Use project default rules
                                                              │
                                                              ▼
                                               Resolve effective rule for "create":
                                               → if rules.create != null → use rules.create
                                               → else → use rules.write
                                                              │
                                                              ▼
                                               Evaluate expression:
                                               → true  → ALLOW
                                               → false → DENY (ACCESS_DENIED 403)
                                               → "auth" → ALLOW if userID != null
                                                         DENY  if userID == null
```

---

## 13. Database Settings

Every SuperDatabase project has a settings configuration that controls how the database behaves. Settings take effect immediately and apply to all SDK, REST, and dashboard operations without redeployment.

### Settings Reference

| Setting | Type | Default | Description |
|---|---|---|---|
| `default_id_type` | `string` | `uuid` | Auto-generated document ID format: `uuid` or `nanoid` |
| `max_document_size_kb` | `integer` | `0` (unlimited) | Maximum allowed size of a single document's `data` field in KB. `0` = no limit |
| `max_collection_size` | `integer` | `0` (unlimited) | Maximum document count per collection. `0` = no limit |
| `history_enabled` | `boolean` | `false` | Record a version snapshot on every create, update, and delete |
| `history_max_versions` | `integer` | `100` | Maximum version snapshots stored per document |
| `audit_enabled` | `boolean` | `true` | Write an audit log entry for every database operation |
| `realtime_enabled` | `boolean` | `false` | Reserved for a future per-project realtime toggle. Not currently read anywhere — `database.document.*` events (see [docs/realtime.md](./realtime.md) §8/§14) are published for every project regardless of this setting's value |
| `offline_enabled` | `boolean` | `false` | Enable offline queue and sync (future feature) |

### Settings and the Engine

Database Settings are loaded at the start of every request as step ① of the Database Engine pipeline. The engine enforces them before executing the operation:

- **`max_document_size_kb`** — evaluated on every `POST`, `PUT`, and `PATCH`. Returns `413 DOCUMENT_TOO_LARGE` if exceeded.
- **`max_collection_size`** — evaluated on every `POST` (create document). Returns `400 COLLECTION_LIMIT_REACHED` if exceeded.
- **`default_id_type`** — applied when no `doc_id` is provided on document creation.
- **`history_enabled`** — when true, a snapshot of the previous document state is written to the history log on every write.
- **`audit_enabled`** — when true (default), every operation is recorded in the audit log. Disabling this reduces write load but eliminates the audit trail.

### Viewing Settings

```bash
curl -X GET https://api.superso.live/api/v1/projects/{projectId}/database/settings \
  -H "Authorization: Bearer <admin_jwt>"
```

### Updating Settings

```bash
curl -X PUT https://api.superso.live/api/v1/projects/{projectId}/database/settings \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin_jwt>" \
  -d '{
    "default_id_type": "nanoid",
    "max_document_size_kb": 512,
    "history_enabled": true
  }'
```

---

## 14. Index Engine

Indexes improve query performance. When a query uses a filter or sort on a non-indexed field and the result set is large, the engine returns a structured error suggesting the required index rather than executing a slow full-table scan.

### Index Types

| Type | Use Case |
|---|---|
| `btree` (default) | Equality, range comparisons, sorting |
| `hash` | Fast equality lookups only |
| `gin` | Full-text search, array operators (`array_contains`) |
| `unique` | Enforce uniqueness across all documents in a collection |
| `partial` | Index only documents matching a filter condition |
| `ttl` | Automatically expire documents after a set duration |
| `text` | Full-text search with language stemming |

### Creating an Index

```bash
curl -X POST https://api.superso.live/api/v1/projects/{projectId}/database/indexes \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin_jwt>" \
  -d '{
    "collection": "users",
    "name": "idx_users_age",
    "fields": ["age"],
    "type": "btree"
  }'
```

### Missing Index Error

When a query requires an index that does not exist, the engine returns:

```json
{
  "success": false,
  "error": {
    "code": "INDEX_REQUIRED",
    "message": "query on field \"age\" requires an index. Create: {\"collection\":\"users\",\"name\":\"idx_users_age\",\"index_type\":\"single_field\",\"fields\":[{\"field\":\"age\",\"order\":\"asc\"}]}"
  }
}
```

This structured suggestion is machine-readable — it's a ready-to-submit body for `POST /database/indexes` in this engine's actual accepted shape (`index_type` + `fields[].field`/`order`, not the generic `"type": "btree"` some external references use). Note that index management is an admin/dashboard-only capability (`/api/v1/projects/:projectId/database/indexes`, requiring an admin JWT — see §26) — the `supersosdk` package's external-app-facing surface (`/v1/database/*`, API-key auth) has no index endpoints at all, so an application receiving `INDEX_REQUIRED` cannot create the suggested index itself; it can only surface the message to a developer, who creates the index from the dashboard or via the admin API.

This check only triggers once a collection exceeds an internal scan-size threshold (currently 1,000 documents) — small collections are always served with a full scan regardless of indexing, since that's fast enough not to matter. A field counts as "indexed" only when it is the *leading* field of a ready index, matching the compound-index rule below — `created_at` and `updated_at` are always exempt, since every collection already has a permanent physical index on both.

### Compound Indexes

For queries that filter or sort on multiple fields, create a compound index:

```json
{
  "collection": "posts",
  "name": "idx_posts_user_date",
  "fields": ["user_id", "created_at"],
  "type": "btree"
}
```

Order matters: a compound index on `[user_id, created_at]` satisfies queries that filter on `user_id`, or filter on `user_id` and sort on `created_at`, but not queries that filter only on `created_at`.

---

## 15. Usage Meter

SuperDatabase automatically tracks usage metrics for every project in real time. All tracking is asynchronous — it never blocks or slows down database responses.

### Tracked Metrics

| Metric | Incremented On |
|---|---|
| `reads` | Every `GET` (get document, list documents) |
| `writes` | Every `POST`, `PUT`, `PATCH` (create, update, patch document) |
| `deletes` | Every `DELETE` |
| `queries` | Every `POST /database/query` execution |
| `bandwidth_bytes` | Sum of serialized document bytes returned or written |
| `errors` | Every 4xx or 5xx response |
| `total_ms` | Cumulative execution time across all requests |
| `sdk_requests` | Requests originating from SDK (API key) routes |

### Viewing Usage

Usage data is available from the dashboard under **Database → Usage** or via the admin API:

```bash
curl -X GET "https://api.superso.live/api/v1/projects/{projectId}/database/usage?from=2024-06-01&to=2024-06-30" \
  -H "Authorization: Bearer <admin_jwt>"
```

Usage is aggregated by calendar day (UTC). Each day's totals accumulate throughout the day and reset at midnight UTC.

---

## 16. Audit Logs

Every database operation is recorded in the audit log. Audit log writes are asynchronous — they never add latency to database responses.

### Logged Fields

| Field | Description |
|---|---|
| `project_id` | Project that owns the operation |
| `collection` | Target collection path |
| `document_id` | Target document `doc_id` (if applicable) |
| `operation` | `create`, `read`, `update`, `delete`, `list`, `query` |
| `result` | `success` or `error` |
| `actor_type` | `sdk`, `rest`, `dashboard`, or `system` |
| `actor_id` | User ID (from JWT) or API key ID |
| `ip_address` | Client IP address |
| `duration_ms` | Time to complete the operation |
| `read_bytes` | Bytes read from storage |
| `write_bytes` | Bytes written to storage |
| `timestamp` | UTC timestamp of the operation |

### Viewing Audit Logs

```bash
curl -X GET "https://api.superso.live/api/v1/projects/{projectId}/database/logs?collection=users&operation=delete&actor_id=usr_123&from=2026-07-01&to=2026-07-21&limit=50" \
  -H "Authorization: Bearer <admin_jwt>"
```

Filter parameters:

| Parameter | Type | Description |
|---|---|---|
| `collection` | `string` | Filter by collection path |
| `operation` | `string` | Filter by operation type |
| `document_id` | `string` | Filter by target document ID |
| `actor_id` | `string` | Filter by the user ID or API key ID that performed the operation |
| `from` | `string` | Only include entries at or after this time. Accepts an RFC3339 timestamp or a bare `YYYY-MM-DD` date; a bare date anchors to UTC midnight at the start of that day |
| `to` | `string` | Only include entries at or before this time. Accepts an RFC3339 timestamp or a bare `YYYY-MM-DD` date; a bare date anchors to the last instant of that day, so `from=to=2026-07-21` still matches the whole day |
| `limit` | `integer` | Results per page (default 50) |
| `offset` | `integer` | Pagination offset |

`from`/`to` bound `created_at` and are both inclusive. Passing a `from` later than `to` returns `400 AUDIT_FILTER_INVALID`, as does an unparseable date/timestamp.

### Operational Request Logging

Separate from the queryable Audit Logs above (which live in Postgres and are aggregated per-document), every request to a database endpoint — SDK (`/v1/database/*`) or Admin dashboard (`/api/v1/projects/:projectId/database/*`) — emits one structured log line to the server's standard log output, covering both successes and failures:

```
level=INFO msg="database request" operation="PATCH /v1/database/collections/:collection/documents/:docId" status=200 success=true duration_ms=14 request_id="8f2a1b3c-..." collection=notes doc_id=dfd91ca5-e112-413c-9a2b-20a18569fe3f project_id="8f5ae7ed-..." user_id="d80b34fd-..."
```

Level is `INFO` for 2xx/3xx, `WARN` for 4xx, `ERROR` for 5xx. This is intended for operators tailing/grepping server logs or shipping them to a log aggregator — it is not exposed through any API endpoint. Every response also carries an `X-Request-Id` header (generated if the caller didn't send one), which appears as `request_id` in both this log line and in the `details` object of any error response for that request (see [18. Error Codes](#18-error-codes)), so a support request can be correlated directly to its server log line.

---

## 17. Response Format

Every SuperDatabase endpoint returns the same JSON envelope.

### Success Response

```json
{
  "success": true,
  "message": "document created",
  "data": { }
}
```

| Field | Type | Description |
|---|---|---|
| `success` | `boolean` | Always `true` on success |
| `message` | `string` | Human-readable description of the outcome |
| `data` | `object \| array \| null` | The primary response payload |

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "DOCUMENT_NOT_FOUND",
    "message": "document not found",
    "details": {
      "operation": "GET /v1/database/collections/:collection/documents/:docId",
      "collection": "notes",
      "doc_id": "dfd91ca5-e112-413c-9a2b-20a18569fe3f",
      "project_id": "8f5ae7ed-...",
      "user_id": "d80b34fd-...",
      "request_id": "8f2a1b3c-...",
      "timestamp": "2026-07-21T13:39:04Z"
    }
  }
}
```

| Field | Type | Description |
|---|---|---|
| `success` | `boolean` | Always `false` on error |
| `error.code` | `string` | Machine-readable error code — switch on this in SDK clients |
| `error.message` | `string` | Human-readable description |
| `error.details` | `object \| null` | Structured debugging context. Fields present depend on what's known for the request — `operation`, `collection`, `doc_id`, `project_id`, `user_id`, `request_id`, `timestamp` are populated when applicable; absent fields are simply omitted rather than sent empty. `request_id` matches the `X-Request-Id` response header and the corresponding server log line (see [16. Audit Logs — Operational Request Logging](#operational-request-logging)) — quote it when reporting an issue. |

> **SDK clients must always switch on `error.code`, never on `error.message`.** Messages may be localized or improved over time; codes are stable across versions. `error.details` is for humans and logs, not for branching application logic.

### Paginated Response

List endpoints return pagination metadata inside `data`:

```json
{
  "success": true,
  "message": "documents loaded",
  "data": {
    "documents": [ ... ],
    "total": 847,
    "has_more": true,
    "next_cursor": "alice-johnson"
  }
}
```

---

## 18. Error Codes

All database errors carry a machine-readable `code` field. Your SDK or application should switch on this code to handle errors correctly.

### Complete Error Code Table

| HTTP Status | Code | Description |
|---|---|---|
| `400` | `COLLECTION_PATH_INVALID` | Collection path contains invalid characters or segments |
| `400` | `DOCUMENT_ID_INVALID` | Document ID contains invalid characters |
| `400` | `RESERVED_FIELD_CONFLICT` | `data` payload contains a top-level key matching a reserved system *identity* field name — `id`, `doc_id`, `collection`, `path`, `project_id`, `version`, `size_bytes`, `created_by`, `updated_by`, `is_deleted` (see Architecture Principles, Principle 2). `created_at`/`updated_at`/`deleted_at` are NOT in this list — they are always accepted inside `data` as client-supplied event timestamps. |
| `400` | `QUERY_PATTERN_INVALID` | `matches_regex` or `json_path` pattern is malformed |
| `400` | `QUERY_INVALID` | Query body is missing required fields or has invalid structure |
| `400` | `QUERY_OPERATOR_UNKNOWN` | Unknown filter operator used in `where` clause |
| `400` | `QUERY_FIELD_INVALID` | Field path in query is invalid or empty |
| `400` | `QUERY_LIMIT_EXCEEDED` | Query `limit` exceeds maximum allowed value (1000) or batch exceeds 500 |
| `400` | `INDEX_INVALID` | Index definition is malformed |
| `400` | `INDEX_TYPE_UNKNOWN` | Unrecognized index type |
| `400` | `INDEX_REQUIRED` | Query filters or sorts on a field with no covering index, and the collection is large enough that a full scan would be slow. `error.message` embeds a ready-to-submit index suggestion. |
| `400` | `RULES_INVALID` | Security rules definition contains invalid expressions |
| `400` | `SETTINGS_INVALID` | Database settings contain invalid values |
| `400` | `COLLECTION_LIMIT_REACHED` | Collection has reached `max_collection_size` |
| `400` | `SAVED_QUERY_INVALID` | Saved query name or definition is invalid (admin dashboard only) |
| `401` | `MISSING_API_KEY` | No `x-api-key` header (or `?api_key=` query param) present on the request |
| `401` | `INVALID_API_KEY` | API key is unrecognized, inactive, or expired |
| `403` | `INSUFFICIENT_PERMISSIONS` | API key's permission level (`read`/`write`/`delete`) does not cover the attempted operation |
| `403` | `ACCESS_DENIED` | Operation denied by collection security rules |
| `404` | `COLLECTION_NOT_FOUND` | Target collection does not exist |
| `404` | `DOCUMENT_NOT_FOUND` | Target document does not exist or has been deleted |
| `404` | `INDEX_NOT_FOUND` | Index with the specified ID does not exist |
| `404` | `VERSION_NOT_FOUND` | Requested document version does not exist in history |
| `404` | `SAVED_QUERY_NOT_FOUND` | Saved query with the specified ID does not exist (admin dashboard only) |
| `404` | `QUERY_HISTORY_NOT_FOUND` | Query history entry with the specified ID does not exist (admin dashboard only) |
| `409` | `COLLECTION_EXISTS` | Collection with this path already exists |
| `409` | `DOCUMENT_EXISTS` | Document with this `doc_id` already exists in the collection |
| `409` | `INDEX_EXISTS` | An index with this name already exists |
| `409` | `SAVED_QUERY_EXISTS` | A saved query with this name already exists in the project (admin dashboard only) |
| `413` | `DOCUMENT_TOO_LARGE` | Document `data` exceeds the `max_document_size_kb` setting |
| `429` | `RATE_LIMIT` | Too many requests — back off and retry |
| `500` | `INTERNAL_ERROR` | An unexpected internal server error occurred |

### Handling Errors in Code

```typescript
// TypeScript / React
const res = await fetch('/v1/database/collections/users/documents/alice', {
  headers: { 'x-api-key': API_KEY },
});
const body = await res.json();

if (!body.success) {
  switch (body.error?.code) {
    case 'DOCUMENT_NOT_FOUND':
      // Show 404 UI
      break;
    case 'ACCESS_DENIED':
      // Redirect to login
      break;
    case 'RATE_LIMIT':
      // Implement exponential backoff
      break;
    default:
      console.error('Database error:', body.error);
  }
}
```

---

## 19. REST API Reference

All SDK endpoints use:
- **Base URL:** `https://api.superso.live/v1`
- **Required Header:** `x-api-key: <your_api_key>`
- **Optional Header:** `Authorization: Bearer <user_access_token>`

---

### 19.1 List Collections

Returns all top-level collections for the project.

**`GET /database/collections`**

| Header | Value |
|---|---|
| `x-api-key` | Your API key (read permission) |

**Query Parameters**

| Parameter | Type | Description |
|---|---|---|
| `parent_path` | `string` | Filter to subcollections of this document path |

**Success Response `200`**

```json
{
  "success": true,
  "message": "collections loaded",
  "data": [
    {
      "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
      "path": "users",
      "name": "users",
      "parent_path": null,
      "document_count": 142,
      "size_bytes": 204800,
      "created_at": "2024-06-01T08:00:00.000Z",
      "updated_at": "2024-06-15T10:30:00.000Z"
    }
  ]
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `401` | `UNAUTHORIZED` | Missing or invalid API key |
| `403` | `FORBIDDEN` | Key lacks read permission |

**cURL**

```bash
curl -X GET https://api.superso.live/v1/database/collections \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 19.2 Create Collection

Creates a new collection explicitly. Collections are also created automatically on first document insert.

**`POST /database/collections`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | Your API key (write permission) |

**Request Body**

```json
{
  "path": "posts",
  "name": "posts"
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `path` | `string` | ✅ | Collection path (e.g. `users` or `users/alice/comments`) |
| `name` | `string` | ❌ | Display name; defaults to last path segment |
| `parent_path` | `string` | ❌ | Parent document path for subcollections |

**Success Response `201`**

```json
{
  "success": true,
  "message": "collection created",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "path": "posts",
    "name": "posts",
    "parent_path": null,
    "document_count": 0,
    "size_bytes": 0,
    "created_at": "2024-06-15T10:30:00.000Z",
    "updated_at": "2024-06-15T10:30:00.000Z"
  }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `400` | `COLLECTION_PATH_INVALID` | Path contains invalid characters |
| `409` | `COLLECTION_EXISTS` | Collection already exists at this path |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/database/collections \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{ "path": "posts", "name": "posts" }'
```

---

### 19.3 Get Collection

Returns metadata for a single collection.

**`GET /database/collections/:collection`**

| Header | Value |
|---|---|
| `x-api-key` | Your API key (read permission) |

**Path Parameters**

| Parameter | Description |
|---|---|
| `:collection` | Collection path (e.g. `users`) |

**Success Response `200`**

```json
{
  "success": true,
  "message": "collection loaded",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "path": "users",
    "name": "users",
    "parent_path": null,
    "document_count": 142,
    "size_bytes": 204800,
    "created_at": "2024-06-01T08:00:00.000Z",
    "updated_at": "2024-06-15T10:30:00.000Z"
  }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `404` | `COLLECTION_NOT_FOUND` | No collection at this path |

**cURL**

```bash
curl -X GET https://api.superso.live/v1/database/collections/users \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 19.4 Delete Collection

#### Dashboard permanent deletion (admin API)

Data Explorer's **Delete collection** action uses
`DELETE /api/v1/projects/{projectId}/database/collections/{collectionPath}`
with a developer Bearer JWT and a JSON body:

```json
{"confirmation_name":"exact collection display name"}
```

The server checks the authenticated developer owns the project and compares
`confirmation_name` with the collection's stored name exactly (case and
whitespace matter). Missing authentication returns `401`, another project's
developer returns `403`, a missing/mismatched confirmation returns `400`, and
an absent collection returns `404`.

This dashboard operation **permanently removes** all active and soft-deleted
documents, their revision history, and collection metadata at the selected
path and every slash-delimited descendant collection path. It runs as one
PostgreSQL transaction using bulk SQL, without the SDK's 500-operation batch
limit. Literal path matching protects similarly named sibling collections.
An existing `db_audit_logs` collection-delete record stores the actor, count,
and permanent/recursive flags; it contains no document contents. Any database
or audit failure rolls the whole operation back and returns an error. A lost
network response may leave the client uncertain; refresh before retrying.

Concurrent writes are paused by transaction-scoped table write locks because
existing SDK batch writers bypass the collection service; reads remain
available. Lock waits fail after 5 seconds and statements after 60 seconds,
returning failure rather than reporting a partial deletion. A future write
after commit can recreate a collection normally. Project-level settings,
saved queries, security rules, index definitions, and historical audit records
are retained. There is no separate reserved/system collection naming policy
in this document-store module: its relational internal tables are not Data
Explorer collections. The SDK endpoint below retains its existing contract;
the dashboard's explicit permanent deletion does not change document-level
soft-delete/restore behavior.

After confirmed success Data Explorer clears document selections, history and
edit dialogs, invalidates pending document responses, and reloads collections.

#### SDK endpoint

Deletes a collection and all of its documents.

**`DELETE /database/collections/:collection`**

| Header | Value |
|---|---|
| `x-api-key` | Your API key (delete permission) |

**Success Response `200`**

```json
{
  "success": true,
  "message": "collection deleted",
  "data": null
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `403` | `ACCESS_DENIED` | Collection rules deny delete |
| `404` | `COLLECTION_NOT_FOUND` | No collection at this path |

**cURL**

```bash
curl -X DELETE https://api.superso.live/v1/database/collections/old-data \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 19.5 List Documents

Returns a paginated list of documents in a collection.

**`GET /database/collections/:collection/documents`**

| Header | Value |
|---|---|
| `x-api-key` | Your API key (read permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

**Query Parameters**

| Parameter | Type | Default | Description |
|---|---|---|---|
| `limit` | `integer` | `50` | Results per page (max 1000) |
| `offset` | `integer` | `0` | Results to skip |

**Success Response `200`**

```json
{
  "success": true,
  "message": "documents loaded",
  "data": {
    "documents": [
      {
        "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "doc_id": "alice",
        "collection": "users",
        "path": "users/alice",
        "data": { "name": "Alice Johnson", "email": "alice@example.com" },
        "version": 3,
        "size_bytes": 128,
        "created_at": "2024-06-01T08:00:00.000Z",
        "updated_at": "2024-06-15T10:30:00.000Z"
      }
    ],
    "total": 142,
    "has_more": true
  }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `403` | `ACCESS_DENIED` | Collection rules deny list |

**cURL**

```bash
curl -X GET "https://api.superso.live/v1/database/collections/users/documents?limit=20&offset=0" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 19.6 Create Document

Creates a new document in a collection. If no `doc_id` is provided, the backend generates one according to the project's Default ID Type setting.

**`POST /database/collections/:collection/documents`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | Your API key (write permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

**Request Body**

```json
{
  "data": {
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "age": 29,
    "verified": false,
    "tags": ["new", "trial"],
    "address": {
      "city": "Mogadishu",
      "country": "SO"
    },
    "created": "__server_timestamp__"
  }
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `doc_id` | `string` | ❌ | Custom document ID; auto-generated if omitted |
| `data` | `object` | ✅ | Document fields as a JSON object |

**Success Response `201`**

```json
{
  "success": true,
  "message": "document created",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "doc_id": "KdX7mNpQ9vRw2sTuAb3Z",
    "collection": "users",
    "path": "users/KdX7mNpQ9vRw2sTuAb3Z",
    "data": {
      "name": "Alice Johnson",
      "email": "alice@example.com",
      "age": 29,
      "verified": false,
      "tags": ["new", "trial"],
      "address": { "city": "Mogadishu", "country": "SO" },
      "created": "2024-06-15T10:30:00Z"
    },
    "version": 1,
    "size_bytes": 256,
    "created_by": null,
    "updated_by": null,
    "created_at": "2024-06-15T10:30:00.000Z",
    "updated_at": "2024-06-15T10:30:00.000Z"
  }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `400` | `DOCUMENT_ID_INVALID` | Custom `doc_id` contains invalid characters |
| `400` | `QUERY_INVALID` | Malformed request body |
| `403` | `ACCESS_DENIED` | Collection rules deny create |
| `409` | `DOCUMENT_EXISTS` | Document with this `doc_id` already exists |
| `413` | `DOCUMENT_TOO_LARGE` | `data` exceeds `max_document_size_kb` |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/database/collections/users/documents \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "data": {
      "name": "Alice Johnson",
      "email": "alice@example.com",
      "age": 29
    }
  }'
```

---

### 19.7 Create Document with Custom ID

Same endpoint as above — include `doc_id` in the body.

```bash
curl -X POST https://api.superso.live/v1/database/collections/users/documents \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "doc_id": "alice-johnson",
    "data": {
      "name": "Alice Johnson",
      "email": "alice@example.com"
    }
  }'
```

---

### 19.8 Get Document

Returns a single document by its `doc_id`.

**`GET /database/collections/:collection/documents/:docId`**

| Header | Value |
|---|---|
| `x-api-key` | Your API key (read permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

**Path Parameters**

| Parameter | Description |
|---|---|
| `:collection` | Collection path |
| `:docId` | Document ID |

**Success Response `200`**

```json
{
  "success": true,
  "message": "document loaded",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "doc_id": "alice-johnson",
    "collection": "users",
    "path": "users/alice-johnson",
    "data": {
      "name": "Alice Johnson",
      "email": "alice@example.com",
      "age": 29
    },
    "version": 1,
    "size_bytes": 128,
    "created_at": "2024-06-15T10:30:00.000Z",
    "updated_at": "2024-06-15T10:30:00.000Z"
  }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `403` | `ACCESS_DENIED` | Collection rules deny read |
| `404` | `DOCUMENT_NOT_FOUND` | Document does not exist |

**cURL**

```bash
curl -X GET https://api.superso.live/v1/database/collections/users/documents/alice-johnson \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 19.9 Replace Document (Full Update)

Replaces the entire `data` field of a document. All existing fields not present in the request body are removed.

**`PUT /database/collections/:collection/documents/:docId`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | Your API key (write permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

**Request Body**

```json
{
  "data": {
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "age": 30,
    "verified": true
  }
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "document updated",
  "data": { ... }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `403` | `ACCESS_DENIED` | Collection rules deny update |
| `404` | `DOCUMENT_NOT_FOUND` | Document does not exist |
| `413` | `DOCUMENT_TOO_LARGE` | New `data` exceeds size limit |

**cURL**

```bash
curl -X PUT https://api.superso.live/v1/database/collections/users/documents/alice-johnson \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{ "data": { "name": "Alice M. Johnson", "email": "alice@example.com", "age": 30 } }'
```

---

### 19.10 Update Document (Partial Merge)

Merges the provided fields into the existing document. Only specified top-level keys are changed; all other fields are preserved.

**`PATCH /database/collections/:collection/documents/:docId`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | Your API key (write permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

**Request Body**

```json
{
  "data": {
    "age": 30,
    "verified": true,
    "last_login": "__server_timestamp__",
    "login_count": { "__increment__": 1 }
  }
}
```

Only the fields listed in `data` are modified. Other fields in the existing document (`name`, `email`, etc.) remain unchanged.

**Success Response `200`**

```json
{
  "success": true,
  "message": "document patched",
  "data": { ... }
}
```

**cURL**

```bash
curl -X PATCH https://api.superso.live/v1/database/collections/users/documents/alice-johnson \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{ "data": { "verified": true, "login_count": { "__increment__": 1 } } }'
```

---

### 19.11 Delete Document

Soft-deletes a document. The document is excluded from all list, get, and query results but is preserved for audit and history purposes.

**`DELETE /database/collections/:collection/documents/:docId`**

| Header | Value |
|---|---|
| `x-api-key` | Your API key (delete permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

**Success Response `200`**

```json
{
  "success": true,
  "message": "document deleted",
  "data": null
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `403` | `ACCESS_DENIED` | Collection rules deny delete |
| `404` | `DOCUMENT_NOT_FOUND` | Document does not exist |

**cURL**

```bash
curl -X DELETE https://api.superso.live/v1/database/collections/users/documents/alice-johnson \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 19.12 Execute Query

Runs a structured query against a collection.

**`POST /database/query`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | Your API key (read permission) |
| `Authorization` | `Bearer <user_jwt>` (optional) |

See [Section 11: Query System](#11-query-system) for the full request body and operator reference.

**cURL**

```bash
curl -X POST https://api.superso.live/v1/database/query \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "collection": "users",
    "where": [{ "field": "verified", "op": "==", "value": true }],
    "limit": 10
  }'
```

---

### 19.13 Batch Write

Executes multiple write operations in a single request, **best-effort**: each operation is checked and applied independently, so a mix of successes and failures in the same request is normal and expected. This endpoint always returns `200`, even if every operation failed — check `failed`/`errors` in the response body, not the HTTP status.

**`POST /database/batch`**

See [Section 10: Batch Operations](#10-batch-operations) for the full request body and response reference.

---

### 19.15 Bulk Upsert

Mass-upserts many documents into a single collection in one request. Distinct from Batch Write: it targets one collection, accepts a flat list of `{doc_id, data}` items instead of typed operations, and checks the write rule once for the whole collection rather than per document.

**`POST /database/bulk`**

```json
{
  "collection": "products",
  "documents": [
    { "doc_id": "sku_1", "data": { "name": "Widget", "price": 9.99 } },
    { "doc_id": "sku_2", "data": { "name": "Gadget", "price": 19.99 } }
  ]
}
```

Omit `doc_id` on any item to let the server generate one. Up to 500 documents per request (`QUERY_LIMIT_EXCEEDED` above that).

**Success Response `200`**

```json
{
  "success": true,
  "message": "bulk upsert complete",
  "data": { "succeeded": 2, "failed": 0, "errors": [] }
}
```

Best-effort like Batch Write — always `200`; check `failed`/`errors` for per-document failures.

---

### 19.16 Count

Returns only the number of documents matching a query, without fetching the documents themselves. Cheaper than `POST /database/query` with `count: true` for count-only use cases, and takes the exact same body.

**`POST /database/count`**

```json
{ "collection": "orders", "where": [{ "field": "status", "op": "==", "value": "paid" }] }
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "count complete",
  "data": { "count": 42, "total": 42 }
}
```

---

### 19.17 Exists

Checks whether a document — or any document matching a query — exists, without returning document data.

**`POST /database/exists`**

Mode 1 — specific document, by `doc_id`:

```json
{ "collection": "users", "doc_id": "usr_123" }
```

```json
{
  "success": true,
  "message": "exists check complete",
  "data": { "exists": true, "collection": "users", "doc_id": "usr_123" }
}
```

Mode 2 — query, when `doc_id` is omitted (returns `true` if any document matches):

```json
{ "collection": "users", "where": [{ "field": "email", "op": "==", "value": "a@b.com" }] }
```

```json
{
  "success": true,
  "message": "exists check complete",
  "data": { "exists": true, "collection": "users", "execution_ms": 3 }
}
```

---

### 19.18 Restore Document

Un-deletes a soft-deleted document (see [7. Documents — Soft Delete vs Hard Delete](#soft-delete-vs-hard-delete)). This is the recovery path referenced in [24. Troubleshooting — "DOCUMENT_NOT_FOUND" for a document that exists in the dashboard](#document_not_found-for-a-document-that-exists-in-the-dashboard).

**`POST /database/collections/:collection/documents/:docId/restore`**

No request body. Returns the restored document, identical in shape to [19.8 Get Document](#198-get-document).

```json
{
  "success": true,
  "message": "document restored",
  "data": { "doc_id": "usr_123", "collection": "users", "data": { "...": "..." }, "version": 4, "...": "..." }
}
```

`404 DOCUMENT_NOT_FOUND` if no document — deleted or not — exists at that path.

---

### 19.19 Update Collection (Rename)

Renames a collection's display name.

**`PATCH /database/collections/:collection`**

```json
{ "new_name": "Customer Orders" }
```

`400 QUERY_INVALID` if `new_name` is missing. Returns the updated collection object, same shape as [19.3 Get Collection](#193-get-collection). This does not move or copy documents — `:collection` (the path) is unchanged; only the human-readable `name` is updated.

---

### 19.20 Short-Form Aliases (Firestore-Style)

Every document endpoint under `/database/collections/:collection/documents[...]` also has a shorter, Firestore-style alias that drops the `collections`/`documents` segments. Both forms call the exact same handler and behave identically — the short form is purely a convenience for developers coming from a Firestore-style mental model.

| Long form | Short form |
|---|---|
| `GET /database/collections/:collection/documents` | `GET /database/:collection` |
| `POST /database/collections/:collection/documents` | `POST /database/:collection` |
| `GET /database/collections/:collection/documents/:docId` | `GET /database/:collection/:docId` |
| `POST /database/collections/:collection/documents/:docId` *(create with ID in URL)* | `POST /database/:collection/:docId` |
| `PUT /database/collections/:collection/documents/:docId` | `PUT /database/:collection/:docId` |
| `PATCH /database/collections/:collection/documents/:docId` | `PATCH /database/:collection/:docId` |
| `DELETE /database/collections/:collection/documents/:docId` | `DELETE /database/:collection/:docId` |
| `POST /database/collections/:collection/documents/:docId/restore` | `POST /database/:collection/:docId/restore` |

Static segments (`collections`, `query`, `count`, `exists`, `batch`, `bulk`) always take priority over the short-form `:collection` parameter, so a collection literally named `query` or `batch` is still safely reachable — you must use its long form (`/database/collections/query/documents`) since the short form (`/database/query`) is reserved for the query endpoint. This is a routing precedence rule, not a naming restriction the server enforces; the SDK always uses the long form internally for exactly this reason.

---

### Endpoint Quick Reference

| Method | Path | Permission | Description |
|---|---|---|---|
| `GET` | `/database/collections` | read | List all collections |
| `POST` | `/database/collections` | write | Create collection |
| `GET` | `/database/collections/:collection` | read | Get collection metadata |
| `PATCH` | `/database/collections/:collection` | write | Rename collection |
| `DELETE` | `/database/collections/:collection` | delete | Delete collection |
| `GET` | `/database/collections/:col/documents` | read | List documents |
| `POST` | `/database/collections/:col/documents` | write | Create document |
| `GET` | `/database/collections/:col/documents/:id` | read | Get document |
| `PUT` | `/database/collections/:col/documents/:id` | write | Replace document |
| `PATCH` | `/database/collections/:col/documents/:id` | write | Merge document |
| `DELETE` | `/database/collections/:col/documents/:id` | delete | Soft-delete document |
| `POST` | `/database/collections/:col/documents/:id/restore` | write | Restore soft-deleted document |
| `POST` | `/database/query` | read | Execute query |
| `POST` | `/database/count` | read | Count matching documents |
| `POST` | `/database/exists` | read | Check document/query existence |
| `POST` | `/database/batch` | write | Batch write operations (best-effort, partial success) |
| `POST` | `/database/bulk` | write | Bulk upsert into one collection |
| `GET` | `/database/:collection` | read | List documents (short form) |
| `POST` | `/database/:collection` | write | Create document (short form) |
| `GET` | `/database/:collection/:docId` | read | Get document (short form) |
| `PUT` | `/database/:collection/:docId` | write | Replace document (short form) |
| `PATCH` | `/database/:collection/:docId` | write | Merge document (short form) |
| `DELETE` | `/database/:collection/:docId` | delete | Soft-delete document (short form) |
| `POST` | `/database/:collection/:docId/restore` | write | Restore document (short form) |

---

## 20. SDK Examples

Every SDK wraps the same REST API. All business logic — ID generation, rule evaluation, size enforcement — runs on the server. SDKs are thin HTTP clients.

---

### 20.1 Flutter / Dart

```dart
// lib/services/database.dart

import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:flutter_dotenv/flutter_dotenv.dart';

class Database {
  static final String _base = dotenv.env['API_BASE_URL']!;
  static final String _key  = dotenv.env['API_KEY']!;

  static Map<String, String> _headers({String? userJwt}) => {
    'Content-Type': 'application/json',
    'x-api-key': _key,
    if (userJwt != null) 'Authorization': 'Bearer $userJwt',
  };

  // ── Collections ──────────────────────────────────────────────────────────
  static Future<List<dynamic>> listCollections() async {
    final res = await http.get(
      Uri.parse('$_base/database/collections'),
      headers: _headers(),
    );
    final body = jsonDecode(res.body);
    return body['data'] as List;
  }

  // ── Documents ────────────────────────────────────────────────────────────
  static Future<Map<String, dynamic>> createDocument(
    String collection,
    Map<String, dynamic> data, {
    String? docId,
    String? userJwt,
  }) async {
    final res = await http.post(
      Uri.parse('$_base/database/collections/$collection/documents'),
      headers: _headers(userJwt: userJwt),
      body: jsonEncode({'doc_id': docId, 'data': data}),
    );
    final body = jsonDecode(res.body);
    if (!(body['success'] as bool)) throw Exception(body['error']?['message']);
    return body['data'] as Map<String, dynamic>;
  }

  static Future<Map<String, dynamic>> getDocument(
    String collection,
    String docId, {
    String? userJwt,
  }) async {
    final res = await http.get(
      Uri.parse('$_base/database/collections/$collection/documents/$docId'),
      headers: _headers(userJwt: userJwt),
    );
    final body = jsonDecode(res.body);
    if (!(body['success'] as bool)) throw Exception(body['error']?['message']);
    return body['data'] as Map<String, dynamic>;
  }

  static Future<Map<String, dynamic>> patchDocument(
    String collection,
    String docId,
    Map<String, dynamic> data, {
    String? userJwt,
  }) async {
    final res = await http.patch(
      Uri.parse('$_base/database/collections/$collection/documents/$docId'),
      headers: _headers(userJwt: userJwt),
      body: jsonEncode({'data': data}),
    );
    final body = jsonDecode(res.body);
    if (!(body['success'] as bool)) throw Exception(body['error']?['message']);
    return body['data'] as Map<String, dynamic>;
  }

  static Future<void> deleteDocument(
    String collection,
    String docId, {
    String? userJwt,
  }) async {
    final res = await http.delete(
      Uri.parse('$_base/database/collections/$collection/documents/$docId'),
      headers: _headers(userJwt: userJwt),
    );
    final body = jsonDecode(res.body);
    if (!(body['success'] as bool)) throw Exception(body['error']?['message']);
  }

  // ── Query ────────────────────────────────────────────────────────────────
  static Future<Map<String, dynamic>> query(
    Map<String, dynamic> queryBody, {
    String? userJwt,
  }) async {
    final res = await http.post(
      Uri.parse('$_base/database/query'),
      headers: _headers(userJwt: userJwt),
      body: jsonEncode(queryBody),
    );
    final body = jsonDecode(res.body);
    if (!(body['success'] as bool)) throw Exception(body['error']?['message']);
    return body['data'] as Map<String, dynamic>;
  }
}
```

**Usage**

```dart
// Create a document (ID auto-generated by server)
final doc = await Database.createDocument('users', {
  'name': 'Alice Johnson',
  'email': 'alice@example.com',
  'age': 29,
});
print(doc['doc_id']); // server-assigned ID

// Create with custom ID
await Database.createDocument('users', {'name': 'Bob'}, docId: 'bob');

// Get a document
final user = await Database.getDocument('users', 'alice');

// Partial update
await Database.patchDocument('users', 'alice', {
  'age': 30,
  'last_login': '__server_timestamp__',
  'login_count': {'__increment__': 1},
});

// Query
final result = await Database.query({
  'collection': 'users',
  'where': [
    {'field': 'verified', 'op': '==', 'value': true},
    {'field': 'age', 'op': '>=', 'value': 18},
  ],
  'order_by': [{'field': 'created_at', 'direction': 'desc'}],
  'limit': 20,
});
final users = result['documents'] as List;
```

---

### 20.2 React / TypeScript

```typescript
// src/services/database.ts

const BASE = import.meta.env.VITE_API_URL;   // https://api.superso.live/v1
const KEY  = import.meta.env.VITE_API_KEY;

interface DocumentResponse {
  id: string;
  doc_id: string;
  collection: string;
  path: string;
  data: Record<string, unknown>;
  version: number;
  size_bytes: number;
  created_at: string;
  updated_at: string;
}

interface ListResponse {
  documents: DocumentResponse[];
  total: number;
  has_more: boolean;
  next_cursor?: string;
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  userJwt?: string
): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      'x-api-key': KEY,
      ...(userJwt ? { Authorization: `Bearer ${userJwt}` } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  const json = await res.json();
  if (!json.success) {
    const err = new Error(json.error?.message ?? 'Database error');
    (err as any).code = json.error?.code;
    throw err;
  }
  return json.data as T;
}

// ── Collections ──────────────────────────────────────────────────────────────

export const db = {
  async listCollections() {
    return request<object[]>('GET', '/database/collections');
  },

  async getCollection(collection: string) {
    return request<object>('GET', `/database/collections/${collection}`);
  },

  // ── Documents ──────────────────────────────────────────────────────────────

  async listDocuments(collection: string, limit = 50, offset = 0) {
    return request<ListResponse>(
      'GET',
      `/database/collections/${collection}/documents?limit=${limit}&offset=${offset}`
    );
  },

  async createDocument(
    collection: string,
    data: Record<string, unknown>,
    docId?: string,
    userJwt?: string
  ) {
    return request<DocumentResponse>(
      'POST',
      `/database/collections/${collection}/documents`,
      { doc_id: docId, data },
      userJwt
    );
  },

  async getDocument(collection: string, docId: string, userJwt?: string) {
    return request<DocumentResponse>(
      'GET',
      `/database/collections/${collection}/documents/${docId}`,
      undefined,
      userJwt
    );
  },

  async replaceDocument(
    collection: string,
    docId: string,
    data: Record<string, unknown>,
    userJwt?: string
  ) {
    return request<DocumentResponse>(
      'PUT',
      `/database/collections/${collection}/documents/${docId}`,
      { data },
      userJwt
    );
  },

  async patchDocument(
    collection: string,
    docId: string,
    data: Record<string, unknown>,
    userJwt?: string
  ) {
    return request<DocumentResponse>(
      'PATCH',
      `/database/collections/${collection}/documents/${docId}`,
      { data },
      userJwt
    );
  },

  async deleteDocument(collection: string, docId: string, userJwt?: string) {
    return request<null>(
      'DELETE',
      `/database/collections/${collection}/documents/${docId}`,
      undefined,
      userJwt
    );
  },

  // ── Query ─────────────────────────────────────────────────────────────────

  async query(queryBody: object, userJwt?: string) {
    return request<ListResponse>('POST', '/database/query', queryBody, userJwt);
  },

  // ── Batch ─────────────────────────────────────────────────────────────────

  async batch(operations: object[]) {
    return request<{ succeeded: number; failed: number; errors: string[] }>(
      'POST',
      '/database/batch',
      { operations }
    );
  },
};
```

**Usage in a React component**

```tsx
import { useEffect, useState } from 'react';
import { db } from '../services/database';

function UserList() {
  const [users, setUsers] = useState([]);

  useEffect(() => {
    db.query({
      collection: 'users',
      where: [{ field: 'verified', op: '==', value: true }],
      order_by: [{ field: 'created_at', direction: 'desc' }],
      limit: 20,
    }).then(result => setUsers(result.documents));
  }, []);

  const addUser = async () => {
    const doc = await db.createDocument('users', {
      name: 'Alice Johnson',
      email: 'alice@example.com',
      created: '__server_timestamp__',
    });
    console.log('Created:', doc.doc_id);
  };

  return (
    <div>
      <button onClick={addUser}>Add User</button>
      {users.map((u: any) => (
        <div key={u.doc_id}>{u.data.name}</div>
      ))}
    </div>
  );
}
```

---

### 20.3 Node.js

```javascript
// database.js

const API_URL = process.env.API_URL; // https://api.superso.live/v1
const API_KEY = process.env.API_KEY;

async function request(method, path, body, userJwt) {
  const res = await fetch(`${API_URL}${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      'x-api-key': API_KEY,
      ...(userJwt ? { Authorization: `Bearer ${userJwt}` } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  const json = await res.json();
  if (!json.success) {
    const err = new Error(json.error?.message ?? 'Database error');
    err.code = json.error?.code;
    throw err;
  }
  return json.data;
}

const db = {
  // Collections
  listCollections: () => request('GET', '/database/collections'),
  getCollection: (col) => request('GET', `/database/collections/${col}`),
  createCollection: (path, name) =>
    request('POST', '/database/collections', { path, name }),
  deleteCollection: (col) => request('DELETE', `/database/collections/${col}`),

  // Documents
  listDocuments: (col, limit = 50, offset = 0) =>
    request('GET', `/database/collections/${col}/documents?limit=${limit}&offset=${offset}`),
  createDocument: (col, data, docId, userJwt) =>
    request('POST', `/database/collections/${col}/documents`, { doc_id: docId, data }, userJwt),
  getDocument: (col, id, userJwt) =>
    request('GET', `/database/collections/${col}/documents/${id}`, undefined, userJwt),
  replaceDocument: (col, id, data, userJwt) =>
    request('PUT', `/database/collections/${col}/documents/${id}`, { data }, userJwt),
  patchDocument: (col, id, data, userJwt) =>
    request('PATCH', `/database/collections/${col}/documents/${id}`, { data }, userJwt),
  deleteDocument: (col, id, userJwt) =>
    request('DELETE', `/database/collections/${col}/documents/${id}`, undefined, userJwt),

  // Query & Batch
  query: (body, userJwt) => request('POST', '/database/query', body, userJwt),
  batch: (operations) => request('POST', '/database/batch', { operations }),
};

module.exports = { db };
```

**Usage**

```javascript
const { db } = require('./database');

// Create a user (ID auto-assigned by server)
const doc = await db.createDocument('users', {
  name: 'Alice',
  email: 'alice@example.com',
  role: 'admin',
  created: '__server_timestamp__',
});
console.log(doc.doc_id);

// Atomic increment a counter
await db.patchDocument('counters', 'stats', {
  user_count: { __increment__: 1 },
});

// Query with filter
const { documents, total } = await db.query({
  collection: 'users',
  where: [{ field: 'role', op: '==', value: 'admin' }],
  order_by: [{ field: 'name', direction: 'asc' }],
  limit: 100,
});

// Batch write
const result = await db.batch([
  { operation: 'create', collection: 'logs', data: { event: 'signup', user_id: doc.doc_id } },
  { operation: 'patch',  collection: 'counters', doc_id: 'stats', data: { signups: { __increment__: 1 } } },
]);
console.log(`Batch: ${result.succeeded} ok, ${result.failed} failed`);
```

---

### 20.4 Go

```go
// database/client.go
package database

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
)

var (
    baseURL = os.Getenv("API_URL")
    apiKey  = os.Getenv("API_KEY")
)

type Response struct {
    Success bool            `json:"success"`
    Message string          `json:"message"`
    Data    json.RawMessage `json:"data"`
    Error   *ErrorDetail    `json:"error,omitempty"`
}

type ErrorDetail struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

func request(method, path string, body any, userJwt string) (json.RawMessage, error) {
    var buf *bytes.Buffer
    if body != nil {
        b, _ := json.Marshal(body)
        buf = bytes.NewBuffer(b)
    } else {
        buf = &bytes.Buffer{}
    }

    req, err := http.NewRequest(method, baseURL+path, buf)
    if err != nil {
        return nil, err
    }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("x-api-key", apiKey)
    if userJwt != "" {
        req.Header.Set("Authorization", "Bearer "+userJwt)
    }

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var r Response
    if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
        return nil, err
    }
    if !r.Success {
        if r.Error != nil {
            return nil, fmt.Errorf("[%s] %s", r.Error.Code, r.Error.Message)
        }
        return nil, fmt.Errorf("database request failed")
    }
    return r.Data, nil
}

// CreateDocument creates a new document. If docID is empty, the server generates one.
func CreateDocument(collection string, data map[string]any, docID, userJwt string) (json.RawMessage, error) {
    body := map[string]any{"data": data}
    if docID != "" {
        body["doc_id"] = docID
    }
    return request("POST", fmt.Sprintf("/database/collections/%s/documents", collection), body, userJwt)
}

// GetDocument returns a document by ID.
func GetDocument(collection, docID, userJwt string) (json.RawMessage, error) {
    return request("GET", fmt.Sprintf("/database/collections/%s/documents/%s", collection, docID), nil, userJwt)
}

// PatchDocument merges fields into an existing document.
func PatchDocument(collection, docID string, data map[string]any, userJwt string) (json.RawMessage, error) {
    return request("PATCH", fmt.Sprintf("/database/collections/%s/documents/%s", collection, docID),
        map[string]any{"data": data}, userJwt)
}

// DeleteDocument soft-deletes a document.
func DeleteDocument(collection, docID, userJwt string) error {
    _, err := request("DELETE", fmt.Sprintf("/database/collections/%s/documents/%s", collection, docID), nil, userJwt)
    return err
}

// Query executes a structured query.
func Query(body map[string]any, userJwt string) (json.RawMessage, error) {
    return request("POST", "/database/query", body, userJwt)
}
```

**Usage**

```go
// Create a user
raw, err := database.CreateDocument("users", map[string]any{
    "name":    "Alice Johnson",
    "email":   "alice@example.com",
    "created": "__server_timestamp__",
}, "", "")
if err != nil {
    log.Fatal(err)
}

// Query verified users
raw, err = database.Query(map[string]any{
    "collection": "users",
    "where": []map[string]any{
        {"field": "verified", "op": "==", "value": true},
    },
    "order_by": []map[string]any{
        {"field": "created_at", "direction": "desc"},
    },
    "limit": 50,
}, "")

// Atomic increment
_, err = database.PatchDocument("counters", "stats", map[string]any{
    "users": map[string]any{"__increment__": 1},
}, "")
```

---

### 20.5 Python

```python
# database.py

import os
import requests

BASE_URL = os.getenv("API_URL")  # https://api.superso.live/v1
API_KEY  = os.getenv("API_KEY")

def _request(method: str, path: str, body=None, user_jwt: str = None) -> dict:
    headers = {
        "Content-Type": "application/json",
        "x-api-key": API_KEY,
    }
    if user_jwt:
        headers["Authorization"] = f"Bearer {user_jwt}"

    resp = requests.request(method, f"{BASE_URL}{path}", json=body, headers=headers)
    data = resp.json()

    if not data.get("success"):
        err = data.get("error", {})
        raise Exception(f"[{err.get('code', 'ERROR')}] {err.get('message', 'Unknown error')}")

    return data.get("data")


class Database:
    def list_collections(self):
        return _request("GET", "/database/collections")

    def create_document(self, collection: str, data: dict, doc_id: str = None, user_jwt: str = None):
        body = {"data": data}
        if doc_id:
            body["doc_id"] = doc_id
        return _request("POST", f"/database/collections/{collection}/documents", body, user_jwt)

    def get_document(self, collection: str, doc_id: str, user_jwt: str = None):
        return _request("GET", f"/database/collections/{collection}/documents/{doc_id}", user_jwt=user_jwt)

    def patch_document(self, collection: str, doc_id: str, data: dict, user_jwt: str = None):
        return _request("PATCH", f"/database/collections/{collection}/documents/{doc_id}", {"data": data}, user_jwt)

    def delete_document(self, collection: str, doc_id: str, user_jwt: str = None):
        return _request("DELETE", f"/database/collections/{collection}/documents/{doc_id}", user_jwt=user_jwt)

    def query(self, query_body: dict, user_jwt: str = None):
        return _request("POST", "/database/query", query_body, user_jwt)

    def batch(self, operations: list):
        return _request("POST", "/database/batch", {"operations": operations})


db = Database()
```

**Usage**

```python
from database import db

# Create with auto-generated ID
doc = db.create_document("users", {
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "created": "__server_timestamp__",
})
print(doc["doc_id"])

# Query
result = db.query({
    "collection": "users",
    "where": [{"field": "verified", "op": "==", "value": True}],
    "order_by": [{"field": "created_at", "direction": "desc"}],
    "limit": 50,
})
for user in result["documents"]:
    print(user["data"]["name"])

# Batch write
result = db.batch([
    {"operation": "create", "collection": "events", "data": {"type": "signup"}},
    {"operation": "patch",  "collection": "counters", "doc_id": "totals",
     "data": {"events": {"__increment__": 1}}},
])
print(f"Batch: {result['succeeded']} succeeded, {result['failed']} failed")
```

---

### 20.6 Android / Kotlin

```kotlin
// DatabaseClient.kt

import okhttp3.*
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject

object DatabaseClient {
    private val client = OkHttpClient()
    private val JSON = "application/json".toMediaType()
    private val BASE_URL = BuildConfig.API_URL
    private val API_KEY  = BuildConfig.API_KEY

    private fun request(method: String, path: String, body: JSONObject? = null, userJwt: String? = null): JSONObject {
        val reqBody = body?.toString()?.toRequestBody(JSON)
        val req = Request.Builder()
            .url("$BASE_URL$path")
            .method(method, reqBody)
            .addHeader("x-api-key", API_KEY)
            .apply { if (userJwt != null) addHeader("Authorization", "Bearer $userJwt") }
            .build()

        val res = client.newCall(req).execute()
        val json = JSONObject(res.body!!.string())
        if (!json.getBoolean("success")) {
            val err = json.optJSONObject("error")
            throw Exception("[${err?.optString("code")}] ${err?.optString("message")}")
        }
        return json.optJSONObject("data") ?: JSONObject()
    }

    fun createDocument(collection: String, data: Map<String, Any>, docId: String? = null, userJwt: String? = null): JSONObject {
        val body = JSONObject().apply {
            put("data", JSONObject(data))
            if (docId != null) put("doc_id", docId)
        }
        return request("POST", "/database/collections/$collection/documents", body, userJwt)
    }

    fun getDocument(collection: String, docId: String, userJwt: String? = null) =
        request("GET", "/database/collections/$collection/documents/$docId", userJwt = userJwt)

    fun patchDocument(collection: String, docId: String, data: Map<String, Any>, userJwt: String? = null) =
        request("PATCH", "/database/collections/$collection/documents/$docId",
            JSONObject().put("data", JSONObject(data)), userJwt)

    fun query(queryBody: Map<String, Any>, userJwt: String? = null) =
        request("POST", "/database/query", JSONObject(queryBody), userJwt)
}
```

**Usage**

```kotlin
// Create a document
val doc = DatabaseClient.createDocument("users", mapOf(
    "name" to "Alice",
    "email" to "alice@example.com",
    "created" to "__server_timestamp__",
), userJwt = accessToken)

val docId = doc.getString("doc_id")

// Query
val result = DatabaseClient.query(mapOf(
    "collection" to "users",
    "where" to listOf(mapOf("field" to "verified", "op" to "==", "value" to true)),
    "limit" to 20,
), userJwt = accessToken)
```

---

### 20.7 iOS / Swift

```swift
// DatabaseClient.swift

import Foundation

enum DatabaseError: Error {
    case requestFailed(code: String, message: String)
}

struct DatabaseClient {
    static let baseURL = ProcessInfo.processInfo.environment["API_URL"] ?? ""
    static let apiKey  = ProcessInfo.processInfo.environment["API_KEY"] ?? ""

    static func request<T: Decodable>(
        method: String,
        path: String,
        body: [String: Any]? = nil,
        userJwt: String? = nil
    ) async throws -> T {
        var req = URLRequest(url: URL(string: "\(baseURL)\(path)")!)
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue(apiKey, forHTTPHeaderField: "x-api-key")
        if let jwt = userJwt { req.setValue("Bearer \(jwt)", forHTTPHeaderField: "Authorization") }
        if let body { req.httpBody = try JSONSerialization.data(withJSONObject: body) }

        let (data, _) = try await URLSession.shared.data(for: req)
        let json = try JSONSerialization.jsonObject(with: data) as! [String: Any]

        guard json["success"] as? Bool == true else {
            let err = json["error"] as? [String: String] ?? [:]
            throw DatabaseError.requestFailed(code: err["code"] ?? "ERROR", message: err["message"] ?? "Unknown")
        }
        return try JSONDecoder().decode(T.self, from: JSONSerialization.data(withJSONObject: json["data"] as Any))
    }

    static func createDocument(
        collection: String,
        data: [String: Any],
        docId: String? = nil,
        userJwt: String? = nil
    ) async throws -> [String: Any] {
        var body: [String: Any] = ["data": data]
        if let id = docId { body["doc_id"] = id }
        let result: [String: Any] = try await request(method: "POST",
            path: "/database/collections/\(collection)/documents", body: body, userJwt: userJwt)
        return result
    }

    static func getDocument(collection: String, docId: String, userJwt: String? = nil) async throws -> [String: Any] {
        return try await request(method: "GET",
            path: "/database/collections/\(collection)/documents/\(docId)", userJwt: userJwt)
    }

    static func query(body: [String: Any], userJwt: String? = nil) async throws -> [String: Any] {
        return try await request(method: "POST", path: "/database/query", body: body, userJwt: userJwt)
    }
}
```

**Usage**

```swift
// Create a document
let doc = try await DatabaseClient.createDocument(
    collection: "users",
    data: ["name": "Alice", "email": "alice@example.com", "created": "__server_timestamp__"],
    userJwt: accessToken
)
print(doc["doc_id"] as? String ?? "")

// Query
let result = try await DatabaseClient.query(body: [
    "collection": "users",
    "where": [["field": "verified", "op": "==", "value": true]],
    "limit": 20,
], userJwt: accessToken)
```

---

### 20.8 REST (cURL)

```bash
# ── Set environment ───────────────────────────────────────────────────────────
export API_URL="https://api.superso.live/v1"
export API_KEY="superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"

# ── Collections ───────────────────────────────────────────────────────────────

# List collections
curl "$API_URL/database/collections" -H "x-api-key: $API_KEY"

# Create collection
curl -X POST "$API_URL/database/collections" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{"path": "users"}'

# Get collection
curl "$API_URL/database/collections/users" -H "x-api-key: $API_KEY"

# Delete collection
curl -X DELETE "$API_URL/database/collections/old-data" -H "x-api-key: $API_KEY"

# ── Documents ─────────────────────────────────────────────────────────────────

# Create document (auto ID)
curl -X POST "$API_URL/database/collections/users/documents" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{"data": {"name": "Alice", "email": "alice@example.com", "age": 29}}'

# Create document (custom ID)
curl -X POST "$API_URL/database/collections/users/documents" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{"doc_id": "alice", "data": {"name": "Alice", "email": "alice@example.com"}}'

# Get document
curl "$API_URL/database/collections/users/documents/alice" -H "x-api-key: $API_KEY"

# Replace document (full update)
curl -X PUT "$API_URL/database/collections/users/documents/alice" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{"data": {"name": "Alice Johnson", "email": "alice@example.com", "age": 30}}'

# Patch document (partial update)
curl -X PATCH "$API_URL/database/collections/users/documents/alice" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{"data": {"age": 30, "verified": true, "login_count": {"__increment__": 1}}}'

# Delete document
curl -X DELETE "$API_URL/database/collections/users/documents/alice" \
  -H "x-api-key: $API_KEY"

# ── Query ─────────────────────────────────────────────────────────────────────

curl -X POST "$API_URL/database/query" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{
    "collection": "users",
    "where": [
      {"field": "verified", "op": "==", "value": true},
      {"field": "age",      "op": ">=", "value": 18}
    ],
    "order_by": [{"field": "created_at", "direction": "desc"}],
    "limit": 20
  }'

# ── Batch ─────────────────────────────────────────────────────────────────────

curl -X POST "$API_URL/database/batch" \
  -H "Content-Type: application/json" -H "x-api-key: $API_KEY" \
  -d '{
    "operations": [
      {"operation": "create", "collection": "logs", "data": {"event": "test"}},
      {"operation": "delete", "collection": "sessions", "doc_id": "expired-abc"}
    ]
  }'
```

---

## 21. Authentication Integration

SuperDatabase and SuperAuth are designed to work together. When a user authenticates via SuperAuth, they receive a JWT access token. That token can be sent to SuperDatabase alongside the API key to establish the user's identity for rule evaluation.

### How Integration Works

```
User logs in via SuperAuth → receives { access_token, refresh_token }
                                                │
                                                ▼
User makes a database request:
    x-api-key: superso_dev_...
    Authorization: Bearer <access_token>
                                                │
                                                ▼
Database Engine:
    1. API key identifies project
    2. User JWT identifies the user (user_id extracted from JWT claims)
    3. Rules engine evaluates: rule = "auth" → user_id != null → ALLOW
    4. Document is created/read/modified with created_by = user_id
```

### Enabling User-Scoped Access

Set collection rules to `"auth"` to require a valid user JWT:

```json
{
  "rules": {
    "read":   "auth",
    "write":  "auth",
    "delete": false
  }
}
```

Now only requests that include a valid `Authorization: Bearer <user_jwt>` will succeed. Anonymous requests (API key only) receive `403 ACCESS_DENIED`.

### Example: User Creates Their Own Document

```typescript
// After login
const { access_token } = await login(email, password);

// Create a document as the authenticated user
const doc = await db.createDocument('posts', {
  title: 'My First Post',
  body: 'Hello world!',
  published: false,
  created: '__server_timestamp__',
}, undefined, access_token);

// doc.created_by === user.id  (automatically set by the engine)
```

### Token Lifecycle

| Token Type | TTL | Storage |
|---|---|---|
| Access Token | 15 minutes | Memory only — never localStorage |
| Refresh Token | 30 days | HttpOnly cookie (web) / OS keychain (mobile) |

Database requests use the **access token** only. When the access token expires, refresh it via SuperAuth and resume database calls with the new token. Database requests are stateless — there are no open connections to re-establish.

### Accessing SuperAuth from SuperDatabase Rules (Future)

A future rules engine update will support expressions like:
- `"request.auth.uid"` — the authenticated user's ID
- `"request.auth.uid == resource.data.owner_id"` — owner-only write
- `"request.auth.role == 'admin'"` — role-based access

Until then, use `"auth"` to require any authenticated user, or `false` to deny all.

---

## 22. Performance Tips

### Use Indexes for Every Filtered Query

Any query that filters on a data field requires an index. Without an index, the query engine returns `INDEX_REQUIRED`. Create the suggested index and re-run the query.

```json
{
  "collection": "orders",
  "name": "idx_orders_user_status",
  "fields": ["user_id", "status"],
  "type": "btree"
}
```

### Prefer PATCH Over PUT for Partial Updates

`PUT` replaces the entire `data` field. `PATCH` merges only the specified fields. For documents where only one or two fields change frequently (e.g. `last_seen`, `login_count`), `PATCH` is more efficient both for network transfer and write amplification.

```typescript
// ✅ Efficient — only changes two fields
await db.patchDocument('users', 'alice', {
  last_seen: '__server_timestamp__',
  login_count: { __increment__: 1 },
});

// ❌ Wasteful — re-sends all fields even if unchanged
await db.replaceDocument('users', 'alice', { ...fullUserData, last_seen: now });
```

### Use Cursor Pagination for Large Collections

Offset pagination degrades as offsets grow — PostgreSQL must scan and discard all preceding rows. Cursor pagination (`start_after`) is O(log n) after index creation.

```typescript
// ✅ Cursor pagination
let cursor: string | undefined;
do {
  const page = await db.query({
    collection: 'users',
    order_by: [{ field: 'created_at', direction: 'asc' }],
    limit: 50,
    start_after: cursor,
  });
  cursor = page.next_cursor ?? undefined;
  process(page.documents);
} while (cursor);
```

### Use Batch for Multiple Writes

A single `POST /database/batch` call with 100 operations is dramatically more efficient than 100 individual `POST` calls. Batch eliminates 99 HTTP round-trips and processes all operations in sequence with a single connection.

### Minimize Projection with `select`

If you only need certain fields, use the `select` parameter to return only those top-level keys. This reduces bandwidth and JSON parsing overhead.

```json
{
  "collection": "users",
  "select": ["name", "email"],
  "limit": 100
}
```

### Use Count Queries to Avoid Fetching All Documents

```json
{
  "collection": "orders",
  "where": [{ "field": "status", "op": "==", "value": "pending" }],
  "count": true
}
```

Returns immediately with the count. No documents are fetched or transferred.

---

## 23. Best Practices

### API Keys

- **Never commit API keys to version control.** Add `.env` to `.gitignore`. Use your platform's secret manager in production.
- **Use the minimum permission level.** Read-only dashboards only need `read`. User-facing apps only need `write`. Server-to-server admin operations need `delete`.
- **Rotate keys immediately** if they are leaked. Rotation takes effect instantly.
- **Separate keys per environment.** A `superso_dev_` key belongs to a development project; a `superso_live_` key belongs to production. They are never interchangeable.

### Security Rules

- **Start with deny-all** (the default) and explicitly grant access per collection. Never deploy a rule set with `write: true` on a collection that holds sensitive data.
- **Deploy rules before exposing an API.** Leaving rules in draft while data is live means the project-default deny-all is active — no SDK requests will succeed.
- **Use `"auth"` for user-generated content.** Collections like `posts`, `comments`, and `profiles` should require authenticated users.
- **Keep `delete: false` unless necessary.** Most applications never need SDK-level collection deletion.

### Document Design

- **Keep documents small.** JSONB queries are faster on smaller documents. Aim for documents under 10 KB; use the `max_document_size_kb` setting to enforce this.
- **Avoid deeply nested arrays of objects.** Querying inside nested arrays requires GIN indexes and is more expensive than a flat structure.
- **Use references instead of embedding** when the embedded sub-document is also accessed independently (e.g., users, categories).
- **Use `__server_timestamp__`** for `created_at` and `updated_at` fields — client clocks drift and should not be trusted.
- **Use `__increment__`** for counters — it is atomic and avoids race conditions from concurrent patch operations.

### Error Handling

- **Always switch on `error.code`**, not `error.message`. Codes are stable; messages may change.
- **Implement exponential backoff on `RATE_LIMIT` (429).** Start with 1 second, double on each retry, cap at 60 seconds.
- **Treat `INTERNAL_ERROR` as transient.** Retry once after 500 ms. If it persists, report to the dashboard.

```typescript
async function withRetry<T>(fn: () => Promise<T>, retries = 3): Promise<T> {
  for (let i = 0; i < retries; i++) {
    try {
      return await fn();
    } catch (err: any) {
      if (err.code === 'RATE_LIMIT' && i < retries - 1) {
        await new Promise(r => setTimeout(r, Math.pow(2, i + 1) * 1000));
      } else {
        throw err;
      }
    }
  }
  throw new Error('max retries exceeded');
}
```

### History and Audit

- **Enable history** (`history_enabled: true`) for any collection where you need change tracking, rollback, or compliance. History snapshots are written asynchronously and do not add latency.
- **Audit logs are on by default.** Only disable them for extremely high-throughput write collections (e.g. event streams) where you have alternative logging.

---

## 24. Troubleshooting

### "ACCESS_DENIED" on every request

**Cause:** Collection rules are not deployed, or the active rule denies the operation.  
**Fix:**
1. Open **Database → Security Rules** in the dashboard.
2. Check whether collection-specific rules exist and are marked **LIVE** (deployed).
3. If the rule is in **DRAFT**, click **Deploy**.
4. If no collection rule exists, the project default (deny-all) applies. Create and deploy a collection rule.

### "DOCUMENT_NOT_FOUND" for a document that exists in the dashboard

**Cause:** The document has been soft-deleted.  
**Fix:** The `DELETE` endpoint soft-deletes documents (`is_deleted = true`). These documents are excluded from list, get, and query results. Restore the document via the admin dashboard or use the restore API endpoint.

### "INDEX_REQUIRED" on a query

**Cause:** The query filters or sorts on a field that has no index.  
**Fix:** Read the structured error message — it includes the exact index definition to create. Copy the JSON from the error and POST it to:

```bash
POST /api/v1/projects/{projectId}/database/indexes
Authorization: Bearer <admin_jwt>
```

Then re-run the query.

### Query returns fewer results than expected

**Possible causes:**
1. The query has an active filter that excludes matching documents — review the `where` array.
2. The `limit` is smaller than the total — check `has_more` and use pagination.
3. Some documents were soft-deleted — they are excluded from all queries.
4. Rules deny `list` access — verify the collection rule allows `list` for the requesting identity.

### "DOCUMENT_TOO_LARGE" on create

**Cause:** The serialized `data` field exceeds `max_document_size_kb` in Database Settings.  
**Fix:**
- Reduce the document size, or
- Increase `max_document_size_kb` in **Database → Settings** (set to `0` for unlimited).

### Batch returns `failed > 0`

**Cause:** One or more individual operations in the batch failed. The batch itself succeeded.  
**Fix:** Read `data.errors` in the response — each entry is indexed as `op[N]` and describes the failure reason. Common causes: rule denial, document not found, or document already exists.

### "UNAUTHORIZED" despite a valid API key

**Cause 1:** The key is expired — check the expiry date in **Project → API Keys**.  
**Cause 2:** The key belongs to a different project — verify you are sending the correct key for this environment.  
**Cause 3:** The key is inactive — check its status in the dashboard.

### "FORBIDDEN" on an operation you expect to succeed

**Cause:** The API key's permission level is lower than the required level for that endpoint.

| Error | Required Permission | Check |
|---|---|---|
| `FORBIDDEN` on `POST /documents` | `write` | Does the key have `write` or `delete`? |
| `FORBIDDEN` on `DELETE /documents` | `delete` | Does the key have `delete`? |
| `FORBIDDEN` on `GET /documents` | `read` | Does the key have `read`, `write`, or `delete`? |

---

## 25. Migration Guide

### Migrating from Firebase Firestore

| Firestore Concept | SuperDatabase Equivalent |
|---|---|
| `collection("users").doc("alice")` | `GET /database/collections/users/documents/alice` |
| `collection("users").add(data)` | `POST /database/collections/users/documents` (no `doc_id`) |
| `collection("users").doc("alice").set(data)` | `PUT /database/collections/users/documents/alice` (full replace) |
| `collection("users").doc("alice").update(data)` | `PATCH /database/collections/users/documents/alice` (merge) |
| `collection("users").doc("alice").delete()` | `DELETE /database/collections/users/documents/alice` |
| `collection("users").where("age", ">=", 18)` | `POST /database/query` with `where: [{field: "age", op: ">=", value: 18}]` |
| `FieldValue.serverTimestamp()` | `"__server_timestamp__"` string value |
| `FieldValue.increment(1)` | `{"__increment__": 1}` nested value |
| `WriteBatch.commit()` | `POST /database/batch` |
| Firestore Rules | SuperDatabase Rules Engine |

### Migrating from Supabase (PostgreSQL Direct)

| Supabase Pattern | SuperDatabase Equivalent |
|---|---|
| `supabase.from("users").select("*")` | `GET /database/collections/users/documents` |
| `supabase.from("users").insert(data)` | `POST /database/collections/users/documents` |
| `supabase.from("users").update(data).eq("id", id)` | `PATCH /database/collections/users/documents/:id` |
| `supabase.from("users").delete().eq("id", id)` | `DELETE /database/collections/users/documents/:id` |
| `supabase.from("users").select().gte("age", 18)` | `POST /database/query` with `where` operator `>=` |
| Row Level Security (RLS) | Rules Engine (`"auth"`, `true`, `false`) |

### Migrating from MongoDB / Mongoose

| MongoDB Pattern | SuperDatabase Equivalent |
|---|---|
| `db.users.findOne({ _id })` | `GET /database/collections/users/documents/:id` |
| `db.users.find({ age: { $gte: 18 } })` | `POST /database/query` with `where: [{op: ">=", ...}]` |
| `db.users.insertOne(doc)` | `POST /database/collections/users/documents` |
| `db.users.updateOne({ _id }, { $set: data })` | `PATCH /database/collections/users/documents/:id` |
| `db.users.replaceOne({ _id }, doc)` | `PUT /database/collections/users/documents/:id` |
| `db.users.deleteOne({ _id })` | `DELETE /database/collections/users/documents/:id` |
| `$push`, `$pull` | Use PATCH with the full updated array |
| `$inc` | `{"__increment__": N}` |
| `bulkWrite([])` | `POST /database/batch` |
| Mongoose Middleware | Rules Engine + Audit Logs |

### Step-by-Step Migration

1. **Create an API key** in the Superso dashboard with `delete` permission.
2. **Export your data** from the old provider (Firestore export, Supabase pg_dump, MongoDB mongodump).
3. **Transform** the exported data to match SuperDatabase's document format: ensure IDs are strings, nest all fields inside a `data` object, convert server timestamps.
4. **Batch import** using `POST /database/batch` with 500 documents per request.
5. **Update Security Rules** to match the access patterns of your application.
6. **Update your application** to use the SuperDatabase SDK or REST API.
7. **Run both systems in parallel** for one release cycle to validate consistency.
8. **Switch over** and decommission the old provider.

---

### Architecture Flow Diagram

```
                     ┌─────────────────────────────────┐
                     │        External Application      │
                     │                                  │
                     │  Flutter · React · Node · Go     │
                     │  Python · Android · iOS · REST   │
                     └─────────────┬───────────────────┘
                                   │
                    x-api-key  ────┤
                    Bearer JWT ────┘ (optional)
                                   │
                                   ▼
                     ┌─────────────────────────────────┐
                     │         API Key Middleware       │
                     │                                  │
                     │  ∙ Validates x-api-key header   │
                     │  ∙ Resolves project_id          │
                     │  ∙ Checks permission level      │
                     └─────────────┬───────────────────┘
                                   │
                                   ▼
                     ┌─────────────────────────────────┐
                     │    Optional User JWT Middleware  │
                     │                                  │
                     │  ∙ Validates Bearer token       │
                     │  ∙ Extracts user_id             │
                     │  ∙ Anonymous requests pass      │
                     └─────────────┬───────────────────┘
                                   │
                                   ▼
                     ┌─────────────────────────────────┐
                     │         Database Engine          │
                     │                                  │
                     │  [1] Settings loaded            │
                     │  [2] Rules evaluated            │
                     │  [3] Input validated            │
                     │  [4] Index checked (queries)    │
                     │  [5] Operation executed         │
                     │  [6] Audit logged (async)       │
                     │  [7] Usage tracked (async)      │
                     └─────────────┬───────────────────┘
                                   │
                                   ▼
                     ┌─────────────────────────────────┐
                     │        PostgreSQL / Neon         │
                     │                                  │
                     │  ∙ JSONB document storage       │
                     │  ∙ ACID transactions            │
                     │  ∙ Full index support           │
                     └─────────────────────────────────┘
```

---

## 26. Admin Dashboard API

Everything in §19 (REST API Reference) documents the **external SDK/REST surface** — `/v1/database/*`, authenticated with an `x-api-key`. This section documents the separate **internal admin dashboard surface** the Superso dashboard itself calls:

```
Base URL: /api/v1/projects/:projectId/database
Auth:     Authorization: Bearer <admin_jwt>   (developer/admin JWT, not an API key)
```

Both surfaces ultimately call the same services (`DocumentService`, `CollectionService`, etc.), so behavior — validation, size limits, error codes — is identical; only the base path, auth mechanism, and (for a few endpoints below) the response detail differ.

### Endpoint Reference

| Method | Path | Description |
|---|---|---|
| `GET` | `/overview` | Dashboard summary: collection/document/index counts, storage bytes, today's usage, top collections, 30-day trend. |
| `GET` | `/collections` | List all collections. |
| `POST` | `/collections` | Create a collection. |
| `GET` | `/collections/*` | Get a single collection by path (wildcard supports nested paths). |
| `DELETE` | `/collections/*` | Delete a collection and all of its documents. |
| `GET` | `/collections/:collection/documents` | List documents in a collection. |
| `POST` | `/collections/:collection/documents` | Create a document. |
| `GET` | `/collections/:collection/documents/:docId` | Get a single document. |
| `PUT` | `/collections/:collection/documents/:docId` | Full replace. |
| `PATCH` | `/collections/:collection/documents/:docId` | Partial merge. |
| `DELETE` | `/collections/:collection/documents/:docId` | Soft-delete. |
| `POST` | `/collections/:collection/documents/:docId/restore` | Un-delete a soft-deleted document. |
| `GET` | `/collections/:collection/documents/:docId/history` | List a document's version history (see below). |
| `POST` | `/collections/:collection/documents/:docId/history/:version/restore` | Restore a document to a prior version (see below). |
| `POST` | `/query` | Execute a query (same request/response shape as §11 / §19.12). Every successful call through this admin route is auto-recorded to Query History (see below). |
| `GET` | `/query-history` | List recently-executed queries from this screen, newest first — `?limit=` (default 50, max 200). |
| `GET` | `/query-history/:id` | Get a single recorded query execution. |
| `GET` | `/indexes` | List indexes. |
| `POST` | `/indexes` | Create an index. |
| `GET` | `/indexes/:indexId` | Get a single index definition. |
| `PATCH` | `/indexes/:indexId` | Rename an index. Only `name` is editable — fields/index_type/collection require deleting and recreating the index. |
| `POST` | `/indexes/:indexId/enable` | Enable an index. |
| `POST` | `/indexes/:indexId/disable` | Disable an index. |
| `DELETE` | `/indexes/:indexId` | Delete an index. |
| `GET` | `/rules` | List all collection-level rule sets. |
| `GET` | `/rules/default` | Get the project's default rule set. |
| `GET` | `/rules/collection/:collection` | Get the rule set for one collection. |
| `PUT` | `/rules` | Upsert a rule set. |
| `POST` | `/rules/deploy` | Deploy staged rule changes. |
| `DELETE` | `/rules/collection/:collection` | Delete a collection's rule set (falls back to default). |
| `GET` | `/usage` | Daily usage for a date range — `?from=YYYY-MM-DD&to=YYYY-MM-DD`. |
| `GET` | `/settings` | Get database settings. |
| `PUT` | `/settings` | Update database settings. |
| `GET` | `/logs` | Audit log — see §16 (filters are identical on both surfaces). |
| `POST` | `/saved-queries` | Save a named query definition (see below). |
| `GET` | `/saved-queries` | List saved queries, favorites first. |
| `GET` | `/saved-queries/:id` | Get a single saved query. |
| `PATCH` | `/saved-queries/:id` | Rename a saved query. |
| `PATCH` | `/saved-queries/:id/favorite` | Set/clear a saved query's favorite flag. |
| `POST` | `/saved-queries/:id/duplicate` | Clone a saved query under a new name. |
| `DELETE` | `/saved-queries/:id` | Delete a saved query. |

### Query History

Every query executed through this admin dashboard's `POST /query` (not the SDK-facing `/v1/database/query`) is automatically recorded — no separate "save to history" action exists; it happens on every run. **Admin/dashboard-only, by design**, and distinct from `db_audit_logs` (§16): audit logs exist for compliance and record every operation from every surface (SDK, REST, dashboard) forever; Query History is a developer convenience — "what did I just run, can I run it again" — scoped only to this dashboard screen, capped at the 200 most recent entries per project (older entries are pruned automatically), and read-only (there is no delete/clear endpoint).

```bash
curl -X GET "https://api.superso.live/api/v1/projects/{projectId}/database/query-history?limit=20" \
  -H "Authorization: Bearer <admin_jwt>"
```

Response — most recent first:

```json
{
  "success": true,
  "data": [
    {
      "id": "c91a...",
      "collection": "users",
      "where": [{ "field": "verified", "op": "==", "value": true }],
      "order_by": [{ "field": "created_at", "direction": "desc" }],
      "limit": 50,
      "result_count": 12,
      "execution_ms": 4,
      "executed_by": "usr_123",
      "created_at": "2026-07-23T10:05:00.000Z"
    }
  ]
}
```

`result_count` is the number of documents returned by that execution (or the `count` value, for a count-only query) — not necessarily `total`, since a page can return fewer rows than match overall. Rerunning a history entry is a dashboard UI action, not a separate endpoint: the dashboard loads the recorded `collection`/`where`/`order_by`/`limit`/`select`/`distinct` back into its query builder and submits it through the ordinary `POST /query` endpoint like any other query — which, since it goes through that same admin route, gets recorded as its own new history entry.

### Version History and Restore

These two endpoints power the dashboard's Database Explorer version-history/diff viewer and were previously undocumented despite being fully implemented.

**Admin/dashboard-only, by design** — like rules, settings, indexes, and audit logs, version history has no `/v1/database/*` (API-key) equivalent, so `supersosdk` has no SDK method for either endpoint. An external application cannot read or restore a document's version history programmatically; only the project owner can, from the dashboard or the admin API directly.

**List a document's history** — most recent version first:

```bash
curl -X GET "https://api.superso.live/api/v1/projects/{projectId}/database/collections/users/documents/{docId}/history?limit=20" \
  -H "Authorization: Bearer <admin_jwt>"
```

Response — an array of history entries (empty if `history_enabled` is off, or the document has never changed since creation):

```json
{
  "success": true,
  "data": [
    {
      "id": "b3f1...",
      "document_id": "6b2a...",
      "document_path": "users/alice",
      "version": 2,
      "operation": "update",
      "data": { "name": "Alice", "role": "admin" },
      "changed_by": "usr_123",
      "changed_by_type": "dashboard",
      "created_at": "2026-07-20T14:03:11.000Z"
    }
  ]
}
```

`data` on each entry is the document's content **as it was before** that operation was applied — i.e. the snapshot you'd restore to if you picked that entry. `operation` is one of `create`, `update`, `delete`, `restore` (the same `restore` tag is used when this endpoint itself was previously called, so the timeline shows restores as their own distinct event, not as a plain update).

**Restore a document to a specific version:**

```bash
curl -X POST "https://api.superso.live/api/v1/projects/{projectId}/database/collections/users/documents/{docId}/history/2/restore" \
  -H "Authorization: Bearer <admin_jwt>"
```

Returns the updated live document (same shape as any other document write). A restore is itself: audit-logged (as `restore`, not `update`), tracked in the usage meter, broadcast as a `database.document.updated` realtime event, and — if `history_enabled` is on — recorded as a new history entry, so the timeline accurately reflects that a restore happened rather than silently looking like an ordinary edit.

`404 VERSION_NOT_FOUND` is returned if `:version` doesn't exist for that document.

### Saved Queries

Developer-named, reusable query definitions for the dashboard's Query Engine screen — save a collection + where/order_by/limit/select/distinct combination once, then load it back into the builder instead of re-entering it. **Admin/dashboard-only, by design**, the same way rules, settings, indexes, and audit logs are: there is no `/v1/database/*` (API-key) equivalent, so `supersosdk` has no SDK method for saving, listing, or running one — an external application cannot see or use a project's saved queries.

A saved query stores the query definition only (`collection`, `where`, `order_by`, `limit`, `select`, `distinct`) — not results, and not a live subscription. Loading one into the dashboard's Query Engine and clicking "Run Query" executes it fresh through the same `POST /query` endpoint as any other query.

**Save a query:**

```bash
curl -X POST "https://api.superso.live/api/v1/projects/{projectId}/database/saved-queries" \
  -H "Authorization: Bearer <admin_jwt>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Active verified users",
    "collection": "users",
    "where": [
      { "field": "verified", "op": "==", "value": true },
      { "field": "status", "op": "==", "value": "active" }
    ],
    "order_by": [{ "field": "created_at", "direction": "desc" }],
    "limit": 50
  }'
```

Response:

```json
{
  "success": true,
  "data": {
    "id": "b7e2...",
    "name": "Active verified users",
    "collection": "users",
    "where": [
      { "field": "verified", "op": "==", "value": true },
      { "field": "status", "op": "==", "value": "active" }
    ],
    "order_by": [{ "field": "created_at", "direction": "desc" }],
    "limit": 50,
    "is_favorite": false,
    "created_by": "usr_123",
    "created_at": "2026-07-23T10:00:00.000Z",
    "updated_at": "2026-07-23T10:00:00.000Z"
  }
}
```

Names must be unique per project (`409 SAVED_QUERY_EXISTS` otherwise). `GET /saved-queries` lists every saved query for the project, favorites first, then most recently created. `PATCH /saved-queries/:id/favorite` with `{"is_favorite": true|false}` pins/unpins one to the top. `POST /saved-queries/:id/duplicate` with `{"name": "..."}` clones an existing saved query's definition under a new name — useful as a "save as" when tweaking a variant. `PATCH /saved-queries/:id` with `{"name": "..."}` renames one in place; the query definition itself is immutable through this endpoint — delete and re-save to change it.

---

*SuperDatabase Documentation — v1.0*  
*Base URL (Development): `http://localhost:8080/v1`*  
*Base URL (Production): `https://api.superso.live/v1`*
