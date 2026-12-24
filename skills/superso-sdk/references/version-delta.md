# Exact published 0.7.0 → 0.8.0 delta

Both inputs are published npm distributions (0.8.0: `supersosdk-0.8.0.tgz`, SHA-256 `14d76620affbbdcfd5c8352b3634d6a5a11d232d7b7d43ad286c29c947208e9d`, SHA-1 `d01b234071aa46a250100d0701994bf21369ed23` equal to the registry shasum, registry integrity `sha512-swYUij7F…`, gitHead `9f61733808f331c2e43834ba09947dfca502cb3d`). The [changed-file inventory](../inventories/version-diff.json) records SHA-256 before/after for all 120 differing paths: 64 modified and 56 added; none removed; 717 → 773 files. Changes are in `dist/src/media/`, `dist/src/storage/` (`chunked`, `file` and their types), new `dist/src/functions/` and `dist/src/management/`, `dist/management.*`, `dist/index.*`, `dist/src/client/HttpClient.*`, README, CHANGELOG and package.json. Auth, database, realtime, notification, payment and AI sources are byte-identical to 0.7.0. See [migration](migration-0.8.0.md).

| Change | Published evidence | Integration consequence |
|---|---|---|
| `storage.uploads.putPart/complete/abort` | `storage/chunked.*`, `interfaces.d.ts` (`IResumableUploadModule`) | `PUT /storage/uploads/:id/parts/:index`, `POST /storage/uploads/:id/complete`, `DELETE /storage/uploads/:id` |
| `storage.file.createToken` | `storage/file.*`, `requests.d.ts` (`CreateTokenOptions`) | `POST /storage/files/:id/tokens` (`storage.manage` policy) |
| Storage types | `storage/{types,responses}.d.ts` | `StorageActionResult` is `{ deleted: true }`; `StorageFile.cdn_url` optional |
| `functions.*` (5 methods, NOT available on superso.live) | new `functions/*`, `index.d.ts` (`Superso.functions`) | `POST /functions/:id/invoke`, `GET /functions/executions/:id[/result]`, `POST /functions/executions/:id/cancel`; see [functions](functions.md) |
| `supersosdk/management` (trusted tooling) | new `dist/management.*`, `management/*`, package `exports` | Not re-exported by the root; see [management](management.md) |
| Media additions (NOT available on superso.live) | `media/*` incl. new `ai`, `e2ee`, `e2ee-crypto`, `rtmp`, `sip` | 38 new media verb/path routes; 28 new room event names; TypeScript narrowing of `CreateJobRequest` / `IssueViewerLeaseRequest` |
| Transport | `client/HttpClient.js` | Caller abort forwarded in every runtime; timeout covers body read; Functions routes bind status to receipt kind |

Root declaration names 799 → 852 (53 added: 42 media, 9 functions, 2 storage: `CreateTokenOptions`, `IResumableUploadModule`; none removed); runtime names 291 → 299; type names 509 → 554; deep-only 8 → 87 (management subpath). Own public class callable/accessor declarations 741 → 835 (567 → 655 methods, 161 → 167 constructors, 13 accessors); root functions 103 → 104 (`verifyMediaMembership`); public callable entries 873 → 968. HTTP call sites 213 → 255, dispatch rows 261 → 307, unique verb/path templates 256 → 301.

## Historical: published 0.6.0 → 0.7.0 delta

Both inputs are published npm distributions (0.7.0: `supersosdk-0.7.0.tgz`, SHA-256 `e3b6ab33d88fcbbcbee96b85a4b874fe4fd99f506508ce35ac50db105e7e843e`, registry integrity `sha512-IZDml1JF…`, gitHead `395ee80cb61c3e909e03196db0f4270d29fd8445`). The [changed-file inventory](../inventories/version-diff.json) records SHA-256 before/after for all 43 differing paths: 39 modified and 4 added (`dist/src/notification/channels.{js,d.ts,js.map,d.ts.map}`); none removed; 713 → 717 files. Changes are confined to `dist/src/notification/`, README, CHANGELOG and package.json; auth, database, realtime, media, storage, payment and AI sources are byte-identical to 0.6.0. See [migration](migration-0.7.0.md).

| Change | Published evidence | Integration consequence |
|---|---|---|
| `notification.queue.retry(id)` | `notification/queue.{js,d.ts}` | `POST /notifications/queue/:id/retry` |
| `preferences.categories(userId?)`, `.languages()`, `.preview(request?)` | `notification/preferences.*`, `types.d.ts`, `responses.d.ts` | `GET /preferences/categories`, `GET /preferences/languages`, `POST /preferences/preview` |
| `getEventTemplates(id)`, `testEvent(id, request)` (aliases `events.templates`, `events.test`) | `notification/{events,notification,requests,responses}.*` | `GET /events/:id/templates`, `POST /events/:id/test` (real delivery unless `dry_run: true`) |
| `notification.channels.list()/get(channel)` | new `notification/channels.*`, `index.d.ts`, `interfaces.d.ts` | `GET /channels`, `GET /channels/:channel`; `NotificationChannelsModule` / `INotificationChannelsModule` |
| Optional `user_id` | `notification/{preferences,devices,client,requests}.*`, `withOptionalUserId` | Sent only when given; `preferences.get/update/reset` and `devices.register/list` take optional arguments |
| Earlier `deviceId` validation | `notification/devices.js` | `ValidationError` before any request |

Root declaration names 789 → 799 (added `NotificationChannelsModule`, `INotificationChannelsModule`, `ChannelDetail`, `EventTemplatesResult`, `EventTestRequest`, `LanguageOption`, `PreferenceCategory`, `PreferencePreviewRequest`, `PreferencePreviewResult`, `withOptionalUserId`; none removed); runtime names 289 → 291; type names 501 → 509; deep-only 8. Own public class callable/accessor declarations 730 → 741 (557 → 567 methods, 160 → 161 constructors, 13 accessors); root functions 102 → 103; public callable entries 861 → 873. HTTP call sites 205 → 213, dispatch rows 253 → 261, unique verb/path templates 248 → 256. Four backend compatibility alias routes are intentionally not in the SDK (`PUT /events/:id`, `PUT /events/:id/templates`, `GET /inbox/users/:id`, `GET /preferences/users/:id`).

## Historical: published 0.5.4 → 0.6.0 delta

Both inputs are published npm distributions (0.6.0: `supersosdk-0.6.0.tgz`, SHA-256 `0c5163646480f2b75f174717fe78b8377d2b79592dd8570336b4c7e5510b2db6`, registry integrity `sha512-BqHsHNe/…`, gitHead `03c3b2d`). The [changed-file inventory](../inventories/version-diff.json) records SHA-256 before/after for all 67 differing paths: 59 modified, 4 added (`dist/src/auth/devices.{js,d.ts,js.map,d.ts.map}`) and 4 removed (`dist/src/notification/logs.*`); 713 files in both. Database, realtime and media sources are byte-identical to 0.5.4. Requires a backend with ARCH-08 (authorization layer). See [migration](migration-0.6.0.md) and the [authorization model](authorization.md).

| Change | Published evidence | Integration consequence |
|---|---|---|
| Strict versioned base URL (breaking) | `config/SupersoConfig.{js,d.ts}` | Unversioned base throws `ConfigurationError`; payment-only `/v1` compatibility removed; `allowUnversionedBaseUrl` proxy opt-out |
| Removed queue/logs methods (breaking) | `notification/{queue,notification,interfaces,index}.*`, `logs.*` removed | `queue.get/statistics/worker/history`, `notification.logs()`, `LogsModule`, `ILogsModule` gone |
| Typed authorization errors (breaking for `err.name`) | `errors/SupersoError.{js,d.ts}`; ai/notification/payment/storage `errors.js` | `PolicyDeniedError`, `TrustedKeyRequiredError`, `UserTokenRequiredError`, `AuthorizationErrorCodes`, `isAuthorizationPolicyError`; passed through module wrappers |
| `auth.users.create` | `auth/user.{js,d.ts}`, `auth/types.d.ts` (`CreateUserRequest`) | `POST /users`; signed-in app admin with `users.create` policy or trusted server key |
| `auth.devices` | `auth/devices.*`, `auth/{auth,index,interfaces}.*`, `AuthDevice` | `GET /auth/devices`, `POST`/`DELETE /auth/devices/:id/trust` |
| Inbox owner from token | `notification/{inbox,requests,interfaces}.*` | `readAll/archiveAll/deleteAll(userId?)`; `InboxUserScopedRequest.user_id` optional |
| users.* documentation | `auth/user.d.ts` | users:admin-only guidance replaced by policy-or-trusted-key |

Root declaration names 781 → 789 (`AuthDevicesModule`, `AuthDevice`, `CreateUserRequest`, `IAuthDevicesModule`, `PolicyDeniedError`, `TrustedKeyRequiredError`, `UserTokenRequiredError`, `AuthorizationErrorCodes`, `AuthorizationErrorCode`, `isAuthorizationPolicyError` added; `LogsModule`, `ILogsModule` removed); runtime names 284 → 289; type names 498 → 501; deep-only 8. Own public class callable/accessor declarations 728 → 730 (559 → 557 methods, 157 → 160 constructors, 12 → 13 accessors); root functions 101 → 102; public callable entries 858 → 861. HTTP call sites 201 → 205, dispatch rows 249 → 253, unique verb/path templates 244 → 248 (`POST /users`, `GET /auth/devices`, `POST`/`DELETE /auth/devices/:id/trust`). Package-root names removed: `LogsModule`, `ILogsModule` only.

## Historical: published 0.5.3 → 0.5.4 delta

Both inputs are published npm distributions (0.5.4: `supersosdk-0.5.4.tgz`, SHA-256 `789d6fd3453b43562c35c6bba60cc4cf6c131cce26244227a969b65510fb7fca`, registry integrity `sha512-c5eJM+xY…`, gitHead `01c3c63`). The changed-file inventory recorded SHA-256 before/after for all 56 differing paths (retained in the 0.5.4 skill archive): 52 modified and 4 added (`dist/src/payment/options.{js,d.ts,js.map,d.ts.map}`); none removed (709 → 713 files). Changes are confined to `dist/src/payment/`, README, CHANGELOG and package.json. Auth, database, realtime, media, storage, notification and AI sources are byte-identical to 0.5.3. Requires a backend with ARCH-07 for the new behavior; an older backend ignores the new fields and header.

| Change | Published evidence | Integration consequence |
|---|---|---|
| Trusted order amount | `requests.d.ts` (`OrderReference`), `purchase.js`, `preauthorize.js`, `hpp.js`, `payment-intents.js`, `options.js` (`orderWire`) | `order: { collection, docId }` → `order: { collection, doc_id }` on purchase, preauthorize, HPP purchase and Stripe PaymentIntent create; `amount`/`amountMinor` optional when `order` is given (types now `amount?: number`: strict code reading these fields needs a check) |
| Idempotency header | `types.d.ts` (`CallOptions.idempotencyKey`), `options.js` (`paymentRequestOptions`), every payment/Stripe POST | `Idempotency-Key` sent when supplied; Stripe `refunds.create` always sends one (new random key per call when none is given) |
| Replay flag | `responses.{js,d.ts}` | `PaymentResult.idempotentReplay` from `idempotent_replay` |
| Error codes | `errors.{js,d.ts}` (`PaymentErrorCodes`) | Ten backend codes for `error.backendCode` |
| PurchaseError status | `errors.js` (`withPaymentErrors`) | 404/503 purchase failures keep their real status (was fixed 402) |
| Validation | `validators.js` (`requireAmountOrOrder`) | `ValidationError` when neither a positive amount nor a complete `order` is given |
| Server-only operations (backend) | 0.5.4 CHANGELOG; doc comments in `refunds.d.ts` | Refund, reversal, commit, cancel, Stripe capture/cancel/refund need a `payments:server` key (`403 TRUSTED_KEY_REQUIRED`); not enforced by the SDK |

Root declaration names increase 779 → 781 (`PaymentErrorCodes`, `OrderReference`); runtime names 283 → 284; type names 497 → 498. Deep-only declarations 6 → 8 (`orderWire`, `paymentRequestOptions`). Own public class callable/accessor declarations stay 728 and public callable entries stay 858 (`PaymentErrorCodes` is a constant). HTTP call sites (201), dispatch rows (249) and unique verb/path templates (244) are unchanged; only request options changed. No package-root name was removed.

## Historical: published 0.5.2 → 0.5.3 delta

Recorded for 0.5.3 (`supersosdk-0.5.3.tgz`, SHA-256 `5539caa106d859beb374c7fef9de59c1c64cc3c0aa19bc94f34678b1725fe0e2`, gitHead `7bcd397`): 114 differing paths, none added or removed (709 files); the changed-file inventory is retained in the 0.5.3 skill archive.

| Change | Published evidence | Integration consequence |
|---|---|---|
| Payment/Stripe paths relative to the versioned base | `dist/src/payment/*.js` | All 19 methods now request `<base>/payment/...` and `<base>/stripe/...`; with the canonical base `https://api.superso.live/v1` this is `/v1/payment/...` (0.5.2 produced `/v1/v1/...` and 404). One client for every module; no payment-only client |
| Base URL validation | `dist/src/config/SupersoConfig.{js,d.ts}`, new `normalizeBaseUrl`, `SupersoConfig.isVersioned` | Invalid base throws `ConfigurationError`; unversioned base logs a one-time deprecation warning (rejected in 0.6.0) and keeps 0.5.2 payment URLs |
| Id encoding | `dist/src/utils/url.{js,d.ts}` (`encodeSegment`, deep-only) and service modules | User, database, storage, notification, payment and presence ids percent-encoded; empty/`.`/`..` throw `ValidationError`. Nested collection paths are now one encoded segment |
| Dashboard-only notification methods | `dist/src/notification/{queue,logs,notification}.{js,d.ts}` | `queue.get/statistics/worker/history` and `logs()` reject with `UnsupportedOperationError` without a request; deprecated, removed in 0.6.0. Five HTTP call sites removed |
| Payment reference requirement | `dist/src/payment/validators.js` | `purchase`/`hpp.purchase` need `referenceId` or `invoiceId`; `preauthorize` needs `referenceId` |
| Error envelope | `dist/src/errors/SupersoError.{js,d.ts}` | `backendCode`/`retryAfterSeconds` read `error.code`/`error.retry_after`; new `requiredPermission` getter; new `ConfigurationError` and `UnsupportedOperationError` |
| Timeout with caller signal | `dist/src/client/HttpClient.js` | A caller `signal` no longer disables the timeout |
| Users administration | `dist/src/auth/user.js` | Only id encoding changed; `users:admin` guidance unchanged |

Root declaration names increase 776 → 779 (`ConfigurationError`, `UnsupportedOperationError`, `normalizeBaseUrl`); runtime names 280 → 283. Own public class callable/accessor declarations 724 → 728 (two constructors, `SupersoConfig.isVersioned`, `SupersoError.requiredPermission`). Public callable entries 853 → 858. Deep-only declarations 5 → 6 (`encodeSegment`). HTTP call sites 206 → 201, dispatch rows 254 → 249, unique normalized verb/path templates 248 → 244 (the four queue reads and their duplicate history row are gone; payment templates lose the `/v1` prefix). No package-root name was removed.

## Historical: published 0.5.1 → 0.5.2 delta

Both inputs are published npm distributions, not source checkouts. The 0.5.1 → 0.5.2 changed-file inventory recorded 39 differing paths (since replaced; the 0.5.2 skill archive retains it). Four new files are `dist/src/auth/pkce.{js,d.ts,js.map,d.ts.map}`; the remaining 35 paths are modified. All other distributed files are byte-identical. In particular, database, realtime, media, storage, notification, payment and AI implementations are unchanged; their reviewed prior guides and mocks are reused.

| Change | Published evidence | Integration consequence |
|---|---|---|
| Google/Facebook start + complete | `dist/src/auth/{google,facebook}.{js,d.ts}` | Four new POST routes; complete captures session tokens; no automatic retries |
| createPkcePair | `dist/src/auth/pkce.{js,d.ts}` and root/auth barrels | New package-root callable, Web Crypto S256 requirement |
| OAuth request/response types | `dist/src/auth/types.d.ts` | OAuthStartRequest, OAuthStartResponse, OAuthCompleteRequest; complete returns existing AuthSession |
| Optional custom metadata | `dist/src/auth/types.d.ts` | Registration, first-time phone login, profile update; optional response user/profile metadata |
| Optional user role | `dist/src/auth/types.d.ts` | Owner-managed profile label, never permission authority |
| Phone-only email linking | ChangeEmailRequest and email implementation comments | password optional in type; password accounts still require current password on server |
| Policy error metadata | `dist/src/errors/SupersoError.{js,d.ts}` | New inherited backendCode and retryAfterSeconds getters; no new automatic retry |
| Users administration | `dist/src/auth/user.{js,d.ts}` | Documentation requires users:admin plus action permission on trusted server; runtime routes unchanged |
| Composition comments/barrels | `dist/src/auth/{auth,index,interfaces}.{js,d.ts}` and root index | New exports and OAuth interface methods; no unrelated service implementation delta |
| README/CHANGELOG/package.json | exact distributed files | Package version 0.5.2; key-prefix examples updated; stale unpublished-candidate prose retained in artifact, corrected by registry evidence here |

Root declaration names increase 771 → 776: createPkcePair and four types (OAuthStartRequest, OAuthStartResponse, OAuthCompleteRequest, PkcePair). Runtime names increase 279 → 280. Own public class callable/accessor declarations increase 718 → 724: four OAuth methods plus two error getters. HTTP call sites increase 202 → 206; normalized concrete verb/path templates increase 244 → 248. No package-root declaration names were removed.

The [exact API catalog](api/index.md) and [HTTP catalog](endpoints.md) carry current locations; prose tables reused from the archive can have historical line numbers, as indicated in the auth guide. Previous audit results are explicitly historical; current local checks are described in [coverage](coverage.md).
