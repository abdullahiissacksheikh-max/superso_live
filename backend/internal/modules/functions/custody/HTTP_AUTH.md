# Native signed HTTP secret authentication

IMP16-H01-SECRET-AUTH implements an isolated tenant-secret authenticator, not an
HTTP route or durable ingress. The raw-body verifier's existing 256 KiB cap is
unchanged. The separately approved 320 KiB transport mapping needs later source
release/review; this slice never silently raises its limit.

`NewHTTPAuth` requires explicit same-DB wrapping-key and HTTP-purpose-policy
providers, including typed-nil rejection. Provider key results are owned copies:
the authenticator clones and clears them. Providers must obey cancellation and
must use the exact supplied transaction for Core-dependent policy. No default,
environment/engineering credential, owner principal or host credential fallback
exists. A test provider is not a qualified deployment key service.

`WithTransaction` begins on the constructor's DB and creates a private binding
to that exact authenticator instance, DB, transaction and active lifetime. It
rejects nil callbacks and canceled contexts. Callback error/panic deactivates
the binding and rolls back; only callback success plus a live context can commit.
There is no API to adopt an arbitrary Tx, no session-variable/introspection check
and no second DB connection for fake ownership validation. Escaped contexts,
another authenticator instance and another transaction cannot reuse the binding.
The transaction has a ten-second outer bound; individual authentication has a
one-second metadata/key-use bound. Panics propagate after cleanup.

`VerifyHTTP` copies the bounded headers/raw body before callbacks. Current native
SQL checks bind active owner/project/environment/deletion fence, enabled function
and signed_http trigger, positive revision, current epochs, pinned secret/version,
retained envelope shape and revocation/purge state. A pinned retained version may
differ from the active secret version; active-version rotation does not silently
replace it. The explicit current HTTP-use policy decides whether it is usable.

Bounded SQL-only hashes cover the relevant complete native trigger/function/
secret state and version metadata plus ciphertext/wrapped-key/nonce SHA256, never
whole encrypted envelopes in authority snapshots. Each purpose/key callback is
bracketed by current-state comparisons. Actual bounded encrypted columns are
loaded only for native `SecretBinding`/`OpenSecret` decryption with the existing
wrap: AAD. Retained key and purpose policy are checked again after decrypt;
native changes or changed wrapping bytes deny. Temporary wrapping/DEK/plaintext,
cipher-envelope and raw-body copies are cleared. No secret material is returned.

Finally, existing Verify checks exact raw HMAC/signature headers against current
SQL clock before parsing anything. The positive fixture intentionally signs
non-JSON bytes to prove this ordering. Result metadata contains IDs, revision/
epochs, wrapping key ID, event identity, signed time and raw-body SHA only. It is
not an admission capability, replay proof or authorization to publish/execute.

Future initial H01 authentication can use readOnly=true and must close that
transaction before parsing. Final H01 admission must use a separate writable
WithTransaction, acquire its approved global→project/function/trigger locks,
reauthenticate and perform actual same-TX admission. None of that orchestration,
immutable HTTP producer proof, prebuffer/attempt budget, rate policy, public
registration, current worker qualification or runtime/provider execution is
installed by this slice. Missing those gates still blocks activation.

Author tests use self-owned disposable PostgreSQL, actual randomized native
AES-GCM envelope encoding and HMAC, static synthetic keys and explicit injected
purpose policy. They cover raw identity and the unchanged boundary, native
revocation/ancestry/status and SQL clock, callback mutation/rollback, concurrent
committed revocation, changed retained key/late purpose policy, input detachment,
constructor failure and transaction ownership/lifetime/error/panic. Exact runs
and any failed captures are recorded in HTTP_AUTH_IMPLEMENTATION_EVIDENCE.json.
Independent review remains mandatory; author green is not self-approval.

No private W10/workerengine/nativeassembly source was changed or used to build
this seam. Their existing read/review restrictions remain unresolved. No broad
test, server, tenant/compiler/VM/provider, shared DB or Production action is part
of this work.
