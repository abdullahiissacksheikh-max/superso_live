# OPS06/07 local tool qualification

Date7December2026; executor ops_tool_qualification. Root unchanged; synthetic fixture only `.run/ops-readiness/rtk`.

```json
[
  {
    "case": "raw_ls",
    "command": [
      "ls",
      "-la",
      "/Users/abdullahi/Desktop/superso_live/.run/ops-readiness/rtk"
    ],
    "exit": 0,
    "stdout_bytes": 1415,
    "stderr_bytes": 0,
    "missing_error_retained": false
  },
  {
    "case": "rtk_ls",
    "command": [
      "rtk",
      "ls",
      "-la",
      "/Users/abdullahi/Desktop/superso_live/.run/ops-readiness/rtk"
    ],
    "exit": 0,
    "stdout_bytes": 500,
    "stderr_bytes": 0,
    "missing_error_retained": false
  },
  {
    "case": "raw_missing",
    "command": [
      "ls",
      "/Users/abdullahi/Desktop/superso_live/.run/ops-readiness/rtk/absent"
    ],
    "exit": 1,
    "stdout_bytes": 0,
    "stderr_bytes": 99,
    "missing_error_retained": true
  },
  {
    "case": "rtk_missing",
    "command": [
      "rtk",
      "ls",
      "/Users/abdullahi/Desktop/superso_live/.run/ops-readiness/rtk/absent"
    ],
    "exit": 1,
    "stdout_bytes": 0,
    "stderr_bytes": 99,
    "missing_error_retained": true
  },
  {
    "case": "bypass_missing",
    "command": [
      "rtk",
      "bypass",
      "ls",
      "/Users/abdullahi/Desktop/superso_live/.run/ops-readiness/rtk/absent"
    ],
    "exit": 1,
    "stdout_bytes": 0,
    "stderr_bytes": 99,
    "missing_error_retained": true
  }
]
```

Commands executed via Python subprocess with15second timeout. Byte counts are actual output lengths, not tokens or claimed subscription savings. `rtk bypass` is raw-output recovery but tracks usage per help. Fresh session automatic hook interception is not proven by explicit RTK invocation or JSON references. Existing named hook files were parsed only for hook event names and RTK-reference counts; no command bodies, tokens or unrelated settings emitted or changed.

## Hook configuration inspection

7December local JSON-only sanitized projection: `~/.codex/hooks.json` and `~/.claude/settings.json` both exist, parse, have PreToolUse event, and one RTK-related hook event each. No command bodies/unrelated settings emitted. No hook or global configuration changed. Fresh automatic interception in independent newly launched CLI sessions is **pending**: explicit calls in this session cannot establish it. No agent login or global CLI session was started.

## Containers and MCP

- `docker --version`: Docker29.10.1 buildc48360f51c (exit0).
- `colima version`:0.10.3 commit00f6c297e92a82c04a4ab507db0a61435650d7e8 (exit0).
- `colima status`: exit1, not running. No VM started.
- `docker info --format '{{.ServerVersion}}'`: exit1, no daemon at local desktop socket. No network/provider/workload request and no socket exposed. Container fixture execution remains blocked on explicitly approved runtime startup, not passed based on installed commands.
- Available local `mcp__node_repl__js` executed pure arithmetic and JSON output: qualification OPS07, result4; no file or network operation. This proves that one local MCP execution surface responds; it does not qualify Serena, Context7, Playwright, browser, mobile, Xcode or GitHub accounts. No new MCP registered. Existing57-tool inventory is reused rather than reinstalling everything.

## Decisions and remaining gates

Explicit RTK command qualification passes exit-code/error fidelity for synthetic ls success and missing-path failure. Raw1415bytes versus compact500bytes for20synthetic files is an output-byte comparison, not token/subscription savings. Error99bytes and exit1 retained exactly by RTK and bypass. Hook auto-invocation remains pending fresh-session evidence. Container lifecycle and unexposed MCP integrations remain pending. The approved operational mission authorizes safe qualification, not global configuration changes or account connection; request only those specific actions if future fixture requirements justify them.
