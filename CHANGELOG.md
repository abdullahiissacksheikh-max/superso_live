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
