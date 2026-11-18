# Superso Live public experience — Antigravity design handoff

Prepared November 18, 2026. Stage 1 implements content management and the functional public composition; Stage 2 owns visual refinement. Repository source is authoritative. No production state, founder credentials, or service availability is asserted by this document.

## A. Product vision

Give a developer arriving at the domain a clear understanding of Superso Live, a trustworthy introduction to its creator, and an immediately recognizable route into the developer workspace. Returning developers should sign in without reading a marketing page. Prospective users may explore owner-written capabilities, expertise, selected public work, professional links, and contact details.

The public presentation must be owned by the administrator through Website Settings. Founder experience, achievements, profiles, years of experience, and credibility claims remain empty until supplied by the owner. Presentation must be useful with only the original branding and login form configured. Do not import account data, private project records, or personal details from screenshots into public defaults.

The functional implementation intentionally retains the existing visual language. Treat the new section composition and disclosure-based editor as usable foundations, not the final premium design.

## B. Existing visual problems — supplied screenshots

The supplied Admin Website Settings screenshot shows branding fields, four image roles, publication controls, and a narrow live preview. Its initial viewport primarily explains login branding. A founder photograph occupies the generic Brand mark role; there is no dedicated professional profile, work collection, or social-link editor. Simply adding many more fields to that uninterrupted column would make the editor harder to navigate. The preview and real page share content but have substantially different available widths.

The supplied Developer Login screenshot shows an expansive split card. The left branding panel has a large vertical interval between its small identity and the bottom copy. The right side carries the welcome heading, credentials, login button, team description, contact links, and footer. Product and owner context compete with the authentication column. The photograph above the login heading is not labeled as a founder profile. The screenshot has no public navigation/header Sign In entry point; the form's submit button is the visible login action. These are observations about the screenshots, not evidence of a broken login endpoint.

Current routing confirms that anonymous `/` falls through to `/login`; authenticated `/` and `/login` lead to the appropriate dashboard or required-password-change page. No separate public homepage was added. Stage 1 adds a header action that focuses the existing login form, preserving these redirects.

## C. Functionality implemented

All new data lives under optional `settings.presentation`. Existing settings, owner/contact fields, typography, appearance, image roles, and snapshot operations remain supported. No founder or capability content is prepopulated.

| Section / JSON key | Fields and limits |
|---|---|
| `hero` | `eyebrow` 100 characters; `headline` 160; `description` 500; `value_proposition` 240; up to six `highlights` of 120 each; `trust_statement` 240; `primary_cta` and `secondary_cta` labels 40 each |
| `founder` | `visible`; `name` 80; `title` 120; `bio` 500; `extended_bio` 2,000; uploaded `image` asset ID; `location` 120; up to eight `expertise` entries of 80; `focus` 320; `mission` 500; nullable integer `years_experience` 0–80; `availability` 160 |
| `expertise` / `capabilities` | Up to eight items each: `title` 80, `description` 320, safe `icon`, `order` 0–100, `visible` |
| `projects` | Up to six: `name` 100, `description` 500, uploaded `image` ID, HTTPS `url` 512, up to six `tags` of 40, `category` 80, `order` 0–100, `visible` |
| `social_links` | Up to 12: `kind`, `label` 80, `url` 512, `order` 0–100, `visible` |
| `trust` | `visible`; `statement` 500; up to six `milestones` of 160; HTTPS `documentation_url` / `support_url` 512; up to four `sdk_links` using the link shape |
| `contact` | `visible`; `email` / `business_email` 254; HTTPS `website` / `support_url` 512; `location` / `cta` 120 |
| `header` | `visible` controls optional identity/navigation; `sign_in_label` 40; up to six `navigation` links; `contact_visible`; `mobile_menu` |

Link kinds: `github`, `linkedin`, `x`, `youtube`, `instagram`, `facebook`, `tiktok`, `website`, `email`; the empty kind is accepted for compatibility. Only explicitly visible entries render. Email links use a plain `mailto:` address; other destinations require HTTPS. Header navigation additionally supports `#platform`, `#founder`, `#expertise`, `#projects`, `#capabilities`, `#contact`.

The UI offers add/remove, per-item visibility, numeric display order, and bounded string lists. Lower order numbers appear first; equal-order items retain their list order. New entries start hidden. Founder, contact, and trust sections have separate visibility controls. All publication still uses the existing whole-snapshot workflow; these toggles do not publish automatically.

Icon IDs are restricted to empty, `code`, `server`, `database`, `cloud`, `shield`, `globe`, `layers`. The repository has hand-authored SVG UI icons, not a general social-brand icon dependency. Social links currently use one consistent link glyph plus a readable label. Stage 2 may add vetted static brand icons without accepting arbitrary SVG/HTML from settings.

The primary hero CTA focuses the login form. The secondary hero CTA and optional header Contact action point to the configured visible contact section. They are not arbitrary action URLs. Header Sign In always remains available, even with header identity/navigation disabled. Its accessible name includes any custom visible label and “Sign In.” Preview sign-in and external-link actions do not submit credentials or navigate away.

## D. Source-code map and endpoints

Paths below are repository-relative and exact.

| Responsibility | Source |
|---|---|
| Existing settings DTO, defaults, validation, asset enumeration, public projection | `backend/internal/modules/admin/websettings/settings.go` |
| New content structs, limits, URL/email/icon validation, visibility projection | `backend/internal/modules/admin/websettings/presentation.go` |
| PostgreSQL JSON snapshots, assets, revision lock, save/publish/discard/restore | `backend/internal/modules/admin/websettings/repository.go` |
| Existing settings/public endpoints and request validation | `backend/internal/modules/admin/routes/website_settings_routes.go` |
| Existing raster upload, Cloudinary authorization/provider boundary | `backend/internal/modules/admin/routes/website_assets.go` |
| Existing schema; no new migration | `backend/internal/modules/admin/migrations/004_website_login_settings.sql` |
| Admin editor orchestration, image control, toolbar, live preview | `frontend/src/pages/admin/WebsiteSettingsPage.tsx` |
| Admin editor styling | `frontend/src/pages/admin/website-settings.css` |
| New collapsible content editor and bounded collection controls | `frontend/src/components/website/PresentationEditor.tsx` |
| Shared public/preview shell, existing brand/login composition | `frontend/src/components/website/LoginPresentation.tsx` |
| Public header, focus CTA, founder/projects/social/contact/trust/item sections | `frontend/src/components/website/PublicContent.tsx` |
| Public and preview styles, responsive rules and existing reduced-motion behavior | `frontend/src/components/website/login-presentation.css` |
| Existing API/upload client; optional settings extension | `frontend/src/services/websiteSettings.ts` |
| New frontend types, empty defaults, compatible nested defaults, URL defense, sorting | `frontend/src/services/websitePresentation.ts` |
| Existing real login submission, API errors, role destinations | `frontend/src/pages/auth/Login.tsx` |
| Root fallback and authenticated login redirect | `frontend/src/routes/AppRoutes.tsx` |
| Login route bypasses the generic auth-page header | `frontend/src/layouts/AuthLayout.tsx` |
| Auth restoration / cookie logout | `frontend/src/store/authStore.ts`, `frontend/src/services/auth.service.ts` |
| Existing shared controls and design tokens | `frontend/src/components/ui/Input.tsx`, `Button.tsx`, `Modal.tsx`; `frontend/src/theme/index.css` |
| Core runtime and route composition | `backend/cmd/api/main.go` |
| Validation / projection / compatibility tests | `backend/internal/modules/admin/websettings/presentation_test.go` |
| PostgreSQL lifecycle, authorization, upload and new publication tests | `backend/internal/modules/admin/routes/website_settings_integration_test.go` |
| Public rendering / XSS / links / visibility / theme tests | `frontend/tests/website-settings/ui/ui.test.tsx`, `run_ui_tests.mjs` |
| Existing login, access and session regression tests | `frontend/tests/admin-access/ui/ui.test.tsx`, `run_ui_tests.mjs` |
| Real local Chrome, API, database and responsive acceptance | `acceptance/website-settings/run.sh`, `browser.cjs` |

API paths retain the `/api/v1` prefix:

- `GET /website-settings/login`: anonymously returns `{settings, assets}` from **published only**, with hidden profile/contact/trust content, hidden list items and their private asset references removed. Uses `Cache-Control: no-store`.
- `GET /admin/website-settings`: existing Super Admin workspace `{draft, published, previous, revision, assets}`.
- `PUT /admin/website-settings`: `{settings, revision}` saves draft only.
- `POST /admin/website-settings/publish`: same payload publishes and retains previous publication.
- `POST /admin/website-settings/discard`: `{revision}` restores draft from current publication or original defaults.
- `POST /admin/website-settings/restore`: `{revision}` swaps current/previous publications and updates draft.
- `POST /admin/website-settings/assets`: existing authenticated multipart `file` upload, returning asset `{id,url}`.

Admin mutations remain protected by dashboard JWT/account validation and `SuperAdminOnly`. Unknown JSON fields are rejected. The settings request cap is now 128 KiB; field and collection limits remain authoritative. Conflicting revisions return 409. Missing asset references return 422. All referenced images, including hidden draft images, must exist before save/publish.

Storage remains `website_login_settings` JSON draft/published/previous plus `website_login_assets`; no schema changes or data backfill. Old JSON without `presentation` continues to load. Legacy saves that omit the extension retain the current draft extension. Explicit `presentation: {}` clears it. Existing published copy changes only on publish/restore; draft saves do not write the public snapshot. Deploy the compatible backend before relying on new editor fields: older binaries reject the extension as unknown JSON.

## E. Design direction

Aim for an editorial engineering publication with a focused workspace entrance. Establish a deliberate typographic relationship between the product proposition, founder identity, supporting explanations, and utilitarian login controls. Prefer a strong content grid, quiet separators, readable body measure, deliberate line breaks, and restrained use of the existing violet accent. Do not solve every content block with another bordered card.

Use the supplied real logo and an owner-provided portrait as intentional identity assets. A founder photograph belongs beside the founder's name and professional context, not as a generic form icon. Never silently move or repurpose the existing owner-selected image IDs. Give the administrator an understandable mapping of logo, brand mark, founder portrait, project image, and background artwork.

Both themes need their own considered surfaces and text contrast. Avoid simply inverting colors. Main actions, muted text, focus states, error text, and imagery must remain legible with customized accent colors. Preserve the existing contrast-aware header CTA text calculation. Keep motion optional, restrained, and responsive to reduced-motion preferences. Avoid adding an animation framework.

## F. Public-page information architecture

1. **Header:** recognizable identity, a short optional navigation, persistent Sign In. On mobile the navigation may disclose; Sign In stays outside that disclosure.
2. **Platform introduction and authentication:** an immediately understandable proposition and the existing functional form. Returning developers must not scroll through founder history to log in. Stage 1 places the hero in the branding panel and the form alongside/below it; Stage 2 may separate these compositions while retaining bindings.
3. **Capabilities:** brief, owner-curated descriptions with meaningful labels. These are presentation records, not probes of deployed providers.
4. **Founder:** portrait/name/title, short bio, professional focus/mission, location if supplied. Extended biography is secondary and may use disclosure. Experience duration is owner-entered, never calculated from an inferred career date.
5. **Expertise and selected work:** small, specific evidence-led groups. Project imagery and outbound links must respect visibility and safe URLs. Do not expose underlying platform project IDs or suggest a private customer relationship.
6. **Social links:** readable destination labels with consistent icon treatment; only configured visible links.
7. **Trust and contact:** verified owner-written statements and milestones, public documentation/SDK/support links, explicitly configured public contact details.
8. **Footer:** existing editable footer remains supported. Stage 1 retains it beside the login content; Stage 2 may relocate it into a coherent page footer. Legacy owner/contact content must not disappear without an explicit owner decision.

Empty optional sections disappear. Avoid duplicating the same biography or platform paragraph in the hero, founder block, owner block, and footer. The legacy owner block and new founder profile are independent: offer clear guidance about which the owner should configure rather than auto-copying personal details.

## G. Admin settings design

Organize the editor around Branding, Platform Presentation, Founder Profile, Expertise, Featured Projects, Social Links, Platform Capabilities, Contact & Trust, and Header & Navigation. Preserve existing Welcome Content and typography/appearance/layout controls, with progressive disclosure or an appropriately organized secondary area. Stage 1 keeps legacy sections and adds native collapsible groups; final information architecture can consolidate them without dropping settings.

Keep publication status and Save Draft / Publish / Discard immediately recognizable. Preserve restore confirmation, 409 conflict handling, disabled pending controls, notices and upload errors. Distinguish unsaved edits, saved draft, and live publication. The editor uses structural JSON equality for nested content and a browser close/reload warning for unsaved edits; it does not add a router-wide navigation blocker.

Use compact collection controls with meaningful labels, curated limits, visibility toggles and explicit display order. Reordering may gain a keyboard-accessible visual control in Stage 2, but must preserve numeric `order` semantics. Never enable visibility when adding an item. Keep forms usable with long labels, validation errors and narrow widths.

Live preview uses the same `LoginPresentation`, `PublicHeader`, and `PublicSections` as the public page. It renders the editable draft and applies visibility, but disables authentication and outbound navigation. Avoid a new disconnected mock. Tablet/mobile preview controls may be added without changing this shared rendering contract. Publication is always explicit.

## H. Visual anti-patterns

Avoid generic AI dashboard patterns, endless repetitive cards, excessive gradients, random glows, meaningless decoration, empty oversized heroes, oversized login headings that obscure the form, walls of text or badges, weak contrast, inconsistent spacing, unnecessary animation, unclear navigation, and a hidden Sign In action. Do not turn service names into unverified production-readiness claims. Do not add fictional testimonials, logos, user counts, benchmarks, partnerships, certifications or credentials.

## I. Responsive strategy

Desktop: balanced product/login hierarchy, restrained content width, readable editorial groups, and a useful preview/editor relationship. A long biography should not stretch the login card into a mostly empty column. Avoid sticky content that hides focused fields or toolbar actions.

Tablet: a deliberate intermediate arrangement; neither narrow desktop columns nor oversized phone controls. Admin collections, toolbar actions and preview must fit without horizontal scrolling.

Mobile: clear identity and persistent Sign In, then a concise introduction and reachable form. The form must remain usable with the software keyboard. Navigation uses native disclosure when configured; collapsed links must not remain keyboard-focusable. Stack founder/project media with deliberate sizing. Rich sections come after the main entry experience. Never require a menu interaction to reach Sign In.

Test at 390, 768 and 1440 px, plus 320 px and 200% zoom during Stage 2. Validate both themes, longest allowed realistic content, missing images and entirely empty optional content. Header labels and navigation may wrap without clipping the login entry.

## J. Accessibility and performance

Target WCAG 2.2 AA. Provide visible keyboard focus, accurate labels, logical heading order, meaningful landmarks, informative portrait/project alt text, decorative logo alternatives where adjacent text supplies identity, and accessible names that include visible button/link text. External HTTPS links open with `noopener noreferrer`, `no-referrer`, and an accessible new-tab notice. Do not replace semantic controls with clickable divs.

Keep touch controls at least 44 px where practical. Verify text contrast at least 4.5:1, large text 3:1, and control/focus contrast 3:1 with actual rendered colors. Test errors and disabled states; automated geometry assertions are not a contrast or screen-reader audit. Preserve reduced-motion overrides and no autoplaying decoration.

New content is returned with the existing public settings request; no extra blocking requests or new libraries. Login initially renders safe defaults and remains available when settings retrieval fails. Founder/project images are lazy-loaded, decoded asynchronously, and reserve dimensions/aspect ratio. They use existing validated Cloudinary references. No raw image blobs or external image URLs are stored in settings.

Build observation: main JS gzip grew from approximately 329.22 kB before this task to approximately 334.9 kB in the initial completed build, about 5.7 kB. The pre-existing large-chunk warning remains. Re-measure after design work and avoid heavy new dependencies. No production performance benchmark is claimed.

## K. Functional invariants

- Preserve routes, real login form submission, field/server errors, session cookies, role redirects, required password-change redirects, and logout.
- Keep header Sign In accessible with all optional presentation disabled and on mobile. It focuses the existing email field; it is not a second login form or new auth endpoint.
- Preserve all legacy branding, image roles, appearance, fonts, layout, motion and owner/contact settings.
- Preserve revision checks, save vs publish distinction, discard, restore, previous publication, pending/error/success states, and public no-store behavior.
- Serve no draft/history or hidden founder/contact/project/social content through public configuration. Resolve public assets only after visibility projection.
- Do not automatically expose account emails, internal projects, infrastructure, tokens or API keys.
- Keep Super Admin authorization on every mutation/upload and validate server-side even when a field is hidden.
- Use canonical UUID asset references through the existing upload pipeline: PNG/JPEG/WebP, 2 MiB input, 4096 px per axis, 4 MP total; existing raster sanitation/provider/output limits and error handling remain intact.
- CDN files have public URLs before publication; hiding references is not file access control. Upload only public-intended media. Do not claim draft uploads are confidential.
- Preserve bounded arrays, icon allowlist, safe HTTPS/mailto/anchor policies, React plain-text rendering, and safe external-link behavior.
- Preserve empty defaults, owner control of facts/visibility, and old snapshot compatibility.
- Preserve unrelated local API-key masking, SMS-template work, their tests, and project-knowledge documentation. Do not reset/stash/revert them.
- No production changes, commits, pushes, merges, service restarts, or deployment during Antigravity's design task.

## L. Acceptance criteria and verification evidence

Functional acceptance:

1. Empty original snapshots render the existing login without fabricated profile/trust/capability content; visible header Sign In works with keyboard and pointer.
2. Each new section is editable; visible lists respect `order` and limits. Founder/project uploads use the existing service and preserve prior selection after failure.
3. Preview changes immediately. Save Draft survives reload but does not change anonymous configuration. Publish updates a fresh anonymous visit. Discard and Restore also work for nested fields.
4. Hidden founder/contact/trust data and hidden project/link entries are absent from anonymous JSON, DOM and the returned public asset map. Hidden draft references remain available only in the authorized workspace response.
5. Unsafe URLs, malformed images, unsupported icons, overlong fields, excessive collections, missing asset IDs, unauthorized roles and stale revisions fail safely.
6. Anonymous `/` reaches `/login`; authenticated `/` and `/login` retain correct dashboard/password-change destinations. Real developer/admin login and logout still work.
7. No horizontal overflow at supported widths. Header CTA is keyboard reachable and focuses the form. Mobile navigation does not contain the only login link. Both themes and reduced-motion preferences remain usable.
8. Zero fictional production data, no API key/token leakage, no live provider writes in automated checks.

Stage 1 evidence:

- `go test ./... -count=1` passed. Opt-in database suites in this broad run skip unless their own test DSNs are supplied; this is not a claim of every module's live database coverage.
- Dedicated `WEBSITE_SETTINGS_TEST_DATABASE_URL` run of `go test ./internal/modules/admin/routes ./internal/modules/admin/websettings -count=1` passed against a newly created local database, including new nested publication, compatibility, hidden-data and asset checks. The fixture database was dropped afterward.
- `npm run build` passed TypeScript and Vite production build, with the existing large-chunk warning.
- `UI_TOOLS=… node frontend/tests/website-settings/ui/run_ui_tests.mjs`: seven checks passed for empty/legacy presentation, hidden content, text escaping, safe links, media restrictions, sorting and theme/CTA semantics.
- Existing admin/auth UI suite: 14 checks passed, including guards, login errors, password enforcement, memory-only bearer state and failed logout behavior.
- Real Chrome acceptance: `UI_TOOLS=… WEBSITE_TEST_API_PORT=18093 WEBSITE_TEST_UI_PORT=3000 bash acceptance/website-settings/run.sh`. Local Go API and disposable PostgreSQL; real owner/developer login and persistence. Expanded editor, preview, draft isolation, publish/restore/discard, mobile menu, hidden founder, safe external attributes, header focus, root/login redirects, real logout, responsive widths and both themes were exercised. Port 3000 is already in the development CORS allowlist; no CORS change was made.
- Screenshots are local review artifacts under `/tmp/superso-public-{dark,light}-{390,768,1440}.png` and `/tmp/superso-editor-{dark,light}-{390,768,1440}.png`; regenerate them because `/tmp` is ephemeral. The public fixtures explicitly identify themselves as test content.

Known verification limits: real Cloudinary uploads/CDN delivery were not exercised; browser success paths use mocked upload responses and backend raster/provider tests use a mock transport. A real provider-unconfigured error was exercised. No live SMS, email or other provider sending. No production/browser audit, screen-reader audit, formal WCAG conformance audit, or production performance certification. Final premium composition, complete visual QA, social brand icon choice, and factual owner content belong to Stage 2/owner review.

Visual acceptance for Stage 2: screenshot comparison at all target sizes/themes; clear above-the-fold authentication entry; no empty decorative columns or repeated copy; consistent type/spacing/contrast; meaningful media mapping; all controls visible and usable with long content; and no layout clipping at 200% zoom. Provide exact tested routes, viewport/theme matrix, commands, actual results, remaining limitations and before/after screenshots.

## M. Ready-to-run Antigravity execution prompt

You are designing Superso Live's public Developer Login experience and expanded Admin Website Settings. Work in the existing repository. Stage 1 functionality is implemented; your responsibility is a distinctive premium design and careful visual refinement, not a replacement CMS or authentication system.

1. Read `docs/project-knowledge/01-PROJECT-MASTER-GUIDE.md` and `docs/project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md`. Treat operational history as reported, and verify source before relying on it.
2. Read `docs/design-handoff/SUPERSO_PUBLIC_EXPERIENCE_ANTIGRAVITY.md` completely, including the data contracts, source map, invariants, testing evidence and limitations.
3. Inspect Git status and preserve every existing local change, especially API-key masking, SMS defaults/tests and knowledge docs. Do not reset, stash, discard or overwrite unrelated work.
4. Trace the actual Website Settings editor, shared public renderer, JSON snapshots, authorization, visibility filtering, existing upload pipeline and login routing. Inspect the implemented source; do not build a disconnected visual prototype.
5. Build a distinctive, editorial, restrained public experience for a serious developer infrastructure platform. Emphasize platform identity, concise value, immediate Sign In, founder credibility, curated capabilities/work and explicit contact. Avoid generic SaaS cards, excessive gradients, glows, fake metrics, walls of badges or empty oversized heroes. Use only owner-provided truthful profile information and images; leave optional sections empty when unconfigured.
6. Redesign the expanded Admin Website Settings into an understandable progressive editor with a useful shared live preview. Preserve all original branding, owner/contact, typography, appearance, layout, upload and motion controls; preserve all new fields, collection ordering/visibility, draft/save/publish/discard/restore and revision handling.
7. Keep the real login form, routes, sessions, security, role/password redirects and logout unchanged. Keep a keyboard-accessible header Sign In outside mobile navigation, even when optional presentation is disabled. Preserve safe URL/asset validation, public/draft isolation, privacy redaction and empty states. Do not invent new services/providers or change unrelated dashboards, API keys, SMS, SDKs or infrastructure.
8. Test the real local application with disposable PostgreSQL and existing Chrome acceptance infrastructure. Run relevant Go tests, component/security regressions and frontend production build. Use approved test-only media configuration if live uploads are required; never send live messages or modify production.
9. Capture and review public and admin screenshots at phone, tablet and desktop widths in dark/light modes. Include long and empty content, unavailable media, loading/error/pending states, keyboard focus, mobile disclosure, reduced motion and 200% zoom. Fix visual and interaction inconsistencies; rerun affected checks after fixes.
10. Run `git diff --check`, review every changed file, and provide a final verification report with exact file changes, test commands/results, routes/viewports/themes examined, screenshot paths, accessibility/performance observations, known limitations and exact Git status. Do not claim verification that you did not execute.

Do not push, deploy, merge, restart production services, change production configuration, run production migrations, or publish production content. Stop after local implementation, testing and the final report. The owner will review and handle release separately.
