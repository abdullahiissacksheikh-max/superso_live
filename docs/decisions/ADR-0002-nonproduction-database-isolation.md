# ADR-0002: Separate non-production databases
- Status: approved
- Date: 2026-12-04
- Approval (owner, date): project owner, 2026-12-04 (in session)
## Context
The first mission input described identical Development and Staging connection strings; the owner then created a separate staging project. Startup applies migrations and runs queue workers, so one stage can change or act on the other's data.
## Options
Separate Neon projects; branches with separate roles; databases in one branch. Tradeoffs: [environments](../environments/environments.md).
## Decision
Development: existing Neon project `superso`, renamed `superso-development`, data preserved. Staging: new independent project `superso-staging`, own credentials, synthetic data only. Production: existing VPS PostgreSQL, unchanged.
## Consequences
Two targets to administer; staging becomes a trustworthy gate.
