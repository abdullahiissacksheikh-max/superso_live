#!/usr/bin/env python3
"""Inert finite Flutter mirror writer. Real copying needs separate review/release.

No tool, Git, dependency, shell, network or user configuration is executed/read.
Default CLI output is a metadata plan. Source roots are fixed in the CLI.
"""
from __future__ import annotations
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import stat
from urllib.parse import unquote, urljoin, urlsplit

MAX_FILES = 20000
MAX_BYTES = 2 * 1024**3
MAX_MANIFEST = 12 * 1024**2
PUBLIC_NAME = re.compile(r"[a-zA-Z0-9_]+-[a-zA-Z0-9_.+\-]+\Z")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def plain_path(value):
    if not isinstance(value, str) or '\0' in value:
        raise ValueError('invalid path')
    p = Path(value)
    if not p.is_absolute() or '..' in p.parts or str(p) != value:
        raise ValueError('noncanonical path')
    return p


class Plan:
    def __init__(self, document, flutter_root, public_parent):
        self.document = document
        self.flutter = plain_path(str(flutter_root))
        self.public_parent = plain_path(str(public_parent))
        roots = document['released_public_roots']
        if not isinstance(roots, list) or not roots or len(roots) > 200 or len(set(roots)) != len(roots):
            raise ValueError('invalid public roots')
        self.public = [plain_path(x) for x in roots]
        if any(p.parent != self.public_parent or not PUBLIC_NAME.fullmatch(p.name) for p in self.public):
            raise ValueError('unapproved public root')
        self.files = document['regular_files']
        self.links = document['symlinks']
        self.dirs = document['directory_metadata']
        if not isinstance(self.files, list) or not 0 < len(self.files) <= MAX_FILES or len(self.dirs) > 5000 or len(self.links) > 32:
            raise ValueError('manifest limit')
        self.records = {}
        total = 0
        for record in self.files:
            path = plain_path(record['path'])
            dest = self.destination(path)
            size = record['bytes']
            mode = int(record['mode'], 8)
            if type(size) is not int or not 0 <= size <= 512 * 1024**2 or mode & ~0o777 or mode & 0o002:
                raise ValueError('invalid file size or permissions')
            if not re.fullmatch(r'[0-9a-f]{64}', record['sha256']) or type(record['mtime_ns']) is not int or record['mtime_ns'] < 0:
                raise ValueError('invalid fingerprint')
            if dest in self.records:
                raise ValueError('duplicate output')
            self.records[dest] = record
            total += size
        if total > MAX_BYTES:
            raise ValueError('aggregate limit')
        self.total = total
        self.directory_paths = set()
        for record in self.dirs:
            dest = self.destination(plain_path(record['path']), is_directory=True)
            if dest in self.records or dest in self.directory_paths:
                raise ValueError('directory collision')
            self.directory_paths.add(dest)
        self.link_targets = {}
        for record in self.links:
            dest = self.destination(plain_path(record['path']))
            target = record['target_unfollowed']
            if not isinstance(target, str) or not target or '\0' in target or Path(target).is_absolute():
                raise ValueError('invalid link')
            if dest in self.records or dest in self.directory_paths or dest in self.link_targets:
                raise ValueError('link collision')
            self.link_targets[dest] = target
        for dest in self.link_targets:
            self.resolve_link(dest)
        # No file/link may live beneath another file or link.
        for dest in set(self.records) | self.directory_paths | set(self.link_targets):
            if any(p in self.records or p in self.link_targets for p in dest.parents):
                raise ValueError('non-directory ancestor')

    def destination(self, source, is_directory=False):
        if source.is_relative_to(self.flutter):
            rel = source.relative_to(self.flutter)
            parts = rel.parts
            if '.git' in parts:
                if not parts or parts[0] != '.git':
                    raise ValueError('nested Git metadata')
                git = parts[1:]
                root_files = [('HEAD',), ('index',), ('packed-refs',)]
                refs = len(git) >= 3 and git[0] == 'refs' and git[1] in ('heads', 'tags', 'remotes') and all(re.fullmatch(r'[A-Za-z0-9_.-]+', x) for x in git[2:])
                pack = len(git) == 3 and git[:2] == ('objects', 'pack') and (git[2] == 'multi-pack-index' or re.fullmatch(r'pack-[0-9a-f]{40}\.(?:pack|idx|rev)', git[2]))
                structural_directory = is_directory and (git in [(), ('objects',), ('objects', 'pack'), ('refs',), ('refs', 'heads'), ('refs', 'tags'), ('refs', 'remotes')] or (len(git) >= 3 and git[0] == 'refs' and git[1] in ('heads', 'tags', 'remotes') and all(re.fullmatch(r'[A-Za-z0-9_.-]+', x) for x in git[2:])))
                if not (structural_directory if is_directory else (git in root_files or refs or pack)):
                    raise ValueError('unapproved Git metadata')
            else:
                prefixes = ['bin/internal', 'packages/flutter_tools', 'packages/flutter', 'packages/flutter_test', 'bin/cache/dart-sdk', 'bin/cache/artifacts/engine/darwin-x64', 'bin/cache/artifacts/material_fonts', 'bin/cache/pkg/sky_engine', 'bin/cache/pkg/flutter_gpu', 'bin/cache/artifacts/engine/common']
                cache_names = {'.dartignore', 'LICENSE.dart_sdk_archive.md', 'android-internal-build-artifacts.stamp', 'android-sdk.stamp', 'engine-dart-sdk.stamp', 'engine.realm', 'engine.stamp', 'engine_stamp.json', 'engine_stamp.stamp', 'flutter.version.json', 'flutter_sdk.stamp', 'flutter_tools.snapshot', 'flutter_tools.stamp', 'flutter_version_check.stamp', 'flutter_web_sdk.stamp', 'font-subset.stamp', 'gradle_wrapper.stamp', 'ios-deploy.stamp', 'ios-sdk.stamp', 'libimobiledevice.stamp', 'libimobiledeviceglue.stamp', 'libplist.stamp', 'libusbmuxd.stamp', 'linux-sdk.stamp', 'lockfile', 'macos-sdk.stamp', 'material_fonts.stamp', 'openssl.stamp', 'windows-sdk.stamp'}
                top_cache = rel.parent == Path('bin/cache') and rel.name in cache_names
                if not (rel in (Path('bin/flutter'), Path('bin/dart')) or top_cache or any(rel.is_relative_to(x) for x in map(Path, prefixes))):
                    raise ValueError('unapproved installed path')
            return Path('flutter') / rel
        for root in self.public:
            if source.is_relative_to(root):
                relative = source.relative_to(root)
                if '.git' in relative.parts:
                    raise ValueError('public package Git metadata')
                return Path('pub-cache/hosted/pub.dev') / root.name / relative
        raise ValueError('source outside approved roots')

    def resolve_link(self, value):
        parts = list(value.parts)
        for _ in range(40):
            changed = False
            for i in range(1, len(parts) + 1):
                prefix = Path(*parts[:i])
                if prefix in self.link_targets:
                    expanded = list(prefix.parent.parts) + list(Path(self.link_targets[prefix]).parts) + parts[i:]
                    parts = []
                    for bit in expanded:
                        if bit == '..':
                            if not parts:
                                raise ValueError('escaping link')
                            parts.pop()
                        elif bit != '.':
                            parts.append(bit)
                    changed = True
                    break
            if not changed:
                result = Path(*parts)
                if result not in self.records and result not in self.directory_paths:
                    raise ValueError('unclosed link')
                return result
        raise ValueError('link cycle')


def open_parent(path):
    """Retain a directory fd, rejecting aliases at every source ancestor."""
    fd = os.open('/', os.O_RDONLY | os.O_DIRECTORY)
    try:
        for bit in path.parts[1:-1]:
            child = os.open(bit, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=fd)
            os.close(fd)
            fd = child
        return fd
    except BaseException:
        os.close(fd)
        raise


def open_source(path):
    """Open every source ancestor and final regular file without aliases."""
    parent = open_parent(path)
    try:
        return os.open(path.name, os.O_RDONLY | os.O_NOFOLLOW, dir_fd=parent)
    finally:
        os.close(parent)


def fingerprint(st):
    return st.st_size, stat.S_IMODE(st.st_mode), st.st_mtime_ns


def owned_root(path, identity=None):
    observed = path.lstat()
    if not stat.S_ISDIR(observed.st_mode) or observed.st_uid != os.geteuid() or stat.S_IMODE(observed.st_mode) != 0o700 or path.resolve() != path:
        raise ValueError('mirror root must remain owned private0700 without aliases')
    found = observed.st_dev, observed.st_ino
    if identity is not None and identity != found:
        raise ValueError('mirror root identity changed')
    return found


def materialize(plan, output):
    """Create only a fresh root. Preserve failed partial roots for review."""
    if output.exists() or output.is_symlink() or not output.parent.is_dir() or output.parent.resolve() != output.parent:
        raise ValueError('output must be fresh under a canonical existing parent')
    output.mkdir(mode=0o700)
    identity = owned_root(output)
    try:
        for rel in sorted(plan.directory_paths, key=lambda x: len(x.parts)):
            (output / rel).mkdir(parents=True, exist_ok=True, mode=0o700)
        for rel, record in plan.records.items():
            source = plain_path(record['path'])
            target = output / rel
            target.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
            source_fd = open_source(source)
            try:
                before = os.fstat(source_fd)
                expected = record['bytes'], int(record['mode'], 8), record['mtime_ns']
                if not stat.S_ISREG(before.st_mode) or fingerprint(before) != expected:
                    raise ValueError('source metadata changed')
                output_fd = os.open(target, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
                h = hashlib.sha256()
                copied = 0
                try:
                    with os.fdopen(os.dup(source_fd), 'rb') as reader, os.fdopen(os.dup(output_fd), 'wb') as writer:
                        while chunk := reader.read(1024 * 1024):
                            copied += len(chunk)
                            if copied > record['bytes']:
                                raise ValueError('source grew beyond bound')
                            h.update(chunk)
                            writer.write(chunk)
                        writer.flush()
                        os.fsync(writer.fileno())
                    if copied != record['bytes'] or h.hexdigest() != record['sha256'] or fingerprint(os.fstat(source_fd)) != expected:
                        raise ValueError('source bytes changed')
                    os.fchmod(output_fd, expected[1])
                    os.utime(output_fd, ns=(record['mtime_ns'], record['mtime_ns']))
                    output_stat = os.fstat(output_fd)
                    if output_stat.st_ino == before.st_ino and output_stat.st_dev == before.st_dev:
                        raise ValueError('shared source inode')
                    current_source_fd = open_source(source)
                    try:
                        current_source = os.fstat(current_source_fd)
                        if (current_source.st_dev, current_source.st_ino) != (before.st_dev, before.st_ino) or fingerprint(current_source) != expected:
                            raise ValueError('source path identity changed')
                    finally:
                        os.close(current_source_fd)
                    current_output = target.lstat()
                    if not stat.S_ISREG(current_output.st_mode) or (current_output.st_dev, current_output.st_ino) != (output_stat.st_dev, output_stat.st_ino):
                        raise ValueError('output path identity changed')
                finally:
                    os.close(output_fd)
            finally:
                os.close(source_fd)
            if digest(target.read_bytes()) != record['sha256'] or fingerprint(target.stat()) != expected:
                raise ValueError('output mismatch')
        for rel, target in plan.link_targets.items():
            record = next(x for x in plan.links if plan.destination(plain_path(x['path'])) == rel)
            source = plain_path(record['path'])
            parent = open_parent(source)
            try:
                observed = os.stat(source.name, dir_fd=parent, follow_symlinks=False)
                original_target = os.readlink(source.name, dir_fd=parent)
                after = os.stat(source.name, dir_fd=parent, follow_symlinks=False)
                if not stat.S_ISLNK(observed.st_mode) or original_target != target or observed.st_mtime_ns != record['mtime_ns'] or (observed.st_dev, observed.st_ino, observed.st_mtime_ns) != (after.st_dev, after.st_ino, after.st_mtime_ns):
                    raise ValueError('source link changed')
                current_parent = open_parent(source)
                try:
                    a, b = os.fstat(parent), os.fstat(current_parent)
                    if (a.st_dev, a.st_ino) != (b.st_dev, b.st_ino):
                        raise ValueError('source link parent identity changed')
                finally:
                    os.close(current_parent)
            finally:
                os.close(parent)
            (output / rel).parent.mkdir(parents=True, exist_ok=True, mode=0o700)
            os.symlink(target, output / rel)
        rewrite = rebase_tool_config(plan, output)
        ready = {'files': len(plan.files), 'bytes': plan.total, 'links': len(plan.links), 'derived_package_config': rewrite, 'qualification': 'copy only; tool startup remains unqualified'}
        owned_root(output, identity)
        with (output / 'MIRROR_READY.json').open('x') as f:
            json.dump(ready, f, indent=2)
            f.write('\n')
        return ready
    except Exception:
        try:
            owned_root(output, identity)
            with (output / 'MIRROR_FAILED').open('x') as f:
                f.write('Mirror incomplete; do not use. Preserve for review.\n')
        except (ValueError, OSError):
            pass  # Never follow a replaced or weakened root to write a marker.
        raise


def rebase_tool_config(plan, output):
    rel = Path('flutter/packages/flutter_tools/.dart_tool/package_config.json')
    if rel not in plan.records:
        raise ValueError('tool package config missing')
    source_config = Path(plan.records[rel]['path'])
    target = output / rel
    original = target.read_bytes()
    if len(original) > 1024 * 1024:
        raise ValueError('package config limit')
    config = json.loads(original)
    packages = config['packages']
    if not isinstance(packages, list) or len(packages) > 200:
        raise ValueError('package count limit')
    seen = set()
    for package in packages:
        name = package['name']
        if name in seen or package.get('packageUri') != 'lib/':
            raise ValueError('package semantics')
        seen.add(name)
        uri = urlsplit(urljoin(source_config.parent.as_uri() + '/', package['rootUri']))
        if uri.scheme != 'file' or uri.netloc or uri.query or uri.fragment:
            raise ValueError('package URI')
        old_root = Path(os.path.normpath(unquote(uri.path)))
        if old_root != plan.flutter / 'packages/flutter_tools' and old_root not in plan.public:
            raise ValueError('unknown package root')
        new_root = output / plan.destination(old_root)
        package['rootUri'] = Path(os.path.relpath(new_root, target.parent)).as_posix() + '/'
    derived = (json.dumps(config, indent=2, ensure_ascii=True) + '\n').encode()
    temporary = target.with_name(target.name + '.derived')
    with temporary.open('xb') as f:
        f.write(derived)
        f.flush()
        os.fsync(f.fileno())
    os.replace(temporary, target)  # owned copied file only; new truthful mtime
    return {'original_sha256': digest(original), 'derived_sha256': digest(derived), 'packages': len(packages), 'pub_run': False, 'mtime_preserved': False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--manifest', required=True, type=Path)
    parser.add_argument('--sha256', required=True)
    parser.add_argument('--output', type=Path)
    parser.add_argument('--apply', action='store_true')
    args = parser.parse_args()
    manifest = plain_path(str(args.manifest.absolute()))
    repository = Path(__file__).resolve().parents[2]
    if not manifest.is_relative_to(repository):
        raise ValueError('manifest must be inside worktree')
    try:
        fd = open_source(manifest)
    except OSError as error:
        raise ValueError('manifest alias or inaccessible path') from error
    try:
        before = os.fstat(fd)
        if not stat.S_ISREG(before.st_mode) or not 0 < before.st_size <= MAX_MANIFEST:
            raise ValueError('manifest limit or type')
        with os.fdopen(os.dup(fd), 'rb') as reader:
            data = reader.read(MAX_MANIFEST + 1)
        after = os.fstat(fd)
        current = manifest.lstat()
        if len(data) != before.st_size or len(data) > MAX_MANIFEST or fingerprint(before) != fingerprint(after) or (current.st_dev, current.st_ino) != (before.st_dev, before.st_ino):
            raise ValueError('manifest changed')
    finally:
        os.close(fd)
    if digest(data) != args.sha256:
        raise ValueError('manifest identity mismatch')
    plan = Plan(json.loads(data), Path('/opt/homebrew/share/flutter'), Path.home() / '.pub-cache/hosted/pub.dev')
    if not args.apply:
        print(json.dumps({'dry_run': True, 'files': len(plan.files), 'bytes': plan.total, 'copy': False}))
        return
    parent = Path(__file__).resolve().parents[2] / '.run/functions'
    if args.output is None or args.output.parent != parent or args.output.name in ('', '.', '..'):
        raise ValueError('apply requires a fresh direct child of worktree .run/functions')
    print(json.dumps(materialize(plan, args.output)))


if __name__ == '__main__':
    main()
