import sys,unittest
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parent))
from unittest.mock import patch
import eligibility as gate
import health
import render
import tempfile

class Stage(unittest.TestCase):
    def setUp(self):
        self.args=('rc/platform-'+'a'*12,'b'*40,'1')
        branch,sha,_=self.args
        self.ref={'object':{'type':'commit','sha':sha}}
        repo={'full_name':gate.REPO}
        self.run=dict(id=1,run_attempt=1,head_branch=branch,head_sha=sha,head_repository=repo,repository=repo,event='push',path='.github/workflows/candidate-ci.yml',status='completed',conclusion='success')
        self.step=dict(name='Verify exact revision without provider access',conclusion='success')
        self.job=dict(id=97,head_sha=sha,run_id=1,run_attempt=1,conclusion='success',status='completed',steps=[self.step])
    def read(self,path):
        if path.startswith('git/'):return self.ref
        return self.run if path.endswith('/1') else dict(total_count=1,jobs=[self.job])
    def test_success_is_only_evidence(self):
        self.assertFalse(gate.check(*self.args,self.read)['authorized_to_deploy'])
    def test_switch_receipt_after_final_head_check(self):
        self.run['head_branch']='rc/platform-'+self.args[1][:12]
        args=['issue-switch',self.run['head_branch'],*self.args[1:]]
        events=[]
        def read(path):
            events.append(path)
            return self.read(path)
        with patch.object(gate.time,'time',side_effect=lambda: events.append('clock') or 219.8):
            receipt=gate.command(args,read)
        self.assertEqual(events[-2:],['git/ref/heads/'+args[1],'clock'])
        self.assertEqual(receipt,dict(revision=self.args[1],run=1,attempt=1,job=97,
                                      result='eligible',checked=219))
        for obj,key,value in [(self.run,'event','workflow_dispatch'),(self.run,'run_attempt',True),
                              (self.job,'id',0),(self.job,'run_id',True),(self.job,'run_attempt',1.0),
                              (self.job,'steps',[self.step,self.step])]:
            with patch.dict(obj,{key:value}),self.assertRaises(ValueError):
                gate.command(args,self.read)
        with self.assertRaises(ValueError):
            gate.command(['issue-switch',*self.args],self.read)

    def test_success_revoked_at_final_check(self):
        for change in (dict(status='in_progress'),dict(conclusion='failure'),dict(run_attempt=2),
                       dict(head_sha='e'*40),dict(event='workflow_dispatch')):
            def read(path):
                if path.endswith('/1'):
                    runs.append(1)
                    if len(runs)==2:
                        return {**self.run,**change}
                return self.read(path)
            runs=[]
            with self.assertRaises(ValueError):
                gate.check(*self.args,read)

    def test_closed(self):
        for obj,key,val in [(self.run,'head_sha','0'*40),(self.run,'event','pull_request'),(self.job,'run_attempt',0),(self.run,'conclusion','skipped'),(self.job,'conclusion','failure'),(self.step,'conclusion','skipped'),(self.ref['object'],'sha','0'*40)]:
            with patch.dict(obj,{key:val}),self.assertRaises(ValueError):
                gate.check(*self.args,self.read)
    def test_native_role_is_explicit_and_bound_to_approved_pin(self):
        revision=self.args[1]
        pin='1'*64
        with tempfile.TemporaryDirectory() as temp:
            default=Path(temp)/'default'
            native=Path(temp)/'native'
            render.render(default,revision,4502)
            render.render(native,revision,4502,native_pin=pin)
            name='superso-stg-api.service'
            for path in default.iterdir():
                if path.name!=name:
                    self.assertEqual(path.read_bytes(),(native/path.name).read_bytes())
            smoke=(default/name).read_text()
            self.assertIn('SUPERSO_BACKGROUND_WORKERS=management ',smoke)
            self.assertIn('SUPERSO_STORAGE_ENABLED=false',smoke)
            self.assertNotIn('FUNCTIONS_NATIVE_RUNTIME_ENABLED=true',smoke)
            unit=(native/name).read_text()
            for item in (
                'After=superso-stg-index.service', 'Requires=superso-stg-index.service',
                'ConditionPathExists=/etc/superso/staging/runtime-approved/'+revision,
                'AssertPathExists=/etc/superso/staging/functions-approved/'+revision+'/'+pin,
                'TemporaryFileSystem=/run/superso-stg-native:ro,mode=0755',
                'BindReadOnlyPaths=/etc/superso/staging/functions/'+revision+'/'+pin+'.profile:/run/superso-stg-native/profile',
                'SupplementaryGroups=superso-authority-client', 'SupplementaryGroups=superso-stg-index',
                'FUNCTIONS_NATIVE_RUNTIME_ENABLED=true ', 'FUNCTIONS_NATIVE_PROFILE_FILE=/run/superso-stg-native/profile ',
                'FUNCTIONS_NATIVE_PROFILE_SHA256='+pin+' ', 'BIND_ADDRESS=127.0.0.1 ',
                'SUPERSO_BACKGROUND_WORKERS=management,infrastructure ', 'IPAddressDeny=any',
                'IPAddressAllow=localhost', 'LimitCORE=0'):
                self.assertIn(item,unit)
            self.assertEqual(unit.count('ExecStart='),1)
            roles='superso-functions-authority@stg-physical.service superso-functions-authority@stg-policy.service superso-functions-artifact-gateway.service'
            for dependency in ('After=', 'Requisite='):
                self.assertIn(dependency+roles,unit.splitlines())
            for old in ('@physical.service', '@policy.service', 'sfn-stg-observers'):
                self.assertNotIn(old,unit)
            self.assertNotIn('Requires=superso-functions-',unit)
            for invalid in ('','0'*64,'F'*64,'1'*63,'1'*64+'\nUser=root',True):
                out=Path(temp)/'bad'
                with self.assertRaises(ValueError):
                    render.render(out,revision,4502,native_pin=invalid)
                self.assertFalse(out.exists())

    def test_strict_health(self):
        for status in (200,301,401,500,503):
            with patch.object(health.http.client,'HTTPConnection') as http:
                http.return_value.getresponse.return_value.status=status
                self.assertEqual(health.ready(),status==200)
if __name__=='__main__':unittest.main()
