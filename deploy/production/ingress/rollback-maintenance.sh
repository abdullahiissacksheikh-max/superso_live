#!/usr/bin/env bash
# Roll back only the original maintenance ingress. Never use after API cutover.
set -euo pipefail
state=/var/lib/superso-ingress-maintenance
site=/etc/nginx/sites-available/superso-maintenance
link=/etc/nginx/sites-enabled/superso-maintenance
[[ $EUID -eq 0 && -d $state ]] || { echo 'Run as root on the maintenance VPS with recorded state.' >&2; exit 1; }
exec 9>/run/lock/superso-ingress-maintenance.lock
flock -n 9 || { echo 'Another ingress operation is running.' >&2; exit 1; }
if [[ -e $site ]] && ! cmp -s "$site" "$state/http-before-tls.conf" && ! cmp -s "$site" "$state/https-maintenance.conf"; then
    echo 'Maintenance configuration changed; refusing rollback after later deployment.' >&2; exit 1
fi
if [[ -L $link && $(readlink "$link") != "$site" ]]; then
    echo 'Unexpected maintenance link target; refusing.' >&2; exit 1
fi
if [[ -d /etc/nginx/sites-enabled ]] && [[ -n $(find /etc/nginx/sites-enabled -mindepth 1 -maxdepth 1 ! -name default ! -name superso-maintenance -print) ]]; then
    echo 'Other enabled sites exist; review rollback manually.' >&2; exit 1
fi
if [[ -d /etc/nginx/conf.d ]] && [[ -n $(find /etc/nginx/conf.d -name '*.conf' -print) ]]; then
    echo 'Other enabled configs exist; review rollback manually.' >&2; exit 1
fi
if systemctl cat nginx.service >/dev/null 2>&1; then systemctl disable --now nginx; fi
if systemctl cat certbot.timer >/dev/null 2>&1; then systemctl disable --now certbot.timer; fi
hook=/etc/letsencrypt/renewal-hooks/deploy/superso-nginx-reload
if cmp -s "$hook" "$state/superso-nginx-reload"; then mv -- "$hook" "$state/removed-renewal-hook"; fi
if [[ -L $link ]]; then rm -- "$link"; fi
if [[ -f $site ]]; then mv -- "$site" "$state/removed-maintenance.conf"; fi
if [[ -L $state/default && ! -e /etc/nginx/sites-enabled/default ]]; then
    mv -- "$state/default" /etc/nginx/sites-enabled/default
fi
for tag in superso-maintenance-http superso-maintenance-https; do
    while true; do
        idx=$(LC_ALL=C ufw status numbered | awk -v tag="$tag" '$0 ~ ("# " tag "$") { sub(/^\[[[:space:]]*/, ""); sub(/\].*$/, ""); print; exit }')
        [[ $idx =~ ^[0-9]+$ ]] || break
        ufw --force delete "$idx"
    done
done
echo 'Maintenance disabled. Packages, certificates and private deployment records were retained. SSH and database settings were untouched.'
