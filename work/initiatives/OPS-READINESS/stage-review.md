# Independent local stage and hook review — 7 December 2026

Reviewer: `ops_stage_review`, independently assigned by the lead. Scope: inspect and rerun the repository-local disposable API qualification helper and reproduce the offline RTK harness. No product, SDK, schema, environment file, credential, global configuration or helper changes. Git HEAD at review: `16004f3`; tracked working tree was clean before and after execution (before this evidence file).

## Safety and implementation review

Reviewed `local/engineering-tools/qualify-stages.py` in full. The helper removes inherited environment values except PATH/HOME/TMPDIR, generates synthetic setup/password/token-encryption material, creates its own PostgreSQL cluster listening on loopback with two separate databases, and uses the same freshly built API executable for both stages. `GOPROXY=off` and readonly module mode prohibit module fetching; the installed cached toolchain satisfied the build. No provider credentials are loaded.

The API runs from the disposable directory, not the repository/backend directory. Source inspection confirms development's `godotenv.Load()` uses its working directory; staging skips dotenv. `DATABASE_EXPECTED_HOST` and `DATABASE_URL` both target the disposable loopback cluster, and `BIND_ADDRESS` is consumed by the listener. Each API is launched through the helper's deny-network/allow-localhost sandbox profile. This is inspection and applied-profile evidence, not a separately exercised negative sandbox connection test. Test requests use loopback only.

Cleanup terminates both API processes, stops PostgreSQL, and removes synthetic DB/log artifacts. The reviewer checked the successful run directory contains its binary, profile and sanitized result, with DB and logs removed. A process listing found no remaining qualification API/PostgreSQL processes.

## Fresh independent execution

Command: `python3 local/engineering-tools/qualify-stages.py` exited 0. Result: `.run/ops-readiness/stages/run-4vhe5l1u/result.json`, 18/18 checks passed. Same executable SHA-256 for both stages: `4ac982b52dc931785a6a6873310b2a27a16393cc232ee5dadf673bbcf269080e`.

For each of development and staging, real disposable API/DB requests verified health, readiness, missing-admin-credential rejection (401), first synthetic owner setup (201), password login (200), protected own-session access (200), stage-specific cookie name and closed repeat setup (409). Each stage rejected the other's bearer token (401). Fresh empty DB startup plus successful owner writes exercises the current startup migrations and persistence path; it does not prove upgrade/rollback against historical schema/data. The older `run-ni3bj9oz` result remains historical evidence; its binary hash differs from this fresh current-source build and is not substituted for this result.

## RTK reproduction

Ran the Python subprocess harness from `runtime-continuation.md`, with a distinct synthetic session ID. Installed `rtk hook claude` returned the expected `hookSpecificOutput.updatedInput.command`; both `rtk hook check --agent claude` and `--agent codex` returned the expected rewrite. Three assertions passed, with no model request, provider call or global change. These verify a fresh real Claude hook processor and two dry-run rewrite engines. Actual automatic interception by fresh Claude/Codex clients, including Codex's true callback schema, remains unverified. The runtime continuation correctly distinguishes that gap.

## Acceptance limits and gate disposition

Local disposable API stage qualification and offline hook subchecks: **passed**, independently reproduced. This review does not promote OPS-06, OPS-08 or OPS-09 to `done` on its own. Parent retains lifecycle ownership.

Full Development/Staging readiness still requires whichever mandatory criteria remain in the existing task: frontend/browser workflows, applicable product E2E/regression/security gates and actual authorized shared environment qualification. No shared Neon stage, real provider, live inbox, production resource or paid SMS was accessed. Same executable in two synthetic stages proves local candidate identity; it does not prove shared stage provisioning, CI enforcement or production isolation. Do not infer those passes from the 18 checks.

No blocking defect was found in the helper's successful local isolation/startup/authentication/cleanup path. Its test coverage is deliberately bounded: it does not exercise full product API key permissions, external delivery, frontend behavior or migration rollback. Those are limitations, not new authorization to expand this mission.

## Final canonical documentation recheck

Independently reviewed the continuation diffs in project status, engineering audit, canonical tool notes, active work/handover, task registry, initiative status, verification and the seven reopened task records. Two actionable wording defects were reported to the lead: the fresh stage command incorrectly included `-I`, and the helper README requested synthetic OS clipboard authorization already granted. Both were corrected and rechecked. The command now matches the actual execution above; the clipboard note distinguishes existing authorization from the empty/disposable-clipboard prerequisite and separate real-secret authority.

Automated consistency assertions passed: all 12 task records and both registry/initiative tables agree on **7 approval / 5 done**. No incomplete task was promoted. The consolidated checklist identifies target, authority, expected cost/side effects and rollback; documented promotion rules are expressly distinguished from automatic CI enforcement. Stage result/hash/18 checks and the automatic-client verification limit remain accurately described.

All 496 local link paths in touched/new Markdown resolved; the canonical continuation heading matches its linked GFM anchor. This is path validation plus the newly added canonical-anchor check, not a claim that every historical anchor or external URL was checked. Exact HEAD and four source-tree IDs match the fresh baseline, and tracked diffs for backend/frontend/both SDK roots remain empty. Independent documentation review: **passed for this continuation's evidence and lifecycle reconciliation**; mandatory external workstream gates remain open.

Final reviewer rerun also passed `git diff --check` and all **33/33** repository-local Node helper tests (0 failed/cancelled/skipped). Byte comparisons against HEAD confirmed the five previously done task records (04/05/10/11/12) are unchanged. Lead separately reported its narrower 35 changed/new-document link-and-anchor check with no errors; this review does not substitute that report for the independently executed 496-path/canonical-anchor check above. Final verdict: **passed within the authorized local continuation scope; 12/12 operational readiness is not claimed**.
