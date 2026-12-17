# Production deployment (existing VPS)

Status: current navigation and authorization boundaries, integrated7December2026. **Authoritative operational procedure:** [Production Infrastructure Master Runbook](SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md). Its originating read-only observations and successful34d0d57release evidence remain dated; this documentation integration did not access Production. Existing deployment is established/operator-driven, not missing because unattended CI/CD is unverified.

Historical supporting guides (the Master Runbook above governs current releases): [deployment guide](../project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md), [VPS operations guide](../project-knowledge/SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md). Templates: [unit](../../deploy/production/superso-api.service), [Nginx](../../deploy/production/api.superso.live.conf.example). Environment file referenced by the unit: `/home/deploy/.config/superso/api.env` (contents never recorded here).

Outline: select exact commit → review migrations and environment keys → backup and keep previous artifacts → build to a new location → activate → poll `/health` and `/ready` → smoke → watch.

Rollback conditions: sustained readiness failure, 502, critical regression. Restore previous binary/frontend only if the schema stays compatible.

Reported on 2026-11-14: a new binary returned 502 and the previous binary was restored, leaving a newer frontend with an older API; root cause undetermined. Verify which artifacts are live before any further release.

## Connection draining and rollback gate

Proposed operator procedure, not implemented automation: notify affected users; prevent new room/session admission through an approved control; inventory active WebSocket/SFU sessions; allow a bounded completion window or explicitly end sessions; activate the verified artifact; then verify reconnect and media flows. The in-process hub/SFU state is not shared between instances, so rolling/blue-green does not by itself preserve sessions. No zero-downtime claim is supported. Stop if no safe admission/drain control exists; schedule owner-approved downtime.

Keep previous binary/frontend artifacts and their digests, migration compatibility decision and secure backup reference. Restore application artifacts only when compatible with the new schema; otherwise use the reviewed forward fix or owner-controlled restore with post-backup-write reconciliation. Confirm readiness, authorization, test account journeys, reconnect and cost/error signals during a defined watch window. Document operator, approval, observed result and rollback decision in the release manifest.

## Qualified automation boundary and credential reference

The established operator-driven workflow is usable under explicit release authority. The root-owned allowlisted entrypoint proposed below is an **optional future unattended/hardening capability**, not a requirement to rebuild the existing deployment process or a blocker for unrelated development. Follow Master Runbook phases A–I and scenarios A–E; preserve backup/restore/migration/candidate/owner gates and do not modify Miftax.

Reuse the existing deploy user/runbooks. The requested Infisical reference is **Superso Live / Production / `/vps-deployment` / `VPS_SUDO_PASSWORD`**. This is an owner-requested reference to provision/verify, not confirmed presence, approved retrieval or a new backend environment variable. Do not add it to the dev helper allowlist or use it for Development/Staging. No VPS connection, sudo-rule inspection, permission change or password retrieval occurs in this mission.

Prefer an owner-installed root-owned deployment entrypoint with fixed allowlisted operations and immutable approved artifact/commit checks. Its script and parent directories must not be writable by deploy; reject arbitrary command/path/environment injection. Any passwordless allowance must name only reviewed deployment operations, never unrestricted sudo or a user-writable script. This is a proposed qualification requirement, not an installed control. Owner approval is needed before changing sudoers or provisioning this mechanism.

If interactive sudo remains necessary, only a separately qualified trusted process/credential helper may transfer the exact Production credential outside model context, after exact-target authority. Current synthetic clipboard qualification is not authorization for Production secrets, and clearing cannot erase clipboard history/sync copies. Do not put passwords in scripts, arguments, logs, GitHub, environment dumps or handovers. Stop on denied scope; never owner-session fallback.

An approved deployment pins exact commit/artifact, checks source synchronization, live target/version, backup/restore and migration compatibility, activates only approved services, runs health/readiness/feature smoke and sanitized monitoring, then records evidence/rollback. Never blindly pull newer main, restart unrelated services or overwrite Production config. Do not deploy merely to test automation. Existing dated release evidence is not fresh VPS mechanism qualification.

## Existing credential entry versus unattended qualification

The owner describes using existing Infisical tooling and secure clipboard to transfer the approved VPS sudo credential directly into the intended terminal prompt, outside AI-visible output. This is owner-described workflow, not a freshly verified secret transfer or scoped machine-identity pass. [Credential policy](../engineering/tools/infisical-and-clipboard.md#owner-described-production-credential-workflow) defines exact purpose/authority, no clipboard readback and conditional clearing. If nondisclosure cannot be guaranteed, owner-controlled password entry remains the established safe alternative. No retrieval or password-entry test occurs in this documentation mission.
