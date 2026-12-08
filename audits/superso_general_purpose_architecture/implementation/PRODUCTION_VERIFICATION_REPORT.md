# Production verification report

Production = `https://api.superso.live` (backend) and `https://superso.live` (dashboard) on the VPS. Agents have no Production credentials and never sign in to the Production dashboard; Production project keys are created by the owner.

## Verified (by release scripts, owner-run with sudo)

| Release | Checks |
|---|---|
| every release | live API ready before the change; running binary hash = expected previous build; staged binary `vcs.revision` = released commit; backup + isolated restore test; health/ready 200 within 3 s after activation; dashboard 200 |
| `2438cdd` … `a62c4f7` | unauthenticated SDK and dashboard routes answer 401 (`/v1/database/collections`, `/v1/v1/payment/gateway` via alias, `/v1/payment/refund`, `/api/v1/projects/<id>/{payment/gateway,security/policies,payment/gateway/callback-hosts}`); unknown Stripe webhook project 404 |
| `1e8d068` | 3 payment/Stripe migrations recorded; 5 new `payment_transactions` columns present |
| `20b7625` | 2 authorization migrations recorded; 6 report-only service rows (2 projects × 3); 0 trusted keys |
| read-only exposure counts | 1 developer account, 1 project owner, 2 projects (ARCH-13: no cross-developer exposure possible); 0 `users:admin` keys; 0 rule rows whose meaning changes |

TRUSTED_PROXIES in Production: set, loopback proxy, `X-Real-IP` (owner-verified, decision 8).

## Pending — key-based Production check (owner action)

The authorization contract with a real Production project key needs a key that only the owner can create. Script: [production_verify_060.mjs](evidence/production_verify_060.mjs) (published `supersosdk@0.6.0`; 14 checks, all refused before any side effect: no user registration, no email/SMS, no payment, no document/file/notification created). **Dry run against Staging: 14/14** ([result](evidence/production_verify_060_staging_dryrun.json)).

Owner steps: create a disposable project in the Production dashboard and an ordinary key (read/write/delete, no domains/IPs, not trusted); run the script as documented in its header with `SUPERSO_API_KEY` in the environment (the key is never printed); share the JSON output (contains no secrets); delete the disposable project.

Status: **not yet verified in Production with a project key**. Not verified either: the new dashboard screens in a signed-in Production browser session.
