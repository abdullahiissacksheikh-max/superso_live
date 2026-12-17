# Independent application Functions HTTP review

Reviewer: sdk agent, independent of database-agent application author and root main assembly. Updated: 2026-12-11T18:26:15.550922+00:00

Scope application/** and root main public Functions assembly, plus focused internal InvocationStatus/native authority correction needed for A01. Native auth's separate independent approval remains in its own review; no self-approval/review of this reviewer's SDK implementation. Reviewer owns application/review_test.go and this record; no production edits. Fixtures use native execution persistence on private disposable PostgreSQL and explicitly simulated actor/input/result/waiter/qualification/terminal state. They do not execute handlers or prove private encryption, runtime, host, worker completion or stage availability.

## Findings and corrections under review

- **AP-01 corrected source; focused regression passed:** A01 sync propagated ResultReader expiry410 even though canonical A01 has no410 (A03 alone has RESULT_EXPIRED410). Author now returns202accepted original terminal handle when sync result is pending/expired; A03 preserves410. Reviewer fixture verifies allowed A01status and A03expiry. No unsupported endpoint/status added.
- **AP-02 reproduced; correction source verified; final test pending:** invoke-only key (legacywrite+functions:invoke) was admitted then sync recheck used A02 Status requiring functions:read-execution, returning403 after durable acceptance. Reviewer real-PG fixture reproduced ACCESS_DENIED. Canonical09A01 requires invoke/write only; A02/03 require separate read scope. Author adds private InvocationStatus with current invoke+write/samekey+subject authorization, leaving public Status read scoped. ResultReader now receives explicit A01/A03 operation to preserve current permission selection in future custody implementation. No new HTTP/SDK method is introduced. Reviewer pending/completed invoke-only and A02/A03 still-denied/operation-binding fixtures await final author freeze/rerun.

## Source observations

Four exact A01–A04 paths match canonical inventory and five ordinary SDK mappings, static executions routes before functionID. No management/worker/secret/ingress operations exposed. Native main defaults feature off and mounts /v1 once; native APIKeyMiddleware selects read scope forGET/HEAD and invoke scope for mutations, with exact Functions+legacy permission and OptionalUserAuth before native actor resolver. No replacement authentication. Native default execution Authority has no runtime Qualifier, and Inputs/Results/Waiter remain nil, so invocation fails503 before work rather than simulated success.

All handler routes use no-store and reject any query/encoded body before parsing; main equivalent guard precedes native auth. Invocation requires UUID idempotency, exactinput+mode,320KiB envelope and256KiB finite UTF8/depth-bounded input; explicit JSONnull preserved. Same actor key/subject binding delegated to native execution store and trusted custody; body/query credentials and owner principals rejected. Durable admission precedes202. Sync waiter context bounds20s; wakeup alone never completes, current actor-visible persisted state and authenticated matching retained result are rechecked. Successful null output remains an explicit field; terminal function failures are200completed with typed error/nooutput. Pending status/result409 and expired A03410 remain separate from transport errors. Cancel uses exactreason Unicode<=200 with same actor and committed202; client transport cancellation is distinct.

Actual custody must authenticate immutable encrypted object, operation-specific actor/current scope, function/physical result binding, finite bytes, expiry/redaction, quota and orphan recovery; no live implementation exists. The current Handler is not a test-only fake but its positive HTTP tests use simulated collaborators. No local positive wire response is real execution proof.

## Evidence status

Baseline independent application race run passed (exact final count to append). AP02 failure log .run/functions/application-http-review-regressions.jsonl records actual403; AP01 fixture passed after author correction, so no pre-fix failure is claimed. Full correction review/race/vet/main compilation pending author freeze. Public runtime/stage/release acceptance remains open.

## Review snapshot SHA-256 (pre-final correction run)

- backend/internal/modules/functions/application/ENDPOINTS.json: a40a0cb1f62f81111a3c05dbc0c82406aa6a992e1b26e3ee55af48e20b70f6b2
- backend/internal/modules/functions/application/README.md: 24b590f7790a7a48f071cd60f1e2b94170b36eb0a7d3b2276e8e150b50b6db8a
- backend/internal/modules/functions/application/application_test.go: ba85d11dbbf72ada7803ef3784e5fe73ae00ba444b4f0359e54e124f80d4cf7a
- backend/internal/modules/functions/application/contracts.go: 164fe6036aaa6222a3cf1d822dbbf0c4f4deb1291086002e713354ab7a6e2023
- backend/internal/modules/functions/application/http.go: e08c23e152fb32757a573fe08496317837fef30920a2b80e2c5e04eaa1a3cbfd
- backend/internal/modules/functions/application/review_test.go: 1a0ca7743e6bbcc62f7ee39334b9c4cfcac3490f30eb07db9a010458d1f3e8f2
- backend/cmd/api/main.go: ba92eb374a29e245d76d4a5c2febffddc46e54a1b1c2e0ca16e9bf1f48580192
- backend/internal/modules/functions/execution/store.go: f0463569991f358cf93ead5c45d21675725589ac078ba56c9977b7bcba1eba5e
- backend/internal/modules/functions/nativeauth/native.go: 918cd7f109092f331d08d538ab4be8c19ea861af66ee1edafa270d6e0e78905e

## Final independent correction verification

Updated: 2026-12-11T18:38:52.913118+00:00

AP01/AP02 corrections PASSED locally: independent race run application20/execution22/nativeauth3/migrations10/testutil3pass,0fail/skip; vet5packages exit0. cmd/api go test -run '^$' exit0 is compilation only; no API process or test providers started. Log .run/functions/application-native-final-reviewed.jsonl. Invoke-only pending202/completed200 explicitnull passed; standalone A02/A03 remain403 without read-execution, then A03 succeeds after explicit read grant. Reader sees A01 for invocation and A03 for result endpoint. Sync expired result returns202handle and A03 retains410. Private InvocationStatus/current native invoke-status scope is not a new public endpoint or broad read permission. No remaining blocking finding found within reviewed local HTTP/assembly snapshot. Actual nativeauth tests independently rerun with existing native API key/user boundary, not a new auth issuer.

Main flag remains default off; Inputs/Results/Waiter/runtime Qualifier nil prevent native execution success. All real custody/qualified worker/waiter/runtime/SDK external application/Development/Staging/production gates remain open; positive tests simulate those collaborators/terminal transitions. Scoped application HTTP source review PASSED, not live runtime or release acceptance.

### Final SHA-256 snapshot

- backend/internal/modules/functions/application/ENDPOINTS.json: a40a0cb1f62f81111a3c05dbc0c82406aa6a992e1b26e3ee55af48e20b70f6b2
- backend/internal/modules/functions/application/README.md: 24b590f7790a7a48f071cd60f1e2b94170b36eb0a7d3b2276e8e150b50b6db8a
- backend/internal/modules/functions/application/application_test.go: ba85d11dbbf72ada7803ef3784e5fe73ae00ba444b4f0359e54e124f80d4cf7a
- backend/internal/modules/functions/application/contracts.go: 164fe6036aaa6222a3cf1d822dbbf0c4f4deb1291086002e713354ab7a6e2023
- backend/internal/modules/functions/application/http.go: e08c23e152fb32757a573fe08496317837fef30920a2b80e2c5e04eaa1a3cbfd
- backend/internal/modules/functions/application/review_test.go: 1a0ca7743e6bbcc62f7ee39334b9c4cfcac3490f30eb07db9a010458d1f3e8f2
- backend/cmd/api/main.go: ba92eb374a29e245d76d4a5c2febffddc46e54a1b1c2e0ca16e9bf1f48580192
- backend/internal/modules/functions/execution/store.go: f0463569991f358cf93ead5c45d21675725589ac078ba56c9977b7bcba1eba5e
- backend/internal/modules/functions/nativeauth/native.go: 918cd7f109092f331d08d538ab4be8c19ea861af66ee1edafa270d6e0e78905e
