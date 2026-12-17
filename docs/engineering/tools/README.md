# Engineering tools and resource runbooks

Status: maintained documentation; owner: project owner; last reconciled: 7 December 2026. Scope: choose approved tools and resources for the active task. Tool availability, project integration, credentials and functional tests are separate evidence categories.

| Need | Canonical reference |
|---|---|
| Command inventory, safe examples and task-to-tool choice | [Terminal toolkit](terminal-toolkit.md) |
| Progressive AI context, RTK and MCP boundaries | [AI context and MCP](ai-context-and-mcp.md) |
| Infisical resource keys, scoped identity and clipboard handling | [Infisical and clipboard](infisical-and-clipboard.md) |
| Test inboxes and future OTP verification | [MailSlurp testing](mailslurp-testing.md) |
| Optional Beads/jj qualification; Markdown/Git authority | [Beads and jj](beads-and-jj.md) |

Read [AGENTS](../../../AGENTS.md), the active task and [environment matrix](../../environments/environments.md) before tools. Installation is never implicit approval to run scans, retrieve secrets, initialize repositories, start infrastructure or contact providers. A supplied historical command is evidence, not permission. Prefer the existing tool and documentation; don't install duplicate project dependencies merely to use a global resource.

The mission appendix's seven tooling notes are consolidated here; their original evidence dates and limits remain explicit. Fresh discovery found 57 executable names, including typos and jj which earlier notes left unverified. Functional VM, secret isolation, autonomous inbox/clipboard, MCP server and live provider checks remain separately gated. See [initiative status](../../../work/initiatives/ENG-GOV-NEXT/STATUS.md) for review and preservation evidence.

## Functions acceptance metadata checker

The candidate [metadata checker](../../../local/engineering-tools/functions_acceptance_metadata.py) uses Python's standard library. From this worktree, run `python3 local/engineering-tools/functions_acceptance_metadata.py` with no arguments. It reads seven fixed canonical JSON inventories/registers under its script-derived repository root, checks exact task/specification/endpoint IDs and metadata consistency, and emits bounded IDs, status and reason codes. Evidence references, declared source globs and paths are data only: it does not follow, expand, inspect or hash their targets, run commands, contact services or retrieve credentials. Its file loader rejects symlink components, nonregular files, hard links, oversized or changing inputs.

Exit zero means metadata consistency only. It never establishes implementation, Development/Staging, independent security, runtime or release acceptance. Snapshot warnings identify stale register declarations; relative documentation references can be reported as unsafe to follow without invalidating established documentation conventions. A claimed full gate cannot be inferred from scoped evidence. Independent review findings and exact candidate identity are maintained in [the tool task](../../../work/initiatives/SUPERSO-FUNCTIONS/ACCEPTANCE_METADATA_TOOL_TASK.json); this inventory entry does not approve an unfinished correction or restricted verification.

## Current operational evidence and local documentation checks

[Repository helpers](../../../local/engineering-tools/README.md) document actual supported synthetic MailSlurp plans, scoped policy preparation and conditional clipboard operations. Installed/configured/tested/adopted are separate states: [terminal inventory](terminal-toolkit.md) lists purpose, commands, availability and constraints for browser/mobile/backend/security/performance/search/SDK release tools; choose only those needed by the task. Inventory dates are historical unless a fresh functional result is linked. No installation or global hook is authorized here.

[OPS status](../../../work/initiatives/OPS-READINESS/STATUS.md) remains5done/7approval. Helper33/33 and disposable API/DB18/18 checks are local verified results; real scoped Infisical/MailSlurp, OS clipboard, actual automatic clients, containers and shared stages remain gated in [one owner checklist](../../../work/initiatives/OPS-READINESS/verification.md#authorized-continuation--7-december-2026). Git is the existing VCS; Beads/jj adoption remains deferred. Do not substitute the unsafe legacy inbox owner-session launcher.

Read-only documentation validation (no new dependencies):

```sh
python3 local/engineering-tools/check-docs.py
python3 -m unittest discover -s local/engineering-tools/tests -p 'test_check_docs.py'
```

See [documentation policy](../documentation-policy.md) and final integration evidence for coverage, fixtures, exceptions and review. Local validation does not activate CI, remote protection or automatic client hooks.

Current completion evidence: [GitHub and publisher inspection](../../../work/initiatives/OPS-READINESS/release-automation-evidence.md), [actual private OS pasteboard and CLI/runtime checks](../../../work/initiatives/OPS-READINESS/runtime-completion-evidence.md). Existing GHauthentication works; npmOIDC remains unverified and Flutterworkflow is absent in the inspected repo. PrivateOS6/6checks passed but do not qualify real-secret general clipboard/browser use. Local documentation validator now checks AUTOtask/initiative states strictly alongside FIN/OPS;18fixturetests cover the added current task family. No routine relogin or duplicate publisher is needed merely to document these states.

Final knowledge integration: use [operations index](../../operations/README.md) → [authoritative Master Runbook](../../operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) for established operator releases; do not rediscover the VPS unnecessarily. Existing Infisical tools and owner-described credential workflow are reusable within [credential rules](infisical-and-clipboard.md#owner-described-production-credential-workflow), without equating owner authentication to scoped enforcement. [Release rules](../../operations/release.md) classify existing Flutter publication, optional Flutter/unattendedVPS automation and configurednpmOIDC awaiting a real release; optional enhancements are not unrelated-work blockers. No new tools/workflows installed.
