# System architecture

Status: current implementation. Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree). The detailed authority is the [project master guide](../project-knowledge/01-PROJECT-MASTER-GUIDE.md) (baseline `c26f6ed`; later commits changed branding, navigation and session handling).

```mermaid
flowchart LR
  B[Dashboard browser] --> N[Nginx]
  S[Apps using JS / Flutter SDK] --> N
  N --> F[Vite SPA]
  N --> G[Go Fiber API :8080]
  G --> P[(PostgreSQL)]
  G --> X[Cloudinary, Resend, FCM, SMS, payment and AI providers]
  S <-->|WebRTC| G
```

| Part | Path | Notes |
|---|---|---|
| API | [backend/](../../backend/cmd/api/main.go) | Go 1.25, Fiber, pgx; single process with queue worker, scheduler, media sweeper, realtime hub, SFU |
| Dashboard | [frontend/](../../frontend/package.json) | React 19, Vite |
| JS/TS SDK | [supersosdk/](../../supersosdk/package.json) | working tree version 0.5.2, unpublished candidate |
| Flutter SDK | [superso_flutter_sdk/](../../superso_flutter_sdk/pubspec.yaml) | working tree version 0.5.2, unpublished candidate |
| Acceptance | acceptance/ | disposable-environment runners |
| Deployment | deploy/production/ | systemd unit, Nginx template, restore rehearsal |
| Design research | design-research/ | redesign requirements and QA evidence |
| Media reference | src/media/ | documentation only |

## Integrations
| Integration | Direction | Credentials held | Failure behaviour / limit |
|---|---|---|---|
| PostgreSQL | API → DB | `DATABASE_URL` env | `/ready` returns 503 when ping fails; startup exits if unreachable |
| Cloudinary | storage and website assets | per project in DB; `WEBSITE_CLOUDINARY_*` env | errors surface to caller; dashboard also uploads with public `VITE_CLOUDINARY_*` preset |
| Resend (email) | API → provider | integration/provider config in DB | send failures logged; delivery not verified |
| Africa's Talking, Hormuud (SMS) | API → provider | config in DB | Hormuud fails closed in working tree |
| FCM (push) | API → provider | project push config | not verified live |
| WaafiPay, Stripe | API → gateway | encrypted in DB with key derived from `JWT_SECRET` | incoming webhook processing not asserted |
| AI providers | API → provider | encrypted in DB, same derivation | usage-limit lookup failure can affect enforcement |
| Webhook tables (auth, media, notification, payment, storage) | — | — | schema presence only; outbound delivery behaviour and guarantees not verified |
| Internal: realtime hub | database, media, storage, notification → hub | — | in process; events lost on restart |
| Internal: notification queue and scheduler | DB-backed, in API process | — | stops with the process |

An adapter or configuration screen is not proof of a working provider. Details per [service](../services/README.md).

## Constraints
In-process hub and SFU mean a single API instance; a restart drops sockets and live media.

## Known discrepancies
- `supersosdk/` also contains Dart files (`pubspec.yaml` naming `superso_flutter_sdk` 0.5.0, `lib/`, `test/`, `verify.sh`). The authoritative Flutter SDK is `superso_flutter_sdk/`. Proposed: owner-approved cleanup.
- `backend/Makefile` `migrate` applies one legacy SQL file only; startup runs the real migrations.
