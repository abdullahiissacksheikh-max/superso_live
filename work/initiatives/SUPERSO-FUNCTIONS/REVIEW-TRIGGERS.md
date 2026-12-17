# Independent trigger service review

Reviewer: sdk agent, independent of artifact_runtime author. Disposition: scoped LOCAL source review PASSED; full M39–M47/IMP16 acceptance remains open.

Read all triggers Go source and README against canonical TriggerCreate/TriggerUpdate/Trigger/SchedulePut/Schedule/Delivery schemas and M39–M47 inventory. Stores implement exact management operations as native SQL service methods, not HTTP endpoint acceptance. No owner HTTP routes/main assembly or scheduler/producer transport are approved by this review.

Independent `go test -race -count=1 -json ./internal/modules/functions/triggers` passed12cases,0fail/0skip; `.run/functions/triggers-independent.jsonl`. `go vet ./internal/modules/functions/triggers` passed with no diagnostics. Real disposable private Unix-socket PostgreSQL uses native admin/project/API-key/Functions migrations, synthetic graphs and hooks. No real runtime, producer/provider or shared DB executes.

Reviewed project/current-owner/current-environment/function ancestry, durable project deletion fence on mutation, project→function→trigger→schedule locking, same-transaction replay/audit/CAS, secret version ancestry/nonrevocation (no secret bytes), disabled default and deny missing qualification. Tombstoned trigger metadata is hidden while delivery history remains available; trigger revision changes skip pending deliveries without claiming to cancel already admitted external effects. Sanitized input-template audit hashes avoid raw template payload. Signed HTTP enablement unconditionally denies until H01 exists.

Cursor MAC binds purpose/owner/project/function/trigger/filter/sort/environment and logical creation snapshot, uses keyset(created_at,id), and excludes later-created entries. Required wire fields are explicitly projected; payload hash/trigger snapshot/private locators omitted. Creation snapshot is not MVCC or immutable state filtering. No creation-timestamp rewrite/future record is assumed safe by native integrations.

Reviewed bounded five-field numeric cron, UTC/IANA zones, physical UTC-minute iteration across DST, leap-year search, overlap skip, coalesced misfires and atomic delivery/admission/cursor advance. A failed schedule admission rolls back occurrence and cursor; event delivery uses savepoint rollback before bounded transient retry metadata,5attempt/24hour terminal policy and generic dead-letter reasons. ConsumeDelivery revalidates current enabled trigger/revision, immutable event payload digest, depth<=3, same-function recursive origin and current qualification; dedup identities remain durable and revision changes do not imply exactly-once external effects.

Added independent reviewer tests: incomplete SQL hook returning an execution without job/reservation is rejected and all execution/delivery/cursor effects roll back; spring-forward nonexistent02:30 is skipped to next physical day and canceled cron search denies; trigger cursor excludes post-snapshot insertion, wrong delivery-purpose reuse and MAC tampering. Author tests independently rerun cover concurrent six-worker schedule occurrence, replay/CAS/fences, event dedup, overlap, misfire, exact failed partial admission rollback, disable suppression/history, recursive origin, expiry and retry/dead-letter behavior. These hooks use empty synthetic artifact/config/reservation values and cannot be mistaken for actual native admission or runtime qualification.

## Required integration gates still open

Native transactional execution Admission implementation, actual producer adapters/outbox domain hooks, normalized payload/resource filters/input template resolution, dedicated trigger identity/current grants, deployment/artifact/readiness/quota policy and scheduler poll/operations are missing. Admission proof query only checks a bounded matching queued execution/job/unsettled reservation graph; it does not replace the qualified adapter's full exact pinned budget/actor/deployment/ledger verification. Calling public execution.Store.Admit inside these existing locks would split atomicity or deadlock; no such fallback is approved. H01 signed ingress/replay/rotation and actual enabled producer contracts remain missing. Real schedules/triggers, all-service integration, failure recovery/load, cross-SDK runtime lifecycle, Development/Staging and full IMP16 are unverified. No public HTTP endpoint or existing SDK code is approved by this review.

No blocking defect found within this scoped disabled/fail-closed service foundation. Native integration and runtime tests are mandatory before feature enablement or complete trigger acceptance.

## Snapshot SHA-256

- backend/internal/modules/functions/triggers/IMPLEMENTATION_EVIDENCE.json: 024dae397030c010b716c78c056e2fe8ca92bbc20fa56c0750d20997e6e0ab34
- backend/internal/modules/functions/triggers/README.md: 291c1c4a27a25433c7259d734bbdde3129adf7235969e218dfba09bd2967236c
- backend/internal/modules/functions/triggers/cron.go: 98c4aa85ec6f616a27305e8b5076f99351789030c56f2da8487160254097381f
- backend/internal/modules/functions/triggers/engine.go: b2d647782c7dc672fa10a6989a18ab4a979d0d6e6ac7928d6b8c9d59405d37db
- backend/internal/modules/functions/triggers/metadata.go: 2c090a2fc305ea796edbb0ea14f0120f36a566ec092256847797f35f3aec4f70
- backend/internal/modules/functions/triggers/model.go: d1bc7706bdaea237f869eddcbcd02e3d41fffde29234c4d47de67e8075904f5f
- backend/internal/modules/functions/triggers/read.go: f7625ce8b727521fe18a149092c7c1ac9a8f50c4deee5e502adf387ea639daa1
- backend/internal/modules/functions/triggers/retry.go: aa0477b8902af054442dcac41380c2e43641743d472f753ebee28a43fdb0ee5d
- backend/internal/modules/functions/triggers/review_test.go: 71bf9c834670c63dd8a0cf2abd4bc85ef5683adc190eebee5839f85023d23114
- backend/internal/modules/functions/triggers/store.go: a9db3489b431c77cd65122308c205b6a48f43f7aecd35b7daf7142df6c153f1e
- backend/internal/modules/functions/triggers/triggers_test.go: 967a72f5c241aec8b3f594d0f56fcbe9f6fd371aa4710de361f024677a1d4ba1
