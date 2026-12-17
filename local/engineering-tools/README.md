# Repository-local operational qualification helpers

These helpers support OPS-READINESS. They do not modify application behavior, SDKs, schemas or global tools. Default MailSlurp execution and all tests below are synthetic/offline. A passing mock is not provider, actual scoped identity, OS clipboard or shared-stage proof.

## Offline verification

From the repository root:

```sh
node --test local/engineering-tools/tests/*.test.mjs
node local/engineering-tools/mailslurp.mjs help
node local/engineering-tools/mailslurp.mjs doctor
```

Doctor reports booleans only. It does not authenticate an identity, retrieve credentials or make provider requests.

## MailSlurp run plans

Use one JSON plan per in-memory ownership session. The default transport is synthetic. Create/list/select/inbox/wait/OTP/cleanup are library operations within that session; they are not independent CLI processes sharing inbox ownership. An example safe offline plan:

```sh
node local/engineering-tools/mailslurp.mjs run <<'JSON'
[
  {"command":"create","label":"qualification"},
  {"command":"list"},
  {"command":"inbox"},
  {"command":"wait","policy":{"sender":"sender@example.invalid","subject":"Verification","timeoutMs":1000}},
  {"command":"otp","policy":{"sender":"sender@example.invalid","subject":"Verification","digits":6,"timeoutMs":1000}},
  {"command":"cleanup"}
]
JSON
```

Omitted inbox IDs use the currently selected run-owned inbox. `select` accepts only an ID already owned by the same harness instance. Omitted `since` starts at that inbox's creation time. For a real application test, the trusted runner should pass the actual post-trigger timestamp explicitly; the offline CLI does not trigger application delivery. Sender and subject are exact matches. Multiple candidate messages/codes, stale or foreign messages, expired inboxes, invalid returned expiry, and quota errors stop the operation. Library `otp(policy, consume)` passes the code to a trusted in-memory callback; the CLI validates/extracts and discards it, reporting `validated-extracted`, **not** application verification. Neither CLI prints the OTP, body, key or inbox address.

Plans allow up to 30 operations and five creation attempts; each failed or uncertain create spends its budget with no retry. Requests are bounded; waits also have overall deadlines and poll caps. The live transport pins the provider origin, rejects redirects and bounds fetch time. Known owned inboxes are cleaned in `finally`, including inboxes whose returned metadata is rejected. A late successful creation with a known UUID is cleaned when its response arrives. A timeout/abort can still leave an **unknown server outcome**: no client can guarantee the server cancelled creation. No blind retry or broad inbox search occurs. Requested TTL and separately authorized provider/owner follow-up are required for unknown outcomes; cleanup cannot be guaranteed after abrupt process termination, lost responses or provider failure. Returned expiry must be present and validated; requested TTL alone is not proof of actual expiry.

Live execution is not authorized by this README. It additionally requires a separately recorded owner authorization specifying target, inbox quota, duration, expected cost and cleanup; an explicitly injected approved scoped key; both live CLI flags; and the two matching environment approval/identity attestations checked by the helper. These local flags are **attestations, not provider-verified permission enforcement**. Do not use an owner session, unset scoped credentials to obtain broader access, print keys, or invoke the legacy launcher as fallback. The helper uses the already installed MailSlurp SDK, installs nothing, and contains no inbox-account or Infisical secret retrieval.

## Scoped identity policy

`identity-policy.mjs` is a nonsecret provisioning specification and argv builder, not an applied Infisical identity. Only approved, unexpired Development `/test-accounts` read references can pass the local policy. Production, Staging, paid providers, imports, expansion and writes remain denied. Owner-confirmed project/identity IDs, exact actual permission rules and independent provider denial evidence are required before any retrieval. No actual permission or credential change is performed by these helpers.

## Synthetic clipboard

`clipboard.mjs` accepts synthetic marker values only. `copySynthetic` requires explicit initiation, a permitted Development reference and successful bounded retrieval before writing. The result contains sanitized status and an explicit conditional-clear callback. Invoke it immediately after the authorized paste; it preserves later clipboard writes using generation ownership. Real-secret retrieval is intentionally unsupported. Process injection should be preferred for future approved real credentials.

Tests use a memory adapter or an injected mock executor; they do not read or write the host clipboard. The macOS adapter uses a fixed executable and no pasteboard-content reads. Synthetic OS qualification is already authorized; it requires an empty/disposable user clipboard and explicit initiation. Existing nonempty user clipboard was preserved. Actual browser sharing and real-secret use remain unverified; real-secret use requires separate authorization. Conditional clearing cannot erase clipboard history or another application's previous copies.

## Owner provisioning specification (not executed)

1. In the US Infisical organization **Personal Engineering Center**, confirm the exact **Superso Live** project ID and `dev` environment slug; substitute only nonsecret identifiers in the template. Do not reuse the separate Global Engineering Tools project used for inbox tooling.
2. Create a dedicated Development machine identity with a custom role granting only secret-value read on `dev` `/test-accounts` for `SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_PASSWORD`, `DEVELOPER_EMAIL`, `DEVELOPER_PASSWORD`. Grant no create/update/delete, recursive imports, personal overrides, other paths/projects/environments or provider resources. Use exact key restrictions where supported. If the provider cannot enforce this allowlist, use an isolated test project/runner rather than a broad role plus local filtering.
3. Bind only that custom role; remove any default/broader membership. Set token lifetime900seconds and maximum3600seconds, owner revocation contact and expiry. Bootstrap/client secrets stay with the owner/trusted runner; do not give an unrestricted agent an owner login. These are desired settings, not a claim that the installed plan supports or applies them.
4. Record identity ID, project ID, approval reference and expiry in a nonsecret manifest. Have an independent owner reviewer inspect effective permissions and safe denied-resource fixtures without retrieving Production secrets. An owner-attested manifest passes only local checks, not provider scope verification.
5. After separately recorded read authority, inject the short-lived identity token into an isolated reviewed process as `INFISICAL_TOKEN`, pin US endpoint/project/dev/path, disable imports and expansion, and record sanitized allow/deny status only. Do not unset scoped credentials or retry with an owner session on denial. Revoke after the bounded session. Actual permission provisioning and secret reads have not been performed by OPS.

Stage qualification: `python3 local/engineering-tools/qualify-stages.py` builds existing source with cached dependencies, starts disposable loopback PostgreSQL and two isolated API stage modes, tests synthetic owner/session boundaries, and stops/removes DB/log artifacts. Requires existing installed PostgreSQL and macOS sandbox tooling. It never uses real stage `.env` files. See the canonical OPS verification record for exact successful candidate hash and limits.

Programmable-platform opt-in: `python3 local/engineering-tools/qualify-stages.py --sdk-applications` adds clean local Node and trusted Dart CLI application/management consumers to the same synthetic full-API qualification (82 checks; default remains52). It uses locally packed/path source candidates and cached dependencies, not published SDK artifacts. Parent-owned fixture Developer/PKCE authorization and explicit known-plan confirmation remain separate from runtime public-key/user sessions; collection identities must match Core's project/path-derived IDs. Four ordered fixture plans cover initial setup, explicit deletion, deny-live restore and separately approved index/rule reopening. Runtime children never receive management grants or owner sessions. Workers are isolated; empty provider configurations and disabled delivery prevent live provider calls.

For backward compatibility, add `--published-runtime-070` to `--sdk-applications`. Use the original npm tarball for `supersosdk@0.7.0` and the pub.dev archive for `superso_flutter_sdk` version 0.7.0 from the established release cache (`.run/sdk-skills/meta070/js.tgz` and `fl.tgz`). The helper verifies both against the official release fingerprints recorded in `published_runtime.py` before installing them offline. A locally built RC labelled 0.7.0 is a different input. The published consumers perform seven authentication, data and policy checks per language in each disposable stage. Results appear under the stage SDK application evidence in `result.json`.

These checks do not prove shared Development/Staging, released skills/registry artifacts, browser/mobile, registration/OTP delivery, realtime, live payments, TTL deletion or fresh-agent acceptance. Results, failures and independent review belong in [the current programmable-platform checkpoint](../../work/initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md); a passing synthetic qualifier is not release authorization.

### Optional isolated Rules browser qualification

`python3 local/engineering-tools/qualify-stages.py --sdk-applications --browser-dashboard` adds the Rules-only browser flow to the same disposable local fixture. It requires the existing independently reviewed private browser controller, frontend producer, exact installed Chrome and private Playwright artifact; these ignored workspace prerequisites are not distributed by a fresh repository checkout. Missing or changed pins fail closed. A reviewed per-attempt controller authorization must also exist; it is disabled after execution, so this command alone does not authorize a retry. It never selects a real browser profile, actual project accounts or shared stage configuration.

The accepted run003 retained82 original Core/dual-SDK checks and separately passed13 real Rules UI checks plus four official JS runtime probes per synthetic stage. Per-stage private component records deliberately retain `overall_run_complete:false` and `full_restore_passed:false`; only the final successful report establishes the combined result and restores. Browser cleanup and process ownership are verified separately. Chrome native sandbox and route/Node guards do not establish whole-system outbound or background-DNS isolation.

The separate `--browser-dashboard-scope2` itinerary adds Rules, indexes and policy workflows to `--sdk-applications`. Keep the reviewed producer, controller pins, process guards and one-run authorization. The recorded run-npep_nab used `--published-runtime-070` as well. It passed 82 base checks and 48 Chrome checks with 28 published SDK observations across two disposable profiles. The enforcement retry is covered by isolated React tests outside this itinerary. See [PROG-21](../../work/tasks/PROG-21.md) for receipts, retained failures and authorization closure. Shared environments still require their own acceptance.

If Dart offline resolution rejects expired advisory metadata, prepare a separate empty workspace cache through normal public package resolution in an isolated credential-free environment. Verify the same consumer with `flutter pub get --offline` under deny-network. Bind that verified `PUB_CACHE` to the qualifier. Keep advisory checks and the network sandbox enabled. The launcher must retain its original guard checks. See [PROG-20](../../work/tasks/PROG-20.md) for the working cache and prepublication procedure.

## Read-only documentation validation

```sh
python3 local/engineering-tools/check-docs.py
python3 -B -m unittest discover -s local/engineering-tools/tests -p 'test_check_docs.py' -v
```

The dependency-free checker reports scoped Markdown inventory, protected presence, root exceptions, local links/anchors, index reachability, archive links, task/initiative consistency and explicit `Canonical subject:` duplicate markers. Semantic canonical ownership still requires disposition review; a zero marker count does not prove absence of conflicting prose. It skips generated directories, external URLs, non-Markdown contents and unsafe symlinks; it does not read secrets, contact services, mutate documents or enforce remote CI. Historical ENG status mismatches are warnings; current FIN/OPS/AUTO mismatches are errors. `--root` is for synthetic fixtures or this authoritative repository only. Tests create and clean only their disposable repository-local `.run/ops-readiness/docs-fixtures` directories.

Actual synthetic macOS private pasteboard qualification (no general/user clipboard access):

```sh
python3 -B local/engineering-tools/qualify-private-pasteboard.py
```

Six AppKit checks cover synthetic private write/roundtrip/conditional clear and later-write/same-value recopy ownership. This does not qualify the general-clipboard adapter, browser field paste, credential injection or clipboard history/sync control. See canonical OPS runtime evidence.

The separate `--sdk-applications --fresh-applications` mode runs the independently authored notes applications from `fixtures/fresh-application`. The parent checks each known plan against the synthetic project, approves only its exact three commands, then starts the trusted apply child and the separately credentialed runtime child. Both disposable stages and restores must pass. This mode uses different application fixtures from the 82-check compatibility run.

### Offline Flutter mobile fixture

Run `python3 -B local/engineering-tools/fixtures/mobile-notes/qualify.py` from the Git root on the prepared macOS host. The helper requires the existing Flutter/Xcode simulator toolchain, the resolved Flutter SDK test dependency cache and the frozen Dart package at `.run/enforcement-sdk-candidate/dart`. It verifies the package fingerprint, copies it into a new private run directory and resolves references to already cached dependencies offline. It analyzes the app, runs two Flutter widget tests and builds a generic debug iOS Simulator bundle. Each run retains the package and application source, build logs, binary and a result file containing source, lockfile and bundle hashes.

For a separately designated disposable iOS simulator, the application entrypoint is `app/lib/main.dart` and the built bundle is `app/build/ios/iphonesimulator/Runner.app` in the retained directory. The app uses the official Flutter runtime SDK. For actual runtime acceptance, the mobile runner must first bind the target and provision the owner-scoped notes collection on its assigned disposable Core. The obscured field with key `fixture-input` accepts one JSON object with `baseUrl`, the public `apiKey`, a collection `path` and two synthetic login objects `ownerLogin` and `otherLogin` containing only `email` and `password`. Supply the input in memory with the target's approved runner and keep credential values out of CLI arguments, device logs, screenshots and clipboards. The app accepts only an explicit nonprivileged IPv4 loopback HTTP port and the API path `/v1`. Activate `verify` and read `result` for the fixed Passed or Failed outcome. The generic build and widget tests provide offline evidence. The simulator execution and actual SDK access checks require their own result.

Each application qualification retains its own private Dart library and pubspec. Both disposable profiles must report the same Dart fingerprint and npm archive digest. The newer d6fc47d2 candidate uses the separately pinned local runner `.run/programmable-platform/continuation-009/mobile-notes/qualify.py`. Keep the earlier helper for its original package. Both build receipts are in the [mobile acceptance card](../../work/tasks/PROG-20.md). The [Direct Purchase acceptance card](../../work/tasks/PROG-17.md) identifies the separate controlled-provider fixture and its limits.

### Runtime and management route parity

Run `python3 -B local/engineering-tools/parity/parity_gate.py --self-test`, then `python3 -B local/engineering-tools/parity/parity_gate.py --no-write` from the Git root with the installed TypeScript compiler, Dart toolchain and existing offline public dependency cache. For retained evidence pass a private workspace `--out-dir` and `--name` instead of `--no-write` to preserve historical audit receipts.

Management checks trace Core startup registration and both trusted SDK transports. The 49-operation snapshot was cross-checked with Fiber registration. Workspace changes to management routes must account for method and path parity and the reviewed snapshot. Dashboard-only routes, automatic HEAD handling and SDK convenience methods are outside the operation count. Runtime exceptions cannot explain management differences. This source check complements independent authorization, runtime and package tests.
