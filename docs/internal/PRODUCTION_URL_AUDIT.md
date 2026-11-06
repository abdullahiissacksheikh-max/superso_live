# Production URL audit

| Surface | Production address or derivation | Retained address classes |
|---|---|---|
| Dashboard and Super Admin | `https://api.superso.live`, dashboard REST at `/api/v1` | `frontend/src/services/api.ts` localhost fallback is for development. Project and API-key form strings are validation/examples. |
| SDK REST | `https://api.superso.live/v1`, passed by the consumer | Local/custom endpoint examples and mocks remain supported. The SDKs continue to require caller configuration. |
| Realtime | `wss://api.superso.live/v1/realtime` | Existing HTTP-to-WS conversion supports local HTTP and custom deployments. |
| Media | `wss://api.superso.live/v1/media/signal`, dashboard Media SSE under `/api/v1` | Loopback ICE and WebRTC harness values are local/test. Public UDP follows server configuration. |
| Go and PostgreSQL | Nginx proxies privately to 8080, database uses loopback 5432 | Local CORS entries, private bind and policy CIDRs, and local configuration remain intact. |
| Third-party providers | Existing provider URLs and configured callbacks | Cloudinary upload, AI provider URLs including Ollama's local example, and payment/notification URLs remain provider-specific. Validate real callback and integration settings after migration. |

The index below lists matches by file and line. It omits URL values to avoid copying credentials from source or fixtures into reports. The production configuration, SDK examples and documentation were the only product endpoint edits. Existing dev, test and custom endpoints retain their behavior.

## Backend URLs, runtime configuration and validation

- `backend/cmd/api/cors.go` lines 17
- `backend/internal/config/config.go` lines 59
- `backend/internal/modules/apikey/policy/policy.go` lines 178, 182, 199, 211, 223, 239, 253

## Documentation, examples and assets

- `frontend/src/assets/react.svg` lines 1
- `frontend/src/assets/vite.svg` lines 1
- `superso_flutter_sdk/README.md` lines 54, 61, 62
- `superso_flutter_sdk/example/lib/main.dart` lines 9, 16
- `supersosdk/README.md` lines 19, 30, 34

## Frontend development defaults or input examples

- `frontend/src/components/api-keys/CreateApiKeyModal.tsx` lines 227
- `frontend/src/components/api-keys/EditApiKeyModal.tsx` lines 205
- `frontend/src/components/api-keys/apiKeyForm.ts` lines 13, 45, 78, 80
- `frontend/src/components/projects/CreateProjectModal.tsx` lines 366
- `frontend/src/components/projects/EditProjectModal.tsx` lines 298
- `frontend/src/services/api.ts` lines 12

## Frontend production configuration

- `frontend/.env.production` lines 2

## Media and signaling

- `backend/internal/modules/media/engine/sfu.go` lines 139

## Other browser URLs, examples and assets

- `frontend/src/pages/projects/ProjectSettings.tsx` lines 151
- `frontend/src/pages/projects/auth/AuthSettings.tsx` lines 296, 1058
- `frontend/src/pages/projects/auth/AuthTemplates.tsx` lines 36
- `frontend/src/pages/projects/database/DatabaseQuery.tsx` lines 114
- `frontend/src/pages/projects/storage/StorageProviders.tsx` lines 210
- `frontend/src/pages/projects/storage/StorageSettings.tsx` lines 122

## Provider integration and callback

- `backend/internal/modules/ai/client/client.go` lines 222, 299, 391, 486, 520, 554, 562, 608
- `backend/internal/modules/notification/provider/email/email.go` lines 21
- `backend/internal/modules/notification/provider/push/push.go` lines 31, 32, 42
- `backend/internal/modules/notification/provider/sms/sms.go` lines 22
- `backend/internal/modules/notification/service/notification_service.go` lines 220, 245, 1108, 1109, 1190
- `backend/internal/modules/payment/service/payment_service.go` lines 121, 123
- `backend/internal/modules/storage/provider/cloudinary/cloudinary.go` lines 25, 298, 327, 386
- `frontend/src/pages/projects/ai/AIProviders.tsx` lines 248
- `frontend/src/pages/projects/notification/NotificationChannels.tsx` lines 225
- `frontend/src/pages/projects/notification/NotificationSchedules.tsx` lines 511
- `frontend/src/pages/projects/notification/NotificationSend.tsx` lines 338, 360
- `frontend/src/pages/projects/notification/NotificationTemplates.tsx` lines 478
- `frontend/src/pages/projects/payment/PaymentGateways.tsx` lines 375
- `frontend/src/sdk/notification.sdk.ts` lines 9, 691
- `frontend/src/utils/cloudinary.ts` lines 21

## Realtime and WebSocket

- `backend/internal/modules/realtime/handler/websocket_handler.go` lines 21
- `frontend/src/pages/projects/realtime/RealtimeConnections.tsx` lines 229
- `superso_flutter_sdk/lib/src/realtime/realtime_module.dart` lines 203
- `supersosdk/src/realtime/connection.ts` lines 19, 211
- `supersosdk/src/realtime/realtime.ts` lines 16
- `supersosdk/src/storage/realtime.ts` lines 108

## SDK custom endpoints and protocol handling

- `superso_flutter_sdk/lib/src/config/superso_config.dart` lines 217
- `superso_flutter_sdk/lib/superso_flutter_sdk.dart` lines 12, 77
- `supersosdk/src/config/SupersoConfig.ts` lines 10

## Tests, fixtures and harnesses

- `acceptance/admin-access/QA_REPORT.md` lines 11
- `acceptance/admin-access/browser.cjs` lines 6, 10, 109, 110, 111, 142
- `acceptance/admin-access/run.sh` lines 6, 14, 21, 28, 37, 41, 53, 58
- `acceptance/analytics/diagnose_api.command` lines 2, 11, 12, 13, 26, 29
- `acceptance/analytics/restart_api.command` lines 3, 12, 19, 24, 25
- `acceptance/api-key-copy/browser.cjs` lines 7, 8, 13, 138
- `acceptance/api-key-copy/run.sh` lines 6, 14, 21, 32, 38, 42, 45
- `acceptance/auth/run_sdk_lifecycle.sh` lines 31, 32, 36
- `acceptance/auth/sdk_token_lifecycle.cjs` lines 9
- `acceptance/focused-tasks/browser.cjs` lines 9, 10, 15
- `acceptance/focused-tasks/run.sh` lines 7, 15, 22, 33, 39, 43, 46
- `acceptance/media/PHYSICAL_ACCEPTANCE_COMPLETION_REPORT.md` lines 42, 48, 343, 468
- `acceptance/media/README.md` lines 12, 14, 25, 38, 41, 47, 134
- `acceptance/media/flutter_participant/analysis_options.yaml` lines 5, 16, 28
- `acceptance/media/flutter_participant/lib/main.dart` lines 26
- `acceptance/media/lib.sh` lines 12, 13, 14
- `acceptance/media/preflight.sh` lines 31
- `acceptance/media/run_acceptance.command` lines 31, 33, 34
- `acceptance/media/start.sh` lines 18, 23, 27
- `acceptance/media/web-participant/index.html` lines 22
- `acceptance/media/web-participant/vite.config.mjs` lines 18, 19
- `backend/cmd/api/cors_test.go` lines 25
- `backend/internal/modules/admin/handler/owner_setup_test.go` lines 50
- `backend/internal/modules/analytics/tests/analytics_test.go` lines 54, 108, 113, 180, 184, 188, 197, 208
- `backend/internal/modules/apikey/policy/policy_test.go` lines 52, 54, 55, 56, 57, 58, 59, 72, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 103, 107, 116, 124, 128, 137, 160, 161, 165
- `backend/internal/modules/apikey/tests/lifecycle_test.go` lines 65, 111, 116, 184, 186, 414, 423, 424, 425, 426, 427, 428, 436, 443, 451, 452, 453, 464, 469, 472, 479, 482, 755
- `backend/internal/modules/extauth/tests/token_expiry_test.go` lines 150, 155
- `backend/internal/modules/media/engine/engine_test.go` lines 40
- `backend/internal/modules/media/engine/sdpdir_test.go` lines 89, 90
- `backend/internal/modules/media/tests/harness_test.go` lines 65, 220, 229
- `backend/internal/modules/media/tests/webrtc_e2e_test.go` lines 74


## SDK package entrypoint, tests and release docs

- `supersosdk/index.ts` lines 25
- `superso_flutter_sdk/CHANGELOG.md` lines 8
- `supersosdk/CHANGELOG.md` lines 7, 705
- `supersosdk/tests/helpers.ts` lines 5
- `superso_flutter_sdk/test/media_test.dart` lines 20, 25
- `superso_flutter_sdk/test/superso_test.dart` lines 13, 18, 56, 57, 61, 63, 65
- `superso_flutter_sdk/test/modules_test.dart` lines 20, 25, 115, 130, 516, 517

## 5 November 2026 dashboard integration examples

The AI Gateway settings previously built the external URL from the dashboard hostname and dropped the port. The database cURL preview used a placeholder host, and Realtime Connections showed an abbreviated WebSocket host. All three now derive their SDK URLs from the dashboard API configuration. The configured dashboard `/api/v1` suffix is replaced by `/v1`. Custom ports and path prefixes are retained. Realtime uses WSS for HTTPS and WS for HTTP. The displayed credential remains a placeholder.

Verified Go route registration for POST `/v1/ai/chat`, POST `/v1/database/query`, and WebSocket `/v1/realtime`. Media signaling remains `/v1/media/signal`. Current Auth, Database, Realtime, Media, Storage, Notifications, and WaafiPay docs use the canonical host in hosted examples. Media documentation generator inputs also use the canonical host. Retained the Ollama provider placeholder, test and dev URLs, self-hosted configuration and SDK changelog history. SDK runtime APIs still take explicit caller-supplied base URLs.

## Second review on 5 November 2026

The host census considered 1,041 candidate files across frontend, Go, deploy, docs, both SDKs, acceptance and Media source. It excluded dependency trees, generated builds, Git metadata and private environment files. The existing Vite React app is the only production React package. The Flutter example and acceptance participant are test/consumer surfaces. Production environment fields were checked by name and purpose without exposing values.

| Route family | Go registration or transport | Audit disposition |
|---|---|---|
| Dashboard, admin, project management, API keys and settings | `backend/cmd/api/main.go` groups under `/api/v1` | Same HTTPS origin and browser-session model. |
| End-user auth and users | `extauth/routes/extauth_routes.go`, `/v1/auth`, `/v1/users` | Configured SDK base. Customer callback and allowed-origin examples are external. |
| Database and Storage | `database/sdk/routes`, `storage/sdk/routes`, `/v1/database`, `/v1/storage` | Dashboard snippets use canonical configured host. Provider URLs and signed-URL fixtures remain separate. |
| Realtime and Media | `realtime/sdk/routes`, `media/api/routes.go`, `/v1/realtime`, `/v1/media/signal` | WSS examples use canonical host. ICE is separately configured and needs live testing. |
| Notifications | `notification/sdk/routes`, `/v1/notifications` | Corrected the legacy dashboard helper's constructor examples. It appends the full versioned path. |
| Payments | `payment/sdk/routes`, `stripe/sdk/routes`, `/v1/payment`, `/v1/stripe` | Corrected hosted Stripe and WaafiPay examples. WaafiPay incoming and management webhook paths are unregistered and no longer presented as active. Third-party sandbox hosts stay intact. |
| AI Gateway | `ai/sdk/routes/sdk_routes.go`, POST `/v1/ai/chat` | Corrected hosted cURL and language examples. Ollama loopback is an intentional provider placeholder. |

Retained HTTP redirect probes, test fixtures, self-hosted URLs, callback examples and the historical SDK changelog. A scan found no active occurrence of the replaced Superso API example hosts. The older, currently unused dashboard Notification helper still includes two pre-existing calls with no matching Go registration, `POST /v1/notifications/templates/:slug/render` and `GET /v1/notifications/settings`. They are outside the official SDKs and changing them would require an API-contract decision. They were not counted as working.
