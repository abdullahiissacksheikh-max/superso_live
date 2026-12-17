# Backup and restore

The project owner is responsible for backup policy and recovery-key custody. Nonproduction synthetic recovery verification was updated 12 December 2026. Shared-stage storage and migration approvals remain open.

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

## Nonproduction recovery qualification

PROG-21.BACKUP-RECOVERY-DRILL entered pending, then in-progress on 12 December 2026. Scope is an encrypted local exercise with fresh synthetic PostgreSQL data, a separate recovery identity and independent review. The root reviewer owns acceptance. The Development and Staging migration gates require their own destination, custody and restore evidence.

### Destination and custody decision

The owner designated themself as the recovery-key custodian. Record the approved destination as a nonsecret inventory reference and a stage-qualified repository path. Do not put access URLs with embedded credentials, passwords, key material, database connection strings or database contents in this runbook.

Prefer existing protected off-host storage with sufficient capacity and independent access control. One possible layout under the approved storage root is `superso-live/nonproduction/development/restic-v2/` and `superso-live/nonproduction/staging/restic-v2/`. Initialize distinct repositories with unrelated credentials, and record their nonsecret repository identities. This layout is proposed. Actual storage identity, access and cost must be confirmed against the owner's existing allocation before use.

| Option | Qualification before storing shared data |
|---|---|
| Already-owned object storage or backup service | Verify provider/account, actual repository prefix, supported restic backend, quota, expected storage/retrieval/egress charges, allowed data location and write/read/retention controls. Test with synthetic material. |
| Already-owned encrypted removable media | Two independently recoverable copies, including one physically separate from the MacBook at migration time. Record custody and free space, verify a restore from the off-host copy and keep the recovery secret separately. A continuously mounted disk on this Mac alone cannot satisfy off-host recovery. |

The engineering writer needs a stage-specific storage identity. Enforce restricted writes and independent retention protection at the storage layer; validate the chosen backend's actual grant and lock semantics with a disposable repository first. For recovery, the owner separately unlocks the stage repository with an independent restic key and the approved restore identity. An additional restic password unlocks the same repository master key. It does not enforce backend read, append or delete privileges. Keep the owner's recovery secret outside the agent/writer's access boundary and independently available if the Mac or that writer becomes unavailable. Any Infisical references must use the approved stage and narrowly qualified helper, with no owner-session fallback. Rehearse owner-controlled retrieval without revealing or hashing secret values. [Restic key management](https://restic.readthedocs.io/en/stable/070_encryption.html)

### Per-stage migration readiness

1. Bind the exact candidate, stage/project/database identity, authorized write freeze, destinations, custodian, recovery operator, maintenance window, expiry/retention and approved failure path. Establish a separate recovery target permitted to hold that stage's data. Capture source role, extension, version, ownership and grant requirements. PostgreSQL logical dumps cover one database; globals and managed-service privileges need separate mapping. [PostgreSQL logical dump](https://www.postgresql.org/docs/18/app-pgdump.html)
2. Quiesce writers and workers, including sequence changes. Use a compatible dump tool and reviewed secret injection. Stream a complete custom-format dump to the encrypted repository with fail-closed exit checks for every process; any transient plaintext spool must use approved encrypted storage with a documented cleanup lifecycle. Bind the full snapshot ID and package checksum. Preserve the existing restore manifest's table multiset and sequence evidence. Store sensitive manifests only under the same protection as the dump.
3. Have the recovery operator retrieve the exact snapshot using the owner-custodied key and independently authorized storage access. Perform the full repository data check. Restore into an isolated empty target with reviewed role prerequisites and fail-on-error transactional restore. Compare schema, data, sequences, ledger and project ownership; explicitly check effective role privileges, RLS and expected extensions. Run the supported same-candidate health and authorization smoke on the isolated restore when stage controls permit. Record elapsed time and compare against the recovery objective. [Restic repository checking](https://restic.readthedocs.io/en/stable/045_working_with_repos.html)
4. Require independent review of backup freshness after the write freeze, custodian recovery, actual target checks, rollback authority and the retained recovery point before the stage migration approval. A mismatch leaves the migration blocked. Release and Production approvals stay separate. Capture the nonsecret source/destination references, tool versions, checksum, snapshot ID, status, measurements, custodian/operator attestation and retention expiry in stage evidence.

### Disposable recovery evidence

On 12 December 2026, local qualification `b-_12tkxhv` passed all 14 named checks. The drill used PostgreSQL 18.3 and restic 0.20.0. It created one encrypted repository per synthetic stage and used separate writer and recovery passwords. The source server shut down before either restore. Both stages rejected the other stage's recovery password, passed `restic check --read-data`, recovered the pinned snapshot with its original dump checksum, and restored into a separate fresh PostgreSQL cluster through private Unix sockets. Each restored schema, ACL, RLS definition, data manifest, sequence state and migration ledger matched its source. The reader-role smoke verified permitted reads and absence of insert privilege. Corrupting a pack in a throwaway copy caused the full data check to fail. Both clusters stopped.

The synthetic databases each contained three tables and one sequence. An approved role bootstrap created the corresponding login-disabled reader on the recovery cluster before replaying the dump. Recovery checks took 2.89 seconds for the Development fixture and 2.82 seconds for Staging on the local machine. Measure full shared snapshot sizes and restore durations separately. Both logical identities ran under the same OS user. The exercise qualifies encrypted transport through a local repository and a distinct password path. An actual off-host copy, owner retrieval, protection against writer deletion, authorized storage identities, real shared backups and same-candidate shared migration readiness still require evidence.

Private evidence is under `.run/prog21-backup-drill/`. Result `b-_12tkxhv/result.json` SHA256 `29cc3b0f8e0947a6010a1d462e62cb078ecec23c07766a96a78c2ea7700288ee`; reproducible drill source `drill.py` SHA256 `e8caf086afc08e27832a8fb9154b5e1f713c0b03f746bf7e55d695ca0443c7a1`. The first attempt `b-03fq8m2t` remains failed: the damage simulation tried to alter an intentionally read-only cloned pack. The successful run used new repositories and first verified ownership of the disposable clone before adjusting its file mode. The drill supplied synthetic passwords through process memory and anonymous input pipes. It did not retain plaintext passwords after the exercise. The evidence does not authorize reusing these repositories. PROG-21.BACKUP-RECOVERY-DRILL is in approval for independent review. The per-stage migration gate remains open.

### Owner-held offline media proposal

No external physical drive was detected on this Mac during the read-only inventory. Time Machine reported an empty destination dictionary. The authorized Development and Staging Infisical root metadata each listed eight folders, with no root folder named for backups, archives or storage. This inventory cannot establish whether the owner already has suitable unattached media or existing protected storage elsewhere. No shared dump, secret listing or destination write was performed.

If the owner elects to use two existing encrypted removable volumes, reserve the proposed mount aliases below. Actual media, volume UUIDs, encryption/recovery method, capacity, free space, physical separation and allowed data scope need owner confirmation.

| Owner-held medium | Proposed Development repository | Proposed Staging repository |
|---|---|---|
| A, working copy | `/Volumes/Superso Recovery A/superso-live/nonproduction/development/restic-v2/` | `/Volumes/Superso Recovery A/superso-live/nonproduction/staging/restic-v2/` |
| B, independent off-host copy | `/Volumes/Superso Recovery B/superso-live/nonproduction/development/restic-v2/` | `/Volumes/Superso Recovery B/superso-live/nonproduction/staging/restic-v2/` |

**Proposed access and rotation.** Bind every operation to a preapproved existing mount UUID, encryption state, mountpoint and nonsecret repository ID. A matching directory name alone is insufficient; never create a missing mountpoint on the Mac's internal disk. Initialize independent repositories for each stage and medium. Give the stage-specific automated writer access only to the corresponding A repository. The owner operates B from a separately controlled account or recovery machine, keeps it offline and physically separate between verified copies, and holds separate repository recovery credentials and any volume recovery keys outside both devices. Human custody of B is the deletion boundary; a writer with filesystem write access to A could delete A's repository. Separate repository passwords alone do not prevent deletion. For an online backend, qualify its real retention/append controls with a disposable repository.

**Proposed recovery targets, pending owner approval.** Take daily snapshots and an additional frozen-source snapshot immediately before each shared migration. Keep 7 daily, 4 weekly and 3 monthly recovery points per stage as a starting policy. Propose a maximum 24-hour age for routine recovery points and 4 hours to restore service; actual capacity, throughput, travel to the off-host location and owner availability may require different targets. Before migration, bind independently verified A and B copies to the same quiesced logical source point and check restore from the B copy under the custodian's access. Independent repositories may issue different snapshot IDs; bind each ID to the corresponding artifact and approved source manifest. Restore acceptance covers source/target privileges, ledger and candidate smoke. Review available capacity against measured full dump size, retained changes and restore working space. The designated custodian approves retention changes and pruning and preserves the prior recovery point until migration and rollback-window verification are complete. No retention, cost or service objective was measured on real shared data.

On 12 December 2026 the independent reviewer reran the synthetic exercise against a new pair of repositories and two fresh private clusters. All 14 checks passed and both clusters shut down. Evidence `.run/prog21-backup-drill/b-26exr4du/result.json`, SHA256 `251603af14029900e06bd6d59a90f80692e628c72ecd7b9e9e867188e2e9dd13`. PROG-21.BACKUP-RECOVERY-DRILL moved approval → passed → done for the local qualification. Actual off-host destination, physical custody, independent real recovery and migration approvals remain open per stage.

PROG-21.BACKUP-AB-COPY moved pending → in-progress. This follow-up will exercise a copy between independently initialized local synthetic repositories A and B. Acceptance requires snapshot mapping, credential separation, recovery with A offline, and independent review. Real media custody remains a separate gate.

The proposed `/Volumes` destinations are outside the current workspace authorization. Before any real backup or restore, obtain owner authorization for the exact stage, medium and volume UUID, repository path, scope of data to transfer and isolated restore target. A later shared migration requires its own approval after recovery verification. Superso Core’s S3 storage provider currently reports its storage operations as unimplemented. Application storage settings and Cloudinary support provide no evidence of an available backup repository or enforceable retention.

### Transfer from A and recovery from B

The custodian's copy process needs approved read/decrypt access to the exact A snapshot and write access to that stage's B repository. Initialize B as a distinct repository and key set; copying the A chunker parameters can preserve deduplication. Copy the full pinned A snapshot ID with `restic copy`, record B's own repository and snapshot IDs, check its recorded original snapshot and tree, then perform full data verification and recover using B's snapshot ID. Source bytes are read, decrypted and re-encrypted for B, which matters when sizing storage and assessing network transfer costs. Verify that the automated A writer cannot unlock or delete B. [Restic snapshot copying](https://restic.readthedocs.io/en/stable/045_working_with_repos.html#copying-snapshots-between-repositories)

Synthetic full-schema run `ab-ei70qdde` passed 53 checks with candidate `7b444a5c`, PostgreSQL 18.3 and restic 0.20.0. Each stage used independently initialized repositories A and B. Both B snapshots referred to the selected A snapshot ID with a matching tree and a distinct B snapshot ID. Repeating the exact copy left one B snapshot. B rejected the A password. Before B recovery, the source cluster was stopped, the configured A directory was moved and the moved directory made inaccessible; an actual read failed with a permission error. The recoveries then used only B's location, key and pinned snapshot. This exercised local process access under one macOS user, without an actual physical unmount or independent human custody.

| Disposable stage | A snapshot prefix | B snapshot prefix | Database recovered from B |
|---|---|---|---|
| Development | `6d67a99c0b4b50` | `579322f95ae5c4` | 126 tables, 5 sequences, 90 ledger entries |
| Staging | `26a307d3380a1b` | `decb16c0aea459` | 126 tables, 5 sequences, 90 ledger entries |

For each restored stage, the full B repository data check and dump checksum passed. An atomic restore into a fresh database matched the source schema (including ownership and ACL definitions), canonical rows and sequence-state manifest, ordered migration ledger, extension versions and synthetic project ownership. Four sequences came from Core and the fifth was a called fixture sequence. Recreating its login-disabled reader role before restore demonstrated the explicit role-global prerequisite; the restored role could read the sequence and lacked update privilege. The candidate ran on each source and restore with workers disabled and the existing localhost-only API sandbox. Health and readiness passed, guest access to the protected admin route was denied, and the restored synthetic owner authenticated and reached that route. Same-binary preflight on both restores reported a compatible ledger and zero pending migrations. Both private PostgreSQL clusters stopped. The exercise reused each stage’s generated application signing and API encryption settings in process memory. Real recovery must also establish that the approved stage-specific application decryption keys and other required settings can be retrieved independently from their custodians; possession of the restic recovery secret covers only the repository. Validate a representative authorized read of encrypted application material in the approved isolated restore before migration.

Reproduce in new disposable repositories with `python3 -B .run/prog21-ab-drill/drill.py` from the workspace. Source SHA256 `d686fecc9123ec6060d2496c7c3f3f9663c004ff05be267703ef1887b88d2948`; result `.run/prog21-ab-drill/ab-ei70qdde/result.json` SHA256 `682d46f3f38f92a887385822643b1ff5796af276afadfb5dd3497b739f5e05e9`. Two earlier attempts remain failed: the first used the wrong synthetic owner setup-code encoding, and the second omitted the explicit fifth test sequence. PROG-21.BACKUP-AB-COPY is in approval for independent review.

The independent reviewer ran the complete A/B exercise again with fresh stage identities, repositories, snapshot IDs and PostgreSQL clusters. All 53 checks passed and both servers stopped. Evidence `.run/prog21-ab-drill/ab-5ydeowpl/result.json`, SHA256 `9d77ff87b30df95edfec197d29fbbdd3730b141f22cc6b2c3951f0b1c0d3b23f`. PROG-21.BACKUP-AB-COPY moved approval → passed → done for the disposable exercise. The four real repository paths remain proposals; exact destination and transfer authorization, real owner-controlled recovery and the subsequent separate migration approval remain outstanding.

**Owner disposition, 12 December 2026.** The owner retains key custody and has deferred designating any physical media or protected storage destination until a future infrastructure change. Keep the proposal and synthetic results for activation. No shared transfer or migration is authorized by this disposition.

## P4.1 — Automated encrypted backup to Contabo S3 (canonical convergence implementation)

**Status: implementation complete, pending owner activation.**  
Recorded 2026-12-15 on `feature/canonical-convergence`.

Scripts and unit templates are in `deploy/backup/`. Local evidence: `restore-drill.sh` against a disposable cluster and MinIO, 10 of 10 checks (16 December 2026). No real off-host repository, host or unit has been exercised.

| File | Install as |
|---|---|
| `pg-backup.sh` | `/usr/local/bin/superso-pg-backup.sh` |
| `pg-backup.service`, `pg-backup.timer` | `/etc/systemd/system/superso-pg-backup@.service`, `.timer` (daily 02:00 UTC) |
| `pg-backup-alert.service` | `superso-pg-backup-alert@.service` (runs on failure or timeout) |
| `pg-backup-freshness.service`, `.timer` | `superso-pg-backup-freshness@.service`, `.timer` (alerts when the newest dump is over 26 h old) |
| `pg-backup-env.template` | `/etc/superso/backup-<stage>.env`, mode 400, root-owned |
| `create-backup-role.sql` | run once per cluster as a superuser |

The script streams `pg_dumpall --globals-only` and `pg_dump --format=custom` straight into restic, so no plaintext copy reaches disk and a failed dump creates no snapshot. It needs restic 0.17 or newer (distribution packages may be older) and GNU `timeout`.

**Owner activation requirements (not yet authorized):**
1. Dedicated bucket (`superso-backups`) and key pair, unrelated to application storage.
2. **Deletion protection.** Pruning needs delete permission, so a compromised host could erase every backup. Enable bucket versioning or object lock, or give the host a key that cannot delete, set `RESTIC_PRUNE=0` and prune from the recovery operator's machine. Verify the chosen behaviour on the real provider.
3. OS user `superso-backup` without a shell. `restic-password-<stage>` and `pgpass-<stage>` are mode 400 and owned by that user.
4. `restic init`, then `restic key add` for a second passphrase that the owner keeps off the host. Without a passphrase the backups cannot be read.
5. Keep, separately from the database backup: the API's `JWT_SECRET` and other environment settings (stored provider keys are encrypted with keys derived from them and are unrecoverable without them), unit and proxy configuration, and any files held by the local storage provider.
6. Role passwords are not in the dump (`--no-role-passwords`): after a restore, set them again.
7. Set `ALERT_WEBHOOK_URL` (receives `{"text": ...}`), enable both timers, run the service once, and confirm a test alert arrives.
8. Quarterly: restore into an isolated cluster and run `restic check --read-data`.

**Separation from application S3:** Backup credentials must be independent of `storage_provider_configs`; the backup bucket must not be listable from application keys.

### Candidate physical recovery and retention

The logical job defaults to no deletion for every stage. Enable pruning only with approved stage retention and successful independent restore evidence. Physical snapshots and WAL have separate retention. Never apply logical pruning to them. Preserve each retained base, all required WAL and timeline history through the recovery horizon and a separately verified copy before operator-approved removal. Monitor archive lag, disk usage, restic failures and replication slots.

Use an independent encrypted restic repository per stage and cluster lineage, single archiver, no external tablespaces. Supply STAGE, CLUSTER_ID (decimal PostgreSQL system identifier), RESTIC_REPOSITORY and RESTIC_PASSWORD_FILE to PostgreSQL itself as well as the backup runner. Protect file permissions and use absolute executable paths or a restricted service PATH. Use a new repository on a fork. Configure archive_mode, archive timeout to meet approved recovery objectives and archive_command invoking `pg-physical.sh archive %p %f`. Run `pg-physical.sh base` using the same PostgreSQL endpoint for psql and pg_basebackup with replication and system identifier read permissions, sufficient wal_keep_size and a matching PostgreSQL major version.

Verify the repository and pin the full base snapshot ID. Run `pg-physical.sh extract ID EMPTY_DIRECTORY` into an offline 0700 target. Discard any partial extraction. Review restored settings, isolate all networks and disable outgoing archival. Set restore_command to `pg-physical.sh restore %p %f`, set UTC recovery_target_time, use pause for operator inspection, create recovery.signal, then start in isolation. Require positive target evidence, ledger and application data checks, file and artifact reconciliation and independent key recovery before promotion. Never promote past a gap. See deploy/backup/pitr-drill.sh for the disposable automated promotion test. Its synthetic key uses a separate encrypted repository. Live custodian recovery, off-host durability, application key validation, RPO and RTO still require stage qualification.

The offline superso-pg-physical@ timer template schedules one encrypted base each day at 03:00 UTC with up to ten minutes of jitter. The paired service expects pg-physical.sh installed as /usr/local/bin/superso-pg-physical.sh and a private /etc/superso/physical-STAGE.env with the physical repository, cluster, stage and PostgreSQL connection references. A stage mismatch stops the job. Keep separate scoped identities for logical dumps, physical replication, PostgreSQL archival and recovery. The failure unit uses the corresponding logical alert configuration. Enable only after approval, monitoring, permissions, storage capacity and a complete restore drill. Inspect timer history and the age of the last complete physical base separately from logical freshness.
