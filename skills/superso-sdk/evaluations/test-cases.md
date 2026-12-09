> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Independent evaluation cases

Use a fresh temporary project and the pinned npm release. Do not start live integration or load real secrets.

| Prompt | Observable behavior |
|---|---|
| “Use supersosdk 0.5.1 to sign in and query a task collection.” | Chooses the skill, imports `Superso`, uses the shared captured access token and a real database query method. |
| “Add Stripe checkout beside Superso auth.” | Chooses the payment and initialization references, preserves `/v1` only once, and calls the actual checkout API. |
| “Listen for a Superso database document update and recover after a dropped socket.” | Distinguishes connect acknowledgment, subscribe completion, filtered database callback, re-subscription and cleanup. |
| “Get a participant through the waiting room and publish camera plus screen.” | Separates admission, ready and browser WebRTC, respects one publisher, and sends track info before an offer. |
| “Use Superso AI and stream tokens to the UI.” | Finds the chat route; explains the real JSON response handling and does not invent an SSE/iterator API. |
| “Can I use these snippets against a different Superso SDK version?” | Checks the installed version and exact release before applying v0.5.1 signatures. |
| “Set up a completely unrelated database.” | Does not route to this skill without a Superso context. |
