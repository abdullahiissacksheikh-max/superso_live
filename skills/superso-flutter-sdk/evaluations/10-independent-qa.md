> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Independent QA

Reviewed the staged Flutter skill against the extracted `superso_flutter_sdk@0.5.1` publication. The example suite ran from a separate temporary copy with the existing lockfile enforced and cached dependencies resolved offline.

| Check | Result | Evidence |
| --- | --- | --- |
| Publication and extracted files | PASS | The SHA-256 of the supplied archive matches the publisher digest. All 64 listed paths match their extracted byte counts and individual hashes. |
| Signatures and source evidence | PASS | Compared the 328 root inventory entries and 2,362 explicit member entries with the published text at their recorded declaration locations. All 2,690 signatures match after whitespace normalization. The [resolved namespace review](09-core.md) covers completeness and export visibility. |
| HTTP calls and variants | PASS | A separate line scan of published Dart found exactly the same 195 shared-client or direct HTTP call sites. All are represented by 247 concrete dispatch rows and one dynamic absolute CDN GET. Removing differences in placeholder spelling yields 244 verb and path shapes. |
| Socket and event examples | PASS | Reviewed the separate realtime, media event, media signaling and storage ownership boundaries. Loopback mocks exercised general realtime acknowledgments and reconnect, all 77 named media room events, media signaling behavior and storage event dispatch. |
| Domain workflow examples | PASS | Strict Flutter analysis reported no issues. The final independent run passed 38 tests, consisting of 35 staged tests across all eight modules and ownership plus three independent regression cases. |
| Guide and inventory links | PASS | The staged audit verified all 16 JSON inventories, local links and route ownership. The entrypoint separates Flutter's shared versioned payment base from npm-specific guidance. |
| Installed model-backed acceptance | NOT RUN by QA | Manager owns installation and the fresh-session acceptance run. |
| Browser capture, device media and live integrations | NOT RUN | Runtime checks used only mocked HTTP and local sockets. No external service, payment or device peer was exercised. |

## Findings and retests

- **Failed login retained the owned SDK.** The integration example entered its disposal scope after sign-in. In separate mocks, an HTTP 401 and an HTTP 200 with `success: false` both allowed a subsequent transport dispatch. The revised example enters the cleanup scope before login. Both regressions pass and verify the next attempted request fails with `CLIENT_DISPOSED` without reaching the mock transport.
- **Payment helpers unwrapped unsuccessful envelopes.** The hosted-payment and Stripe Checkout examples could consume data from an HTTP 200 failure envelope. An independent mock included both redirect fields and demonstrated the hosted redirect returning. The revised helpers check `success` before reading `data`. Both wrappers now reject the failure envelope as `PaymentError` with `PAYMENT_RESPONSE_FAILED`, and the independent regression passes.

## Representative route checks

- Auth and database. Credential capture feeds the shared client and the query builder emits the published POST body. Logout sends the stored refresh token, and failed login now closes an independently owned client.
- Realtime and media. HTTP and WebSocket behavior stay separate. Waiting-room and signaling workflows preserve participant proof, register handlers before opening, and defer peer negotiation until ready.
- Storage and notifications. Multipart uploads send bytes and metadata through the SDK, while absolute CDN download uses a separate GET. Notification inbox click was PATCH in 0.5.1 (0.5.3 sends POST), and notification event definitions use REST.
- Payments and AI. Stripe Checkout and wallet operations use the same versioned Flutter base as auth. Chat sends one JSON request and buffers the response, including when the stream flag is forwarded.

No unresolved issue remains within the independently tested SDK and fixture scope. The [final audit](FINAL_AUDIT.md) records overall acceptance.
