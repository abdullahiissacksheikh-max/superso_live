# Function deletion and audit service checkpoint

Task DELETE-M05-M59-M60: pending registered 2026-12-11, then inprogress.
Author: artifact_runtime. Ownership: deletion/** only. Dependencies: existing
native authentication/project locking, canonical31-table schema, cursor.Signer,
qualified worker drain/settlement and private object custody. Acceptance: real
SQL generation/replay/tenant negatives, durable pending operation, no unproven
purge, owner-safe audit projection and purpose/scope-bound pagination. Independent
review remains required; root owns routes and integration.

Implemented service methods (no route registration):

- M05 DeleteFunction uses query expected_generation, owner/project/current-env
  locks, retained project-delete fencing, generation CAS, policy-epoch fencing,
  24-hour request-bound replay and audit in one transaction. It returns a real
  durable function_delete operation in draining state. Triggers are disabled and
  schedule rows removed; execution/build/readiness cancellation is requested.
- M60 GetOperation exposes only function_delete, secret_delete and
  retention_cleanup, never internal_project_delete or unknown private kinds.
- M59 ListAudit uses the existing cursor.Signer with an explicit M59 purpose and
  owner/project/filter/sort/logical-snapshot binding. All10 canonical Audit fields
  are projected explicitly; private audit metadata is never selected.

Cleanup requires settled reservations and terminal jobs before metadata erasure.
M05 does not forge terminal worker outcomes, release reservations, infer physical
teardown from deadline/lease expiry, or claim a function's bytes disappeared.
Queued cancellation and settlement require the qualified durable worker engine;
without that integration pending work keeps the operation draining.

Qualified external providers must sign exact function/generation/policy-epoch,
physical-lease and object snapshots with separate purpose domains for actual
sandbox drain and actual private object erasure. Proofs expire within5 minutes
and are rechecked after the transactional metadata sweep. Providers must not
acquire SQL parent locks held by this caller. Hooks receive defensive snapshot
copies. No real provider, receipt, encrypted storage or teardown exists here.
A missing provider, incorrect/expired/cross-purpose proof or missing charged-byte
accounting hook leaves the operation draining. Nonempty private object erasure
also requires an injected trusted transactional storage-ledger settlement hook:
size and quarantine state cannot safely infer charged bytes. No fallback exists.

After those boundaries pass, static ancestry-scoped SQL removes descendant
metadata and tombstones the function and owned object rows. Shared objects and
outbox-retained objects remain intact. Function tombstone, operation, replay,
audit and daily usage aggregates remain for their separate retention policies;
physical metadata-row removal of these retained records is not claimed. Cleanup
snapshots bound to10,000 leases and10,000 objects fail closed above that limit;
a separately qualified batching mechanism would be required for larger cases.

Author verification:7 real disposable-PostgreSQL race test cases and go vet pass.
Tests cover eight concurrent same-key deletes, generation/replay conflict,
trigger/schedule drain, tenant denial, private fence hiding/enforcement, original
pending build/reservation preservation, proof tamper/expiry/domain denial,
synthetic metadata-only completion, nonempty object accounting boundary, shared
object preservation, audit projection/scope/tamper/logical snapshot. Synthetic
signed cleanup/erasure fixtures do not prove real sandbox or byte erasure.
Development/Staging, integrated HTTP/worker drain, actual custody/erase and full
function lifecycle acceptance remain pending. Task submitted for independent
review (approval), not passed/done.

```sh
go test -race -count=1 ./internal/modules/functions/deletion
go vet ./internal/modules/functions/deletion
```

## Latest native ledger/finalization integration

This supersedes earlier injected-no-op accounting/tombstone-object descriptions.
SettleStorage remains optional supplemental operational gating only. Cleanup
always uses the actual native accounting ledger for owned objects; unknown legacy
charge state keeps it pending. Exact erasure proof is reverified against all target
IDs, kinds, hashes, sizes, storage keys and original snapshot. Signed drain is now
authenticated BEFORE an erasure provider may cause irreversible effects.

GatewayErasureProvider calls the actual private gateway.Delete interface, then
uses a dedicated function-snapshot proof signer. Both are mandatory, not selected
from owner JSON or engineering environment credentials. Existing gateway object/
journal signing domains are not widened. A qualified signer adapter is still an
operator integration requirement. Drainer/eraser absence remains draining.

After proof and optional guard, the ledger refunds only known charged bytes;
shared/outbox-retained objects are preserved. After descendant metadata removal,
FinalizeUnreferenced removes released old Core object IDs in the same SQL tx.
Gateway's durable old-ID journal remains and fresh identical archives use new
UUID/storage keys. Old-ID delayed deletion cannot erase or refund new bytes.
Retained function/operation/audit/replay/daily-usage policy is unchanged.

Author deletion9 current cases +vet PASS include actual PostgreSQL/native ledger
and gateway AES wrapping, encrypted file publication/fsync/delete, durable journal
reopen, sameSHA freshUUID upload, original archive retrieval after delayed old-ID
delete, and invalid signed drain never reaching the eraser. All host/key/physical
quota/build/drain/function-signer qualification hooks in the integration fixture
are synthetic. This proves local software composition, not public custody,
physical sandbox isolation, a language runtime, or Development/Staging.
The full combined accounting/buildplane/deletion run had51 passes and1 unchanged
historical SDK reviewer assertion expecting an old object tombstone row; the new
approved contract removes that row. Independent reviewer adaptation is pending;
no full-suite pass or independent approval of this integration is claimed yet.
