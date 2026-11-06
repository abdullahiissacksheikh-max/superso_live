# Production infrastructure deployment

Evidence collected 4 November 2026 (Africa/Nairobi). **Read-only inspection complete; privileged deployment blocked.** No VPS, firewall, DNS, TLS, database or SSH configuration was changed.

| Check | Status | Evidence |
|---|---|---|
| SSH | PASS | Repeated noninteractive sessions as `deploy@13.140.213.128` using strict host-key checking and a bounded connection timeout. |
| OS and architecture | PASS | Ubuntu 24.04.5 LTS; Linux 6.8.0-147-generic; x86_64. `deploy` home is `/home/deploy`, shell Bash. |
| Capacity | PASS | 8 CPUs; 24,031 MiB RAM; approximately 143 GB available on the 145 GB root filesystem. No swap; no swap change recommended without workload measurements. |
| Interface and routing | PASS | `eth0` owns `13.140.213.128/20`; default IPv4 route present. IPv6 address/default route exist; inbound IPv6 was not verified. |
| Nginx and Certbot | BLOCKED | `apt-cache policy nginx certbot` reports both uninstalled; available Ubuntu package candidates. No public listener on 80 or 443. |
| Systemd and runtime | BLOCKED | No `superso*` unit listed; `/opt/superso` and `/srv/superso` absent. No Go binary on remote PATH. `/home/deploy/.config/superso/api.env` absent. |
| Privileged inspection and changes | BLOCKED | `sudo -n -l` returned `sudo: a password is required`. Root-only UFW/sshd/jail checks and package, proxy and firewall changes require an operator sudo session. |
| Separate VPS handoff | NOT FOUND | Case-insensitive path search under Downloads, Desktop and Claude found the supplied deployment brief but no standalone Superso/Contabo VPS handoff. Live observations are recorded separately from handoff assertions. |

Read-only commands used, with arguments shown without secrets:

```sh
ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=6 deploy@13.140.213.128
# Commands executed noninteractively on the verified host:
uname -sr
uname -m
nproc
free -m
df -h /
timedatectl show -p Timezone -p NTPSynchronized
ip -brief -4 addr
ip -brief -6 addr
ip route show default
ip -6 route show default
ss -ltnH
apt-cache policy nginx certbot
systemctl is-active ssh nginx postgresql fail2ban unattended-upgrades
systemctl list-unit-files 'superso*' --no-pager
sudo -n -l
```

The reviewable local ingress bundle in [deploy/production/ingress](../../deploy/production/ingress/) installs **maintenance ingress only**, pending operator execution. It does not expose an API, configure the database, add DNS records, or change SSH. The application proxy and deployment must wait for data verification and cutover approval. See [Domain and HTTPS](DOMAIN_HTTPS_REPORT.md) for the operator command and rollback.
