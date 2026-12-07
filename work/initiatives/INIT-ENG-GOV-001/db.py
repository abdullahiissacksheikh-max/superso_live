# Read-only SQL against a local stage, selected explicitly. Never prints connection details.
# python3 -I work/initiatives/INIT-ENG-GOV-001/db.py development|staging "SELECT ..."
import os, subprocess, sys
from urllib.parse import urlsplit, parse_qs
stage, sql = sys.argv[1], sys.argv[2]
path = {'development': 'backend/.env', 'staging': 'backend/.env.staging'}[stage]
d = {l.split('=', 1)[0]: l.split('=', 1)[1].strip().strip("'") for l in open(path) if '=' in l and not l.startswith('#')}
u = urlsplit(d['DATABASE_URL']); q = parse_qs(u.query)
env = {k: v for k, v in os.environ.items() if not k.startswith('PG')}
env.update(PGHOST=u.hostname, PGUSER=u.username, PGPASSWORD=u.password, PGDATABASE=u.path[1:],
           PGSSLMODE=q['sslmode'][0], PGCHANNELBINDING=q['channel_binding'][0], PGCONNECT_TIMEOUT='20')
r = subprocess.run(['psql', '-X', '-w', '-q', '-At', '-F', '|', '-v', 'ON_ERROR_STOP=1', '-c',
                    'BEGIN TRANSACTION READ ONLY; ' + sql + '; COMMIT;'], env=env, capture_output=True, text=True, timeout=120)
print(r.stdout.strip()); 
if r.returncode: print('ERROR', r.stderr.strip().splitlines()[0][:200]); sys.exit(1)
