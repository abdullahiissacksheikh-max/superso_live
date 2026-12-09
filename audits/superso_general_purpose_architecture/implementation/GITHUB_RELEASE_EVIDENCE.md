# GitHub release evidence (ARCH-01 implementation, 2026-12-08)

All commits were pushed to GitHub **before** any deployment or package publication. Commits contain only the work of their task (other people's uncommitted changes in the shared tree were never committed).

## `superso_live` (backend, dashboard, Flutter SDK source) — `main`

| Commit | Task | Content | Released as |
|---|---|---|---|
| `2438cdd` | ARCH-03/04 (A0/A0b) | database rules enforced on SDK routes; realtime database channels authorized | Production 2026-12-08 04:28 UTC |
| `f98ed53` | ARCH-05 | Flutter SDK 0.5.3 source | pub.dev 0.5.3 (release repo `97b0174`) |
| `f8c71de` | ARCH-06 | temporary `/v1/v1` payment/Stripe alias | Production 08:14 UTC |
| `1e8d068` | ARCH-07, ARCH-12 | payment security hardening, payments:server, webhooks; email login race fix | Production 08:51 UTC |
| `8a945f5` | ARCH-07 | Flutter SDK 0.5.4 source | pub.dev 0.5.4 (release repo `d807fc4`) |
| `01e2da9`, `790d099` | ARCH-13 | dashboard tenant isolation guard (+ review correction) | Production 13:14 UTC (`790d099`) |
| `20b7625` | ARCH-08 | project policies, application-owned roles, trusted server keys | Production 13:38 UTC |
| `7b48b2b` | ARCH-09 | dashboard security settings + callback-host owner API | Production 13:55 UTC (as `a62c4f7`) |
| `a62c4f7` | ARCH-10 | Flutter SDK 0.6.0 source | Production build head; pub.dev 0.6.0 (release repo `a2f236e`) |

## `superso_sdk` (JavaScript SDK `supersosdk`) — `main`

| Commit | Version | Publication |
|---|---|---|
| `7bcd397` | 0.5.3 | GitHub Actions `publish-npm.yml` run `48017170167` (success) |
| `01c3c63` | 0.5.4 | run `48024300592` (success) |
| `03c3b2d` | 0.6.0 | run `48075247406` (success) |

All three runs: manual `workflow_dispatch` with the approved `release_version`, on `main`, npm OIDC trusted publishing; each ran install, version check, typecheck, build, tests and `npm pack --dry-run` before `npm publish`.

## `superso_flutter_sdk` release repository — `main`

| Commit | Version | Publication |
|---|---|---|
| `97b0174` | 0.5.3 | `flutter pub publish` (owner-confirmed method) |
| `d807fc4` | 0.5.4 | same |
| `a2f236e` | 0.6.0 | same |

Each release commit was produced by synchronizing `superso_live/superso_flutter_sdk/{lib,test,pubspec.yaml,README.md,CHANGELOG.md}` into the release checkout, testing there, pushing, then publishing.

Not used: git tags / GitHub Releases (no existing convention in these repositories).

## Closure release (2026-12-08)

| Repository | Commit | Content |
|---|---|---|
| `superso_live` `main` | `b101644` (from `b82252c`) | backend, dashboard and Flutter 0.7.0 source; parity exceptions |
| `superso_sdk` `main` | `395ee80` (from `03c3b2d`) | `supersosdk` 0.7.0; npm run `48145681478` (success) |
| `superso_flutter_sdk` `main` | `8b5cd29` "Release v0.7.0" (from `a2f236e`) | pub.dev 0.7.0 |

Records and skills sources are committed separately (see the final handover). Scans before every commit: no credentials, tokens or private environment values (test fixture secrets only). The untracked 32 MB `backend/api` build binary and `skills/dist` ZIPs were not committed.
