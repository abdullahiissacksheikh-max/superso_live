# Independent source/build HTTP integration review

Reviewer: sdk agent, independent of root-authored control/build_http.go and native assembly. Updated: 2026-12-11T17:48:52.589727+00:00

Scope: six M09/M12/M13/M17/M18/M62 HTTP routes, multipart/binary limits, native JWT/owner integration test, main HeaderReceived and DisablePreParseMultipartForm wiring, strict metadata/secret decoders and encoded-body guard. No production edits by reviewer. Reviewer-only build_http_review_test.go is a simulated service wire fixture: synthetic principal locals are not JWT or tenant authorization acceptance. Existing build_native_test.go separately uses native signed dashboard JWT/current SQL owner and missing qualification/foreign ancestry denial.

## Findings

- **BH-01 corrected, independently passed:** cancellation reason used byte length rather than canonical maxLength200 Unicode characters. Author now uses utf8.RuneCountInString. Reviewer test200CJKcharacters returns202 and201 returns400; only valid request reaches simulated service.
- **BH-02 corrected; independent wire regression passed:** buildError ErrQuota returns429 QUOTA_EXCEEDED without Retry-After, while canonical09 requires Retry-After on429. RateError now correctly returns bounded retry header and envelope; reviewer rate fixture confirms17seconds. Queue/storage/expansion quota429 needs an honest documented retry policy before full common HTTP acceptance. Root added a documented60s minimum retry delay for capacity/storage quota, explicitly not a capacity-availability promise. Reviewer fixture verifies429/header60/envelope60.

## Independent checks

- go test -race -count=1 -json ./internal/modules/functions/buildplane ./internal/modules/functions/control — buildplane26,control27test/subtest passes (prior snapshot); final correction control28passes;0fail/skip. Log .run/functions/buildplane-http-independent-final.jsonl.
- go vet ./internal/modules/functions/buildplane ./internal/modules/functions/control — exit0.
- go test -run '^$' ./cmd/api — exit0; compilation only, no API process or tests started.

Six route paths and methods match canonical OpenAPI, including M62/source/content binary download (M11 remains JSON metadata),201 upload,200validation,202build/cancel/retry. Upload parsing uses bounded in-memory multipart after native owner middleware, rejects duplicate/unknown parts and content-transfer encoding, verifies SHA256, exact5manifest fields and per-part/wire byte caps. No filesystem extraction or dependency process is called. Server source body budget applies only to exact POST native upload with valid project/function UUIDs; unrelated requests retain their existing limit. Eager multipart parsing is disabled when Functions is enabled, preventing pre-auth temporary-file spooling. Encoded Functions bodies reject415 before Fiber Body decoding. Native build store is assembled with missing qualified hooks so upload fails503 rather than fabricating success. Download verifies actual returned length/digest and fixed safe filename/nosniff; only opaque archive bytes enter binary response.

## Limits and disposition

BH-02 local correction passed; no complete live build HTTP/runtime/stage acceptance or release approval. Main compilation/source review does not prove legacy multipart/media/storage behavior after global lazy multipart parsing; complete platform regression and real Development/Staging browser/source flows remain mandatory. Positive source/build/artifact custody is simulated or unavailable; no real dependency build, encrypted gateway, qualified worker, five-language execution, cross-SDK runtime or operational gate passed. This review does not approve production migration/deployment/publication or the reviewer's own SDK/UI/owner-rate/infrastructure work.

Final independent correction run: control28/workerrate9/execution21pass,0skip/fail, matchingvet exit0; .run/functions/execution-worker-rate-http-reviewed.jsonl.

## SHA-256 snapshot

- backend/cmd/api/main.go: adaecca01fa507056d1d9f0dc26dbe94ad62a1d91b7e0e1f6df5d6183d8cd50a
- backend/internal/modules/functions/control/build_http.go: 2c74a87342f176fb84abdba42b78cb2ebfc725d0834b82e1e0728d96262ff16f
- backend/internal/modules/functions/control/build_http_test.go: ae3a9fc9381404031aa905f2a110dbcabeab3a875b140a1c476848cd91a9e6b0
- backend/internal/modules/functions/control/build_native_test.go: 52f1ddf66f844a7fa30665d310c8c877d337208c33356c32162aca08185660cd
- backend/internal/modules/functions/control/build_http_review_test.go: 6503add8d2ac4841f6b1bc64ea0185dac35cc2c52bbd7a770d3a1df2a5de9883
- backend/internal/modules/functions/control/http.go: 4eb12ac5a6aec6c4d8d4b357dd81b469caa509df833991eaae7f373dc37c282f
- backend/internal/modules/functions/control/management_http.go: 391e28900a4d3b81c3a5b76f7a6e45e0c12ff1c32aaf3e28ffe3e8727ab456a9
