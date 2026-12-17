"""Fail-closed GitHub evidence check for the read-only RC lane. No billing or settings changes."""
import json,re,subprocess,sys
REPO="abdullahiissacksheikh-max/superso_live"
def api(path):
    result=subprocess.run(['gh','api','repos/'+REPO+'/'+path],capture_output=True,timeout=20)
    if result.returncode:raise RuntimeError('GitHub evidence unavailable')
    return json.loads(result.stdout)
def require(value):
    if not value:raise ValueError('candidate CI incomplete or inconsistent')
def check(branch,sha,run_id,read=api):
    require(re.fullmatch('rc/platform-[a-f0-9]{12}',branch) and re.fullmatch('[a-f0-9]{40}',sha) and re.fullmatch('[0-9]+',run_id))
    current=read('git/ref/heads/'+branch)
    require(current['object']['type']=='commit' and current['object']['sha']==sha)
    path='actions/runs/'+run_id
    run=read(path)
    require(str(run['id'])==run_id and run['head_branch']==branch and run['head_sha']==sha
            and run['head_repository']['full_name']==REPO and run['repository']['full_name']==REPO
            and run['event'] in ('push','workflow_dispatch') and run['path']=='.github/workflows/candidate-ci.yml'
            and run['status']=='completed' and run['conclusion']=='success')
    jobs=read(path+'/jobs?filter=latest')
    require(jobs['total_count']==len(jobs['jobs'])==1)
    job=jobs['jobs'][0]
    require(job['head_sha']==sha and job['run_id']==run['id'] and job['run_attempt']==run['run_attempt']
            and job['conclusion']=='success' and job['status']=='completed')
    require([s['conclusion'] for s in job['steps'] if s['name']=='Verify exact revision without provider access']==['success'])
    require(read(path)['run_attempt']==run['run_attempt'] and read('git/ref/heads/'+branch)['object']['sha']==sha)
    return {'sha':sha,'run':run_id,'scope':'candidate CI only','authorized_to_deploy':False}
if __name__=='__main__':
    try:print(json.dumps(check(*sys.argv[1:])))
    except Exception:sys.exit('HOLD - trusted successful candidate CI evidence missing')
