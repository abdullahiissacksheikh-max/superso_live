# Super Admin Website Settings and Developer Login

The existing Super Admin sidebar now links to `/admin/website-settings`. The workspace controls brand and images, welcome and footer content, public contact information, typography, appearance, motion, and login layout. The preview uses the same presentation component as the public login page. Unsaved edits and saved drafts are separate from the live configuration. Publish atomically updates the draft and live version. Discard resets to the live version. Restore swaps the live version with the previous publication.

## Architecture and changes

- Existing React UI, Go Fiber API, PostgreSQL and Cloudinary provider were reused. The sign-in form retains its existing request, validation, session and redirect logic. The public appearance request does not use the dashboard authentication interceptor or send credentials.
- `frontend/src/pages/admin/WebsiteSettingsPage.tsx` and `website-settings.css` implement the workspace. `AdminArea.tsx` and `AppRoutes.tsx` add the sidebar link and route under the existing Super Admin guard.
- `frontend/src/services/websiteSettings.ts`, `components/website/LoginPresentation.tsx` and `login-presentation.css` are new. `pages/auth/Login.tsx` and `layouts/AuthLayout.tsx` integrate presentation only on `/login`. The three layouts share the same form and respect reduced-motion preferences.
- `backend/internal/modules/admin/migrations/004_website_login_settings.sql` adds a singleton row with draft, live and previous snapshots plus a revision, and a table mapping image IDs to Cloudinary delivery URLs. The existing migration runner registers it. A transaction locks the row and rejects stale revisions.
- `backend/internal/modules/admin/websettings/{settings,repository}.go` handles validation, snapshot operations and public filtering. `backend/internal/modules/admin/routes/website_settings_routes.go` and `website_assets.go` implement routes registered from `backend/cmd/api/main.go`. Tests are in the Admin routes package and `acceptance/website-settings/`.
- The WebP decoder is `golang.org/x/image/webp`. The Go module pin also updates its transitive x/text and x/sync versions.

## Routes and storage

| Method | Path | Access |
|---|---|---|
| GET | `/api/v1/website-settings/login` | Anonymous, published snapshot only, no-store |
| GET, PUT | `/api/v1/admin/website-settings` | Authenticated active Super Admin |
| POST | `/api/v1/admin/website-settings/{publish,discard,restore,assets}` | Authenticated active Super Admin |

The asset endpoint accepts PNG, JPEG and WebP up to 2 MiB, 4096 pixels on either axis, and 4 million pixels total. The browser checks the file signature even when the OS supplies a blank or generic MIME type. Go decodes and re-encodes the raster before upload, stripping metadata and appended content. JPEG remains JPEG and WebP is normalized to PNG to retain transparency. The sanitized upload has its own 8 MiB ceiling because conversion can expand a compressed image. SVG, HTML, damaged input and unexpected CDN URLs are rejected. Draft mutations accept uploaded asset IDs rather than arbitrary URLs. Owner text and the owner avatar reference are excluded from the public configuration when visibility is off.

The API Nginx template allows 4 MiB for the multipart request, including overhead, and supplies allowlisted CORS headers on its own error responses. Apply the reviewed limit and error handling to the active API vhost, validate the configuration and reload it during the approved rollout. Website Settings uses a 30-second provider deadline and a 45-second browser upload timeout. The separate browser-side profile and project uploader uses `VITE_CLOUDINARY_*`.

Configure `WEBSITE_CLOUDINARY_CLOUD_NAME` and either `WEBSITE_CLOUDINARY_UPLOAD_PRESET` or the private `WEBSITE_CLOUDINARY_API_KEY` and `WEBSITE_CLOUDINARY_API_SECRET` pair in the existing backend environment. Text editing and publishing remain usable without Cloudinary configuration. The existing unsigned preset mode serves images at public CDN URLs once uploaded. Draft configuration never discloses those URLs through the public API, but a party that already knows an image URL can retrieve it. The editor explicitly calls out that behavior. Use only images intended for public branding. Removal detaches the asset from the settings. CDN objects are retained for previous publications and are not deleted automatically.

## Verification

| Status | Evidence |
|---|---|
| PASS | `cd backend && go test -count=1 -p 1 ./...` reported 20 packages OK and `go vet ./...` exited 0. Image tests verified normalized raster output, invalid-content rejection and CDN URL restrictions. |
| PASS | `go test -race ./internal/modules/admin/routes -run TestWebsiteSettingsLifecyclePostgres -count=1 -v` against disposable PostgreSQL checked role restrictions, read-only public access, validation, private fields, draft isolation, publish, discard, restore and concurrent revisions. |
| PASS | `npm --prefix frontend run build` completed TypeScript and Vite. Vite reported the existing large-chunk warning. |
| PASS | `acceptance/website-settings/run.sh` exercised real Go, disposable PostgreSQL and Chrome. The Cloudinary opt-in run used the configured preset privately, uploaded and replaced a PNG, fetched the published CDN image with HTTP 200, observed a rendered image with nonzero width, and removed the reference through the editor. No provider credential or asset URL was printed. |
| PASS | The browser flow checked anonymous/developer denials, disguised SVG rejection, live preview, draft/publication isolation, mobile reload, applied font and theme, reduced motion, contact opt-in, previous-publication restore, fallback on failed settings fetch and successful developer login. |
| PASS | Independent QA reran the real Go/PostgreSQL/Chrome flow without external writes and verified the alternate-logo correction and explicit public CDN notice. The manager separately ran the real provider checks. |
| NOT TESTED | Hosted deployment and production-provider environment. No production system was changed. |

The final browser rerun exited 0 and additionally published centered and branded layouts, checking the sign-in button and lack of horizontal overflow at phone, tablet and desktop widths. The split layout was checked on phone and desktop. The existing `acceptance/admin-access/run.sh` exited 0 with **25 groups PASS**, plus its backend restart check. It covered registration closure, role guards, logout, cookie and session controls, developer status, password changes, and global access policy. No SDK or production deployment was changed.
