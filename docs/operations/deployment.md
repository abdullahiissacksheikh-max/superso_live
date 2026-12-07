# Production deployment (existing VPS)

Status: current procedure per repository and reported history; the VPS was **not** accessed. Owner: project owner. Last verified: 2026-12-04 (static reading).

Canonical runbooks: [deployment guide](../project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md), [VPS operations guide](../project-knowledge/SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md). Templates: [unit](../../deploy/production/superso-api.service), [Nginx](../../deploy/production/api.superso.live.conf.example). Environment file referenced by the unit: `/home/deploy/.config/superso/api.env` (contents never recorded here).

Outline: select exact commit → review migrations and environment keys → backup and keep previous artifacts → build to a new location → activate → poll `/health` and `/ready` → smoke → watch.

Rollback conditions: sustained readiness failure, 502, critical regression. Restore previous binary/frontend only if the schema stays compatible.

Reported on 2026-11-14: a new binary returned 502 and the previous binary was restored, leaving a newer frontend with an older API; root cause undetermined. Verify which artifacts are live before any further release.

## Connection draining and rollback gate

Proposed operator procedure, not implemented automation: notify affected users; prevent new room/session admission through an approved control; inventory active WebSocket/SFU sessions; allow a bounded completion window or explicitly end sessions; activate the verified artifact; then verify reconnect and media flows. The in-process hub/SFU state is not shared between instances, so rolling/blue-green does not by itself preserve sessions. No zero-downtime claim is supported. Stop if no safe admission/drain control exists; schedule owner-approved downtime.

Keep previous binary/frontend artifacts and their digests, migration compatibility decision and secure backup reference. Restore application artifacts only when compatible with the new schema; otherwise use the reviewed forward fix or owner-controlled restore with post-backup-write reconciliation. Confirm readiness, authorization, test account journeys, reconnect and cost/error signals during a defined watch window. Document operator, approval, observed result and rollback decision in the release manifest.
