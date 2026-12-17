"""Offline owner-access review inputs only. No installer, signer or service activation."""
import hashlib
import json
import os
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "deploy/staging"))
from render import BASE, CFG, HARD

UNIT = "superso-stg-owner"
RUN = "/run/" + UNIT + "-edge"
CRED = "/run/credentials/" + UNIT + "-edge.service"
ROUTES = {
    "/health": "GET|HEAD", "/ready": "GET|HEAD",
    "/api/v1/admin/setup": "GET|POST", "/api/v1/admin/me": "GET",
    "/api/v1/admin/login": "POST", "/api/v1/admin/logout": "POST",
    "/api/v1/session": "GET", "/api/v1/website-settings/login": "GET",
    "/api/v1/projects": "GET",
}


def require(ok):
    if not ok:
        raise ValueError("invalid owner-stage review input")


def digest(path):
    require(not path.is_symlink() and path.is_file() and path.stat().st_nlink == 1)
    require(0 < path.stat().st_size <= 512 * 1024 * 1024)
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def assets(dashboard):
    require(not dashboard.is_symlink() and dashboard.is_dir())
    files = {}
    for child in sorted(dashboard.rglob("*")):
        rel = child.relative_to(dashboard).as_posix()
        if rel == "assets":
            require(not child.is_symlink() and child.is_dir())
            continue
        require(re.fullmatch(r"index\.html|(?:favicon|icons)\.svg|assets/[a-zA-Z0-9_-]+\.(?:js|css)", rel))
        files[rel] = digest(child)
    require("index.html" in files and any(f.endswith(".js") for f in files))
    html = (dashboard / "index.html").read_text()
    references = re.findall(r'(?:src|href)="/([^"]+)"', html)
    require(any(x.endswith('.js') for x in references) and set(references) <= files.keys())
    return files


def edge(release, hostname, files):
    authority = hostname + ":19443"
    # Same deny-by-default surface as the disposable owner-stage HTTPS fixture.
    text = f"""daemon off;
master_process off;
pid {RUN}/edge.pid;
error_log stderr crit;
events {{ worker_connections 64; }}
http {{
 access_log off;
 client_max_body_size 4096;
 client_body_temp_path {RUN}/client_body;
 proxy_temp_path {RUN}/proxy;
 fastcgi_temp_path {RUN}/fastcgi;
 scgi_temp_path {RUN}/scgi;
 uwsgi_temp_path {RUN}/uwsgi;
 ssl_protocols TLSv1.2 TLSv1.3;
 server {{ listen 127.0.0.1:19443 ssl default_server; ssl_reject_handshake on; return 421; }}
 server {{
 listen 127.0.0.1:19443 ssl;
 server_name {hostname};
 ssl_certificate {CRED}/server.pem;
 ssl_certificate_key {CRED}/server.key;
 ssl_client_certificate {CRED}/client-ca.pem;
 ssl_verify_client on;
 ssl_session_tickets off;
 if ($ssl_server_name != "{hostname}") {{ return 421; }}
 if ($http_host != "{authority}") {{ return 421; }}
 if ($request_uri != $uri) {{ return 403; }}
 if ($http_sec_fetch_site = cross-site) {{ return 403; }}
 set $write_origin "";
 if ($request_method = POST) {{ set $write_origin "write:$http_origin"; }}
 if ($write_origin = "write:https://{authority}") {{ set $write_origin ""; }}
 if ($write_origin != "") {{ return 403; }}
 add_header Content-Security-Policy "default-src 'self'; connect-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'" always;
 add_header Cache-Control "no-store" always;
 add_header X-Content-Type-Options nosniff always;
 add_header Referrer-Policy no-referrer always;
 proxy_pass_request_headers off;
 proxy_set_header Host "{authority}";
 proxy_set_header X-Forwarded-Proto https;
 proxy_set_header Content-Type $http_content_type;
 proxy_set_header Cookie $http_cookie;
 proxy_set_header Origin $http_origin;
 proxy_set_header Sec-Fetch-Site $http_sec_fetch_site;
 proxy_next_upstream off;
 location / {{ return 404; }}
"""
    for route, methods in ROUTES.items():
        text += f" location = {route} {{ if ($request_method !~ ^({methods})$) {{ return 405; }} proxy_pass http://127.0.0.1:19001{route}; }}\n"
    for f in sorted(files):
        paths = ["/admin/setup", "/login"] if f == "index.html" else ["/" + f]
        mime = {"html":"text/html","js":"application/javascript","css":"text/css","svg":"image/svg+xml"}[f.rsplit(".",1)[1]]
        for path in paths:
            text += f" location = {path} {{ if ($request_method != GET) {{ return 405; }} default_type {mime}; alias {release}/dashboard/{f}; }}\n"
    return text + " }\n}\n"


def render(rev, payload, out):
    require(re.fullmatch("[0-9a-f]{40}", rev) and rev != "0"*40)
    require(not payload.is_symlink() and not out.exists())
    files = assets(payload / "dashboard")
    inventory = {"api": digest(payload / "api"), **{"dashboard/"+k:v for k,v in files.items()}}
    pin = hashlib.sha256(json.dumps(inventory,sort_keys=True).encode()).hexdigest()
    release = f"{BASE}/releases/{rev}"
    profile = f"{CFG}/owner-review/{rev}/{pin}"
    host = f"owner-{rev[:14]}.superso.invalid"
    hard = HARD.replace("IPAddressAllow=localhost", "IPAddressAllow=127.0.0.1/32")
    hard = hard.replace("AF_UNIX AF_INET AF_INET6", "AF_UNIX AF_INET")
    require("IPAddressDeny=any\n" in hard and "IPAddressAllow=127.0.0.1/32\n" in hard)
    def service(role, port):
        return f"""[Unit]
Description=REVIEW ONLY owner-access {role} {rev}
RefuseManualStart=yes
AssertPathExists={profile}/approval-required
[Service]
ExecCondition=/usr/bin/false
User={UNIT}-{role}
RuntimeDirectory={UNIT}-{role}
WorkingDirectory=/run/{UNIT}-{role}
NetworkNamespacePath=/run/netns/{UNIT}-{rev[:14]}
SocketBindDeny=any
SocketBindAllow=ipv4:tcp:{port}
Restart=no
{hard}"""
    api = service("api",19001)+f"""EnvironmentFile={profile}/runtime.env
ExecStart=/usr/bin/env APP_ENV=staging SUPERSO_LIMITED_SERVICE=owner-access FUNCTIONS_CONTROL_PLANE_ENABLED=false FUNCTIONS_NATIVE_RUNTIME_ENABLED=false TRUSTED_PROXIES=127.0.0.1 DATABASE_EXPECTED_HOST=127.0.0.1 BIND_ADDRESS=127.0.0.1 PORT=19001 {release}/api --owner-access
"""
    web = service("edge",19443).replace("[Service]",f"After={UNIT}-api.service\nRequisite={UNIT}-api.service\n[Service]")
    web += f"LoadCredential=owner.conf:{profile}/owner.conf\n"
    for f in ("server.pem","server.key","client-ca.pem"):
        web += f"LoadCredential={f}:{profile}/tls/{f}\n"
    web += f"ExecStart=/usr/sbin/nginx -e stderr -p {RUN}/ -c {CRED}/owner.conf\n"
    output = {UNIT+"-api.service.review":api, UNIT+"-edge.service.review":web,
              "owner.conf.review":edge(release,host,files)}
    report = dict(revision=rev,deployable=False,profile="owner-access",host=host,
                  inventory=inventory, inventory_sha256=pin,
                  files={name:hashlib.sha256(data.encode()).hexdigest() for name,data in output.items()})
    out.mkdir(mode=0o700)
    for name,data in output.items():
        (out/name).write_text(data)
    (out/"review.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")


if __name__ == "__main__":
    os.umask(0o077)
    if len(sys.argv)!=4:
        raise SystemExit("render_profile.py REVISION PAYLOAD NEW_REVIEW_DIRECTORY")
    render(sys.argv[1],Path(sys.argv[2]),Path(sys.argv[3]))
