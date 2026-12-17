# Retention planner source review — initial candidate

CHANGES REQUIRED: RP01 (medium, read-only contract correctness). Exact78ff/91cc
source matches80c9 freeze. Reviewer did not author implementation. No tests,
compiler, database, module, OS/provider or held checks ran. Eight top methods and
20 subcases remain authored NOTRUN; no endpoint/consumer or physical change exists.

RP01: retentionSuccessfulWindow INNER JOINs builds using matching project/env/
function/runtime ancestry before applying success filtering/order/LIMIT. A newest
version whose referenced build has malformed ancestry disappears from this result
instead of producing ErrUnavailable. On a continuation page below that version,
the page-level LEFT JOIN/ancestry check cannot observe it. The helper can therefore
compute a reduced/older protected-success window and stamp while malformed higher
history is hidden. This contradicts the approved invalid-ancestry failclosed
contract. It is a source-visible SQL mismatch, not an executed SQL reproduction or
a demonstrated deletion/authorization bypass: all output still remains protected
or unknown and no erasure occurs.

Correct the bounded global-window ancestry guard so malformed candidate history
cannot be filtered away before validation, then add an explicit continuation-page
fixture with higher malformed version/build ancestry outside the returned page.
Do not turn missing ancestry into eligible/unreferenced or infer a full graph.
Root/author must agree a bounded solution and provide a new source freeze; reviewer
will not edit implementation. Preserve this original candidate and unrun evidence.

The policy-sentinel question is resolved, NOT a finding. Root-authorized targeted
current retention.go storedRetention/decodeRetention inspection confirms NULL/nil
raw fails JSON decoding or fields==nil. Only actual{} gets30/5. Therefore the SQL
CASE that prevents transferring >512-byte policy cannot silently default it.
No existing source was edited or held source recovered.

Other observed design requirements are present: current native owner/project/env/
delete guard, scoped pending retention operation discovered then locked in declared
project→function→operation order; latest policy; SQL clock; bounded keyset page and
128KiB return; fresh stamp comparison rather than stamp authority; globally computed
configured success window; runtime-revoked history not filtered; deterministic
positive reasons and fixed unknown checks; no age calculation/private payload,
mutation, oracle call or consumer status claim. Functional SQL/schema behavior,
lock integration and fixtures remain unverified. The30-day versus7..90 destructive
policy decision, full references/epoch/physical settlement and erasure consumer
remain outside this source slice.

One collaboration wait_agent(10000) request returned aborted before dispatch,
UNKNOWN/no result. It was not a source/test/collection action and was not retried
or recovered. All pre-existing named held module/patch/CLI/oracle/custody/proof/
assembly boundaries remain untouched.

## Coordination-boundary clarification

Root clarified that all collaboration wait/list/inventory probes were already
held in the recovery checkpoint. The wait_agent(10000) no-result event was thus
an unintended coordination retry, not a new permitted coordination check. No
product verification, result or approval was obtained. Do not call wait/list/
inventory again or retrieve/reconstruct anything; use messages to known agents
only. Exact event/prior report bytes remain preserved.
