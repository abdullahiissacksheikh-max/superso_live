# Administration and public branding

`AdminArea.tsx` provides the shell and developer management pages. Keep role and account status prominent. Developer list preserves filters, pagination and links. Developer create preserves all fields and validation. Developer detail groups profile, account state, forced password/reset, deactivate and other available actions according to current eligibility. Keep confirmations next to the action they describe and preserve backend denials. Owner setup and forced password flow remain separate control points.

## Website Settings

Use a page header and status/action toolbar above the form and preview. At wide widths keep the preview visible beside ordered settings sections with sufficient width to render the real login layout. Stack form and preview in source order when two panels no longer fit. Keep status updates accessible even when the toolbar becomes sticky, and reserve space so sticky regions do not obscure focus or errors.

- Reuse each existing upload row with thumbnail, role label, image state, Replace and Remove. Preserve accepted formats, validated signatures, size/dimension limits, multipart, provider deadlines and feedback from the baseline upload fix.
- Keep alternate logo and owner avatar conditional behavior, public asset policy and owner visibility, and shared `LoginPresentation` rendering. Treat published branding tokens as customer-controlled values.
- Keep working editor state, saved draft, publication and previous publication distinguishable. Preserve revision conflict handling and disabled actions while pending. Upload success stages the selected asset only. Replacement failure retains the old asset.
- Verify each asset role, editor and public preview, save/reload, discard, publish, restore, owner opt-in, missing-image fallback, both themes, and keyboard access at 320 and 1440 pixels. Use `acceptance/website-settings/run.sh` against a disposable fixture.

Public login retains existing branded, centered and split variants with current routes and auth guards. Avoid hardcoding console tokens over configured public styles.
