# gosec triage: canonical convergence candidate

**Current state (16 December 2026, ENG-045):** the three problems listed under
"Genuine problems" are fixed. Latest scan of `backend`: 3 HIGH (G115 in
cgo-generated code for a macOS test utility, which cannot be annotated), 0
MEDIUM, 197 LOW (mostly unchecked errors), 98 `#nosec` annotations. The text
below records the first triage as written then.

Scan of `backend` at HEAD e588f37: 301 findings. Rescan after remediation (working tree, uncommitted): 220 findings (12 high, 11 medium, 197 low), 81 `#nosec` annotations.
Line numbers below are those of the first scan. "earlier" means the line predates the canonical convergence commits (827e87b..e588f37).

## Genuine problems

1. **Fixed** (earlier): `extauth/handler` `clientIP`/`clientUA` returned strings aliasing Fiber's pooled request buffer, which background audit and device writes then read. Cloned; `helpers_test.go` failed before the fix. Found while reviewing G118; gosec does not report the aliasing itself.
2. **Open, this branch**: `storage/provider/local/local.go` joins `base_path` with the caller's upload `path` without rejecting `..`, giving arbitrary file write as the API user. Keys have no project or bucket namespace, so projects sharing a `base_path` overwrite each other, and any developer can select provider `local` with their own `base_path`.
3. **Open, earlier**: `cmd/media-worker` `resolveInputPath` accepts any existing local `source_ref.path` from the job API, so a caller can have the worker transcode another tenant's media or other host files and receive the output.

## High and medium

| Rule | Location | Verdict | Reason | Origin |
|---|---|---|---|---|
| G101 | auth/repository/user_repository.go:89-97 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | extauth/errors/errors.go:42 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | extauth/errors/errors.go:28 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | extauth/errors/errors.go:14 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | extauth/handler/oauth_handler.go:142 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | extauth/handler/oauth_provider.go:28-32 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | extauth/handler/oauth_provider.go:23-27 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | functions/management/secrets.go:24 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | media/api/middleware.go:17 | False positive, annotated | no secret value: codes, column lists, header names, URLs | earlier |
| G101 | storage/repository/storage_repository.go:623-624 | False positive, open (storage owner) | column list | earlier |
| G115 | functions/artifact/store.go:143 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/artifactclosure/inspect.go:78 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/buildplane/versions.go:157 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/gateway/envelope.go:90 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/gateway/filesystem.go:277 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/gateway/filesystem.go:336 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/gateway/filesystem.go:53 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/gateway/keys.go:172 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/migrations/testutil/cluster.go:467 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/migrations/testutil/cluster.go:234 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/runtime/protocol.go:167 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/workerbootstrap/protected_control.go:66 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/workerconfig/credentials.go:23 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | media/engine/room.go:590 | False positive, annotated | value bounded or bit reinterpretation intended (reason at site) | earlier |
| G115 | functions/migrations/testutil/process_darwin_cgo.go:28 | False positive, open | pid and fixed buffer length in a test helper; gosec ignores #nosec in cgo files | earlier |
| G115 | functions/migrations/testutil/process_darwin_cgo.go:39 | False positive, open | pid and fixed buffer length in a test helper; gosec ignores #nosec in cgo files | earlier |
| G115 | functions/migrations/testutil/process_darwin_cgo.go:28 | False positive, open | pid and fixed buffer length in a test helper; gosec ignores #nosec in cgo files | earlier |
| G118 | internal/authz/store.go:638 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | admin/service/admin_service.go:138 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | auth/service/webhook_service.go:91 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/collection_service.go:150 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/collection_service.go:123 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:610 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:539 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:485 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:444 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:387 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:346 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:243 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:234 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/document_service.go:231 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | database/service/query_service.go:116 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/email_service.go:755 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/email_service.go:690 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/email_service.go:408 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/email_service.go:403 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/email_service.go:400 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/email_service.go:235 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/phone_service.go:484 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/phone_service.go:395 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/phone_service.go:392 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/phone_service.go:391 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/phone_service.go:150 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/session_service.go:213 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/session_service.go:212 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | extauth/service/session_service.go:156 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | media/service/placement.go:50 | False positive, open (media owner) | intentional detached work | earlier |
| G118 | media/service/sip.go:57 | False positive, open (media owner) | intentional detached work | earlier |
| G118 | notification/service/notification_service.go:3732 | False positive, annotated | work must outlive the pooled request context | earlier |
| G118 | notification/service/notification_service.go:2094 | False positive, annotated | work must outlive the pooled request context | earlier |
| G122 | functions/guestbuild/files.go:105 | False positive, annotated | symlinks rejected, copy verified by SHA-256 | earlier |
| G202 | cmd/api/stage_preflight.go:146 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | database/repository/index_lifecycle.go:858 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/analytics/read.go:121 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/catalog/catalog.go:214 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/control/lifecycle.go:129 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/control/runtime.go:77 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/control/store.go:263 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/logs/history.go:286-288 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/logs/history.go:156-159 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/logs/history.go:116 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G202 | functions/management/lists.go:56 | False positive, annotated | only constants, placeholders, quoted identifiers concatenated | earlier |
| G204 | cmd/media-worker/main.go:283-285 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G204 | cmd/media-worker/main.go:190-198 | **VULNERABLE, open (media owner)** | ffmpeg -i takes job source_ref.path, chosen by any API caller with write scope | earlier |
| G204 | functions/migrations/testutil/cluster.go:688 | False positive, annotated | fixed test tools or digest-pinned supervisor plan | earlier |
| G204 | functions/migrations/testutil/cluster.go:624 | False positive, annotated | fixed test tools or digest-pinned supervisor plan | earlier |
| G204 | functions/migrations/testutil/cluster.go:555 | False positive, annotated | fixed test tools or digest-pinned supervisor plan | earlier |
| G204 | functions/supervisor/process.go:47 | False positive, annotated | fixed test tools or digest-pinned supervisor plan | earlier |
| G301 | storage/provider/local/local.go:71 | Hardening, open (storage owner) | use 0750 | this branch |
| G302 | functions/guestbuild/output.go:40 | False positive, annotated | 0500 executable | earlier |
| G304 | cmd/media-worker/main.go:396 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G304 | cmd/media-worker/main.go:370 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G304 | functions/guestbuild/files.go:114 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/guestbuild/files.go:105 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/guestbuild/files.go:36 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/guestbuild/files.go:21 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/guestbuild/generate.go:117 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/guestbuild/output.go:144 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/guestbuild/output.go:127 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/migrations/testutil/cluster.go:252 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | functions/supervisor/plan.go:83 | False positive, annotated | validated, constant or helper-created paths | earlier |
| G304 | media/service/media_storage.go:153 | False positive, open (media owner) | files listed from the worker's own temp dir | this branch |
| G304 | media/service/media_storage.go:125 | False positive, open (media owner) | files listed from the worker's own temp dir | this branch |
| G304 | storage/provider/local/local.go:74 | **VULNERABLE, open (storage owner)** | unvalidated upload folder escapes base_path | this branch |
| G401 | storage/provider/cloudinary/cloudinary.go:379 | False positive, open (storage owner) | SHA-1 signature mandated by the Cloudinary API | earlier |
| G401 | storage/provider/cloudinary/cloudinary.go:322 | False positive, open (storage owner) | SHA-1 signature mandated by the Cloudinary API | earlier |
| G505 | media/service/relay.go:6 | False positive, open (media owner) | TURN REST API mandates HMAC-SHA1 | earlier |
| G505 | storage/provider/cloudinary/cloudinary.go:8 | False positive, open (storage owner) | SHA-1 signature mandated by the Cloudinary API | earlier |
| G702 | cmd/media-worker/main.go:283 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G703 | cmd/media-worker/main.go:331 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G703 | cmd/media-worker/main.go:217 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G703 | cmd/media-worker/main.go:396 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G703 | cmd/media-worker/main.go:370 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |
| G703 | cmd/media-worker/main.go:183 | False positive, open (media owner) | temp dir named by job UUID, or operator environment values; no shell | earlier |

## Low (197)

- G104 (195): reviewed by group. Every `rows.Close()` site has a `rows.Err()` check in the same function; durable writes check `Sync` and `Close`; the rest are cleanup closes, `Rollback`, `ROLLBACK/RELEASE SAVEPOINT` on a transaction that cannot then commit cleanly, response writes and startup stderr. No fix needed.
- G602 (2): `cmd/api/stage_rule_baseline.go` indexes a fixed three-element array. False positive.

## Recorded source hashes

39 annotated files had their previous SHA-256 recorded in review evidence under `work/`; they now differ by comments (and, for `helpers.go`, the fix above). No test enforces these hashes, and no record was changed.

- `backend/cmd/api/stage_preflight.go`
- `backend/internal/authz/store.go`
- `backend/internal/modules/admin/service/admin_service.go`
- `backend/internal/modules/auth/repository/user_repository.go`
- `backend/internal/modules/auth/service/webhook_service.go`
- `backend/internal/modules/database/repository/index_lifecycle.go`
- `backend/internal/modules/database/service/collection_service.go`
- `backend/internal/modules/database/service/document_service.go`
- `backend/internal/modules/database/service/query_service.go`
- `backend/internal/modules/extauth/errors/errors.go`
- `backend/internal/modules/extauth/handler/helpers.go`
- `backend/internal/modules/extauth/handler/oauth_handler.go`
- `backend/internal/modules/extauth/handler/oauth_provider.go`
- `backend/internal/modules/extauth/service/email_service.go`
- `backend/internal/modules/extauth/service/phone_service.go`
- `backend/internal/modules/extauth/service/session_service.go`
- `backend/internal/modules/functions/analytics/read.go`
- `backend/internal/modules/functions/artifact/store.go`
- `backend/internal/modules/functions/artifactclosure/inspect.go`
- `backend/internal/modules/functions/catalog/catalog.go`
- `backend/internal/modules/functions/control/lifecycle.go`
- `backend/internal/modules/functions/control/runtime.go`
- `backend/internal/modules/functions/control/store.go`
- `backend/internal/modules/functions/gateway/envelope.go`
- `backend/internal/modules/functions/gateway/filesystem.go`
- `backend/internal/modules/functions/gateway/keys.go`
- `backend/internal/modules/functions/guestbuild/files.go`
- `backend/internal/modules/functions/guestbuild/generate.go`
- `backend/internal/modules/functions/guestbuild/output.go`
- `backend/internal/modules/functions/logs/history.go`
- `backend/internal/modules/functions/management/lists.go`
- `backend/internal/modules/functions/management/secrets.go`
- `backend/internal/modules/functions/migrations/testutil/cluster.go`
- `backend/internal/modules/functions/runtime/protocol.go`
- `backend/internal/modules/functions/supervisor/plan.go`
- `backend/internal/modules/functions/supervisor/process.go`
- `backend/internal/modules/functions/workerconfig/credentials.go`
- `backend/internal/modules/media/api/middleware.go`
- `backend/internal/modules/notification/service/notification_service.go`


## Closure (supersedes the "open" rows above)

Final scan of the combined candidate: 201 findings; 3 HIGH, 0 MEDIUM, 197 LOW.

- `local.go` path escape and tenant-chosen `base_path`: fixed. Keys are confined and scoped to project and bucket; the directory must sit inside the operator's `STORAGE_LOCAL_ROOT`.
- `resolveInputPath` host-file read: fixed. Job sources are confined to `MEDIA_WORKER_SOURCE_ROOT` (symlinks resolved).
- S3 tenant endpoint reaching private addresses (found during closure, not by gosec): fixed; operator opt-in `STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS`.
- Remaining media-worker, media-service, Cloudinary and storage findings: verified false positives, annotated in place with reasons.
- 3 HIGH G115 left: cgo-generated code for `functions/migrations/testutil/process_darwin_cgo.go` (darwin test utility). gosec cannot honour `#nosec` in generated output.
- LOW: 195 G104 and 2 G602, grouped above.
