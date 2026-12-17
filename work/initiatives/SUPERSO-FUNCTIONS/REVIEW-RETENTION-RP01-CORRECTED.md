# Corrected retention RP01 independent review

SCOPED STATIC PASS. RP01 is resolved in the reviewed source; no new finding.
Reviewer result_delivery did not author the planner. Exact production f37c21ee,
test2162b0e9 and freeze2331d656 match the released candidate. No compilation,
formatter, test, module query, SQL/database, OS/provider or held check ran.

The sole production delta adds a scoped boolean EXISTS before successful-window
selection. Its LEFT JOIN predicates require matching build project/environment/
function/runtime and artifact object project/environment/kind. It has neither
keyset nor build-success filtering, so malformed higher rows cannot disappear
before the continuation page or successful-window filters. Missing ancestry or
query failure returns ErrUnavailable before any window/stamp is accepted. Every
planner call reaches this guard under the existing transaction and context limit.
One returned boolean bounds transferred data; it does not promise constant scan
cost for arbitrary history. The existing deadline still applies.

The new later-page regression first obtains a valid stamp/page, then corrupts the
excluded newest version's build runtime or artifact kind. Each subcase requires
ErrUnavailable rather than a misleading stale-cursor conflict and retains the
before/after no-business-mutation assertion. These are meaningful authored tests,
not executed reproductions: schema guards may affect setup, and actual SQL and
fixture behavior still require the separately permitted verification gate.
All eight original test methods/20 subcases are byte-exact as the current test
file prefix; one appended method adds two cases (nine methods/22 subcases total).
The original candidate/finding remains retained under RP01-before and the initial
review report. The safe512-byte policy query is unchanged; the previously examined
shared decoder still rejects NULL rather than defaulting it.

The correction does not expand authority: current owner/scoped pending operation,
latest policy, existing project→function→operation locks, SQL-clock metadata,
1..100 keyset page/20-ID window/128KiB result cap and stamp-consistency semantics
remain unchanged from the prior source review. Outputs remain protected or unknown,
with partial graph, unverified epoch and unchecked physical settlement explicitly
reported. No age eligibility, mutation, private payload, full reference/absence
proof, custody API, erasure, consumer progress or new table is introduced.

This PASS covers the narrowly corrected source contract only. Current writer/lock
integration, SQL behavior, fixtures and all functional/race/compiler/vet checks
remain unverified. Full M31 consumer/erasure/reference maintenance, the30-day versus
7..90 future policy decision, operational/stage/release gates and every named hold
remain open. No held module, oracle/custody/proof/assembly, patch/CLI output or
collaboration wait/list/inventory was accessed or recovered by this recheck.
