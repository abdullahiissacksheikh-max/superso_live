# Assigned secret versions (W11)

`Store.Resolve` is an execution-supervisor-only native service for the canonical
private `POST /internal/v1/functions/jobs/{jobId}/secrets/resolve` endpoint.
`LeaseProof` is the complete request; callers cannot choose secret/version/name,
project, environment or configuration. `SecretMaterial.bindings` contains only
`name`, `version_id` and `value_base64`. Go `Binding.Value` uses `[]byte`, which
`encoding/json` emits as a base64 string; `Destroy` clears the owned raw buffers.
The private transport clears its encoded response buffer after writing it and
never logs request tokens, values, ciphertext, wrapping keys or provider errors.

The same native database pool and `Engine.WithObjectAuthority` are mandatory.
The child control context is at most one second. The original current execution
lease, mTLS peer, epoch, deadline, application key/subject or current owner,
immutable deployment/configuration and physical attempt must still match. Build
and readiness peers/jobs cannot resolve secrets. Ref names are configured aliases
and must be reserved-safe, unique and distinct from nonsecret environment names;
the vault secret's display name does not redirect a reference.

`Keys` reuses the existing `logpolicy.Keys` retained dedicated-key interface.
There is no default, engineering/JWT/API/database key fallback or provisioning
adapter. Returned key buffers must be fresh and caller-owned. `Authority` is a
mandatory **W11 release** qualifier for the original supervisor/runtime and
current pinned grant/key custody policy. Sharing a Go method signature with a
capture qualifier does not authorize substituting one. Its opaque SHA256 policy
identity must stay stable across the operation. Nil and typed-nil providers deny,
including an execution with no secret references.

Decryption exactly matches `management.DedicatedKeys`: wrapped DEK uses
`security.OpenSecret` with `KeyID="wrap:"+retainedKeyID`; the value uses the stored
12-byte nonce and ciphertext prefixed with envelope version 1, and exact AAD
(project, environment, secret UUID, immutable version number, retained key ID).
Active/latest version pointers never redirect the pinned version. All referenced
secrets/versions must remain unrevoked and unpurged. Current retained keys are
checked before/after decryption and again across the aggregate operation. Bound
limits are 20 refs, 16 KiB per value and 64 KiB total UTF-8 value bytes, matching
management validation. Cipher blobs are length-guarded before SQL transfer.

Callback-safe detached scopes and exact pre/post snapshots cover configuration,
refs, envelopes, grants and logical quota policy. Same-transaction callback
mutation cannot authorize altered material or commit a changed policy as a side
effect. Native engine authority is checked again in its original transaction
before commit. Qualified key custody, real supervisor/host/runtime isolation and
same-candidate lifecycle acceptance remain mandatory external gates; fixtures
explicitly simulate those providers while exercising real SQL and AEAD.

Root must add the private `Secrets workersecrets.Service` option and call
`registerSecrets(mux, o.Registry, o.Secrets)` under the existing shared private
mTLS registry/rate guard after independent review. No public route is added.

## ENG-047 private integration

The native assembly now installs W11 in the private registry. A trigger assignment reaches W11 only through a live worker-engine callback with a verified sealed claim, current transaction and exact job. Producer authority is checked again after the callback. W11 independently verifies the current pinned secret bindings and requires supervisor release authority. No owner or application identity is synthesized. Signing-key families are excluded at configuration, trigger binding, HTTP authentication and worker release for every actor. Existing disabled or overlapping references require explicit separation before use. The owner can disable an overlapping trigger without retaining a usable secret.
