# OPS-06/07 continuation qualification — 7 December2026

Executor: ops_runtime_finish specialist. Scope: runtime preflight, harmless installed hook subprocesses and exposed local MCP; no global configuration change, installation, image pull, real provider/AI call, production access or product edits. Disposable synthetic files only in ignored `.run/ops-readiness/runtime`.

## Authority and existing evidence

The owner now permits fresh authorized local hook sessions and starting an existing container runtime only after resource/side-effect preflight. Earlier raw/compact/error byte tests are retained in tool-evidence.md and were not repeated. No new Claude/Codex model request was issued: an interactive model session can consume externally billed quota, and its broader auth/global-session side effects are not established. A new hook subprocess is distinguishable from actual automatic interception by a fresh model client.

## Resource and container preflight

Actual safe local commands:

```sh
sysctl -n hw.memsize
df -h .
colima status
colima list --json
docker context ls
docker desktop status
docker desktop start --help
colima start --help
```

Results: memory19327352832bytes (18GiB);152GiB free on current volume. Colima status exits1/not running; profile list is empty. Docker has default and desktop-linux contexts but no running daemon from previous qualification. `docker desktop` subcommand is unavailable; `/Applications/Docker.app` does not exist. Context presence alone is not an installed existing runtime. No local running runtime/cached image could be enumerated.

Colima start help shows provisioning defaults, including20GiB root disk/100GiB data disk, automatic context activation and save-config defaults. With no existing profile, starting Colima would provision a new VM/base image and global profile/context; that exceeds permission to start an existing runtime and conflicts with no install/download/global configuration change. No `colima start`, Docker startup, image pull, context change or workload was performed. The precise external gate is approval for a specific isolated VM/profile/base-image provisioning and cached/free image acquisition, or owner starting an already configured runtime. After a daemon exists, qualify a cached image only with no network, no published ports/host socket, read-only root filesystem, dropped capabilities, resource limits and disposable container cleanup. No production workloads.

## Installed hook protocol qualification

Narrow named config projections (no unrelated settings/tokens) identify the existing PreToolUse commands as `rtk hook claude` and `rtk hook codex`. No config changed. `rtk hook --help`, `rtk hook claude --help`, `rtk hook codex --help` and `rtk hook check --help` were inspected; they describe JSON-on-stdin processors and dry-run check.

Fresh subprocess invocation of the actual Claude hook with synthetic PreToolUse/Bash JSON exited0 with no stderr and returned `hookSpecificOutput.updatedInput.command` equal to `rtk ls -la <fixture>`, plus `RTK auto-rewrite`. This verifies installed handler rewrite behavior in a new OS process, not that a fresh Claude model session automatically invokes it.

For Codex, a synthetic PreToolUse/exec_command/cmd object exited0 with empty output. A bounded set of common shell/exec_command command/cmd JSON variants also exited0 empty. No rewrite pass is inferred from this no-op. Installed dry-run `rtk hook check --agent codex 'ls -la <fixture>'` returned the expected RTK command, proving rewrite engine selection but not the actual client schema/automatic hook path. The actual fresh-client callback schema/invocation remains unverified; do not mark OPS-06 fully done.

Reproduce the positive processor and both dry-run engines with installed tools (no model/API call):

```sh
python3 - <<'PY'
import subprocess,json,pathlib
fixture=pathlib.Path('.run/ops-readiness/runtime').resolve()
payload={'session_id':'ops-synthetic','hook_event_name':'PreToolUse','tool_name':'Bash','tool_input':{'command':'ls -la '+str(fixture)}}
r=subprocess.run(['rtk','hook','claude'],input=json.dumps(payload),text=True,capture_output=True,timeout=10)
assert r.returncode==0 and not r.stderr
assert json.loads(r.stdout)['hookSpecificOutput']['updatedInput']['command']=='rtk ls -la '+str(fixture)
for agent in ['claude','codex']:
 r=subprocess.run(['rtk','hook','check','--agent',agent,'ls -la '+str(fixture)],text=True,capture_output=True,timeout=10)
 assert r.returncode==0 and r.stdout.strip()=='rtk ls -la '+str(fixture)
print('Claude fresh hook process and two engine checks passed; actual automatic clients unverified')
PY
```

No automatic-model-client pass is claimed. A future approved fresh-client verification needs explicit quota/session boundaries and actual harmless command event trace, retaining raw output and exit status. Global hooks/permissions must not be widened merely to pass.

## MCP qualification

The exposed `mcp__node_repl__js` tool executed pure local arithmetic `Math.imul(6,7)` and returned42 with no file/network operation. This is fresh functional evidence for that local JavaScript execution surface only. The session also exposes codex_app list-project metadata, but it was not called because unrelated project inventory is unnecessary. Serena, Context7, browser/mobile/Xcode/GitHub MCP integrations remain not qualified; no account/server was connected or enabled.

## Remaining acceptance and reviewer action

Local Claude hook processor and engine checks pass, resource/container preflight completes, and one local MCP responds. OPS-06 still needs actual fresh automatic-client invocation (including actual Codex hook schema). OPS-07 container execution still needs a viable pre-existing runtime or separately authorized provisioning/base image. Neither task is genuinely12/12 ready from these scoped results. Parent owns task lifecycle and independent review; evidence must not be self-promoted.
