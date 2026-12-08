# Dual SDK parity — final report

Automated gate: `python3 local/engineering-tools/parity/parity_gate.py` (source-only, deterministic; self-test 10/10). Evidence: [parity_gate_060.md](evidence/parity_gate_060.md), [parity_gate_060.json](evidence/parity_gate_060.json). Inputs: backend at `a62c4f7`, `supersosdk` 0.6.0 (`03c3b2d`), `superso_flutter_sdk` 0.6.0.

| Measure | Result |
|---|---:|
| Backend public `/v1` routes (incl. 2 WebSocket) | 275 |
| Routes called by JS 0.6.0 | 252 |
| Routes called by Flutter 0.6.0 | 252 |
| Called by both | 252 |
| JS ≠ Flutter (either direction) | **0** |
| SDK calls to non-existent backend routes | **0** (Flutter CDN download allowlisted as dynamic URL) |
| Backend routes called by neither SDK | 23: 11 approved exceptions (8 legacy `/v1/database/:collection*` aliases, 2 OAuth browser callbacks, Stripe webhook) + **12 pending owner decision** |

**Gate status: FAIL until the owner decides the 12 notification routes** (plan 13 "owner decision per route"). Proposed dispositions (no SDK change needed for any of them):

| Route | Proposed |
|---|---|
| `GET /v1/notifications/inbox/users/:id` | server-only (trusted key) |
| `POST /v1/notifications/queue/:id/retry` | dashboard-only |
| `GET /v1/notifications/preferences/categories`, `…/languages`, `POST …/preferences/preview` | not exposed |
| `GET /v1/notifications/preferences/users/:id` | server-only |
| `PUT /v1/notifications/events/:id`, `PUT …/events/:id/templates` | alias of the PATCH routes both SDKs use |
| `GET /v1/notifications/events/:id/templates`, `POST …/events/:id/test` | dashboard-only |
| `GET /v1/notifications/channels`, `GET …/channels/:id` | dashboard-only |

Resolved since plan 13: `/v1/auth/devices*` (3) now in both SDKs; the four phantom dashboard-only queue/logs calls removed from both; Flutter inbox click uses POST.

Behavioural parity beyond routes (reviewed, [review record](INDEPENDENT_SECURITY_REVIEW_FINAL.md)): identical base-URL contract, typed errors, `AuthorizationErrorCodes`, payment semantics. Intentional idiomatic differences: naming (`sendOtp` vs `sendOTP`, flat Stripe methods vs nested), `CreateUserRequest` object vs options, plain 403 wrapping (JS module error vs Flutter `PermissionError`).
