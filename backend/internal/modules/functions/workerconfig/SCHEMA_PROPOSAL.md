# Disabled worker-plan decoder proposal — approval required

This is a schema proposal, not an implemented decoder or worker qualification. It preserves the field names and JSON types in [pool-worker.example.json](../../../../../config/functions/pool-worker.example.json). The existing file remains an unrendered planning template and is intentionally rejected. No planning example is changed.

## Exact candidate shape

All keys below are required; unknown or duplicate keys, null values, invalid UTF-8, trailing JSON, case-folded aliases, and unresolved `@…@` placeholders are rejected. Objects must have exactly their listed keys. No defaults, interpolation, environment expansion, or normalization is performed.

| Field | Proposed accepted value or bound |
|---|---|
| `schema` | Exactly `superso.functions.pool-worker-plan/1` |
| `status` | Exactly `DISABLED_CHECK_ONLY` — proposed rendered status requiring root approval |
| `deployment_stage` | `development`, `staging`, or `production`; metadata only, including production, never permission to act |
| `pool` | `build`, `readiness`, or `execution` |
| `worker_id` | Canonical lowercase, nonzero UUID string |
| `certificate_fingerprint_sha256` | Exactly 64 lowercase hexadecimal characters; syntax only |
| `control_url` | HTTPS URL, explicit port 1–65535, hostname or IP literal, no userinfo/query/fragment and no path except empty or `/`; maximum 2048 UTF-8 bytes |
| `tls` | Exact nested fields specified below |
| `supervisor` | Exact nested fields specified below |
| `asset_pin_inventory_file` | Required bounded absolute path reference; never followed |
| `runtime_keys` | Array of 0–64 distinct nonempty strings, each at most 128 ASCII bytes from letters, digits, `.`, `_`, `-`; metadata, not a recognized or qualified-runtime claim |
| `slots` | Integer token exactly `0` |
| `guest_network_interface`, `untrusted_source_execution_on_host`, `host_environment_forwarding`, `host_mounts_or_container_socket`, `database_credentials_available_to_worker_or_guest`, `receipt_signing_private_key_available_to_worker` | Each exactly `false` |
| `guest_agent_and_result_bridge`, `health_interface` | Each exactly `DISABLED_CHECK_ONLY` — proposed inert string sentinel requiring root approval; no interface is selected |
| `local_test_adapters` | Exact object `{ "allowed": false, "production_allowed": false }` |

`tls` has exactly `certificate_file`, `private_key_file`, `control_ca_file` (path references), `verify_server_name` (nonempty ASCII DNS name or IP literal, maximum 253 bytes, no whitespace/control characters), and `minimum_version` (exactly `TLS1.3`). URL/server-name syntax is checked without DNS or certificate inspection; actual private routing, SAN matching, trust and TLS configuration remain external requirements. Client hostname syntax must not be confused with a listener's numeric bind-address rule.

`supervisor` has exactly:

- `asset_root`, `work_root`, `qualification_public_key_file`, `artifact_verifier_keys_file`, `signed_qualification_receipt`: path references.
- `uid`, `gid`: JSON **strings**, preserving the planning types; canonical ASCII decimal integers 1–4294967294, no leading zero, sign, whitespace or account-name lookup. JSON numeric IDs are rejected. These guest metadata IDs never authorize a host credential change.
- `privileged_launcher_interface`: exactly `DISABLED_CHECK_ONLY`, the same proposed inert sentinel; no socket, executable or launcher protocol is inferred.

Each path reference is a nonempty absolute POSIX path of at most 1024 UTF-8 bytes, with no control characters, `@` placeholder marker, shell expansion markers (`$` or backtick), `.`/`..` segments, or empty interior segments. Validation is lexical only: no open/stat/readlink, existence, ownership, permissions, containment, symlink or key-material claim. Roots and references are not used to construct a command or open a resource.

## Status and unresolved capability decision

The example's `DISABLED_UNRENDERED_TEMPLATE_PENDING_CLI` status, and its three `PENDING_…` launcher/bridge/health values, are **not accepted**. They describe unresolved planning, not rendered configuration. The proposed replacement `DISABLED_CHECK_ONLY` is a string value within the existing shape, explicitly denoting absence of an executable capability. It does not invent a launcher, bridge or health API. Any other value in these four fields is rejected by this first decoder. Root must approve this exact value choice before implementation; accepting the example unchanged is not proposed.

## Public pins versus file references

The leaf-certificate SHA-256 is the only inline pin in this plan. The asset inventory, qualification public key, artifact public-key set and signed receipt remain required **references**, not inline public key bytes, asset digests or verified evidence. The separate [asset-pins.example.json](../../../../../config/functions/asset-pins.example.json) has its own `superso.functions.asset-pins-plan/1` schema and disabled runtime inventory. This decoder neither opens that file nor copies its fields into a competing worker-plan shape. A digest-looking string is not cryptographic validation. No private key, PEM, credential or host address is generated.

## Decoder boundary and limits

Proposed limit: 64 KiB input and nesting depth 4 (root, nested object/array, scalar leaves; reject deeper values before conversion). The exact schema already bounds all collections. A future pure parser uses only the standard library and has no filesystem, environment, networking, SQL, process, cryptography, nativeassembly or held-source dependency. Parsing URL/IP syntax performs no network operation. Returned data is detached from input buffers; diagnostics name fields/reasons without echoing supplied values.

A successful result means **syntactically checked disabled metadata only**. It supplies no activation token, runtime factory, launcher handle, verified pin, host qualification, read file, listener, or execution method. Zero slots and every safety boolean false are mandatory even if external references happen to be real. Future activation requires a separately reviewed contract and genuine provider/host evidence; this decoder cannot enable it.

## Proposed implementation after approval

Only NEW `workerconfig/{types.go,decode.go,validate.go,decode_test.go,README.md,IMPLEMENTATION_EVIDENCE.json}` and the registered task record. Tests would use synthetic in-memory JSON only: exact-key/duplicate/null/placeholder rejection, string UID/GID compatibility, input/depth/string/array bounds, unsafe booleans/nonzero slots, reference non-following, and detached output. No source or test implementation has been performed. Independent review remains required.

Evidence inputs: `config/functions/README.md`, `config/functions/pool-worker.example.json`, and `config/functions/asset-pins.example.json` (read as planning data only); `work/initiatives/SUPERSO-FUNCTIONS/WORKER_BOOTSTRAP_CONTRACT.md` and actionability A03. Held assembly and W10 sources/outputs were not consulted.
