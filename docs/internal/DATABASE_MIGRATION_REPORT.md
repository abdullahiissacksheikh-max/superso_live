# Neon to VPS migration

**Production migration BLOCKED.** Operator-supplied source is Neon `neondb` (PostgreSQL 18.6, approximately 46 MB). The existing target is `superso_production` owned by `superso_live` on the VPS (PostgreSQL 18.6 per the handoff). VPS PostgreSQL was observed listening on loopback TCP 5432. Authenticated target identity, emptiness and effective grants are unverified. Source credentials were not used. No production backup, restore, write freeze or cutover occurred.

**Synthetic restore PASS.** `deploy/production/rehearse-restore.sh` started an isolated PostgreSQL 16.13 cluster and used the real Go API to apply migrations. It created a synthetic owner and project, produced a custom-format dump and restored it atomically with `--no-owner --no-acl`. Schema, 87 per-table counts, sequences, migration history and project ownership matched. Comparison normalized PostgreSQL's equivalent varchar-array-to-text casts. The disposable dump SHA-256 was `e2e1ebe78ac5baf50f371e92960785a165ec19dad4d477957c98a266b82b9607`. The rehearsal removed its temporary cluster and dump.

Use the PostgreSQL 18 client for the real source. The local rehearsal client cannot dump a PostgreSQL 18 server. Verify source/target server versions, extensions, ownership and source database identity after private credential provisioning. [PostgreSQL 18 pg_dump](https://www.postgresql.org/docs/18/app-pgdump.html)

After approval, take a consistent custom-format dump using private connection configuration, verify its manifest and encrypted off-VPS copy, inspect the archive for Neon-specific objects, and rehearse an atomic restore into an isolated PostgreSQL 18 database. Verify actual table and critical row counts, role grants, sequence state, migration history and representative data. Freeze writers for the final snapshot and validate the final restore before the separate cutover gate. The startup migrations are part of cutover and must be accounted for in rollback. [PostgreSQL 18 pg_restore](https://www.postgresql.org/docs/18/app-pgrestore.html)

Strict SSH verified that VPS `pg_dump` and `pg_restore` are both PostgreSQL 18.6. Their presence does not verify the server version or database privileges.

## Live prerequisite recheck and PostgreSQL 18 rehearsal

| Status | Scope and observed evidence |
|---|---|
| PASS | VPS, 2026-11-04 20:41:19 UTC. Strict-host-key SSH reached the existing host. `pg_lsclusters` listed `18/main` online. `pg_isready -h 127.0.0.1 -p 5432` returned accepting connections. `ss -H -lnt '( sport = :5432 )'` showed only `127.0.0.1:5432` and `[::1]:5432`. `pg_dump --version` and `pg_restore --version` both reported 18.6. This is unauthenticated server reachability. |
| PASS | VPS, 2026-11-04 20:41:19 UTC. `stat` confirmed `deploy` ownership and modes 0700 on `/home/deploy/.config/superso` and 0600 on `api.env`. A redacted check matched the configured URI scheme, host, role, port, database and loopback SSL mode to the intended target. |
| BLOCKED | The same redacted check found the target password placeholder and empty existing signing/encryption settings. No target identity, extensions, grants or data queries were run. The operator can replace `YOUR_PASSWORD` and privately supply the existing key material in `/home/deploy/.config/superso/api.env`. |
| PASS | VPS isolated fixture, 2026-11-04 20:42:33 UTC. A fresh deploy-owned PostgreSQL 18.6 cluster used a private Unix socket and an empty `listen_addresses`. It imported the Go API-generated synthetic fixture, then ran the backup, encryption and atomic restore commands below with a non-superuser fixture owner. Decrypted archive matched byte-for-byte. Schema, 87 public tables and their counts, 64 migration records, sequence state, extensions, table ownership and fixture project-to-developer link matched. Encrypted fixture SHA-256 was `fc047e625a790136b3315c147707aa71f78a14e49294fbb81591e55ca890475e`. At 20:42:42 UTC, no temporary fixture directories remained and the existing port 5432 still reported accepting connections. |
| BLOCKED | The Neon source has no confirmed rotated credential available in a private connection source. The approved encrypted off-VPS destination and its access are also pending. No real backup, off-VPS copy or source inspection was attempted. |
| BLOCKED | Production restore requires explicit migration approval and confirmation that the authenticated target is the intended empty database with the required extension owners and grants. Cutover is a separate approval after verification. |
| NOT TESTED | Real-source object inventory, schema and row comparisons, Neon-specific ACL/RLS, app integration against the restored target, off-VPS retrieval and restore, and rollback against actual production data. |

The PostgreSQL 18 rehearsal used these commands in the temporary cluster. The key was synthetic, used from a file descriptor and removed with the cluster.

```sh
pg_dump -Fc -U fixture_app -f "$work/pg18.dump" source_fixture
gpg --batch --pinentry-mode loopback --passphrase-fd 3 --cipher-algo AES256 \
  --symmetric --output "$work/pg18.dump.gpg" "$work/pg18.dump" 3<"$work/throwaway-key"
gpg --batch --pinentry-mode loopback --passphrase-fd 3 --decrypt \
  --output "$work/decrypted.dump" "$work/pg18.dump.gpg" 3<"$work/throwaway-key"
cmp "$work/pg18.dump" "$work/decrypted.dump"
pg_restore --exit-on-error --single-transaction --no-owner --no-acl \
  -U fixture_app -d restored_fixture "$work/decrypted.dump"
cmp "$work/source_fixture.manifest" "$work/restored_fixture.manifest"
cmp "$work/source_fixture.schema" "$work/restored_fixture.schema"
```

The rehearsal generated the comparison schema with `pg_dump --schema-only --no-owner --no-acl` and removed only the per-run psql restriction tokens. Separate catalog queries compared ownership and extension versions. The rehearsal used no production credentials, no public test listener, no pre-existing database and no off-VPS destination.

Local synthetic command output retained at `/tmp/superso-db-check.aIkcVH/remote.log`. The log contains no production data or credentials.

## Row-content verification before cutover

`deploy/production/restore-data-manifest.sql` produces a read-only, order-independent SHA-256 fingerprint and count for each physical application table, plus both sequence value and called state. Use authorized roles with full application-table visibility and sequence read access. RLS filtering fails the command rather than producing an incomplete manifest. Keep the manifests private.

After the source write freeze, with the target API still stopped, use privately configured libpq service names and an operator-managed password file. For each side, run `psql -X -qAt -v ON_ERROR_STOP=1 -f deploy/production/restore-data-manifest.sql`, redirecting output into a separate mode-0600 manifest under a private directory. Use `cmp -s` and investigate any differences before cutover. Use the same PostgreSQL major version. Check schema, ownership/grants, extensions, views, indexes, migration state and any large objects separately. The manifest covers physical table rows and sequences and does not substitute for those checks.

**PASS, local fixture at 2026-11-04 20:50:44 UTC.** PostgreSQL 16.13 source and atomic dump/restore target produced three identical entries for two physical tables and an identity sequence. The fixture included duplicate rows, a leaf partition, a NULL and a nonstandard array lower bound. Updating only the target array lower bound changed the manifest. Raw fixture row values were absent from output. This command has yet to run on production data.

## Superso Live follow-up, 2026-11-05

| Status | Observed result |
|---|---|
| PASS | At 03:32:47 UTC, strict-host-key SSH showed the PostgreSQL `18/main` cluster online. `pg_isready -h 127.0.0.1 -p 5432` accepted connections and `ss -H -lnt '( sport = :5432 or sport = :8080 or sport = :443 )'` showed only the IPv4 and IPv6 loopback listeners on 5432. Installed PostgreSQL server executable and both dump/restore clients report 18.6. A SQL query of the running server version is still pending authenticated access. |
| PASS | The private staged environment at `/home/deploy/.config/superso/api.env` is deploy-owned, mode 0600, and its directory is 0700. A redacted parse found exactly one `DATABASE_URL` assignment targeting the intended VPS PostgreSQL host, database, role and SSL mode, zero Neon-specific setting names and zero assignments referencing a Neon hostname. |
| PASS | The repository unit's sole `EnvironmentFile` is the staged path above. The example has one local PostgreSQL connection template. The frontend production file has no database URL. The Git-ignored development file `backend/.env` has a Neon connection reference and was preserved. No development values were printed or used. |
| BLOCKED | The staged file still contains the target password placeholder. Existing signing and encryption key material is absent. At 03:32:47 UTC, `systemctl show superso-api --property=LoadState,ActiveState,FragmentPath` returned `LoadState=not-found`, `ActiveState=inactive`, and an empty fragment path. At 03:33:27 UTC, no `/opt/superso`, `/etc/superso`, or `/etc/default/superso-api` existed. There is no installed production API runtime whose database connection can be verified or switched. |
| NOT TESTED | Authenticated target identity, database owner, effective role privileges, extensions, existing schema/migration history and production data integrity. No database queries using the unconfigured role password and no Go API startup were attempted. |

The operator can privately edit `/home/deploy/.config/superso/api.env` and replace only the `YOUR_PASSWORD` placeholder, then provision the existing signing and encryption material there. The source rotation, off-VPS backup destination, migration approval and separate production cutover approval remain pending as described above. No VPS environment file, database or service was modified during this recheck.
