"""Use actual isolated nginx and browser with disposable client certificates."""
import http.client,json,os,ssl,subprocess,sys,time
from pathlib import Path
root=Path(__file__).resolve().parents[2]
sys.path.insert(0,str(root/'deploy/production/owner'))
from edge import render, inventory

def exercise(w,cmd,env,api,profile,port,require):
    def issue(name):
        cmd('openssl','req','-new','-newkey','rsa:2048','-nodes','-subj','/CN='+name,
            '-keyout',name+'.key','-out',name+'.csr')
        (w/'extension').write_text('extendedKeyUsage='+('clientAuth' if name=='client' else 'serverAuth\nsubjectAltName=DNS:localhost'))
        cmd('openssl','x509','-req','-in',name+'.csr','-CA','ca.pem','-CAkey','ca.key','-CAcreateserial',
            '-days','1','-out',name+'.pem','-extfile','extension')
    cmd('openssl','req','-new','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN=Temporary fixture',
        '-addext','basicConstraints=critical,CA:TRUE','-keyout','ca.key','-out','ca.pem')
    issue('client')
    issue('server')
    home=root/'.run/owner/limited'
    files=inventory(home)
    for rejected,upstream in [(files[1:],'127.0.0.1:19081'),(files+['extra.js'],'127.0.0.1:19081'),
                              (files,'127.0.0.1:65536'),(files,'0.0.0.0:19081')]:
        try:render(rejected,home,w/'ca.pem',w/'server.pem',w/'server.key',upstream,local=port)
        except ValueError:continue
        raise RuntimeError('unsafe renderer input accepted')
    origin='https://localhost:'+str(port)
    conf=render(files,home,w/'ca.pem',w/'server.pem',w/'server.key','127.0.0.1:'+str(api),local=port)
    (w/'test.conf').write_text('daemon off; master_process off; pid nginx.pid; error_log /dev/null crit; events {} http {\n'+conf+'}\n')
    args=['nginx','-p',str(w)+'/', '-c',str(w/'test.conf'),'-e','/dev/null']
    cmd(*args,'-t')
    nginx=subprocess.Popen(args,cwd=w,env=env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    def request(path,expected,authenticated=False,method='GET',headers=None):
        ctx=ssl.create_default_context(cafile=str(w/'ca.pem'))
        if authenticated:ctx.load_cert_chain(w/'client.pem',w/'client.key')
        c=http.client.HTTPSConnection('localhost',port,context=ctx,timeout=4)
        try:
            c.request(method,path,headers=headers or {})
            response=c.getresponse()
            response.read()
            if response.status!=expected:print("Edge mismatch",path,response.status,expected)
            require(response.status==expected)
            if expected==200 and path.startswith('/api/'):
                require(response.getheader('X-Superso-Profile')=='owner-access')
        finally:c.close()
    try:
        for _ in range(50):
            require(nginx.poll() is None)
            try:request('/',200);break
            except ConnectionRefusedError:time.sleep(.1)
        request('/admin/setup',200)
        setup='/api/v1/admin/setup'
        request(setup,403)
        request(setup,403,False,'POST',{'Origin':origin})
        request(setup,403,True,'POST',{'Origin':'https://other.invalid'})
        request(setup,403,True,'POST')
        request(setup,200,True)
        request(setup+'?unexpected=1',403,True)
        for route in ['functions','storage','media','projects','payments','ai','notifications']:
            request('/api/v1/'+route,404,True)
        result=subprocess.run(['node',Path(__file__).with_name('limited.cjs')],cwd=w,env=env,capture_output=True,
                              input=json.dumps(dict(origin=origin,profile=profile)).encode(),timeout=85)
        if result.returncode:
            import re
            if re.fullmatch(rb'Failed step [a-z ]+\n',result.stdout):print(result.stdout.decode().strip())
            raise RuntimeError('limited browser')
        print('Nginx HTTPS, mTLS, route exclusions, limited UI setup, session, logout and closure passed',flush=True)
    finally:
        if nginx.poll() is None:nginx.terminate()
        nginx.wait(timeout=10)
