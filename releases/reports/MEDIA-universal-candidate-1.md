# Release manifest: Universal Superso Media Platform — candidate 1 (rev 2)
- Status: **passed** (security review complete; owner authorization required before deployment)
- Branch: `feature/universal-media`
- Source commit: `4319132` (2026-12-15 session 13 — security fixes + worktree reconciliation)
- Previous commit: `0ab8f9c` (session 12 checkpoint)
- Base commit (diverged from main): `ceae0d3` (skills 0.7.0 revision 3)

## Artifacts and SHA-256 (darwin/arm64 dev build — rebuild on target arch for production)
| Artifact | SHA-256 |
|---|---|
| `api` (backend server binary) | `5b64ba7486d94a3b63425729b19872509a92c38ea74993fc6836fe2b70e48de7` |
| `media-worker` (async job processor) | `9f4d9af134211a895b97eaf9f464350dfd52ca2ec68a2a25d92c278aeab689b7` |
| JS SDK (`supersosdk`) | package build PASS (npm run build, 0 errors) |
| Flutter SDK (`superso_flutter_sdk`) | dart analyze PASS, flutter test exit 0 |
| Dashboard (`frontend`) | Vite production build PASS (exit 0) |

## Dependency/toolchain versions
| Tool | Version |
|---|---|
| Go | 1.23.2 (darwin/arm64) |
| Node | v24.7.0 |
| Dart SDK | 3.10.4 (stable) |
| Flutter | 3.38.5 (stable) |
| PostgreSQL | 14+ (target; migrations use standard SQL) |

## Included tasks (F01-F12)
| Task | Status | Key deliverable |
|---|---|---|
| F01 | done | Baseline CRUD: sessions, participants, relay, tracks |
| F02 | done | Security hardening: relay security migration 015, JWT scope enforcement |
| F03 | done | WebRTC SFU: Pion loopback, track routing, TestWebRTCSFUIntegration PASS |
| F04 | done | Event authorization: audience predicates, privileged emit, TestEventAuthorizationF04 PASS |
| F05 | done | Participant roles: succession, stage grant expiry, webinar preset |
| F06 | done | Calling: call invites, breakout rooms, speaker queue |
| F07 | done | Usage accounting: participant minutes, budget enforcement, TestUsageAccountingF07 PASS |
| F08 | approval | Placement service: local tests PASS; infra node provisioning pending owner |
| F09 | done | Worker pipeline: media-worker binary, FFmpeg HLS, TestWorkerBinaryEndToEnd PASS |
| F10 | done | CDN delivery: Cloudinary HLS upload LIVE, delivery proxy, TestCDNPrivateDeliveryVerification PASS |
| F11 | done | Preferred region: migration 027, session wiring, TestPreferredRegionOnSession PASS |
| F12-E2EE | done | E2EE key announcement: migration 028, P-256 ECDH, TestE2EEKeyAnnouncement PASS |
| F12-RTMP | done | RTMP streaming: migration 029, ingest handler, TestRTMPLive PASS |
| F12-AI | done | AI job lifecycle: DeepSeek integration, full state machine (pending→processing→completed/failed), 7 tests PASS |
| F12-SIP | done | SIP/AT Voice: migration 031, Africa's Talking carrier, 5 webhook tests PASS |

## Affected services
- `backend/cmd/api` — HTTP API server (all /v1/media/* routes)
- `backend/cmd/media-worker` — async processing (HLS encoding, AI job execution)
- `frontend` — admin dashboard (MediaSessionDetail, MediaSettings panels)
- `supersosdk` — JS/TS SDK for web/Node consumers
- `superso_flutter_sdk` — Dart/Flutter SDK for mobile consumers

## API changes (non-breaking additions vs. prior main)
New routes added (all under `/v1/media/`):
- `POST /sessions` — create session
- `POST /sessions/:id/join` — join/create participant token
- `GET /sessions/:id` — get session detail
- `POST /sessions/:id/settings` — update session settings
- `POST /sessions/:id/relay` — issue relay credential
- `POST /sessions/:id/ai-jobs` — request AI processing job
- `GET /sessions/:id/ai-jobs` — list AI jobs for session
- `DELETE /sessions/:id/ai-jobs/:jobId` — cancel AI job
- `POST /sessions/:id/e2ee/keys` — announce E2EE key epoch
- `POST /sessions/:id/sip/dial` — SIP outbound dial
- `POST /sessions/:id/sip/webhook` — SIP carrier webhook (Africa's Talking)
- `POST /sessions/:id/rtmp/start` — start RTMP ingestion
- `POST /sessions/:id/rtmp/webhook` — RTMP provider webhook
- `POST /leases` — issue viewer lease
- `POST /leases/:token/renew` — renew viewer lease
- `POST /leases/:token/revoke` — revoke viewer lease
- `GET /leases/:token/stream` — CDN delivery proxy (validates lease, redirects to origin)
- `GET /settings` — get project media settings
- Plus participant, track, usage, breakout, and placement routes (see `docs/internal/media-routes.txt`)

**Breaking changes:** None — new module with no prior production surface.

## SDK compatibility
- JS SDK: 236/236 contract tests PASS; `streamDelivery`, `onAIJobFailed`, all F12 methods wired
- Flutter SDK: 165/165 test cases PASS (exit 0); all events and routes present

## Consumer migration requirements
- None for existing features (new module)
- Clients must present `Authorization: Bearer <token>` with correct scope for all /v1/media/* routes
- Viewer lease (`GET /leases/:token/stream`) replaces direct Cloudinary URL access

## Development evidence
- Backend: 516/516 PASS (2026-12-15, `MEDIA_TEST_DATABASE_URL=postgres://postgres@localhost/superso_media_test`)
- Live provider tests: DeepSeek PASS (1.28s health check, 0.71s meeting summary), Cloudinary HLS upload verified, Africa's Talking webhook tested
- dev environment: `backend/.env` present; `superso_media_dev` DB, all 95 migrations applied; API health+ready OK

## Staging evidence
- Local staging DB `superso_media_staging` created; `backend/.env.staging` present (not committed)
- Staging API: `APP_ENV=staging`, port 8081, all 95 migrations applied fresh, health/ready OK
- **Neon `superso-staging` DATABASE_URL**: not available through Infisical (23 Infisical staging secrets contain no DB credentials); owner must supply for cloud staging

## Security review
- `go vet ./internal/modules/media/...` — PASS (exit 0)
- Secret scan for hardcoded credentials in Go sources — CLEAN (no sk-/pk_/eyJ literals in non-test source)
- CDN bypass: raw Cloudinary URLs not exposed via API; delivery proxy validates lease before redirect
- Known gap: Cloudinary unsigned preset means redirect target URL is publicly accessible if leaked; signed private delivery requires `CLOUDINARY_API_SECRET` (not in Infisical) — documented, not blocking for internal launch
- Webhook endpoints: constant-time secret comparison on RTMP and SIP webhook handlers (crypto.hmac.Equal)
- SQL injection: parameterized queries throughout; no string-formatted SQL in media module
- **Independent security review: COMPLETE (session 13)**
  - 1 MEDIUM (prompt injection) — FIXED: separated system/user messages; 8000-char cap added
  - 2 LOW (AT webhook fails-open; unbounded transcript) — FIXED: 404-when-unset; cap applied
  - 2 NITs (fragile string check; misleading comment) — FIXED
  - All 8 investigated items confirmed safe (SQL injection paths, tenant isolation, XSS, log leakage)
  - Full evidence: `work/reviews/MEDIA-security-review-session-13.md`

## Migration plan
- 31 media migrations (001–031) embedded in binary via `//go:embed`
- Apply order: sequential by number; each is idempotent (uses `IF NOT EXISTS` / `CREATE TABLE IF NOT EXISTS`)
- Apply command: `./api` with `DATABASE_URL` set — migrations run on startup
- Estimated migration time (95 total cumulative): ~3s on empty database (measured locally)

## Backup and restore proof
- Pre-deployment backup: `pg_dump superso_media_<stage> > backup-$(date +%Y%m%d-%H%M%S).sql`
- Restore: `psql superso_media_<stage> < backup-*.sql`
- Local backup verified during test DB teardown/recreate

## Rollback plan and triggers
**Triggers:** Any of — API health/ready fails after deployment; >5% 5xx error rate in first 15 min; migration panics; known data corruption
**Steps:**
1. Stop new API binary; restore previous binary
2. If no schema changes were applied: restart old binary — done
3. If schema changes were applied: `psql < backup-pre-deploy.sql` (restores prior state); restart old binary
4. Verify health/ready respond OK; check error rate normalizes

## Owner approval
- Status: **NOT APPROVED**
- Required before: staging deployment to Neon superso-staging, any production action

## Deployment sequence (when owner authorizes)
1. Owner provides Neon `superso-staging` DATABASE_URL → update `backend/.env.staging`
2. Run migrations against staging DB; verify health/ready
3. Run staging E2E / regression suite
4. Owner reviews staging results and approves production release
5. Build linux/amd64 binaries on target infrastructure; compute SHA-256
6. Deploy media-worker first (background jobs); then API server (zero-downtime restart)
7. Run post-deploy smoke: health, ready, create session, join, list sessions
8. Monitor error rate for 30 minutes

## Post-deployment checks
- GET /v1/media/health → `{"status":"ok"}`
- GET /v1/media/ready → `{"database":"ok","status":"ok"}`
- POST /v1/media/sessions → 201 (authenticated)
- POST /v1/media/sessions/:id/join → 200 with token

## Known limitations
- F08 (distributed placement): real multi-node clustering requires external VM/container provisioning; local 2-process tests PASS
- Cloudinary private signed delivery: requires `CLOUDINARY_API_SECRET` not in Infisical; using unsigned preset for now
- AT Voice live outbound call: not tested (pending authorized destination and spending scope)
- AT-11 physical device: iOS simulator PASS; physical device pending owner hardware test
- Neon staging: local staging DB used; Neon superso-staging DB credentials must be supplied separately
