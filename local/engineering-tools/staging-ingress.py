"""Disposable loopback proof of the proposed Superso ingress. Never reload a service."""
import hashlib
import http.client
import http.server
import json
import os
from pathlib import Path
import shutil
import socket
import ssl
import subprocess
import sys
import tempfile
import threading
from contextlib import ExitStack

HOST = 'api.superso.live'
IP = '127.0.0.1'
SITE = Path(__file__).resolve().parents[2] / 'deploy/production/api.superso.live.conf.example'


def require(ok, label):
    if not ok:
        raise RuntimeError(label)


class Fixture(http.server.HTTPServer):
    # HTTPServer.server_bind normally performs reverse DNS.
    def server_bind(self):
        socket.socket.bind(self.socket, self.server_address)
        self.server_address = self.socket.getsockname()
        self.server_name, self.server_port = self.server_address


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        valid = (self.headers.get('Host') == HOST and
                 self.headers.get('X-Forwarded-Proto') == 'https' and
                 self.headers.get('X-Forwarded-For') == IP and
                 self.headers.get('X-Real-IP') == IP and
                 'Forwarded' not in self.headers and 'X-Forwarded-Host' not in self.headers)
        self.send_response(200 if valid else 400)
        self.end_headers()
        self.wfile.write(('fixture:' + self.path).encode())


def request(port, path, tls=None):
    conn = http.client.HTTPConnection(IP, port, timeout=3)
    with socket.socket() as sock:
        sock.settimeout(3)
        sock.connect((IP, port))
        conn.sock = tls.wrap_socket(sock, server_hostname=HOST) if tls else sock
        try:
            conn.request('GET', path, headers={'Host': HOST, 'X-Forwarded-For': '192.0.2.3',
                                               'Forwarded': 'proto=http', 'X-Forwarded-Host': 'other.invalid'})
            response = conn.getresponse()
            return response.status, response.getheader('Location'), response.read(4096)
        finally:
            conn.close()


def run():
    require(os.geteuid() != 0 and len(sys.argv) == 1, 'run as non-root without arguments')
    nginx = shutil.which('nginx')
    openssl = shutil.which('openssl')
    require(nginx and openssl, 'nginx and openssl required')
    raw = SITE.read_bytes()
    digest = hashlib.sha256(raw).hexdigest()
    require(digest == '8fce97585f037fddc918b1d5dbd0d8a16232afa0ce6ab8e7639a5de209101c07', 'template changed, review isolated substitutions')
    with ExitStack() as stack:
        root = Path(stack.enter_context(tempfile.TemporaryDirectory(prefix='superso-ingress-', dir='/tmp')))
        env = dict(PATH='/usr/sbin:/usr/bin:/bin', HOME=str(root), TMPDIR=str(root), OPENSSL_CONF='/dev/null')
        assets = root/'assets'
        assets.mkdir()
        (assets/'index.html').write_text('dashboard-fixture')
        backend = stack.enter_context(Fixture((IP, 0), Handler))
        thread = threading.Thread(target=backend.serve_forever, daemon=True)
        thread.start()
        stack.callback(thread.join, 3)
        stack.callback(backend.shutdown)
        # Reserve both ports for the entire test. nginx inherits bound listeners
        # instead of racing other processes between port discovery and startup.
        sockets = []
        for _ in range(2):
            listener = stack.enter_context(socket.socket())
            listener.bind((IP, 0))
            listener.listen(32)
            listener.setblocking(False)
            sockets.append(listener)
        http, https = [s.getsockname()[1] for s in sockets]
        site = raw.decode().replace('listen 80', f'listen {IP}:{http}').replace('listen 443', f'listen {IP}:{https}')
        site = site.replace('127.0.0.1:8080', f'{IP}:{backend.server_port}')
        for old in ('/etc/letsencrypt/live/api.superso.live', '/opt/superso/current/frontend', '/var/www/superso-acme'):
            site = site.replace(old, str(root if old.startswith('/etc/') else assets))
        require(site.count('listen 127.0.0.1:') == 4 and '/etc/' not in site, 'isolated renderer')
        temps = ''.join(f'{name}_temp_path {root}/{name};\n' for name in ('client_body','proxy','fastcgi','uwsgi','scgi'))
        config = ('daemon off; master_process off; pid nginx.pid; error_log stderr crit;\n'
                  'events { worker_connections 64; }\nhttp { access_log off;\n' + temps + site + '\n}\n')
        (root/'nginx.conf').write_text(config)
        subprocess.run([openssl,'req','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN='+HOST,
                        '-addext','subjectAltName=DNS:'+HOST,'-keyout','privkey.pem','-out','fullchain.pem'],
                       check=True, cwd=root, env=env, capture_output=True, timeout=15)
        tls = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        tls.load_verify_locations(cafile=str(root/'fullchain.pem'))
        tls.minimum_version = ssl.TLSVersion.TLSv1_2
        args = [nginx,'-e','stderr','-p',str(root)+'/', '-c',str(root/'nginx.conf')]
        subprocess.run(args+['-t'], check=True, cwd=root, env=env, capture_output=True, timeout=10)
        fds = tuple(s.fileno() for s in sockets)
        env['NGINX'] = ''.join(str(fd)+';' for fd in fds)
        proc = subprocess.Popen(args, cwd=root, env=env, pass_fds=fds, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        try:
            status, location, _ = request(http, '/health?fixture=1')
            require(status == 308 and location == 'https://'+HOST+'/health?fixture=1', 'HTTPS redirect')
            for path, expected in [('/health','/health'), ('/ready','/ready'), ('/api/v1/check','/api/v1/check'),
                                   ('/v1/database/check','/v1/database/check'), ('/database/a%2Fb?q=a%2Bb','/v1/database/a%2Fb?q=a%2Bb')]:
                status, _, body = request(https, path, tls)
                require(status == 200 and body == ('fixture:'+expected).encode(), 'proxy route '+path)
            require(request(https, '/dashboard', tls)[2] == b'dashboard-fixture', 'dashboard fallback')
            with socket.socket() as probe:
                probe.settimeout(3)
                probe.connect((IP, https))
                try:
                    with tls.wrap_socket(probe, server_hostname='other.invalid'):
                        raise RuntimeError('unknown SNI accepted')
                except ssl.SSLCertVerificationError:
                    raise RuntimeError('unknown SNI reached certificate')
                except ssl.SSLError as err:
                    require('UNRECOGNIZED_NAME' in err.reason, 'unexpected TLS alert')
            require(proc.poll() is None, 'nginx exited unexpectedly')
        finally:
            if proc.poll() is None:
                proc.terminate()
            try:
                proc.wait(timeout=4)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()
                raise RuntimeError('nginx shutdown timed out')
    return dict(result='PASS', templateSHA256=digest, scope='private loopback, disposable TLS and fixture backend',
                checks=['nginx -t','redirect','TLS hostname','health','ready','management','v1','raw alias',
                        'forwarded headers','dashboard fallback','unknown SNI','cleanup'])


if __name__ == '__main__':
    try:
        print(json.dumps(run(),sort_keys=True))
    except Exception as exc:
        print(json.dumps(dict(result='FAIL', step=str(exc) if type(exc) is RuntimeError else type(exc).__name__)))
        sys.exit(1)
