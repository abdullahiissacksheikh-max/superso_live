# Independent function update/CAS review

Reviewer: sdk agent, independent of root-authored update slice. Updated: 2026-12-11T18:02:51.960887+00:00

Scope: control/update.go/update_test.go, Store.EnableValidator, PATCH handler/route, metadata nil-DB guards/current-project deletion fence and10s context caps in store/runtime methods. Other control routes retain their separately recorded snapshot reviews; this is not approval of all79operations. Reviewer owns update_review_test.go and this record only; no production edits.

Independent go test -race -count=1 -json ./internal/modules/functions/control:31test/subtest passes,0fail/skip; go vet ./internal/modules/functions/control exit0. Log .run/functions/function-update-reviewed-final.jsonl. Baseline30passed after mechanical context caps, followed by31including reviewer real-disposable-PG metadata fixture. Native admin/project/Functions migrations only, synthetic qualified registry/artifact/config/deployment rows; no runtime/source/dependency code or providers execute.

## Findings and scoped disposition

No blocking defect found in reviewed slice. Expected-generation CAS selects one concurrent writer, overflow/no-op request bounds deny, same request+key returns immutable original response without reapplying epoch/cancel; changed hash/function target conflicts. Current project owner/environment, archive/status and durable deletion fence validate before mutation/replay. New runtime default must be a qualified registry entry in the existing family; only function default changes, existing source/build/version/deployment runtime IDs remain immutable. Description supports canonical500Unicodecharacters, empty clears; unknown/case alias/null patch fields deny and expected_generation is required alongside a real update. Native PATCH route uses existing dashboard JWT/owner limiter/origin/idempotency/strict JSON and no-store behavior.

Disable increments policy_epoch and generation atomically, sets disabled/enabledfalse and cancel intent only for queued/leased/running/retry_wait executions in that project/environment/function. Reviewer fixture verifies queued/running target flagged, terminal and unrelated function unchanged, replay epoch remains1. It does not prove guest teardown. Enable requires active deployment pointer and nonnil trusted EnableValidator; no active SQL flag qualifies it. Reviewer fixture verifies missing validator with actual pointer denies, failed validator rolls back description/generation, and synthetic positive hook receives exact function/deployment IDs plus bounded context. Synthetic positive response is transaction dispatch proof only. Real EnableValidator is still absent, so enable stays503 in native assembly and **full M04 acceptance remains pending**.

Nil Store/DB returns unavailable for metadata/update methods.10s service context caps preserve shorter caller deadlines; Update adds3s lock timeout. No API server or shared/production migration started by tests. Current read methods remain separately owner-scoped; mutation durable fence prevents active-after-unarchive bypass.

## Mandatory boundaries remaining

Actual EnableValidator must verify active deployment/runtime/signatures/private artifact custody/current policy/grants/secrets and real qualified worker readiness under the same transaction; no boolean fixture may be installed. Real disable heartbeat/broker fencing/guest termination/reservation recovery needs worker/sandbox integration and independent hostile-code evidence. Full dashboard update workflow, integrated programmable configuration, Development/Staging and release acceptance remain open. This local review does not approve real language support, infrastructure, publication or production deployment.

## SHA-256 snapshot

- backend/internal/modules/functions/control/update.go: b4d4c3da0e69175348cf3797f9f95956321f2e894a3e70e5e5fafc2ac1678d38
- backend/internal/modules/functions/control/update_test.go: de25aa50b9b184717f4cc03ceef3c7f7c837088ba632d1311e8e9fbe46d395c0
- backend/internal/modules/functions/control/update_review_test.go: 9b33147c5e9f90b63cd8b412fef7969f846148e48e071e4984bcf20c489f415d
- backend/internal/modules/functions/control/store.go: 86834dab2fefec094127cdc61151bb2e388309c9ba98d8356e416b1f2cc636db
- backend/internal/modules/functions/control/runtime.go: 9fe5b91edd0ae40ae6d1811b17454d231a4611c724855fa48ac9d19e82894866
- backend/internal/modules/functions/control/http.go: d31ac084438a89ceec1d529d6eb8b05f5a54bca00ede89fbecf40bd5bff973db
