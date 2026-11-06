# Domain and HTTPS

Evidence collected 4 November 2026 (Africa/Nairobi). **DNS PASS. Public ingress/TLS BLOCKED. No DNS changes made.**

| Check | Result |
|---|---|
| `api.superso.live` A | `13.140.213.128` returned by both 1.1.1.1 and 8.8.8.8; TTL 1800. The verified SSH host owns the address. |
| `superso.live` nameservers | `launch1.spaceship.net.`, `launch2.spaceship.net.`. |
| AAAA | Both authoritative nameservers returned NOERROR with no AAAA answer. Google also returned NOERROR with no AAAA answer; one Cloudflare query returned SERVFAIL, so an empty short response alone was not used as evidence. No AAAA added. |
| HTTP and HTTPS | `curl` requests to `http://api.superso.live/health` and `https://api.superso.live/health` timed out connecting to 80 and 443 respectively, status 000. |
| ACME outbound connectivity | VPS `curl -4` and `curl -6` to the Let's Encrypt directory both returned HTTP 200. This does not establish inbound validation or TLS readiness. |
| Certificate, renewal and WSS | NOT TESTED: Nginx and Certbot are absent and `sudo -n -l` requires the operator's password. |

Public checks:

```sh
dig @1.1.1.1 +time=2 +tries=1 api.superso.live A
dig @8.8.8.8 +time=2 +tries=1 api.superso.live A
dig @launch1.spaceship.net +time=2 +tries=1 api.superso.live AAAA
dig @launch2.spaceship.net +time=2 +tries=1 api.superso.live AAAA
curl -sS --connect-timeout 4 --max-time 8 -o /dev/null -w '%{http_code}\n' https://api.superso.live/health
curl -sS --connect-timeout 4 --max-time 8 -o /dev/null -w '%{http_code}\n' http://api.superso.live/health
```

## Reviewed maintenance-only ingress

After reviewing the bundle, run the following. The installer is staged in the private release directory on the VPS. The sudo password is entered privately at the VPS prompt. Do not send it in chat or grant blanket passwordless sudo. The installer prompts for an ACME contact address and subscriber agreement acceptance; an existing ACME account is not required.

```sh
ssh -t -o StrictHostKeyChecking=yes deploy@13.140.213.128 'sudo bash /home/deploy/.superso-release.ao3qpI/ingress/install-maintenance.sh'
```

The script refuses conflicting listeners, existing Nginx/Certbot configuration or mismatched VPS IPv4/DNS. It checks active UFW and an existing SSH allowance before adding only TCP 80/443. It preserves the stock site link under root-only state, installs a host-specific maintenance vhost, tests Nginx syntax before reload, obtains a single certificate via HTTP-01, and tests hostname/chain using curl and renewal via dry-run. A deployment hook validates and reloads Nginx when the certificate renews. HTTP-01 requires public port 80; the challenge location is retained when other HTTP requests redirect to HTTPS. See [Let's Encrypt challenge types](https://letsencrypt.org/docs/challenge-types/) and [Certbot webroot and renewal](https://eff-certbot.readthedocs.io/en/stable/using.html).

After installation, verify from outside the VPS:

```sh
curl -sS --max-time 10 -o /dev/null -w '%{http_code} %{redirect_url}\n' http://api.superso.live/health
curl -sS --max-time 10 -o /dev/null -w '%{http_code} %{ssl_verify_result}\n' https://api.superso.live/health
```

Expected maintenance responses: HTTP `308` to HTTPS, HTTPS `503` with certificate verification result `0`. This demonstrates ingress/TLS, **not API health**. No live configuration has been installed or certificate requested in this session. Each installer/rollback script passed local `bash -n`; Nginx configuration validation and actual certificate/renewal checks are still pending.

Rollback before application cutover:

```sh
ssh -t -o StrictHostKeyChecking=yes deploy@13.140.213.128 'sudo bash /home/deploy/.superso-release.ao3qpI/ingress/rollback-maintenance.sh'
```

Rollback verifies the original maintenance configuration, refuses other active sites, restores the stock site link without starting it, and deletes only UFW rules with this bundle's comments. It leaves installed packages, certificates and private deployment records intact.

## Application integration after cutover

The existing Go API serves first-party routes under `/api/v1`, external routes under `/v1`, `/health`, realtime WebSocket `/v1/realtime`, and media signaling WebSocket `/v1/media/signal`. The final proxy must preserve the actual route paths and WebSocket upgrade headers, overwrite the trusted `X-Real-IP` header, and avoid buffering the authenticated Media SSE stream. Proxy/access logs must not capture credentials in URL query parameters. WebRTC media uses ICE UDP outside the HTTPS proxy; select an explicit narrow range using the existing backend network settings and verify transport independently. Do not infer media readiness from HTTPS or WSS. No extra hostname or AAAA record is needed for the maintenance phase.

## Live recheck on 4 November 2026 at 20:41 UTC

| Check | Status | Observed evidence |
|---|---|---|
| Public DNS | PASS | `dig @1.1.1.1 +short api.superso.live A` returned `13.140.213.128`. Both authoritative nameservers and both tested public resolvers reported NOERROR with zero AAAA answers. |
| SSH | PASS | `ssh -o BatchMode=yes -o StrictHostKeyChecking=yes deploy@13.140.213.128` opened a new session as UID 1001 (`deploy`). |
| Privileged ingress installation | BLOCKED | `sudo -n -l` exited 1 with `sudo: a password is required`. `systemctl show -p LoadState,ActiveState` reported `not-found/inactive` for Nginx, Certbot timer and the API unit. |
| Active listeners | PASS for current exposure | VPS `ss -ltnH` showed public SSH on TCP 22, PostgreSQL on IPv4 and IPv6 loopback TCP 5432, and local DNS. TCP 80, 443 and 8080 had no listeners. Effective firewall rules require privileged inspection. |
| Public ingress | FAIL | External curl against both HTTP and HTTPS `/health` with a five-second connect timeout returned curl exit 28 and HTTP status 000. Both failures occurred before TLS or HTTP response handling. |
| Certificate chain, hostname, expiry and renewal | NOT TESTED | Ingress and certificate installation are pending. |
| Staged bundle integrity | PASS | Local `shasum -a 256` and VPS `sha256sum` agreed for all four staged ingress files. The installer SHA-256 was `2e87c0b1f7b60ac1ad93c5350dd372f8597ec02425358eab787ad99cfd06a237`. |

Reviewed the installer and rollback together. The installer requires an existing SSH allowance, refuses to overwrite existing ingress, stages known configs, and validates Nginx before reload. The rollback checks the enabled site and config against the recorded maintenance state before stopping the newly installed services. The staged templates suppress request logs for credential-bearing URLs. Because there were no HTTP listeners, the external timeouts cannot identify whether a separate provider firewall would also block access. If the local HTTPS maintenance check succeeds after installation but the external check still times out, inspect effective UFW and provider ingress rules for TCP 80/443 before retrying ACME.

The operator action is the single staged installer command above. It prompts privately for sudo authentication and asks for an ACME contact and agreement acceptance. No certificate request, DNS change, privilege workaround or live API activation was performed during this recheck.

## Unprivileged VPS fixture checks

At 2026-11-04 20:44:11 UTC, `apt-get download nginx` and `dpkg-deb -x` provided Ubuntu Nginx 1.24.0 without system installation. After redirecting Ubuntu's compiled-in temporary directories to the private test directory, `nginx -t` passed for all three candidate vhosts with loopback listeners and a disposable self-signed certificate. Loopback curl reported HTTP `308 https://api.superso.live/health` and HTTPS `503 0` when explicitly trusting that test certificate. No public certificate or renewal was exercised.

At 20:46:00 UTC, the application vhost ran on temporary loopback listeners against a fixture upstream. The three proxy path checks passed, including SSE payload delivery, spoofed client IP overwrite and HTTPS forwarding. The staged React index matched the response at `/admin/setup`. The fixture returned HTTP `101` on both upgrade routes. Curl reported exit 52 when the fixture closed the upgraded connection without exchanging frames, so this establishes upgrade-response forwarding only. Production WSS authentication, exchange, SSE streaming and ICE remain unverified. Temporary listeners and files were cleaned up. No system service or firewall rules were changed.
