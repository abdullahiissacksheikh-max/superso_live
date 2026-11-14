#!/usr/bin/env python3
"""Real loopback Nginx and the JS SDK, with an isolated mock HTTP/WS upstream."""

import argparse
import base64
import hashlib
import http.client
import json
import os
from pathlib import Path
import shutil
import socket
import ssl
import subprocess
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
HOST = "https://superso.live"
FIXTURE_KEY = "fixture-all"
FIXTURE_TOKEN = "Bearer fixture-token"
SPA = b"original static fallback"


def render_nginx_config(work, http_port, https_port, upstream_port, *, static_root=None,
                        plain_api_port=None):
    """Bind the repository template to loopback with disposable certs and ports."""
    source = (REPO / "deploy/production/api.superso.live.conf.example").read_text()
    substitutions = {
        "listen 80": f"listen 127.0.0.1:{http_port}",
        "listen 443": f"listen 127.0.0.1:{https_port}",
        "server_name api.superso.live;": "server_name api.superso.live localhost;",
        "/etc/letsencrypt/live/api.superso.live/fullchain.pem": f'"{work / "cert.pem"}"',
        "/etc/letsencrypt/live/api.superso.live/privkey.pem": f'"{work / "key.pem"}"',
        "/opt/superso/current/frontend": f'"{static_root or work / "html"}"',
        "http://127.0.0.1:8080": f"http://127.0.0.1:{upstream_port}",
    }
    for original, replacement in substitutions.items():
        assert original in source, f"Test template anchor missing: {original}"
        source = source.replace(original, replacement)
    if plain_api_port is not None:
        # Flutter's native WebSocket uses platform trust for WSS. Add a
        # test-only WS listener on the same server to exercise SDK upgrades.
        anchor = f"listen 127.0.0.1:{https_port} ssl;\n    server_name api.superso.live localhost;"
        assert source.count(anchor) == 1
        source = source.replace(anchor, f"listen 127.0.0.1:{plain_api_port};\n    {anchor}")
    config = work / "nginx.conf"
    config.write_text(
        "daemon off;\nworker_processes 1;\npid nginx.pid;\nerror_log stderr;\n"
        "events {}\nhttp {\n" + source + "\n}\n"
    )
    return config


HTTP_ROUTES = {
    ("GET", "/health"),
    ("GET", "/ready"),
    ("GET", "/api/v1/admin/me"),
    ("POST", "/api/v1/admin/website-settings/assets"),
    ("GET", "/v1/auth/me"),
    ("GET", "/v1/auth/google/callback"),
    ("POST", "/v1/auth/email/login"),
    ("GET", "/v1/users"),
    ("GET", "/v1/database/collections"),
    ("GET", "/v1/database/collections/rooms%2Fgroup%3D1%3Factive%20now"),
    ("POST", "/v1/database/collections"),
    ("PUT", "/v1/database/items/fixture-id"),
    ("PATCH", "/v1/database/collections/items"),
    ("DELETE", "/v1/database/collections/items"),
    ("GET", "/v1/media/sessions"),
    ("POST", "/v1/storage/files/upload"),
    ("GET", "/v1/storage/files/download"),
    ("POST", "/v1/notifications/send"),
    ("GET", "/v1/payment/gateway"),
    ("POST", "/v1/stripe/checkout-sessions"),
    ("POST", "/v1/ai/chat"),
}
WS_ROUTES = {"/v1/realtime", "/v1/media/signal"}


class Upstream(BaseHTTPRequestHandler):
    """A fixture with deliberate denies. Production policy lives in Go."""

    def log_message(self, *_):
        pass

    def respond(self, status, data):
        body = b"" if status == 204 else json.dumps(data).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Vary", "Origin")
        if self.headers.get("Origin") == HOST:
            self.send_header("Access-Control-Allow-Origin", HOST)
            self.send_header("Access-Control-Allow-Credentials", "true")
            if self.command == "OPTIONS":
                self.send_header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-API-Key")
                self.send_header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        self.end_headers()
        if body:
            self.wfile.write(body)

    def record(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", "0")))
        record = self.command, self.path, dict(self.headers.items()), body
        self.server.records.append(record)
        return urlsplit(self.path)

    def route(self):
        url = self.record()
        path, method = url.path, self.command
        if method == "OPTIONS":
            return self.respond(204, {})
        if path == "/v1/database/upstream-failure":
            return  # Close without sending an HTTP response so Nginx emits 502.
        if path == "/v1/database/rate-limit":
            return self.respond(429, {"error": "fixture rate limit reached"})
        if path in WS_ROUTES and method == "GET":
            return self.upgrade(url)
        if (method, path) not in HTTP_ROUTES:
            return self.respond(404, {"error": "fixture route missing"})

        if path in {"/v1/auth/me", "/api/v1/admin/me"} and self.headers.get("Authorization") != FIXTURE_TOKEN:
            return self.respond(401, {"error": "fixture token missing or invalid"})
        if path.startswith("/v1/") and self.headers.get("X-API-Key") not in {FIXTURE_KEY, "fixture-read"}:
            return self.respond(401, {"error": "fixture key missing or invalid"})
        if method != "GET" and self.headers.get("X-API-Key") == "fixture-read":
            return self.respond(403, {"error": "fixture scope denied"})
        if path.endswith("/files/download") and parse_qs(url.query).get("token") != ["signed+fixture"]:
            return self.respond(403, {"error": "fixture signed token missing"})
        if path == "/v1/auth/google/callback" and url.query == "redirect=upstream":
            self.send_response(302)
            self.send_header("Location", f"http://127.0.0.1:{self.server.server_port}/v1/auth/me")
            self.end_headers()
            return

        data = [] if path.endswith(("/collections", "/sessions")) and method == "GET" else {}
        if path == "/v1/ai/chat":
            data = {"message": {"role": "assistant", "content": "fixture"}}
        return self.respond(200, {"success": True, "data": data})

    def upgrade(self, url):
        if self.headers.get("Upgrade", "").lower() != "websocket":
            return self.respond(426, {"error": "fixture upgrade required"})
        query = parse_qs(url.query)
        if query.get("api_key") != [FIXTURE_KEY] or query.get("token") != ["fixture-token"]:
            return self.respond(401, {"error": "fixture socket credentials denied"})
        accept = hashlib.sha1(
            (self.headers["Sec-WebSocket-Key"] + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11").encode()
        ).digest()
        self.send_response(101)
        self.send_header("Upgrade", "websocket")
        self.send_header("Connection", "Upgrade")
        self.send_header("Sec-WebSocket-Accept", base64.b64encode(accept).decode())
        self.end_headers()
        if url.path == "/v1/realtime":
            frame = b'{"type":"connected"}'
            self.wfile.write(bytes([0x81, len(frame)]) + frame)
        self.connection.settimeout(5)
        try:
            if self.rfile.read(2):
                self.wfile.write(b"\x88\x00")
        except (OSError, TimeoutError):
            pass

    do_GET = do_POST = do_PUT = do_PATCH = do_DELETE = do_OPTIONS = route


def unused_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def check_proxy(port, context, upstream):
    def request(path, *, method="GET", body=None, headers=None):
        connection = http.client.HTTPSConnection("localhost", port, context=context, timeout=5)
        try:
            connection.request(method, path, body=body, headers=headers or {})
            response = connection.getresponse()
            return response.status, response.getheaders(), response.read()
        finally:
            connection.close()

    def header_values(headers, name):
        return [value for key, value in headers if key.lower() == name]

    def assert_cors(headers, expected_origins):
        assert header_values(headers, "access-control-allow-origin") == expected_origins
        assert header_values(headers, "access-control-allow-credentials") == (["true"] if expected_origins else [])
        assert header_values(headers, "vary") == ["Origin"]

    auth = {"Authorization": FIXTURE_TOKEN, "X-API-Key": FIXTURE_KEY}
    asset_path = "/api/v1/admin/website-settings/assets"
    asset_headers = {**auth, "Origin": HOST, "Content-Type": "multipart/form-data; boundary=fixture"}
    asset_body = (b'--fixture\r\nContent-Disposition: form-data; name="file"; filename="image.png"\r\n\r\n'
                  + b'x' * (2 * 1024 * 1024) + b'\r\n--fixture--\r\n')
    assert request(asset_path, method="POST", body=asset_body, headers=asset_headers)[0] == 200
    wire_method, wire_path, wire_headers, wire_body = upstream.records[-1]
    assert (wire_method, wire_path, wire_body) == ("POST", asset_path, asset_body)
    assert wire_headers["Authorization"] == FIXTURE_TOKEN
    for origin, expected in ((HOST, [HOST]), ("https://unapproved.invalid", [])):
        status, headers, body = request(asset_path, method="POST", body=b'x' * (4 * 1024 * 1024 + 1),
                                     headers={**asset_headers, "Origin": origin})
        assert status == 413
        assert json.loads(body)["error"]["code"] == "REQUEST_BODY_TOO_LARGE"
        assert_cors(headers, expected)

    json_body = b'{"message":"forward body exactly"}'
    multipart = b"--fixture\r\nContent-Disposition: form-data; name=\"file\"; filename=\"probe.txt\"\r\n\r\nfile bytes\r\n--fixture--\r\n"
    cases = [
        ("GET", "/auth/me?value=one%2Btwo&value=three%20four&empty=", None, {}),
        ("GET", "/auth/google/callback?state=fixture%2Bstate&code=fixture", None, {}),
        ("GET", "/users", None, {}),
        ("GET", "/database/collections/rooms%2Fgroup%3D1%3Factive%20now?key=one%2Btwo&key=%2F", None, {}),
        ("POST", "/database/collections", json_body, {"Content-Type": "application/json"}),
        ("PUT", "/database/items/fixture-id", json_body, {"Content-Type": "application/json"}),
        ("PATCH", "/database/collections/items", json_body, {"Content-Type": "application/json"}),
        ("DELETE", "/database/collections/items", None, {}),
        ("GET", "/media/sessions", None, {}),
        ("POST", "/storage/files/upload", multipart, {"Content-Type": "multipart/form-data; boundary=fixture"}),
        ("GET", "/storage/files/download?token=signed%2Bfixture", None, {}),
        ("POST", "/notifications/send", json_body, {"Content-Type": "application/json"}),
        ("GET", "/payment/gateway?gateway=waafipay", None, {}),
        ("POST", "/stripe/checkout-sessions", json_body, {"Content-Type": "application/json"}),
        ("POST", "/ai/chat", json_body, {"Content-Type": "application/json"}),
    ]
    for method, alias, body, extra_headers in cases:
        headers = {
            **auth, **extra_headers,
            "X-Real-IP": "192.0.2.9", "X-Forwarded-For": "192.0.2.9",
            "X-Forwarded-Proto": "http", "Forwarded": "for=192.0.2.9", "Cookie": "test=fixture",
        }
        for path in (alias, "/v1" + alias):
            status, response_headers, _ = request(path, method=method, body=body, headers=headers)
            assert status == 200, (method, path, status)
            assert not header_values(response_headers, "location")
            wire_method, wire_path, wire_headers, wire_body = upstream.records[-1]
            assert (wire_method, wire_path, wire_body) == (method, "/v1" + alias, body or b"")
            forwarded = {key.lower(): value for key, value in wire_headers.items()}
            assert forwarded["host"] == "localhost"
            assert forwarded["authorization"] == FIXTURE_TOKEN
            assert forwarded["x-api-key"] == FIXTURE_KEY
            assert forwarded["cookie"] == "test=fixture"
            assert forwarded["x-real-ip"] == forwarded["x-forwarded-for"] == "127.0.0.1"
            assert forwarded["x-forwarded-proto"] == "https" and "forwarded" not in forwarded
            for name, value in extra_headers.items():
                assert forwarded[name.lower()] == value

    for prefix in ("", "/v1"):
        status, headers, _ = request(prefix + "/auth/google/callback?redirect=upstream", headers=auth)
        assert status == 302
        assert header_values(headers, "location") == [f"https://localhost:{port}/v1/auth/me"]
        for path, headers, want in (
            ("/auth/me", {"X-API-Key": FIXTURE_KEY}, 401),
            ("/users", {}, 401),
            ("/users", {"X-API-Key": "fixture-invalid"}, 401),
        ):
            assert request(prefix + path, headers=headers)[0] == want
        assert request(prefix + "/database/collections", method="POST", headers={"X-API-Key": "fixture-read"})[0] == 403
        assert request(prefix + "/auth/unknown-child", headers=auth)[0] == 404
        assert upstream.records[-1][1] == "/v1/auth/unknown-child"
        for origin, expected in ((HOST, [HOST]), ("https://unapproved.invalid", [])):
            for method, expected_status in (("OPTIONS", 204), ("GET", 401)):
                status, headers, _ = request(
                    prefix + "/users", method=method,
                    headers={
                        "Origin": origin,
                        "Access-Control-Request-Method": "GET",
                        "Access-Control-Request-Headers": "authorization,x-api-key",
                    },
                )
                assert status == expected_status
                assert_cors(headers, expected)
                if method == "OPTIONS":
                    assert header_values(headers, "access-control-allow-headers") == (
                        ["Authorization, Content-Type, X-API-Key"] if expected else []
                    )
                    assert header_values(headers, "access-control-allow-methods") == (
                        ["GET, POST, PUT, PATCH, DELETE, OPTIONS"] if expected else []
                    )
        for origin, expected in ((HOST, [HOST]), ("https://unapproved.invalid", [])):
            before = len(upstream.records)
            status, headers, _ = request(
                prefix + "/storage/files/upload", method="POST",
                body=b"x" * (4 * 1024 * 1024 + 1), headers={"Origin": origin},
            )
            assert status == 413
            assert len(upstream.records) == before
            assert_cors(headers, expected)
            assert header_values(headers, "cache-control") == ["no-store"]
            status, headers, _ = request(prefix + "/database/upstream-failure", headers={"Origin": origin})
            assert status == 502
            assert_cors(headers, expected)
            assert header_values(headers, "cache-control") == ["no-store"]
            status, headers, body = request(prefix + "/database/rate-limit", headers={"Origin": origin})
            assert status == 429 and json.loads(body) == {"error": "fixture rate limit reached"}
            assert_cors(headers, expected)

    for path in ("/health", "/ready", "/api/v1/admin/me", "/v1/v1/payment/gateway", "/v1/v1/stripe/checkout-sessions"):
        assert request(path, headers=auth)[0] == (404 if path.startswith("/v1/v1/") else 200)
        assert upstream.records[-1][1] == path
    assert request("/api/v1/admin/me")[0] == 401
    before = len(upstream.records)
    for path in (
        "/", "/unknown", "/authentication-other/login", "/authentic", "/media-extra/signal",
        "/v10/users", "/api/v10/admin/me", "/other/../auth/x", "/auth%2Femail/login",
        "/auth/../media/signal",
    ):
        status, _, body = request(path)
        assert status == 200 and body == SPA, f"existing static fallback changed for {path}"
    assert len(upstream.records) == before
    print("PASS real TLS Nginx and mock upstream: routing, methods, bodies, queries, headers, denials, CORS, edge errors, and static fallback")


def check_sdk(port, work, upstream):
    offset = len(upstream.records)
    subprocess.run(
        ["node", "--dns-result-order=ipv4first", str(HERE / "javascript_sdk.mjs"), f"https://localhost:{port}"],
        env={**os.environ, "NODE_EXTRA_CA_CERTS": str(work / "cert.pem")},
        check=True, timeout=35,
    )
    expected = [
        ("POST", "/v1/auth/email/login"),
        ("GET", "/v1/database/collections"),
        ("GET", "/v1/realtime"),
        ("GET", "/v1/media/signal"),
        ("POST", "/v1/storage/files/upload"),
        ("POST", "/v1/notifications/send"),
        ("POST", "/v1/ai/chat"),
    ]
    records = upstream.records[offset:]
    for index in range(4):
        block = records[index * 9 : (index + 1) * 9]
        payments = (
            [("GET", "/v1/payment/gateway"), ("POST", "/v1/stripe/checkout-sessions")]
            if index < 2
            else [("GET", "/v1/v1/payment/gateway"), ("POST", "/v1/v1/stripe/checkout-sessions")]
        )
        assert [(method, urlsplit(path).path) for method, path, _, _ in block] == expected + payments
        assert parse_qs(urlsplit(block[1][1]).query) == {"parent_path": ["items/id"]}
        for _, _, headers, _ in block[2:4]:
            headers = {key.lower(): value.lower() for key, value in headers.items()}
            assert headers.get("upgrade") == "websocket" and headers.get("connection") == "upgrade"
        assert parse_qs(urlsplit(block[3][1]).query)["session_id"] == ["fixture-session"]
        assert b'name="file"; filename="fixture.txt"' in block[4][3]
        assert b'name="bucket_id"' in block[4][3]
    assert len(records) == 36
    print("PASS JavaScript SDK v0.5.1 via real Nginx and mock upstream: all eight domains, four base forms, WebSockets, and legacy payment exception")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--nginx", default=shutil.which("nginx"), help="path to the Nginx binary")
    args = parser.parse_args()
    if not args.nginx:
        parser.error("Nginx is unavailable. Supply --nginx /absolute/path/to/nginx.")

    with tempfile.TemporaryDirectory(prefix="superso-api-base-url-") as directory:
        work = Path(directory)
        (work / "logs").mkdir()
        (work / "html").mkdir()
        (work / "html" / "index.html").write_bytes(SPA)
        subprocess.run([
            "openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
            "-subj", "/CN=localhost", "-addext", "subjectAltName=DNS:localhost",
            "-keyout", str(work / "key.pem"), "-out", str(work / "cert.pem"),
        ], check=True, capture_output=True)
        context = ssl.create_default_context(cafile=work / "cert.pem")
        http_port, https_port = unused_port(), unused_port()
        while https_port == http_port:
            https_port = unused_port()
        with ThreadingHTTPServer(("127.0.0.1", 0), Upstream) as upstream:
            upstream.records = []
            thread = threading.Thread(target=upstream.serve_forever, daemon=True)
            thread.start()
            config = render_nginx_config(work, http_port, https_port, upstream.server_port)
            command = [args.nginx, "-p", f"{work}/", "-c", str(config)]
            subprocess.run([*command, "-t"], check=True)
            try:
                with subprocess.Popen(command) as nginx:
                    try:
                        for _ in range(50):
                            if nginx.poll() is not None:
                                raise RuntimeError("Isolated Nginx exited before listening")
                            try:
                                with socket.create_connection(("127.0.0.1", https_port), timeout=0.25):
                                    break
                            except OSError:
                                time.sleep(0.1)
                        else:
                            raise RuntimeError("Isolated Nginx never started listening")
                        check_proxy(https_port, context, upstream)
                        check_sdk(https_port, work, upstream)
                    finally:
                        nginx.terminate()
                        nginx.wait(timeout=10)
            finally:
                upstream.shutdown()
                thread.join(timeout=5)


if __name__ == "__main__":
    main()
