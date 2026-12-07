# Task-record helper (documentation tooling). Usage, from the repo root:
#   python3 -I work/initiatives/INIT-ENG-GOV-001/tasks.py ID STATUS "evidence" "tests" "blockers" "next action"
import re, sys, time
tid, status, evidence, tests, blockers, nxt = sys.argv[1:7]
f = f'work/tasks/{tid}.md'
s = open(f).read()
old = re.search(r'^- Status: (\S+)', s, re.M)[1]
s = re.sub(r'(?m)^- Status: .*$', f'- Status: {status}', s, count=1)
for head, val in (('Implementation evidence', evidence), ('Test evidence', tests), ('Blockers', blockers), ('Next action', nxt)):
    if val:
        s = re.sub(rf'(?ms)^## {head}\n.*?(?=^## |\Z)', lambda m: f'## {head}\n{val}\n', s, count=1)
if status in ('passed', 'done'):
    s = s.replace('- [ ] ', '- [x] ')
s = s.rstrip() + f'\n- {time.strftime("%F %H:%M")}: {old} → {status}\n'
open(f, 'w').write(s)
r = open('work/TASK_REGISTRY.md').read()
r = re.sub(rf'(?m)^(\| {tid} \|[^|]*\| )[\w-]+( \|)', rf'\g<1>{status}\2', r)
open('work/TASK_REGISTRY.md', 'w').write(r)
