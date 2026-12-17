import sys,unittest
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parent))
from unittest.mock import patch
import eligibility as gate
import health

class Stage(unittest.TestCase):
    def setUp(self):
        self.args=('rc/platform-'+'a'*12,'b'*40,'1')
        branch,sha,_=self.args
        self.ref={'object':{'type':'commit','sha':sha}}
        repo={'full_name':gate.REPO}
        self.run=dict(id=1,run_attempt=1,head_branch=branch,head_sha=sha,head_repository=repo,repository=repo,event='push',path='.github/workflows/candidate-ci.yml',status='completed',conclusion='success')
        self.step=dict(name='Verify exact revision without provider access',conclusion='success')
        self.job=dict(head_sha=sha,run_id=1,run_attempt=1,conclusion='success',status='completed',steps=[self.step])
    def read(self,path):
        if path.startswith('git/'):return self.ref
        return self.run if path.endswith('/1') else dict(total_count=1,jobs=[self.job])
    def test_success_is_only_evidence(self):
        self.assertFalse(gate.check(*self.args,self.read)['authorized_to_deploy'])
    def test_closed(self):
        for obj,key,val in [(self.run,'head_sha','0'*40),(self.run,'event','pull_request'),(self.job,'run_attempt',0),(self.run,'conclusion','skipped'),(self.job,'conclusion','failure'),(self.step,'conclusion','skipped'),(self.ref['object'],'sha','0'*40)]:
            with patch.dict(obj,{key:val}),self.assertRaises(ValueError):
                gate.check(*self.args,self.read)
    def test_strict_health(self):
        for status in (200,301,401,500,503):
            with patch.object(health.http.client,'HTTPConnection') as http:
                http.return_value.getresponse.return_value.status=status
                self.assertEqual(health.ready(),status==200)
if __name__=='__main__':unittest.main()
