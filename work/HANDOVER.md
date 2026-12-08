# Current handover

Owner: Codex lead; checkpoint: 7 December 2026. Git root: `/Users/abdullahi/Desktop/superso_live`, `main` at `c167bcec7dc8513112422670799d89e9ddd05414` with pre-existing dirty work. No commit, push or deployment authorized.

## Active mission

[Operational readiness](initiatives/OPS-READINESS/STATUS.md) follows completed ENG-GOV-NEXT. Local fixtures and independent reviews are recorded in its verification/tool/VCS/stage evidence. No product source implementation, shared-stage startup, secret retrieval or real provider call occurred. Next action is the exact named owner gate in each approval-state OPS record; optional Beads/jj adoption is deferred. Do not rerun completed fixtures to imply actual shared-stage readiness. Pending helper-location authorization was requested; no global helper created.

## Completed governance

[ENG-GOV-NEXT status](initiatives/ENG-GOV-NEXT/STATUS.md): Markdown-only engineering governance reconciliation. Read its [verification record](initiatives/ENG-GOV-NEXT/verification.md) and assigned GOV task. All12documentation tasks are done after independent review and static checks. Verification:122documents (including final inventory), local links/anchors checked,1191protected nonsecret files unchanged. Consult the verification record for exact final counts. Tool installation and external integration/security readiness remain distinct.

[AUTH VNEXT](../AUTH_VNEXT_STATUS.md) is preserved separate feature work. Its 6 December entries supersede earlier state; do not implement its remaining source changes during this documentation mission. Historical candidate4 runtime does not identify the latest uncommitted tree. Earlier checkpoints and evidence are preserved in [handover history](HANDOVER_HISTORY.md).

## Resume prompt

> Resume the assigned approved task inside ~/Desktop/superso_live only. Read AGENTS.md, PROJECT_INDEX.md, PROJECT_STATUS.md, work/ACTIVE_WORK.md, work/HANDOVER.md and the task's canonical status. Verify root, branch, dirty state and file ownership. State next action, authorized stage/tool, acceptance evidence and blockers. Reuse prior evidence with its date; do not repeat completed research or act on historical commands as authorization. Preserve all unrelated work; checkpoint changes/checks/review and update the change-impact documents. Never retrieve secrets, start a migrating API, call providers or access production unless that exact action is authorized.

## AUTH VNEXT checkpoint (Claude, 2026-12-07; added without changing the sections above)
- Candidate 7 ([manifest](../releases/reports/AUTHVNEXT-candidate-7.md)) runs in local Development and Staging; migrations through auth_023 applied; nothing committed, pushed or published.
- Hormuud implemented from the official PDF; every send reserves prepaid credits first and is never resent. No real provider has been contacted.
- Owner checkpoint: [AUTH_VNEXT_RELEASE_HANDOVER.md](../AUTH_VNEXT_RELEASE_HANDOVER.md) (re-enter Hormuud credentials; credit account, package, tariffs; OAuth return URLs; approve any live send).
- Verify: `.run/gate.sh -v`, `node local/smoke-auth.mjs <stage>`, `python3 -I local/verify-auth.py`.

## Release checkpoint (Claude, 2026-12-07)
- GitHub superso_live main includes release 34d0d57; superso_sdk d2ef19d; superso_flutter_sdk a903523.
- Production runs 34d0d57; rollback steps in the [manifest](../releases/reports/AUTHVNEXT-candidate-7.md).
- Next: owner npm sign-in to publish supersosdk 0.5.2 (ENG-042); owner live-provider tests; issue a `users:admin` key to any server that calls `/v1/users/*`.

## Release closed (Claude, 2026-12-07)
GitHub, npm, pub.dev and Production are consistent: superso_live release 34d0d57 runs in Production; superso_sdk d2ef19d = npm supersosdk 0.5.2; superso_flutter_sdk a903523 = pub.dev 0.5.2.
Open, separately tracked (not release blockers): real Hormuud SMS, Africa's Talking, Resend email and Google/Facebook sign-in delivery; authenticated Production checks; issuing `users:admin` keys to any server calling `/v1/users/*`.

## ARCH-01 implementation handover (8 December 2026)
Production backend + dashboard `a62c4f7` (13:55 UTC); npm `supersosdk` 0.6.0 and pub.dev `superso_flutter_sdk` 0.6.0 published and verified; skills 0.6.0 reviewed. Delivered: database rule enforcement and realtime authorization (A0/A0b), canonical base URL (0.5.3 → strict in 0.6.0), payment security (payments:server, idempotency, webhooks, trusted order amounts), dashboard tenant isolation hotfix (ARCH-13), project policies with application-owned roles and trusted server keys (C), dashboard security settings (D), SDK 0.6.0 with typed policy errors. Open owner items (see [MASTER_EXECUTION_STATUS](../audits/superso_general_purpose_architecture/implementation/MASTER_EXECUTION_STATUS.md)): Production key-based check, 12 notification route dispositions (parity gate), payment transition read sign-off, ARCH-14, signed-in dashboard check, human security review, committing the mission records. Final audit: [FINAL_END_TO_END_AUDIT](../audits/superso_general_purpose_architecture/implementation/FINAL_END_TO_END_AUDIT.md).
