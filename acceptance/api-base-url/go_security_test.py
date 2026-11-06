"""Test the repository Nginx template against disposable Go and PostgreSQL."""

import argparse
import base64
import hashlib
import http.client
import json
import os
from pathlib import Path
import secrets
import shutil
import socket
import ssl
import subprocess
import tempfile
import time

from proxy_test import render_nginx_config


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
ORIGIN = "https://superso.live"
FOREIGN_ORIGIN = "https://foreign.example.test"


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def exercise(port, cert, setup_code):
    context = ssl.create_default_context(cafile=str(cert))

    def call(path, method="GET", *, headers=None, body=None, expected):
        req_headers = dict(headers or {})
        if body is not None:
            body = json.dumps(body)
            req_headers["Content-Type"] = "application/json"
        connection = http.client.HTTPSConnection("localhost", port, context=context, timeout=10)
        try:
            connection.request(method, path, body=body, headers=req_headers)
            response = connection.getresponse()
            assert response.status == expected, f"{method} {path}: got {response.status}, expected {expected}"
            payload = response.read() if expected != 101 else b""
            data = json.loads(payload) if payload and response.headers.get_content_type() == "application/json" else payload
            return response.headers, data
        finally:
            connection.close()

    password = secrets.token_hex(24)
    owner = {"email": "alias-owner@example.test", "password": password}
    call("/api/v1/admin/setup", "POST", expected=201, body={
        **owner, "confirm_password": password, "setup_code": setup_code,
        "full_name": "Alias Owner", "username": "alias_owner", "phone": "+254700000009",
    })
    _, login = call("/api/v1/admin/login", "POST", body=owner, expected=200)
    owner_headers = {"Authorization": "Bearer " + login["data"]["token"]}
    call("/api/v1/admin/me", headers=owner_headers, expected=200)
    call("/api/v1/admin/me", expected=401)
    _, fallback = call("/admin/me", expected=200)
    assert fallback == b"disposable static fallback"

    developer = {"email": "alias-developer@example.test", "password": password}
    call("/api/v1/admin/developers", "POST", headers=owner_headers, expected=201, body={
        **developer, "confirm_password": password, "full_name": "Alias Developer",
        "username": "alias_developer", "phone": "+254700000010",
    })
    _, login = call("/api/v1/admin/login", "POST", body=developer, expected=200)
    developer_headers = {"Authorization": "Bearer " + login["data"]["token"]}

    def project(name):
        _, result = call("/api/v1/projects", "POST", headers=developer_headers, expected=201, body={
            "name": name, "environment": "development", "region": "africa",
            "color": "green", "timezone": "Africa/Nairobi",
        })
        return result["data"]["id"]

    def key(project_id, name, permissions, **restrictions):
        _, result = call(f"/api/v1/projects/{project_id}/api-keys", "POST",
                         headers=developer_headers, expected=201, body={
                             "name": name, "permissions": permissions, "expires_in": "never",
                             **restrictions,
                         })
        return {"X-API-Key": result["data"]["plain_key"]}

    project_a = project("Alias Project A")
    project_b = project("Alias Project B")
    key_a = key(project_a, "Writer", ["read", "write"])
    key_b = key(project_b, "Reader", ["read"])
    restricted = key(project_a, "Origin policy", ["read"], allowed_domains=[ORIGIN])
    blocked_ip = key(project_a, "Blocked IP", ["read"], allowed_ips=["192.0.2.20"])
    local_ip = key(project_a, "Local IP", ["read"], allowed_ips=["127.0.0.1", "::1"])
    create = {"name": "alias_private", "path": "alias_private"}
    call("/database/collections", "POST", headers=key_a, body=create, expected=201)
    _, session = call("/media/sessions", "POST", headers=key_a, expected=201,
                      body={"title": "Disposable alias session", "waiting_room": False})
    session_id = session["data"]["id"]
    call(f"/media/sessions/{session_id}/start", "POST", headers=key_a, expected=200)

    for base in ("", "/v1"):
        collection = base + "/database/collections/alias_private"
        _, allowed = call(collection, headers=key_a, expected=200)
        assert allowed["data"]["path"] == "alias_private"
        call(collection, headers=key_b, expected=404)
        call(collection, expected=401)
        call(collection, headers={"X-API-Key": "invalid-test-key"}, expected=401)
        call(collection, headers={**restricted, "Origin": FOREIGN_ORIGIN}, expected=403)
        call(collection, headers={**restricted, "Origin": ORIGIN}, expected=200)
        call(collection, headers=local_ip, expected=200)
        call(collection, headers={
            **blocked_ip, "X-Real-IP": "192.0.2.20", "X-Forwarded-For": "192.0.2.20",
        }, expected=403)
        call(base + "/database/collections", "POST", headers=key_b, body=create, expected=403)
        call(base + "/auth/me", headers=key_a, expected=401)
        call(base + "/auth/me", headers={**key_a, "Authorization": "Bearer invalid"}, expected=401)

        for origin in (ORIGIN, "https://www.superso.live", FOREIGN_ORIGIN):
            response, _ = call(collection, "OPTIONS", headers={
                "Origin": origin, "Access-Control-Request-Method": "GET",
                "Access-Control-Request-Headers": "authorization,x-api-key",
            }, expected=204)
            expected_origin = [] if origin == FOREIGN_ORIGIN else [origin]
            assert response.get_all("Access-Control-Allow-Origin", []) == expected_origin
        response, _ = call(collection, headers={"Origin": ORIGIN}, expected=401)
        assert response.get_all("Access-Control-Allow-Origin", []) == [ORIGIN]

        websocket = {
            "Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13",
            "Sec-WebSocket-Key": base64.b64encode(os.urandom(16)).decode(),
        }
        call(base + "/realtime", headers={**websocket, **key_a}, expected=101)
        call(base + "/media/signal", headers=websocket, expected=401)
        _, media = call(base + "/media/signal?session_id=invalid",
                        headers={**websocket, **key_a}, expected=400)
        assert media["error"]["code"] == "MEDIA_INVALID_REQUEST"
        call(base + f"/media/signal?session_id={session_id}&role=subscriber",
             headers={**websocket, **key_a}, expected=101)

    call("/v1/v1/payment/gateway", expected=404)
    call("/auth/not-a-route", expected=404)
    _, fallback = call("/authentication-other/me", expected=200)
    assert fallback == b"disposable static fallback"
    print("PASS real Go/PostgreSQL auth, scope, origin and IP rules, project isolation, CORS, "
          "Realtime and Media upgrades, Media guards, and canonical and rejected paths", flush=True)
    return key_a["X-API-Key"], session_id


def run_flutter(flutter, work, port, ws_port, cert, key, session_id):
    fixture = work / "flutter"
    fixture.mkdir()
    (fixture / "test").mkdir()
    shutil.copyfile(HERE / "flutter_sdk_test.dart", fixture / "test" / "flutter_sdk_test.dart")
    (fixture / "pubspec.yaml").write_text(
        "name: superso_alias_acceptance\n"
        "environment:\n  sdk: '>=3.3.0 <4.0.0'\n"
        "dependencies:\n  superso_flutter_sdk: 0.5.1\n"
        "dev_dependencies:\n  flutter_test:\n    sdk: flutter\n"
    )
    subprocess.run([flutter, "pub", "get", "--offline"], cwd=fixture, check=True)
    subprocess.run([flutter, "test", "--no-pub", "--reporter", "expanded"], cwd=fixture, check=True,
                   env={**os.environ, "SUPERSO_TEST_TLS_CERT": str(cert),
                        "SUPERSO_TEST_BASE": f"https://localhost:{port}",
                        "SUPERSO_TEST_WS_BASE": f"http://localhost:{ws_port}",
                        "SUPERSO_TEST_API_KEY": key, "SUPERSO_TEST_MEDIA_SESSION": session_id})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--nginx", default="nginx")
    parser.add_argument("--flutter", help="Run the additional pinned Flutter SDK fixture")
    args = parser.parse_args()
    nginx = shutil.which(args.nginx)
    if not nginx:
        parser.error("nginx executable required")

    db_name = "superso_alias_test_" + secrets.token_hex(8)
    pg_env = {name: value for name, value in os.environ.items() if not name.startswith("PG")}
    postgres = ["-h", "/tmp", "-p", "5432", db_name]
    setup_code = secrets.token_hex(32)
    with tempfile.TemporaryDirectory(prefix="superso-alias-go-") as folder:
        work = Path(folder)
        (work / "logs").mkdir()
        (work / "html").mkdir()
        (work / "html" / "index.html").write_bytes(b"disposable static fallback")
        cert = work / "cert.pem"
        subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
                        "-subj", "/CN=localhost", "-addext", "subjectAltName=DNS:localhost",
                        "-keyout", str(work / "key.pem"), "-out", str(cert)],
                       check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        subprocess.run(["go", "build", "-o", str(work / "api"), "./cmd/api"],
                       cwd=REPO / "backend", check=True)
        subprocess.run(["createdb", *postgres], env=pg_env, check=True)
        try:
            ports = set()
            while len(ports) < 4:
                ports.add(free_port())
            http_port, https_port, api_port, ws_port = ports
            config = render_nginx_config(work, http_port, https_port, api_port,
                                         plain_api_port=ws_port if args.flutter else None)
            cmd = [nginx, "-p", str(work) + "/", "-c", str(config)]
            subprocess.run([*cmd, "-t"], check=True)
            api_env = {
                "APP_ENV": "development", "PORT": str(api_port),
                "DATABASE_URL": f"postgres:///{db_name}?host=/tmp&port=5432",
                "JWT_SECRET": secrets.token_hex(32),
                "API_KEY_ENCRYPTION_KEY": base64.b64encode(os.urandom(32)).decode(),
                "SUPER_ADMIN_SETUP_SHA256": hashlib.sha256(setup_code.encode()).hexdigest(),
                "TRUSTED_PROXIES": "127.0.0.1", "TRUSTED_PROXY_HEADER": "X-Real-IP",
            }
            with subprocess.Popen([str(work / "api")], cwd=work, env=api_env, stdout=subprocess.DEVNULL,
                                  stderr=subprocess.DEVNULL) as api:
                try:
                    for _ in range(100):
                        if api.poll() is not None:
                            raise RuntimeError("disposable Go API exited during startup")
                        try:
                            with socket.create_connection(("127.0.0.1", api_port), timeout=1):
                                break
                        except OSError:
                            time.sleep(0.1)
                    else:
                        raise RuntimeError("disposable Go API did not start")
                    with subprocess.Popen(cmd) as proxy:
                        try:
                            for _ in range(50):
                                try:
                                    with socket.create_connection(("127.0.0.1", https_port), timeout=1):
                                        break
                                except OSError:
                                    time.sleep(0.1)
                            else:
                                raise RuntimeError("disposable TLS proxy did not start")
                            key_value, session_id = exercise(https_port, cert, setup_code)
                            if args.flutter:
                                run_flutter(args.flutter, work, https_port, ws_port, cert, key_value, session_id)
                        finally:
                            if proxy.poll() is None:
                                proxy.terminate()
                finally:
                    if api.poll() is None:
                        api.terminate()
        finally:
            subprocess.run(["dropdb", *postgres], env=pg_env, check=True)


if __name__ == "__main__":
    main()
