# ADR-0003: Safe OAuth completion handoff
- Status: approved
- Date: 2026-12-04
- Approval (owner, date): project owner, 2026-12-04 ("Yes, approve ADR-0003")
## Context
The uncommitted handler lets the party that starts a flow collect the session with `flow_token`. If an attacker sends the `authorization_url` to a victim who consents, the attacker receives the victim's session. It also creates accounts without a registration policy check and has no PKCE or nonce. It is kept unwired (503), and migration 020 stays unregistered.
## Options
1. Redirect completion: each project allowlists app redirect URLs; the callback redirects the consenting browser or app to one with a single-use code, exchanged with a PKCE verifier. The attacker never receives the code.
2. Confirmation code shown in the consenting browser and typed into the app. No new settings; weaker against social engineering.
3. Keep OAuth unavailable.
## Decision (recommended)
Option 1. It adds a per-project redirect allowlist, `start` and `complete` endpoints, SDK methods and a server callback base URL.
## Consequences
Additive public contract, so it needs owner approval. The old URL builders stay non-functional and should be deprecated.
