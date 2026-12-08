# Initialization and ownership

After [pinning the dependency](installation.md), construct one instance for each identity whose credentials can change independently.

Canonical configuration is two values: `SUPERSO_BASE_URL=https://api.superso.live/v1` (the versioned API base) and `SUPERSO_API_KEY` (the project key). Create **one** client with that base for every module.

```dart
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Superso openSuperso({required String apiBaseUrl, required String projectKey}) {
  return Superso(baseUrl: apiBaseUrl, apiKey: projectKey);
}
```

Use the versioned API base, `https://api.superso.live/v1` (or your deployment's equivalent). Every module path is relative to it: `/auth/login`, `/payment/status` and `/stripe/checkout-sessions` resolve to `https://api.superso.live/v1/...`. No separate payment client is needed. Since 0.6.0 an unversioned base (e.g. `https://api.superso.live`) throws `ConfigurationError`; only a version-adding reverse proxy may pass `allowUnversionedBaseUrl: true`. The base is trimmed and normalized; an invalid value (not http/https, no host, credentials, query, fragment, empty/`.`/`..` segments, or a repeated version segment such as `/v1/v1`) throws `ConfigurationError`, a `ValidationError` subclass, synchronously. Pass a trusted base from application configuration.

The façade has `auth`, `database`, `storage`, `realtime`, `media`, `notification`, `payment` and `ai`. They share the [configuration](configuration.md) and HTTP client. Set or clear credentials on the façade or through the auth token helpers. The SDK holds tokens in memory. Persist them only through application-managed secure storage if appropriate.

Await `Superso.dispose()` at the end of ownership. It awaits auth, storage, realtime and media disposal, then closes its SDK HTTP wrapper. A caller-supplied underlying `http.Client` remains caller-owned. An injected `SupersoHttpClient` supplies the active config even though the façade constructor still requires `baseUrl`. The fixture demonstrates both a [widget lifecycle](../examples/lib/sdk_scope.dart) and a [cross-module workflow](../examples/lib/integration.dart).

Evidence is in `lib/superso_flutter_sdk.dart` and `lib/src/client/superso_http_client.dart`.
