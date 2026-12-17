"""Verify candidate CI or audit a protected switch. No deployment or authorization."""
import json
from pathlib import Path
import re
import subprocess
import sys
import time

sys.path.insert(0,str(Path(__file__).resolve().parent))
import ci_record

REPO='abdullahiissacksheikh-max/superso_live'


def api(path):
    result=subprocess.run(['gh','api','--hostname','github.com','repos/'+REPO+'/'+path],
                          capture_output=True,timeout=20)
    if result.returncode:
        raise RuntimeError('GitHub evidence unavailable')
    return ci_record.decode(result.stdout)


def require(value):
    if not value:
        raise ValueError('candidate CI incomplete or inconsistent')


def positive(text):
    require(re.fullmatch('[1-9][0-9]*',text))
    return int(text)


def evidence(branch,sha,run_id,read,*,switch):
    run_id=positive(run_id)
    require(re.fullmatch('rc/platform-[a-f0-9]{12}',branch) and re.fullmatch('[a-f0-9]{40}',sha))
    if switch:
        require(branch=='rc/platform-'+sha[:12])
    ref='git/ref/heads/'+branch
    path='actions/runs/'+str(run_id)

    def head():
        obj=read(ref)['object']
        require(obj['type']=='commit' and obj['sha']==sha)

    def complete():
        run=read(path)
        require(type(run['id']) is int and run['id']==run_id and run['head_branch']==branch
                and run['head_sha']==sha and run['head_repository']['full_name']==REPO
                and run['repository']['full_name']==REPO
                and run['event'] in (('push',) if switch else ('push','workflow_dispatch'))
                and run['path']=='.github/workflows/candidate-ci.yml'
                and run['status']=='completed' and run['conclusion']=='success'
                and type(run['run_attempt']) is int and run['run_attempt']>0)
        return run['run_attempt'],run['event']

    head()
    attempt,event=complete()
    jobs=read(path+'/jobs?filter=latest')
    require(type(jobs['total_count']) is int and jobs['total_count']==len(jobs['jobs'])==1)
    job=jobs['jobs'][0]
    require(all(type(job[key]) is int and job[key]>0 for key in ('id','run_id','run_attempt')))
    require(job['head_sha']==sha and job['run_id']==run_id and job['run_attempt']==attempt
            and job['conclusion']=='success' and job['status']=='completed')
    require([s['conclusion'] for s in job['steps']
             if s['name']=='Verify exact revision without provider access']==['success'])
    require(complete()==(attempt,event))
    head()
    checked=int(time.time())
    receipt=dict(revision=sha,run=run_id,job=job['id'],attempt=attempt,checked=checked,result='eligible')
    ci_record.check_ci(receipt,sha,run_id,checked)
    return receipt


def check(branch,sha,run_id,read=api):
    evidence(branch,sha,run_id,read,switch=False)
    return {'sha':sha,'run':run_id,'scope':'candidate CI only','authorized_to_deploy':False}


def audit_switch(sha,run,attempt,job,exit_status,sidecar,transcript,restore,outcome):
    require(exit_status=='0')
    raw=Path(sidecar).read_bytes()
    driver=Path(transcript).read_bytes().decode('utf-8')
    restored=Path(restore).read_bytes().decode('utf-8')
    result=Path(outcome).read_bytes().decode('utf-8')
    # No normalization of protected bytes, wall-clock substitution or separate preflight.
    elapsed=ci_record.audit(raw,driver,sha,positive(run),positive(attempt),positive(job),restored,result)
    return {**ci_record.decode(raw)['ci'],'result':'consistent','elapsed_seconds':elapsed,
            'scope':'offline switch evidence only','authorized_to_deploy':False}


def command(args,read=api):
    if len(args)==10 and args[0]=='audit-switch':
        return audit_switch(*args[1:])
    if len(args)==4 and args[0]=='issue-switch':
        return evidence(*args[1:],read,switch=True)
    if len(args)==3:
        return check(*args,read)
    raise ValueError('unexpected arguments')


if __name__=='__main__':
    try:
        print(json.dumps(command(sys.argv[1:])))
    except Exception:
        sys.exit('HOLD - trusted successful candidate CI evidence missing')
