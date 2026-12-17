# Independent native integration review

Reviewer: database/orchestration specialist (`/root/database`), independent of the root-authored integration changes. Date: 2026-12-11. Worktree: `/Users/abdullahi/Desktop/superso_functions`, branch `feature/superso-functions`. No shared database, credential retrieval, production access or API process started by this review.

**Current outcome: PASS for the corrected local native integration foundation; NATIVE-01/NATIVE-02 resolved in re-review below.** This is a focused review of newly added native metadata integration, not approval of the Functions platform, complete IMP02/IMP08 or runtime/security/stage acceptance.

## Scope

Reviewed `backend/cmd/api/main.go` default-off migration/metadata registration and archive/delete lifecycle wiring; `functions/control/lifecycle.go`; native project repository update/relabel guard and project handler error mapping; API-key exact-scope policy and validator additions; shared frontend permission list/hint; current-worktree `local/engineering-tools/qualify-stages.py --functions` opt-in and its retained metadata-only result.

The review does not independently approve my own migrations, persistence, orchestration or management implementations. Those have a separate reviewer. Private supervisor, broker, dashboard screen implementations and SDK changes are outside this focused review.

## Initial blocking finding NATIVE-01 (resolved below) — physical delete is outside the Functions erasure transaction

Severity: **high for lifecycle consistency**. Evidence is static control flow and transaction boundaries; a deterministic interleaving test has been requested from the implementation author and was not fabricated as executed evidence.

`projectService.DeleteProject` archives, calls the Functions internal deletion step, then separately calls native `repo.Delete`. `control.Lifecycle.DeleteProject` obtains the project row lock, drains/purges, erases all Functions metadata and **commits**, releasing that lock. Native `projectRepository.Delete` subsequently starts a distinct transaction. The existing process-local `deleting` map is checked only by concurrent delete calls in that process; restore and ordinary update/create paths do not participate.

A valid interleaving is:

1. Deletion archives the project; Functions erasure commits.
2. A concurrent restore (or status update to active) commits after that lock is released.
3. The owner creates a fresh Function draft against the now-active project and qualified global registry. `CreateDraft` legitimately acquires the project lock and commits.
4. The original deletion invokes the separate physical project delete. Its `ON DELETE RESTRICT` Functions ancestry prevents deleting that new Function, so deletion fails with a database error while the project is active. Other newly created platform data with cascading ancestry can instead be removed by the outstanding delete.

This does not establish a cross-project access vulnerability; the existing tenant FK protects the newly created Function. It does violate canonical integration24's requirement that no new Functions row race physical deletion and that failed cleanup preserve an archived project. The in-process delete map cannot resolve the cross-process boundary.

Required correction: put final internal Functions erasure and native `projects DELETE` under one shared project-row transaction, or add an equivalent durable distributed deletion fence respected by restore, update and Functions create/admission paths. Preserve mandatory external drain/purge and internal-step fail-closed behavior. Add a deterministic concurrency test with restore/create attempting the final boundary, and rerun lifecycle/native handler and existing project regressions. The initial review requested those changes; the resolution and independent re-review are recorded below.

## Initial nonblocking NATIVE-02 (resolved below) — qualification script whitespace

`git diff --check` reports trailing whitespace at `local/engineering-tools/qualify-stages.py:10`. Remove it before integration. No runtime safety consequence was found from this whitespace.

## Verified local evidence

- `cd backend && go test ./internal/modules/functions/control ./internal/modules/apikey/policy ./internal/modules/apikey/validator ./internal/modules/project/... -count=1 -race` — PASS; tool summarized 22 test/subtest passes over12 packages. These tests use private disposable PostgreSQL; native JWT/account middleware and SQL handlers are exercised, not mock durable success.
- `cd backend && go vet ./internal/modules/functions/control ./internal/modules/apikey/policy ./internal/modules/apikey/validator ./internal/modules/project/...` — PASS.
- Frontend API-key helper tests compiled with the installed TypeScript compiler to uniquely owned `.run/functions/native-integration-review-JdD1Da/`, then `node --test .../tests/api-keys/apiKeyForm.test.js` —8 passed,0 failed. This proves helper regression only, not browser UX acceptance. Node emitted a module-type autodetection warning; no parent configuration was changed.
- Existing native tests cover unchanged-environment update success, relabel rejection with nondeleted Functions, real owner JWT requests, idempotent draft create, unknown runtime422, private cleanup refusal without custody, metadata-only cleanup/retry and canonical tenant table inventory ownership. They do not populate every retained FK graph or demonstrate the cross-process final-delete interleaving above.

## Stage script safety and exact evidence boundary

Static reading confirms Functions opt-in requires the current Functions worktree/branch under ordinary Python execution; a unique `.run/functions/stages/run-*` directory owns the binary, new PostgreSQL cluster and logs. Environment allowlisting omits stage env files and credentials. The API runs from the fresh directory so Development dotenv cannot read repository configuration; Staging does not load dotenv. Both databases and API ports are new loopback targets. The same built binary runs both stages under a localhost-only macOS network sandbox. Cleanup terminates only owned `Popen` handles, stops that run's own cluster and removes synthetic DB/log material. No runtime is seeded qualified, and no public worker listener or guest execution is registered.

Read independently, retained `.run/functions/stages/run-rorchkj4/result.json` records34 passing checks against binary SHA256 `c13c2c9a83b199e544f4600eb8c7a6dd9bddee4757e33c7ea9b463f17786281c`. I inspected that existing report and script; I did not rerun or relabel it as fresh independent stage execution. It explicitly says **disposable local API stages; no shared stage access**, `functions_metadata_only: true`, runtime qualification blocked, and full Functions acceptance false. Cookie/bearer stage separation and native empty metadata lists/denials are covered. Shared Development/Staging infrastructure, real Functions lifecycle, SDK execution, builders/runners and all-language acceptance remain unverified.

Optional hardening: replace Python `assert` path/branch guards with explicit exceptions so `python -O` cannot remove them. The script's independently created local targets and sanitized environment already bound this reviewed run; this is not the blocking finding.

## Reviewed candidate fingerprints

SHA256 values before author correction:

| File | SHA256 |
|---|---|
| `backend/cmd/api/main.go` | `23194527ba6f885866a721b28de62846f5e3743e89ee8e57e7b31e2479061577` |
| `backend/internal/modules/functions/control/lifecycle.go` | `6c21cb06f6a913d5274a8909aa2cc85c632533ef3ac913c8a42812025b386baa` |
| `backend/internal/modules/project/repository/project_repository.go` | `1ca352eed3d40efb6d922900d0b88b4786c0e5fd298aac30ebe40f46ab4c4e9e` |
| `backend/internal/modules/project/handler/project_handler.go` | `55d1e1576285e60028f8898eeaab6e2dfbd7ca725147e9ee7326786678890dd4` |
| `backend/internal/modules/apikey/policy/policy.go` | `a691217fba504222ffa71b3b2f446573b74b5bbab03df01e07658b8746310e9a` |
| `backend/internal/modules/apikey/validator/api_key_validator.go` | `32fc554702086b4f2a60186bfe4a47ffdf933ded401f5e1a13ba49d658351da9` |
| `frontend/src/components/api-keys/apiKeyForm.ts` | `2bad36448bf2c09abb055a82ae8825ff2e4ba3bb2e2827c6503468f5e9a6e23e` |
| `frontend/src/types/api-key.types.ts` | `9a666cb0b262a3c9f69b90630a39cbacb5176b4234559dace0d016ecf99e952d` |
| `local/engineering-tools/qualify-stages.py` | `f5f8d36c507232c23feeb67d4112cf23a44083e096d4be910ca2307cfa0f50dd` |

The root owns correction and integration. A passing local build or metadata stage report does not close NATIVE-01 or promote missing mandatory runtime/security gates.


## Corrected candidate re-review — NATIVE-01 and NATIVE-02 resolved

The author added a durable **private** `functions_operations.kind='internal_project_delete'` fence rather than changing the public Operation enum or adding a competing project migration. Initial deletion locks the project, atomically archives it and creates one retained fence. Functions erasure preserves that row across cleanup success/failure and retries. Native project `Update` and restore/unarchive take the project lock and reject a fenced project. Native physical `Delete` locks the project, requires archived state plus the fence when the module is installed, then removes the fence and project in the same transaction. This prevents new Functions creation from racing the gap: the project stays unavailable until it no longer exists.

The author also moved Functions authority revocation into the native archive/status transaction: `SetArchived(true)` and `Update(status != active)` disable enabled Functions, advance generations/epochs and request cancellation before commit. A restore occurring before the best-effort archive callback cannot revive the prior function authority. The later callback is no longer the authority source.

The private deletion discriminator must remain excluded from future public Operation projections and generic retention/purge logic. No public operation lookup is registered in this reviewed candidate, and the deletion path explicitly preserves the fence during metadata erasure. No mutable owner API can edit the private fence.

Independent reviewer-owned regression `backend/internal/modules/functions/control/native_review_test.go` now demonstrates the actual formerly vulnerable gap. In its private PostgreSQL fixture, missing object custody first refuses cleanup while retaining archived state plus exactly one fence. A fresh lifecycle instance retries after the zero-byte never-stored fixture metadata is marked deleted. In both the failed-cleanup state and the committed metadata-cleanup gap,4 concurrent restores,4 ordinary status updates and4 Function creates are rejected. Native final deletion then atomically removes the project and fence. This is metadata/callback-boundary proof, not real object erasure or guest drain evidence.

Executed against corrected source:

- `cd backend && go test ./internal/modules/functions/control ./internal/modules/apikey/policy ./internal/modules/apikey/validator ./internal/modules/project/... -count=1 -race` — PASS,24 test/subtest passes across12 packages reported. Includes the reviewer-owned concurrency gap fixture and the author's archive→restore-before-callback regression plus real JWT/SQL owner HTTP tests.
- `cd backend && go vet ./internal/modules/functions/control ./internal/modules/project/...` — PASS.
- `git diff --check` on the reviewed native/control/project/frontend permission/script paths — PASS. NATIVE-02 trailing whitespace is removed.

I also read the root-authored management HTTP wrapper and updated `RegisterOwner` order: static runtime catalog first, then static secret/configuration routes, then the generic function route. Request schemas/unknown fields/body caps/UUIDs, native JWT identity, mutation origin checks, idempotency keys, safe error mapping and write-only secret responses are explicitly enforced. Main still opts in migrations/routes only for the exact `FUNCTIONS_CONTROL_PLANE_ENABLED=true` value; its injected store has no default key custody or grant qualifier. **I authored the management store and therefore do not independently approve its storage/crypto/authorization implementation in this review.** The root owns that independent review separately. HTTP routing approval does not make missing custody or qualified grants operational.

The script's newer `--regression` mode was statically reviewed: it creates random disposable selector databases in its own initialized cluster, injects only those URLs into an otherwise allowlisted environment, and records skipped tests separately. Its native Go regression subprocess is intentionally outside the API network sandbox because fixture-owned Unix-socket processes require it; the report states that boundary. API Development/Staging processes remain localhost-sandboxed. I did not execute or approve a full regression/stage run of this newer candidate. The34-check binary report above remains historical candidate-specific evidence, not proof for newly changed source.

Corrected candidate SHA256:

| File | SHA256 |
|---|---|
| `backend/cmd/api/main.go` | `c2991c43151e44431605afe7394476956142db21dcabc4aecb61dc2ab4011e44` |
| `backend/internal/modules/functions/control/lifecycle.go` | `de21264a2a9293384a3587eecefcaf094b5882d249a34bfed328648977ba93c7` |
| `backend/internal/modules/functions/control/http.go` | `ba10038c842b9b4cdf2dbad920d5fce4a781980f4b9348a768221a4f961723aa` |
| `backend/internal/modules/functions/control/management_http.go` | `e642dd8e989e30a17e14bea57d72444708b9887b0b109b632d2b6723cfbd87bc` |
| `backend/internal/modules/functions/control/native_review_test.go` | `7f9e5b96aa71b48bae9059bcaf3c8a180841730a55ae05ed124f01ff4e53d19a` |
| `backend/internal/modules/project/repository/project_repository.go` | `8f50bc93535df210223cebfb343bf21b4815eedb3522b6bb768491a0079087d7` |
| `backend/internal/modules/project/handler/project_handler.go` | `d139edc67f676515ef821db49f07c4438f7f8e54a20172a61ad0d2cfb5042cca` |
| `local/engineering-tools/qualify-stages.py` | `1fbf16dee6a4089642ae552b9fcdaa9a3571512aec0e253834cbc397129d7632` |

No blocking finding remains within this narrow corrected native integration foundation. Real supervisor drain, private object/backup erasure, complete populated FK graph deletion, qualified broker/worker operations, all79 endpoints, all-language lifecycle and shared Development/Staging/final release gates remain mandatory and unapproved. Do not label an entire IMP task or the Functions platform done from this result.
