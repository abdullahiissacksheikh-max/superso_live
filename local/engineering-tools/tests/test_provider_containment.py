"""Verify wrapper boundaries through an inert child and grandchild. No Go execution."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[3]
AI = ('API_KEY', 'GPT_MODEL')
VOICE = ('AFRICAS_TALKING_API_KEY', 'AFRICAS_TALKING_USERNAME',
         'AFRICAS_TALKING_CALLER_ID', 'AFRICAS_TALKING_SANDBOX')
AMBIENT = ('LIVE_PROVIDERS','DEEPSEEK_API_KEY','DEEPSEEK_MODEL','CLOUD_NAME','UPLOAD_PRESET')


class ProviderIsolation(unittest.TestCase):
    def test_only_explicit_exact_scope_reaches_child(self):
        with tempfile.TemporaryDirectory() as temp:
            stub = Path(temp) / 'go'
            names = AI + VOICE + AMBIENT
            stub.write_text("""#!/bin/bash
set -eu
if [[ "$1" != audit-child ]];then exec "$0" audit-child;fi
for name in """+' '.join(names)+"""; do
 if [[ -n "${!name:-}" ]]; then echo "$name"; fi
done
""")
            stub.chmod(0o700)
            env = dict(PATH=temp + ':/usr/bin:/bin', **{k:'synthetic' for k in names})
            pre = ['test','-count=1','-timeout','60s','-v']
            a = pre+['./internal/modules/ai/client','-run','^TestDeepSeek(HealthCheck|MeetingSummary)$',
                     '-args','-approved-deepseek-test']
            v = pre+['./internal/modules/media/service','-run','^TestATVoiceSandboxDial$',
                     '-args','-approved-voice-test']
            for argv, expected in [(['test','./...'],()), (['-C','backend','test','./...'],()),
                                   (a[:-1],()),(v[:-1],()),(a+['-extra'],()),(v[:-1]+[a[-1]],()),
                                   (a,AI),(v,VOICE)]:
                result = subprocess.run([str(ROOT/'local/go.sh'),*argv],env=env,check=True,
                                        capture_output=True,text=True,timeout=5)
                self.assertEqual(result.stdout.splitlines(),list(expected))
