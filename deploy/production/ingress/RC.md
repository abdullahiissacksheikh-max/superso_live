# Superso ingress release candidate

## Disposable rehearsal

Run as an unprivileged account from the candidate root. This requires Python 3, nginx with TLS and `ssl_reject_handshake`, and OpenSSL with `req -addext`. The Linux host must already have those tools. Do not install or reload a system service for this check.

```sh
env -i PATH=/usr/sbin:/usr/bin:/bin python3 -I -B local/engineering-tools/staging-ingress.py
```

Save the JSON result and candidate commit. Success requires exit zero and PASS. The script pins the proposed `deploy/production/api.superso.live.conf.example` bytes and substitutes only disposable listeners, upstream, web roots and certificate paths. It runs `nginx -t` and a separate foreground process with inherited loopback sockets and a private prefix. A one-day certificate authenticates the template hostname without DNS. Checks include HTTP redirect, TLS, rejection of unknown SNI, forwarded headers, fixture health/readiness, API and SDK paths, preservation of encoded alias bytes and dashboard fallback. The upstream is a synthetic HTTP server. This establishes no public DNS, ACME, real API, WebSocket, payload limit or live certificate result. Review changed template bytes and substitutions before updating the hash.

## Owner-controlled DNS and TLS handoff

The template names only `api.superso.live`. Keep staging on its separately approved hostname and isolated origin. Never direct production traffic at a rehearsal instance. This document grants no live action.

1. Before any change, record the authoritative zone, record IDs, exact A, AAAA or CNAME values and existing absence, TTL, proxy state, CAA and DNSSEC state. Record the active nginx site target, release target, maintenance route, certificate lineage, SANs, expiry, renewal method and previous configuration hashes. Keep private key material in its existing protected location. Confirm the previous origin remains available through the rollback window.
2. Obtain separate authorization for the hostname, target addresses, certificate issuance and cutover. Resolve any existing default-server conflict before enabling the template. Require the approved TLS certificate including the full chain for `api.superso.live` and review renewal routing. Use the existing certificate procedure. If HTTP-01 needs public routing, stage only the approved challenge and maintenance route first. The 503 maintenance response is not API readiness.
3. Validate the complete staged configuration with `nginx -t`. Before public switching, probe the approved target with hostname and trust verification intact, for example `curl --fail --resolve "api.superso.live:443:${APPROVED_IP}" https://api.superso.live/ready`. Repeat for `/health`, check HTTPS redirect and dashboard, and verify the expected release identity. Require working IPv6 and the same checks before adding an AAAA record. Never substitute an unverified endpoint or disable certificate checks.
4. At the authorized window change only approved records, preserving proxy mode and TTL unless explicitly changed. Check authoritative answers, independent resolver visibility, the presented public chain and both health paths. Record old and new values and UTC times. Keep the old service and valid certificate available until the largest pre-change TTL and agreed monitoring window have elapsed.

## Rollback

On incorrect routing, TLS mismatch, failed readiness or unsafe behavior, stop promotion. Restore the recorded site and release targets, previous certificate references and renewal routing on the affected site. Validate with `nginx -t` before an authorized graceful reload. If the API cannot safely serve, keep the approved maintenance response active. Do not run the fresh-host maintenance uninstall script against a shared nginx installation.

Restore exactly the saved record set, including proxy state and TTL. Remove only newly introduced records that were absent before the change. Preserve unrelated hostnames, DNSSEC and other virtual hosts. Repeat authoritative and independent resolution, hostname-validated TLS and health probes against the restored origin and public path. Keep both origins safe through cached DNS expiry and record verification times, certificate fingerprint and rollback decision. Do not delete certificate lineages or restore databases as part of ingress rollback.
