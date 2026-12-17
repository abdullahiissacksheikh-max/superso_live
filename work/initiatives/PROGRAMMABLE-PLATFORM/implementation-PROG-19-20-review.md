# PROG-19 / PROG-20 independent consumer review

11 December 2026; reviewer `/root/consumer_review` (AI), distinct from SDK author. Existing PROG-19/20 review registered pending, then in-progress. Initial result: **changes requested for the original SDK snapshot**; focused offline transport/package checks pass, but two JavaScript wire-model corrections remain. This is not whole-task approval or release readiness.

## Corrected snapshot independent re-review

Same date; root author corrected both SDK findings and clarified the normative invalid-validation schema. **PASS for the corrected offline SDK consumer/source slice**, with mandatory Core/live/release gates below still open. JS Validation.normalized/digest are now optional; canonical WouldDenyBucket.day is required; Dart bucket adds a day getter. Independent strict consumer now rejects unguarded digest access and accepts canonical day. Both SDKs preserve absent invalid fields and their safe validity outcome. Product fixes were made by root, not this reviewer.

Independent corrected verification: fresh TypeScript compilation and management suites **7/7 PASS**, Dart management **5/5 PASS**, targeted Dart analyzer **0 issues**, canonical JS build/prebuild/postbuild **PASS** with valid ESM manifest. Rebuilt and packed locally under root authorization, then installed into a second fresh offline consumer with scripts disabled. **184 packed JS modules + five historical aliases PASS**; package consumers compile in **NodeNext/Bundler/legacy Node** modes, including negative optional-field typing. Corrected tarball `.run/programmable-sdk-review/supersosdk-0.7.0.tgz`: **741 files**, SHA-256 **`632dd1a7fe6363d2f45102507d8063a8e376a73de093abaa9928259fc3db7623`**. Still unreleased 0.7.0 working candidate, never published or substituted for existing release.

Corrected 20-file source manifest `.run/programmable-sdk-review/corrected-source-manifest.json`; SHA-256 of sorted compact JSON as defined below: `133dc4d8c92d1f8264042997a11fe83f30600200b2c34eda1dcaaf9fb6cd877e`. Initial aggregate ambiguity is superseded by this explicitly reproducible identifier. The original findings and original snapshot hashes remain below as historical review evidence, not current unresolved SDK findings. Backend capability limitations remain open independently.

Changed reviewed SDK hashes (SHA-256):

| Path | SHA-256 |
|---|---|
| `supersosdk/tests/management.test.ts` | `c2c20082fbdc8fa9f6c8fbfa424975bd782aaaf142c0ba7d2ae01e5b3b492f86` |
| `superso_flutter_sdk/test/management_test.dart` | `52687809bbc8049e93cc1d4a1adc1cf80cc094e2efec8141009075c76bd1f253` |
| `supersosdk/src/management/types.ts` | `5dcc0978c0aada4bc58e1ca9ce31c9106578b667190c89a4f3638e18e0339f1d` |
| `superso_flutter_sdk/lib/src/management/models.dart` | `2d1e56a08738a85d90020379f3707b64cd6de961fff3082bc48d9e12b3b3d912` |
| `work/initiatives/PROGRAMMABLE-PLATFORM/api-contract.md` | `1f84ef55ecaa66fe4c6c826c8c8666993299727da9eb5b1e3c1f88064a7b4c1a` |

## Scope and ownership

Read AGENTS, RTK, project index/status, active work/handover/checkpoint, task records, SDLC impact matrix, documentation/tool rules and the [author evidence](implementation-PROG-19-20.md). Reviewed new JS/Dart management boundaries, source, response models and transports against [approved contract](api-contract.md) and current Core routes/DTO/adapter source. Root owns backend; SDK author owns frontend during review. Reviewer owns only this report and ignored `.run/programmable-sdk-review/`. No SDK, backend or frontend product source edited. No secrets, external/provider requests, API startup, publication or Production access performed.

## Findings requiring correction

1. **Medium — JavaScript Validation promises fields absent from real invalid responses.** [types.ts](../../../supersosdk/src/management/types.ts) declares `normalized: Json` and `digest: string` unconditionally. Core [Validation DTO](../../../backend/internal/management/model.go) marks both `omitempty`; [ValidateResource](../../../backend/internal/managementcore/read.go) returns `valid:false` with errors before assigning either. The same omission occurs in configuration validation. The independent packed consumer injected that exact failure envelope and observed missing fields; `result.data.digest.length` throws TypeError. The matching TypeScript consumer function compiles in all three resolution modes. Model the two outcomes with a discriminated union or optional fields, and cover invalid validation in both SDK consumers. Dart already treats `valid` safely and retains absent fields; its `digest` getter returns an empty string, so no matching crash was reproduced. Reconcile the normative schema with the implemented invalid-response shape.

2. **Low — JavaScript would-deny date field disagrees with approved contract.** `WouldDenyBucket` declares optional `date`, while the normative schema specifies `day`. A typed consumer of `bucket.day` currently fails compilation (independent fixture explicitly expects that error). Add the canonical field with its exact contract semantics. Current Core evidence reads remain unsupported, so this correction is contract alignment, not proof of a working evidence backend.

3. **Evidence clarification — ambiguous author source aggregate.** All 20 individual source hashes match the author's manifest. The reported aggregate `b2b0d8f6d9abd1f4e4f14721f21cb30b082a0979b88cec8c31ca8f41f8ed6478` could not be reproduced from the current manifest using raw bytes, compact insertion-order JSON, or sorted compact JSON. This review uses the exact per-file hashes below and an explicitly defined aggregate: SHA-256 of Python `json.dumps(manifest,separators=(',',':'),sort_keys=True).encode()` = `f290a80b0e0a092f54e67e83c4b9761c4d5e222f4a01af49b761f3bcc5176fb9`. Raw author manifest file SHA-256 = `7c1fbd7145b1dc9aac215f624f35d36a1098ede2d34f9c541c975e5cc3769c2f`. Do not use the unexplained aggregate to identify a candidate.

Findings 1–2 sent to lead and SDK author; reviewer did not repair product source. Any later correction requires targeted re-review and a refreshed candidate hash.

## Independently executed checks

All success checks below are offline, injected transport, or existing loopback fixture checks. Mock agreement does not prove Core integration.

| Check | Actual result |
|---|---|
| Source strict TypeScript test compile | PASS (`tsc --noEmit -p supersosdk/tsconfig.test.json`) |
| Fresh test compilation into absolute workspace scratch path and management execution | PASS 6/6; existing 47 method/path/body vectors plus security/error/metadata checks |
| Fresh compiled full JS suite | 230 discovered, 228 passed, 2 skipped, 0 failed; relocation causes monorepo route-parity fixture path skips |
| Existing canonical JS compiled full suite | Exit 0 with dot reporter; this invocation did not emit a numeric summary and is not fresh-build evidence |
| Dart management focused tests | PASS 4/4 (`flutter test --no-pub test/management_test.dart`, SDK cwd); includes real IO redirect refusal using loopback |
| Dart targeted analyzer | No issues (`lib/superso_management.dart`, new management source and both management test files) |
| Fresh independent npm consumer | `npm install --offline --ignore-scripts --no-audit --no-fund` PASS using existing local tarball/cache |
| Packed JS module/import compatibility | All 184 packed JavaScript modules imported; five additional historical extensionless/file/directory specifiers imported; runtime root has no SupersoManagement export |
| Package-name TypeScript consumers | NodeNext, Bundler and legacy Node modes PASS under strict compilation |
| Independent negative/typed wire fixtures | Invalid validation omission/type crash reproduced; approved `day` field type mismatch reproduced; unsupported capability error propagates with secret-shaped detail removed |
| Candidate archive identity | SHA-256 `298ff75785c988da38899195578a5e607a6edc059475f6a77afdb902f2cffaee`, matches author artifact |
| Source snapshot identity | 20/20 individual hashes match author's recorded manifest |

Reproduction artifacts: `.run/programmable-sdk-review/consumer/review.mjs`, `review.mts`, independent consumer lock/package files, fresh `test-build/`, and `source-manifest.json`. Node v24.7.0 executed; no older Node runtime executed. The packed artifact is an unreleased working candidate still labelled 0.7.0, never replacement evidence for the published immutable 0.7.0 release.

Review-tool transparency: two scratch-file setup invocations used a nonexistent/wrong working-directory-relative path and failed before producing fixtures; they provide no test evidence. An initial TypeScript `--outDir ../.run/...` used repository cwd and may have emitted generated review-only JS at Desktop/.run outside the permitted workspace. Reviewer did not inspect/read that location; corrected invocation used absolute `/Users/abdullahi/Desktop/superso_live/.run/...`. Lead was notified immediately; cleanup outside the boundary is owner-directed. No outside project source/configuration was read. The corrected compilation and successful tests above are entirely within the authoritative project.

## Boundary and compatibility assessment

The runtime entrypoints do not re-export management. Package exports preserve ordinary root, historical explicit dist-file and directory aliases rather than restricting the package to root/management. Candidate ESM manifest parses and packed imports execute. The JS postbuild suffix correction is proportionate and produces valid JSON. Management source requires explicit project-bound credentials and has no runtime-key/session fallback; redirects and expired/wrong-project credentials fail, safe errors retain code/request metadata and omit echoed secrets. Dart IO availability is not trusted-tooling isolation; mobile distribution/secret safety still requires artifact-level verification. JavaScript browser-shaped construction guard and Dart unsupported-web fixture are convenience boundaries; backend authorization remains authoritative.

JS **minor** and Flutter **minor** independently for additive management surfaces, with patch-level postbuild repair included in the eventual JS release. No backend product change in this review. JS and Flutter skills each require targeted synchronization to the eventual exact released management contract, followed by archive verification; no skill change or package version selected here. Existing runtime imports/suites pass within the recorded offline scope; old-client/new-Core live semantics remain unverified.

## Core blockers and mandatory remaining acceptance

Current [Core adapter](../../../backend/internal/managementcore/adapter.go) advertises physical_indexes:false, declarative new_collection_references:false and indexes:false. [Resource reads](../../../backend/internal/managementcore/read.go) support rule get, policy get and enforcement get; most collections/index/list/history/evidence endpoints remain CAPABILITY_UNSUPPORTED. Any query key except revision is rejected with VALIDATION_FAILED; nonempty revision is unsupported. Thus SDK exists(path), pagination/filtering and history method presence are not backend completion. Those are Core implementation/integration blockers, not reasons to replace correct SDK paths or hide backend errors. Core route registration alone does not satisfy capability acceptance. Backend source is concurrently progressing; this statement applies to the hashes below.

Complete five-index lifecycle/physical/query/TTL evidence, every real management endpoint/auth denial/CAS/approval/receipt/operation outcome, actual Development then same-candidate Staging, dashboard consistency, actual JS/Dart acceptance apps and fresh-agent use, application browser/mobile bundle secret review, release/version/changelog/skill archive gates and owner release decision remain mandatory. No live-stage or provider proof was obtained. Direct-only provider dependency remains independent and unresolved; no client implements provider reconciliation. PROG-19/20 remain in-progress; no release/publication/deployment approval is inferred.

## Exact reviewed source hashes

SDK source snapshot (SHA-256):

| Path | SHA-256 |
|---|---|
| `supersosdk/package.json` | `6f232d83399f0e2f37f189a15d3aa3dac91d5f8249af2a3e40b0f1585fc06925` |
| `supersosdk/tsconfig.json` | `b957049b665ace8caaf27aaf3569d849230368e208c3e69480361f0695d22f7e` |
| `supersosdk/tsconfig.test.json` | `63b22dcb808318c1905f290bfe864c7812c397ffab64c6242d63e576fafd35d7` |
| `supersosdk/management.ts` | `8877973c47c197bdf06775d32c3a3818c7984863d6316ee43e21ce1e434b1e65` |
| `supersosdk/tests/management.test.ts` | `0d5708ac68b158d775145df9f903ce0e6330b45c6aea4b096bc28d7aeafc568a` |
| `superso_flutter_sdk/lib/superso_management.dart` | `142f6890c3ec5d3f1d10a01c5c16e886e1b34531855012cacd7551265f1c0996` |
| `superso_flutter_sdk/test/management_test.dart` | `f55e8dc91557cac0ee5739837fc135e598ab4473cb7af480b84b6867097a27e9` |
| `superso_flutter_sdk/test/management_web_guard.dart` | `251fd3e63a6c6ac18daa3aab84dc29cb903a0a62277f822140d7046ca4627888` |
| `supersosdk/src/management/client.ts` | `e2b1adda65b6c5825085c0a8f131644bdafcc46954103adacf777ce342fd6a14` |
| `supersosdk/src/management/errors.ts` | `5107bdbe8f067d3a974b95939e319338985729a1b5c1e3a81d874550e8315d47` |
| `supersosdk/src/management/index.ts` | `1201d8c03362be43496d1f598f48aeb43c9cc92cc71caf2f3de9bd018ecb1404` |
| `supersosdk/src/management/transport.ts` | `4a96c63c146817eec4514c473ca5f79e8a505323c461249a9417a924d28c8ec5` |
| `supersosdk/src/management/types.ts` | `b2e126995e5c705de8eba2e3cd2a35a7131bd4495f8844fb2b94b1c018b13c6f` |
| `superso_flutter_sdk/lib/src/management/client.dart` | `0a7fd1b8a9cea84731f8e1d7a8b7bb8c6a8f918eb95a6f70b20aaec2764898d6` |
| `superso_flutter_sdk/lib/src/management/errors.dart` | `9fe20c5e85e573054e7db6a1fccffecdcaec11481c9fa2e7bf6f65482f217238` |
| `superso_flutter_sdk/lib/src/management/models.dart` | `d1f0ce89ad6379d62d664a1bb28b18be7913f7b790b5bccf1d80bf2877a4a491` |
| `superso_flutter_sdk/lib/src/management/platform_io.dart` | `1ebc94b97b8948eb3c90af1c5ef87fbffac594769a9d8d4909f36e7352a56029` |
| `superso_flutter_sdk/lib/src/management/platform_stub.dart` | `b16d0f22bda436aef0393a1b1062974b67d85bb775771c6763d79768b69cab8a` |
| `superso_flutter_sdk/lib/src/management/transport.dart` | `0821dd8c8dc310e6f0895f030c32eb3633b52ee821cf6fee32a9b225273585b9` |
| `superso_flutter_sdk/lib/src/management/wire.dart` | `7f828e2d5df4b7e615d2097b4b36ede2efaab7e2821e9ed6ec7ab85b6a65b743` |

Core/contract snapshot (SHA-256; concurrent backend changes require renewed comparison):

| Path | SHA-256 |
|---|---|
| `backend/internal/management/model.go` | `39dfad34e93d130df12abf4fe2dfcb04085662ee5836d9b0a0f8982ff8c63b46` |
| `backend/internal/management/http.go` | `ea1458a66563c1eecba2479cef63bb5983537ee577c36d48454588afe44f6d1d` |
| `backend/internal/management/resources_http.go` | `5f5547deb75725f4f4ea76547fbb2308b0984a3ec24abd47825103c06b41b4a7` |
| `backend/internal/managementcore/read.go` | `74e2ce1555485351f77d1459a612c26f73f460f89e0a73e796679416054f80c1` |
| `backend/internal/managementcore/configuration.go` | `6e0d7104eb05f45d09645419ee64a3aa5a14c14db383cf55dc17c372846c8e32` |
| `backend/internal/managementcore/adapter.go` | `a235bb17885a384edb208de4c110f0b4344d2a2ceb5fd6b832997fca65b260bf` |
| `backend/internal/managementauth/store.go` | `a5f0acf38de8eed4aa6ba371a0f3fe2d26e02c9b016db52c5155f380b1cb577b` |
| `work/initiatives/PROGRAMMABLE-PLATFORM/api-contract.md` | `59d00fd27ad6c878b353864173d9b76885f9976be81bdbaeb3e0d54b5642c2a2` |

### Additive management response model parity — independent root review, 12 December 2026

Scoped PASS for the four-file model/test slice frozen in `.run/sdk-readiness/model-parity/source-manifest.json`. Root checked the actual Core IndexView/plan JSON tags against JS status/constraint_enforced/physical_verified/safe_error and recovery_operation_id declarations and equivalent Dart getters. Required vs optional fields reflect Core; unknown future status strings and absent optional metadata remain supported. No transport/default, credential, runtime entrypoint or publication/version change. This is release-candidate source, not functionality in published0.7.0.

Root independently ran complete canonical suites after the model delta: `npm test`235pass/0fail/0skip (472ms test phase; pretest TypeScript compilation passed); `/opt/homebrew/share/flutter/bin/flutter test --no-pub`299pass, no failures. Private outputs `.run/sdk-readiness/model-parity/root-js-full.log` and `root-flutter-full.log`. Author focused11JS/9Dart, strict type checks/build, scoped analyzer and formatting also passed. No additional finding. Entire PROG19/20 remain in-progress: actual stage/runtime/fresh-agent acceptance, full documented method parity including Core audit-filter completion, release content/versioning/skills/registry publication and provenance remain mandatory.

Separate root local clean RC JS/Dart consumer test against the newly composed Core passed5.147s using actual isolated HTTP/native indexes and simulated fixture owner confirmation. It ran before this additive model-only delta and does not prove new typed fields via registry artifacts. No published package changed; latest registry metadata remains0.7.0/skillsr3.

### Candidate entrypoint tooling — root findings and corrected review, 12 December 2026

Root source review raised two findings after reproducing the initial33 passing tests; the author's expanded35-test suite reproduced five failure cases: explicit disabled/malformed JS root exports (`null`, empty string/list/object with fallback-valid main/types) could be misclassified through fallback; a resolved .run symlink outside the repository boundary lacked an explicit parent-boundary check. Root returned CHANGES REQUIRED. Both corrections stay within existing parent manage_skills.py/tests, with no portable released skill files changed. Failure evidence preserved in author report and ignored classifier-review-before-all.log.

Corrected helper `691d2629d097a83b2517b726382398c86ec3405cdbcede95c63750432d4e5c44`, tests `cadc526f0ccc5c193cf5fea589b29a256262663a09d4a26fc9404bce2170fd24`, parent README `ae38216d50a7586bef13958b45cec74996fe285832226acca4261edea314de7b`. Explicit root map values now pass unchanged to strict validation; main/types fallback only applies when no exports map is present. Resolved .run must remain inside repository before input reads. Root source re-review PASS, independently35unit tests passed0.249seconds and verify-dist errors[]; logs root-unit-corrected.log/root-verify-dist.json in ignored entrypoint-qualification directory.

Classifier opt-in output is static declaration membership only. Package/inventory/producer fingerprints bind inspected inputs, not fresh generation or published/runtime truth. JS canonical deep-only rows lack member kind/runtime evidence; no callable method count or dual-SDK parity claimed. Author regenerated11JS/7Dart pinned canonical JSON outputs byte-identically, retained476protected source/archive/checksum bytes, and produced deterministic published/candidate classification pairs; root did not repeat unchanged extractor generation, but verified default archive checks and inspected the exact fixture/provenance limits. A future selected-version producer/policy/skill update and registry artifact qualification remain mandatory. No released0.7.0r3 content, version, package or archive publication changed. Entire PROG19/20 stay in-progress.

### Unreleased management README/examples — independent root review, 12 December 2026

Scoped PASS for four frozen files in `.run/sdk-readiness/examples/source-manifest.json`: both existing READMEs retain published runtime instructions and add an explicit source-only UNRELEASED section (not registry0.7.0); new JS examples/management.ts and Dart example/tool/management.dart import only official separate trusted-tooling entrypoints. No version/pin/archive/portable skill change. Root reviewed caller credential providers, no top-level network/acquisition or secret defaults, explicit separate preparation/owner approval/apply, stable caller idempotency on uncertain outcomes, bounded reads and cleanup-only recovery, canonical audit filters and restore-first/fresh-plan index boundary. No new helper is represented as a package API or published functionality.

Root verified source byte equality with the clean tested consumer copies, then independently executed7JS mocked wire scenarios (0fail/skip) and24Dart mocked checks. Logs `.run/sdk-readiness/examples/root-js-wire.log` SHA256 `0f170f97be9a0e444b33d24b0404b9920b1af9f45c13793b6099612d1170c8d0`, root-dart-wire.log `a0420fba659638c36f3ed5802ba27f3ad840007975106574d6504fcaf6fb7e00`. Author strict clean-package TypeScript compilation/Dart analysis and ordinary DartVM runtime-root import passed; import alone is not HTTP/mobile proof. Mocked examples are not fresh-agent, live application, shared-stage or registry artifact acceptance. New opt-in full-main external SDK application qualifier is separately registered and not verified by this review. Whole PROG19/20 remain in-progress.
