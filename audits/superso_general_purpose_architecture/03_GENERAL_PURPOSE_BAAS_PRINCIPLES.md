# 03 — General-purpose BaaS principles

These principles are the acceptance test for every design choice in this plan.

1. **Core knows mechanisms, applications own meaning.** Superso stores and evaluates; it never names a business role, resource or permission. Role names, collection names and field names are developer-supplied strings.
2. **Three questions, three credentials.** *Which project?* — the project API key. *Which person?* — the user access token. *May this person do this?* — a project policy evaluated by the backend. A *trusted machine* is the optional fourth credential.
3. **A client-embedded key is public.** Anything shipped in a browser, mobile or desktop app can be extracted. Allowed Domains and CORS reduce casual misuse from browsers; they are not authentication and never grant authority.
4. **Secure by default for new projects, compatible for existing ones.** New behavior that denies previously allowed calls ships with a per-project transition (report-only → enforced), except for critical vulnerabilities, which are enforced immediately (owner decision 7).
5. **One canonical contract.** One base URL (`https://api.superso.live/v1`), one client per application, identical behavior in both SDKs. Differences are idiomatic (naming, futures/promises), never behavioral.
6. **Reuse before invent.** Extend the existing database rules and API key fields; do not add a parallel RBAC subsystem, permission catalogue or role dropdowns.
7. **Revocation is immediate or bounded.** Policies are evaluated on every request against current data; disabling a user revokes sessions (verified in AUDIT-01); role removal takes effect on the next request.
8. **Platform and application administration never mix.** An application administrator is an end user of one project; the `/v1` surface cannot reach `/api/v1`, provider secrets, other projects or project settings.
9. **Money and messages need trusted context.** Refunds, reversals, captures and mass messaging are authorized by policy or a trusted server key, never by the public key alone; amounts are validated against server-held data.
10. **Evidence over assumption.** Every rule here is traced to source lines and, where possible, a reproducible test.
