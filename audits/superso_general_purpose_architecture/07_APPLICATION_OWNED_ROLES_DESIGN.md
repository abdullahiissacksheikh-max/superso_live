# 07 — Application-owned roles design

## Question

Can a developer keep roles in their own collection (school: `student/teacher/admin/super_admin`; delivery: `customer/driver/dispatcher/manager`) and have Superso enforce them securely, without Core knowing the names?

## What exists today (evidence)

| Capability | Status | Evidence |
|---|---|---|
| Developer-defined collections | yes | `/v1/database/collections` |
| Per-collection rules (read, list, create, update, delete, write) | stored and deployable | `database/model/rules.go`, `rules_service.go:60-115`, dashboard `DatabaseRules.tsx` |
| Rule expressions | only `true`, `false`, `"public"`, `"auth"` | `rules_service.go:154-171` |
| Rules actually enforced on SDK routes | **no** (ARCH-F01), except batch | runtime evidence |
| Document creator recorded | yes, `created_by` = user id on SDK create | `document_service.go:121-175` |
| Role lookup, ownership | no | runtime: `"owner"`/`"admin"` → deny |
| Protection of role documents | no — default `"auth"` lets any user write any role document | runtime: self-assigned `super_admin` 201; overwritten by another user 200 |

Conclusion: the existing policy system **cannot** secure application roles today; it can with a small, generic extension.

## Design

### Role source convention (no names in Core)

A role collection is any collection the developer chooses (e.g. `members`) whose document id is the user id. The policy names the collection and field; values are arbitrary strings.

```json
{ "role": { "collection": "members", "field": "role", "in": ["admin", "super_admin"] } }
```

Evaluation: read `members/<auth.uid>` with service privileges (not subject to rules), compare `data.role` (string or array) to the list. Missing document → false. One indexed lookup (`project_id, collection, doc_id` is the document key), memoized per request.

### Expression grammar (complete)

| Form | Meaning |
|---|---|
| `true`, `false`, `"public"`, `"auth"` | unchanged |
| `"owner"` | `resource.created_by == auth.uid` |
| `{"owner_field": "user_id"}` | `resource.data.user_id == auth.uid` (for documents created by a trusted key on behalf of a user) |
| `{"role": {...}}` | as above |
| `{"any": [e1, e2]}`, `{"all": [...]}` | combinators, max depth 3, max 8 leaves |

Lists and queries with `owner`/`owner_field` are filtered server-side (`created_by = uid` or `data->>field = uid` added to the SQL), never filtered client-side. A list rule that is a `role` check is all-or-nothing.

### Protected role collections (prevents self-promotion)

At deploy time the backend computes every collection referenced by a `role` expression anywhere in the project's policies. For each such collection, its `create`, `update`, `delete` (and `write`) rules must be `false` or composed only of `role` expressions; `"auth"`, `"public"`, `"owner"` and `owner_field` are rejected with an explicit error (`ROLE_SOURCE_NOT_PROTECTED`). Updating a role collection's rules re-runs the check. This makes "a user writes their own admin role" impossible by construction.

### Bootstrapping the first administrator

The owner creates the first role document in the dashboard (Database → document editor, owner API — not subject to rules) or a trusted server key does. After that, admins can manage roles if the role collection's `update` rule allows `role in [super_admin]`.

### Revocation

Evaluated per request against current data: deleting or changing `members/<uid>` revokes on the next request. Disabled users cannot obtain or use tokens (verified).

### What the developer writes (school example)

| Collection | read | create | update | delete |
|---|---|---|---|---|
| `members` (role source) | `"auth"` | role `super_admin` | role `super_admin` | role `super_admin` |
| `courses` | `"auth"` | role `teacher`,`admin` | `{"any":["owner", role admin]}` | role `admin` |
| `submissions` | `{"any":["owner", role teacher]}` | `"auth"` | `"owner"` | role `admin` |
| Authentication → User management access | `users.read`: role `admin`, `users.disable`: role `super_admin` | | | |

A delivery application writes the same shapes with `driver`, `dispatcher`; Core code is identical.

## Corrections from independent security review S (must be in the implementation)

1. **Effective-rule protection.** The protection check runs at rule save, deploy **and delete**, on the *effective* expression (including the `write` fallback and the project-default row). `EnsureDefault` (`rules_service.go:137-151`) must provision `false`, not `"auth"`, for a collection referenced as a role source; deleting a rule row must not re-arm `"auth"`.
2. **`owner_field` integrity.** Create requires the new field value to equal `auth.uid`; update requires both old and new values to equal `auth.uid`.
3. **Soft deletes.** Role lookup ignores soft-deleted documents; `/restore` is checked against `update`, which for role sources must be role-only.
4. **Collection management.** `PATCH/DELETE /v1/database/collections/:collection` (ARCH-F11) require a `database.manage` policy or a trusted key; a role-source collection cannot be renamed or deleted while referenced.
5. **Every read path filters.** Ownership filters also apply to realtime fan-out (ARCH-F10), count, exists, and per-operation loads in batch and bulk.
6. **No report-only for role protection.** Protection is enforced from the first deploy; role documents written before enforcement are listed for owner review.
7. **Defence in depth for tokens.** Add `aud`/`typ` claims and HKDF-derived keys to separate dashboard and end-user tokens (today separated by different HMAC keys only).
