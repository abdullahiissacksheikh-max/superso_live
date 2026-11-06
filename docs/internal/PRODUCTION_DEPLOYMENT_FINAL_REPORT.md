# Production deployment status

**Production cutover BLOCKED. Local release preparation and inactive VPS staging PASS.** Evidence collected on 4 November 2026 (Africa/Nairobi).

| Check | Evidence |
|---|---|
| DNS and VPS | Public A record resolves to 13.140.213.128. Strict SSH works. PostgreSQL listens on loopback 5432. Public 80/443 probes timed out, exit 28 and HTTP 000. Nginx and Certbot are absent. Interactive sudo is required. |
| Release | Linux amd64 Go API and Vite dashboard are staged inactive. Local and VPS release archive SHA-256 matched. Go tests and vet passed, with 19 packages reporting `ok`. Vite production build passed. |
| Database | Synthetic restore passed schema, counts for 87 tables, sequence, migration and ownership checks. VPS PostgreSQL 18.6 client tools verified. Neon backup, authenticated target checks and production restore are pending. |
| Environment | Private VPS directory 0700 and API file 0600 verified. Operator has yet to enter the database password and existing signing/encryption material privately. No service uses this placeholder. |
| Local acceptance | Admin-access suite reported 25 groups passing. Browser API-key acceptance passed repeat copy, denied clipboard write, authorization, rotation and secret protection. Focused browser cases passed API-key clipboard, zero-duration settings and the 602-document recursive purge with sibling preservation. |
| SDKs | Browser package and Flutter package moved from 0.5.0 to 0.5.1 locally. Web 175 tests passed; Flutter 225 passed and pub dry run produced zero warnings in a clean disposable checkout. Neither was published. |
| Live acceptance | NOT TESTED. API, dashboard and database are inactive at this hostname. WSS, Media ICE, storage, notifications, payments, AI Gateway and external provider behavior remain unverified in production. |

Current VPS traffic is SSH on TCP 22 and local PostgreSQL on TCP 5432. Intended traffic after the gates pass is client → Nginx 443 → dashboard static files or Go API 8080 → PostgreSQL 5432. Nginx 80 serves ACME and HTTPS redirects. Media ICE UDP is a separate path and requires explicit network validation.

## Operator steps

1. Run the private interactive sudo command in [Domain and HTTPS](DOMAIN_HTTPS_REPORT.md). Confirm public HTTPS maintenance HTTP 503 with certificate verification result 0. Review ingress rollback there if checks fail.
2. Rotate the exposed Neon credential privately. Provision the new source access and an approved encrypted off-VPS backup destination. Approve the database migration explicitly after confirming the source and target. Enter the VPS database password and existing signing/encryption material privately. See [database migration](DATABASE_MIGRATION_REPORT.md) and [environment](PRODUCTION_ENVIRONMENT_REPORT.md).
3. After verified restore and separate cutover approval, activate the existing API and dashboard. Confirm the firewall protects 8080, verify authenticated database readiness, then run [independent acceptance](INDEPENDENT_PRODUCTION_ACCEPTANCE_REPORT.md). Use [deployment plan and rollback](PRODUCTION_DEPLOYMENT_PLAN.md) if any required check fails.
4. After successful acceptance, the operator publishes from `supersosdk/` with `npm publish --access public` and from `superso_flutter_sdk/` with `flutter pub publish`, using existing publisher accounts. Verify each registry reports 0.5.1 and test clean consumers. [Web SDK report](WEB_SDK_0.5.1_RELEASE_REPORT.md), [Flutter SDK report](FLUTTER_SDK_0.5.1_RELEASE_REPORT.md)

[Architecture](PRODUCTION_ARCHITECTURE_AUDIT.md) · [Infrastructure](INFRASTRUCTURE_DEPLOYMENT_REPORT.md) · [Security and backup](VPS_SECURITY_BACKUP_REPORT.md) · [Go API](GO_API_DEPLOYMENT_REPORT.md) · [Frontend](FRONTEND_URL_MIGRATION_REPORT.md) · [URL audit](PRODUCTION_URL_AUDIT.md)

## Execution continuation and independent verification

The manager coordinated Go release staging and static dashboard verification. Infrastructure/DNS/TLS independently rechecked services, listeners, privilege and the ingress bundle. The database specialist verified the target connection template and completed an encrypted synthetic restore on the VPS. Independent QA rechecked public ingress, stage integrity, runtime status, secret-file permissions, CORS and registry versions. The earlier Web and Flutter specialists' local tests remain the SDK evidence. No package was published.

| 2026-11-04 UTC | Environment and check | Status |
|---|---|---|
| 20:41 | Strict SSH and DNS A record | PASS. DNS points to 13.140.213.128 and strict key login works. |
| 20:41 | Public HTTP/HTTPS probes | FAIL. Curl exit 28 and HTTP 000. TCP 80 and 443 had no listener. No certificate or renewal test ran. |
| 20:41 | Privileged ingress and systemd setup | BLOCKED. `sudo -n -l` exit 1 and password required. Nginx, Certbot and Superso systemd units were absent. |
| 20:41 | Private runtime configuration | BLOCKED. File modes verified and placeholder remains. Existing signing/encryption material is also pending. |
| 20:42 | VPS PostgreSQL 18.6 encrypted synthetic restore | PASS, synthetic. 87 tables, 64 migration entries, schema, sequence state and ownership matched. [Database report](DATABASE_MIGRATION_REPORT.md) |
| 20:42 | Clean archive, Linux binary and VPS loopback dashboard | PASS, inactive staging. Archive and binary hashes matched, and index, JavaScript and CSS returned HTTP 200. [Go API evidence](GO_API_DEPLOYMENT_REPORT.md) |
| Pending | Real Neon backup, off-VPS copy, restore, cutover | BLOCKED. Rotated source access, destination and migration approval are pending. Cutover requires separate approval after validation. |
| Pending | API restart and readiness, browser cookies/CORS, realtime, Media ICE, storage, notifications, payment sandbox, AI Gateway and live SDK integration | NOT TESTED. Public application not running. External browser SDK tests also need the approved origin because the current CORS allowlist is localhost-only. |

Changes this continuation include the clean private VPS release archive and unpacked stage, post-cutover Nginx template default-host rejection and ACME handling, and updated deployment and specialist reports. Existing application source, local environment files, SDK code and package versions were preserved during this continuation.

Additional VPS loopback testing at 20:44–20:46 UTC used an extracted, uninstalled Ubuntu Nginx package and a disposable self-signed certificate. All three candidate vhosts passed isolated syntax checks. The maintenance vhost produced the expected redirect and HTTPS 503. The app vhost passed fixture REST/SSE routing, client-IP overwrite and SPA fallback. Both upgrade responses reached the client with status 101, but the fixture closed without exchanging frames. Public ingress, publicly trusted TLS, renewal and live application protocols remain unverified. [Fixture commands and limitations](DOMAIN_HTTPS_REPORT.md)

### 20:49 UTC continuation

Strict SSH at 20:49:42 UTC found Nginx, Certbot renewal and Superso API inactive. The password placeholder remained present and noninteractive sudo returned `sudo: a password is required`. Fresh public HTTP and HTTPS probes each timed out with exit 28 and HTTP 000. The real ingress and restore gates are still blocked. A read-only row-content fingerprint manifest was added and tested at 20:50:44 UTC, including a fixture proving that changed row data is detected even when row counts match. [Database manifest evidence](DATABASE_MIGRATION_REPORT.md)

## 5 November 2026 production domain and SDK continuation

**NOT COMPLETE.** The updated dashboard package is staged privately at `/home/deploy/.superso-release.ao3qpI/release-domain.tgz` with matching local and VPS SHA-256 `e3e98f7f8623f43290643296455dcf3d68f6e879b4d1f2e239ec296d9b57b7ba`. The release contains the previously verified Go executable and the newly compiled dashboard. It supersedes the earlier dashboard archive for activation after the gates pass. No service was activated.

| Requirement | Result |
|---|---|
| Dashboard display and copy | PASS in manager and independent Chrome fixture tests for the canonical production origin, localhost with port, and custom prefixed HTTPS. AI Gateway and Database Query copied the expected strings. Realtime showed the correct WS/WSS endpoint. |
| Endpoint docs and existing routes | PASS for audited examples. The frontend helper and the AI, Database and Realtime views changed. Hosted API examples and Media documentation generation inputs were updated. Go routes and SDK runtime interfaces were preserved. |
| Integrated tests | PASS. `go test -count=1 -p 1 ./...`, `go vet ./...`, Vite build, Web SDK typecheck/build/175 tests/package dry-run, and Flutter 225 tests. Independent reviewer re-ran the browser and Web SDK suites. Both SDKs remain 0.5.1 and unpublished. |
| Public ingress and TLS | FAIL probe, BLOCKED setup. At 00:03 EAT, Nginx, Certbot renewal and Superso API were inactive, and noninteractive sudo required a password. At 00:05 EAT, both external probes timed out with curl exit 28 and HTTP 000. |
| Real Neon migration, activation and live acceptance | BLOCKED. Private operator inputs and restore/cutover approvals are pending. The browser fixture did not exercise public provider traffic, public WebSockets, database authentication or ICE. |

[Frontend verification](FRONTEND_URL_MIGRATION_REPORT.md) · [Independent QA](INDEPENDENT_PRODUCTION_ACCEPTANCE_REPORT.md) · [Operator ingress runbook](DOMAIN_HTTPS_REPORT.md)

### Second endpoint and proxy review on 5 November 2026

**NOT COMPLETE.** Updated AI and payment docs, Notification constructor examples and the Go Realtime route comment. The WaafiPay guide now identifies webhook paths that the Go router does not implement. No service or SDK runtime code changed. The rebuilt frontend was byte-identical to the staged dashboard. The Nginx candidate was updated locally and on the VPS, SHA-256 `479a02a505a46755f3da46bf0432961432bd4b82f05ae4d3ceb8044162f27782`.

- **PASS, VPS loopback fixture.** Ubuntu Nginx `-t` passed. A temporary TLS proxy received forged headers and a fixture upstream observed the canonical host, HTTPS scheme and loopback client IP. All five alternate forwarding headers were absent. Independent QA reproduced the original behavior with Fiber and verified the updated local and remote configuration checksums. No system service was started.
- **PASS, integrated local verification.** Go tests and vet, Vite build, real Chrome endpoint and clipboard fixture, Web SDK typecheck/build and 175 tests, and Flutter SDK 225 tests passed. Installed the locally packed `supersosdk@0.5.1` in a new consumer and bundled all eight modules. Chrome verified Auth URL construction for production, localhost and a custom path prefix. A separate new Flutter Web consumer built successfully from the local package. Neither package was published. Raw Node ESM import remains a documented baseline limitation.
- **BLOCKED, production.** At 00:09 EAT, Nginx, Certbot renewal and the API remained inactive and `sudo -n -l` required a password. Production TLS, real Neon migration, cutover, and live feature and provider acceptance remain unverified. Existing operator gates and rollback instructions apply.

[Route and host census](PRODUCTION_URL_AUDIT.md) · [Independent evidence](INDEPENDENT_PRODUCTION_ACCEPTANCE_REPORT.md)
