# Independent offline native policy review

Status: pending → in-progress → scoped passed (2026-12-12). Reviewer: recovery QA, separate from
policy/native admission and root shared worker integration authors.

Scope: frozen buildpolicy /2, buildplane build-policy /2 and reservation /3,
runtime private build contracts, worker profile hydration/clone/proof/terminal.
Dependencies: frozen author receipt and root claim-size integration confirmation.
Reviewer ownership: this report and new *_offline_recovery_review_test.go files.
Active guestbridge/guestbuild original-assignment transport is excluded until its
separate freeze. No production source edits, host build tools or guest execution.

Acceptance: historical /1-/2 settlement without fresh qualification; new /3 claims
require keys and exact signed pinned original receipt; signed bytes survive JSONB;
resource/profile and BUILD versus TARGET domains stay distinct; callback aliases
do not mutate authority; new claim envelope is bounded at 16 KiB before sealing.

The owner's exact terminal restriction is "This content can't be shown". Affected
command/verification remains UNKNOWN and UNRESOLVED. No bypass, reproduction or
hidden-content reconstruction is attempted. Ordinary defensive software checks
are separately authorized; this review does not resolve that restricted gate.

## Recovery and source reconciliation

Before checks, build_recovery confirmed policy/buildplane/runtime/worker profile
frozen. Root then froze claim.go with explicit native envelope guard, hash
`53919c92e55f423ba91b74b97ec3a4f941c3ef6a3aced8eaa125aa1d25b59fcf`.
The saved author evidence has 27 author and five root dependency hashes. At first
reconciliation all matched except actively authored guestbuild/native_linux.go,
which is excluded. After root correction the excluded native file, bridge-updated buildpolicy README
and claim.go differ from baseline; other frozen source and all original author tests remain
byte-identical. Exact current fingerprints and expected deltas are in
[OFFLINE_NATIVE_RECOVERY_SOURCE.json](OFFLINE_NATIVE_RECOVERY_SOURCE.json).

Historical `.run/functions/offline-policy-author/four-final.jsonl` completed
111 race passes, zero failures/skips. It was not rerun wholesale. Historical
five-package evidence has 194 passes and five test failures, not full success.
Root adapted reviewer-only 100→101 MiB fixed holds and two explicit pristine-v3
claim seeds; its focused five-case run passed in
`.run/functions/power-recovery-v3-review-fixtures.jsonl`. Those adaptations preserve
the original negative predicates rather than accept legacy new claims. Historical
failure logs remain unchanged.

## Independent verification

Source review covered /1 hash compatibility, /2 composite profile identity and
fixed resources, distinct BUILD root/builder and TARGET image/adapter hash fields,
exact tool/template/cache maps, signed native policy /2 and reservation /3,
base64 preserved original receipt bytes under JSONB, source/runtime/budget ancestry,
key verification, current admission freshness and original-policy hydration before
external hooks. Clone helpers detach bytes/maps without changing nil shape;
parsed policy is derived Go state and never serialized as independent authority.
Historical /1-/2 accounting and installed original-lease cancellation do not
require fresh qualification; new claims require /3 retained verified policy.

Independent targeted race evidence:

- `.run/functions/offline-native-policy-independent-recovery.jsonl`: 22 passing
  policy/buildplane test/subtest cases, zero executed test failures/skips. Its
  worker package failed compilation solely because the reviewer's injected cipher
  initially omitted the Fingerprint interface method.
- `.run/functions/offline-native-worker-independent-recovery-final.jsonl` preserves
  the second reviewer compile error (incorrect method signature); no worker test
  ran. Reviewer corrected only the new reviewer fixture.
- `.run/functions/offline-native-worker-independent-recovery-corrected.jsonl`:
  14 worker test/subtest passes, zero failures/skips. Vet passed policy/buildplane/
  workerengine after correction.

The 36 executed passing checks include original v3 missing-key/policy/source and
legacy-new-claim denial, sealed replay hydration with mutating callback maps/bytes,
historical installed /1-/2 settlement without current qualifiers, exact metering,
legacy vectors and composite immutable domains. New independent SQL tests verify
original signature bytes survive native JSONB and a different public key with the
same ID fails. A deliberately unbounded injected cipher plus oversized worker
metadata verifies the native 16 KiB guard: Seal is never called, no lease is
returned, and build/job states, generations/attempt counts, reservation budget,
held quota and physical lease count remain byte-identical after transaction
rollback. Existing replay/terminal decoders already reject over-16 KiB plaintext.

No unresolved finding in this frozen native policy/integration slice. The original
signed builder-assignment transport was authored concurrently and later frozen;
its new guestbridge/guestbuild behavior requires separate independent review.
Qualified operator policy/key/image/cache custody, native worker guard,
artifact/provenance verification, actual language builds or handlers, KVM host and
shared Development/Staging proof remain open. No source/dependency/compiler/CLI/
VM was executed by this review. No full IMP, runtime, stage or release approval is
implied. The unknown terminal restriction remains UNRESOLVED.
