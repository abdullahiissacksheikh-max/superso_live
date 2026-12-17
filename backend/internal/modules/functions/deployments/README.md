# Deployment orchestration checkpoint

Task IMP06-DEPLOYMENT-ORCHESTRATION: pending → inprogress → approval (2026-12-11).
Author artifact_runtime. Ownership: this package and migration006 only. Independent
review pending; root owns HTTP, migration registration, activation and workers.

Scope: canonical M24 prepare, M28 rollback, M29 cancel. SQL metadata/admission
foundation only. No code execution, guest readiness, qualified physical teardown,
Development/Staging or production acceptance is claimed. Missing signed validator
or unknown legacy readiness profile denies preparation/qualification. Preparation
never activates. Physical history cancellation needs independent teardown proof.

## Implemented service boundary (author evidence only)

- `Prepare` is M24 POST deployments, exact `{version_id, configuration_id}`.
- `Rollback` is M28 POST deployments/rollback, exact
  `{target_deployment_id, expected_generation}`. The retained target must have
  been active/superseded. A new deployment/job uses that target's exact version
  and configuration, freshly requalified against current generation and epoch.
- `Cancel` is M29 POST deployments/{deploymentId}/cancel, exact `{reason}` with
  max200 Unicode code points. It rejects active/superseded/failed deployment
  cancellation. A repeated successful key returns its original202 projection.

All use current owner/project/environment and retained project deletion fence,
project→function row locks,24h request-hash idempotency and same-transaction audit.
The separate readiness admission advisory lock precedes project locks. Signed
policy caps pending readiness jobs at operator-selected project/global ceilings
no higher than100/1000, counting every nonterminal readiness state. It does not
misuse execution counters or invent a readiness reservation kind.

Mandatory `Validator.Validate(ctx, tx, candidate)` must perform actual artifact
signature/custody and full configuration/secret/grant policy checks, using the
passed transaction for all Core queries. It must honor bounded context and never
open a second connection that reacquires project/function locks held by caller.
The native layer already validates tenant ancestry, current qualified runtime,
succeeded build, charged verified artifact, exact configuration limits and
unrevoked pinned secret versions. The signed candidate contains no environment
variable or secret values: configuration data, bindings and grants are hashed.

The Ed25519 profile binds fresh physical job/deployment IDs, generation and policy
epoch, immutable version/configuration/artifact/runtime digests, exact limits and
an absolute DB-clock deadline. The readiness profile explicitly allows only
synthetic protocol readiness with no network, secrets or broker grants. Limits
are the pinned configuration memory128..512MiB, CPU100..1000, tmp1..64MiB,
deadline1..60s, PIDs64 and log cap1MiB. Readiness tests the adapter/import seam,
not application correctness, and must never execute the application handler.

Migration `functions_006_readiness_profile` adds nullable profile/digest fields,
one implementation check `functions_rp001` and a trigger preventing profile,
parent/reference, expected-generation or preparation-timestamp changes. Historical
NULL profiles remain unknown; no backfill or qualification is inferred.
`ParseRecordedProfile` validates stored signature/shape/digest as historical
admission evidence. Its successful return is NOT fresh worker/host authority:
workers must independently recheck current epoch, revocations, exact job binding,
absolute deadline and actual sandbox qualification before use.

Cancellation of a pristine queued job requires generation0, attempts0, no worker,
lease or expiry and NO historical physical lease. Any history requires both
`Teardowns.Verify` signed exact original-job/all-lease snapshot and mandatory
`CancellationSettlement.SettleCancellation` in the same transaction. The engine
must persist terminal leases and all four actual physical usage records matching
lease metrics; this package never invents zero usage or marks physical leases
finished. Missing hooks leave `cancel_requested` durable and state pending.
Failed/expired/mismatched proof rolls back. Recovery repeats cancellation with a
new idempotency key or uses the worker's independently reviewed terminal path.

## Verification and remaining gates

`go test -race -count=1 ./internal/modules/functions/deployments`: PASS31 reported
cases including19 author cases and12 independent reviewer cases. `go vet` for this package: PASS. Evidence logs
are isolated under `.run/functions/deployments/`. Tests use self-owned disposable
PostgreSQL, actual constraints/transactions/races and explicitly synthetic signing,
artifact/configuration/teardown/usage fixtures. One initial fixture used invalid
native function state `active`; corrected to canonical `enabled` before passing.

Migration registration, native HTTP wrappers, actual independent validator and
signing custody, strict worker profile consumption, qualified sandbox/guestbridge
readiness acknowledgment, per-lease bounded log writer and physical accounting
settlement adapter remain separate integration work. No host code/dependency
execution or sandbox start occurred. No local SQL fixture is Development/Staging,
physical isolation, T-LANG, OP, SEC or complete IMP06 approval. Independent review
of this new author slice is pending; full platform acceptance remains open.


DEP01 independent review correction: a faulty settlement could previously delete
all original physical rows and pass a vacuous current-row query. The corrected
postcondition retains and checks each original physical ID/worker/generation/
token/tenant/job/kind, all terminal metrics and all4 matching usage records.
Missing/replaced/mutated history denies and rolls back. Callback argument slices
are copied so a defective hook cannot rewrite the original snapshot in memory.
The unchanged independent reviewer fixtures now pass in the31-case race run;
reviewer final approval remains separate from this author reproduction.
