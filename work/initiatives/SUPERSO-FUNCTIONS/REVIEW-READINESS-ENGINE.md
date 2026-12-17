# Independent native readiness engine review

Reviewer artifact_runtime; author database specialist. Status: PASSED for the
new local readiness-consumer software after RE01/RE02 corrections. Updated
2026-12-11T21:04:11.006555+00:00. Candidate feature/superso-functions at base
ceae0d359e3d7c0721fc16dd54b6307204ed96dd plus exact working-tree hashes below.

Scope ONLY new workerengine/readiness.go and readiness consumption/hook snapshot
deltas in contracts, claim, proof, terminal, recovery and snapshot files listed
by READINESS_EVIDENCE.json. Reviewer changed only readiness_review_test.go and this
record. Existing deployments profile parser is reviewer-authored and was reviewed
separately by database; this record does NOT independently approve that parser,
existing supervisor, or the complete worker engine.

## Findings

RE01 actual failed SQL/race repro: a defective Assignments resolver received a
shared Job.ReadinessProfile pointer, changed the signed384MiB resource allocation
to512MiB, returned corresponding limits and received accepted Assignment with
PhysicalResources512 and no error. Native post-validation read the same mutated
pointer. Failure is recorded in .run/functions/readiness-review/findings.jsonl.
The author now detaches every external hook/authority Job/Lease/Finish snapshot:
profile value, all UUID/string pointers and raw capability/output byte slices.
Assignments cannot mutate the native original profile; current qualification,
metering, teardown, successful completion and recovery hooks are detached too.
Independent resolver-mutation regression now denies; a qualifier-mutation case
retains an unchanged usable384MiB sealed allocation. The native profile and
original envelope remain authoritative after callbacks.

RE02 actual failed SQL/race repro: resolver nil empty lists produced W10
Configuration secrets:null/grants:null, contrary to required nonnullable arrays
in canonical OpenAPI components.schemas.Configuration. Failure is recorded in
array-finding.jsonl. Author now rejects nonempty authority lists first, copies the
returned configuration and normalizes only empty lists to[]; no secret or grant
authority is broadened. The independent nil-list case now passes.

No remaining blocking scoped defect found. These corrections do not supply
actual runtime, signing/custody, telemetry, teardown or native provider authority.

## Independent evidence

Final `go test -race -count=1 -json` over workerengine, deployments and persistence:
108 reported passes,0failures/skips:58engine,31deployments,19persistence.
`go vet` over the same3packages: PASS. The latter two packages were regression
reproductions only, NOT independent approval of reviewer-authored components.
Evidence .run/functions/readiness-review/{final.jsonl,vet.log}. Final author
source hashes exactly match READINESS_EVIDENCE.json; no source edits were active
while the final independent run executed.

The independent reviewer added10 reported cases, including resolver/qualifier
allocation mutation, denial of nonempty secrets/grants, arbitrary application
input and execution/subject identity; callback-supplied PhysicalResources replaced
with native allocation, no extra W10 resource/input fields, exact context without
execution/attempt/subject, nonnull empty authority arrays, and canceled historical
settlement charging original384MiB after current configuration changed to128MiB
and current qualification/policy became unavailable. Existing authored cases also
exercise signature/key/policy/generation/epoch/current config/artifact/runtime
mismatch, unknown legacy profile denial and smaller-allocation cancellation deny.

## Source review

Claim attaches a verified native immutable profile before external qualification
and before physical lease/envelope insertion. It binds Core deployment/version/
configuration/artifact/runtime ancestry, exact real job/deployment IDs, original
expected generation/policy epoch and absolute deadline. Live checks require
current generation/epoch, policy digest, qualified runtime, known charged verified
artifact, succeeded build, immutable manifest/configuration snapshot and usable
pinned secrets. Current project/fence checks and physical lease fencing remain
in the existing project/persistence boundaries. External qualifier success never
substitutes for an unknown or incompatible profile.

W10 assignment validates immutable pinned resource/configuration/manifest values
and forbids application input apart from absent/null, secrets, service grants or
logical execution/attempt/subject identities for readiness. PhysicalResources is
Go-only json:"-" and derived from the native signed profile, not invented wire
fields or provider defaults. Canonical wire limits remain configuration.limits.

Canceled/historical terminal settlement authenticates sealed ORIGINAL allocation
and exact immutable profile/digest without requiring fresh runtime/host approval,
current configuration contents or current policy hash. It still requires retained
historical profile verification trust, trusted actual metering and real teardown;
missing proof denies instead of inventing usage. Allocated memory×trusted duration
is used, never guest peak memory or new mutable configuration. Successful
completion additionally reloads and freshly validates current profile/ancestry/
authority and external qualification/probe success before ready transition.

## Limits and remaining gates

All tests use self-owned disposable PostgreSQL and explicitly synthetic signing,
charged artifact/configuration metadata, worker identity, qualification, custody,
telemetry, success and teardown hooks. No guest, adapter, handler, dependency
script, VM, actual host, network provider, engineering secret, shared-stage API or
Production operation ran. Actual signed guest readiness acknowledgment, sealed
image/application integrity, private native host/current-authority adapters,
physical metering and stop proof, readiness log custody/atomic fencing, build
engine and Development/Staging language lifecycle verification remain open.
ProtocolValid:true plus a fixture Successes hook is not actual readiness proof.
No OP/SEC/T-LANG/whole-IMP06/platform acceptance is granted. Later source changes
require impact review.

## Candidate SHA256

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/workerengine/contracts.go` | `65845f27fe41c3b9981181124d01f1f183096f876b60c258b75fda6ef900a6b7` |
| `backend/internal/modules/functions/workerengine/readiness.go` | `911b6420dddcca9b5cca4dd79a3c0e72f2fd0560dad5f2c490c4043ef482b0c5` |
| `backend/internal/modules/functions/workerengine/snapshot.go` | `a0f2d0bdd56caa3511097b4df6f5143393c5341e2cf1758735a8ade210e86145` |
| `backend/internal/modules/functions/workerengine/claim.go` | `0ef5f0049276ab605b9552aaa4f92e1281c6deb7d8556ff92dcce46a4ffb8320` |
| `backend/internal/modules/functions/workerengine/proof.go` | `2266b7bf5c922acc07bf06ed09b44742afda6510b168262c2754404408b25c25` |
| `backend/internal/modules/functions/workerengine/terminal.go` | `4f1ab5518216ac2b16c6f3a1300c744c08cf044b2d194cf9c8318d6fa0d3b387` |
| `backend/internal/modules/functions/workerengine/recovery.go` | `172a4c4811f1d26ffbe30c1d3c6074ec4f8878d1d97c1e115bf3ba52507f79cf` |
| `backend/internal/modules/functions/workerengine/readiness_test.go` | `29db82d3e9a879b93352682ea2bbefdf063c28092b78b82969074d417792ff7a` |
| `backend/internal/modules/functions/workerengine/readiness_review_test.go` | `554a29b2bba63c3ca5df802a508674bcf5d2f687792bed8e690b2a6e56c7d1e0` |
