---
task: MEDIA-F12-E2EE
title: F12 End-to-end encryption (E2EE)
status: done
feature: F12
---

## Scope

Server-side zero-knowledge key announcement relay for SFrame E2EE. The server never stores or processes private keys.

## Acceptance

- [x] `media_e2ee_keys` table (migration 028) — per-participant, per-epoch public key storage
- [x] `e2ee_enabled` setting on `media_settings` — toggleable via settings API
- [x] `POST /sessions/:sessionId/e2ee/keys` — participant announces their public key (participant token required)
- [x] `GET /sessions/:sessionId/e2ee/keys` — list all keys in session (SDK read scope)
- [x] Algorithm validation: x25519 or p-256 only
- [x] Base64 public key validation
- [x] Epoch rekeying: ON CONFLICT (participant_id, epoch) DO UPDATE
- [x] Events: `e2ee_key_announced`, `e2ee_epoch_changed`
- [x] Capability snapshot: `e2ee` reflects actual `e2ee_enabled` setting (not hardcoded false)
- [x] Cross-tenant isolation: project B cannot see project A's keys
- [x] JS SDK: `media.e2ee.announceKey()`, `media.e2ee.listKeys()` (206 tests pass)
- [x] Flutter SDK: `announceE2EEKey()`, `listE2EEKeys()` (154 tests pass)

## Implementation evidence

- Migration: `backend/internal/modules/media/migrations/028_media_e2ee.sql`
- Model: `backend/internal/modules/media/model/e2ee.go`
- Repository: `backend/internal/modules/media/repository/e2ee.go`
- Service: `backend/internal/modules/media/service/e2ee.go`
- Handlers: `backend/internal/modules/media/api/handlers_infra.go` (AnnounceE2EEKey, ListE2EEKeys)
- Routes: `backend/internal/modules/media/api/routes.go` (lines 186-188)
- SDK: `supersosdk/src/media/e2ee.ts`, `superso_flutter_sdk/lib/src/media/media_module.dart`

## Test evidence

- `TestE2EEKeyAnnouncement` in `backend/internal/modules/media/tests/coverage_test.go` — PASS
  - Covers: announce, list, rekeying (epoch=1), cross-tenant isolation, non-participant rejection
- Backend: 473/473 passing
- JS SDK: 206/206 passing
- Flutter SDK: 154/154 passing

## Security notes

- Server is zero-knowledge: no private keys stored
- Participant token required for key announcement (server verifies participant membership)
- Public keys are not secret; listing requires only SDK read key
- Algorithm whitelist enforced server-side (x25519, p-256)
- Infra gate: SFrame header extension implementation is client-side only (no server-side decryption)
