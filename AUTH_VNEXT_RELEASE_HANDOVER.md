

> Current next actions: use [post-release live-provider verification](#live-provider-verification-still-open-after-release-34d0d57) and the [release registry](releases/RELEASE_REGISTRY.md). The earlier owner checkpoint below is preserved history; later verified-credential/publication records supersede its state. No live action is authorized by this document alone.

## Owner checkpoint, 2026-12-07 (supersedes the integration table above)
| Provider | State in Development | What you do |
|---|---|---|
| Hormuud | **Not saved** (the old form refused to save with Enable on) | Re-enter username, password, sender ID with Bearer token; press Verify credentials (no SMS). Then in SMS controls create the Hormuud credit account, a package (1,000 credits, 1500 minor units USD, 90 days) and tariffs (+252 at 1 credit, international prefixes at 7). |
| Africa's Talking | Saved, enabled, live account | Live sends cost money. For free testing use username `sandbox` with your sandbox key. |
| Resend | Saved, enabled | One test email needs your approval (MailSlurp automation is not yet authorized). |
| Google, Facebook | Credentials saved; no return URLs | Register the callback URL shown in each dialog; add your app's return URL; enable the provider. |
Nothing has been sent to a real provider.

## Live provider verification still open (after release 34d0d57)
| Provider | State | Needed |
|---|---|---|
| Hormuud SMS | credentials verified in Development; prepaid dispatch implemented | owner-approved test SMS (1 credit); confirm number format and refid |
| Africa's Talking | credentials saved | sandbox test, or approved paid test |
| Resend | credentials saved | approved test email |
| Google / Facebook | handoff implemented, mocked tests pass | provider console callback URLs, app return URL, approved live sign-in |
| Production signed-in dashboard | not checked | an authorized Production test account |
