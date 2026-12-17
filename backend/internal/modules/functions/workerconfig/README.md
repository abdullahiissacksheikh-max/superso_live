# Disabled worker metadata decoder

`Decode` accepts only the approved rendered `superso.functions.pool-worker-plan/1` disabled declaration. See [SCHEMA_PROPOSAL.md](SCHEMA_PROPOSAL.md) for exact fields and limits. Root approved that proposal and the four inert `DISABLED_CHECK_ONLY` sentinels before implementation.

This is a standard-library, in-memory syntax checker, not an operational config loader. It never follows path references or manifests, looks up accounts, resolves hosts, verifies cryptography, registers workers, or provides activation authority. Zero slots and false safety flags are mandatory. Production stage text remains inert metadata. Existing planning templates are intentionally rejected until rendered; no example was changed.

The opaque result retains only selected checked metadata; runtime-key getters clone their slices. String, GoString, JSON and errors omit supplied values and references. Private keys, public pins, signed receipts, host properties and identity correspondences are not verified. URL parsing is lexical only. Tests use trusted synthetic in-memory declarations; they are not host, provider, TLS, staging or runtime proof.

Implementation and its tests require independent review. Qualification, a real config loader and all activation gates remain separate work.
