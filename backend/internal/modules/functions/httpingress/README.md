# Signed HTTP authentication boundary

Candidate H01 signature and input-validation helpers. It is not registered as a public
endpoint and does not claim event persistence, deduplication, rate limiting,
secret qualification, trigger admission or execution acceptance.

`Verify` implements the existing chapter09/OpenAPI contract: exactly one of each
X-Superso-Timestamp, X-Superso-Event-Id and X-Superso-Signature header; nonnegative
integer Unix seconds; UUID event identity; lowercase64hex HMAC-SHA256 over the
EXACT timestamp header + dot + EXACT event-id header + dot + EXACT raw body.
Header duplicate detection is case insensitive even for direct map adapters.
Both clock directions use an inclusive300second window, without truncating the
server's nanoseconds. MAC comparison is constant time. Returned metadata contains
only detached IDs, signed time and SHA256 body digest, never the key or body.

Trusted Core must supply current trigger-bound tenant secret bytes from its
native vault and an authoritative current clock. Engineering Infisical, JWT,
worker, broker, wrapping and platform-provider credentials are not signing keys.
This primitive does not retrieve a secret or infer policy from an event ID.

Before this primitive, a future public HTTP adapter must reject compressed or
unsupported requests and cap raw reads BEFORE allocation. After authenticating,
it must validate the canonical SignedEvent schema and durably bind trigger/event
identity AND exact body digest in the same authorized ingestion transaction.
Every replay still needs a current signature/window/current secret policy check;
changed bodies conflict. That integration must reuse native encrypted input,
transactional outbox/trigger quotas, deduplication, expiry and recursive-event
limits rather than treating this result as execution authorization. No API-key or
owner fallback is permitted. Native H01 remains open until those gates pass.

Tests use only public deterministic synthetic key bytes and trusted byte vectors.
The expected known HMAC and digest were independently calculated using Python's
stdlib. No network/provider, secret retrieval, database, VM or tenant code runs.
The unknown historical terminal restriction remains unresolved and is not retried.

`MapSignedEvent` is a separate pure helper for the exact `{event_type,data}`
schema. Trusted custody must authenticate the original bytes before calling it.
It rejects unknown or duplicate keys, invalid Unicode, nonfinite values and
excessive depth through the existing runtime JSON validator. It preserves number
precision and maps the complete envelope to detached canonical input of at most
256KiB. The event name has at most100 Unicode code points; the schema does not
require a nonempty name. The raw envelope has a separate320KiB bound.

At the historical mapper checkpoint the signature primitive still had its 256 KiB bound. Its focused
author checks passed47 package test/subtest events under the race detector and
vet; independent review is recorded in H01_EVENT_INPUT_TASK.json under the
Functions initiative. No durable ingress or execution gate follows.

## Integrated custody boundary

ENG-047 aligns raw signatures with the 320 KiB envelope. The mapped input remains limited to 256 KiB. WithVerifiedHTTP reserves a bounded body, commits the SQL project attempt budget, authenticates exact bytes before mapping and repeats the check under admission locks and after the private callback. An unsuccessful callback rolls back its transaction. Attempt charges persist.

The callback is an internal transaction boundary. It does not expose a public route or return an acceptance receipt. Activation still requires a compatible non-schedule admission proof, producer and worker authority, a durable execution mapping and independently verified transport limits. Migration 011 is schedule-specific. Never manufacture a schedule identity to represent another event.

## ENG-047 private admission rehearsal

The previous custody checkpoint now has a private consumer. `custody.HTTPIngress.Admit` and `Transport.Start` compose a bounded private Unix listener for the existing H01 path. Separate delivery and worker tests use disposable 011 and 012 schema extensions. The public contract remains unavailable.

The attempt charge commits before authentication. A successful admission uses the authenticated event UUID and raw digest, canonical input digest, original secret family and revision, active deployment, resource budget, input ledger, execution, job and reservation. The input MAC covers those identities. The policy signs the exact event, current scope, input digest, retained key ID and deployment with a deadline horizon. Locally generated graph IDs, storage binding and the actual deadline are sealed in the persisted proof after that authorization. A replay requires its own current decision. Committed matching replays produce a private 202 response. A changed raw digest for the same trigger/event conflicts even when decoded JSON is equal. A missing proof or stale policy cannot be repaired by replay.

The worker verifier rechecks source, deployment, producer, reservation, charged custody and actual ciphertext before issuing assignments. W11 requires a separate supervisor decision. A signing secret family cannot double as a guest configuration secret. Retained legacy collisions fail closed and can be disabled. No handler receives an owner or app identity on behalf of the producer.

See `TestHTTPNativeAdmissionAndReplay`, `TestScheduleJobNativeProducerGate` and `TestHTTPGraphHoldAndInstallation`. Fixtures use synthetic decisions and actual encryption, PostgreSQL transactions, local sockets and sealed leases. This evidence does not qualify live physical execution, external delivery, public request handling or production activation. JavaScript and Flutter SDKs and their skills have no newly enabled endpoint or response model from this private rehearsal.
