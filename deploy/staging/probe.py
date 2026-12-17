"""Exercise rendered edge against a real, owned Linux staging rehearsal."""
import hashlib,http.client,json,os,secrets,socket,ssl,subprocess,sys,tempfile,time
from pathlib import Path
from contextlib import ExitStack

host='stage.superso.invalid'
def require(ok,msg):
    if not ok:raise RuntimeError(msg)
def run():
    base=Path.cwd()
    revision=base.name
    require(os.getuid()!=0 and (base/'bin/REVISION').read_text().strip()==revision,'target')
    tool=Path(__file__).resolve().parent
    with ExitStack() as stack:
        tmp=Path(stack.enter_context(tempfile.TemporaryDirectory()))
        env=dict(PATH='/usr/sbin:/usr/bin:/bin',HOME=str(tmp),OPENSSL_CONF='/dev/null')
        def cmd(*args):
            subprocess.run(args,env=env,cwd=tmp,capture_output=True,check=True,timeout=20)
        for name in ['clients','fullchain']:
            cmd('openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN='+host,
                '-addext','subjectAltName=DNS:'+host,'-keyout',name+'.key','-out',name+'.pem')
        os.rename(tmp/'fullchain.key',tmp/'privkey.pem')
        app=stack.enter_context(subprocess.Popen([sys.executable,'-I',base/'source/local/engineering-tools/staging-linux.py',revision,'--wait'],cwd=base/'bin',env=dict(PATH='/usr/lib/postgresql/18/bin:/usr/bin:/bin',HOME=str(tmp),LANG='C.UTF-8'),stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True))
        app.stdin.write(secrets.token_hex(20)+'-A9\n')
        app.stdin.flush()
        port=json.loads(app.stdout.readline())['ready']
        def finish():
            app.stdin.write('finish\n')
            app.stdin.flush()
            require(json.loads(app.stdout.readline())['complete'] and app.wait(60)==0,'database cleanup')
        stack.callback(finish)
        sock=stack.enter_context(socket.socket())
        sock.bind(('127.0.0.1',0))
        sock.listen(32)
        sock.setblocking(False)
        edge=sock.getsockname()[1]
        template=(tool/'stage.conf').read_text()
        original=hashlib.sha256(template.encode()).hexdigest()
        assets=tool/'dashboard'
        config=template.replace('/run/credentials/superso-stg-edge.service',str(tmp)).replace('/run/superso-stg-edge',str(tmp)).replace('/opt/superso-staging/releases/'+revision+'/dashboard',str(assets)).replace('127.0.0.1:18080','127.0.0.1:'+str(port)).replace('127.0.0.1:18443','127.0.0.1:'+str(edge))
        require(config.count('listen 127.0.0.1:'+str(edge))==2 and '/etc/' not in config,'isolation')
        (tmp/'edge.conf').write_text(config)
        args=['nginx','-e','stderr','-p',str(tmp)+'/', '-c',str(tmp/'edge.conf')]
        cmd(*args,'-t')
        with subprocess.Popen(args,env=dict(env,NGINX=str(sock.fileno())+';'),cwd=tmp,pass_fds=(sock.fileno(),),stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL) as proxy:
            try:
                def request(path,client=True,method="GET"):
                    ctx=ssl.create_default_context(cafile=str(tmp/'fullchain.pem'))
                    if client:ctx.load_cert_chain(tmp/'clients.pem',tmp/'clients.key')
                    with socket.create_connection(('127.0.0.1',edge),timeout=6) as s:
                        c=http.client.HTTPConnection('127.0.0.1',edge)
                        c.sock=ctx.wrap_socket(s,server_hostname=host)
                        try:
                            c.request(method,path,headers={'Host':host})
                            r=c.getresponse()
                            return r.status,r.read()
                        finally:c.close()
                require(request('/health',False)[0]==400,'missing client cert')
                require(request('/health',method='POST')[0]==403,'method refusal')
                for route,expected in [('/health',200),('/ready',200),('/api/v1/admin/me',401),('/v1/storage/test',503),('/v1/ai/test',503),('/api/v1/projects',503)]:
                    require(request(route)[0]==expected,route)
                require(request('/dashboard')[1]==(assets/'index.html').read_bytes(),'dashboard')
                for f in assets.rglob('*'):
                    if f.is_file():require(request('/'+f.relative_to(assets).as_posix())[1]==f.read_bytes(),'asset')
            finally:
                proxy.terminate()
                proxy.wait(5)
    print(json.dumps(dict(revision=revision,config=original,mtls=True,protected_routes=True,assets=sum(p.is_file() for p in assets.rglob('*')),cleanup=True)))
if __name__=='__main__':run()
