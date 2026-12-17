# Targeted Home npm correction

Owner-authorized narrow inspection and correction, 12 December 2026. Root author; qa_recovery independent evidence review. This is not full pre-install restoration.

The installer omitted `--prefix` and npm selected Home. Exact installer ADD records, package creation times and per-file backup hashes conclusively identify these four new paths:

- `/Users/abdullahi/node_modules/webidl-conversions`
- `/Users/abdullahi/node_modules/domexception`
- `/Users/abdullahi/node_modules/@roamhq/wrtc-darwin-arm64`
- `/Users/abdullahi/node_modules/@roamhq/wrtc`

Each exact directory was moved using rename to the corresponding relative path under `.run/functions/npm-prefix-recovery-jetvbrec/quarantine/`. Independent backup copies under `backup/` were verified before correction. Fresh source, backup and quarantine contents were compared against the recorded file hashes/modes; no addon was loaded and no package script ran. Four unsupported optional-platform paths were absent and received no action. Namespace parent remains untouched.

`/Users/abdullahi/package.json`, `/Users/abdullahi/package-lock.json` and `/Users/abdullahi/node_modules/.package-lock.json` predate the incident. Their exact pre-install contents are unavailable. They were backed up and remain byte-identical to the initial authorized inspection; uncertain modifications were deliberately left untouched. Residual manifest attribution remains unresolved.

No global uninstall, broad cleanup, reset, shell/configuration change, credential operation or unrelated project edit was performed. Installation logs/cache evidence remain preserved. The evidence review did not independently access Home; root filesystem checks and the saved correction journal are distinguished from reviewer evidence reconciliation.

Recovery: retain the protected backup and quarantine. Restore only an exact named package root from its corresponding quarantine path when its original destination is absent, after checking hashes and confirming no new user change would be overwritten. Never overwrite an existing path or restore the uncertain manifests automatically. No recovery command has been executed.

Evidence: `NPM_PREFIX_INCIDENT.json`, `REVIEW-NPM-PREFIX-REMEDIATION.md` and protected `.run/functions/npm-prefix-recovery-jetvbrec/{inspection.json,backup-verification.json,correction-result.json}`. Future mission npm installations must create an owned package manifest and use an explicit absolute `--prefix`; cwd alone is insufficient.
