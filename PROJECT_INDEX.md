# Project index

| Area | Entry |
|---|---|
| Status | [PROJECT_STATUS](PROJECT_STATUS.md), [CHANGELOG](CHANGELOG.md) |
| Agent rules | [AGENTS](AGENTS.md), [CLAUDE](CLAUDE.md) |
| Owner quick start | [quick start](docs/engineering/quick-start.md) |
| Product | [vision and requirements](docs/product/README.md), [roadmap](docs/product/roadmap.md) |
| Architecture | [system](docs/architecture/system.md), [API](docs/architecture/api.md), [data](docs/architecture/data.md) |
| Design | [design system](docs/design/design-system.md), [research](design-research/README.md) |
| Psychology / DX | [developer experience](docs/psychology/developer-experience.md) |
| Security | [security](docs/security/security.md) |
| Tooling | [toolkit index](docs/engineering/tools/README.md), [terminal playbook](docs/engineering/tools/terminal-toolkit.md), [AI/MCP](docs/engineering/tools/ai-context-and-mcp.md), [Infisical/clipboard](docs/engineering/tools/infisical-and-clipboard.md), [MailSlurp](docs/engineering/tools/mailslurp-testing.md), [Beads/jj](docs/engineering/tools/beads-and-jj.md) |
| Documentation governance | [placement/protection and validation](docs/engineering/documentation-policy.md), [root disposition](work/initiatives/ENGINEERING-FINAL-INTEGRATION/disposition.md) |
| Final integration | [status](work/initiatives/ENGINEERING-FINAL-INTEGRATION/STATUS.md), [evidence](work/initiatives/ENGINEERING-FINAL-INTEGRATION/verification.md) |
| Engineering | [SDLC](docs/engineering/sdlc.md), [testing](docs/engineering/testing.md), [gates](docs/engineering/quality-gates.md), [Git](docs/engineering/git-policy.md), [AI workflow](docs/engineering/ai-workflow.md) |
| Environments | [matrix](docs/environments/environments.md), [provisioning](docs/environments/provisioning-checklist.md), [local accounts](docs/environments/accounts.md), [development example](config/development/.env.example), [staging example](config/staging/.env.example), [production example](config/production/.env.example) |
| Production authority | [Production Infrastructure Master Runbook](docs/operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md), [operations index](docs/operations/README.md) |
| Operations | [CI/CD](docs/operations/cicd.md), [release](docs/operations/release.md), [migrations](docs/operations/migrations.md), [deployment](docs/operations/deployment.md), [backup](docs/operations/backup-restore.md), [monitoring](docs/operations/monitoring.md), [incidents](docs/operations/incidents.md), [incident template](docs/operations/incident-template.md) |
| Decisions | [ADRs](docs/decisions/README.md) |
| Services | [service map](docs/services/README.md) |
| Functions implementation | [service](docs/services/functions.md), [live checkpoint](work/initiatives/SUPERSO-FUNCTIONS/STATUS.md), [worker activation](docs/operations/functions-worker-activation.md), [canonical blueprint](SUPERSO_FUNCTIONS_RESEARCH/23_IMPLEMENTATION_HANDOVER.md) |
| Work | [registry](work/TASK_REGISTRY.md), [active](work/ACTIVE_WORK.md), [handover](work/HANDOVER.md), [task template](work/TASK_TEMPLATE.md) |
| Operational readiness | [OPS status](work/initiatives/OPS-READINESS/STATUS.md), [verification](work/initiatives/OPS-READINESS/verification.md), [operational/publisher completion](work/initiatives/OPS-READINESS/operational-completion.md) |
| Current governance | [ENG-GOV-NEXT](work/initiatives/ENG-GOV-NEXT/STATUS.md), [verification](work/initiatives/ENG-GOV-NEXT/verification.md), [disposition](work/initiatives/ENG-GOV-NEXT/disposition.md) |
| Initiatives | [INIT-ENG-GOV-001](work/initiatives/INIT-ENG-GOV-001/STATUS.md) ([verification procedure](work/initiatives/INIT-ENG-GOV-001/verification.md)), [AUTH VNEXT](AUTH_VNEXT_STATUS.md) |
| Official SDK skills | [sources/distribution](skills/README.md), [living policy](docs/engineering/sdk-skills.md), [mission status](work/initiatives/SDK-SKILLS/STATUS.md) |
| Releases | [registry](releases/RELEASE_REGISTRY.md), [template](releases/RELEASE_TEMPLATE.md), [illustrative manifest](releases/reports/EXAMPLE-release-manifest.md) |
| Examples | [illustrative task](work/tasks/EXAMPLE-task.md) |
| Audit | [engineering system audit](SUPERSO_ENGINEERING_SYSTEM_AUDIT.md), [core architecture, security and dual SDK audit (AUDIT-01)](audits/superso_core_sdk_architecture/README.md), [general-purpose architecture plan (ARCH-01)](audits/superso_general_purpose_architecture/README.md), [ARCH-01 implementation status and final reports](audits/superso_general_purpose_architecture/implementation/MASTER_EXECUTION_STATUS.md), [external-API parity gate](local/engineering-tools/parity/parity_gate.py) |

## Existing documentation (kept in place)
- API references: [auth](docs/auth.md), [database](docs/database.md), [realtime](docs/realtime.md), [storage](docs/storage.md), [notification](docs/notification.md), [media](docs/media.md), [AI](docs/ai.md), [WaafiPay](docs/payment-gateways/waafipay.md), [Stripe](docs/payment-gateways/stripe.md)
- Guides: [project master](docs/project-knowledge/01-PROJECT-MASTER-GUIDE.md), [production](docs/project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md), [VPS operations](docs/project-knowledge/SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md)
- Historical reports: `docs/internal/`, `acceptance/`, `design-research/`
- AUTH VNEXT set: [status](AUTH_VNEXT_STATUS.md), [handover](AUTH_VNEXT_RELEASE_HANDOVER.md), [tests](AUTH_VNEXT_TEST_REPORT.md), [security](AUTH_VNEXT_SECURITY_AUDIT.md), [architecture](AUTH_VNEXT_ARCHITECTURE.md), [contract diff](AUTH_API_CONTRACT_DIFF.md), [provider matrix](AUTH_PROVIDER_POLICY_MATRIX.md), [OTP cost](AUTH_OTP_COST_POLICY.md), [SDK compatibility](AUTH_SDK_COMPATIBILITY.md), [skill addendum](AUTH_SDK_V052_SKILL_ADDENDUM.md), [mission](work/initiatives/AUTH-VNEXT/mission.md)
- Other: [brand assets](brand-assets/ASSET-MANIFEST.md), [frontend](frontend/README.md), SDK READMEs [JS](supersosdk/README.md) / [Flutter](superso_flutter_sdk/README.md)

## Programmable infrastructure mission

[Canonical architecture workstream and evidence](work/initiatives/PROGRAMMABLE-PLATFORM/STATUS.md) — Stage A approved; Stage B implementation in progress. Current recoverable checkpoint is linked from workstream status.

## Functions platform mission

Functions continuation (2026-12-12T17:21:24.393668+00:00): canonical [checkpoint](work/initiatives/SUPERSO-FUNCTIONS/RESUME_CHECKPOINT.json) and [status](work/initiatives/SUPERSO-FUNCTIONS/STATUS.md) record bounded download/log/diagnostic reviews, active external applications and client-tool qualification, and exact unresolved verification holds. All 17 parent tasks and 126 full specification gates remain open. No coordinated release, publication or Production deployment is authorized by local component results.
