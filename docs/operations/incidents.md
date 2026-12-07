# Incident runbook

Status: proposed. Owner: project owner. Last verified: 2026-12-04 (static reading).

Detect → assess → contain → recover → verify → root cause → prevention tasks.

| Severity | Example | Response |
|---|---|---|
| SEV1 | cross-tenant exposure, credential leak, data loss, full outage | immediate; owner decides; overrides all priorities |
| SEV2 | one service down, auth failures, runaway provider cost | same day |
| SEV3 | degraded, workaround exists | scheduled |

Roles: incident lead (coordinates), operator (acts on production, owner-authorized only), scribe, owner (approvals, communication). Agents may analyse sanitized evidence; they do not act on production.

Escalate to the owner for any production change, user notification, credential rotation or restore. Preserve evidence before changing state. First checks: [troubleshooting table](../project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md).

Record with the [template](incident-template.md) and add prevention items to the [task registry](../../work/TASK_REGISTRY.md).
