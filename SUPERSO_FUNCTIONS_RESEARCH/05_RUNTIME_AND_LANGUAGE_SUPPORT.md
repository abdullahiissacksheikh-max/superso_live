# Runtime and language support

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Shared contract RUNTIME-V1
No runtime listed here is implemented. Runtime definition pins language/toolchain exact version, OS/architecture, base-image digest, adapter digest, dependency policy and supported protocol. Use supported patched toolchains at implementation qualification; floating latest tags forbidden. Node release selection follows [official release policy](https://nodejs.org/en/about/previous-releases); exact version approval is deferred to implementation, not invented from local SDK versions.

One fresh sandbox runs one invocation. Trusted supervisor sends a single UTF-8 JSON record through dedicated input descriptor; adapter invokes exported handler and writes one JSON result through a separate control descriptor. stdout/stderr are logs only, never parsed as trusted worker messages. Supervisor validates lengths/schema and persists success only after exit and output validation. Child code can lie about its result; it cannot create worker/control credentials.

```json
{"protocol":"superso.functions/1","execution_id":"UUID","attempt":1,"deadline_at":"RFC3339","input":{"name":"Ada"},"context":{"project_id":"UUID","environment":"development","function_id":"UUID","deployment_id":"UUID","subject_id":"UUID-or-null"}}
```

Result: `{"protocol":"superso.functions/1","output":{"hello":"Ada"}}`; failure: `{"protocol":"superso.functions/1","error":{"code":"USER_ERROR","message":"safe summary"}}`. Output any finite JSON value, including null; reject NaN/Infinity, invalid UTF-8, oversize or multiple result records. Only the trusted supervisor assigns terminal status and usage. Service capabilities are delivered separately via broker channel; never in input/context/logs. Response input cap 256 KiB, output cap 256 KiB, log cap 1 MiB/attempt. No streaming outputs in v1.

## Language qualification matrix
| Runtime ID family | Entry convention | Dependency and build contract | Execution | Caveats and cold start |
|---|---|---|---|---|
| node-js | ESM `handler.mjs` export async handler(input, context) | package.json + package-lock.json; `npm ci --ignore-scripts`; optional native/script dependencies rejected in first adapter | pinned node loads trusted adapter importing entry | Interpreted/JIT; module load cold cost measured; no process reuse initially |
| node-ts | `src/handler.ts` export async handler | same npm locks; pinned tsc via trusted toolchain, fixed tsconfig, emits ESM; typecheck before artifact; no user compiler plugins | same node adapter, compiled JS entry | TypeScript is build language, not an independent execution engine |
| go | package function, `func Handler(context.Context, json.RawMessage) (any,error)` | go.mod/go.sum; `go mod download`, `go mod verify`; generated runner; `CGO_ENABLED=0 go build -trimpath` fixed args | trusted wrapper entry binary | Native compiled Linux binary; CGO initially unsupported; target architecture explicit |
| python | `handler.py`, `def handler(input, context)` or async def | requirements.txt with all transitive versions/hashes; `pip install --require-hashes --only-binary=:all:` into isolated bundle | pinned python -I adapter loads entry | Interpreted; wheels must match ABI/OS/arch; source distributions rejected initially |
| dart | `lib/handler.dart`, `FutureOr<Object?> handler(Object? input, FunctionContext context)` | pubspec.yaml + pubspec.lock, `dart pub get --enforce-lockfile`; generated bin/runner.dart; `dart compile exe` | compiled Linux runner executable | Native AOT; Dart server code only; no Flutter engine/UI plugins or native hooks in initial profile |

All commands are fixed argument arrays in a trusted adapter, never shell strings expanded from source manifests. Build scripts/dependency code remain untrusted even when lifecycle scripts are disabled. Native dependencies, FFI, hooks, subprocesses and package-registry egress require separate qualification. Dart compilation reference: [dart compile](https://dart.dev/tools/dart-compile); current build-hook guidance means hook-bearing packages must be rejected by this proposed simple profile, not silently miscompiled.

## Common limits and security
Runtime image Linux/amd64 initially; arm64 separate image + build + ABI tests before activation. Memory default 256 MiB, max 512 MiB; CPU 0.5 vCPU default/max 1; admission deadline default 30s/max 60s; tmpfs 64 MiB; max processes 64; no writable host mount, root, host networking, devices, ptrace, container socket or package registries during execution. Nonsecret env from immutable config; reserved SUPERSO_ names blocked. Secret file references delivered by supervisor to tmpfs with 0400 permissions, removed on teardown. Environment injection is opt-in; user code can always disclose a secret it receives, so grant sparingly.

Registry access only from isolated build through allowlisted authenticated proxy with project-separated or read-only digest-keyed public caches. No private dependency support until encrypted short-lived registry credentials and provenance handling are qualified. Execution networking deny by default; approved external domains through DNS-aware proxy with private/link-local/metadata IP blocks, rebinding and redirect revalidation. Broker-only service access initially.

Fresh process/sandbox per invocation, no warm execution state or shared tenant cache. Image/artifact read-only caches may be shared by digest with authorization on fetch. Cold start reports sandbox boot + adapter load separately. Timeout, OOM, process exit, adapter parse error and user error have separate classes. All limits enforced outside the language process. stdout/stderr bounded/redacted; exception stack available only to owner, sanitized summary to invoker.

## Illustrative handler bodies
These snippets show proposed handler signatures, not runnable SDK APIs or complete adapter implementations.

```javascript
// handler.mjs
export async function handler(input, context) {
  return {hello: String(input.name ?? 'world')};
}
```
```typescript
// src/handler.ts
export async function handler(input: {name?: string}, context: unknown): Promise<{hello: string}> {
  return {hello: input.name ?? 'world'};
}
```
```go
package function
import ("context"; "encoding/json")
func Handler(ctx context.Context, input json.RawMessage) (any, error) {
    var value struct { Name string `json:"name"` }
    if err := json.Unmarshal(input, &value); err != nil { return nil, err }
    return map[string]string{"hello": value.Name}, nil
}
```
```python
# handler.py
def handler(input, context):
    return {"hello": str(input.get("name", "world"))}
```
```dart
// FunctionContext is a proposed runtime adapter type, not a Flutter SDK type.
Future<Object?> handler(Object? input, FunctionContext context) async {
  final data = input as Map<String, Object?>;
  return {'hello': data['name'] ?? 'world'};
}
```

## Adding a runtime
Supply immutable definition, supported-version lifecycle, licensed base, deterministic adapter build, canonical JSON fixtures, cancellation/timeout/OOM enforcement, forbidden-syscall tests, offline execution test, dependency reproducibility evidence, supply-chain scan, all T-RUNTIME cases and isolation review. Runtime list returns only qualified enabled definitions. Revoke compromised digest for new deployments/executions; cancel active use if required, retain historical metadata. Future WASI adapter needs identical external invocation semantics but explicit unsupported packages/capabilities; no automatic Dart/Flutter-WASI equivalence.

## Normative adapter engineering supplement
Read25 for exact submitted layouts, fixed commands, complete five-language lifecycle fixture, runtime-key/internal-UUID mapping, same-family upgrade contract, binary/control framing and guest broker transport. Old handler bodies above are illustrative user handlers, not complete runners. Generic lease_id is universal; execution_attempt_id is nullable outside execution. ResourceLimits excludes retry attempts; configuration.retry_policy owns retry mode/max_attempts/side-effect declaration.
