#!/usr/bin/env bash
# Run on the verified Ubuntu VPS only. No API startup, database or DNS operation.
set -euo pipefail
umask 077
bundle=$(cd -- "$(dirname -- "$0")" && pwd)
state=/var/lib/superso-ingress-maintenance
site=/etc/nginx/sites-available/superso-maintenance
link=/etc/nginx/sites-enabled/superso-maintenance
host=api.superso.live

[[ $EUID -eq 0 ]] || { echo 'Run with sudo on the verified VPS.' >&2; exit 1; }
exec 9>/run/lock/superso-ingress-maintenance.lock
flock -n 9 || { echo 'Another ingress operation is running.' >&2; exit 1; }
ip -o -4 addr show | awk '{print $4}' | grep -q '^13\.140\.213\.128/' || { echo 'Wrong VPS IPv4.' >&2; exit 1; }
getent ahostsv4 "$host" | awk '{print $1}' | sort -u | grep -qx '13.140.213.128' || { echo 'Expected A record not found.' >&2; exit 1; }
[[ $(getent ahostsv4 "$host" | awk '{print $1}' | sort -u) == 13.140.213.128 ]] || { echo 'Unexpected additional IPv4 record.' >&2; exit 1; }
for prior in "$state" /etc/nginx /etc/letsencrypt; do
    [[ ! -e $prior ]] || { echo "Existing state at $prior; review instead of overwriting." >&2; exit 1; }
done
for program in nginx certbot; do
    if command -v "$program" >/dev/null; then echo "Existing $program; review manually." >&2; exit 1; fi
done
if ss -ltnH | awk '{print $4}' | grep -Eq ':(80|443)$'; then
    echo 'Existing HTTP(S) listener; refusing to replace it.' >&2; exit 1
fi
rules=$(LC_ALL=C ufw status)
grep -qx 'Status: active' <<< "$rules" || { echo 'UFW not active; review manually.' >&2; exit 1; }
grep -Eq '^(OpenSSH|22(/tcp)?)[[:space:]]+ALLOW' <<< "$rules" || { echo 'Confirm the existing SSH allowance before proceeding.' >&2; exit 1; }

read -r -p 'ACME contact email: ' email
[[ $email =~ ^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$ ]] || { echo 'A valid contact email is required.' >&2; exit 1; }
echo 'Review the Let’s Encrypt subscriber agreement: https://letsencrypt.org/repository/'
read -r -p 'Type ACCEPT to accept the agreement and install maintenance ingress: ' answer
[[ $answer == ACCEPT ]] || exit 1

install -d -m 0700 "$state"
install -m 0600 "$bundle/http-before-tls.conf" "$bundle/https-maintenance.conf" "$state/"
printf '%s\n' "$rules" > "$state/ufw-before.txt"
trap 'echo "Ingress installation stopped. Review the error; rollback: sudo bash $bundle/rollback-maintenance.sh" >&2' ERR
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends nginx certbot
[[ -L /etc/nginx/sites-enabled/default && $(readlink -f /etc/nginx/sites-enabled/default) == /etc/nginx/sites-available/default ]]
[[ $(find /etc/nginx/sites-enabled -mindepth 1 -maxdepth 1 -print) == /etc/nginx/sites-enabled/default ]]
[[ -z $(find /etc/nginx/conf.d -name '*.conf' -print) ]]
mv /etc/nginx/sites-enabled/default "$state/default"
install -d -m 0755 /var/www/superso-acme
install -m 0644 "$state/http-before-tls.conf" "$site"
ln -s "$site" "$link"
nginx -t
systemctl enable --now nginx
systemctl reload nginx
ufw allow 80/tcp comment superso-maintenance-http
ufw allow 443/tcp comment superso-maintenance-https

certbot certonly --non-interactive --agree-tos --email "$email" --webroot \
    -w /var/www/superso-acme -d "$host" --cert-name "$host"
install -m 0644 "$state/https-maintenance.conf" "$site"
nginx -t
systemctl reload nginx
install -d -m 0755 /etc/letsencrypt/renewal-hooks/deploy
cat > "$state/superso-nginx-reload" <<'HOOK'
#!/bin/sh
set -eu
nginx -t
systemctl reload nginx
HOOK
install -m 0755 "$state/superso-nginx-reload" /etc/letsencrypt/renewal-hooks/deploy/superso-nginx-reload
systemctl enable --now certbot.timer
test "$(curl -sS --max-time 10 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' "https://$host/health")" = 503
certbot renew --dry-run --run-deploy-hooks --cert-name "$host"
printf 'TLS maintenance verified locally; verify https://%s/health externally returns 503. No API was started.\n' "$host"
