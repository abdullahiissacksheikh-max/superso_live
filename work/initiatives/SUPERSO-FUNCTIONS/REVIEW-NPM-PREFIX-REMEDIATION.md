# Npm prefix remediation attribution review

Independent reviewer: `qa_recovery`; 2026-12-12. **Approved only the narrow attribution scope supported by the saved evidence.** The initial review below preceded remediation; the subsequent correction-journal review is recorded separately at the end. Full pre-install restoration is not established.

Read only `inspection.json`, `backup-verification.json` and `installer-debug.log` under `.run/functions/npm-prefix-recovery-jetvbrec`. No Home file, backup payload, manifest or installed package was opened/changed, and no addon was loaded. The saved debug log SHA256 independently matches the inspection record: `1fbc15bf87bb183dee3775d0c918d8380d8b39703973aaf2160b3c2e88605006`.

The actual installer log identifies exact `@roamhq/wrtc@0.10.0`, `--ignore-scripts`, no `--prefix`, exit0 and eight exact ADD records. `reify moves {}` records no replacements/moves. Four unsupported optional platform roots were marked deleted by npm and are recorded absent; they require no action. The four existing roots match ADD records and have birth times08:47:35.407–408UTC, within the install's08:47:34.128–44.003UTC window:

| Exact relative package root | Version | Recorded backed-up regular files |
|---|---|---:|
| `node_modules/webidl-conversions` |7.0.0|4|
| `node_modules/domexception` |4.0.0|11|
| `node_modules/@roamhq/wrtc-darwin-arm64` |0.10.0|4|
| `node_modules/@roamhq/wrtc` |0.10.0|20|

For each, backup-verification records installer attribution, matching birth window, full tree with regular-file SHA256/size/mode, `backup_verified:true`, and exact-root removal as its planned action. All eight package entries reconcile with the actual log ADD list; all existing tree entries are file/directory, with valid recorded hashes. This is consistent, recoverable **saved verification evidence**; this read scope did not independently reopen/re-hash backup payloads or present Home state.

The three preexisting manifests have birth dates before the incident, changed mtimes during it, and unknown exact pre-install contents. Their current inspection hashes match the saved backup hashes for `package.json`, `package-lock.json` and `node_modules/.package-lock.json`. Therefore leave all three untouched. Do not infer the earlier dependency specification from the new ADD list or attempt an npm uninstall/lockfile regeneration. Leave the `@roamhq` namespace parent and all other files/directories untouched because their prior baseline is unknown.

The approved attribution scope is **only those four existing exact new package roots**, preserving the hash backup. Before root performs any separately owner-authorized removal, it must retain its exact-root/no-symlink/hash identity checks against the recorded state; unexpected drift falls outside this approval. No blanket namespace/node_modules removal or absent-path action is supported. Remaining manifest changes are explicitly unresolved baseline uncertainty, so successful narrow removal must not be described as complete restoration. This review grants no permission to reuse/import the incident dependency or run Media tests; the historical interop skip and both unrelated verification restrictions remain open.

## Subsequent correction evidence review

Root's saved correction journal, timestamp2026-12-12T09:13:09.943503Z, records exactly the same four attributed package roots moved by rename into their corresponding protected worktree quarantine destinations. No deletion/disposal is recorded, and the absent optional-platform roots have no action. Its action set and quarantine suffixes independently reconcile exactly with the existing-package set in backup-verification.json. The three recorded post-correction manifest hashes agree with both the inspection hashes and saved backup hashes. Namespace parent is recorded UNTOUCHED, other Home paths NOT_MODIFIED, and `full_preinstall_restoration` is explicitly false.

Verdict: **saved targeted-correction evidence reconciles with the approved attribution scope**. Root reports source/backup identity prechecks and post-quarantine hash checks. This is an independent review of the recorded execution/verification evidence, not a fresh filesystem rehash or independent inspection of Home/quarantine payloads; the correction journal records actions and manifest hashes rather than a new per-package hash inventory. The previously reviewed per-file backup verification remains its recoverability evidence. No installed dependency or quarantined addon was loaded or reused by this reviewer.

NPM_PREFIX_INCIDENT.json and the incident SUBTASKS row now retain in-progress status solely for the unknown pre-install manifest baseline, identify owner authorization as received, and point to the targeted correction. The appended09:13:42 HANDOVER entry explicitly supersedes the older authorization-pending paragraph and does not claim full restoration. These records are consistent with correction-result.json. The earlier pending account is preserved as history, not a current permission request. No additional bookkeeping discrepancy remains within this reviewed scope; residual manifest attribution remains open.

Only this review document was changed. No Home access/write, backup/quarantine payload read, process/addon execution, network operation, source/test/harness change or verification-restriction retry occurred. Fresh Functions source-freeze and Media skip status are unaffected.
