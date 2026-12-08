# Private notes integration boundary

Authenticate using published email/password login, phone OTP login or PKCE OAuth completion. There is no email-OTP session login in this version. Use separate SDK instances for user A and user B, with app-safe project credentials. User-admin keys belong on a trusted backend only.

A client may call `await sdk.auth.me()` and query `sdk.database.collection('notes').where('owner_id', WhereOperator.equal, user.data.id).limit(20).get()` for its UI. These existing methods are documented in [database](database.md) and [auth](authentication.md). The `owner_id` field is an example application schema, not a built-in SDK permission mechanism. The server must derive/validate ownership from the session and apply it to all reads, writes and subscriptions. This skill supplies no implemented server policy, and no SDK method should be invented to imply one.

In an authorized nonproduction environment with server ownership rules already configured, verify:

1. User A creates a note; A can read/update/delete it under the intended policy. B cannot create a note claiming A as owner or rewrite another note's owner.
2. B cannot read A's note by direct ID, list/query without filters, forge A's owner filter, batch access, update, patch, delete or restore. Confirm both rejection and absence of sensitive response data. Successful empty lists may be the policy for queries; direct access must follow the documented server denial behavior.
3. Subscribe B to the collection and any guessed A document/channel identifiers. Have A mutate a note; assert B receives no private document, presence or mutation payload. Public broadcast/presence channels must not carry private note content. Reconnect and reauthenticate B and repeat.
4. Sign out and repeat unauthenticated direct/query/socket checks. Test actual server responses and socket payloads, not just hidden UI controls.

These are negative acceptance recipes, not executed test results. Local mocks exercise transport behavior only and cannot prove ownership rules or realtime isolation. Run them only within the user's authorized stage and accounts; do not substitute production or live providers.
