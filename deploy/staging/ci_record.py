"""Offline receipt format. Unix times in whole UTC seconds. No authentication data."""
import json,re,hashlib
def require(value):
 if not value:raise ValueError('CI receipt rejected')
def exact_pairs(pairs):
 require(len(dict(pairs))==len(pairs))
 return dict(pairs)
def decode(text):
 return json.loads(text,object_pairs_hook=exact_pairs)
def check_ci(ci,revision,run,at):
 require(type(ci) is dict and set(ci)=={'revision','run','job','attempt','checked','result'})
 require(ci['revision']==revision and re.fullmatch('[0-9a-f]{40}',revision))
 require(type(run) is int)
 require(ci['result']=='eligible' and ci['run']==run)
 require(all(type(ci[k]) is int and ci[k]>0 for k in ('run','job','attempt','checked')))
 require(type(at) is int and 0<=at-ci['checked']<180)
def record(ci,revision,run,initial,backup,snapshot,dump,final):
 check_ci(ci,revision,run,initial)
 check_ci(ci,revision,run,final)
 require(type(backup) is int and initial<=backup<=final)
 require(type(snapshot) is str and re.fullmatch('[0-9a-f]{64}',snapshot))
 require(type(dump) is str and re.fullmatch('[0-9a-f]{64}',dump))
 return {'backup_sha256':dump,'version':1,'ci':ci,'initial_unix':initial,'backup_unix':backup,'snapshot':snapshot,'validated_unix':final}
def audit(text,driver_text,revision,run,attempt,job,restore,outcome):
 r=decode(text)
 require(type(r) is dict and type(r.get('version')) is int and r['version']==1)
 require(type(attempt) is int and type(job) is int)
 require(type(r.get('backup_unix')) is int)
 final=re.fullmatch(r'verified ([0-9a-f]{40}) ([0-9]+) ([0-9a-f]{64})\n?',outcome)
 require(final and final[1]==revision and type(r.get('validated_unix')) is int and int(final[2])>=r['validated_unix'])
 h=hashlib.sha256(text.encode() if isinstance(text,str) else text).hexdigest()
 require(final[3]==h and re.findall(r'^SWITCH_BINDING (.+)$',driver_text,re.M)==[h])
 require(driver_text.splitlines()[-1:]==['Private staging switch passed. Full promotion held.'])
 matches=re.findall(r'^SWITCH_CI (.+)$',driver_text,re.M)
 require(len(matches)==1)
 ci=decode(matches[0])
 check_ci(ci,revision,run,r['initial_unix'])
 require(ci['attempt']==attempt and ci['job']==job)
 check_ci(r['ci'],revision,run,r['validated_unix'])
 rows=re.findall(r'^snapshot=([0-9a-f]{64}) backup_sha256=([0-9a-f]{64}) backup_unix=([0-9]+) elapsed=[0-9]+s$',restore,re.M)
 require(len(rows)==1)
 snapshot,dump,backup=rows[0]
 require(r==record(ci,revision,run,r['initial_unix'],int(backup),snapshot,dump,r['validated_unix']))
 return r['validated_unix']-ci['checked']
