# PROG-10 security prerequisite implementation evidence

11 December 2026; implementation author: database specialist AI agent. Parent coordinator conveyed owner approval of Stage B O1–O9 and authorized local Development/Staging migration/testing. This record covers the assigned local code/test slice only, not all PROG-10 acceptance, independent review, shared-stage acceptance or release. No task statuses changed by this author.

Baseline main `ceae0d3` with unrelated pre-existing dirty worktree preserved. The five assigned source files were clean before this slice. Exclusive ownership was assigned by parent; draft/live rules implementation and migrations belong to parent. No API/server startup, Neon connection, provider call, credential retrieval, Production action, commit, push or publication occurred.

## Changes

| Source | Change and intended effect |
|---|---|
| [Index service](../../../backend/internal/modules/database/service/index_service.go) | Enable/Disable forward the project ID. |
| [Index repository](../../../backend/internal/modules/database/repository/index_repository.go) | `UpdateStatus(ctx, projectID, id, status, errMsg)` requires both identities; atomic UPDATE predicate includes project and UUID; zero affected rows returns existing `INDEX_NOT_FOUND` error. Known foreign and nonexistent UUIDs have identical repository outcome. |
| [Rule handler](../../../backend/internal/modules/database/handler/rules_handler.go) | Deployment reads the authenticated `uuid.UUID` principal type used by dashboard middleware, rejects missing/nil/wrong-type identity with 401 and records UUID string through existing service signature. |
| [Rule service](../../../backend/internal/modules/database/service/rules_service.go) | Only `EnsureDefault` default-lookup branch changed: return lookup error before provisioning; a transient default read cannot create weaker auth-only rules. Existing collection rows and deployed project defaults remain untouched. |
| [Collection repository](../../../backend/internal/modules/database/repository/collection_repository.go) | Soft-delete descendant predicate uses literal prefix comparison; `_` in valid collection names cannot match a sibling name. Project predicate retained. Existing metadata-only deletion semantics retained. |

Repository `UpdateStatus` signature is an internal Go interface change. Only the index service's two call sites use it; auth message-log UpdateStatus is unrelated and unchanged. Public SDK contracts/method signatures remain unchanged for this slice. Foreign-index status request errors remain mapped by existing dashboard handler (currently generic 500); a consistent public management 404 mapping belongs to the new management adapter, not this narrow source scope.

Mandatory per-surface assessment for this slice: backend security patch; JavaScript SDK **No change required**; Flutter SDK **No change required**; JavaScript skill **no change**; Flutter skill **no change**. No SDK package/version/public export changed. Future management APIs remain separate additive SDK work.

## Verification executed

Go auto toolchain in `backend/`: `go1.25.0 darwin/arm64`. `GOPROXY=off` and `GOFLAGS=-mod=readonly` used; no new dependency or toolchain installation. All commands unset `DATABASE_URL`. Build temporary files were directed into `.run/p10/tmp` under workspace.

A new disposable PostgreSQL cluster was created with existing `initdb`/`pg_ctl` in `.run/p10/pg`, using Unix socket `.run/p10/socket`, port 55510, TCP disabled. Synthetic database `prog10_security` only. Authentication uses local fixture trust, no real secrets. Parent requested cluster remain running for its migration/integration tests; parent owns eventual cleanup. Tests accept only dedicated `PROG10_TEST_DATABASE_URL` targeting `prog10_security` through a workspace `.run` Unix socket, never shared environment fallbacks. Repository integration uses connection-local TEMP tables, one connection, no changes to real application tables.

| Command / scope | Result |
|---|---|
| `go test -count=1 -run TestPROG10 -v ./internal/modules/database/service ./internal/modules/database/handler ./internal/modules/database/repository` with dedicated fixture URL | PASS: five top-level tests, ten nested cases, zero skips. |
| `go test -count=1 ./internal/authz ./internal/modules/database/handler ./internal/modules/database/service` | PASS: all three packages; existing parser/evaluator and handler regressions plus new unit tests. |
| `go vet ./internal/modules/database/service ./internal/modules/database/handler ./internal/modules/database/repository` | PASS, exit 0. |
| `git diff --check` on five owned source paths | PASS, exit 0. |
| Scoped `rg UpdateStatus` over backend Go source | Index repository interface and two callers use project identity; unrelated auth log interface preserved. |

Tests added:

- [Service regression](../../../backend/internal/modules/database/service/prog10_defaults_test.go): unavailable project default returns original error with zero saves/deploys; existing draft, existing live, project deny-default and legacy unconfigured initialization retain expected behavior.
- [Handler actor regression](../../../backend/internal/modules/database/handler/prog10_rules_actor_test.go): authenticated UUID survives to deployment actor; absent identity, nil UUID and string identity cannot reach service.
- [Real PostgreSQL regression](../../../backend/internal/modules/database/repository/prog10_security_test.go): known foreign index UUID cannot enable or disable through actual service/repository SQL; owner status transitions succeed; unknown UUID is not found. Collection deletion removes target/descendant metadata only, preserving underscore-matching siblings, longer sibling names and another project's exact-name rows.

The handler test injects the middleware's typed local principal; it is not a full developer login/JWT route integration test. Repository tests execute real SQL through actual service/repository, not full API route ownership middleware. Parent's independent review/integration must cover complete request chains.

## Remaining mandatory work and limitations

- Duplicate project-default rule rows require parent-owned migration/disposition. This author did not read or modify shared environment databases. Conflicting duplicate effective values must not be silently chosen or deleted. PROG-10 cannot be complete until disposition/migration and regression evidence exist.
- Draft/live separation and immutable revisions belong to the subsequent parent-owned change; no edit was made to those methods or repositories.
- Full same-candidate Development/Staging, old published SDK integration and independent security/QA review remain parent-coordinated gates. These local results do not prove shared staging or Production behavior.
- Existing `collection_purge_test.go` creates a cluster under `/tmp`; it was not executed here because this mission requires workspace-only actions. This limitation does not weaken the new dedicated fixture's actual PostgreSQL evidence. Parent may separately adapt/authorize a workspace-conforming full suite.
- No Production patch or deployment performed. Parent must record exact approved candidate, migrate/restore validation and release authorization before promotion.
