"""Render review inputs only. No service, privilege or credential operations."""
import hashlib
from pathlib import Path
import re
import sys

BASE='/opt/superso-staging'
CFG='/etc/superso/staging'
DB='/etc/superso/db'
HOST='stage.superso.invalid'
HARD="""NoNewPrivileges=yes
PrivateTmp=yes
PrivateDevices=yes
ProtectSystem=strict
ProtectHome=yes
ProtectKernelTunables=yes
ProtectControlGroups=yes
CapabilityBoundingSet=
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
IPAddressDeny=any
IPAddressAllow=localhost
UMask=0077
MemoryMax=2G
TasksMax=256
TimeoutStopSec=45
"""

def render(out, rev, uid, *, native_pin=None):
    if native_pin is not None and (not isinstance(native_pin,str)
            or not re.fullmatch('[a-f0-9]{64}',native_pin) or native_pin == '0'*64):
        raise ValueError('invalid staging Functions profile pin')
    if not re.fullmatch('[a-f0-9]{40}',rev) or not 1 <= uid < 65534:
        raise ValueError('invalid release identity')
    out.mkdir(mode=0o700)
    def write(name,data):
        target=out/name
        target.parent.mkdir(parents=True,exist_ok=True)
        target.write_text(data)
    marker=f'ConditionPathExists={CFG}/approved-runtime\nConditionPathExists={CFG}/runtime-approved/{rev}\n'
    release=f'{BASE}/releases/{rev}'
    for op in ('plan','migrate'):
        # Private overlay permits reading only the selected approval without
        # opening the root-only staging directory to the DDL user on the host.
        approval=f'{CFG}/migration-approved/{rev}'
        unit='[Unit]\nAfter=postgresql@18-main.service\n'
        if op=='migrate':
            unit+=f'ConditionPathExists={approval}\n'
        unit+='[Service]\nType=oneshot\nUser=superso-stg-ddl\n'+HARD
        unit+=f'EnvironmentFile={DB}/staging.migration\nTimeoutStartSec=900\n'
        arg='-plan'
        if op=='migrate':
            unit+=f'TemporaryFileSystem={CFG}:ro,mode=0755\nBindReadOnlyPaths={approval}:{approval}\n'
            arg=f'-approval {approval}'
        unit+=f'ExecStart={release}/migrate -stage staging -revision {rev} -functions {arg}\n'
        write('superso-stg-'+op+'.service',unit)
    write('superso-stg-index.service',f"""[Unit]
After=postgresql@18-main.service
{marker}[Service]
User=superso-stg-index
Group=superso-stg-index
RuntimeDirectory=superso-stg-index
RuntimeDirectoryMode=0750
EnvironmentFile={DB}/staging.index
ExecStart={release}/index-worker -socket /run/superso-stg-index/index.sock -worker-role superso_stage_index -owner-role superso_stage_index_owner -api-role superso_stage_local -api-uid {uid}
Restart=on-failure
RestartSec=5
{HARD}""")
    for name in ('api','media'):
        exe='api' if name=='api' else 'media-worker'
        audience='runtime' if name=='api' else 'worker'
        unit='[Unit]\nAfter=postgresql@18-main.service\n'+marker
        if name=='api':
            unit+='After=superso-stg-index.service\nRequires=superso-stg-index.service\n'
            if native_pin is not None:
                # A request for the API must never start privileged roles.
                roles = ('superso-functions-authority@stg-physical.service '
                         'superso-functions-authority@stg-policy.service '
                         'superso-functions-artifact-gateway.service')
                unit+=f'After={roles}\nRequisite={roles}\n'
                unit+=f'AssertPathExists={CFG}/functions-approved/{rev}/{native_pin}\n'
        else:
            unit+=f'ConditionPathExists={CFG}/storage-approved/{rev}\n'
        unit+=f"""[Service]
User=superso-stg-{name}
WorkingDirectory=/var/lib/superso-stg-{name}
ReadWritePaths=/var/lib/superso-stg-{name}
EnvironmentFile={CFG}/{name}.env
EnvironmentFile={DB}/staging.{audience}
Restart=on-failure
RestartSec=5
{HARD}"""
        # Fixed invocation overrides any accidental stage or bind env setting.
        cmd='/usr/bin/env APP_ENV=staging FUNCTIONS_CONTROL_PLANE_ENABLED=true'
        if name=='api':
            unit+='SupplementaryGroups=superso-stg-index\n'
            cmd+=' SUPERSO_STORAGE_ENABLED=false'
            workers='management'
            if native_pin is not None:
                workers+=',infrastructure'
                unit+='SupplementaryGroups=superso-authority-client\nLimitCORE=0\n'
                # Preserve strict owner-only mode. An ACL grant on a systemd
                # credential can set group bits and cause ReadProfile to refuse it.
                root='/run/superso-stg-native'
                unit+=f'TemporaryFileSystem={root}:ro,mode=0755\n'
                unit+=f'BindReadOnlyPaths={CFG}/functions/{rev}/{native_pin}.profile:{root}/profile\n'
                cmd+=f' FUNCTIONS_NATIVE_RUNTIME_ENABLED=true FUNCTIONS_NATIVE_PROFILE_FILE={root}/profile'
                cmd+=f' FUNCTIONS_NATIVE_PROFILE_SHA256={native_pin}'
            cmd+=f' BIND_ADDRESS=127.0.0.1 PORT=18080 DATABASE_EXPECTED_HOST=127.0.0.1 SUPERSO_BACKGROUND_WORKERS={workers} SUPERSO_INDEX_WORKER_SOCKET=/run/superso-stg-index/index.sock'
        else:
            unit+=f'ExecStartPre={cmd} {release}/{exe} --check\n'
        unit+=f'ExecStart={cmd} {release}/{exe}\n'
        write('superso-stg-'+name+'.service',unit)
    write('superso-stg-probe.service',f"""[Unit]
{marker}[Service]
User=superso-stg-api
Type=oneshot
ExecStart=/usr/bin/python3 -I {release}/health.py
{HARD}""")
    write('superso-stg-probe.timer','[Unit]\n'+marker+'[Timer]\nOnActiveSec=20s\nOnUnitActiveSec=30s\nAccuracySec=1s\n[Install]\nWantedBy=timers.target\n')
    site=(Path(__file__).resolve().parents[1]/'production/api.superso.live.conf.example').read_text()
    if hashlib.sha256(site.encode()).hexdigest()!='8fce97585f037fddc918b1d5dbd0d8a16232afa0ce6ab8e7639a5de209101c07':
        raise ValueError('review changed ingress')
    # HTTPS only, no ACME listener or production fallback.
    site=site[:site.index('server {')]+site[site.index('server {\n    listen 443 ssl default_server;'):]
    site=site[:site.index('server {\n    listen 80;')]+site[site.index('server {\n    listen 443 ssl;'):]
    site=site.replace('listen 443','listen 127.0.0.1:18443')
    site=site.replace('/etc/letsencrypt/live/api.superso.live','/run/credentials/superso-stg-edge.service').replace('api.superso.live',HOST)
    site=site.replace('/opt/superso/current/frontend',release+'/dashboard').replace('127.0.0.1:8080','127.0.0.1:18080')
    site=site.replace(r'~^https://(www\.)?superso\.live$',r'~^https://stage\.superso\.invalid:18443$')
    site=site.replace('    index index.html;',"""    index index.html;
    ssl_client_certificate /run/credentials/superso-stg-edge.service/clients.pem;
    ssl_verify_client on;
    add_header Content-Security-Policy "default-src 'self'; connect-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'" always;
    location ~* ^/(api/|v1/|storage/|media/|ai/|payment/|stripe/|notifications/) { return 503; }""")
    # Exact locations take precedence over the default closed service gate.
    a=site.index('    location ~ ^/(health')
    b=site.index('    location = /__superso_body_limit', a)
    block=site[a:b]
    body=block[block.index('{'):].replace('{\n', '{\n        limit_except GET { deny all; }\n',1)
    body=body.replace('proxy_set_header Upgrade $http_upgrade;', 'proxy_set_header Upgrade "";').replace('proxy_set_header Connection $superso_connection_upgrade;', 'proxy_set_header Connection close;')
    site=site[:a]+site[b:]
    site=site.replace('    location ~* ^/', ''.join('    location = '+route+' '+body.replace('$superso_sdk_upstream_uri',route) for route in ('/health','/ready','/api/v1/admin/me'))+'    location ~* ^/')
    site='\n'.join(line for line in site.splitlines() if 'localhost:' not in line)+'\n'
    site=site[:site.index('    # Save the upstream target')]+site[site.index('    location = /__superso_body_limit'):]
    if site.count('listen 127.0.0.1:18443')!=2 or 'listen 80' in site:
        raise ValueError('unexpected listen')
    prefix='/run/superso-stg-edge'
    temp=''.join(f'{p}_temp_path {prefix}/{p};\n' for p in ('client_body','proxy','fastcgi','uwsgi','scgi'))
    write('stage.conf','daemon off; master_process off; error_log stderr crit; pid '+prefix+'/nginx.pid;\nevents { worker_connections 512; }\nhttp { access_log off; types { text/html html; application/javascript js; text/css css; image/svg+xml svg; }\n'+temp+site+'\n}\n')
    unit='[Unit]\nAfter=superso-stg-api.service\nRequires=superso-stg-api.service\n'+marker+'[Service]\nUser=superso-stg-edge\nRuntimeDirectory=superso-stg-edge\n'+HARD
    for name in ('clients.pem','privkey.pem','fullchain.pem'):
        unit+=f'LoadCredential={name}:{CFG}/tls/{name}\n'
    cmd='/usr/sbin/nginx -e stderr -p /run/superso-stg-edge/ -c /etc/superso/stage.conf'
    write('superso-stg-edge.service',unit+f'ExecStartPre={cmd} -t\nExecStart={cmd}\nRestart=on-failure\nRestartSec=5\n')
if __name__=='__main__':
    if len(sys.argv)!=4 and not (len(sys.argv)==6 and sys.argv[4]=='--native-functions'):
        raise SystemExit('usage: render.py OUT REVISION API_UID [--native-functions PROFILE_SHA256]')
    render(Path(sys.argv[1]),sys.argv[2],int(sys.argv[3]),native_pin=sys.argv[5] if len(sys.argv)==6 else None)
