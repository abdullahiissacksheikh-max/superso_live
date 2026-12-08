# Independent security review — final record

All reviewers were **AI** (separate Claude agents that did not write the reviewed code), working read-only in scratch copies with disposable local PostgreSQL; none accessed Production. **Human (owner) security review: not performed** — recorded as open.

| Scope | Rounds | Verdict | Key findings → resolution |
|---|---|---|---|
| ARCH-01 plan | 3 reviewers + R2 | PASS-WITH-CORRECTIONS | see [20](../20_INDEPENDENT_SECURITY_REVIEW.md) |
| A0/A0b (2438cdd) | 1 + fixes | PASS after fixes | EnsureDefault override, hub blocking, subcollection parsing, revocation, `exists` operation → fixed |
| SDK 0.5.3 | 1 | PASS-WITH-CORRECTIONS | TS shim, malformed bases, Dart authority, reference check, sync throws, raw encodeURIComponent, alias log → fixed |
| B payments (1e8d068) | 2 | R1 **FAIL** → R2 PASS-WITH-CORRECTIONS | H1 cross-user replay, H2 reconciliation double charge, M1 HPP approved-on-create, M2 foreign reference to provider, M3/M4 read ownership/compat, L1-L5 → fixed; transition read exposure → owner sign-off open; shared reference namespace + stripe_010 split after R2 |
| SDK 0.5.4 | 1 | PASS-WITH-CORRECTIONS | 503 status, idempotency docs, key fallback, typing note, indent → fixed |
| Skills 0.5.3 / 0.5.4 | 1 each | PASS-WITH-CORRECTIONS | invented Flutter method, Future-failure wording; 0.5.4 wording ×3 → fixed |
| ARCH-13 (01e2da9) | 1 | PASS-WITH-CORRECTIONS | case-insensitive path bypass → fixed in 790d099 with regression test |
| C authorization (20b7625) | 2 | R1 **FAIL** → R2 PASS-WITH-CORRECTIONS | F1 self-promotion (HIGH), F2 cursor oracle, F3 explain leak, F4 planted role docs, F5 race, F6 default fallback, IP validation → fixed; R1/R2 Low documented; F7, F8, correction 7 (→ ARCH-14) deferred with reviewer agreement |
| Dashboard D (7b48b2b) | 1 | PASS-WITH-CORRECTIONS | 6 minor UI/a11y fixes applied |
| SDK 0.6.0 (03c3b2d, a62c4f7) | 1 | PASS-WITH-CORRECTIONS | parity of helper, POLICY_UNAVAILABLE pass-through, media wrapper, docs → fixed |

## Security acceptance criteria (plan 18)

| # | Criterion | Status |
|---|---|---|
| 1 | public key alone cannot perform privileged operations | verified (tests, Staging 27/27, external tests) |
| 2 | users cannot promote themselves | verified after F1/F4 fixes (adversarial tests re-run) |
| 3 | no cross-project access | verified (key/token mismatch 401, cross-project ids 404, role lookup scoped); dashboard cross-developer access fixed (ARCH-13) |
| 4 | disabled users lose access immediately | partial: `/v1/users` refuses disabled actors; finite tokens elsewhere expire (unchanged behaviour) |
| 5 | app admins cannot reach `/api/v1`, provider secrets, other projects | verified |
| 6 | provider secrets never returned by `/v1` | verified for new routes; not separately re-scanned for all routes |
| 7 | users cannot read/mutate others' transactions | verified (signed-in users); key-only transition reads remain until enforcement (owner sign-off open) |
| 8 | authorization in the backend | verified (HTTP-level tests) |
| 9 | legacy keys gain no authority | verified (0 keys converted; `users:admin` scope unchanged) |
| 10 | error bodies carry codes/operation names only | verified after F3 |
| 11 | existing workflows pass | verified (full suite green) |

## Open security items
Human review; owner sign-off on the payment key-only read transition; ARCH-14 token hardening; F7/F8; Production key-based verification ([report](PRODUCTION_VERIFICATION_REPORT.md)).
