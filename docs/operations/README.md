# Operations documentation index

Status: current navigation, 7 December 2026. Owner: engineering lead. This index registers existing knowledge; it grants no Production action.

**Authoritative Production release reference:** [Production Infrastructure Master Runbook](SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md). It covers existing SSH/deploy keys, VPS source/build/runtime layout, Go/frontend builds, PostgreSQL startup migrations, Nginx/domains, systemd, release scripts/artifacts, backup/isolated restore, activation, health/readiness, rollback and release recording. Follow its evidence tags and stop conditions; its earlier observations are not fresh checks by this integration.

| Need | Canonical reference |
|---|---|
| Approved Production release or rollback | [Master Runbook](SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md), [deployment boundaries](deployment.md) |
| R1 storage release package (prepared, not executed; owner authorization required) | [R1 runbook](../../deploy/production/r1/R1-RUNBOOK.md) |
| R2 Functions production API package (prepared, not executed; owner authorization required) | [R2 deploy runbook](../../deploy/production/r2/R2-DEPLOY-RUNBOOK.md) |
| SDK decisions, publication and release evidence | [release management](release.md), [release registry](../../releases/RELEASE_REGISTRY.md) |
| Backup, migrations, monitoring and incidents | [backup](backup-restore.md), [migrations](migrations.md), [monitoring](monitoring.md), [incidents](incidents.md) |
| Existing delivery versus optional unattended automation | [CI/CD classification](cicd.md) |
| Credential-tool availability and scoped security | [Infisical/clipboard](../engineering/tools/infisical-and-clipboard.md) |
| Environments and future change gates | [environment matrix](../environments/environments.md), [SDLC](../engineering/sdlc.md) |
| Current unfinished work/owner actions | [OPS status](../../work/initiatives/OPS-READINESS/STATUS.md), [single owner-action register](../../work/initiatives/OPS-READINESS/verification.md#consolidated-owner-decision-checklist) |

Superso shares host dependencies with Miftax; do not change Miftax as part of a Superso release. Operator-driven deployment is established with historical successful release evidence. Unattended deployment, automatic Flutter publishing and first npm OIDC validation are separate capabilities/future events, not prerequisites for unrelated feature work. Preserve actual security, candidate, migration, backup, Staging and owner release gates.
