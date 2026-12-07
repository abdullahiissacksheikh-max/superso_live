# Local authentication and isolation check. Reads local/.env.accounts; prints no secrets.
# Usage: python3 -I local/verify-auth.py   (both stages running)
import json, os, urllib.request, urllib.error
C = {l.split('=',1)[0]: l.split('=',1)[1].rstrip('\n') for l in open('local/.env.accounts') if '=' in l and not l.startswith('#')}
S = {'DEVELOPMENT': (8080, 5173, 'superso_session'), 'STAGING': (8081, 5174, 'superso_session_staging')}
fails = []
def check(label, got, want):
    print(f"{'PASS' if got == want else 'FAIL'} {label}: {got}")
    if got != want: fails.append(label)
def call(stage, path, method='GET', body=None, cookie=None, stagecookie=None):
    port, web, _ = S[stage]
    h = {'Content-Type': 'application/json', 'Origin': f'http://localhost:{web}'}
    if cookie: h['Cookie'] = cookie
    req = urllib.request.Request(f'http://localhost:{port}/api/v1{path}', data=body, headers=h, method=method)
    try:
        r = urllib.request.urlopen(req, timeout=90); return r.status, json.loads(r.read() or b'{}'), r.headers.get_all('Set-Cookie') or []
    except urllib.error.HTTPError as e: return e.code, {}, []
tokens = {}
for stage in S:
    other = 'STAGING' if stage == 'DEVELOPMENT' else 'DEVELOPMENT'
    check(f'{stage} unauthenticated me', call(stage, '/admin/me')[0], 401)
    for who in ('SUPER_ADMIN', 'DEVELOPER'):
        creds = {'email': C[f'{stage}_{who}_EMAIL'], 'password': C[f'{stage}_{who}_PASSWORD']}
        st, _, ck = call(stage, '/admin/login', 'POST', json.dumps(creds).encode())
        check(f'{stage} {who} login', st, 200)
        if st != 200: continue
        pair = ck[0].split(';')[0]; name, tok = pair.split('=', 1)
        check(f'{stage} {who} cookie name', name, S[stage][2])
        st, me, _ = call(stage, '/admin/me', cookie=pair)
        role = me.get('data', {}).get('role')
        check(f'{stage} {who} is super_admin', role == 'super_admin', who == 'SUPER_ADMIN')
        check(f'{stage} {who} developer-management API', call(stage, '/admin/developers/', cookie=pair)[0], 200 if who == 'SUPER_ADMIN' else 403)
        check(f'{stage} {who} projects API', call(stage, '/projects/', cookie=pair)[0], 200)
        for cname in (name, S[other][2]):
            check(f'{stage} {who} token refused by {other} as {cname}', call(other, '/admin/me', cookie=f'{cname}={tok}')[0], 401)
print('FAILURES', len(fails)); raise SystemExit(1 if fails else 0)
