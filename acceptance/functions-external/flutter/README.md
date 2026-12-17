# Explicit Flutter application Functions candidate

Source and widget cases are authored only. No Flutter/Dart startup, analyzer,
compiler, pub, test, helper, SDK method, device/browser or API request ran for this
change. The canonical Material app supplies an **empty approved-target policy**.
It has no URL, key, token, account or function defaults. Source is not connection,
provider, infrastructure or release authorization.

`FunctionsApp` uses only the authoritative `superso_flutter_sdk` public API,
corresponding to the private b3c11 source artifact (version0.7.0, unpublished
Functions candidate). The installed0.5.1 integration skill is older; signatures
were checked against this worktree's actual public source instead. No skill
acquisition/extractor/package update ran. The retained `verifyFunctions` export
in main.dart remains byte-identical and uninvoked; the interactive UI does not
use its multi-step chain.

An owner-reviewed exact target tuple contains ID/label, Development or Staging,
versioned base URL, project UUID and logical environment. `production` as a
logical environment does not authorize a physical Production target. Approval
and actual stage isolation must be established separately; this widget cannot
prove them. Empty/invalid policies disable configuration. Policy replacement,
disconnect and widget disposal retire client state. Configuration constructs the
official SDK without a request; login is explicit. Application keys, passwords
and public SDK tokens stay in memory, displayed secret controllers clear and
retired SDK clients are disposed. Memory strings, keyboard/autofill/platform
state are not claimed cryptographically erased.

Sync and async invocation, status, result and confirmed server cancellation are
separate explicit actions. No polling or automatic follow-up runs. The SDK uses
`RetryPolicy.none`; every supported Functions `RequestOptions` also disables
retry. Local `CancelToken` stops the client wait; it is not a server-cancellation
or physical-stop receipt. Unknown invocation/cancellation outcomes preserve the
same body/reason/key for explicit retry. Starting another invocation requires an
acknowledgement. Editing an uncertain cancellation reason requires a new
confirmation and warns that prior cancellation may exist. UUIDv4 intent keys use
Dart's standard `Random.secure`, with no new runtime dependency.

Current SDK session/auth epoch, function/execution and action generation guard
both completion and pre-dispatch intent reuse. Execution tenant/function/logical
environment and known state are validated. Result execution ID must match;
an immutable per-current-execution terminal fact is retained from validated
execution receipts/status/cancellation and terminal results. Later status,
cancellation or results cannot regress or contradict it, even if the last
separate metadata response still says running. Known terminal facts disable
server cancellation without fabricating execution fields. Earlier nonterminal
status may progress to terminal; same-terminal metadata updates remain valid.
Starting another invocation hides the old handle/output immediately but retains
terminal knowledge until a validated different execution ID or full visit
cleanup. Same-ID contradictory receipts cannot reset that fact (the stronger
FF02 identity fence; earlier FF01 static evidence remains historical). JSON-only
edits and same normalized function UUID edits retire visible work but retain this
fact (FF03); only a changed function identity retires that function scope. Actual success/failure and explicit
null/false/zero are preserved. `cancel_requested` is not terminal canceled.
Transport errors use fixed text plus bounded SDK code/status, not raw error
message/details/headers. Actual result values appear as text. Input is finite
scalar-valid JSON <=256KiB, depth32 and safe integers using Dart JSON semantics;
this is not arbitrary-precision raw-wire qualification.

## Authored verification, not executed

`tests/flow_widget_test.dart` contains23 authored cases using the real official
SDK and its supported `SupersoHttpClient` injection with `http/testing.dart`
MockClient. It does not replace Functions/Auth services or issue live transport.
Unexpected routes fail a retained allowlist assertion. Coverage includes empty
policy/no startup requests, exact application-key/bearer bodies, null/failure,
explicit status/result/cancel,409/410 privacy/no retries, stable uncertain keys,
local stop, target/auth A–B–A, same-event edits and duplicate dispatch, malformed
input/foreign receipt, policy/unmount fencing, token clearing, known-terminal
consistency and labelled/obscured Material controls. These are planned mock
checks, not passed methods or accessibility/device evidence. Test-owned injected
MockClients are explicitly closed separately from SDK disposal.

## Distinct staging proposal — not implemented or executed

The accepted `../prepare.py` is deliberately unchanged. Its fixed consumer list
copies only Flutter lib/main.dart and generates a minimal pubspec; it does not
include this new imported lib/functions_app.dart or widget cases. Its old accepted
plans/runs remain historical and must not be presented as builds of this app.
Do not rerun that old path to obtain a current working fixture.

Propose a separately registered, statically reviewed pure-stdlib assembler in a
fresh `.run/functions/flutter-flow-helper-review-*`, with these exact inputs:

- The unchanged private b3c11 source archive, checked by exact bytes/hash and the
  accepted bounded `prepare.archive(data, 'flutter')` parser under its pinned
  source hash. No repack, format relaxation, subprocess, following references or
  extraction outside a fresh no-follow owned stage.
- Current main.dart, functions_app.dart, this README and optionally the exact
  flow_widget_test.dart, each pinned before/copy/after. No recursive consumer or
  SDK source search, credentials, env, historical output overwrite or platforms.
- Generated unpublished `flutter-app/pubspec.yaml` with Flutter SDK and relative
  `superso_flutter_sdk: path: ../flutter-package`. A test variant explicitly
  declares Flutter SDK `flutter_test` and `http: 1.7.0` as dev dependencies (the
  existing authoritative SDK lock version), with no resolver, install or pub-get.

Its plan must be no-write by default, apply only to a fresh direct-child owned
`.run/functions` stage, validate all paths/markers/resource limits, preserve the
exact SDK archive and member hashes, and fail without accepted output marker.
A new helper, manifest and synthetic tests need independent review; no change to
the accepted shared preparer or frozen React/artifact runs is proposed.

Actual isolated client-tool/dependency closure qualification, explicit staged
package-config/lock policy, offline widget/analyzer commands and platform
scaffolding/build remain separate root releases. Use actual unchanged HOME and
owned temporary/cache outputs only where separately authorized. No tool startup,
SDK imports, dependency copy, pub mutation, app staging or test execution is
approved by this document. A future exact allowlist must explicitly distinguish
normal SDK Dart library loading from any Media/provider/runtime tests. Flutter
client verification does not qualify server Dart Functions or tenant execution.
All real Development/Staging, API/provider/device/browser/paired SDK, runtime and
publication gates remain open. Held dashboard/native verification is excluded.
