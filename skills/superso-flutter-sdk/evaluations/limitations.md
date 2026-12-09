> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Verification boundaries

- Runtime tests use injected HTTP and local WebSocket fixtures. Deployment-specific authorization, CDN hosting, push delivery, charges, refunds, live model providers and live SDK services are outside their scope.
- The Flutter widget test verifies ownership and disposal. Browser and native device permission dialogs, WebRTC capture and native peer media exchange require a separate platform run.
- The locally verified platform is macOS arm64 with Flutter 3.38.5. The package manifest gives a minimum SDK version rather than a tested platform matrix.
- Exact signature and wire catalogs are reconciled against source. Representative mock requests and publisher tests are separately counted.
