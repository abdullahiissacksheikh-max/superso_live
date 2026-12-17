# ACT-SW01 and ACT-SW08 corrected source review

2026-12-14 · pending → in-progress → passed within the two registered source scopes. Independent reviewer owns this report only. No blocking source finding remains for the original listener ownership or fixed identity issues.

## Original findings

1. RunControl now shares one sync.OnceValue close operation between its deferred cleanup and the listener passed through Server.Serve. Refusal, HTTP shutdown and normal return use the same underlying close. Server.Serve retains its private or loopback TCP check. The wrapper still owns only the listener.
2. fixedControlTLS denies both dynamic selection callbacks and populated name maps. It requires a single static identity with nonempty leaf bytes and a present private key. New retains mandatory verified client authentication, CA presence and TLS 1.3 minimum. The full role still checks its service interfaces and uses the existing engine heartbeat fallback. The independent shutdown deadline, forced-close error and unexpected-serve error behavior remain intact.
3. Additional fixtures count repeated wrapper closes and check refusal of incomplete or dynamic options. Coverage remains partial. Each dynamic example also lacks a valid static identity, so it would reject even if the individual callback guard regressed. Start with a valid config and vary one field per case. A successfully returning shutdown with Serve still blocked until the wait deadline also lacks a focused test. These are coverage observations, not observed runtime failures.

## New TLS constructor

NewControlTLS bounds all three PEM byte slices and the supplied server name. It pairs the private key and certificate, checks the leaf's non-CA status, validity interval, hostname and explicit server authentication purpose. The client pool starts empty and requires one to sixteen distinct current CA certificates with valid basic constraints and certificate signing usage. The delimiter check prevents a skipped malformed earlier CA block from silently admitting a later block. Failures use a generic error. The constructor produces a single static identity, TLS 1.3 minimum and required verified client certificates. Fixtures include an accepted synthetic configuration and seven rejection cases.

The constructor checks leaf identity and key pairing. It does not establish the server chain's trust at a client, validate all server intermediates, prove enrollment or establish credential provenance. RunControl also accepts independently supplied configs and cannot attest their loader. The operator must maintain immutable, qualified dependencies. HTTP shutdown cannot establish worker claim drain, durable settlement or daemon readiness.

## Reviewed SHA-256

| workerapi file | Digest |
|---|---|
| lifecycle.go | 5c0046c947dfabb3eae6a1a3e93829d014243921cbd5ebc2d2c2091ec7aff6ba |
| lifecycle_test.go | 33ea9ca2af9f73d625ec30b1e25ad7cde33a6c2a7e64f3a2cc24ecb9c562be74 |
| control_tls.go | ee911195c5101e2a7aa79647273e8ef4f55199e392221eefbdbb524ba8267852 |
| control_tls_test.go | f83e55019e50a835b1c2bd8f93ba9bfd88658d7e51a8c56ad0cd600cce15d94a |
| server.go, unchanged | 2a2e174ca50d656ecc0a8847548839d8f0abb72d588a2a012e564dd42465a94f |

Static comparison only. No Go tooling, tests, credential generation, handshake, listener startup, database or service execution. Integration and qualification remain open.
