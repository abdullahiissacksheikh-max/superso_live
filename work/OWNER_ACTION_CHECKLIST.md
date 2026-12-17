# Universal Media Platform — Owner Action Checklist
**Date**: 2026-12-14  
**Branch**: feature/universal-media  
**Status**: Software complete. Infrastructure and decisions pending.

This is the single consolidated list of actions only the owner can take. Work through it in order. No item can be delegated to an AI agent without explicit authorization.

---

## Immediate decisions

**1. F12 option selection** — Read `work/reports/F12_OPTION_MATRIX.md`. Select option(s) and priority order. Update `work/tasks/MEDIA-F12.md`. Nothing will be built until this is done.

**2. F11 migration 027 decision** — Decide whether to wire regional admission into session creation now (requires a schema change: `ALTER TABLE live_sessions ADD COLUMN preferred_region TEXT`). Can be deferred — no current feature depends on it. If you want it: authorize migration 027 and the service/sessions.go wiring task.

---

## Infrastructure provisioning (F08-F10)

**3. Provision SFU node (F08)** — Minimum Hetzner CX32 (4 vCPU x86, 8 GB). See `work/reports/INFRASTRUCTURE_REQUIREMENTS_F08-F12.md § F08`. Run `systemd-detect-virt` on the node to verify KVM support before deploying.

**4. Verify KVM on target VDS** — Run `systemd-detect-virt` on any existing VPS intended for reuse. If it returns `lxc` or `openvz`, Pion DTLS will not work. A new KVM-based node will be required.

**5. Configure MEDIA_SFU_LISTEN_ADDR** — Set to the node's public IP in `backend/.env`. Restart API. Confirm ICE candidates appear in join responses.

**6. Run F08 qualification** — After node is live:
   ```
   go test ./internal/modules/media/tests/ -run TestNodeRegistration -count=1
   ```
   Verify `live_placements` row is created.

**7. Provision object storage for F09** — Hetzner Object Storage or Cloudflare R2. Create a bucket for recording output. Configure `MEDIA_WORKER_OBJECT_STORE_*` env vars in `.env`. Never commit credentials.

**8. Authorize F09 worker binary implementation** — The service skeleton is complete but `backend/cmd/media-worker` (the binary that polls jobs and calls FFmpeg) is not yet implemented. This is a separate task that requires explicit authorization.

**9. Subscribe to CDN provider for F10** — Bunny.net Stream or Mux. Configure `MEDIA_CDN_API_KEY`, `MEDIA_CDN_PROVIDER` in `.env`. Run viewer lease qualification:
   ```
   POST /v1/media/sessions/:id/viewer-leases
   # Verify signed URL plays via CDN
   ```

---

## Code review and merge

**10. Authorize independent code review** — The feature/universal-media branch must be reviewed by a reviewer who is not the author of the code (SDLC gate). Self-review artifacts are in `work/reviews/`. An external reviewer must sign off on the review record before merge.

**11. Authorize merge** — After independent review passes: explicitly authorize `git merge feature/universal-media` into main. No merge has occurred. The agent must not merge without this authorization.

---

## Staging E2E

**12. Run Staging E2E test suite** — After merge to main and staging deployment: run the full E2E test suite including WebRTC participants, recording, viewer leases, and regional placement. See `docs/environments/accounts.md` for staging accounts.

---

## Production deployment

**13. Authorize production deployment** — Requires separate explicit authorization per SDLC promotion gates. Never implied by merge to main. See `docs/engineering/sdlc.md`.

---

## Notes

- All items above require explicit owner instruction. The AI agent cannot act on them autonomously.
- The agent can assist with drafting migration 027, the worker binary implementation spec, or any other technical sub-task once the owner authorizes it.
- Security reminder: CDN API keys, object store credentials, and SIP trunk keys must never be committed to git or printed in conversation.
- Infra report: `work/reports/INFRASTRUCTURE_REQUIREMENTS_F08-F12.md`
- F12 matrix: `work/reports/F12_OPTION_MATRIX.md`
- Acceptance audit: `work/reviews/ACCEPTANCE_AUDIT_F01-F12.md`
- Recovery checkpoint: `work/CHECKPOINT_2026-12-14.md`
