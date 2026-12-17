# Independent W11 assigned secret release review

Status: scoped passed after WS01 correction; earlier review and failure evidence preserved (2026-12-12). Author: result_delivery. Reviewer:
independent recovery QA. Scope: frozen workersecrets/** and workerapi/secrets_http*
only; no root private registration approval yet. All6author hashes match before
checks; saved114author races/0fail/skip (27service+87privateAPI including19W11)
are historical evidence. Reviewer owns only new *_recovery_review_test.go files,
this report and source manifest. Native private custody gate is reviewed separately.

Acceptance: execution-only current physical lease/actor/config/refs, mandatory
current dedicated keys and qualified W11 release authority, exact pinned AEAD
secret versions/ref aliases,20refs/16KiB each/64KiBtotal, pre/post native metadata,
crypto/key/revocation and caller/transport zeroing. No guest/provider/tenant code.
Unknown terminal restriction "This content can't be shown" remains UNRESOLVED;
affected verification UNKNOWN, no reproduction/reconstruction/bypass/retry.

## Independent scoped verification

`.run/functions/assigned-secrets-independent-recovery.jsonl` passed50 focused
race test/subtest cases, zero failures/skips; vet passed workersecrets/privateAPI.
This includes27service and19W11HTTP author cases, plus four independently authored
reviewer cases. All six frozen author hashes remain identical after checks; no
production or original test was changed. Exact source/fixture fingerprints:
[W11_ASSIGNED_SECRETS_RECOVERY_SOURCE.json](W11_ASSIGNED_SECRETS_RECOVERY_SOURCE.json).

Independent additions exercise final qualification callback subject revocation
inside the same actual SQL transaction: no material returns and the failed release
rolls back callback mutation. A changing valid qualification identity denies and
destroys output; typed-nil retained keys cannot grant an empty-reference release.
The private HTTP layer destroys any service-returned material even when service
returns a denial, and emits no binding bytes. Existing checks cover original
pinned alias/version, management-compatible AEAD, key rotation/revocation, envelope
tampering, actor and physical lease/config/ref ancestry, reference/value/aggregate
bounds, forbidden build/readiness pools, empty references and mandatory provider
qualification, pre/post same-TX configuration/grants/quota mutation, strict proof
wire and typed errors. Caller Destroy zeroes held plaintext backing buffers.

Source review confirms output is exactly bindings:name/version_id/value_base64;
no wrapping metadata or key/cipher material appears. Ref alias is separately
validated and need not equal vault display name; AEAD uses the existing immutable
project/environment/secret UUID/version/key binding shared with management.
Active/latest pointers never replace pinned versions. Current W11 release authority
is mandatory and cannot implicitly use log capture qualification. Key/DEK/plain
failure buffers clear, detached callback scope cannot mutate engine authority,
and all native configuration/grant/quota/ref envelopes are rechecked after IO and
final qualification. Native private object authority integration is a separate
root review; its source dependency hash is recorded without blanket approval.

No unresolved finding in this W11 slice. Actual SQL, native Claim and dedicated
management-compatible AES envelope are exercised; host/runtime/key custody and
W11 qualification are explicitly simulated. HTTP cached private identity models
the central authenticated private guard; central mTLS and real worker/guest
operations are not newly verified here. Root Options.Secrets/default registration
was absent during review and remains a separate assembly delta. Host/key policy
qualification, current supervisor isolation, real secret transport to guest,
shared stages and full platform/release acceptance remain open. Unknown terminal
restriction stays UNRESOLVED without reproduction or bypass.

## Separate private registration delta (scoped passed)

After the service review, root added only the workersecrets import,
Options.Secrets field and registerSecrets call after registerObjects inside the
existing shared mTLS/current-registry/durable-request guard. Nil service remains
unavailable; no new listener/auth/key/default trusted provider was introduced.

Independent new TestSecretsRecoveryCanonicalRegistrationUsesRealMTLSAndSQLGuard
passed one race case and privateAPI vet in
`.run/functions/secrets-registration-independent-recovery.jsonl`. It runs a real
loopback TLS handshake with synthetic CA/client certificates and disposable SQL
registry/rate accounting: canonical registration dispatches,600retained request
markers produce429beforeservice, then online revocation produces401on the reused
TLS connection without calling service again. W11 provider here returns explicitly
synthetic empty material, so this is authentication/registration assembly proof,
not real supervisor/runtime secret delivery. Existing50service/transport checks
remain unchanged. Unknown restricted verification remains UNRESOLVED.

Final registration source was rechecked after the separate OT03 HTTP abort
correction: the new real mTLS/SQL W11 registration test remains passing in
private-object-abort-and-registration-independent-final.jsonl, with privateAPI
vet. Final shared server and new registration reviewer fixture hashes are recorded
in OBJECT_TRANSFER_RECOVERY_SOURCE.json; no W11 service source changed.

## WS01 reopened after native actor fallback review (open)

Prior50case scoped pass and registration evidence above remain historical and
unchanged. Subsequent root/author source review identified current()'s fallback
for any non-owner/non-application native actor. Independent
TestSecretsRecoveryUnknownNativeActorDeniedBeforeRelease inserts a new execution
with unknown_review_actor BEFORE its actual native Claim, so its sealed original
truthfully contains that actor. Under an explicitly simulated qualified release
hook, Resolve returned nil error, one decrypted binding, three retained-key calls
and two release-authority calls. No plaintext was printed. Failure preserved in
assigned-secrets-unknown-actor-independent-regression.jsonl.

This is an unsupported native actor authorization fallback; signature/actor-name
syntax or a generic release qualifier is not a native trigger/delivery authority
proof. Scope reopened and author correction requested under root's explicit
freeze release. Until actual native trigger/delivery ancestry exists, W11 must
deny every non-owner/non-application before any secret/key/provider release.
No reviewer production fix or restricted verification was attempted.

## WS01 final independent correction (scoped passed)

Author refroze store.go at
e93ac991fb3f961e158415c3fa3bc6ffb99b9cc032ea0eb060ef2535769f0da8.
current() now explicitly denies every actor other than owner/application before
native SQL/current release, Authority.Validate or retained-key calls. Generic
qualification or actor-name/signature syntax cannot stand in for native trigger/
delivery authority; future actors require their own qualified native ancestry.
No other service/transport author source changed.

`.run/functions/assigned-secrets-independent-WS01-corrected.jsonl` passed52focused
race test/subtest cases, zero failures/skips, plus both package vets. This repeats
the50case service/private transport scope with the unchanged new unknown-actor
negative and canonical real mTLS/SQL registration case. The negative now denies
with zero bindings, zero key calls and zero qualified-release calls. Native
owner/application positives remain passing; original unknown-actor failure and
old50/114evidence are preserved rather than rewritten.

Current source and reviewer fingerprints:
[W11_ASSIGNED_SECRETS_ACTOR_CORRECTED_SOURCE.json](W11_ASSIGNED_SECRETS_ACTOR_CORRECTED_SOURCE.json).
No unresolved finding in the corrected W11 service/registration scope. Runtime,
qualified host/key/supervisor secret delivery, shared stages/full platform and
unknown terminal restriction remain open exactly as stated above.
