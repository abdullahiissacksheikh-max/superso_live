# Superso Live — asset manifest

Created November 18, 2026. Collection folder: `/Users/abdullahi/Desktop/superso_live/brand-assets/`. Source baseline inspected: `cee9c9d`. This is an asset-only delivery. Nothing was uploaded, published, committed or deployed; no frontend/backend/configuration changes were made.

## Collection and art direction

**Connected modules:** an original continuous geometric S with 45-degree terminals, precise negative space, and one-color geometry. Dark identity uses `#AAA7FF` with `#F1F2F8`; light identity uses `#5551C9` with `#171B2C`. Product art shares porcelain, violet glass, an ink-indigo ground and soft upper-left studio lighting. The illustrations describe concepts; they are not product screenshots or delivery/performance guarantees.

## Verified application constraints and placement

- `frontend/src/services/websiteSettings.ts` and `backend/internal/modules/admin/routes/website_assets.go`: PNG, JPEG or WebP; nonempty; maximum **2,097,152 bytes**, maximum **4096 px per axis**, maximum **4,000,000 total pixels**. SVG is rejected for upload.
- Backend sanitizes raster data. WebP becomes PNG; normalized output is capped at **8,388,608 bytes**. All 14 uploadable rasters passed an independent Go decode/re-encode check mirroring these exact limits. No network or provider call was made.
- Main branding images occupy square `--login-logo-size` slots; the public-header slot is 30 px. The page independently renders the platform name. **Use `superso-brand-mark.png` as Main logo, and `superso-symbol-light.png` as Alternate logo in the current UI.** Horizontal lockups are supplied as requested, but shrink their wordmark in these square slots. No application change was made to accommodate them.
- `PublicContent.tsx` and `login-presentation.css`: founder image uses a 136 px square display frame; owner avatar is 38 px/circular; featured projects use 16:9 `object-fit: cover`. Hence square portraits, 512 px avatars, and 1280 × 720 feature images. Background is 1600 × 900, slightly downsampled from the generated master rather than unnecessarily upscaled to 1920 px.
- Live uploads, server authorization and Cloudinary delivery were not exercised by this task. Compatibility is validated locally against source rules, not by uploading.

## File inventory

SVG dimensions are viewBox/export dimensions. All PNG logos have real alpha, not a checkerboard or painted background. SVG lettering is outlined for font-independent rendering; live-text companions remain in `sources/` for typography edits. Preview boards and sources are not intended as Website Settings content.

| Asset filename | Purpose | Actual dimensions | Format | File size | Transparency | Recommended field | Compatibility | Generation method | Verification |
|---|---|---|---|---|---|---|---|---|---|
| `logos/superso-main-logo.png` | Horizontal dark-theme lockup | 1200 × 320 | PNG | 9,556 B | Yes | Main logo; see square-slot note | Uploadable; square slot compresses wordmark | Original vector + Chrome PNG | Decoded + limits checked |
| `logos/superso-main-logo.svg` | Editable dark-theme lockup | 1200 × 320 | SVG | 5,262 B | Yes | Editable master only | SVG not accepted | Original paths + outlined Avenir Next Demi Bold | Parsed + rendered |
| `logos/superso-alternate-logo.png` | Horizontal light-theme lockup | 1200 × 320 | PNG | 9,307 B | Yes | Alternate logo; see square-slot note | Uploadable; square slot compresses wordmark | Original vector + Chrome PNG | Decoded + limits checked |
| `logos/superso-alternate-logo.svg` | Editable light-theme lockup | 1200 × 320 | SVG | 5,262 B | Yes | Editable master only | SVG not accepted | Original paths + outlined Avenir Next Demi Bold | Parsed + rendered |
| `logos/superso-brand-mark.png` | Dark-theme symbol | 512 × 512 | PNG | 3,870 B | Yes | Main logo / Brand mark | Uploadable; recommended square-slot asset | Original vector + Chrome PNG | Decoded + limits checked |
| `logos/superso-brand-mark.svg` | Editable symbol | 512 × 512 | SVG | 348 B | Yes | Editable master only | SVG not accepted | Original paths | Parsed + rendered |
| `logos/superso-symbol-light.png` | Light-theme symbol | 512 × 512 | PNG | 3,885 B | Yes | Alternate logo | Uploadable; recommended square-slot asset | Original vector + Chrome PNG | Decoded + limits checked |
| `logos/superso-symbol-light.svg` | Editable light symbol | 512 × 512 | SVG | 348 B | Yes | Editable master only | SVG not accepted | Original paths | Parsed + rendered |
| `logos/superso-symbol-monochrome.png` | White monochrome symbol | 512 × 512 | PNG | 3,863 B | Yes | Optional Brand mark on dark backgrounds | Uploadable | Original vector + Chrome PNG | Decoded + limits checked |
| `logos/superso-symbol-monochrome.svg` | Editable monochrome symbol | 512 × 512 | SVG | 348 B | Yes | Editable master only | SVG not accepted | Original paths | Parsed + rendered |
| `backgrounds/superso-premium-background.webp` | Quiet wide background | 1600 × 900 | WEBP | 23,602 B | No | Background image | Uploadable | Built-in image_gen; downsample + WebP | Decoded + limits checked |
| `founder/founder-profile-photo.webp` | AI-refined authentic-reference portrait | 1024 × 1024 | WEBP | 131,786 B | No | Founder profile photo | Uploadable; owner likeness approval | Built-in image_gen identity-preserve edit; WebP | Decoded + limits checked |
| `founder/owner-avatar.webp` | Matching close avatar crop | 512 × 512 | WEBP | 40,234 B | No | Owner avatar | Uploadable; owner likeness approval | Crop/downsample of same refined portrait | Decoded + limits checked |
| `founder/founder-source-photo-option.webp` | Original-pixel alternative | 800 × 800 | WEBP | 47,882 B | No | Founder profile photo, optional alternative | Uploadable; no synthesized face | Supplied photo crop/downsample only | Decoded + limits checked |
| `founder/owner-source-avatar-option.webp` | Original-pixel avatar alternative | 512 × 512 | WEBP | 26,434 B | No | Owner avatar, optional alternative | Uploadable; no synthesized face | Supplied photo crop/downsample only | Decoded + limits checked |
| `product-features/authentication.webp` | Authentication conceptual illustration | 1280 × 720 | WEBP | 34,450 B | No | Featured Project image | Uploadable | Built-in image_gen; downsample + WebP | Decoded + limits checked |
| `product-features/database.webp` | Database conceptual illustration | 1280 × 720 | WEBP | 44,844 B | No | Featured Project image | Uploadable | Built-in image_gen; downsample + WebP | Decoded + limits checked |
| `product-features/notifications.webp` | Notifications conceptual illustration | 1280 × 720 | WEBP | 37,356 B | No | Featured Project image | Uploadable | Built-in image_gen; downsample + WebP | Decoded + limits checked |
| `product-features/realtime.webp` | Realtime conceptual illustration | 1280 × 720 | WEBP | 50,768 B | No | Featured Project image | Uploadable | Built-in image_gen; downsample + WebP | Decoded + limits checked |
| `previews/brand-overview.png` | Review/placement board | 1600 × 1100 | PNG | 213,856 B | No | Do not upload as site content | Review only | Pillow composition | Decoded + visually reviewed |
| `previews/product-gallery.png` | Review/placement board | 1600 × 1250 | PNG | 652,693 B | No | Do not upload as site content | Review only | Pillow composition | Decoded + visually reviewed |
| `previews/founder-preview.png` | Review/placement board | 1600 × 1100 | PNG | 577,643 B | No | Do not upload as site content | Review only | Pillow composition | Decoded + visually reviewed |
| `previews/placement-desktop.png` | Review/placement board | 1280 × 1390 | PNG | 539,363 B | No | Do not upload as site content | Review only | Chrome local HTML placement fixture | Decoded + visually reviewed |
| `previews/placement-mobile.png` | Review/placement board | 390 × 1639 | PNG | 286,389 B | No | Do not upload as site content | Review only | Chrome local HTML placement fixture | Decoded + visually reviewed |

## Tools, models and source provenance

- **Built-in `image_gen.imagegen`**: six actual calls — background, Authentication, Database, Notifications, Realtime and one identity-preserving portrait edit. This was the image-generation capability exposed in the environment. Its underlying model/version and alternative model-selection controls were not exposed, so no specific named model or unsupported quality setting is claimed. The API/CLI fallback was not used. No stock/downloaded imagery was substituted.
- Product Database used Authentication as a style reference; Notifications and Realtime used Database as a style reference. These were separate image-generation calls, not a single collage split into four files.
- **Original SVG geometry, Python fontTools and Avenir Next Demi Bold** for precise wordmark outlining. Typography was not generated as raster AI text. The installed font was used to produce outlines; no font software is included. Main and alternate share identical geometry with theme colors changed. SVGs contain no scripts or external bitmap dependencies.
- **Chrome/Playwright**, using existing fixture dependencies, rasterized the logos with transparent backgrounds and rendered local placement fixtures. No npm dependencies were added.
- **Pillow** performed explicitly requested cropping, downsampling, format optimization and review-board assembly. It did not synthesize facial features or draw substitute product art. New photographic/3D content came from the built-in generator.
- **Go image decoders and `golang.org/x/image/webp`** from the existing backend module decoded final rasters and mirrored the uploader's PNG normalization check.
- Three supplied outdoor screenshot references and one high-resolution frontal JPEG were available. The high-resolution `face_photo.jpeg` was the portrait edit target because it provided the clearest identity information. Outdoor photos were supplementary visual references; no location or professional-background claims were inferred from them. The original files were not overwritten.
- Prompts are saved as six `sources/*-prompt.txt` files. Generated masters are saved as six `sources/*-generated.png` files (portrait named `founder-refined-generated.png`). Default generator copies also remain under Codex's generated-images folder. SHA-256 values and exact raster/SVG measurements are in `sources/asset-audit.json`.

## Founder identity and photographic tradeoffs

The refined photo retains the supplied subject's neutral expression, hair, facial proportions, skin tone and beige plaid shirt, with softer lighting and a quiet gray background. Portrait and avatar come from the same refined master. Visual review compared the supplied face with the result; final likeness approval belongs to the subject. Generative refinement can reconstruct fine details, so it must not be described as an untouched photograph or as biometric verification.

For strict original-pixel fidelity, choose `founder-source-photo-option.webp` and `owner-source-avatar-option.webp`. Those use only a square crop, downsampling and WebP compression from the supplied original; they contain no synthesized face. They retain the original lighting/background. No credentials, accessories, employment, qualifications or achievements were added. Final exports contain no source EXIF/location metadata.

## Five-pass review and concrete results

1. **Technical:** all 14 final uploadable rasters decoded in Pillow and Go; file signatures, dimensions and size limits passed. All five production SVGs parsed and rendered; five logo PNGs retained alpha. The uploader-equivalent normalization stayed below 8 MiB for every raster; largest result was about 1.12 MB for the founder portrait. Machine-readable file checksums are included.
2. **Visual:** inspected every generated image, both logo colorways, the symbol at 16/24/32/48 px, three assembled boards and the avatar. No visible garbled text or watermark was observed. Product images have deliberate sculptural symbols and readable silhouettes. Abstract art is conceptual rather than an exact engineering diagram.
3. **Consistency:** same symbol geometry and wordmark across variants; shared palette/materials/light across all four feature illustrations; avatar crops match their respective portrait sources. No arbitrary numeric quality score is assigned.
4. **Context:** reviewed the background behind a foreground login-panel representation, founder/owner crops in square/circular frames, and features at 16:9. Local Chrome fixtures at 1280 px and 390 px verified all images decode and no horizontal overflow; dark/light placements are in `previews/placement-*.png`. These fixtures use measured source sizes but are explicitly **not screenshots of the live application**.
5. **Refinement:** adjusted avatar crop to include collar/upper shoulders; rebuilt the gallery with full 16:9 panels after initial review showed vertical cropping. Main/alternate horizontal logos are intentionally not recommended for the existing square logo slots. Portrait likeness and aesthetic preferences remain for owner visual approval.

## Recommended manual upload order

1. Review `previews/brand-overview.png`, `product-gallery.png`, and `founder-preview.png`; choose refined versus original-pixel portrait options.
2. Main logo: `logos/superso-brand-mark.png`; Alternate logo: `logos/superso-symbol-light.png`; Brand mark: `logos/superso-brand-mark.png`. Keep Platform display name as **Superso Live**. Horizontal `superso-main-logo.png` / `superso-alternate-logo.png` are available for placements that accommodate a lockup; SVGs are editable masters only.
3. Background image: `backgrounds/superso-premium-background.webp`.
4. Founder profile photo and Owner avatar: chosen matching pair from `founder/`. Do not use a portrait as the Brand mark.
5. Featured Project images: the four `product-features/*.webp` files, in appropriately named owner-controlled entries. They are product illustrations, not evidence of shipped customer projects.
6. Inspect the application's own preview in both themes and on mobile. Save a draft first; publish only when you decide the collection and public content are approved. This task did not perform any of those actions.

## Local verification and regeneration

Executed from the repository root unless noted:

- `python3 brand-assets/sources/build_vectors.py`: original SVGs and live-text sources created.
- `UI_TOOLS=<existing fixture node_modules> node brand-assets/sources/render_vectors.cjs`: all five SVGs rendered to transparent PNGs in Chrome.
- `python3 brand-assets/sources/build_previews.py`: three review boards created and inspected.
- `UI_TOOLS=<existing fixture node_modules> node brand-assets/sources/check_placement.cjs`: desktop/mobile local fixtures passed decode/overflow checks; no application or network interaction.
- From `backend/`: `go run ../brand-assets/sources/verify_uploads.go` — **14 passed**, including normalized output limits.
- `python3 brand-assets/sources/write_manifest.py`: Pillow decode/alpha/dimension/size checks and XML SVG checks passed; generated this manifest and audit JSON.
- `git status --short` / `git diff --check`: used for final scope check. Only `brand-assets/` is added by this task; no implementation build/test was needed for unchanged application code.

Regeneration helpers write only within `brand-assets/`. The vector/preview helpers use the installed macOS Avenir Next font. The source-photo alternatives reference the owner's existing local photograph, whose path is not embedded in final image metadata. Raw generated masters may exceed upload limits: use the optimized files in the named delivery folders, not `sources/`. Preview PNGs are review artifacts regardless of their technical dimensions.

## Approval state

**Ready for visual review; not uploaded, activated or published.** All requested deliverable types are present. No unavailable founder references or missing image-generation capability blocked delivery. Fine portrait likeness, final color preference and the final choice of logo/portrait variant await owner review.
