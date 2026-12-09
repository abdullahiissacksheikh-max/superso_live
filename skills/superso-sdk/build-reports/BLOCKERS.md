> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Limits and blockers

- No live SDK service calls, payments, or production checks. Runtime tests must use mocks.
- Distributed maps reference TypeScript inputs but do not embed their contents. Use the shipped JavaScript and declarations for evidence.
- Auth roles, scopes and other server enforcement are recorded as package claims where declared; offline tests establish SDK behavior only.
