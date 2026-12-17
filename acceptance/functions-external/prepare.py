#!/usr/bin/env python3
"""Validate prebuilt official-SDK candidate archives; default plan, explicit staging only."""
from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import re
import stat
import tarfile
import unicodedata
import zlib
from dataclasses import dataclass

COMPRESSED = 16 << 20
EXPANDED = 128 << 20
CONTENT = 64 << 20
ENTRIES = 10000
FILE = 8 << 20
PATH_BYTES = 1024
DEPTH = 20
JSON_DEPTH = 64
JSON_NODES = 40000
JSON_NUMBER_CHARS = 1024
PAX_HEADER = 1024
PAX_TOTAL = 1 << 20
PAX_VALUE = 64
CONSUMERS = (
    'react/package.json', 'react/tsconfig.json', 'react/index.html',
    'react/src/main.tsx', 'flutter/lib/main.dart',
)
LIMITS = dict(compressed=COMPRESSED, expanded=EXPANDED, content=CONTENT,
              entries=ENTRIES, file=FILE, path_bytes=PATH_BYTES, depth=DEPTH,
              json_depth=JSON_DEPTH, json_nodes=JSON_NODES, json_number_chars=JSON_NUMBER_CHARS,
              flutter_pax_header=PAX_HEADER, flutter_pax_total=PAX_TOTAL, flutter_pax_value=PAX_VALUE)


class SafetyError(ValueError):
    """Bounded diagnostic codes, never input or archive content."""


def require(ok, code):
    if not ok:
        raise SafetyError(code)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def path_parts(name, directory=False):
    require(isinstance(name, str) and bool(name), 'PATH')
    if directory and name.endswith('/'):
        name = name[:-1]
    require(bool(name) and len(name.encode('utf-8', errors='strict')) <= PATH_BYTES, 'PATH')
    require(not name.startswith('/') and '\\' not in name and ':' not in name, 'PATH')
    require(unicodedata.normalize('NFC', name) == name, 'PATH_ALIAS')
    require(not any(unicodedata.category(c) in ('Cc', 'Cf', 'Cs', 'Zl', 'Zp') for c in name), 'PATH_ALIAS')
    parts = name.split('/')
    require(len(parts) <= DEPTH and all(p not in ('', '.', '..') for p in parts), 'PATH')
    return tuple(parts)


def relative(root, argument):
    text = os.fspath(argument)
    prefix = str(root) + '/'
    if text.startswith('/'):
        require(text.startswith(prefix), 'WORKTREE')
        text = text[len(prefix):]
    return path_parts(text)


def safe_dir(fd):
    s = os.fstat(fd)
    require(stat.S_ISDIR(s.st_mode) and s.st_uid == os.getuid() and not s.st_mode & 0o022, 'DIRECTORY')


def open_root(root):
    require(hasattr(os, 'O_NOFOLLOW') and hasattr(os, 'O_DIRECTORY') and hasattr(os, 'getuid'), 'NOFOLLOW_UNAVAILABLE')
    fd = os.open(root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        safe_dir(fd)
    except BaseException:
        os.close(fd)
        raise
    return fd


def directory(root_fd, parts):
    fd = os.dup(root_fd)
    try:
        for part in parts:
            child = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=fd)
            os.close(fd)
            fd = child
            safe_dir(fd)
        return fd
    except BaseException:
        os.close(fd)
        raise


def read_regular(root_fd, parts, limit):
    parent = directory(root_fd, parts[:-1])
    try:
        fd = os.open(parts[-1], os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=parent)
        with os.fdopen(fd, 'rb') as stream:
            s = os.fstat(stream.fileno())
            require(stat.S_ISREG(s.st_mode) and s.st_uid == os.getuid() and not s.st_mode & 0o022, 'REGULAR_INPUT')
            require(s.st_size <= limit, 'INPUT_LIMIT')
            data = stream.read(limit + 1)
            after = os.fstat(stream.fileno())
            require(len(data) <= limit and len(data) == s.st_size and
                    (s.st_dev, s.st_ino, s.st_size, s.st_mtime_ns, s.st_ctime_ns) ==
                    (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns, after.st_ctime_ns), 'INPUT_CHANGED')
            return data
    finally:
        os.close(parent)


def strict_json(data):
    require(len(data) <= 1 << 20, 'MANIFEST_LIMIT')
    try:
        text = data.decode('utf-8', errors='strict')
    except UnicodeError:
        raise SafetyError('JSON') from None
    # Enforce the allocation/recursion policy BEFORE json.loads. Count every
    # container, string (including keys), and primitive as a node. Syntax stays
    # the decoder's responsibility; this scan never recursively builds values.
    depth = nodes = i = 0
    while i < len(text):
        ch = text[i]
        if ch in ' \t\r\n,:':
            i += 1
            continue
        if ch in '[{':
            depth += 1
            nodes += 1
            require(depth <= JSON_DEPTH, 'JSON_DEPTH')
            i += 1
        elif ch in ']}':
            depth -= 1
            require(depth >= 0, 'JSON')
            i += 1
        elif ch == '"':
            nodes += 1
            i += 1
            closed = False
            while i < len(text):
                if text[i] == '\\':
                    i += 2
                elif text[i] == '"':
                    i += 1
                    closed = True
                    break
                else:
                    i += 1
            require(closed, 'JSON')
        else:
            nodes += 1
            while i < len(text) and text[i] not in ' \t\r\n,:{}[]"':
                i += 1
        require(nodes <= JSON_NODES, 'JSON_NODES')
    require(depth == 0, 'JSON')
    def pairs(items):
        result = {}
        for key, value in items:
            require(key not in result, 'JSON_DUPLICATE')
            result[key] = value
        return result
    def constant(_):
        raise SafetyError('JSON_CONSTANT')
    def number(value, floating=False):
        require(len(value) <= JSON_NUMBER_CHARS, 'JSON_NUMBER')
        parsed = float(value) if floating else int(value)
        require(not floating or math.isfinite(parsed), 'JSON_NUMBER')
        return parsed
    try:
        result = json.loads(text, object_pairs_hook=pairs, parse_constant=constant,
                            parse_int=number, parse_float=lambda value: number(value, True))
        # Python accepts escaped lone surrogates; prevent re-emitting them in a
        # generated consumer manifest. Valid surrogate pairs remain valid text.
        pending = [result]
        while pending:
            value = pending.pop()
            if isinstance(value, str):
                value.encode('utf-8', errors='strict')
            elif isinstance(value, dict):
                pending.extend(value.keys())
                pending.extend(value.values())
            elif isinstance(value, list):
                pending.extend(value)
        return result
    except (UnicodeError, ValueError, RecursionError, OverflowError):
        raise SafetyError('JSON') from None


def version(value):
    require(isinstance(value, str) and len(value) <= 128 and
            re.fullmatch(r'[0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.-]+)?', value) is not None, 'PACKAGE_VERSION')
    return value


def flutter_identity(data):
    require(len(data) <= 1 << 20, 'MANIFEST_LIMIT')
    try:
        lines = data.decode('utf-8', errors='strict').splitlines()
    except UnicodeError:
        raise SafetyError('PUBSPEC') from None
    keys = {}
    for line in lines:
        require('\t' not in line and not re.search(r'(^|\s)[!&*]|<<\s*:', line), 'PUBSPEC_SUBSET')
        if not line or line.startswith('#') or line[0].isspace():
            continue
        match = re.fullmatch(r'([a-z_][a-z0-9_]*):(?:[ ]*(.*))?', line)
        require(match is not None, 'PUBSPEC_SUBSET')
        key, value = match.groups()
        require(key not in keys, 'PUBSPEC_DUPLICATE')
        keys[key] = value or ''
    require(keys.get('name') == 'superso_flutter_sdk', 'FLUTTER_IDENTITY')
    return version(keys.get('version'))


@dataclass(frozen=True)
class Archive:
    data: bytes
    files: dict[str, bytes]
    package_version: str


def inert_mtime(payload):
    """Recognize one bounded POSIX decimal record; never return/apply its value."""
    require(0 < len(payload) <= PAX_HEADER, 'PAX_LIMIT')
    space = payload.find(b' ', 0, 5)
    require(space > 0, 'PAX_RECORD')
    digits = payload[:space]
    require(all(48 <= c <= 57 for c in digits) and digits[:1] != b'0', 'PAX_RECORD')
    length = int(digits)
    require(str(length).encode('ascii') == digits and length == len(payload), 'PAX_RECORD')
    record = payload[space + 1:]
    require(record.startswith(b'mtime=') and record.endswith(b'\n'), 'PAX_RECORD')
    value = record[len(b'mtime='):-1]
    require(0 < len(value) <= PAX_VALUE and re.fullmatch(rb'[-+]?[0-9]+(?:\.[0-9]+)?', value) is not None, 'PAX_VALUE')


def carrier_name(name):
    # Metadata carrier names are not member paths, never target a write and
    # never override the following real USTAR header (e.g. ././@PaxHeader).
    require(bool(name) and len(name.encode('utf-8', errors='strict')) <= PATH_BYTES and
            unicodedata.normalize('NFC', name) == name and
            not any(unicodedata.category(c) in ('Cc', 'Cf', 'Cs', 'Zl', 'Zp') for c in name), 'PAX_CARRIER')


def archive(data, package):
    # Bound expansion BEFORE TarInfo metadata parsing, including padding/PAX or
    # long-name payloads. Only ONE complete gzip member, no trailing bytes.
    require(0 < len(data) <= COMPRESSED, 'COMPRESSED_LIMIT')
    try:
        decoder = zlib.decompressobj(31)
        expanded = decoder.decompress(data, EXPANDED + 1)
    except zlib.error:
        raise SafetyError('GZIP') from None
    require(len(expanded) <= EXPANDED, 'EXPANDED_LIMIT')
    require(decoder.eof and not decoder.unused_data and not decoder.unconsumed_tail, 'GZIP_EOF')
    require(len(expanded) % 512 == 0, 'TAR_ALIGNMENT')
    files, kinds, aliases, seen = {}, {}, {}, set()
    offset = count = total = pax_total = 0
    pending_mtime = False
    ended = False
    while offset < len(expanded):
        header = expanded[offset:offset + 512]
        if header == bytes(512):
            require(not pending_mtime and len(expanded) - offset >= 1024 and not any(expanded[offset:]), 'TAR_EOF')
            ended = True
            break
        count += 1
        require(count <= ENTRIES, 'ENTRY_LIMIT')
        is_pax = header[156:157] == b'x'
        require(header[156:157] in (b'0', b'\0', b'5') or (package == 'flutter' and is_pax), 'TAR_TYPE')
        require(header[257:263] == b'ustar\0', 'TAR_FORMAT')
        # No general extension/base256/sparse metadata interpretation.
        for lo, hi in ((100, 108), (108, 116), (116, 124), (124, 136), (136, 148)):
            require(not header[lo] & 0x80, 'TAR_NUMBER')
        for field in (header[:100], header[345:500]):
            if b'\0' in field:
                require(not any(field[field.index(b'\0'):]), 'TAR_NAME_PADDING')
        try:
            info = tarfile.TarInfo.frombuf(header, 'utf-8', 'strict')
        except (tarfile.HeaderError, UnicodeError, ValueError):
            raise SafetyError('TAR_HEADER') from None
        require(0 <= info.size <= FILE, 'FILE_LIMIT')
        start = offset + 512
        end = start + info.size
        following = start + ((info.size + 511) // 512) * 512
        require(following <= len(expanded) and not any(expanded[end:following]), 'TAR_PAYLOAD')
        if is_pax:
            require(not pending_mtime, 'PAX_CONSECUTIVE')
            carrier_name(info.name)
            require(info.size <= PAX_HEADER, 'PAX_LIMIT')
            pax_total += info.size
            require(pax_total <= PAX_TOTAL, 'PAX_LIMIT')
            inert_mtime(expanded[start:end])
            pending_mtime = True
            offset = following
            continue
        # Only an immediately following ordinary file/directory consumes it.
        # The timestamp is not applied to TarInfo or any filesystem attribute.
        pending_mtime = False
        is_dir = info.type == tarfile.DIRTYPE
        parts = path_parts(info.name, is_dir)
        name = '/'.join(parts)
        require(name not in seen, 'DUPLICATE_PATH')
        seen.add(name)
        for i in range(1, len(parts) + 1):
            prefix = '/'.join(parts[:i])
            folded = prefix.casefold()
            require(folded not in aliases or aliases[folded] == prefix, 'PATH_COLLISION')
            aliases[folded] = prefix
            if i < len(parts):
                require(kinds.get(prefix) != 'file', 'PATH_COLLISION')
                kinds[prefix] = 'dir'
        require(kinds.get(name) != 'file' and (is_dir or name not in kinds), 'PATH_COLLISION')
        kinds[name] = 'dir' if is_dir else 'file'
        require(0 <= info.size <= FILE and (not is_dir or info.size == 0), 'FILE_LIMIT')
        total += info.size
        require(total <= CONTENT, 'CONTENT_LIMIT')
        if not is_dir:
            files[name] = expanded[start:end]
        offset = following
    require(ended and bool(files), 'TAR_EOF')
    if package == 'npm':
        require(all(n == 'package' or n.startswith('package/') for n in kinds) and
                all(n.startswith('package/') for n in files), 'NPM_LAYOUT')
        require('package/package.json' in files, 'NPM_LAYOUT')
        manifest = strict_json(files['package/package.json'])
        require(isinstance(manifest, dict) and manifest.get('name') == 'supersosdk', 'NPM_IDENTITY')
        v = version(manifest.get('version'))
    else:
        require(package == 'flutter' and 'pubspec.yaml' in files and
                any(n.startswith('lib/') and n.endswith('.dart') for n in files), 'FLUTTER_LAYOUT')
        require(all(n.startswith('lib/') or n in ('pubspec.yaml', 'LICENSE', 'README.md', 'CHANGELOG.md') for n in files) and
                all(kind != 'dir' or n == 'lib' or n.startswith('lib/') for n, kind in kinds.items()), 'FLUTTER_LAYOUT')
        v = flutter_identity(files['pubspec.yaml'])
    return Archive(data, files, v)


@dataclass(frozen=True)
class Plan:
    root: Path
    output: tuple[str, ...]
    files: dict[str, bytes]
    manifest: dict


def make_plan(root, npm_input, flutter_input, output):
    """Trusted root is the script worktree; tests supply a synthetic worktree."""
    root = Path(root)
    require(root.is_absolute(), 'WORKTREE')
    npm_parts, flutter_parts, out = relative(root, npm_input), relative(root, flutter_input), relative(root, output)
    require(len(out) == 3 and out[:2] == ('.run', 'functions') and
            re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9_.-]{0,79}', out[2]) is not None, 'OUTPUT')
    require(npm_parts != flutter_parts and npm_parts[:3] != out and flutter_parts[:3] != out, 'INPUT_OVERLAP')
    fd = open_root(root)
    try:
        parent = directory(fd, out[:-1])
        try:
            try:
                os.stat(out[-1], dir_fd=parent, follow_symlinks=False)
            except FileNotFoundError:
                pass
            else:
                raise SafetyError('OUTPUT_EXISTS')
        finally:
            os.close(parent)
        npm = archive(read_regular(fd, npm_parts, COMPRESSED), 'npm')
        flutter = archive(read_regular(fd, flutter_parts, COMPRESSED), 'flutter')
        require(sum(len(v) for v in npm.files.values()) + sum(len(v) for v in flutter.files.values()) <= CONTENT, 'CONTENT_LIMIT')
        sources = {n: read_regular(fd, ('acceptance', 'functions-external') + tuple(n.split('/')), FILE) for n in CONSUMERS}
    finally:
        os.close(fd)
    react = strict_json(sources['react/package.json'])
    require(isinstance(react, dict) and react.get('private') is True and isinstance(react.get('dependencies'), dict), 'CONSUMER_MANIFEST')
    react['dependencies']['supersosdk'] = 'file:../archives/npm-candidate.tgz'
    files = {'archives/npm-candidate.tgz': npm.data, 'archives/flutter-candidate.tar.gz': flutter.data}
    files.update({n: data for n, data in sources.items() if n.startswith('react/')})
    files['react/package.json'] = (json.dumps(react, indent=2, ensure_ascii=True) + '\n').encode()
    files.update({'flutter-package/' + n: data for n, data in flutter.files.items()})
    files['flutter-app/lib/main.dart'] = sources['flutter/lib/main.dart']
    files['flutter-app/pubspec.yaml'] = b'''name: functions_candidate
publish_to: none
version: 0.0.0+1
environment:
  sdk: ">=3.3.0 <4.0.0"
dependencies:
  flutter:
    sdk: flutter
  superso_flutter_sdk:
    path: ../flutter-package
flutter:
  uses-material-design: true
'''
    for name in files:
        path_parts(name)  # Include staging prefixes in the effective path bounds.
    manifest = {'schema': 'superso.functions.external-staging/1', 'scope': 'Structure/identity only; no code trust, build, registry or runtime acceptance',
                'limits': LIMITS.copy(), 'packages': {'npm': {'name': 'supersosdk', 'version': npm.package_version, 'sha256': sha(npm.data), 'bytes': len(npm.data)},
                'flutter': {'name': 'superso_flutter_sdk', 'version': flutter.package_version, 'sha256': sha(flutter.data), 'bytes': len(flutter.data)}},
                'consumer_sources': {n: sha(data) for n, data in sorted(sources.items())},
                'files': [{'path': n, 'sha256': sha(data), 'bytes': len(data), 'mode': '0644'} for n, data in sorted(files.items())]}
    files['staging-manifest.json'] = (json.dumps(manifest, indent=2, sort_keys=True) + '\n').encode()
    return Plan(root, out, files, manifest)


def apply(plan):
    """Create only a new owned directory. Failure leaves no accepted marker."""
    fd = open_root(plan.root)
    parent = None
    output_fd = None
    try:
        parent = directory(fd, plan.output[:-1])
        os.mkdir(plan.output[-1], 0o700, dir_fd=parent)  # exclusive: never reuse
        output_fd = os.open(plan.output[-1], os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=parent)
        safe_dir(output_fd)
        for name, data in sorted(plan.files.items()):
            parts = path_parts(name)
            here = os.dup(output_fd)
            try:
                for part in parts[:-1]:
                    try:
                        os.mkdir(part, 0o700, dir_fd=here)
                    except FileExistsError:
                        pass
                    child = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=here)
                    os.close(here)
                    here = child
                    safe_dir(here)
                target = os.open(parts[-1], os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o644, dir_fd=here)
                with os.fdopen(target, 'wb') as stream:
                    os.fchmod(stream.fileno(), 0o644)
                    stream.write(data)
                    stream.flush()
                    os.fsync(stream.fileno())
            finally:
                os.close(here)
        marker = os.open('.functions-sdk-staged', os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600, dir_fd=output_fd)
        with os.fdopen(marker, 'wb') as stream:
            stream.write((sha(plan.files['staging-manifest.json']) + '\n').encode())
            stream.flush()
            os.fsync(stream.fileno())
        os.fsync(output_fd)
        os.fsync(parent)
    except BaseException:
        # Retain new incomplete files for diagnosis; never delete a previous run.
        # No marker is present when staging fails before completion. A failed
        # durability sync also retires the marker and cannot appear accepted.
        if output_fd is not None:
            try:
                os.unlink('.functions-sdk-staged', dir_fd=output_fd)
            except FileNotFoundError:
                pass
        raise
    finally:
        if output_fd is not None:
            os.close(output_fd)
        if parent is not None:
            os.close(parent)
        os.close(fd)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--npm-archive', required=True)
    parser.add_argument('--flutter-archive', required=True)
    parser.add_argument('--output', required=True)
    parser.add_argument('--apply', action='store_true', help='Stage only; never build/install/launch')
    args = parser.parse_args(argv)
    try:
        plan = make_plan(Path(__file__).resolve().parents[2], args.npm_archive, args.flutter_archive, args.output)
        if args.apply:
            apply(plan)
        print(json.dumps({'mode': 'staged' if args.apply else 'dry-run', 'manifest': plan.manifest}, sort_keys=True))
        return 0
    except (SafetyError, OSError, UnicodeError):
        print(json.dumps({'error': 'CANDIDATE_STAGING_UNAVAILABLE'}))
        return 1


if __name__ == '__main__':
    raise SystemExit(main())
