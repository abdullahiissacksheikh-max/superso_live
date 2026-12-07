# Local environment accounts

Status: owner-approved mapping, 2026-12-04. Owner: project owner. Scope: local Development and Staging only. Passwords are **not** here: they are in `local/.env.accounts` (ignored by Git, mode 0600).

| | Development | Staging |
|---|---|---|
| Neon project | `superso-development` | `superso-staging` |
| Configuration | `backend/.env` | `backend/.env.staging` |
| Frontend | http://localhost:5173 | http://localhost:5174 |
| Backend | http://localhost:8080 | http://localhost:8081 |
| Super Admin | abdullahiissack252@gmail.com | casaam7@gmail.com |
| Developer | himad@gmail.com (stored role `admin`, owns existing projects) | abdishakurissack252@gmail.com |

Development also contains a second developer, abdishakurissack252@gmail.com, created during verification before this mapping was given. It is not the designated Development account. It was not removed.

## Commands (future authorized runtime task only)

Starting or restarting the API applies migrations. Obtain owner authorization first. ENG-GOV-NEXT runs none of these commands and retrieves no credentials.

## Runner reference
```bash
local/superso-local.sh start development
```
```bash
local/superso-local.sh stop development
```
```bash
local/superso-local.sh restart development
```
```bash
local/superso-local.sh start staging
```
```bash
local/superso-local.sh stop staging
```
```bash
local/superso-local.sh restart staging
```
```bash
local/superso-local.sh status all
```

## Authentication verification
1. `status all` shows 200 for health, ready and frontend.
2. In the stage's frontend, sign in as its Super Admin: `/admin` loads. Sign out.
3. Sign in as its Developer: `/dashboard` loads; `/admin` redirects away; Super Admin APIs return 403.
4. Reload keeps the session; sign out gives 401.
5. A session from one stage is refused (401) by the other.

## Isolation rules
- Use only the accounts of the stage you are testing. Never copy accounts, data, secrets or env files between stages.
- Never use these credentials against Production.
- Do not reset passwords, delete accounts or reopen first-owner setup without explicit owner approval.
- Never write passwords into source, documentation, tests, logs, commits or chat.
- A wrong password: stop and ask the owner; do not try variations.
