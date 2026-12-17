# Changelog

Platform-level notes from 2026-12-04 onward. Earlier history is in Git; no releases are reconstructed here. SDK changelogs: [JS](supersosdk/CHANGELOG.md), [Flutter](superso_flutter_sdk/CHANGELOG.md).

## Unreleased
- Added engineering documentation, task system, release templates and example configuration (INIT-ENG-GOV-001). No application behaviour changed.
- Recorded the approved three-stage database architecture; staging example now shows `APP_ENV=staging`.
- Local Development and Staging runtime: isolation safeguards, loopback binding, local runner; OAuth wiring compiles and fails closed. Not released.
- New project API keys use `superso_dev_` / `superso_live_`; existing keys unchanged.
- Email OTP limits are case-insensitive; no phone OTP to unknown numbers when registration is off; SMS ledger survives project deletion.

## 2026-12-06 — engineering governance documentation (unreleased)

ENG-GOV-NEXT reconciles the knowledge index, tool inventory, Infisical and MailSlurp runbooks, stage/release gates, continuity and change-impact rules. Documentation-only verification and independent review are recorded in the initiative; no application release or tool integration is implied.

## 34d0d57 — 2026-12-07 (Production)
- AUTH VNEXT: provider policy, OTP admission, login throttling, session-bound reauthentication, enumeration protection.
- Hormuud SMS gateway with credential verification and prepaid credit dispatch; central SMS gate with default caps.
- Google/Facebook OAuth handoff (ADR-0003).
- API keys: `superso_dev_` / `superso_live_` prefixes; earlier keys valid.
- Breaking: `/v1/users/*` requires `users:admin`.
- SDKs: supersosdk 0.5.2 (npm) and superso_flutter_sdk 0.5.2 (pub.dev) published.

## 2026-12-07 — final engineering integration (documentation/local tooling only)

Strengthened shared AI entrypoints, protected-knowledge/root placement policy and canonical context flow; relocated the historical AUTH mission with preserved content and updated navigation. Added dependency-free read-only documentation validation with synthetic regression fixtures. Existing OPS external gates and owner release history remain separate; no product change, deployment or publication. Final evidence is in `work/initiatives/ENGINEERING-FINAL-INTEGRATION/`.

## 2026-12-07 — final operational knowledge integration (documentation only)

Registered the owner-added Production Infrastructure Master Runbook and operations index; established operator-driven VPS deployment is distinct from optional unattended automation. Preserved owner-described Infisical credential workflow and owner-confirmed Flutter publication; npmOIDC awaits the first genuine release. Permanent context/reuse/SDK/release/knowledge rules reconciled without external execution. AUTO05 carries exact changed paths, preservation and independent documentation handover review.

## 2026-12-07 — official SDK AI skills0.5.2revision1 (local distributions)

Synchronized both owner0.5.1skill archives to exactpublished0.5.2packages; complete publiccallable/HTTP/socket/local inventories, typed/analyzed examples and selectedmocks, independentexternal-context/security/ZIPreview. Added reproducible source/skilldrift and immutablepackaging/extraction checks, canonical skills/dist downloads and permanentfive-waybackend/SDK/skillimpact policy. No SDKpackage/source version change, registrypublication or globalinstall.
