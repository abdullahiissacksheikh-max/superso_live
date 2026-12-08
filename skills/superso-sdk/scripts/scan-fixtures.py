"""Scan only the skill artifact for common credential signatures and local path leaks."""
import pathlib
import re

base = pathlib.Path(__file__).resolve().parents[1]
patterns = {
    "private key": r"-----BEGIN (?:[A-Z]+ )*PRIVATE KEY-----",
    "AWS access key": r"\b(?:AKIA|ASIA)[0-9A-Z]{16}\b",
    "GitHub token": r"\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})\b",
    "OpenAI or Stripe secret": r"\b(?:sk-(?:proj-)?[A-Za-z0-9_-]{24,}|[sr]k_live_[A-Za-z0-9]{12,})\b",
    "JWT": r"\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b",
    "credential embedded in URL": r"https?://[^/\s:@]+:[^/\s@]+@",
    "machine-local path": r"""(?:/Users/[^/\s]+/|/(?:private/)?tmp/(?:superso-sdk-051|verify-superso)\.)""",
}
failures = []
for file in base.rglob("*"):
    if file == pathlib.Path(__file__).resolve():
        continue

    if file.suffix not in {".md", ".json", ".mjs", ".ts", ".py", ".sh", ".yaml", ".txt"}:
        continue
    for kind, pattern in patterns.items():
        if re.search(pattern, file.read_text()):
            failures.append(f"{file.relative_to(base)}: possible {kind}")
if failures:
    raise SystemExit("\n".join(failures))
print("PASS: skill artifact credential-pattern and machine-local-path scan")
