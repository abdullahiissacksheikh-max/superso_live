# Development, Staging and Production

Status: documented architecture and historical local evidence; no runtime verification in ENG-GOV-NEXT. Owner: project owner. Reviewed: 2026-12-06. Revision: `c167bce` plus the existing uncommitted worktree. Sources: [config loader](../../backend/internal/config/config.go), [local runner](../../local/superso-local.sh), [ADR-0002](../decisions/ADR-0002-nonproduction-database-isolation.md), [AUTH checkpoint](../../AUTH_VNEXT_STATUS.md).

## Stage identity and recorded evidence

| Stage | Database and role | Config | Dashboard / API | Evidence and gap |
|---|---|---|---|---|
| Development | Separate Neon `superso-development` (console rename formerly `superso` not confirmed); owner role | `backend/.env`, ignored | localhost:5173 / localhost:8080 | 4 December isolation/login results are historical; least-privilege role and current runtime unverified |
| Staging | Separate Neon `superso-staging`; owner role | `backend/.env.staging`, explicit only | localhost:5174 / localhost:8081 | Separate project and cross-stage password rejection reported 4 December; current runtime and complete release gate unverified |
| Production | Existing VPS PostgreSQL | Privately controlled service environment | Existing public service | Unchanged by this mission; all live state and isolation pending owner verification |

Never treat the original shared-Neon audit finding as the present architecture. Historical migration counts (Development 71 ledger/99 tables, Staging 70/98) describe a 4 December checkpoint, not current schema verification. Later AUTH records mention additional migrations. The current repository registration list is source intent; it does not prove a shared database applied it. Production access or fingerprint comparisons are not requested.

## Runtime mode is not deployment stage

`APP_ENV` defaults to `development`; loader code distinguishes `production` and `staging`. Dotenv fills unset variables only outside those two modes. Staging otherwise shares much of Development logging/diagnostic behavior. Project API key Development/Production environment is a separate project credential concept and cannot select a deployment database.

The local runner selects only Development or Staging, explicitly loads that stage's file, verifies APP_ENV/PORT/loopback binding and expected database host, and supplies its dashboard API URL. Reading the script is not permission to execute it: API startup applies pending migrations and requires owner authorization. It isolates inherited environment variables; this does not prove stored provider credentials are sandbox credentials.

## Isolation and promotion matrix

Each gap belongs to the owner unless an executor is assigned in a separately approved task. Future verification must record the stage, sanitized identity, exact candidate, operator, date and result.

| Concern | Current static/historical evidence | Required target / remaining gap | Future verification |
|---|---|---|---|
| Database / roles | Separate local Neon projects; both roles historically owners | Separate values, least privilege; Production unknown | Approved stage identity/denial checks, never copy real data |
| API / dashboard origins | Runner ports above; Vite dev guard rejects known production URL | Explicit stage routing, CORS and same-candidate assets | Inspect generated assets and authorized browser network log |
| Signing / encryption | Local stages historically differ; JWT also derives provider encryption key | Separate values; accepted Development risk below | Owner-controlled rotation/restore plan; no secret fingerprints here |
| Browser / sessions | Separate staging cookie; cross-stage token refusal reported | Verify current candidate and origin storage isolation | Authorized designated-account journeys |
| Storage | Per-project provider configs in stage database | Dedicated sandbox buckets/accounts | Owned synthetic upload/delete with quotas |
| Queues / workers | Per-process/database code | No cross-stage jobs or live recipients | Isolated synthetic worker fixtures |
| Realtime / media | Per-process hubs/SFU and per-database records | Separate signaling/session/media network resources | Authorized multi-client and connection-drain tests |
| OAuth | Callback base, provider config and exact redirect allowlist | Dedicated provider clients and redirects for each stage | Mock contract first; live consent only separately authorized |
| SMS / email | Per-database integrations; SMS guards in source | Capture/mocks or explicitly budgeted test-only providers | No paid/live call in this mission; prove no fallback and quota enforcement |
| Payments | Per-project gateway integrations | Sandbox-only credentials and endpoints | Approved mock/sandbox transaction; never real charge |
| AI | Per-project gateway credentials/config | Isolated test keys, quotas and no real customer prompts | Mock/local evidence before approved provider request |
| Logs | Runner uses `.run/local/` by stage | Redaction, retention and access boundaries | Sanitized sample review; no secret/content logging |
| Backups | Historical Development export; disposable AUTH restore tests reported | Production backup freshness, restore and key custody unknown | Owner-controlled isolated restore rehearsal |

A dashboard **production build without `VITE_API_URL` still defaults to the production API**. The Development server guard is narrower. A required future fail-closed build/routing control is not implemented by this documentation. Set explicit stage URLs only through approved runtime/build work; do not infer safety from APP_ENV or a test API key. Known-host database guards cannot detect every tunnel or alternate production identity.

## Secret risk and central resource

The owner explicitly kept the current Development `JWT_SECRET` on 4 December despite its origin outside the authoritative repository. This is accepted risk, not a passed isolation check. Historically it decrypts 13 stored credentials and signs tokens; replacing it requires an approved migration/restore plan. The unused candidate `backend/.env.development.next` is not runtime authority. Do not search old projects, recover keys, rotate values or compare Production fingerprints.

`API_KEY_ENCRYPTION_KEY` is separate. Previously disclosed Neon passwords require owner-managed rotation. [Infisical and clipboard](../engineering/tools/infisical-and-clipboard.md) describes the central resource and pending scoped identities; it does not authorize secret retrieval or silently replace the existing local files. [Accounts](accounts.md) preserves the designated mapping; test account passwords are not inbox access.

## Release boundary

Development: static/unit/security checks and independent review. Staging: isolated exact-candidate integration, both SDK contracts, tenant security, E2E, migration and restore gates. Production: explicit owner approval, verified artifact identity, backup/rollback and health watch. See [quality gates](../engineering/quality-gates.md), [release](../operations/release.md), and [provisioning](provisioning-checklist.md). No readiness claim follows merely from running services or documentation completion.
