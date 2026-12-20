# Offline qualification templates

Activation requires owner review under D03. These files are deliberately outside .github/workflows. Neither template deploys. Run actionlint on both YAML files and run `python3 -B ci/test_qualification.py`. Use Python 3.11 or newer.

Qualification builds each Linux command and requires reviewed rendered Functions service units, dashboard output, a protected offline reviewer public key, pinned Flutter archive and signed receipts. Compare the package list with the exact integrated inventory. Hold 011 until a new reviewed policy and matching verifier are approved. A Linux runner needs local PostgreSQL on PATH. Go tests that depend on non-hosted fixtures must be run in isolated qualification jobs on the identical commit. A reviewer may attest only after checking the passing reports for every named test. The detached SHA256 signature covers the exact bytes returned by qualification.fixture_statement, including the full lowercase revision and sorted JSON array of [Go package, test name] pairs for the hosted deferrals. An unreviewed change to that list fails the gate. No empty results, failed packages or truncated tests qualify. Flutter and migration receipt text is defined by verify-receipt. Never commit a private key.

The first job produces only a quarantine artifact. Independently validate all binaries, units, receipts and origin before signing provenance.txt offline. This binds platform, full commit and archive SHA256. Use verify-artifact.yml with the original run ID, artifact ID and signature on the same protected revision. It recomputes the statement from the bytes. No switch is authorized by verification. Use the locked rehearsal entry point below for isolated switch exercises. Production is outside this workflow.

The integrated renderer defines four nonproduction roles including the independent authority. Only after coordinated integration, provide the reviewed non-secret render specification in QUALIFICATION_ROLE_SPEC_B64 and its separate SHA-256 pin in QUALIFICATION_ROLE_SPEC_SHA256. Pin the exact Linux binary and unit template bytes. Invoke the renderer in isolated Python mode. Include worker, launcher and artifact gateway with matching stage and prechecks, plus API and Media. The diagnostic functions-fixture stays out of release archives. The seven Functions commands include three guest tools and the fixture. Six ship alongside API, the dedicated migrator, index worker and Media worker. Validate the final inventory against source. A review copy cannot authorize host installation. Production requires a separate reviewed unit set.

## Isolated staged switch

Run `python3 -B ci/test_qualification.py` for a disposable rehearsal. The test
uses synthetic ELF headers, temporary signing keys, SQLite dump/restore and
additive SQL, and separate loopback readiness checks. It does not install
services or apply a Superso migration. PostgreSQL migration, encrypted backup,
restricted service startup and host recovery drills remain separate evidence.

The library entry point `qualification.rehearse` accepts only development or
staging. Keep it outside hosted workflows. Use a local trusted 0700 directory
per stage with relative `current` symlink and full-SHA release directories.
For the receiver handoff, safely unpack the signed bundle in a private
quarantine, rejecting unsafe names, links, duplicates and special files.
Rename the archive's `dashboard/` to `frontend/` inside the candidate before
approval. The staged gate checks this exact mapping, including every file and
mode, against the signed archive. This supplies the nginx root
`/opt/superso/current/frontend`. No copy or symlink fallback is accepted.
All participants must use the same lock and avoid external directory writes.
Supply a protected reviewer public key and detached signatures:

- `archive.sig` covers the artifact statement and `fixtures.sig` covers the
  complete deferred test list. Preserve the exact Go JSON stream.
- `<revision>.flutter.sig` and `<revision>.migrations.sig` use `verify-receipt`.
  This policy continues to exclude Functions 011.
- `rehearsal.sig` covers the exact bytes from `staged_statement`, including
  the stage, prior inventory, both revisions, tests, archive and Unix expiry
  within the next hour. The staged candidate must match every signed file
  and mode. Never sign incomplete test streams or a rollback-ineligible release.

Trusted local adapters provide before/after compatibility checks, a fresh
private backup path, isolated restore verification, migration using the pinned
migrator, and bounded restart/readiness checks for the exact requested revision.
Boolean probes must return literal true. Failed candidate health restores the
prior link and rechecks its health. The switch never reverses database changes.
After migration failure, incompatible schema, interrupted switch or failed
rollback, keep traffic isolated, preserve the marker and backup, inspect both
revisions and the migration ledger, then require a fresh reviewed recovery plan.
Do not delete a consumed marker to retry. No adapter or rehearsal approval
confers deployment authority.

### Protected switch recovery

Install the reviewed host controller separately from candidate releases. Use an operator-owned journal and manifests under the stage release lock. Before accepting new work on controller restart, call host_release.recover with the same stage, trusted hooks, release trees and current link used by promote. A missing result after process loss permits only restoration of the measured prior tree while writes are fenced and restoration is verified. A durable result permits health revalidation of its selected tree. A held result, malformed evidence, lost fence or unsafe rollback requires operator intervention. Never clear pending or reuse an authorization manually. A successful controller test grants no installation rights.

The controller tests run with Python cryptography installed using
`python3 -IB -m unittest discover -s ci -p 'test_*release*.py'`.
