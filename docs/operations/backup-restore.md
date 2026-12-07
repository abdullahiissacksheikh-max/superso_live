# Backup and restore

Status: existing evidence and proposed policy. Owner: project owner. Last verified: 2026-12-04.

Documentation reviewed 2026-12-06; historical evidence below is not re-executed.

## Existing evidence
- Artifact backup reported 2026-11-14 (frontend, binary, Nginx): **no verified database backup**.
- [Synthetic restore rehearsal script](../../deploy/production/rehearse-restore.sh) and [data manifest](../../deploy/production/restore-data-manifest.sql); [history](../internal/VPS_SECURITY_BACKUP_REPORT.md). A rehearsal on synthetic data does not prove production recovery.
- Current production backup schedule, freshness and off-host copy: **unknown**.

## Proposed policy (owner to approve)
| Item | Proposal |
|---|---|
| Frequency | daily logical dump plus pre-release dump; set RPO/RTO first |
| Retention | 7 daily, 4 weekly, 3 monthly |
| Protection | encrypted, off-VPS copy, separate key custody, restricted access |
| Also keep | roles/grants, unit, Nginx config, environment file and encryption keys (separately, secured) |
| Rehearsal | quarterly restore into an isolated database; compare counts, ledger, sequences, grants; start the API against it |
| Evidence | date, source identity, checksum, size, duration, result, operator |
| Alerting | on failure or staleness |

Restoring production is an owner-controlled operation.

## Recovery evidence boundary

AUTH vNext reports later disposable PostgreSQL dump/restore and forward-migration fixtures; see [test report](../../AUTH_VNEXT_TEST_REPORT.md). These qualify local synthetic recovery behavior only, not Production freshness, off-host custody or RPO/RTO. Never hash or print actual secret values. A nonsecret artifact checksum may identify a protected backup, while its contents/credentials remain in restricted storage. Restore drills require authorization, an isolated target, synthetic or approved sanitized data, retained source snapshot, schema/row/constraint checks and an exact candidate smoke result. Documentation mission performs none.

Restic, age and sops availability is not a configured backup job; see [tool inventory](../engineering/tools/terminal-toolkit.md). Destination, retention, encryption-key recovery, permissions, schedule, alerting and restore operator are owner decisions before implementation.
