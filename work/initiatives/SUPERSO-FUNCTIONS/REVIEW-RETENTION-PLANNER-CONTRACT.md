# Read-only retention planner contract review

SCOPED CONTRACT PASS, no finding. Independent reviewer result_delivery read only
the exact author proposal Markdown/JSON, not the concurrently authored Go files,
held reference/oracle/custody/proof code or live schemas. Canonical/schema facts
in this review rely on the proposal and root's explicit accepted basis; no SQL,
source expansion, tests, compiler/module/provider/tool check was run.

The contract requires current owner/project/environment, archive/delete and live
function authority on every page. Function identity comes from a scoped pending
retention_cleanup operation, never the caller's free-form function/environment
filter. It reads latest effective stored policy, including untouched{} defaults,
not a superseded policy from the queued request. SELECT row locks use the declared
project→function→operation order with bounded context/lock timeout; no claim,
mutation, audit, quota, progress or physical-byte authority is created.

Explicit1..100 page limits, at most20 protected IDs, maximum101 queried page rows,
512-byte policy input and128KiB serialized output bound the proposed data surface.
Keyset continuation is by strict descending immutable version number, not age or
arithmetic subtraction. The globally recomputed configured success window is
independent of the page boundary and does not drop retained history merely because
a runtime is revoked. Native success metadata is not artifact/host qualification.
Invalid observed ancestry/policy/timestamp data must fail closed.

A positive current success-window/active/preparing-ready/nonterminal-execution
reason yields protected; otherwise the result is unknown. Every row still names
partial graph, unverified epoch and unchecked physical settlement. No unreferenced,
unreachable, eligibility/can-delete or complete graph claim is exposed. Historical
rollback, source/build/dedup/outbox/broker/logs/leases/unsettled holds remain explicit
unknown dependencies; no substitute oracle or absence proof is invented.

The continuation stamp is only a current scope/generation/epoch/policy/head/window
consistency check, never authorization. Authority is fresh each call and direct
reference observations are fresh per page, not a complete graph frozen by the
stamp. Future destructive consumers need independent fresh complete guards.

Stored unreferenced_at is treated as unverified optional metadata, not verified
continuous unreachability. No created_at substitution, age comparison or erasure
threshold is selected. Existing approved08/current001 field presence is explicitly
acknowledged; no new table/age field is proposed. The chapter06 artifact30-day
minimum versus M317..90 interpretation remains a required later consumer decision.
The configured protected window does not make other versions eligible.

The proposal's pre-authoring lifecycle language is its historical design snapshot;
root's separate two-new-file source release does not make this review implementation
acceptance. Source freeze/static review and later exact owned-fixture execution
remain separate. Full M31 consumer claims/progress/retry/reference maintenance,
actual erasure/authenticated settlement/operational restore/stage/release gates
remain open. This review authorizes no execution or promotion.
