# Independent private adapter and supervisor review

Reviewer: root. Author: artifact_runtime. Status: PASSED for the exact locally tested source below; physical qualification and native integration remain open. Updated: 2026-12-11T21:20:30.130297+00:00

37 runtime/supervisor race cases passed, with vet. Node syntax, Python AST (no imports), shell syntax, Dart analyzer/kernel compilation and Go Linux amd64/arm64 cross-compilation passed. No adapter, handler, dependency script, compiler command from a tenant, or VM ran. Detailed wrapper checks: .run/functions/private-adapter-independent-68fq3pk2/checks.json. Race log: .run/functions/private-adapter-independent-final.jsonl.

PA01 was reproduced by constructor-only reviewer test: trusted host/artifact keys accepted without current Core lease authority. Failed log retained at .run/functions/private-supervisor-review-finding.jsonl. Correction makes nil/typednil-safe current guard mandatory, detached binding/manifest copies and pre-staging plus immediate pre-launch checks under the absolute deadline. Reviewer tests prove revocation after staging prevents launch and removes the private tree; callback/caller mutations cannot alter admitted allocation or verified manifest.

PA02 was found by source review: build omitted application.ext4 yet unconditional ownership change required it. Conditional ownership corrected. Actual trusted1GiB sparse staging+hash/copy/ownership/fake-launch test passed; this is not a valid ext4 image, real microVM or sandbox proof. Execution/readiness retain artifact signature verification; build has no prebuilt application drive.

Private readiness uses real physical job/lease IDs and no logical execution/subject; fixed trusted readiness mode loads/validates a handler without calling it. Build DTO/source boundary does not implement an isolated builder, dependency resolver, provenance export or verified version. Native current-guard/launcher/bridge orchestration, signed image provisioning, five-language runtime qualification and full stages remain open.

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/runtime/private_readiness.go` | `146c7b8c54e335848a70e69d5e865da4cc098ed21e24477f6c50df56d0c5236c` |
| `backend/internal/modules/functions/runtime/private_build.go` | `864c59d92abcf668e634c8c7d09c9971dd90cd0eb6e8b4b9b93a2e8e330d2229` |
| `backend/internal/modules/functions/runtime/private_control_test.go` | `6fca77d7c5b05d004427d254bac23de5f6f8c81b6803da4ae571da2ac78d5b75` |
| `backend/internal/modules/functions/supervisor/plan.go` | `93290d4e479bd65594d5f3199f998c1be11b8671f0f952b628acd2a74af4d7f1` |
| `backend/internal/modules/functions/supervisor/supervisor.go` | `d21f24407a60a4000dd63c1040508ec3eb4e43578091d5628d1ab92f8f23fdb3` |
| `backend/internal/modules/functions/supervisor/supervisor_test.go` | `165530863a99db3b1f4670cd047bca0ffd5000419b8495a820f7362ba1b08ad6` |
| `deploy/functions/guest/init.sh` | `a7cb128857268ab35ce8d873cc939326785a8be454cd31e34454b44910b75031` |
| `deploy/functions/guest/node/adapter.mjs` | `abe06032d6dad08738ee3826b57d17ab4d9b8523899bf81580456675ec72732e` |
| `deploy/functions/guest/python/adapter.py` | `c7c52a2b04856489570e807febc2617bb6e383a0f8038919a813f84963d344cd` |
| `deploy/functions/guest/go/main.go` | `fb8bae3e607c0d1e9c0edea4226c42e030d59a892c457bac2180993c50977f9d` |
| `deploy/functions/guest/dart/bin/runner.dart` | `a05ed503447a9f948d431758c547a5278f75df0c262d682cb25766c683fd6bcb` |
| `backend/internal/modules/functions/supervisor/authority.go` | `75aabddce1afc48525ffc81349b064c9f5eb65cb23ccf3546bc8ab925dcc0185` |
| `backend/internal/modules/functions/supervisor/private_review_test.go` | `3eea93c827642bf86c9f9f79c3085fc9fa20f5a803d6a7c73a44b1d514046d58` |
