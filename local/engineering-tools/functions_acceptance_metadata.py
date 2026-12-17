"""Metadata-only Functions acceptance audit. Never follows evidence references.

Public API: validate_bundle({exact relative allowlisted filename: bounded bytes})
returns a safe immutable Report. packets(report) supplies A02's closed-ID/status
view; it never certifies or executes acceptance. CLI reads only seven fixed JSON
files under its script-derived repository root. Tests may explicitly permit one
owned synthetic root through load_bundle(root, allowed_roots=(root,)).
"""
from __future__ import annotations

import dataclasses
import datetime as dt
import hashlib
import json
import math
import os
from pathlib import Path, PurePosixPath
import re
import stat
from typing import Mapping
from types import MappingProxyType

RESEARCH = "SUPERSO_FUNCTIONS_RESEARCH/"
LIVE = "work/initiatives/SUPERSO-FUNCTIONS/"
FILES = MappingProxyType({
    "task_inventory": RESEARCH + "IMPLEMENTATION_TASK_INVENTORY.json",
    "spec_inventory": RESEARCH + "TEST_CASE_INVENTORY.json",
    "endpoint_inventory": RESEARCH + "ENDPOINT_INVENTORY.json",
    "tasks": LIVE + "TASK_EXECUTION.json",
    "specifications": LIVE + "TEST_EXECUTION.json",
    "endpoints": LIVE + "ENDPOINT_IMPLEMENTATION.json",
    "actionability": LIVE + "SOFTWARE_ACCEPTANCE_ACTIONABILITY.json",
})
MAX_BYTES = 1 << 20
MAX_DEPTH = 32
MAX_NODES = 40000
MAX_NUMBER = (1 << 53) - 1
STATES = frozenset({"pending", "in-progress", "blocked", "approval", "passed", "done"})
CLASSES = frozenset({"IMPLEMENTATION_READY", "DEPENDS_ON_UNFINISHED_SOFTWARE", "RESTRICTED_VERIFICATION", "INFRASTRUCTURE", "COORDINATED_OWNER_RELEASE"})
TASK_IDS = frozenset(f"IMP{i:02}" for i in range(1, 18))
ENDPOINT_IDS = frozenset([*(f"M{i:02}" for i in range(1, 63)), *(f"A{i:02}" for i in range(1, 5)), *(f"W{i:02}" for i in range(1, 13)), "H01"])
SPEC_IDS = frozenset("""T-UNIT T-DB T-INTEGRATION T-E2E T-RUNTIME T-NPM T-FLUTTER T-UI T-AUTH T-TENANT T-SEC T-ISOLATION T-BUILD T-DEPLOY T-CRASH T-NETWORK T-TIMEOUT T-CANCEL T-RETRY T-DUPLICATE T-CONCURRENCY T-RESOURCE T-ROLLBACK T-PERFORMANCE T-RECOVERY T-COMPAT T-LANG-GO T-LANG-JAVASCRIPT T-LANG-TYPESCRIPT T-LANG-DART T-LANG-PYTHON T-REG-AUTH T-REG-DATABASE T-REG-REALTIME T-REG-MEDIA T-REG-STORAGE T-REG-NOTIFICATION T-REG-PAYMENT T-REG-AI T-RUNTIME-ID T-SCHEMA-SEMANTICS T-SIGNED-HTTP T-BINARY T-GENERATORS T-OPERATIONS T-PLATFORM-FULL T-DOC-PARITY""".split()) | frozenset("T-API-" + x for x in ENDPOINT_IDS)
TRANSITIONS = {"pending": {"in-progress"}, "in-progress": {"approval", "blocked"}, "blocked": {"in-progress"}, "approval": {"in-progress", "blocked", "passed"}, "passed": {"done", "in-progress"}, "done": set()}
EXPECTED_RECORD_KEYS = (frozenset(("tasks", rid) for rid in TASK_IDS)
                        | frozenset(("specifications", rid) for rid in SPEC_IDS)
                        | frozenset(("endpoints", rid) for rid in ENDPOINT_IDS))


class MetadataError(ValueError):
    """Only fixed reason codes cross this boundary; never parser/path values."""


@dataclasses.dataclass(frozen=True, order=True)
class Issue:
    document: str
    record_id: str
    code: str
    severity: str = "error"


@dataclasses.dataclass(frozen=True)
class Record:
    kind: str
    id: str
    status: str
    classification: str = ""
    full_acceptance_claimed: bool = False
    scoped_evidence_declared: bool = False


@dataclasses.dataclass(frozen=True)
class Report:
    issues: tuple[Issue, ...]
    records: tuple[Record, ...]
    snapshot_date: str = ""
    snapshot_current: bool = False

    @property
    def metadata_valid(self) -> bool:
        return not any(i.severity == "error" for i in self.issues)

    def as_dict(self) -> dict:
        coverage_complete = (len(self.records) == len(EXPECTED_RECORD_KEYS)
                             and {(r.kind, r.id) for r in self.records} == EXPECTED_RECORD_KEYS)
        return {"metadata_valid": self.metadata_valid, "metadata_only": True,
                "product_acceptance_inferred": False,
                "acceptance_incomplete": (not self.metadata_valid or not coverage_complete
                                           or any(not r.full_acceptance_claimed for r in self.records)),
                "snapshot_date": self.snapshot_date, "snapshot_current": self.snapshot_current,
                "issues": [dataclasses.asdict(i) for i in self.issues],
                "records": [dataclasses.asdict(r) for r in self.records]}


def packets(report: Report) -> tuple[Record, ...]:
    """A02 uses one validated contract view; no narrative/evidence payloads."""
    if not report.metadata_valid:
        raise MetadataError("INVALID_METADATA")
    return report.records


def _pairs(pairs):
    out = {}
    for key, value in pairs:
        if key in out:
            raise MetadataError("DUPLICATE_JSON_KEY")
        out[key] = value
    return out


def _number(text):
    if len(text) > 32:
        raise MetadataError("NUMBER_BOUND")
    value = float(text) if any(c in text for c in ".eE") else int(text)
    if not math.isfinite(value) or abs(value) > MAX_NUMBER:
        raise MetadataError("NUMBER_BOUND")
    return value


def _parse(raw):
    if not isinstance(raw, bytes) or not raw or len(raw) > MAX_BYTES:
        raise MetadataError("INPUT_SIZE_OR_TYPE")
    try:
        value = json.loads(raw.decode("utf-8", "strict"), object_pairs_hook=_pairs,
                           parse_int=_number, parse_float=_number,
                           parse_constant=lambda _: (_ for _ in ()).throw(MetadataError("NONFINITE_JSON")))
        stack, nodes = [(value, 0)], 0
        while stack:
            v, depth = stack.pop(); nodes += 1
            if depth > MAX_DEPTH or nodes > MAX_NODES:
                raise MetadataError("STRUCTURE_BOUND")
            if isinstance(v, str):
                if len(v.encode("utf-8", "strict")) > 65536:
                    raise MetadataError("STRING_BOUND")
            elif isinstance(v, dict):
                stack.extend((x, depth + 1) for pair in v.items() for x in pair)
            elif isinstance(v, list):
                stack.extend((x, depth + 1) for x in v)
        return value
    except MetadataError:
        raise
    except (ValueError, UnicodeError, RecursionError, OverflowError):
        raise MetadataError("MALFORMED_JSON") from None


def safe_reference(value) -> bool:
    """Lexical declaration check only: no open/stat/hash/resolve of this value."""
    if not isinstance(value, str) or not value or len(value) > 1024:
        return False
    if not re.fullmatch(r"[A-Za-z0-9_./@+\-]+", value) or value.startswith("/"):
        return False
    parts = value.split("/")
    if any(x in {"", ".", ".."} for x in parts) or any(x.startswith(".env") for x in parts):
        return False
    return True


def _safe_scope(value):
    # Existing modified_files contains declared scopes, including filename globs.
    # This is syntax validation only; never expand a glob or open its matches.
    if isinstance(value, str):
        value = value.replace("*", "DECLARED_SCOPE")
        value = re.sub(r"\{[A-Za-z0-9_-]+(?:,[A-Za-z0-9_-]+)+\}", "DECLARED_GROUP", value)
    return safe_reference(value)


def _relative_document_declaration(value):
    # Existing documentation conventions may contain parent segments. This is
    # only a warning/data declaration, NEVER permission to resolve/follow it.
    return (isinstance(value, str) and 0 < len(value) <= 1024
            and not value.startswith("/") and re.fullmatch(r"[A-Za-z0-9_./@+\-]+", value)
            and ".." in value.split("/")
            and all(p not in {"", "."} and not p.startswith(".env") for p in value.split("/")))


def _secure_read(root: Path, relative: str) -> bytes:
    # Walk using directory FDs and O_NOFOLLOW, including absolute root parents.
    # Nonblocking open prevents FIFO/device substitution from waiting on data.
    if relative not in FILES.values() or ".." in root.parts or not root.is_absolute():
        raise MetadataError("INPUT_PATH_DENIED")
    flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_DIRECTORY
    fd = os.open("/", flags)
    try:
        for part in (*root.parts[1:], *relative.split("/")[:-1]):
            nxt = os.open(part, flags, dir_fd=fd); os.close(fd); fd = nxt
        data_fd = os.open(relative.split("/")[-1], os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=fd)
        try:
            st = os.fstat(data_fd)
            if not stat.S_ISREG(st.st_mode) or st.st_size < 1 or st.st_size > MAX_BYTES:
                raise MetadataError("INPUT_SIZE_OR_TYPE")
            if st.st_nlink != 1:
                raise MetadataError("INPUT_LINK_DENIED")
            chunks, total = [], 0
            while total <= MAX_BYTES:
                part = os.read(data_fd, min(65536, MAX_BYTES + 1 - total))
                if not part:
                    break
                chunks.append(part); total += len(part)
            after = os.fstat(data_fd)
            if total > MAX_BYTES or total != st.st_size or (st.st_dev, st.st_ino, st.st_size, st.st_mtime_ns, st.st_ctime_ns) != (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns, after.st_ctime_ns):
                raise MetadataError("INPUT_CHANGED_OR_OVERSIZE")
            return b"".join(chunks)
        finally:
            os.close(data_fd)
    finally:
        os.close(fd)


def load_bundle(root: Path, *, allowed_roots: tuple[Path, ...]) -> dict[str, bytes]:
    """Read only the seven fixed files; roots must be explicitly permitted.

    Library callers own root authorization. CLI authorizes only its own repo;
    passing a synthetic root here is for explicit owned test fixtures, not CLI.
    """
    root = Path(root)
    if not root.is_absolute() or ".." in root.parts or root not in allowed_roots:
        raise MetadataError("ROOT_DENIED")
    try:
        return {path: _secure_read(root, path) for path in FILES.values()}
    except MetadataError:
        raise
    except (OSError, ValueError):
        raise MetadataError("INPUT_OPEN_DENIED") from None


def validate_bundle(bundle: Mapping[str, bytes]) -> Report:
    try:
        return _validate_bundle(bundle)
    except (TypeError, ValueError, KeyError, AttributeError, OverflowError):
        # Valid JSON with wrong nested types must not emit a traceback/values.
        return Report((Issue("", "", "MALFORMED_SCHEMA"),), ())


def _validate_bundle(bundle: Mapping[str, bytes]) -> Report:
    issues, records = set(), []
    def issue(doc, code, rid="", severity="error"):
        issues.add(Issue(doc, rid if rid in TASK_IDS | SPEC_IDS | ENDPOINT_IDS else "", code, severity))
    if not isinstance(bundle, Mapping) or set(bundle) != set(FILES.values()):
        return Report((Issue("", "", "INPUT_ALLOWLIST_MISMATCH"),), ())
    data = {}
    for doc, filename in FILES.items():
        try:
            data[doc] = _parse(bundle[filename])
        except MetadataError as err:
            issue(doc, str(err))
    if len(data) != len(FILES):
        return Report(tuple(sorted(issues)), ())

    def indexed(doc, value, expected):
        result = {}
        if not isinstance(value, list):
            issue(doc, "TOP_LEVEL_SCHEMA"); return result
        for row in value:
            if not isinstance(row, dict) or not isinstance(row.get("id"), str) or row["id"] not in expected:
                issue(doc, "UNKNOWN_OR_MALFORMED_ID"); continue
            rid = row["id"]
            if rid in result:
                issue(doc, "DUPLICATE_ID", rid)
            result[rid] = row
        if set(result) != expected or len(value) != len(expected):
            issue(doc, "EXACT_ID_SET_MISMATCH")
        return result

    tables = {}
    for doc, expected in (("task_inventory", TASK_IDS), ("spec_inventory", SPEC_IDS), ("endpoint_inventory", ENDPOINT_IDS), ("tasks", TASK_IDS), ("specifications", SPEC_IDS), ("endpoints", ENDPOINT_IDS)):
        tables[doc] = indexed(doc, data[doc], expected)
    for rid, row in tables["endpoint_inventory"].items():
        if row.get("method") not in {"GET", "POST", "PUT", "PATCH", "DELETE"} or not isinstance(row.get("path"), str) or not row["path"].startswith("/") or row.get("auth") not in {"owner", "invoke", "read", "worker", "build_worker", "execution_worker", "broker", "signed_http"} or row.get("phase") not in {"v1", "later"} or type(row.get("status")) is not int or not 100 <= row["status"] <= 599 or not (row.get("request") is None or isinstance(row.get("request"), str) and row["request"]) or not isinstance(row.get("response"), str) or not row["response"]:
            issue("endpoint_inventory", "CANONICAL_ENDPOINT_SCHEMA", rid)
    def refs(doc, rid, values):
        if not isinstance(values, list):
            issue(doc, "UNSAFE_REFERENCE_DECLARATION", rid)
            return
        for value in values:
            if _relative_document_declaration(value):
                issue(doc, "UNSAFE_REFERENCE_TO_FOLLOW", rid, "warning")
            elif not safe_reference(value):
                issue(doc, "UNSAFE_REFERENCE_DECLARATION", rid)
    for doc in ("task_inventory", "spec_inventory", "tasks", "specifications"):
        for rid, row in tables[doc].items():
            if row.get("status") not in STATES:
                issue(doc, "LIFECYCLE_STATUS", rid)
    for rid, row in tables["tasks"].items():
        history = row.get("history")
        initial_pending = row.get("status") == "pending" and (history == [] or "history" not in row)
        if not initial_pending and (not isinstance(history, list) or not history or history[0] != "pending" or any(h not in STATES for h in history) or history[-1] != row.get("status") or any(b not in TRANSITIONS.get(a, set()) for a, b in zip(history, history[1:]))):
            issue("tasks", "LIFECYCLE_HISTORY", rid)
        scopes = row.get("modified_files", [])
        if not isinstance(scopes, list) or any(not _safe_scope(v) for v in scopes):
            issue("tasks", "UNSAFE_SCOPE_DECLARATION", rid)
        # This legacy field mixes narratives and path declarations. Narratives
        # stay opaque; never discover/extract or traverse refs embedded in text.
        evidence = row.get("implementation_evidence", [])
        if not isinstance(evidence, list) or any(not isinstance(v, str) for v in evidence):
            issue("tasks", "EVIDENCE_DECLARATION_SCHEMA", rid)
        else:
            for v in evidence:
                path_like = re.fullmatch(r"[A-Za-z0-9_./@+\-]+\.[A-Za-z0-9]+", v)
                if path_like or v.startswith(("../", "/", "\\", "http:", "https:", "file:")) or re.match(r"^[A-Za-z]:", v):
                    refs("tasks", rid, [v])
        if row.get("status") in {"passed", "done"}:
            issue("tasks", "FULL_ACCEPTANCE_DECLARATION_UNSUPPORTED", rid)
    for rid, row in tables["specifications"].items():
        refs("specifications", rid, row.get("partial_evidence", []))
        claimed = row.get("status") in {"passed", "done"}
        if claimed or any(row.get(k) is not None for k in ("development", "staging", "independent_acceptance")):
            issue("specifications", "FULL_ACCEPTANCE_DECLARATION_UNSUPPORTED", rid)
    for rid, row in tables["endpoints"].items():
        canonical = tables["endpoint_inventory"].get(rid, {})
        if any(row.get(k) != canonical.get(k) for k in ("method", "path", "auth", "request", "response", "status", "phase")):
            issue("endpoints", "CANONICAL_ENDPOINT_MISMATCH", rid)
        if type(row.get("development_verified")) is not bool or type(row.get("staging_verified")) is not bool:
            issue("endpoints", "ACCEPTANCE_FLAG_TYPE", rid)

    audit = data["actionability"]
    if not isinstance(audit, dict):
        issue("actionability", "TOP_LEVEL_SCHEMA")
        return Report(tuple(sorted(issues)), ())
    if audit.get("id") != "SOFTWARE_ACCEPTANCE_ACTIONABILITY" or audit.get("status") not in STATES or not isinstance(audit.get("classifications"), list) or len(audit["classifications"]) != len(CLASSES) or set(audit["classifications"]) != CLASSES:
        issue("actionability", "CLASSIFICATION_OR_STATUS_SCHEMA")
    snapshot_date = ""
    try:
        date = dt.datetime.fromisoformat(audit["updated_at"])
        if date.tzinfo is None: raise ValueError()
        snapshot_date = date.astimezone(dt.timezone.utc).isoformat()
    except (KeyError, TypeError, ValueError):
        issue("actionability", "SNAPSHOT_DATE")
    sources = audit.get("source_registers")
    expected_sources = {"TASK_EXECUTION.json": FILES["tasks"], "TEST_EXECUTION.json": FILES["specifications"]}
    seen, snapshot_current = set(), True
    if not isinstance(sources, list):
        issue("actionability", "SOURCE_REGISTER_SCHEMA"); sources = []
    for source in sources:
        if not isinstance(source, dict) or set(source) != {"path", "sha256"} or source.get("path") not in expected_sources or not isinstance(source.get("sha256"), str) or not re.fullmatch(r"[a-f0-9]{64}", source["sha256"]):
            issue("actionability", "SOURCE_REGISTER_SCHEMA"); snapshot_current = False; continue
        name = source["path"]
        if name in seen: issue("actionability", "DUPLICATE_SOURCE_REGISTER")
        seen.add(name)
        if source["sha256"] != hashlib.sha256(bundle[expected_sources[name]]).hexdigest():
            snapshot_current = False; issue("actionability", "SOURCE_REGISTER_SNAPSHOT_STALE", severity="warning")
    if seen != set(expected_sources):
        snapshot_current = False; issue("actionability", "SOURCE_REGISTER_SET")
    inventory = audit.get("inventory")
    actions = audit.get("next_actions")
    restrictions = audit.get("restrictions")
    if not isinstance(inventory, dict) or not isinstance(actions, dict) or not isinstance(restrictions, list):
        issue("actionability", "TOP_LEVEL_SCHEMA"); inventory, actions, restrictions = {}, {}, []
    restriction_ids = {v.get("id") for v in restrictions if isinstance(v, dict) and isinstance(v.get("id"), str)}
    if len(restriction_ids) != len(restrictions) or any(not re.fullmatch(r"R-[A-Z0-9-]+", rid) for rid in restriction_ids):
        issue("actionability", "RESTRICTION_SCHEMA")
    if any(not isinstance(key, str) or not re.fullmatch(r"A[0-9]{2}", key) or not isinstance(value, dict) or value.get("classification") not in CLASSES for key, value in actions.items()):
        issue("actionability", "NEXT_ACTION_SCHEMA")
    for key, expected, live, flag in (("tasks", TASK_IDS, "tasks", "done_now"), ("specifications", SPEC_IDS, "specifications", "full_gate_passed")):
        rows = indexed("actionability", audit.get(key), expected)
        counts = {c: 0 for c in CLASSES}
        for rid, row in rows.items():
            status, classification = row.get("canonical_status"), row.get("classification")
            if status not in STATES or classification not in CLASSES or row.get("next_action") not in actions:
                issue("actionability", "CLASSIFICATION_ROW_SCHEMA", rid)
            else: counts[classification] += 1
            if not isinstance(row.get("restriction_ids"), list) or any(x not in restriction_ids for x in row["restriction_ids"]):
                issue("actionability", "RESTRICTION_REFERENCE", rid)
            full = row.get(flag)
            if type(full) is not bool or full != (status in ({"done"} if key == "tasks" else {"passed", "done"})):
                issue("actionability", "SCOPED_FULL_FLAG_CONFLICT", rid)
            if full: issue("actionability", "FULL_ACCEPTANCE_DECLARATION_UNSUPPORTED", rid)
            if key == "specifications": refs("actionability", rid, row.get("partial_evidence", []))
            current = tables[live].get(rid, {}).get("status")
            if status != current:
                issue("actionability", "REGISTER_STATUS_MISMATCH" if snapshot_current else "SNAPSHOT_STATUS_STALE", rid, "error" if snapshot_current else "warning")
            records.append(Record(key, rid, current if current in STATES else "pending", classification if classification in CLASSES else "", False, bool(tables[live].get(rid, {}).get("partial_evidence") or tables[live].get(rid, {}).get("implementation_evidence") or tables[live].get(rid, {}).get("test_results"))))
        declared = inventory.get("task_classifications" if key == "tasks" else "specification_classifications")
        if not isinstance(declared, dict) or set(declared) - CLASSES or any(type(v) is not int or v < 0 for v in declared.values()) or any(declared.get(c, 0) != counts[c] for c in CLASSES):
            issue("actionability", "CLASSIFICATION_PARTITION_MISMATCH")
    if type(inventory.get("tasks")) is not int or inventory["tasks"] != 17 or type(inventory.get("specifications")) is not int or inventory["specifications"] != 126:
        issue("actionability", "INVENTORY_COUNT_MISMATCH")
    if type(inventory.get("parent_done")) is not int or inventory["parent_done"] != sum(r.get("done_now") is True for r in audit.get("tasks", [])) or type(inventory.get("full_specifications_passed")) is not int or inventory["full_specifications_passed"] != sum(r.get("full_gate_passed") is True for r in audit.get("specifications", [])):
        issue("actionability", "FULL_ACCEPTANCE_COUNT_MISMATCH")
    for rid, row in tables["endpoints"].items():
        records.append(Record("endpoints", rid, "pending", scoped_evidence_declared=row.get("development_verified") is True or row.get("staging_verified") is True))
    return Report(tuple(sorted(issues)), tuple(sorted(records, key=lambda r: (r.kind, r.id))), snapshot_date, snapshot_current)


def main() -> int:
    import sys
    if len(sys.argv) != 1:
        report = Report((Issue("", "", "CLI_ARGUMENTS_DENIED"),), ())
    else:
        root = Path(__file__).absolute().parents[2]
        try:
            report = validate_bundle(load_bundle(root, allowed_roots=(root,)))
        except MetadataError as err:
            report = Report((Issue("", "", str(err)),), ())
    print(json.dumps(report.as_dict(), sort_keys=True, separators=(",", ":")))
    return 0 if report.metadata_valid else 1


if __name__ == "__main__":
    raise SystemExit(main())
