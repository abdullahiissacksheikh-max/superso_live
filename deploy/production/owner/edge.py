"""Emit an apex server block for review. No privileged operations or deployment."""
import re
from pathlib import Path

ROUTES = {'admin/setup':'GET|POST','admin/login':'POST','admin/logout':'POST',
          'admin/me':'GET','session':'GET'}

def render(files, root, ca, cert, key, upstream, *, local=None):
    for value in (root, ca, cert, key):
        if not re.fullmatch(r'/[A-Za-z0-9._/-]+',str(value)) or '..' in str(value).split('/'):
            raise ValueError('unsafe path')
    if not re.fullmatch(r'127\.0\.0\.1:[1-9][0-9]{3,4}',upstream):
        raise ValueError('isolated loopback required')
    if int(upstream.split(':')[1])>65535:raise ValueError('invalid port')
    files=list(files)
    if len(files)!=3 or 'index.html' not in files or not all(
            any(re.fullmatch(r'assets/index-[A-Za-z0-9_-]{8}\.'+ext,x) for x in files)
            for ext in ('js','css')):
        raise ValueError('incomplete owner inventory')
    host='superso.live'
    listen='443'
    if local is not None:
        if type(local)!=int or not 1024<=local<=65535:raise ValueError('test port')
        host='localhost'
        listen='127.0.0.1:'+str(local)
    authority=host if local is None else host+':'+str(local)
    out=f'''limit_req_zone $binary_remote_addr zone=owner_auth:1m rate=10r/m;
server {{
 listen {listen} ssl;
 server_name {host};
 access_log off;
 error_log /dev/null crit;
 ssl_protocols TLSv1.2 TLSv1.3;
 ssl_certificate {cert};
 ssl_certificate_key {key};
 ssl_client_certificate {ca};
 ssl_verify_client optional;
 ssl_verify_depth 1;
 ssl_session_tickets off;
 ssl_session_cache off;
 client_max_body_size 16k;
 client_body_buffer_size 32k;
 if ($ssl_server_name != "{host}") {{ return 421; }}
 if ($http_host != "{authority}") {{ return 421; }}
 if ($request_uri != $uri) {{ return 403; }}
 set $write_origin "";
 if ($request_method = POST) {{ set $write_origin "write:$http_origin"; }}
 if ($write_origin = "write:https://{authority}") {{ set $write_origin ""; }}
 if ($write_origin != "") {{ return 403; }}
 add_header Content-Security-Policy "default-src 'self'; connect-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'; object-src 'none'" always;
 add_header Cache-Control "no-store" always;
 add_header X-Content-Type-Options nosniff always;
 add_header Referrer-Policy same-origin always;
 proxy_pass_request_headers off;
 proxy_set_header Host "{authority}";
 proxy_set_header X-Forwarded-Proto https;
 proxy_set_header Content-Type $http_content_type;
 proxy_set_header Cookie $http_cookie;
 proxy_set_header Origin $http_origin;
 proxy_set_header Referer $http_referer;
 proxy_set_header Sec-Fetch-Site $http_sec_fetch_site;
 proxy_next_upstream off;
 proxy_cache off;
 proxy_redirect off;
 limit_req_status 429;
 location / {{ return 404; }}
'''
    for route,methods in ROUTES.items():
        path='/api/v1/'+route
        limit='limit_req zone=owner_auth burst=8 nodelay;' if 'POST' in methods else ''
        out+=f''' location = {path} {{
  if ($ssl_client_verify != SUCCESS) {{ return 403; }}
  if ($http_sec_fetch_site = cross-site) {{ return 403; }}
  if ($request_method !~ ^({methods})$) {{ return 405; }}
  {limit}
  proxy_pass http://{upstream}{path};
 }}
'''
    for file in sorted(files):
        if not re.fullmatch(r'index\.html|assets/[A-Za-z0-9_-]+\.(?:js|css)|favicon\.svg', file):
            raise ValueError('unexpected asset')
        mime={'html':'text/html','js':'application/javascript','css':'text/css','svg':'image/svg+xml'}[file.split('.')[-1]]
        for url in (['/','/admin/setup','/login','/admin'] if file=='index.html' else ['/'+file]):
            out+=f' location = {url} {{ if ($request_method !~ ^(GET|HEAD)$) {{ return 405; }} default_type {mime}; root {root}; try_files /{file} =404; }}\n'
    return out+'}\n'

def inventory(folder):
    if folder.is_symlink() or not folder.is_dir():
        raise ValueError('unsafe directory')
    files=[]
    for item in folder.rglob('*'):
        if item.is_symlink():raise ValueError('unexpected link')
        if item==folder/'assets' and item.is_dir():continue
        if not item.is_file() or item.stat().st_nlink!=1 or not item.stat().st_size:
            raise ValueError('unsafe asset')
        files.append(item.relative_to(folder).as_posix())
    refs=re.findall(r'(?:src|href)="/([^"]+)"',(folder/'index.html').read_text())
    if sorted(refs)!=sorted(f for f in files if f!='index.html'):
        raise ValueError('owner asset mismatch')
    return files

if __name__=='__main__':
    import sys
    revision,folder=sys.argv[1:]
    if not re.fullmatch('[a-f0-9]{40}',revision):raise ValueError('revision')
    tls='/etc/letsencrypt/live/api.superso.live/'
    print(render(inventory(Path(folder)), '/opt/superso/limited/'+revision+'/public',
                 '/etc/superso/limited/owner-ca.pem',tls+'fullchain.pem',tls+'privkey.pem',
                 '127.0.0.1:19081'))
