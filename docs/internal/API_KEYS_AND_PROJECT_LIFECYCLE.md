# API keys and project lifecycle: enforcement contract

This covers the server rules for project API keys and for archiving, restoring and deleting projects.

## API key enforcement

Every SDK request goes through the same check: `apikey/policy`, used by `extauth/middleware/apikey.go` and by the realtime WebSocket upgrade. A request is rejected at the first rule that fails, in this order:

| Order | Rule | Rejection |
|---|---|---|
| 1 | The key exists, is active, and its secret matches the stored SHA-256 hash | 401 `INVALID_API_KEY` |
| 2 | It has not expired. Expired means `now >= expires_at` (UTC). | 401 `INVALID_API_KEY` with `details.reason = "expired"` |
| 3 | The project is active: `status = 'active'` and not archived | 403 `PROJECT_INACTIVE` |
| 4 | It has the required permission (hierarchy below) | 403 `INSUFFICIENT_PERMISSIONS` |
| 5 | Allowed IPs: if the list is set, the client IP must equal an entry or fall inside an entry's CIDR | 403 `IP_NOT_ALLOWED` |
| 6 | Allowed domains: if the list is set, the Origin host (or the Referer host when there is no Origin) must match an entry | 403 `ORIGIN_NOT_ALLOWED` |

The realtime WebSocket keeps its own codes for rows 1–2 (`API_KEY_INVALID`). For rows 3, 5 and 6 it returns the same codes as the table.

### Permissions

This is the existing documented contract (`docs/auth.md`, "hierarchical permission model"), kept for compatibility:
- `write` also allows read routes.
- `delete` also allows write and read routes.

So "Write only" can still read, and any key holding Delete can do everything. A key must have at least one permission. Changes take effect on the next request, because keys are never cached.

### Allowed domains

- **Accepted entries:** `example.com`, `app.example.com`, `*.example.com` and `localhost`. A leading `http://` or `https://` and a trailing `/` are stripped.
- **Rejected entries:** ports, paths, `*`, wildcards in the middle, and hosts without a dot.
- **Normalising:** entries are lower-cased and duplicates are removed.
- **Matching:**
  - Scheme and port are ignored.
  - `*.example.com` matches any subdomain at any depth, but not `example.com` itself.
  - Origin `null` never matches.
- **No browser headers:** a request with neither Origin nor Referer is **rejected** when the list is set. A domain-restricted key is a browser key; server or mobile apps should use an unrestricted key, or one restricted by IP.
- **Limits:** Origin is not authentication; anyone outside a browser can forge it, so the secret still protects the key. The list holds at most 50 entries.

### Allowed IPs

- **Accepted entries:** single IPv4 or IPv6 addresses, and IPv4 or IPv6 CIDR ranges. CIDRs are stored masked (`192.168.1.7/24` is stored as `192.168.1.0/24`), and IPv4-mapped IPv6 addresses are stored as IPv4. The list holds at most 50 entries.
- **Client IP:** this is Fiber's `c.IP()`, which is the TCP peer address. A forwarding header is used only when the peer is a configured trusted proxy:

| Environment variable | Meaning |
|---|---|
| `TRUSTED_PROXIES` | Comma-separated IPs or CIDRs of your load balancers or proxies. Default: empty, so no header is trusted. |
| `TRUSTED_PROXY_HEADER` | Default `X-Real-IP`. It must be a single-value header that the proxy overwrites. `X-Forwarded-For` and `Forwarded` are refused at startup. |

### Expiry

- **Options:** `never`, `30d`, `90d` (counted from the moment of the request, in UTC), or `custom` (an RFC 3339 time in the future).
- **Editing a key:**
  - `expires_in` may be `keep`. An omitted value also means keep, so editing other fields never changes or revives the expiry.
  - An expired key works again only after an explicit new expiry is set.
  - Rotating a key keeps its expiry.

### Secret lifecycle

- Authentication still uses only the SHA-256 hash. Newly created or explicitly rotated keys also persist an AES-256-GCM encrypted secret in nullable `api_keys.encrypted_secret`; plaintext is never stored in the database.
- Configure `API_KEY_ENCRYPTION_KEY` as standard base64 encoding of exactly 32 cryptographically random bytes. Provision it through the deployment secret manager or injected environment, separately from the database and JWT signing secret. Use the same stable value across API instances and restarts. Back it up securely: losing or replacing it makes existing encrypted keys uncopyable. This change does not implement encryption-key replacement/re-encryption. Never commit an actual key or print it in application logs.
- The server starts without this variable for existing hash authentication/list compatibility, but create, rotate and encrypted-secret copy fail closed with HTTP 503. An explicitly invalid value fails startup with a generic configuration error. No plaintext-only fallback exists.
- Explicit owner action `POST /api/v1/projects/:projectId/api-keys/:id/copy` requires the existing developer JWT and project ownership, returning `{ "plain_key": "..." }` inside the normal response `data` envelope. It reads/decrypts only that project's selected key; ordinary list, detail and authentication queries never select ciphertext or return plaintext. Responses prohibit caching, including copy failures.
- The encrypted envelope contains version 1, a fresh random 96-bit nonce and ciphertext/authentication tag. Associated data binds version, project ID, key ID and hash, and the decrypted result must match the existing hash. Wrong configuration, tampering or unavailable secret storage returns a generic HTTP 503 without secret material.
- Existing hash-only rows remain unchanged and authenticate as before. Copy returns HTTP 409 explaining that a one-time explicit rotation is needed to enable repeatable copying; it never rotates automatically.
- Rotation replaces hash, prefix and encrypted secret atomically in one statement, so subsequent copies return the replacement secret and the old secret fails on the next request. Realtime WebSockets that are already open are not re-checked; see the limitations below.
- Create, rotate and explicit copy responses contain plaintext only for the immediate operation. Do not capture these bodies in proxy/access-log body capture, APM, analytics or client persistence; keep these secret responses out of caches. The application adds no secret logging or browser storage.

## Project lifecycle

| Action | Endpoint | What it does |
|---|---|---|
| Archive | `POST /api/v1/projects/:id/archive` (idempotent) | Sets `status = archived` and `is_archived = true`. All API keys fail with `PROJECT_INACTIVE`, realtime connections are closed and live media sessions are ended. No data is deleted. |
| Restore | `POST /api/v1/projects/:id/restore` (idempotent) | Sets `status = active` and `is_archived = false`. Disabled or expired keys stay invalid. |
| Toggle | `PUT /api/v1/projects/:id/archive` | Legacy toggle; runs the same archive steps. |
| Status edit | `PUT /api/v1/projects/:id` with `status` | Keeps `is_archived` in sync with `status`. Setting `archived` runs the archive steps. |
| Delete | `DELETE /api/v1/projects/:id[?force_external=true]` | See below. |

### Delete

Deletion runs these steps in order. Every step is idempotent, and only one deletion per project can run at a time (`409 PROJECT_DELETE_IN_PROGRESS`).

1. **Archive the project**, so no key can use it during cleanup.
2. **Close realtime connections.**
3. **End live media sessions.** This closes the SFU rooms.
4. **Remove stored objects from the project's storage provider.**
   - This runs while the provider credentials still exist.
   - Each object uses the provider it was stored with; there is no fallback to the default provider.
   - Cloudinary deletion is verified: the resource type comes from the MIME type, and only `ok` or `not found` count as removed.
   - A file's row is removed only after its object is gone, so a retry continues from where the last run stopped.
5. **Delete the database records in one transaction:**
   - `permission_audit_log`, which is the only project table without a foreign key;
   - then `projects`. Every other project table follows by `ON DELETE CASCADE`, either directly or through `live_sessions(id, project_id)`.

**If a step fails:** the response is `409 PROJECT_DELETE_INCOMPLETE` with `details.steps`. Nothing is deleted from the database, and the project stays archived. Retry the request, or fix the failing step. When only step 4 failed, `force_external=true` continues and leaves those objects in the provider account; the response marks that step `skipped_by_request`.

**What is never touched:** admins and other projects. Data in the owner's own Stripe, WaafiPay and Cloudinary accounts is also kept, apart from the stored objects listed in `storage_files`.

**Test coverage:** `apikey/tests` checks the live catalog. Every table with `project_id` must be removed with its project; a new table that isn't fails the test.

## Known limitations

- **Open WebSockets:** realtime and media WebSocket connections that are already open are not re-checked when a key is disabled, rotated or expires. They are closed on archive and on delete.
- **Multiple API instances:** the in-memory cleanup (closing realtime connections, closing SFU rooms) affects only the instance that handled the request.
- **Deletion runs inside the HTTP request.** A very large purge can outlast the 120 s client timeout. The server finishes or fails safely, and the retry is idempotent.
- **Existing stored allowlists are not migrated.** Entries saved before normalisation, such as `https://x.com`, start to be enforced as written. Re-save the key to normalise them.
- **Route permission levels are unchanged.** A few routes in other modules require a lower level than their verb suggests (for example, some notification DELETEs require `write`). They are reported but not changed, because that is outside this task.
