"""Check local Markdown links; skip code fences, external URLs and images."""
import pathlib
import re
from urllib.parse import unquote

root = pathlib.Path(__file__).resolve().parent.parent
failures = []
count = 0
for f in sorted(root.rglob("*.md")):
    content = re.sub(r"(?ms)^\s*```.*?^\s*```[^\n]*", "", f.read_text())
    for target in re.findall(r"(?<!!)\[[^\]\n]+\]\(([^\s)]+)\)", content):
        if re.match(r"^[\w+.-]+:", target):
            continue
        target, _, fragment = unquote(target).partition("#")
        resolved = (f.parent / target).resolve() if target else f
        count += 1
        if not resolved.is_relative_to(root) or not resolved.exists():
            failures.append(f"{f.relative_to(root)}: {target}")
            continue
        if fragment and resolved.suffix == ".md":
            anchors = {re.sub(r"[^\w -]", "", x.strip().lower()).replace(" ", "-")
                       for x in re.findall(r"(?m)^#{1,6} (.+)$", resolved.read_text())}
            if fragment not in anchors:
                failures.append(f"{f.relative_to(root)}: {target}#{fragment}")
if failures:
    raise SystemExit("\n".join(failures))
print(f"PASS: {count} local Markdown links")
