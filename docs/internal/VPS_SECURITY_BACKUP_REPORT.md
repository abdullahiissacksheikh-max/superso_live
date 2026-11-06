# VPS security and backups

Evidence collected 4 November 2026 (Africa/Nairobi). No remote changes were made.

| Area | Status | Evidence or prerequisite |
|---|---|---|
| SSH key access | PASS | Multiple strict host-key checked BatchMode connections as `deploy`; no SSH restart, key or firewall changes attempted. |
| Effective sshd hardening | NOT TESTED | Operator handoff reports root/password/keyboard-interactive auth disabled and public keys enabled; privileged effective-config recheck blocked by sudo authentication. |
| UFW policy and Fail2ban jail | PARTIAL | Fail2ban is active. Operator reports active UFW default deny with OpenSSH allowed and an active SSH jail. Privileged rule/jail inventory not independently verified. |
| Security updates | PARTIAL | Unattended-upgrades service active and enabled; `apt-daily.timer` and `apt-daily-upgrade.timer` scheduled. Package-policy and actual upgrade-history review require operator sudo. |
| Private PostgreSQL | PASS | `ss -ltnH` shows only `127.0.0.1:5432` and `[::1]:5432`; external TCP probe to 5432 did not connect. No external Redis or application listener was observed. |
| Time, disk and swap | PASS | `Europe/Berlin`, NTP synchronized; 143 GB available; no swap. No changes made. |
| Backups and recovery | BLOCKED | Provider backups were not purchased per operator handoff. Generic `/var/backups` exists but does not prove an application backup. No approved off-VPS destination, credentials, retention policy, or restore-test evidence. |

After opening a second working SSH session, the operator can recheck the privileged controls without changing them:

```sh
sudo ufw status verbose
sudo sshd -t
sudo sshd -T | grep -E '^(permitrootlogin|passwordauthentication|pubkeyauthentication|kbdinteractiveauthentication) '
sudo fail2ban-client status sshd
systemctl list-timers --all apt-daily.timer apt-daily-upgrade.timer --no-pager
```

Before data cutover, agree on an off-VPS destination and private access setup. Back up database and essential deployment configuration with encryption and a separately recoverable key, capture checksums, and copy to the approved destination. Verify by downloading and restoring to an isolated database; compare data and critical invariants before trusting the backup. Set a measured retention schedule and alert on failed writes or missing backup dates. Do not claim any recovery time or recovery point guarantee without measuring recovery and agreeing backup frequency. Keep the source database available for rollback. No backup destination, key, provider or credential was invented; no existing backups were deleted.
