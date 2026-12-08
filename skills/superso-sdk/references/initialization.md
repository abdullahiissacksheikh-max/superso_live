# Install and initialize

Install the pinned version in the target application with `npm install --save-exact supersosdk@0.6.0`. For the published package and runtime notes, see [compatibility](compatibility.md).

Canonical configuration is two values: `SUPERSO_BASE_URL=https://api.superso.live/v1` (the versioned API base) and `SUPERSO_API_KEY` (the project key). Create **one** client with that base for every module.

```ts
import { Superso } from "supersosdk";

export function createSuperso(baseUrl: string, apiKey: string): Superso {
  return new Superso({ baseUrl, apiKey, timeoutMs: 15_000 });
}
```

Every SDK path is relative to the versioned base: `/auth/login`, `/database/...`, `/payment/...` and `/stripe/...` all resolve under `https://api.superso.live/v1` (for example `https://api.superso.live/v1/payment/gateway`). No separate payment client or origin-only base is needed. Since 0.6.0 an unversioned base (for example a bare origin `https://api.superso.live`) throws `ConfigurationError` at construction; the 0.5.3/0.5.4 warning and payment-only `/v1` compatibility are gone. Only a reverse proxy that adds the version itself may pass `allowUnversionedBaseUrl: true`; that base is then used exactly as given and no `/v1` is added anywhere. Check the real URL in a mock before connecting.

| `SupersoConfigOptions` field | Type | Behavior |
|---|---|---|
| `baseUrl` | `string`, required | Trimmed and normalized (trailing slashes removed). Throws `ConfigurationError` (a `SupersoError`) when missing, not http/https, without a host, with credentials, query or fragment, with empty/`.`/`..` segments, or with a repeated version segment such as `/v1/v1`. A same-origin relative path starting with `/` is accepted for browser proxies. Throws `ConfigurationError` when the last segment is not an API version unless `allowUnversionedBaseUrl` is true. `SupersoConfig.isVersioned` reports whether it ends in a version segment such as `/v1`; `normalizeBaseUrl()` exposes the same rule |
| `allowUnversionedBaseUrl` | `boolean?` | 0.6.0, default `false`. Proxy opt-out only: accepts a base without a version segment and uses it exactly as given |
| `apiKey` | `string?` | Truthy value becomes `x-api-key` |
| `accessToken` | `string?` | Truthy value becomes `Authorization: Bearer ...` |
| `refreshToken` | `string?` | Seeds memory for explicit refresh; does not travel as a shared header |
| `defaultHeaders` | `Record<string, string>?` | Shallow copied on construction and on read; do not set Content-Type globally for multipart |
| `timeoutMs` | `number?` | Defaults to 30,000; shared HTTP timer, not socket or complete response-body lifetime. A caller `signal` is combined with it (`AbortSignal.any` where available) instead of disabling it |

`Superso` builds and shares one config and client across `auth`, `database`, `storage`, `realtime`, `media`, `notification`, `payment`, and `ai`. Use its `setApiKey`, `setAccessToken`, `getAccessToken`, `clearAccessToken`, `setRefreshToken`, `getRefreshToken` and `clearRefreshToken` to manage shared state. Auth flows can capture tokens automatically; see [authentication](authentication.md). Keep instances isolated by user or request on multi-user servers. Release subscriptions, sockets and media tracks through the owning modules.

Evidence: `dist/index.{d.ts,js}`, `dist/src/config/SupersoConfig.{d.ts,js}`, `dist/src/client/HttpClient.js`. [Configuration inventory](../inventories/configuration.json).
