# Native enable adapter static review

SCOPED STATIC PASS, no confirmed finding. Reviewer result_delivery did not author
these two files. This is source/contract review only: zero tests, compile, vet,
SQL, SDK or runtime execution. The5 top methods/21 named subcases are authored
NOTRUN; their fixture dependencies and SQL behavior remain unverified.

The exact3149 production and341c test hashes match author freeze9a0c. Only these
new files, the author contract/freeze, EnableValidator declaration in update.go
lines16–23, and persistence public declarations lines24–35 were inspected. No held
root patch/helper-tail/proof/custody/nativeassembly/source or result was read.

The constructor denies a missing qualification callback. Nil receiver/context/TX,
invalid identity or canceled context deny. Native scope uses current owner/project,
environment/delete validation through existing lockedProject plus function active
pointer, tenant/function/deployment/version/config/build/object/runtime ancestry.
The adapter locks/rechecks native states, generation/epoch and an explicit metadata
fingerprint around exactly one mandatory qualified callback on the original passed
TX. Callback errors, context loss, missing/changed rows or digest drift deny with
false/ErrUnavailable. It neither begins/commits another TX nor writes generation,
epoch/cancellation/audit/replay, activates deployments or starts workers. Its returned
bool belongs to outer Update's separately reviewed transition, not to this adapter.

The runtime-identity question is resolved by root's already accepted M04 contract:
function.runtime_id is a mutable qualified same-family FUTURE default. An existing
active version/build/deployment keeps its immutable pinned runtime. Therefore
function-default equality with version.runtime_id would wrongly reject legitimate
active deployments and is not required. Current SQL correctly joins runtime to
version and build.runtime_id to version.runtime_id; including the function default
in the fingerprint still detects a callback mutation. No new source lookup or
ancestry correction was requested.

The tests author both decision values, originalTX visibility/rollback, no direct
authority mutation, outer idempotent replay/epoch effect, foreign and unqualified
native states, and late mutation/error/context rollback. Static reading does not
establish that schema fixtures run, clocks behave, locks avoid every integration
inversion or outer Update applies the decision correctly in execution. In particular,
legacy synthetic readiness and fake callbacks are accurately labelled dispatch-only.

The finite metadata digest intentionally excludes config values, secrets, manifest,
signed/private proofs and worker data. It is not full qualification: the mandatory
active-compatible verifier must validate actual cryptographic/custody/config/grant/
policy/current readiness through the supplied transaction and SQL clock with its own
before/after external-IO guards. Merely supplying a function value cannot qualify it.
No concrete verifier or production wiring is installed by this slice. Direct helper
use is not proof of arbitrary sql.Tx origin. No full M04, host, tenant/runtime, shared
stage or deployment acceptance follows. Later tests require the separately approved
owned disposable target and exact execution release; this review runs none.
