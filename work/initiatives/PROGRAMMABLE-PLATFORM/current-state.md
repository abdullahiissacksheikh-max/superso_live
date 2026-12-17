# Current state, evidence limits and toolchain

Investigation dated 11 December 2026, main `ceae0d3` with a substantial pre-existing dirty tree. No product file was modified by this mission. Root owns shared tracking plus architecture synthesis; three AI specialists own separate database, security/payment and SDK documents. These are existing Engineering Operating System roles combined by scope, not fabricated individuals for every specialty.

## Verified baseline

| Area | Evidence classification | Finding |
|---|---|---|
| Git | Fresh local | Correct root `/Users/abdullahi/Desktop/superso_live`, main, HEAD ceae0d3; prior commits 9ae40cd/1fd9f1b/85f4354/b101644. Dirty source/docs/untracked paths existed before mission and preserved. No commit/push. |
| JS package | Fresh public registry + artifact comparison | npm supersosdk latest 0.7.0, repository superso_sdk; archive compares equal to all 713 local dist files. Full digests/source distinction in [SDK evidence](sdk-dx-release.md). Local source has prior dirty edits, so dist equality is not a claim every source file equals published source. |
| Flutter package | Fresh public registry + artifact comparison | pub.dev superso_flutter_sdk latest 0.7.0, repository superso_flutter_sdk; all 53 lib files match downloaded archive. No other workspace/release checkout accessed. |
| Official skills | Fresh local | 0.7.0 revision 3, both ZIP content equals canonical sources; canonical validator passes with existing packages-070 inputs. R3 independent release review was pending before this mission; preserved as separate open work, not silently completed. |
| Production compatibility | Historical repository release evidence only | b101644 backend/dashboard and published 0.7.0 acceptance reported 8 December in [final checklist](../../../audits/superso_general_purpose_architecture/implementation/FINAL_ACCEPTANCE_CHECKLIST.md). No fresh Production access or API request. Human review/proxy/report-only/legacy token/payment expiry items remain open. |
| Runtime source | Fresh static inspection | Shared Core authz, owner metadata, roles, project policies, key types, tenant middleware, draft/rules catalog and payment implementation inspected. Existing tests read, not executed as live evidence. |
| Development/Staging | Historical runbook only | Separate Neon environments, local stage runner; starting API migrates and is not authorized in Stage A. No sign-in or credential retrieval. |

## Capability matrix

Legend: source verified means code-path evidence, not successful runtime. Dashboard-only means existing management UI/backend contract without a supported external management SDK. No reviewed capability was classified deprecated; uninspected provider/device behavior remains requires further evidence.

| Capability | Classification | Reuse / gap and authority |
|---|---|---|
| Auth/database documents/query/realtime/media/storage/notifications/AI/runtime payments | Existing source and published surface verified; runtime evidence historical | Preserve official eight SDK modules. Full published callable/transport inventories are linked in [skills index](../../../skills/README.md) and [SDK inventory](sdk-dx-release.md). No blanket live-provider claim. |
| Application user management policies/peer-admin restrictions | Existing source verified | Reuse users.* authorization; app admin is not a platform developer. [Security inventory](security-payments.md). |
| Collections explicit/implicit/list/get/display-name/delete | Existing official runtime + dashboard; incomplete deletion semantics | Reuse store; distinguish metadata soft-delete from permanent dashboard purge and path rename. [Database inventory](database.md). |
| Collection provisioning with atomic deny baseline | Missing secure control-plane contract | Existing initialization may provision auth-only; new management transaction must avoid exposure window. |
| Rules grammar/six operations/role-source protection | Existing source verified | Reuse Core parser/evaluator; no duplicate engine. |
| Rules CRUD/deploy | Existing dashboard-only | Expose through hardened shared services and dedicated management auth. |
| True live/draft separation/history/rollback/CAS | Missing/incomplete | Single row overwrite disables live evaluation; immutable revisions required. |
| Index CRUD/status/type choices | Dashboard-only catalog; incomplete | No physical builds for any advertised five kinds; unique/text/TTL guarantees missing. Must not label ready from metadata alone. |
| INDEX_REQUIRED | Existing incomplete error/coverage | Preserve old code/status/message and threshold compatibility; structured suggestions and real compiler coverage needed. |
| Unified eleven policies and defaults | Existing dashboard-only management | Reuse store/allowlist; add validation/revision/audit/CAS and official clients. |
| Enforcement notifications/storage/AI | Existing dashboard-only | Reuse report_only/enforced, no invented modes for users/payments/database. |
| Would-deny | Existing aggregate only | Counts best effort, not request logs; expose honestly. |
| Dedicated management credentials/API/SDK | Missing | Separate project-bound grants, approved scopes and control router. |
| Declarative discover/pull/validate/plan/approve/apply/verify | Missing supported workflow | Extend Core coordinator; no separate BaaS or unnecessary CLI. |
| WaafiPay Direct execution independent of HPP | Existing source verified; provider behavior requires evidence | Exact merchant fields documented; separate UI prompts, preserve HPP. |
| Direct-only reconciliation | Blocked | Current lookup requires HPP; provider-supported non-HPP enquiry unverified. No invented provider contract. |
| Trusted price/order proof and complete payment reliability | Existing mechanisms but incomplete evidence/gaps | Reuse ownership/idempotency/resolver, complete unresolved reliability tests; no real-money calls. |
| Dashboard consistency | Existing authoritative stores, incomplete control-plane concurrency | Shared coordinator/revision needed; no redesign. |
| Skill provisioning instructions | Missing until released contracts | Keep current restrictions until actual management release; targeted dual-skill sync afterward. |

Complete existing method/route inventories relevant to infrastructure and payments are in [database](database.md) and [security/payments](security-payments.md), including middleware scope. Published full runtime route/callable inventories remain the existing canonical skill references; do not duplicate hundreds of unrelated endpoints in a new inventory. Proposed routes are exclusively in [API contract](api-contract.md).

## Engineering toolchain qualification

Fresh PATH discovery found: rtk, repomix, rg, fd, bat, eza, tokei, scc, ast-grep, ctags, gopls, difft, delta, shellcheck, semgrep, trivy, actionlint, hadolint, lychee, typos, http, jq, k6, websocat, grpcurl, hyperfine, colima, docker, uv, uvx, just, mise, direnv, watchexec, mkcert, infisical, restic, age, sops, node, go, dart, flutter, gh, xcodebuild. Playwright executable absent on PATH; this does not prove project dependency/browser support absent. No installations/config changes. Only selected tools were used.

Fresh version checks exit 0: RTK 1.3.0, rg 16.0.0, Node v24.7.0, PATH Go 1.23.2, Infisical 0.45.19, gh 2.92.0. PATH Go is older than backend requirement; reuse existing qualified toolchain selection for future tests, no global replacement. CLI presence/version is installed evidence only, not authentication, daemon, scoped access, device or stage operation proof. SDK artifact downloads and canonical skill validation are actual operational read-only checks. No credential check was necessary.

Global RTK instructions explicitly loaded from the owner-referenced RTK.md direct supported commands normally to avoid double compression. RTK help confirms supported Git/search/test/tool wrappers and bypass/recall recovery. Initial gain: 3,854 commands, 349.8K estimated tokens saved (22.0%). These are global RTK estimates, not this mission's measured subscription savings. This session shows compact rg output/recovery hashes. Actual automatic callback of every external model client remains unverified; existing [RTK evidence](../../../docs/engineering/tools/ai-context-and-mcp.md) already records narrow configuration/processor tests. No global hook file or configuration changed. Use raw/bypass when security/errors are elided, never infer security from compressed output.

Current tool metadata exposes local shell, agent delegation, CUA/browser and node interfaces; no Serena, Context7, Playwright, Chrome DevTools, Mobile MCP or XcodeBuildMCP tool was exposed by focused name/description discovery. No new registration/connection requested. Existing GH auth, npm OIDC, Flutter publication and operator VPS procedure are reused through canonical [release](../../../docs/operations/release.md) and [operations](../../../docs/operations/README.md) knowledge. Later 0.7.0 records supersede older 'npm OIDC first release pending' statements; do not recreate authentication to resolve stale prose. Infisical scope qualification remains separate. Nothing here authorizes Production secret access or rechecking the VPS.

## Evidence gaps and architectural disposition

Source-confirmed tenant predicate omission, rules draft overwrite, nullable default uniqueness, audit actor typing, unsafe metadata prefix delete and initialization error handling are recorded as Stage B prerequisites, not fixed during Stage A. Releasing official management capabilities on top of them is blocked. Direct-only provider enquiry must be qualified before claiming the complete payment requirement. Current Production compatibility remains historical; Stage B requires fresh authorized same-candidate Development/Staging and old-client evidence. A future architecture approval authorizes implementation only to its defined scope, not publication/production/migrations/paid providers.
