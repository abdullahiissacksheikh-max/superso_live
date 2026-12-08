# 08 — Database policy security

## ARCH-F01 — rules bypass (critical)

| Item | Detail |
|---|---|
| Location | `backend/internal/modules/database/sdk/handler/sdk_collection_handler.go:208-235` (`checkRule`) |
| Defect | on deny it calls `response.CodedErrorWithDetails(...)`, which writes the 403 and returns `nil` (`backend/pkg/response/response.go:71-80`); every caller does `if err := checkRule(...); err != nil { return err }` and continues |
| Affected routes | list/get/create/update(PUT,PATCH)/delete/restore documents (`sdk_document_handler.go:30,63,81,114,138,162,181`), query/count/exists (`sdk_query_handler.go:37,101,144`), bulk (`sdk_batch_handler.go:94`); and the legacy shorthand `/v1/database/:collection[/:docId]` routes that reuse these handlers |
| Not affected | `POST /v1/database/batch` (per-operation evaluation, `sdk_batch_handler.go:150-158`; returns 200 with a per-operation `denied` error — evidence re-run after correcting the request field `operation`) |
| Since | `4476499` (initial source, 2026-11-06); in Production `69b62a4` |
| Reproduction | [`evidence/arch01_policy_test.go.txt`](evidence/arch01_policy_test.go.txt) → deny-all + key only: create 201, read 200, query 200, delete 200 |
| Other modules | reviewer S found one more instance: `parseProjectAndID` (`database/handler/saved_query_handler.go:192-201`, dashboard only, ARCH-F12); other helpers (`bindSDK`, `strictBody`, media `body`, `smsIdentity`) are safe |
| Independent reproduction | reviewer S: all 12 paths succeed under deny-all with key only; a PUT overwrote stored data; live rows 1 → 4 |
| Related | realtime `database:<collection>` channels bypass read rules (ARCH-F10) → A0b |

### Fix (A0, minimal)

Change the helper to `func checkRule(...) (bool, error)` and every caller to `if ok, err := checkRule(...); !ok { return err }` (the helper has already written the structured 403 `ACCESS_DENIED`). Do **not** return a sentinel or `fiber.NewError`: the global `ErrorHandler` (`cmd/api/main.go:158-164`) would rewrite it as a generic error (sentinel → 500; `ACCESS_DENIED` code lost) — review S. Fix `parseProjectAndID` the same way: return `(projectID, id, ok, err)` and have callers use `if !ok { return err }`. Tests: for every call site, deny-all ⇒ 403 `ACCESS_DENIED` and **no side effect** (row count unchanged, no audit write); allow ⇒ unchanged behavior; `auth` without token ⇒ 403.

### Impact of the fix

Correct behavior will appear as new 403s for any application that relied on the bypass: key-only access to collections whose rules are `"auth"` (the auto-provisioned default) or `false`. Before deploying, the owner can measure exposure read-only in Production (`db_audit_logs` actor/collection counts for SDK operations without a user, needs owner sudo for the database). See 16 for the options.

## Policy evaluator hardening (workstream C)

| Requirement | Design |
|---|---|
| Single evaluation point | one `policy.Evaluate(ctx, subject, operation, resource)` used by database handlers, batch, users, notifications, payments, storage |
| Fail closed | unknown expression, evaluation error, missing role document → deny; deploy rejects unknown forms |
| Ownership on lists/queries | server-side SQL filter; `count`/`exists` use the same filter |
| Role lookup | service-privileged read of `<collection>/<uid>`; memoized per request |
| Protected role sources | deploy-time check (07) |
| Limits | depth 3, 8 leaves, 4 role lookups per request |
| Audit | deny decisions counted per project/collection/operation (no data) for the report-only mode |
| Trusted server key | bypasses evaluation; still logged as actor `key:<id>` |
| Cross-project | role lookup always scoped to the key's project id |

## Security acceptance tests (must pass before C is approved)

1. Public key alone: deny-all and `auth` collections → 403, no side effect.
2. User cannot create/update a document in a protected role collection; deploy rejects an unprotected role source.
3. User A cannot read/list/update/delete user B's `owner` documents; queries return only A's.
4. Removing A's role document revokes access on the next request.
5. Token of project X with key of project Y → 401 (existing).
6. Disabled user's token → 401 (existing).
7. Legacy trusted key keeps full access; ordinary legacy keys gain no new authority.
8. Error bodies contain operation and collection names only, no document data.
