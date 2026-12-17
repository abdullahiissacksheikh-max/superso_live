# Owner configuration and write-only secret persistence

This package supplies the store-level parts of M21–M23 and M48–M54. It has no route registration, tenant secret read endpoint, environment loader or provider connection. Owner principals must come from the existing verified dashboard session, never a client-supplied developer ID.

Configuration creation validates the canonical typed fields, UTF-8/encoded byte caps, reserved `SUPERSO_` names, limits and retry/invocation policies. It creates an immutable numbered revision and pinned secret references. Rotation does not change those references or an active deployment. Anonymous invocation policies and later service actions are unavailable. Nonempty grants require a trusted injected `GrantValidator` for actual project/environment ceilings and resource qualification; no validator permits them by default. Server invocation policies require a nonempty allowlist of current, project-owned trusted-server keys with the exact Functions invoke scope plus legacy write authority. A draft configuration does not grant live execution authority.

Secret creation/rotation generates a new data key for each immutable version. The `DedicatedKeys` implementation uses the existing `security.SealSecret` AEAD primitive, dedicated injected wrapping material, a separate keyed idempotency MAC, and project/environment/secret/version/key bindings. Ciphertext, wrapped data key and nonce are stored separately; management responses and cached outcomes contain metadata only. MAC input exists transiently for request equality; raw secret values and raw low-entropy secret hashes are not persisted in idempotency metadata. No keys are discovered from `.env`, engineering credentials or JWT signing material.

`DedicatedKeys` is a local encryption implementation, not approved production custody. Provisioning, access controls, historical key availability, wrapping-key rotation, MAC continuity over the 24-hour replay window, revocation journals, secure backup/restore and private runner resolution remain qualification gates. Missing custody denies new secret writes. Metadata reads and emergency revocation remain available without custody. Revocation marks the selected version, advances secret authority, fences affected active/pinned functions and requests cancellation of affected executions. It cannot retract bytes already read by a guest.

Deletion follows the canonical M54 inventory's strict referenced-secret rejection: any retained configuration reference yields a conflict. Without references it revokes/tombstones the secret and creates a **pending** purge operation. No purge worker is implemented here and no physical erasure/backup-erasure completion is claimed. The schema's unique secret name remains occupied while its tombstone exists.

Lists use bounded keyset pagination, stable ordering and parent/filter-bound cursors. Secret search filters names; nonempty status filters and config/version search are rejected until a concrete status/search contract exists for those immutable entities. There is no silent ignored filter.

Run local checks from `backend`:

```sh
go test ./internal/modules/functions/management -count=1 -race
go vet ./internal/modules/functions/management
```

Tests use newly initialized private Unix-socket PostgreSQL clusters. They cover actual AEAD wrapping/decryption with fixture keys, tenant-bound authentication failure, safe projections/audit/cache, replay/conflict, immutable ciphertext and configuration revisions, concurrent numbering, secret byte/aggregate limits, reserved/strict JSON validation, valid cross-project reference denial, server key allowlisting, grant qualification fail-closed behavior, revocation fences and referenced deletion. Fixture grant validators prove persistence wiring only. No Development/Staging, private resolver, real service ceiling, hostile runtime or complete IMP gate is approved by these tests.
