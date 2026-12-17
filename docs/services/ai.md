# AI Gateway service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
Multi-provider chat proxy with usage limits and logs (OpenAI, Anthropic, Gemini, xAI, DeepSeek, OpenRouter, Ollama/custom).

## Architecture
Provider adapters in `client/`.
Source: [backend/internal/modules/ai](../../backend/internal/modules/ai).

## API contract
SDK `POST /v1/ai/chat` (JSON envelope); dashboard `/api/v1/projects/:projectId/ai/*`. Reference: [docs/ai.md](../ai.md).
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>12 registrations in <code>backend/internal/modules/ai/routes/admin_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/api/v1/projects/:projectId/ai/providers` | 40 |
| GET | `/api/v1/projects/:projectId/ai/providers` | 41 |
| GET | `/api/v1/projects/:projectId/ai/providers/:providerName` | 42 |
| PATCH | `/api/v1/projects/:projectId/ai/providers/:providerName/status` | 43 |
| DELETE | `/api/v1/projects/:projectId/ai/providers/:providerName` | 44 |
| POST | `/api/v1/projects/:projectId/ai/providers/:providerName/test` | 45 |
| GET | `/api/v1/projects/:projectId/ai/providers/:providerName/models` | 46 |
| POST | `/api/v1/projects/:projectId/ai/limits` | 49 |
| GET | `/api/v1/projects/:projectId/ai/limits` | 50 |
| GET | `/api/v1/projects/:projectId/ai/analytics` | 53 |
| GET | `/api/v1/projects/:projectId/ai/usage` | 54 |
| GET | `/api/v1/projects/:projectId/ai/logs` | 55 |

</details>

Source: [backend/internal/modules/ai/routes/admin_routes.go](../../backend/internal/modules/ai/routes/admin_routes.go)

<details><summary>1 registrations in <code>backend/internal/modules/ai/sdk/routes/sdk_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/v1/ai/chat` | 27 |

</details>

Source: [backend/internal/modules/ai/sdk/routes/sdk_routes.go](../../backend/internal/modules/ai/sdk/routes/sdk_routes.go)

## Data model
`ai_providers`, `ai_usage_limits`, `ai_usage_logs`, `ai_chat_admissions`.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `ai_providers` | yes | projects |
| `ai_usage_limits` | yes | projects |
| `ai_usage_logs` | yes | projects |

## Security
Provider keys encrypted with a key derived from `JWT_SECRET`. Usage-lookup failure can affect quota enforcement. Outside production use mocks or tightly capped test keys.

## SDK integration
JS: [supersosdk/src/ai](../../supersosdk/src/ai). Flutter: [superso_flutter_sdk/lib/src/ai](../../superso_flutter_sdk/lib/src/ai). Existing reference: [docs/ai.md](../../docs/ai.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
**No Go tests found.** Risk acceptance: quota enforcement including lookup failure, provider error mapping, cross-project denial, no secret in logs.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
See `git log -- backend/internal/modules/ai`. No per-service release history is recorded.

## ENG-047 candidate admission and settlement

The additive ai_002_chat_admissions migration runs after ai_001. Apply the candidate catalog in a disposable database first. Existing usage rows remain immutable. A request reserves one project-scoped admission before dispatch. The limits row serializes decisions under read committed isolation. Both pending and settled calls count against the UTC daily request limit. A configured token threshold compares observed usage since UTC midnight, Sunday or month start. One admitted completion can cross the threshold because the actual provider token count is unknown before dispatch. These thresholds cannot guarantee a fixed monetary ceiling.

Finalization moves the reservation into the immutable log atomically, including when the client cancels. Provider authentication or rate refusal consumes one request. Unknown token spend, an unfinished admission or an unmetered successful response holds subsequent token-limited calls in the affected window. Count outstanding admissions by project and age. Investigate a hold using the admission ID and independent provider evidence. Never refund it on timeout alone or edit historical usage. Quiesce callers and inspect outstanding admissions before reverting the API. Retain both tables for the next startup.

Provider redirects are refused. Typed errors omit upstream text. Set the final endpoint on the project provider. Preserve the existing public SDK request and response models. The disposable AI broker tests use a local provider and private worker TLS.

For local tests use the loopback provider. DeepSeek integration requires separate approval under [provider isolation](../engineering/testing.md#provider-isolation-for-eng-047). An inherited key or model setting never authorizes a request.
