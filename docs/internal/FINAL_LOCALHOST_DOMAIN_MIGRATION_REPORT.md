# Production localhost endpoint review

**5 November 2026 (EAT) · Endpoint corrections verified locally. Full requested sign-off remains open.** Scope is the maintained frontend, Go route/configuration and examples, customer docs, both SDKs, test/acceptance clients and product-facing deployment templates. This pass made no VPS or database changes. Both SDKs remain at 0.5.1 and unpublished.

## Changes and route checks

- `frontend/src/services/api.ts`: blank production configuration falls back to `https://api.superso.live/api/v1`. Explicit URL overrides and the localhost development fallback remain available. The AI, Database and Realtime views continue using the configured API origin for their snippets.
- `docs/auth.md`, `docs/database.md`, `docs/realtime.md`: generic hosted examples use HTTPS or WSS. Explicit development sections retain local examples. Google and Facebook callback paths are registered but handlers return HTTP 501, as now documented.
- `docs/storage.md`: removed a stale CDN example. The relative signed URL emitted by the existing server is documented as such, including the missing dedicated token-download handler.
- `supersosdk/src/config/SupersoConfig.ts` uses the canonical example. `supersosdk/CHANGELOG.md` replaces the old host with the registered breakout room route. No Web SDK runtime or Flutter SDK source change was needed.

The reviewers checked the dashboard/Super Admin route group `/api/v1`; SDK routes for auth/users, database, storage, notifications, Stripe/payment, AI and Media; WS `/v1/realtime` and `/v1/media/signal`; and the existing analytics and API-key dashboard route families. AI chat and database query are POST endpoints. The final host scan found the public HTTP canonical hostname only in explicit redirect probes and historical evidence. Provider destinations, customer callbacks, IPv4 rules, URL schemes and XML namespaces are separate from Superso API origins.

## Verification

| Area | Status | Observed evidence |
|---|---|---|
| Frontend and Go, A1 and A2 | PASS for endpoint scope | `npm run build` and independent Chrome fixture verified actual AI clipboard, Database cURL clipboard and Realtime endpoint across five builds: configured production, blank-config production, explicit localhost, development env, and custom prefixed HTTPS. `go test -count=1 -p 1 ./...` reported 19 packages OK and `go vet ./...` exited 0. |
| Web, B1 and B2 | PASS | Isolated `npm ci --ignore-scripts`, `npm run typecheck`, `npm test` (175 passed, zero skipped/failed), `npm run build`, and `npm pack --dry-run --json --ignore-scripts` (703 files, 1,456,621 bytes unpacked) passed. The manager independently installed the packed tarball in a new browser consumer. All eight modules instantiated and Auth resolved canonical, local and custom prefixed URLs. |
| Flutter functional tests and packaging | PASS | `flutter test --no-pub --reporter expanded` reported 225 passed. `dart pub publish --dry-run` in the clean release snapshot reported 178 KB and zero warnings. No upload was performed. The unchanged example source compiled using temporary Web platform scaffolding with the canonical and custom `--dart-define=SUPERSO_API_BASE_URL` values present in the respective JS outputs. |
| Flutter analysis and whole-tree formatting | FAIL, baseline | `flutter analyze --no-pub` exited nonzero on 81 informational lints, matching the original 0.5.0 report. `dart format --output=none --set-exit-if-changed lib test example/lib` flagged six pre-existing Media and test files. No formatting churn was introduced. The existing example directory has no Web platform scaffolding, so direct Web build failed before the successful temporary scaffold check. |
| Registered route behavior outside URL cleanup | FAIL/unsupported | The relative signed-token download path is emitted by Storage but has no dedicated registered handler. Google/Facebook handlers are registered stubs and WaafiPay webhooks are unregistered. Two legacy Notification helper routes lack registration and the helper is not imported by the dashboard. These are route implementation issues, separate from the hostname changes. |
| Public or provider live calls | NOT TESTED | This run is limited to source/configuration, local fixtures and packages. |

Root Git has no committed HEAD. The frontend/Go reviewer compared the implementation to the preserved pre-edit files. The Flutter reviewer could inspect its nested Git diff. No existing user changes were reverted.

## Remaining match index

The final search covered maintained source, docs, examples, templates and acceptance harnesses. The index lists filenames and line numbers without copying secrets or raw fixture values. Private env files were excluded from content output. The public Vite production config was verified independently. PostgreSQL and private proxy loopback settings were preserved.

### Allowed-host validation

- `backend/internal/modules/apikey/policy/policy.go` lines 178, 182, 199, 211, 223
- `frontend/src/components/api-keys/apiKeyForm.ts` lines 45

### Explicit local development config or examples

- `backend/cmd/api/cors.go` lines 17
- `docs/auth.md` lines 4, 106, 3219
- `docs/database.md` lines 4, 483, 3917
- `docs/realtime.md` lines 4, 5, 7, 106, 236, 237, 238, 2103, 2300, 2336, 2397, 2445, 2489, 2569, 2659, 2872, 2873, 3045
- `frontend/src/services/api.ts` lines 13
- `superso_flutter_sdk/README.md` lines 61, 62
- `superso_flutter_sdk/example/lib/main.dart` lines 9
- `supersosdk/README.md` lines 30, 34

### ICE loopback and local transport

- `backend/internal/modules/media/engine/sfu.go` lines 139
- `docs/media.md` lines 1724

### Internal documentation, generator text or historical evidence

- `docs/internal/ADMIN_CONTROLLED_DEVELOPER_ACCESS_REPORT.md` lines 30
- `docs/internal/API_KEYS_AND_PROJECT_LIFECYCLE.md` lines 30
- `docs/internal/DATABASE_MIGRATION_REPORT.md` lines 17
- `docs/internal/DEVELOPER_LOGIN_ACCESS_REPORT.md` lines 5
- `docs/internal/DOMAIN_HTTPS_REPORT.md` lines 10, 22, 38
- `docs/internal/FLUTTER_SDK_0.5.1_RELEASE_REPORT.md` lines 16
- `docs/internal/FRONTEND_URL_MIGRATION_REPORT.md` lines 3, 7, 11
- `docs/internal/INDEPENDENT_PRODUCTION_ACCEPTANCE_REPORT.md` lines 8, 34, 38, 39, 53, 54, 55, 68
- `docs/internal/MEDIA_ENGINE_FABLE5_FINAL_REPORT.md` lines 91, 92
- `docs/internal/MEDIA_ENGINE_FINAL_100_PERCENT_COMPLETION_AUDIT.md` lines 216
- `docs/internal/PRODUCTION_DEPLOYMENT_FINAL_REPORT.md` lines 39, 55, 68
- `docs/internal/PRODUCTION_URL_AUDIT.md` lines 5
- `docs/internal/VPS_SECURITY_BACKUP_REPORT.md` lines 11
- `docs/internal/WEB_SDK_0.5.1_RELEASE_REPORT.md` lines 9, 16, 39
- `docs/internal/tools/media/media_doc_tail.md` lines 103

### Internal loopback, PostgreSQL or ingress probe

- `deploy/production/api.env.example` lines 5, 10
- `deploy/production/api.superso.live.conf.example` lines 60
- `deploy/production/ingress/install-maintenance.sh` lines 69
- `deploy/production/rehearse-restore.sh` lines 21, 31

### Provider-specific endpoint

- `backend/internal/modules/ai/client/client.go` lines 608
- `backend/pkg/geo/locator.go` lines 48
- `frontend/src/pages/projects/ai/AIProviders.tsx` lines 248

### SVG namespace

- `frontend/public/favicon.svg` lines 1
- `frontend/public/icons.svg` lines 1
- `frontend/src/assets/react.svg` lines 1
- `frontend/src/assets/vite.svg` lines 1
- `frontend/src/components/projects/CreateProjectModal.tsx` lines 366
- `frontend/src/components/projects/EditProjectModal.tsx` lines 298

### Test harness, fixture or test evidence

- `acceptance/admin-access/browser.cjs` lines 6
- `acceptance/admin-access/run.sh` lines 37, 41, 53, 58
- `acceptance/analytics/.run/diagnose.txt` lines 25, 26
- `acceptance/analytics/diagnose_api.command` lines 2, 26
- `acceptance/api-key-copy/browser.cjs` lines 7, 8
- `acceptance/api-key-copy/run.sh` lines 38, 42, 45
- `acceptance/auth/.run/auth-expiry-20261012-221106.txt` lines 1
- `acceptance/auth/run_sdk_lifecycle.sh` lines 31, 32, 36
- `acceptance/auth/sdk_token_lifecycle.cjs` lines 9
- `acceptance/focused-tasks/browser.cjs` lines 9, 10
- `acceptance/focused-tasks/run.sh` lines 39, 43, 46
- `acceptance/media/PHYSICAL_ACCEPTANCE_COMPLETION_REPORT.md` lines 48, 343, 468
- `acceptance/media/README.md` lines 25, 38, 41, 47
- `acceptance/media/evidence/run2/backend.log` lines 70, 71
- `acceptance/media/evidence/run3/backend.log` lines 70, 71
- `acceptance/media/flutter_participant/lib/main.dart` lines 26
- `acceptance/media/preflight.sh` lines 31
- `acceptance/media/run_acceptance.command` lines 31, 33, 34
- `acceptance/media/start.sh` lines 18, 23, 27
- `acceptance/media/web-participant/index.html` lines 22
- `backend/cmd/api/cors_test.go` lines 25
- `backend/internal/modules/analytics/tests/analytics_test.go` lines 108, 113
- `backend/internal/modules/apikey/policy/policy_test.go` lines 72, 78, 87, 103, 107, 116, 160
- `backend/internal/modules/apikey/tests/lifecycle_test.go` lines 65, 111, 116, 184, 186, 451, 482
- `backend/internal/modules/extauth/tests/token_expiry_test.go` lines 150, 155
- `backend/internal/modules/media/engine/sdpdir_test.go` lines 89, 90
- `backend/internal/modules/media/tests/harness_test.go` lines 65, 220, 229
- `backend/internal/modules/media/tests/webrtc_e2e_test.go` lines 74
- `frontend/tests/admin-access/ui/run_ui_tests.mjs` lines 38
- `frontend/tests/analytics/ui/run_ui_tests.mjs` lines 43
- `frontend/tests/api-keys/apiKeyForm.test.ts` lines 23, 24, 30, 33
- `frontend/tests/api-keys/ui/run_ui_tests.mjs` lines 38
- `frontend/tests/database/ui/run_ui_tests.mjs` lines 43

### WebSocket scheme handling or raw-socket documentation

- `superso_flutter_sdk/lib/src/realtime/realtime_module.dart` lines 203
- `supersosdk/src/realtime/connection.ts` lines 19, 211
- `supersosdk/src/realtime/realtime.ts` lines 16

## Independent review and reconciliation

- **A2 PASS for endpoint configuration and presentation.** Compared preserved frontend/doc baselines, checked Go registrations, reran Go tests and vet, and verified five frontend configurations in Chrome. Found that an explicitly local Realtime guide had been converted and OAuth behavior could be overstated. A1 restored the local guide and documented the 501 handlers. A2 rechecked both.
- **B2 PASS for the active Web SDK.** Independently rebuilt the isolated package, reran all 175 tests, inspected 703 package files and verified a clean Chrome consumer. The one packaged localhost occurrence is explicit development guidance.
- **C2 PASS for Flutter endpoint configuration.** Independently checked nested Git diff and Go route correspondence and reran all 225 tests. Confirmed the analyzer and format failures predate this pass. They remain nonzero and are disclosed above.

The audit found 166 matching lines in 76 files under the stated exclusions. The three reviewers agreed on endpoint configuration and classification. The strict all-checks gate remains open because the baseline Flutter checks are nonzero and the Storage token URL lacks a corresponding download handler. Addressing those requires scope beyond production-hostname cleanup. Production deployment remains a separate task.
