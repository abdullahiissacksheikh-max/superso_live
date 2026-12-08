# Independent QA report — AUDIT-01

Two independent reviewers, both **AI** (separate Claude subagents with no authorship of the audit text), reviewed the draft on 2026-12-08 read-only: no repository file changed, no Production or network access to Superso services. Their verdicts and the author's response are recorded below. Human (owner) review remains open.

| Reviewer | Scope | Method |
|---|---|---|
| A (AI) | AUD-004, 005, 006, 007, 012, 017, 018, 019; users-admin, API key, payment, route inventory (15-row spot-check), authentication, Miftax symptom 2 | checked every cited file:line against the backend; checked the matrix test code against its reported output |
| B (AI) | AUD-001, 002, 003, 008-011, 013-016, 020, 021; base URL, JS/Flutter audits, parity matrix (15-row spot-check), Miftax symptom 1, plan release 1 | re-ran the JS URL harness against the published package (output byte-identical after normalisation); checked Flutter, backend and skill sources |

## Verdicts and disposition

| Finding / document | Verdict | Disposition |
|---|---|---|
| AUD-001, 002, 005, 007, 010, 011, 013, 014, 020, 021 | confirmed | none needed (AUD-013 line nit fixed) |
| AUD-003 | confirmed with correction: Flutter's `message` is also bare text, so JS attribution is inferred | fixed in register and Miftax report |
| AUD-004 | confirmed; matrix exercised 5 of 6 user routes (DELETE static) | wording fixed |
| AUD-006 | confirmed and **understated**: WaafiPay reversal/commit/cancel/refund never look up a local transaction, so any merchant-account transaction is reachable; no local refund-amount check | widened in register, payment audit and final report |
| AUD-008 | confirmed with correction: 5 methods per SDK (`notification.logs()` too) | fixed; plan item 5 extended |
| AUD-009, 016, 017 | confirmed; citations corrected | fixed |
| AUD-012 | confirmed; realtime reads `?api_key=` itself and REST accepts it everywhere | added |
| AUD-015 | **count disputed**: 5 media routes are owner-router only (`if admin`) | inventory regenerated: `/v1` = 273 (not 278), gap = 23 (not 28); owner router now includes 110 media routes (406 total) |
| AUD-018 | not verifiable by reviewers (Production access forbidden to them) | stays author-verified with recorded commands |
| AUD-019 | symptom confirmed, **root cause wrong**: `domainError` maps `ErrUserNotFound` to 422 | root cause and plan item 12 corrected |
| Route inventory | 3/15 rows wrong in A's sample (moderation auth, public admin routes, AI scope) | parser output corrected and documents regenerated with `evidence/render_docs.py` |
| Parity matrix | 14/15 correct in B's sample; row invalid due to the media admin issue | regenerated |
| Flutter runtime coverage | only 13 of 19 payment routes traced in Flutter | stated (6 static) |
| Users-admin matrix | correct; harness has no assertions (manual comparison) | stated |
| Users-admin recommendation | sound; IP allowlist depends on `TRUSTED_PROXIES` in Production (unverified) | caveat added; plan item 8 extended |
| Plan release 1 | correct but incomplete | added: `logs()`, AUD-021 prerequisite, Flutter skill PATCH and queue/logs references, `stripe.md` examples, whitespace base |
| New issue | Stripe refund idempotency key per order (Low) | registered as AUD-022 |

Outcome: 22/22 findings reviewed; 0 findings withdrawn; 1 count corrected (AUD-015), 1 root cause corrected (AUD-019), 1 severity rationale strengthened (AUD-006), 1 finding added (AUD-022). All corrections applied before closing.

## Documentation checker

- `python3 local/engineering-tools/check-docs.py` (2026-12-08, after all edits): `errors: []`, `warnings: []`, 96 registry tasks. The checker does not scan `audits/`.
- Separate link/anchor check of this folder with the checker's own `links()`/`anchors()` functions: all relative links and anchors resolve (run after the final edit; see [TEST_EVIDENCE](TEST_EVIDENCE.md) E15).
