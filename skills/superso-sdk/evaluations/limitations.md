> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Verification boundaries

- Mock HTTP verifies client-side requests, client validation, token handling and selected parsing/errors. Declarations describe the other response fields; mocks do not validate deployment-specific authorization or response contracts.
- Mock WebSockets verify SDK routing and state behavior. Browser permissions, device capture, actual SDP/ICE negotiation, SFU behavior and live event delivery were not run.
- The npm tarball contains compiled JS and declarations plus maps without original source contents. References cite these distributed files.
- Model/provider lists in the AI module are the SDK's static catalog. Their presence is not a model availability check.
- No live payment, notification send, SDK service requests, or credentials were used for this audit.
