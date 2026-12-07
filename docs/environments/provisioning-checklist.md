# Owner-operated provisioning and verification checklist

Owner: project owner. Documentation reviewed: 2026-12-06; checks below are historical unless separately dated.

Status: partly performed (database items, 2026-12-04; evidence in [environments](environments.md)). Record sanitized evidence (identifiers, pass/fail, date, operator) — never connection strings.

- [ ] Rotate any exposed Neon credential.
- [x] Choose option A, B or C; approve ADR-0002.
- [x] Distinct staging project and role; distinct development role (both are database owners).
- [ ] Confirm the console rename to `superso-development` and the name `superso-staging`.
- [x] Record each target's non-secret identity (project, branch, database, role).
- [x] Development and staging refuse each other's password.
- [ ] Production isolation remains pending owner verification. Do not request access or fingerprint comparisons; no Production probe is authorized.
- [x] Development and staging secrets set and different from each other.
- [x] Replacement of the Development `JWT_SECRET` declined; current value kept (owner, 2026-12-04).
- [ ] Production isolation: pending owner verification. Any future rotation requires separate approval, impact analysis and restore plan; preserve the accepted Development JWT decision.
- [ ] Set `VITE_API_URL` for the staging build; confirm assets contain no production API host in use.
- [ ] Decide staging URL and CORS needs: a new **dashboard** origin is a code change (`dashboardOrigins`); SDK routes `/v1` accept any origin and rely on per-key Allowed Domains.
- [ ] Load synthetic fixtures only; no real users copied.
- [ ] Configure capture/sandbox providers; confirm no live SMS, email, payment or AI keys.
- [ ] Confirm runtime parity (Go, Node, PostgreSQL major versions) and record differences, including runtime mode.
- [ ] Run [staging gate](../engineering/quality-gates.md) and file results under `releases/reports/`.
- [ ] Mark staging verified only when all items have evidence.

## Future evidence requirements

Record candidate digest, stage, operator, date, nonsecret target identity and actual outcome for every new check. Existing checkboxes preserve the 4 December evidence; they are not new verification. Infisical scoped access, secret writes/Production denials, MailSlurp quota and clipboard controls remain pending; see [tool resource runbooks](../engineering/tools/README.md). Startup runs migrations and needs owner approval.
