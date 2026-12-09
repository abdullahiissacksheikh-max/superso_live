> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Independent QA

Scope was the staged skill and published `supersosdk@0.5.1` artifact. This review used Node 24.7.0, TypeScript 5.9.3 and mock transports.

| Check | Result | Evidence |
| --- | --- | --- |
| Root declaration names and runtime exports | PASS | Independently compared the TypeScript checker namespace and the actual ESM namespace with the inventory. All 771 declared names and all 279 runtime names match. |
| Public and private boundary | PASS | Independently traversed the class declarations, excluding private and protected members, and checked public declarations against runtime prototypes. All 718 direct public constructor, method and accessor entries match the inventory. `HttpClient` stays in the separate subpath inventory. |
| Configuration | PASS | All six `SupersoConfigOptions` fields match the declarations. Read the shared transport and checked base joining and authorization behavior in a mixed module mock. |
| Endpoint coverage | PASS | A separate scan for shared HTTP verb calls found the same 202 file and line locations. Every location has a catalog row. The catalog has 249 concrete dispatch entries covering 244 normalized verb and path pairs, plus one caller-supplied helper path. The catalog distinguishes transport calls from façade aliases and URL-only OAuth helpers. |
| Socket contracts | PASS | Confirmed that the media event name sets match the declaration and runtime exports. Ran the general realtime, media signaling and storage mocks for dispatch, connection and cleanup behavior. This tests representative wire behavior and the complete 77-name media room dispatch map. |
| Imports and examples | PASS | Compiled all TypeScript examples and typed fixtures with strict NodeNext, ES2022 and DOM libraries, including SDK declaration checking. All 18 packaged mock tests passed. |
| Documentation links and skill structure | PASS | Link checker and skill validator passed. Entry guidance routes by SDK version and module. Catalogs and examples resolve through relative links. |
| Secret and workspace path scan | PASS | No private-key blocks, JWT-shaped values, live Stripe secret-key patterns or hardcoded staging/workspace paths matched the scan. Fixtures used invented values. |
| Installed skill discovery | NOT RUN by QA | The manager owns installation and checks discovery in a fresh app server process. |
| Automatic model selection in a new chat | NOT RUN | The prompt-routing review below checks the entry point and references. It does not execute a model-backed chat. |
| Browser media capture and deployed integrations | NOT RUN | Browser capture, Stripe payment, notifications delivery, live sockets and remote model execution require live systems. Mocks verify the SDK boundary locally. |

## Prompt routing and smoke checks

- **Sign in and query a task collection.** The authentication, database and initialization references lead to root `Superso` and the actual query builder. The integration mock verified that login capture supplies the database request's Bearer header and that logout sends the stored refresh token.
- **Add Stripe Checkout alongside authentication.** The initialization and payment references identify separate base URL shapes. A separate mock called `auth.login` on a versioned client and the published checkout recipe on an unversioned client. It verified exactly one `/v1` in each URL, payment body mapping to `line_items`, response URL normalization and isolation of the auth client's Bearer token.
- **Wait for admission, then publish camera and screen.** The media guide routes to waiting room status and signaling, then peer and track ownership. A separate mock verified encoded room and entry IDs and forwarding of the token from join to status. The signaling mock verifies wire dispatch and token capture. The browser example registers the `ready` callback before opening signaling and labels tracks before sending the offer. Browser WebRTC remains unexecuted.
- **Stream Superso AI tokens to a UI.** The AI reference accurately identifies the `stream` flag and the buffered shared response parser. The example compiles against the promised response type. The mock exercises the flagged request and confirms the same buffered parsing behavior.
- **Watch a document through reconnect.** The realtime guide distinguishes transport open, the protocol `connected` frame and subscription acknowledgment. The example registers a new subscription after subsequent successful handshakes, and uses an explicit removable callback.
- **Different SDK version or unrelated database.** The description limits matching to Superso work. The entry point checks the installed version before applying version-specific contracts and points to the exact-version update process.

No unresolved documentation or contract discrepancy was found in this independent pass. See the [final audit](../build-reports/FINAL_AUDIT.md) for acceptance and installed discovery results.
