"""Offline, disposable Media suite. Only emits test names and outcomes."""
import json, os, secrets, socket, subprocess, tempfile, time
from pathlib import Path
from urllib.parse import quote

root = Path(__file__).resolve().parents[1] / "backend"
os.chdir(root)
env = {key: os.environ[key] for key in ("HOME", "PATH")}
env.update(MEDIA_TEST_CLIENTS="1",MEDIA_TEST_EDGE="1",LC_ALL="C",GOPROXY="off", GOTOOLCHAIN="local")
def run(*args):
    subprocess.run(args, env=env, check=True, stdout=subprocess.DEVNULL)

with tempfile.TemporaryDirectory(prefix="media-") as tmp:
    work = Path(tmp).resolve()
    env["TMPDIR"] = str(work)
    db = "prog_qa_media_migration_" + secrets.token_hex(16)
    sock = str(work / "socket")
    Path(sock).mkdir(mode=0o700)
    fixture = root / "internal/modules/media/tests/migration_upgrade_test.go"
    old = "/Users/abdullahi/Desktop/superso_live/.run/p10/socket"
    # Relocate the private socket in both the guard and its positive and
    # negative fixtures. All server-side identity assertions remain in force.
    source = fixture.read_text()
    assert source.count(old)==2 and source.count(quote(old,safe=""))==2
    target = work / "migration_upgrade_test.go"
    target.write_text(source.replace(old,sock).replace(quote(old,safe=""),quote(sock,safe="")))
    overlay = work / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(fixture): str(target)}}))
    run("initdb", "-D", work/"pg", "-U", "postgres", "-A", "trust")
    pg = ["pg_ctl","-D",work/"pg","-w"]
    try: run(*pg,"-l",work/"postgres.log","-o",f"-h '' -p 55510 -k {sock}","start")
    except subprocess.CalledProcessError:
        print((work/"postgres.log").read_text())
        raise
    server = None
    try:
        run("createdb","-h",sock,"-p","55510","-U","postgres",db)
        env["MEDIA_TEST_DATABASE_URL"]=f"postgres:///{db}?host={quote(sock,safe='')}&port=55510&user=postgres&sslmode=disable"
        with socket.socket() as s:
            s.bind(("127.0.0.1",0))
            port=s.getsockname()[1]
        address=f"127.0.0.1:{port}"
        user, password = secrets.token_hex(12), secrets.token_hex(24)
        server=subprocess.Popen(["minio","server","--address",address,work/"objects"],
            env=dict(env,MINIO_BROWSER="off",MINIO_ROOT_USER=user,MINIO_ROOT_PASSWORD=password,MINIO_UPDATE="off"),
            stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        for _ in range(100):
            if server.poll() is not None: raise RuntimeError("MinIO startup failed")
            with socket.socket() as s:
                if s.connect_ex(("127.0.0.1",port))==0: break
            time.sleep(.1)
        else: raise RuntimeError("MinIO timeout")
        env.update(S3_QUAL_ENDPOINT="http://"+address,S3_QUAL_ACCESS_KEY=user,S3_QUAL_SECRET_KEY=password)
        cmd=["go","test","-mod=readonly","-buildvcs=false","-count=1","-race","-json","-timeout","12m","-overlay="+str(overlay),"./internal/modules/media/...","./cmd/media-worker"]
        with subprocess.Popen(cmd,env=env,stdout=subprocess.PIPE,text=True) as proc:
            for line in proc.stdout:
                event=json.loads(line)
                if event["Action"] in ("pass","fail","skip"):
                    event.pop("Output",None)
                    print(json.dumps(event),flush=True)
                elif os.environ.get("MEDIA_PRIVATE_DIAGNOSTICS")=="1":
                    import sys
                    sys.stderr.write(line)
        raise SystemExit(proc.returncode)
    finally:
        if server:
            server.terminate()
            server.wait(timeout=15)
        run(*pg,"-m","fast","stop")
