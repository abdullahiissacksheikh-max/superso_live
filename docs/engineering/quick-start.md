# Owner quick start

Status: process guide; not technically enforced. Owner: project owner. Original evidence: 2026-12-04; documentation reconciled 2026-12-06 (static only).

| I want to | Do this |
|---|---|
| Start a feature | Write a requirement ([template](../product/README.md)), copy [TASK_TEMPLATE](../../work/TASK_TEMPLATE.md) to `work/tasks/`, add it to the [registry](../../work/TASK_REGISTRY.md), then tell the agent the task ID |
| Resume after token limits | Paste the resume prompt from [HANDOVER](../../work/HANDOVER.md) |
| Review a task | Check its acceptance list against linked evidence, re-run the listed commands, confirm a reviewer other than the author; fail → back to in-progress |
| Prepare staging | [Provisioning checklist](../environments/provisioning-checklist.md) |
| Approve a release | Complete a copy of [RELEASE_TEMPLATE](../../releases/RELEASE_TEMPLATE.md); check [gates](quality-gates.md); sign with name and date |
| Handle an incident | [Incident runbook](../operations/incidents.md) |

Illustrative examples: [task](../../work/tasks/EXAMPLE-task.md), [release manifest](../../releases/reports/EXAMPLE-release-manifest.md).

## Local Development and Staging
Run from the repository root. Needs Go, Node and `frontend/node_modules`. **Starting a backend applies pending migrations to that stage's database and requires explicit owner approval first**: back up Development first when a migration is pending.

| Stage | Frontend | Backend | Configuration |
|---|---|---|---|
| Development | http://localhost:5173 | http://localhost:8080 | `backend/.env` |
| Staging | http://localhost:5174 | http://localhost:8081 | `backend/.env.staging` |

```bash
local/superso-local.sh start development
```
```bash
local/superso-local.sh start staging
```
```bash
local/superso-local.sh start all
```
```bash
local/superso-local.sh stop development
```
```bash
local/superso-local.sh stop staging
```
```bash
local/superso-local.sh restart development
```
```bash
local/superso-local.sh restart staging
```
```bash
local/superso-local.sh status all
```
```bash
local/superso-local.sh logs all
```
`status` shows backend `/health` and `/ready` and the frontend HTTP code. Logs are in `.run/local/` (ignored). Services bind to loopback only. Use `localhost`, not `127.0.0.1`, in the browser. After code changes, `restart` rebuilds the backend. Processes do not survive a reboot.

## Select tools and authorized resources

Start with [PROJECT_INDEX](../../PROJECT_INDEX.md) → [active work](../../work/ACTIVE_WORK.md) → assigned task → acceptance. Consult the [tool decision table](tools/terminal-toolkit.md), [Infisical resource map](tools/infisical-and-clipboard.md) and [MailSlurp runbook](tools/mailslurp-testing.md) only when needed. Installation does not prove permissions, scoped identities, live email delivery or a safe environment. A documentation task needs no login, inbox, API process or secret.
