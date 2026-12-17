#!/usr/bin/env python3
"""Read-only, dependency-free documentation checks. No network, repair, or secret reads.

Use --root only for disposable fixtures or the authoritative repository. The checker
reads Markdown under documented categories, skips symlinks and generated directories,
and only checks existence (never contents) for non-Markdown link targets. Its JSON
report is evidence of local checks, not CI enforcement or a semantic truth audit.
"""
import argparse
import json
import re
import sys
import unicodedata
from collections import Counter, deque
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[2]
ROOT_MARKDOWN = frozenset('''AGENTS.md CLAUDE.md README.md PROJECT_INDEX.md PROJECT_STATUS.md CHANGELOG.md
SUPERSO_ENGINEERING_SYSTEM_AUDIT.md AUTH_OTP_COST_POLICY.md AUTH_VNEXT_ARCHITECTURE.md
AUTH_SDK_V052_SKILL_ADDENDUM.md AUTH_VNEXT_RELEASE_HANDOVER.md AUTH_API_CONTRACT_DIFF.md
AUTH_VNEXT_SECURITY_AUDIT.md AUTH_PROVIDER_POLICY_MATRIX.md AUTH_VNEXT_TEST_REPORT.md
AUTH_SDK_COMPATIBILITY.md AUTH_VNEXT_STATUS.md'''.split())
PROTECTED = frozenset('''AGENTS.md CLAUDE.md README.md PROJECT_INDEX.md PROJECT_STATUS.md CHANGELOG.md
SUPERSO_ENGINEERING_SYSTEM_AUDIT.md work/ACTIVE_WORK.md work/HANDOVER.md work/TASK_REGISTRY.md
work/TASK_TEMPLATE.md docs/engineering/sdlc.md docs/engineering/documentation-policy.md
 docs/engineering/tools/README.md docs/security/security.md docs/environments/environments.md
 docs/architecture/system.md docs/architecture/api.md docs/services/README.md
 docs/decisions/README.md releases/RELEASE_REGISTRY.md'''.split()) | ROOT_MARKDOWN | {'work/initiatives/AUTH-VNEXT/mission.md'}
CATEGORIES = ('docs', 'work', 'releases', 'acceptance', 'design-research', 'brand-assets')
EXTRA_READMES = ('backend/README.md', 'frontend/README.md', 'supersosdk/README.md',
                 'superso_flutter_sdk/README.md', 'local/engineering-tools/README.md')
EXCLUDE = frozenset(('.git', '.run', 'node_modules', '.dart_tool', 'build', 'dist',
                     '__pycache__', '.venv', 'vendor', '.next', 'coverage'))
STATES = frozenset(('pending', 'in-progress', 'approval', 'passed', 'done'))


def body(text):
    """Remove fenced examples, preserving line positions for useful diagnostics."""
    out, fence = [], None
    for line in text.splitlines():
        match = re.match(r'^\s{0,3}(`{3,}|~{3,})', line)
        if match:
            marker = match.group(1)
            if fence is None:
                fence = (marker[0], len(marker))
            elif marker[0] == fence[0] and len(marker) >= fence[1]:
                fence = None
            out.append('')
        else:
            out.append('' if fence else line)
    return '\n'.join(out)


def slug(heading):
    heading = re.sub(r'<[^>]*>', '', heading)
    heading = re.sub(r'\[([^\]]+)\]\([^)]*\)', r'\1', heading).lower()
    return ''.join(c for c in heading if c in ' -_' or
                   unicodedata.category(c)[0] in 'LNM').replace(' ', '-')


def anchors(text):
    found, counts = set(), Counter()
    lines = body(text).splitlines()
    headings = []
    for i, line in enumerate(lines):
        match = re.match(r'^\s{0,3}#{1,6}\s+(.+?)(?:\s+#+\s*)?$', line)
        if match:
            headings.append(match.group(1))
        elif i + 1 < len(lines) and line.strip() and re.match(r'^\s{0,3}(?:=+|-+)\s*$', lines[i + 1]):
            headings.append(line.strip())
    for heading in headings:
        key = slug(heading)
        occurrence = counts[key]
        counts[key] += 1
        found.add(key if occurrence == 0 else f'{key}-{occurrence}')
    found.update(re.findall(r'\b(?:id|name)=[\'\"]([^\'\"]+)', body(text)))
    return found


def links(text):
    """Inline balanced destinations and reference definitions; no full CommonMark claim."""
    content = body(text)
    content = re.sub(r'`+[^`\n]*`+', '', content)
    refs = {}
    for n, line in enumerate(content.splitlines(), 1):
        match = re.match(r'^\s{0,3}\[([^\]]+)\]:\s*(<[^>]+>|\S+)', line)
        if match:
            dest = match.group(2).strip('<>')
            refs[match.group(1).casefold()] = dest
            yield n, dest
    for n, line in enumerate(content.splitlines(), 1):
        if re.match(r'^\s{0,3}\[[^\]]+\]:', line):
            continue
        for match in re.finditer(r'\[[^\]\n]+\]\(', line):
            start, depth, end = match.end(), 1, match.end()
            while end < len(line) and depth:
                if line[end] == '(' and (end == 0 or line[end-1] != '\\'):
                    depth += 1
                elif line[end] == ')' and (end == 0 or line[end-1] != '\\'):
                    depth -= 1
                end += 1
            if depth:
                continue
            dest = line[start:end-1].strip()
            if dest.startswith('<') and '>' in dest:
                dest = dest[1:dest.index('>')]
            else:
                dest = re.split(r'\s+[\'\"]', dest, maxsplit=1)[0]
            yield n, dest
        for match in re.finditer(r'\[([^\]\n]+)\]\[([^\]\n]*)\]', line):
            label = (match.group(2) or match.group(1)).casefold()
            if label in refs:
                yield n, refs[label]
            else:
                yield n, f'UNRESOLVED_REFERENCE:{label}'


def safe_markdown(root, path):
    return (path.suffix.lower() == '.md' and not path.is_symlink() and
            path.resolve().is_relative_to(root) and not (set(path.relative_to(root).parts) & EXCLUDE)
            and path.is_file())


def inventory(root):
    result = {p for p in root.iterdir() if safe_markdown(root, p)}
    for category in CATEGORIES:
        folder = root / category
        if not folder.is_symlink():
            # Walk directory entries without following symlinks or generated trees.
            todo = [folder] if folder.is_dir() else []
            while todo:
                current = todo.pop()
                for p in current.iterdir():
                    if p.is_symlink() or p.name in EXCLUDE:
                        continue
                    if p.is_dir():
                        todo.append(p)
                    elif safe_markdown(root, p):
                        result.add(p)
    for name in EXTRA_READMES:
        p = root / name
        if safe_markdown(root, p):
            result.add(p)
    return sorted(result)


def task_state(text):
    match = re.search(r'^\s*(?:-\s*)?(?:\*\*)?Status(?:\*\*)?\s*:\s*(?:\*\*)?([a-z-]+)', text, re.M | re.I)
    return match.group(1).lower() if match else None


def check(root):
    root = Path(root).resolve()
    errors, warnings, checked_links = [], [], 0
    def issue(kind, location, detail, warning=False):
        (warnings if warning else errors).append({'kind': kind, 'location': str(location), 'detail': detail})
    for name in sorted(PROTECTED):
        p = root / name
        if not safe_markdown(root, p):
            issue('missing-protected', name, 'required canonical document missing, unsafe or symlink')
    docs = inventory(root)
    texts = {p: p.read_text(encoding='utf-8') for p in docs}
    graph = {p: set() for p in docs}
    claims = {}
    for p, text in texts.items():
        rel = p.relative_to(root).as_posix()
        if p.parent == root and p.name not in ROOT_MARKDOWN:
            issue('unexpected-root-markdown', rel, 'requires owner approval and disposition entry')
        if not re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9_.-]*\.md', p.name):
            issue('nonstandard-name', rel, 'review naming/disposition; historical names may be retained', True)
        for claim in re.findall(r'^Canonical subject:\s*(\S.*)$', body(text), re.M):
            if claim.casefold() in claims:
                issue('duplicate-canonical-claim', rel, f'{claim} also claimed by {claims[claim.casefold()]}')
            claims[claim.casefold()] = rel
        for line, dest in links(text):
            if dest.startswith('UNRESOLVED_REFERENCE:'):
                issue('unresolved-reference', f'{rel}:{line}', dest.split(':', 1)[1]); continue
            split = urlsplit(dest)
            if split.scheme or split.netloc or not dest:
                continue  # No external requests; external URLs intentionally unverified.
            checked_links += 1
            part = unquote(split.path)
            target = p.parent / part if part else p
            target = target.resolve()
            if not target.is_relative_to(root):
                issue('outside-repository-link', f'{rel}:{line}', dest); continue
            if not target.exists():
                issue('broken-link', f'{rel}:{line}', dest); continue
            if target in texts:
                graph[p].add(target)
                if split.fragment and unquote(split.fragment) not in anchors(texts[target]):
                    issue('broken-anchor', f'{rel}:{line}', dest)
    # Required canonical documents must be discoverable through actual Markdown links.
    entry = root / 'PROJECT_INDEX.md'
    reachable, todo = set(), deque([entry])
    while todo:
        p = todo.popleft()
        if p in reachable:
            continue
        reachable.add(p); todo.extend(graph.get(p, ()))
    for name in sorted(PROTECTED):
        p = root / name
        if p in texts and p not in reachable:
            issue('undiscoverable-canonical', name, 'not reachable from PROJECT_INDEX.md through Markdown links')
    registry = root / 'work/TASK_REGISTRY.md'
    statuses = {}
    if registry in texts:
        for line in body(texts[registry]).splitlines():
            cells = [x.strip() for x in line.strip().strip('|').split('|')]
            if len(cells) < 3 or not re.fullmatch(r'(?:[A-Z][A-Z0-9]*-)+[0-9]+', cells[0]):
                continue
            id = cells[0]
            candidates = [x for x in cells[1:] if x in STATES]
            if len(candidates) != 1:
                issue('invalid-registry-status', id, 'must have exactly one lifecycle status'); continue
            status = candidates[0]
            if id in statuses:
                issue('duplicate-task-id', id, 'task registry repeats stable ID')
            statuses[id] = status
            record = root / f'work/tasks/{id}.md'
            if record not in texts:
                issue('missing-task-record', id, 'task registry record missing'); continue
            actual = task_state(texts[record])
            if actual != status:
                strict = id.startswith(('FIN-', 'OPS-', 'AUTO-'))
                issue('task-status-mismatch', id, f'registry={status}, record={actual}', not strict)
        for p, text in texts.items():
            if p.name != 'STATUS.md' or 'initiatives' not in p.parts:
                continue
            for line in body(text).splitlines():
                cells = [x.strip() for x in line.strip().strip('|').split('|')]
                if not cells or not cells[0].startswith(('FIN-', 'OPS-', 'AUTO-')):
                    continue
                expected = statuses.get(cells[0]); actual = next((x for x in cells[1:] if x in STATES), None)
                if actual != expected or expected is None:
                    issue('initiative-status-mismatch', p.relative_to(root), f'{cells[0]} registry={expected}, initiative={actual}')
    # Historical archives must have at least one stable navigation link, not just folder prose.
    for p in texts:
        if 'archive' in p.relative_to(root).parts and p not in reachable:
            issue('undiscoverable-archive', p.relative_to(root), 'add a stable index/history navigation link')
    return {'scope': 'local Markdown structure; no external URLs, semantic truth or remote enforcement verification',
            'documents': len(docs), 'relative_links': checked_links,
            'protected_documents': len(PROTECTED), 'registry_tasks': len(statuses),
            'canonical_claims': len(claims), 'errors': errors, 'warnings': warnings}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, default=ROOT, help='repository or disposable synthetic fixture root')
    args = parser.parse_args()
    try:
        report = check(args.root)
    except (OSError, UnicodeError, ValueError) as error:
        # Do not print arbitrary file contents or exception payloads.
        print(json.dumps({'errors': [{'kind': 'checker-read-failure', 'detail': type(error).__name__}]}))
        return 2
    print(json.dumps(report, indent=2, ensure_ascii=False))
    return 1 if report['errors'] else 0


if __name__ == '__main__':
    sys.exit(main())
