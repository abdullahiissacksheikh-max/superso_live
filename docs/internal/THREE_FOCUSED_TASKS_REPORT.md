# Three focused tasks — completion and verification

Verified 4 November 2026 (Africa/Nairobi) in `/Users/abdullahi/Claude/Projects/superso_core`.

All three requested features are implemented and their bounded acceptance checks passed. Verification used automated real Chrome interactions and real local PostgreSQL/HTTP servers, plus unit and React/jsdom tests. No customer project was used. This report does not claim production deployment or manual browser testing.

## Acceptance results

| Requirement | Result | Direct evidence |
|---|---|---|
| API key creation: reveal and full-secret copy | PASS | Actual Chrome Create Key submission, Copy API Key click, clipboard read equals exact issued secret; 11 React UI tests also pass. |
| API key rotation: reveal and full-secret copy | PASS | Actual Chrome Rotate Key submission and exact clipboard equality; old API key receives HTTP 401 and rotated key HTTP 200 on `/v1/users`. |
| Truthful clipboard feedback | PASS | Actual Chrome Clipboard API success; simulated write denial plus failed fallback inside Chrome for both create and rotate; UI/unit failure tests. Denial is injected, not an operating-system permission-dialog test. |
| No plaintext API-key persistence/leakage | PASS | Database lifecycle integration verifies hash-only storage and ordinary response exclusion; Chrome dismissal/reload and scans of local/session storage, page HTML, ordinary list response, and isolated backend log find neither issued secret. Create/rotate responses have `Cache-Control: no-store`. This is bounded evidence, not a forensic browser-memory audit. |
| Access-token expiry 0 | PASS | Chrome saves/reloads 0; real HTTP integration verifies persisted 0 and newly issued no-`exp` token accepted by authentication and Database SDK validators. |
| Refresh-token lifetime 0 | PASS | Chrome saves/reloads 0; integration verifies NULL absolute session expiry and successful refresh of old unlimited sessions. |
| Session timeout 0 | PASS | Chrome saves/reloads 0; integration verifies no inactivity expiry for zero snapshots. Positive snapshots expire and successful authenticated activity renews them. |
| Positive expiry behavior | PASS | Existing finite issuance/expired-token/refresh-lifetime integration tests and new finite/unlimited inactivity tests pass. |
| Invalid/negative durations | PASS | HTTP tests reject negatives, fractional/string/invalid/out-of-bound values; frontend tests reject invalid raw input; Chrome negative timeout disables Save Changes. Count settings retain their separate bounds. |
| Logout/revocation/disablement | PASS | Real HTTP integration covers logout, admin revoke, disable, refresh rotation, and unlimited-to-finite invalidation. New finite and unlimited tokens are session-bound. Legacy finite tokens preserve their original stateless behavior until expiry. |
| Collection exact-name confirmation | PASS | Chrome and React tests require exact case-sensitive name; real JWT/Fiber/PostgreSQL integration rejects absent/wrong/whitespace confirmation with HTTP 400. |
| Deletion beyond one batch | PASS | Real integration purges 701 direct documents plus descendants; actual Chrome confirmation purges 601 direct documents plus one nested soft-deleted document. SQL bulk deletion has no 500-document SDK batch limit. |
| Nested/subcollection behavior | PASS | Descendant metadata, live/soft-deleted documents and revision history are physically removed. Real tests check nested/grandchild data and preserve sibling/overlapping-prefix/other-project data. Browser run checks zero remaining descendant documents/history. |
| Server-side authorization | PASS | Real signed JWT request tests: no JWT HTTP 401; nonowner HTTP 403; owner proceeds. Ownership is checked inside the deletion transaction. |
| Partial failure safety | PASS | Forced audit-write failure returns HTTP 500 and rolls back all documents, revision history and collection metadata. Repeat deletion returns HTTP 404. |
| UI refresh/stale state | PASS | Actual Chrome removes deleted collection and selected document; 3 React tests cover refreshed panels, retained error state and late document responses. |
| Independent review | PASS | A fourth agent, independent of all three implementers, inspected final production/acceptance changes and relevant unchanged paths; independently ran checks. One acceptance-runner finding was fixed and re-reviewed; no actionable findings remain. |
| Production rollout | NOT VERIFIED | Existing server on port 8080 and user browser tabs were not restarted or tested. Deployment must apply migration 014 and serve the updated frontend/backend. |

## Evidence and reproduction

Commands below were run successfully. Frontend commands run from `frontend`; Go commands run from `backend`. `UI_TOOLS` is an external temporary dependency directory, so no project package manifest or lockfile needed changing.

```sh
# Real API-key HTTP routes, hash persistence, authorization, rotation enforcement
MEDIA_TEST_DATABASE_URL='postgres:///superso_focused_20261104?host=/tmp' \
  go test -count=1 -p 1 ./internal/modules/apikey/...

# Real auth settings/issuance/refresh/validation/revocation HTTP routes
MEDIA_TEST_DATABASE_URL='postgres:///superso_focused_auth_20261104?host=/tmp' \
  go test -count=1 -p 1 ./internal/modules/extauth/tests \
  ./internal/modules/extauth/service ./internal/modules/auth/... ./pkg/auth/...

# Includes self-contained temporary PostgreSQL cluster and actual JWT/Fiber routes
go test -count=1 -p 1 ./internal/modules/database/...

# Complete backend suite; unrelated opt-in integration suites skip without their DSN
go test -p 1 ./...
go vet ./internal/modules/apikey/... ./internal/modules/auth/... \
  ./internal/modules/extauth/... ./internal/modules/database/... ./pkg/auth/...

# Frontend React and form tests: 11 + 3 + 8 + 7 passing
UI_TOOLS=/tmp/superso-focused-tools/node_modules node tests/api-keys/ui/run_ui_tests.mjs
UI_TOOLS=/tmp/superso-focused-tools/node_modules node tests/database/ui/run_ui_tests.mjs
node node_modules/typescript/bin/tsc -p tests/auth
node node_modules/.tmp/auth-tests/tests/auth/accessTokenExpiry.test.js
node node_modules/typescript/bin/tsc -p tests/api-keys
node node_modules/.tmp/api-keys-tests/tests/api-keys/apiKeyForm.test.js
npm run build -- --outDir /tmp/superso-focused-dist
```

Real Chrome/server acceptance, run from the repository root:

```sh
UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/focused-tasks/run.sh
```

The runner requires local PostgreSQL on `/tmp:5432`, Go, Node, OpenSSL, installed Google Chrome, and an absolute external `UI_TOOLS` directory containing Playwright. The React runners additionally require jsdom/esbuild there. Acceptance refuses occupied ports 18081/5176 or an existing database named `superso_focused_browser_20261104`; it builds the backend, creates a new database, starts isolated servers, generates credentials in memory, runs Chrome, then removes the database and temporary server files. It pins all SQL clients and API connections to the same local host/port and strips PostgreSQL service/host-address overrides. It was rerun successfully with deliberately invalid inherited `PGHOST`, `PGPORT`, `PGSERVICE`, and `PGHOSTADDR` values.

Final browser output:

```text
PASS browser create/rotate full-secret clipboard; simulated denial; old/new enforcement; dismissal/reload/storage/list/log checks
PASS browser all three zero duration save/reload and negative input rejection
PASS browser exact-name confirmation; 602-document recursive purge; sibling preserved; UI panels cleared
```

Relevant named tests:

- `TestSecretRevealOnceAndRotation`
- `TestSettingsInvalidValuesRejected`
- `TestSettingsAuthorizationAndProjectIsolation`
- `TestIssuedExpMatchesConfiguredMinutes`
- `TestPolicyChangeAppliesToNewTokensOnly`
- `TestExpiredAccessTokenRejectedWhileRefreshStillValid`
- `TestBothExpired`
- `TestLogoutRevokesRefreshAndNewFiniteAccessToken`
- `TestUnlimitedTokenLifecycle`
- `TestUnlimitedTokenEndsOnAdminRevokeDisableExpiryAndPolicyChange`
- `TestForgedUnlimitedTokensRejected`
- `TestZeroDurationsPersistIssueRefreshAndRevoke`
- `TestIdleExpirySnapshotAndActivityForFiniteAndUnlimited`
- `TestFiniteTokenWithZeroSessionDurationsIsRevocableAndLegacyPreserved`
- `TestCollectionPurgeOwnedPostgres` with four subtests for authorization/confirmation, recursive bulk purge/isolation/audit, rollback, and malformed paths.

Formatting/syntax: all changed Go files pass `gofmt -l` with no differences; `bash -n acceptance/focused-tasks/run.sh` and `node --check acceptance/focused-tasks/browser.cjs` pass. The frontend has no configured npm lint script. TypeScript production checks pass. Vite reports its existing large-bundle warning; the external output-directory warning is expected for this verification build.

## Changed files

Paths are relative to the repository root. These are the complete task changes (34 files, including this report).

| File | Why required |
|---|---|
| `frontend/src/components/api-keys/ApiKeyRevealModal.tsx` | Reset clipboard feedback for each reveal; accessible one-time dialog; prevent autocomplete/spellcheck. |
| `backend/internal/modules/apikey/handler/api_key_handler.go` | Prevent caching of create/rotate secret responses. |
| `backend/internal/modules/apikey/tests/lifecycle_test.go` | Assert no-store and keep test failure output free of secret-bearing bodies. |
| `frontend/tests/api-keys/ui/ui.test.tsx` | Create-page, rotation, clipboard failure and fresh-feedback regressions. |
| `frontend/tests/api-keys/ui/run_ui_tests.mjs` | Bundle actual page/service dependencies for those UI tests. |
| `backend/internal/modules/auth/migrations/014_session_idle_timeout.sql` | Persist inactivity snapshot per session, preserving old sessions. |
| `backend/internal/modules/auth/migrations/migrations.go` | Register migration 014. |
| `backend/internal/modules/auth/validator/auth_validator.go` | Make numeric access expiry zero canonical unlimited without changing count bounds. |
| `backend/internal/modules/auth/model/settings.go` | Correct duration contract comments. |
| `backend/internal/modules/auth/service/usage_service.go` | Count active sessions using inactivity as well as absolute expiry. |
| `backend/internal/modules/extauth/model/session.go` | Describe absolute/inactivity and bound-token state accurately. |
| `backend/internal/modules/extauth/repository/session_repository.go` | Store/read/enforce inactivity snapshots; conditional activity renewal; exclude expired sessions. |
| `backend/internal/modules/extauth/service/session_service.go` | Bind new finite tokens and verify shared live-session state; maintain refresh behavior. |
| `backend/internal/modules/extauth/service/jwt.go` | Validate new session-bound finite tokens and preserve legacy finite compatibility. |
| `backend/internal/modules/extauth/tests/token_expiry_test.go` | Real HTTP/PostgreSQL zero, idle, revocation and legacy regression coverage. |
| `frontend/src/pages/projects/auth/AuthSettings.tsx` | Accept zero/raw input, show helper text and truthful enforcement/scope descriptions. |
| `frontend/src/pages/projects/auth/accessTokenExpiry.ts` | Canonical zero payload and duration validation helpers. |
| `frontend/src/types/auth-module.types.ts` | Document zero-duration semantics. |
| `frontend/tests/auth/accessTokenExpiry.test.ts` | Zero payload and invalid duration regression tests. |
| `docs/auth.md` | Duration inventory, server semantics, migration and legacy limitations. |
| `backend/internal/modules/database/repository/collection_repository.go` | Add distinct dashboard owned-purge repository contract. |
| `backend/internal/modules/database/repository/collection_purge.go` | Atomic owner-authorized recursive permanent deletion and audit. |
| `backend/internal/modules/database/repository/collection_purge_test.go` | Real isolated PostgreSQL/JWT/Fiber acceptance and rollback tests. |
| `backend/internal/modules/database/service/collection_service.go` | Validate owned collection purge path and pass exact confirmation. |
| `backend/internal/modules/database/handler/collection_handler.go` | Require authenticated administrator and exact-name body for permanent delete. |
| `frontend/src/pages/projects/database/DatabaseData.tsx` | Collection-level delete dialog, truthful errors, refresh and stale-response invalidation. |
| `frontend/src/services/database.service.ts` | Send confirmation body and safely encode collection path segments. |
| `frontend/tests/database/ui/mockService.ts` | Bounded database UI test service fixtures. |
| `frontend/tests/database/ui/ui.test.tsx` | Confirmation, success/failure, stale selection/late response tests. |
| `frontend/tests/database/ui/run_ui_tests.mjs` | Run collection deletion React tests without changing project dependencies. |
| `docs/database.md` | Permanent admin deletion contract, ownership, descendants and locking limitations. |
| `acceptance/focused-tasks/browser.cjs` | Actual Chrome clipboard/settings/deletion acceptance with disposable fixtures. |
| `acceptance/focused-tasks/run.sh` | Repeatable isolated backend/frontend/database startup and cleanup. |
| `docs/internal/THREE_FOCUSED_TASKS_REPORT.md` | This completion/evidence report. |

The initial repository had no commits and all source trees were untracked. Existing files were preserved, and a pre-edit SHA-256 inventory plus copies of relevant original trees were used for change/review comparisons. No files were staged or committed. No unrelated service, school/admin/student application project, package manifest/lockfile, or project-memory file was changed. Generated dependency/build artifacts are not source changes.

## Roles and independent review

- API-key specialist: only reveal state/cache protections and bounded API-key tests; verified real PostgreSQL lifecycle and React behavior.
- Authentication specialist: only the three duration semantics, session enforcement, migration, documentation and bounded tests.
- Database specialist: only owned collection purge, Data Explorer confirmation/state, documentation and bounded tests.
- Independent QA/security reviewer: no implementation edits; reviewed all three final diffs and relevant unchanged enforcement paths; independently ran API-key/collection UI tests, JWT/service tests and real PostgreSQL collection tests. Found one P2 issue in the acceptance runner's inherited PostgreSQL environment; manager pinned local connections and sanitized overrides, reviewer confirmed the fix. No remaining actionable findings.
- Manager: preserved baseline, coordinated ownership, integrated changes, ran actual Chrome/server acceptance, broad checks, cleanup and this report.

## Safety and remaining limits

Real projects/data were untouched. All destructive checks used newly created disposable databases/projects/collections or a temporary PostgreSQL cluster. No full API-key secret was printed in reports/test output, added to logs, stored in ordinary responses/cards, or persisted in plaintext. Browser clipboard contents were cleared after exact-equality checks. Temporary server credentials/logs are removed by the runner. Existing unrelated admin middleware still logs a short JWT preview in development; it was not changed and the acceptance log scan specifically verifies full issued API-key secrets are absent.

Deployment is not performed: restart/deploy the updated backend to apply migration 014, and serve the updated frontend. New logins and refresh rotations take the current duration settings; existing finite tokens without `sid` remain stateless until their original expiry, and old sessions retain their previous absolute expiry with no newly imposed idle limit. Unlimited-to-finite policy invalidation remains the existing explicit invalidation rule.

Only the three General session/token durations use this contract. Per-user duration overrides are stored but currently unused by issuance; they are not claimed as supported. OTP expiry/cooldown, trusted-device lifetime, replay grace and travel windows retain their separate security policy contracts. Counts/thresholds do not gain unlimited semantics.

Collection purges take broad document-store table write locks to protect against current SDK writers that bypass collection services. Reads continue, but concurrent writes across projects may wait. Lock waits are bounded at 5 seconds and each purge statement at 60 seconds; failure rolls back and returns an error. Very large purges may require retry after timeout. Existing collection rules/index definitions are retained; documents, revision history and collection metadata are removed. The existing SDK collection soft-delete contract is unchanged.

Other browser engines, physical-device clipboard permission prompts, production infrastructure and unrelated opt-in service integration suites were not verified. These do not replace the direct local end-to-end evidence above.
