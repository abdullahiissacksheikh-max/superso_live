# Functionality preservation contract

The redesign may change styling, presentation markup, composition and responsive behavior inside verified frontend slices. Keep routing, method/path/query/body, credentials, session storage rules, role checks, state transitions, retries, timing, request cadence, subscriptions and existing user actions equivalent. Preserve semantics for loading, empty, error, timeout, disabled, pending, confirmation, conflict, success and restoration.

| Protected behavior | Proof required |
|---|---|
| Login / admin setup / forced password / logout | Fresh and expired sessions, same redirects and server acceptance, correct role landings |
| Projects, API keys and database writes | Existing confirmation and eligibility, exact inputs/outputs, copy/redaction/clearing, no duplicate calls |
| Website Settings and uploads | Existing type/size/processing policy, asset refs and previews, revision conflicts, public separation and prior publication recovery |
| Realtime and Media | Connection lifecycle and target, SSE cleanup, eligibility, pending error and fallback |
| Storage, notification, payment and AI | Same provider, inputs, limits, role boundaries and failure states; approved sandbox or fixtures only |
| Routes and navigation | Same actual paths and params, redirects, back/forward, deep-link refresh and selected module |

Protected paths include backend, deployment, SDKs, private configuration and unrelated application code. Existing tests remain the baseline and their assertions must survive. New presentation tests may be added in the implementation phase with evidence. Business logic conflicts are blockers for the coordinator. No placeholder or fake response may enter production rendering. Stable existing wrapper APIs take precedence over visual convenience.
