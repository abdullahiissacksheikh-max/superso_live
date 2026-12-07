# Terminal toolkit

Status: inventory verified by local discovery/version/help only, 6 December 2026. Owner: project owner; recorder: Codex GOV-05. Source: mission appendix sources2/4/5/7/8 plus the current process PATH. No tool installation, scan, infrastructure start, secret retrieval or application test was performed.

57 unique executable names were checked; all 57 were discoverable. These are executable counts (uv and uvx count separately), not product/integration counts. Forty-seven version invocations completed; semgrep version timed out after 8 seconds; nine tools were deliberately discovery-only. Installed means discoverable and never implies functional project integration.

| Command | Observed version | Observed path | Purpose | Safe reference | Fallback |
|---|---|---|---|---|---|
| `jq` | 1.8.2 | `/opt/homebrew/bin/jq` | JSON processing | `jq . supersosdk/package.json` | Python json.tool |
| `rg` | 16.0.0 | `/Applications/ChatGPT.app/Contents/Resources/codex-cli/codex-path/rg` | Targeted text search | `rg -n 'RegisterExtAuthRoutes' backend/internal` | grep |
| `fd` | 10.5.2 | `/opt/homebrew/bin/fd` | Targeted file discovery | `fd -e md docs` | rg --files |
| `fzf` | 0.75.0 | `/opt/homebrew/bin/fzf` | Human interactive selection | `fzf --help` | noninteractive rg |
| `zoxide` | 0.11.0 | `/opt/homebrew/bin/zoxide` | Known-directory navigation | `zoxide --help` | explicit cd |
| `bat` | 0.27.0 | `/opt/homebrew/bin/bat` | Readable source | `bat --plain --color=never --paging=never AGENTS.md` | sed |
| `eza` | 0.23.5 | `/opt/homebrew/bin/eza` | Bounded tree view | `eza --tree --level=2 docs` | ls |
| `btop` | 1.4.8 | `/opt/homebrew/bin/btop` | Human resource monitoring | `btop --help` | ps |
| `mise` | 2026.12.3 | `/opt/homebrew/bin/mise` | Runtime manager | `mise --version` | existing pinned toolchain |
| `direnv` | 2.38.2 | `/opt/homebrew/bin/direnv` | Reviewed directory environment | `direnv --version` | explicit authorized env selection |
| `just` | 1.59.0 | `/opt/homebrew/bin/just` | Repository recipes | `just --help` | documented existing command |
| `rtk` | 1.3.0 | `~/.local/bin/rtk` | Condensed terminal output | `rtk --version` | raw command output |
| `ast-grep` | 0.51.3 | `/opt/homebrew/bin/ast-grep` | Structural search | `ast-grep --help` | targeted rg |
| `ctags` | Universal Ctags6.2.1 | `/opt/homebrew/bin/ctags` | Symbol indexing | `ctags --version` | gopls or rg |
| `repomix` | discovery only | `/opt/homebrew/bin/repomix` | Selected AI context bundle | `repomix --help (future)` | read selected source |
| `tokei` | 15.0.0 | `/opt/homebrew/bin/tokei` | Language/size statistics | `tokei --version` | selected file counts |
| `difft` | 0.72.0 | `/opt/homebrew/bin/difft` | Structural diff | `difft --version` | git diff |
| `delta` | 0.23.0 | `/opt/homebrew/bin/delta` | Readable diff output | `delta --version` | git diff |
| `shellcheck` | 0.12.0 | `/opt/homebrew/bin/shellcheck` | Shell static analysis | `shellcheck --version` | review + shell syntax checker |
| `hyperfine` | 2.0.0 | `/opt/homebrew/bin/hyperfine` | Repeatable benchmarks | `hyperfine --version` | record elapsed approved check |
| `watchexec` | 2.8.0 | `/opt/homebrew/bin/watchexec` | Scoped repeated checks | `watchexec --version` | explicit manual checks |
| `http` | 3.2.4 | `/opt/homebrew/bin/http` | HTTP diagnostics | `http --version` | curl |
| `semgrep` | version timed out8s | `/opt/homebrew/bin/semgrep` | Security rule analysis | `semgrep --version (future retry)` | manual security review |
| `uv` | 0.11.13 | `/Library/Frameworks/Python.framework/Versions/3.12/bin/uv` | Python package isolation | `uv --version` | existing Python interpreter |
| `uvx` | 0.11.13 | `/Library/Frameworks/Python.framework/Versions/3.12/bin/uvx` | Isolated executable runner | `uvx --version` | installed approved tool |
| `gopls` | 0.24.0 | `/opt/homebrew/bin/gopls` | Go symbols/diagnostics | `gopls version` | rg + Go compiler |
| `typos` | 1.53.0 | `/opt/homebrew/bin/typos` | Spelling review | `typos --version` | manual spelling review |
| `actionlint` | 1.7.12 | `/opt/homebrew/bin/actionlint` | Workflow static validation | `actionlint --version` | manual workflow review |
| `hadolint` | 2.15.1 | `/opt/homebrew/bin/hadolint` | Dockerfile lint | `hadolint --version` | manual Dockerfile review |
| `trivy` | 0.77.0 | `/opt/homebrew/bin/trivy` | Dependency/container scanning | `trivy --version` | review lockfiles/advisories |
| `k6` | 2.4.0 | `/opt/homebrew/bin/k6` | Authorized load testing | `k6 version` | approved bounded manual load |
| `grpcurl` | 1.9.4 | `/opt/homebrew/bin/grpcurl` | gRPC diagnostics | `grpcurl -version` | service-native client |
| `websocat` | 1.14.0 | `/opt/homebrew/bin/websocat` | WebSocket diagnostics | `websocat --version` | SDK mock fixtures |
| `mkcert` | 1.4.4 | `/opt/homebrew/bin/mkcert` | Local certificate tooling | `mkcert -version` | existing local TLS |
| `scc` | 4.1.0 | `/opt/homebrew/bin/scc` | Code statistics | `scc --version` | tokei |
| `lychee` | 0.24.2 | `/opt/homebrew/bin/lychee` | Link validation | `lychee --version` | offline local-link checker |
| `restic` | 0.20.0 | `/opt/homebrew/bin/restic` | Encrypted backup tooling | `restic version` | approved existing backup procedure |
| `age` | 1.4.0 | `/opt/homebrew/bin/age` | File encryption | `age --version` | approved encryption mechanism |
| `sops` | 3.13.3 | `/opt/homebrew/bin/sops` | Encrypted structured configuration | `sops --version` | Infisical or approved secret store |
| `colima` | 0.10.3 | `/opt/homebrew/bin/colima` | Container VM | `colima --version` | approved disposable native service |
| `docker` | 29.10.1 | `/opt/homebrew/bin/docker` | Container client | `docker --version` | existing native test fixture |
| `docker-compose` | 5.8.1 | `/opt/homebrew/bin/docker-compose` | Compose client | `docker-compose --version` | approved documented orchestration |
| `bd` | 1.3.4 | `/opt/homebrew/bin/bd` | Task dependency tooling | `bd --help` | Markdown task registry |
| `jj` | 0.48.0 | `/opt/homebrew/bin/jj` | Optional Git-backed version control | `jj --help` | Git |
| `infisical` | 0.45.19 | `/opt/homebrew/bin/infisical` | Scoped secret resource | `infisical --version` | owner-managed authorized input |
| `testmail` | discovery only | `~/.local/bin/testmail` | Global test inbox launcher | `command -v testmail` | authorized manual inbox workflow |
| `go` | 1.23.2 PATH | `/usr/local/go/bin/go` | Backend compiler | `go version` | review repository toolchain requirement |
| `node` | 24.7.0 | `/opt/homebrew/bin/node` | JS runtime | `node --version` | review package engines |
| `npm` | discovery only | `/opt/homebrew/bin/npm` | JS package manager | `command -v npm` | existing approved build workflow |
| `flutter` | discovery only | `/opt/homebrew/share/flutter/bin/flutter` | Flutter SDK | `command -v flutter` | SDK maintainer |
| `dart` | discovery only | `/opt/homebrew/share/flutter/bin/dart` | Dart SDK | `command -v dart` | SDK maintainer |
| `git` | 2.51.0 | `/opt/homebrew/bin/git` | Authoritative version control | `git --version` | none; owner resolves missing Git |
| `gh` | 2.92.0 | `/opt/homebrew/bin/gh` | GitHub CLI | `gh --version` | read supplied PR evidence |
| `xcodebuild` | discovery only | `/usr/bin/xcodebuild` | Apple build tool | `command -v xcodebuild` | platform owner |
| `xcrun` | discovery only | `/usr/bin/xcrun` | Apple developer tool selector | `command -v xcrun` | platform owner |
| `adb` | discovery only | `~/Library/Android/sdk/platform-tools/adb` | Android device bridge | `command -v adb` | authorized manual test |
| `maestro` | discovery only | `~/.maestro/bin/maestro` | Mobile UI automation | `command -v maestro` | authorized manual test |

## Evidence and interpretation

Discovery used Python `shutil.which` for the 57 names above. Version checks used `subprocess.run([resolved_path, flag], capture_output=True, timeout=8)`; flags were `--version` except `go version`, `gopls version`, `restic version`, `k6 version`, `grpcurl -version`, and `mkcert -version`. The nine discovery-only commands were repomix, testmail, npm, Flutter, Dart, xcodebuild, xcrun, adb and maestro. A timeout was recorded without retry for Semgrep. `bd --help`, `bd statuses --help`, and `jj --help` were read without opening a project database or invoking a repository mutation. Counts include only the 57-entry table, not optional future commands or MCP servers.

The PATH Go reports 1.23.2; historical successful Go tests used a different selected toolchain. Consult `backend/go.mod` and existing test runner documentation before an approved implementation check; never change a global runtime to make a version claim. Typos was missing in the historical source but is discoverable now. Universal Ctags is now identified; language coverage remains untested. Docker/Compose/Colima versions do not prove a running VM, daemon, image or isolated laboratory. No shell integration of zoxide/fzf/direnv/mise was verified.

## Choose a tool for the task

| Task | Start with | Follow-up when authorized | Safety / approval gate |
|---|---|---|---|
| Locate code and contracts | `rg --files`, targeted `rg -n`, `fd` | ast-grep/gopls/ctags | Scope paths; never sweep old workspaces or secret files. |
| Explain a change | `git diff -- path` | difft/delta | Retain raw error output when RTK obscures evidence. |
| Build AI context | selected files | Repomix with explicit include/exclude | Exclude actual env, credentials, private keys, customer data, generated bundles; review before sharing. No bundle generated here. |
| Format/process evidence | jq on sanitized data | bounded Python | Never process a credentialed response into terminal logs. |
| Check code quality | service-specific documented checks | shellcheck/actionlint/hadolint/typos | Read runners first; no automatic fixes or unknown scripts. |
| Security review | scoped source/lockfile review | semgrep/trivy | Rules/advisories may download; separate approval and redaction required. Clean output is not proof of security. |
| Realtime/API diagnostics | authorized local mock | http/grpcurl/websocat | Confirm origin/stage; redact auth headers; no production/load/provider calls by default. |
| Mobile/browser journey | isolated browser/device session | approved platform tooling | Test identity, origin, recording limits and allowed writes first. Discovery is not device access. |
| Benchmark | bounded approved command | hyperfine/k6 | No destructive benchmarks; explicit target, duration, quota and stop conditions. |
| Repeat checks | explicit command | watchexec | Bound directories; never watch deploy/provider actions. |
| Manage environment | explicit stage/runbook | mise/direnv/just | No `direnv allow`, runtime changes, missing justfile creation or auto-loading production secrets. |
| Back up/encrypt | existing operations runbook | restic/age/sops | Destination, retention, key recovery and restore evidence require owner authorization. |
| Task/history | Markdown + Git | bd/jj after qualification | Follow [integration policy](beads-and-jj.md); no competing task truth. |

This is a menu, not a required chain for every task. The documentation mission permits only discovery/version/help and static review. Future application checks require their task's authorization and environment gate.
