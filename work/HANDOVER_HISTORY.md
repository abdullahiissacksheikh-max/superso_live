# Handover

## Resume prompt (permanent)
> Resume existing approved work. Read AGENTS.md, PROJECT_INDEX.md, PROJECT_STATUS.md, work/ACTIVE_WORK.md, work/HANDOVER.md and the active task record. Inspect Git branch, status, recent commits and relevant diffs. Reconcile the checkpoint with actual state, preserve all existing changes, reuse evidence and continue the exact next action. Do not restart or repeat completed research. Update status and handover continuously. Report evidence and genuine blockers. Do not access production or change unrelated services.

## Current checkpoint — AUTH VNEXT continuation (2026-12-04)
**Git:** `main` at `c167bcec7dc8513112422670799d89e9ddd05414`; nothing committed, pushed or published.
**State:** candidate 4 ([manifest](../releases/reports/AUTHVNEXT-candidate-4.md)) runs in both local stages. Not releasable.
**Done:** ledger deletion and identity failures; `superso_` key prefix; email-case OTP bypass; phone SMS suppression and account leaks; regression tests.
**Open:** OAuth (ADR-0003), password throttling, session-bound reauthentication, ledger on all SMS paths, enumeration, credit management UI, dashboard usage metrics ([security audit](../AUTH_VNEXT_SECURITY_AUDIT.md)).
**Tests:** `.run/gate.sh -v` 288/0/1; `node local/smoke-auth.mjs <stage>`; `python3 -I local/verify-auth.py`; accounts in [accounts](../docs/environments/accounts.md).
**Next action:** owner decides ADR-0003; then login throttling and session-bound reauthentication. Do not repeat the audit.

## AUTH VNEXT continuation — 6 December 2026
Continued from candidate4 after reading current governance and canonical AUTH ledger. Preserved all prior uncommitted changes. ADR0003 approved; existing OAuth implementation reused. Added missing owner redirect allowlist and registration UI, email project aggregate quotas (JSON policy, no migration), fail-closed SMS accounting and pinned-integration routing. Fixed NULL password-hash lookup for passwordless reauth; project-deletion coverage now explicitly recognizes retained SMS audit history. Focused disposable PostgreSQL gate passes six affected packages; JS187, Flutter237, auth UI11 and frontend build pass. Full Go gate running in local disposable cluster (log `/tmp/auth-dec06-final-gate.log`). All shared stages, production and real providers untouched. Independent review and remaining acceptance criteria remain in AUTH_VNEXT_STATUS.md; don't mark the mission done solely from these tests.
Final 6 December evidence: full disposable Go gate passed; subsequent atomic password reset + policy enforcement passed targeted HTTP/repository fixtures and go vet, with independent review accepted. JS187, Flutter237, UI11 and frontend build passed. Keep overall AUTH mission in-progress until the current acceptance matrix (including remaining local abuse/block controls, full dashboard journeys and release verification) is reconciled; do not reuse historical done claims indiscriminately.
