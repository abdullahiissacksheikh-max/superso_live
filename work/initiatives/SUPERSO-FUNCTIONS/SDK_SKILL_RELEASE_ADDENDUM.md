# Functions SDK and skill release addendum

A07 documentation candidate; 2026-12-12; build_recovery. Root's independent review
is requested for this document only. No SDK/skill/version/global installation,
archive, generation, build/test, registry/network or publication action occurred.

Both repository SKILL.md files, both MANDATORY_INTEGRATION_POLICY.md files and
skills/README.md were read completely. Their mandatory official-SDK, no invented
API, no raw HTTP workaround/alternate BaaS, and credential-separation rules apply.
The owner already authorized the Functions Core/official-SDK extension: this is
the approved extension path, not a new workaround needing repetitive approval.
That authorization does not publish a package or qualify a deployment.

## Exact current version and documentation boundary

| Source | Current local fact / limit |
| --- | --- |
| supersosdk/package.json | Version0.5.2, containing the unpublished Functions candidate in source. Do not describe it as the exact published0.7.0 distribution targeted by the skill. |
| superso_flutter_sdk/pubspec.yaml | Version0.7.0 with unpublished candidate changes. A matching version string does not prove its bytes equal the published artifact. |
| skills/superso-sdk and skills/superso-flutter-sdk | VERSION.json and SKILL.md target published SDK0.7.0, skillRevision3. Targeted public-methods/public-api inventory inspection contains none of FunctionsModule/functions.invoke/invokeAsync. Current skill catalogs therefore do not authorize advertising these candidate calls as published functionality. No registry artifact was fetched/read here. |
| Installed alias r1 | Root reports stale0.5.1. This addendum uses repository canonical sources, not that installed alias. No global skill was read to recover policy, changed, reinstalled or updated. |
| skills/README.md living-policy link | docs/engineering/sdk-skills.md is missing in THIS worktree. Record and assign that exact canonical documentation gap; do not search another worktree, backup or unrelated path for a replacement. The missing file is not silently treated as read or authoritative. |

Public guidance must keep Functions explicitly “unreleased local candidate” until
the backend, exact SDK artifacts and matching skill release are coordinated and
verified. Do not change a version label, silently downgrade the skill, suppress a
source fingerprint mismatch, or repack an old released name to make them agree.

## Five methods, four application endpoints

Paths below are canonical contract paths, not new routes. The shared client uses
an approved versioned base; module-relative paths begin /functions, so do not
append a second /v1. Root entrypoints instantiate functions on the existing
Superso shared client and export the candidate Functions types.

| Candidate method | Canonical application endpoint | Exact candidate behavior |
| --- | --- | --- |
| invoke | A01 POST /v1/functions/{functionId}/invoke | Body {input,mode:'sync'}; required UUID idempotency key. Returns accepted OR completed outcome: bounded synchronous waiting is not guaranteed terminal completion. |
| invokeAsync | Same A01 | Body {input,mode:'async'}; required UUID idempotency key; requires accepted outcome. It is a fifth method, not a fifth route. |
| getExecution | A02 GET /v1/functions/executions/{executionId} | Current authorized execution metadata through shared client. |
| getResult | A03 GET /v1/functions/executions/{executionId}/result | Terminal success output (including explicit null) OR terminal failure data. Pending/expired are shared HTTP errors, not empty success. |
| cancelExecution | A04 POST /v1/functions/executions/{executionId}/cancel | Body {reason}; required UUID idempotency key; reason at most200 Unicode code points. Explicit server-side cancel request, separate from canceling the client wait. |

JavaScript/TypeScript signatures come from src/functions/functions.ts/types.ts:
invoke<T>(functionId,input,FunctionCallOptions), invokeAsync(functionId,input,
FunctionCallOptions), getExecution(executionId,RequestOptions?),
getResult<T>(executionId,RequestOptions?), and
cancelExecution(executionId,reason,FunctionCallOptions). FunctionCallOptions extends
the existing RequestOptions with required idempotencyKey. Results are ApiResponse
envelopes. A generic T expresses an expectation; it does not validate output JSON.

Flutter signatures come from lib/src/functions/functions_module.dart and
lib/src/functions/functions_types.dart. invoke<T> and getResult<T>
require an explicit decoder; invokeAsync returns AcceptedInvocation<Object?>.
idempotencyKey/reason/options are named arguments where defined. The decoder is
not called for a failure result; a missing success output is invalid while an
explicit null is a real output. Neither SDK adds owner management, secrets,
logs, private worker, trigger administration or privileged broker APIs.

Input remains finite JSON, encoded input at most256KiB and depth32; UUID/path and
mutation-key validation remain explicit. Preserve language-specific numeric/type
checks and test parity rather than guessing conversions or widening contracts.
Do not change the ordinary frame/envelope contract because a public client
requests a different timeout or type.

## Error, retry, cancellation and credential semantics

- A completed failed/timed_out/canceled/dead_letter execution is safe terminal
  result data, not automatically an HTTP exception. Shared SupersoError retains
  status/backendCode for HTTP failures: RESULT_NOT_READY at409 and
  RESULT_EXPIRED at410. Keep successful output and error mutually exclusive.
  Transport/abort failures may have no HTTP status; do not invent one.
- Reuse the original UUID idempotency key AND original input after an uncertain
  invocation transport outcome. The module does not invent replacement keys or
  automatically repeat admission. A new key is a new operation, not recovery.
  Cancellation has its own stable mutation key; an uncertain cancel retry also
  reuses that key/reason. Poll with bounded application backoff and server policy.
- npm's actual shared HttpClient composes caller AbortSignal with its configured
  timeout controller, covers response-body reading, and removes listener/timer
  afterward. Do not invent a Functions-only timeout option or claim abort means
  the server stopped an already admitted execution.
- Flutter preserves RequestOptions.timeout and cancelToken. Mutations set
  disableRetry:true even when a configured policy normally retries POST. Its
  portable cancellation races/discards the result; the underlying HTTP request
  may continue. Use explicit cancelExecution for server cancellation; disposal,
  local timeout and canceled waits are not physical stop proof.
- Both modules use the same configured API key/access-token store and transport
  as existing modules. Invocation/cancellation require exact functions:invoke
  plus legacy write permission; status/result require functions:read-execution
  plus legacy read. Existing keys gain no authority automatically. Current
  tenant, subject, function policy and admitted server authority still apply.
  Never send a subject/project override as invented input or embed owner,
  trusted/server, users:admin, payments:server or worker credentials in clients.

Do not offer fetch/axios/dio/package:http examples to bypass a missing published
Functions module. The approved gap resolution is the coordinated official SDK
extension. Future examples use one official Superso client and only methods
verified in the target published artifact, with placeholders and no real keys,
JWTs, provider/participant tokens, input contents or credential-bearing URLs.

## Five guest languages are not five client SDKs

Canonical25 defines JavaScript and TypeScript on the Node family, plus Go, Python
and server Dart build/adapter contracts. This is five guest languages across
four runtime families. Flutter/Dart SDK is an application client for invoking
these functions, not a Flutter guest runtime. Server Dart's native AOT handler
and fixed runner reject Flutter dependencies; do not inject the client SDK or
client credentials into the guest to replace the private broker protocol.
SDK compilation, typed decoding or mock JSON success does not qualify any
runtime image, compiler, guest sandbox, platform or host.

## Existing evidence, with dates and scopes

| Saved metadata | What it supports / what it does not |
| --- | --- |
| SDK_NPM_RECOVERY_REGRESSION.json, 2026-12-12 | Candidate0.5.2 local compiler exit0; initial194=192pass+2 path skips, then the exact two passed in an owned equivalent layout without package/test source changes.194 distinct cases passed; initial precompile attribution limits remain. This is not a published package or shared-stage claim. |
| SDK_FLUTTER_RECOVERY_REGRESSION.json, 2026-12-12 | Corrected299 local cases, zero failures/errors; analyzer82INFO, zeroERROR/WARNING; scoped independent review with recorded limits. Not platform compilation, release or shared-stage acceptance. |
| DUAL_SDK_NATIVE_PIPELINE_REVIEW.json | Eight native API/SQL/cipher scenarios per SDK, DP01 corrected scoped review, frozen candidate source/package locks. Physical worker SIMULATED; published=false and shared_stage_verified=false. No tenant handler or actual guest qualification follows. |
| SDK_UI_REGRESSION_CURRENT.json, 2026-12-11 | Older aggregate includes310 Flutter cases. Preserve its date/scope; do not replace the corrected299 record with the larger older count or merge different candidates into a new test denominator. Its release/runtime flags are false. |
| skills/README.md | Published0.7.0r3 structural inventories/examples and historical archive provenance. Those denominators are not Functions runtime test coverage. No fresh manager, archive, example or semantic verification was run for this addendum. |

Only referenced saved metadata was inspected; no raw test log, SDK distribution
archive, hidden/withheld collection or alternative recovery path was opened.

## Future coordinated implementation and release checklist

These are future authorized steps, not commands performed by this task.

1. Reconcile Core contract and availability, both candidate SDK trees/versions,
   parallel integration dependencies and exact frozen source/evidence first.
   Keep incomplete browser/platform/worker/shared-stage gates explicit. Record
   the owner's eventual SDK version/release decision without guessing a number.
2. Resolve the missing docs/engineering/sdk-skills.md living-policy entry from
   current approved decisions in this worktree, with independent review. Do not
   recover it from an unrelated workspace or treat the broken link as complete.
3. Coordinate both SDK package source, root exports, types/decoders, shared
   transport compatibility, README/CHANGELOG and official examples. Keep exactly
   five application methods/four routes and the token/idempotency/error/cancel
   behavior above. Existing module compatibility and privileges must remain
   intact. Do not generate a separate client, privileged public route or BaaS.
4. Independently verify the same candidate's package/import/declaration surface,
   shared transport/mocks, authorized native API scenarios and applicable actual
   platforms/stages. Preserve failures/skips and source/artifact pre/post hashes;
   mocks/local fixtures and real qualification are different evidence categories.
   Never rerun a restricted verification as part of a broad release script.
5. After backend availability and explicit owner publication authority, release
   each official SDK independently and verify its exact resulting registry
   artifact/provenance. Then update skills to THOSE actual published artifacts.
   Neither local version labels nor a source-only Functions branch authorizes a
   public example claiming availability before this step.
6. Regenerate affected canonical machine inventories and references/examples
   from the exact artifacts: package/exports/subpaths, methods/callables/types,
   transport and HTTP paths, configuration, version delta, coverage manifests
   and derived catalogs. Flutter uses public-api.json rather than JS's
   public-methods.json. Do not manually add five to heterogeneous callable
   denominators; constructors/accessors/exports and four unique endpoints have
   separate accounting. Scope unsupported languages/platforms explicitly.
7. Use existing skills/scripts/manage_skills.py workflow on a separately approved
   fresh owned scratch input: pinned official-registry fetch only if needed and
   authorized, validate, manager unit checks, affected strict SDK/example/mock
   verification, deterministic pack, then verify-dist. Existing --package-dir
   selects fresh inputs; never overwrite a nonempty accepted extraction. No new
   installation or download is authorized by mentioning the workflow here.
8. Preserve the manager's source/version/package fingerprints and denominator
   drift checks. Its validate compares canonical SDK version/fingerprint with
   release-manifest and pinned public input archives; the present npm0.5.2 versus
   skill0.7.0 mismatch is an expected coordination gap, not a reason to disable
   checks. validate is structural provenance, not API/runtime acceptance.
9. Skill-only corrections increment skill revision rather than SDK version;
   SDK feature releases require the separately chosen real SDK version first.
   Update VERSION/release-manifest consistently. pack uses one self-contained
   skill root and refuses a different archive at an already released name;
   releaseHistory and SHA256SUMS remain append-only. verify-dist checks archive
   hash/content/paths and disposable extraction, not live providers or runtime.
   Preserve0.7.0r3 and older distributions; do not regenerate them in place.
10. Review source/inventory/reference/example/ZIP/provenance changes together,
    record exact checks/limits and owner release authority. Publish only under
    separate authorization; global agent-client installs/profile updates remain
    a separate explicit action. Required skill synchronization unfinished means
    the corresponding coordinated release is not complete.

No checklist item grants itself permission to run. This addendum advances only
the documentation/coordination scope; implementation, verification, release and
deployment remain separate, independently reviewed gates.
