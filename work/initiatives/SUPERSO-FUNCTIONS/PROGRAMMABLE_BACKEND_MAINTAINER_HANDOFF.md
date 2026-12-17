# Superso Functions handoff for the Fully Programmable Backend maintainer

**Review package. Combined integration acceptance is open.**

Functions worktree and branch are `/Users/abdullahi/Desktop/superso_functions` and `feature/superso-functions`. The base commit is `ceae0d359e3d7c0721fc16dd54b6307204ed96dd`. The recorded base-only candidate tree is `aa40a70703a611c3551978524cc3279123c19989`. No tree identity is asserted for the overlay composition.

## Immutable artifacts

| Artifact | Exact local path | SHA-256 |
|---|---|---|
| Review bundle | [`/Users/abdullahi/Desktop/superso_functions/.run/functions/coordinated-handoff-kg9cyjac/superso-functions-review-1d2d6de2632703fac96c69e7f866a38e8e5b39dd7660be970855d3ce553da3e3.tar.gz`](/Users/abdullahi/Desktop/superso_functions/.run/functions/coordinated-handoff-kg9cyjac/superso-functions-review-1d2d6de2632703fac96c69e7f866a38e8e5b39dd7660be970855d3ce553da3e3.tar.gz) | `1d2d6de2632703fac96c69e7f866a38e8e5b39dd7660be970855d3ce553da3e3` |
| Bundle manifest | [`/Users/abdullahi/Desktop/superso_functions/.run/functions/coordinated-handoff-kg9cyjac/manifest.json`](/Users/abdullahi/Desktop/superso_functions/.run/functions/coordinated-handoff-kg9cyjac/manifest.json) | `8e117f9d06701b14de35967f4e44f0d2156fd4abd107bfee546a3d039fa8adaa` |
| Detached review evidence | [`/Users/abdullahi/Desktop/superso_functions/.run/functions/coordinated-handoff-kg9cyjac/review-evidence-304c769ddc0767e43644a64525bd39250a858452a8fac3e735f2cebb85dd42a7.tar.gz`](/Users/abdullahi/Desktop/superso_functions/.run/functions/coordinated-handoff-kg9cyjac/review-evidence-304c769ddc0767e43644a64525bd39250a858452a8fac3e735f2cebb85dd42a7.tar.gz) | `304c769ddc0767e43644a64525bd39250a858452a8fac3e735f2cebb85dd42a7` |
| Original 405-file patch | [`/Users/abdullahi/Desktop/superso_functions/.run/functions/integration-candidate-iydnq3h2/freeze-hqeieusz/functions-89ccf181e9bf1e22b360a207226d13888d88c3d99decd6f1654f10c60bd78d59.patch`](/Users/abdullahi/Desktop/superso_functions/.run/functions/integration-candidate-iydnq3h2/freeze-hqeieusz/functions-89ccf181e9bf1e22b360a207226d13888d88c3d99decd6f1654f10c60bd78d59.patch) | `89ccf181e9bf1e22b360a207226d13888d88c3d99decd6f1654f10c60bd78d59` |
| Original patch manifest | [`/Users/abdullahi/Desktop/superso_functions/.run/functions/integration-candidate-iydnq3h2/freeze-hqeieusz/manifest.json`](/Users/abdullahi/Desktop/superso_functions/.run/functions/integration-candidate-iydnq3h2/freeze-hqeieusz/manifest.json) | `a072df450459c0bd216fc7f391819f92b3c4c483d6b027b5166e493bda2e2454` |

## Successor overlay

The archive contains the original patch as an opaque member. Of 32 pinned source paths, five already match the original manifest and 27 appear under overlay/. Paths in the table are relative to the repository root. The sidecar gives each path’s SHA-256, size, original input identity where available, and review reference. A missing original input record means the path was outside the frozen input list.

| Overlay path | SHA-256 |
|---|---|
| `backend/internal/modules/functions/control/native_enable_test.go` | `9e02e9c76faeea202657c5282425b53ef66ae579d83449832ff0b8cc35f07024` |
| `backend/internal/modules/functions/control/retention_plan_test.go` | `2162b0e9e4f41065df9a2bf13e4f85e2cbc17356053a2c2b43270bd54171a416` |
| `backend/internal/modules/functions/control/retention_scan_test.go` | `3667a74327de2218576e1f5f54185cf7e28b96b863e6fd575bf250adf465bfc2` |
| `backend/internal/modules/functions/control/update_review_test.go` | `5217584c6cc63b04c3fdb01012835bbe250e528e849e196379c1734c43e21f43` |
| `backend/internal/modules/functions/migrations/testutil/cluster.go` | `7b6bd15bfd1b006c3c14fb58f87217be2964b5b40e7ee55b652e06a015a93629` |
| `backend/internal/modules/functions/migrations/testutil/ownership_ledger_test.go` | `be3ba6eafdeeea64e5d2a3a10c2ed4245e646603c5dc7f1dcd79238c7e92fe83` |
| `backend/internal/modules/functions/migrations/testutil/process_darwin_cgo.go` | `923480e5003eb37e25679e132c263376e3326350503a1805161a1ab01ec78443` |
| `backend/internal/modules/functions/migrations/testutil/process_identity_test.go` | `0d1586462720ae8defedb06ac97558caf42f915dc2434f08f0d87df0eff89eb0` |
| `backend/internal/modules/functions/migrations/testutil/process_linux.go` | `b732381669981a3f4bb5bec1b69d96184afa5bae3246c87c23e93e454ebcfb29` |
| `backend/internal/modules/functions/migrations/testutil/process_proc.go` | `9a55b7ca2f8fef4a5011bbb12b96554a7079f5d195865d9d179f6ef4badbbff3` |
| `backend/internal/modules/functions/migrations/testutil/process_unsupported.go` | `68294a15bb2a7e7811ada32957a51628bfeb22c5047685505623361bcb0e0a9f` |
| `backend/internal/modules/functions/migrations/testutil/tool_versions.go` | `b69be8e2fbff28e75e6cc9ee1db1eab6983e585ac724ce644882208736cfd744` |
| `backend/internal/modules/functions/migrations/testutil/tool_versions_test.go` | `966fab95e8913245571dbd449c1bc316cb395374e7eed73de7cb45d72d465293` |
| `backend/internal/modules/functions/orchestration/local_drain_test.go` | `d7f1a6fe40cdbbf3ffa9a8891196915a5276b0159463db039f3ddb433bcd9e6a` |
| `backend/internal/modules/functions/workerpool/claim.go` | `242c5a6643fee6ba044b867946b21443fd07d3bf360efd1ab415f6c8b22ab638` |
| `backend/internal/modules/functions/workerpool/claim_test.go` | `0ba50d7ca374f6408419a5f93ef7246c16a47475e7ca9b621cfc8009752d0fb7` |
| `frontend/src/pages/projects/ProjectLayout.tsx` | `262e30e0b7b1ba9aa1a38a499e9b5702a4c5c72237bcd8b637a3073939a01ece` |
| `frontend/src/services/functions.service.ts` | `2617c7c3e2aa2bada9420069ee6ce643af632479e4f15cb2ece075db4ff90055` |
| `frontend/tests/functions/detail-reads.test.ts` | `8fc643d945b2943cd72aad529c0a1053f4a3201ef2a3a1aa7ebd922b56a7ac7b` |
| `frontend/tests/functions/project-layout-identity.test.tsx` | `adfd95f13c5081a97c212a2d0e6c10c6b7f588e4571bb532c80976d0994edd98` |
| `superso_flutter_sdk/lib/src/client/superso_http_client.dart` | `0345e1ae96696f2b2f5aacf46db870b5acd9850abac00e7788f950ab7dcc1565` |
| `superso_flutter_sdk/lib/src/functions/functions_module.dart` | `7e32f0b496ddc11cb36b7d8e1ec322cba458032e165132e534bfbabc90c4da45` |
| `superso_flutter_sdk/lib/src/functions/functions_types.dart` | `d5453a05c65dac7e4b176cdd58f0722d34439778cbcd1a19e48997c761ce2fe3` |
| `superso_flutter_sdk/test/functions_test.dart` | `1f97c0f569b231cd11cdfd230e785e04770fae6b1809d662caa84307c1bea012` |
| `supersosdk/src/client/HttpClient.ts` | `c6a4d432ee1874e5d46b113c7d5ba065b737ed693418cffe3073a6b1cb124882` |
| `supersosdk/src/functions/functions.ts` | `817ea952db2e57e84088bd48d111f284316b562913a6c6d15ebdba25dd950190` |
| `supersosdk/tests/functions-contract.test.ts` | `9d431b7af203f61e3e3fdc1656a90d3c65591812d773c821ef7e0f98fd2654bb` |

## Review evidence and limits

The independent review checked all 56 regular members and all 32 source references. The original patch author previously recorded a same-base replay and Gitleaks pass. The successor overlay has its own Gitleaks pass. The detached archive contains the independent packaging report plus exact update, Flutter, native-enable and retention freeze records used to corroborate source identity. The bundle and detached evidence have separate digests.

Scoped source and mock evidence includes 12 JavaScript SDK tests, 23 external React flows plus isolated TypeScript and Vite checks, four dashboard layout regressions and one dashboard detail route test. Flutter source review and source package provenance passed. Nine Flutter tests remain unrun. The Go successors retain static review evidence with fresh execution held. Historical backend and metadata evidence stays bound to the archived source.

## Coordination prerequisites

1. Provide the Programmable Backend base commit, reviewed candidate commit or immutable patch digest, migration IDs and verified shared contract deltas. Use that checkpoint for review without accessing active worktree files.
2. Obtain dispositions for the Go module-isolation check, the independent expected-tree check and the separate Flutter launch failure. Keep native assembly verification held pending the applicable safety review. See [verification prerequisites](COORDINATED_VERIFICATION_PREREQUISITES.md).
3. Reconcile migration identifiers and registration, owner/session policy, API-key scopes, project archive/relabel/delete, native service authorization, dashboard routes and both shared SDK transports. Migration 011 needs a separate registration decision. Reconcile the approved dependency and worker configuration before a combined run.
4. Verify one combined candidate through Development and Staging, real isolated Linux/KVM qualification and independent QA/security. Coordinate SDK versions, publication and Production release only through their existing gates.

This package does not authorize application or deployment. Review of the exact expected tree, environmental verification, and owner release authorization remain open. The existing Production VPS and parallel worktrees remain outside this handoff’s operations.

## Reviewed update after the immutable bundle

The ProjectLayout response identity guard was reviewed after the bundle freeze. Keep the archive unchanged. The current worktree files in the table are a separate successor for maintainers to consider during coordinated review. The existing bundle still contains its original layout and fixture.

| Source | Current SHA-256 |
|---|---|
| `frontend/src/pages/projects/ProjectLayout.tsx` | `7a3a2e33ef98cba39505897e39b361f2127e75eb640898ab02d90a20bba39b0d` |
| `frontend/tests/functions/project-layout-identity.test.tsx` | `184dc9db62a291c5e643e1b3fafd33fc715e4e288e5cd02b80389398a4614802` |

Five focused mock cases passed. The independent review records the saved TAP digest and separately observed source digests. [Project identity review](REVIEW-PROJECT-RESPONSE-SCOPE.md)
