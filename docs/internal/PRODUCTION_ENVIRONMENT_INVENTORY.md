# Production environment inventory

| Variable | Owner and source |
|---|---|
| `DATABASE_URL` | Operator-managed VPS API environment. Local PostgreSQL TCP, existing target role and database. Password placeholder until private entry. |
| `JWT_SECRET`, `API_KEY_ENCRYPTION_KEY` | Operator-managed VPS API environment. Preserve existing production signing and encryption material. |
| `APP_ENV`, `APP_NAME`, `PORT` | Backend runtime configuration, with existing defaults for omitted optional fields. |
| `TRUSTED_PROXIES`, `TRUSTED_PROXY_HEADER` | Backend environment, scoped to loopback Nginx. Proxy overwrites the header. |
| `MEDIA_PUBLIC_IPS`, `MEDIA_UDP_PORT_MIN`, `MEDIA_UDP_PORT_MAX`, `MEDIA_ICE_INCLUDE_LOOPBACK` | Backend environment. Select and verify the public IP and approved UDP range before live Media testing. |
| `SUPER_ADMIN_SETUP_SHA256` | Optional operator-managed digest for first-owner setup. Follow the existing one-time setup runbook if required. |
| `APP_REGION`, `GO_ENV` | Existing Notifications runtime environment and fallback. |
| `VITE_API_URL` | Public production build setting in `frontend/.env.production`. |
| `VITE_CLOUDINARY_CLOUD_NAME`, `VITE_CLOUDINARY_UPLOAD_PRESET` | Public browser configuration for logo uploads. Verify the intended account/preset before live acceptance. |

Existing provider configuration must survive the database restore. Verify provider behavior with authorized fixtures and sandbox accounts.
