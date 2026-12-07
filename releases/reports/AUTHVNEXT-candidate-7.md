# Release manifest: Superso Live 34d0d57 (AUTH VNEXT candidate 7)
- Status: **released**. Production deployed 2026-12-07 08:24 UTC.
- Source: GitHub main 34d0d57 (candidate 7 source fingerprint `ce425d8e08e34c0a8898229ff5b8ce5d3ffba1292a9a559c9409aa595e48c3f9`, [file hashes](AUTHVNEXT-candidate-7.manifest)); later 0a4b208 changes one SDK test only.
- Affected services: auth, API keys, SMS dispatch and credit ledger, notifications SMS, dashboard; SDK examples.
- API changes: [contract diff](../../AUTH_API_CONTRACT_DIFF.md). Breaking: `/v1/users/*` requires a `users:admin` key scope.
- SDKs: Flutter `superso_flutter_sdk` 0.5.2 published (repository a903523); JavaScript `supersosdk` 0.5.2 published on npm, `latest` (repository d2ef19d, shasum 61cf9464…).
- Development and Staging evidence: [test report](../../AUTH_VNEXT_TEST_REPORT.md) (Go 327/0/1, dashboard suites, SDKs, smoke 14/14 per stage).
- Security review: independent reviews with no open must-fix; open items in the [security audit](../../AUTH_VNEXT_SECURITY_AUDIT.md).
- Owner approval: project owner, 2026-12-07 (release mission).
- Known limitations: Hormuud prepaid dispatch is implemented but no real SMS has been sent; real email, SMS and Google/Facebook sign-in unverified; authenticated Production checks not run (no authorized Production test account); network-tagged tariffs unused.

## Production deployment, 2026-12-07
- Previous commit c167bce; deployed 34d0d57 (binary sha256 ec13e900…, dashboard index 44cd444b…).
- Backup: `/home/deploy/backups/superso-pre-34d0d57-20261207T082406Z` (mode 700): database dump (94 MB, sha256 recorded), previous binary, dashboard archive, env, unit, nginx config. Isolated restore test: 89/89 tables, identical counts.
- Migrations applied: auth_015 through auth_023, all successful at 08:24:45 UTC.
- Rollback: restore `/opt/superso/current/api.prev-c167bce` and `frontend/dist-before-34d0d57`, restart `superso-api.service`. Schema changes are additive and remain; the previous binary runs on them. Database restore only from the backup into an isolated copy first, never over live data without owner decision.
