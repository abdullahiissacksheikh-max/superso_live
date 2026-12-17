"""Freeze the Dart path dependency used by a disposable external application."""
import hashlib
import json


def freeze(source, destination):
    library = source / 'lib'
    if source.is_symlink() or library.is_symlink() or not library.is_dir():
        raise ValueError('Expected a local Dart package library')
    destination.mkdir(mode=0o700)
    files = {}
    manifest = source / 'pubspec.yaml'
    for path in [manifest, *sorted(library.rglob('*'))]:
        if path.is_symlink() or not (path.is_dir() or path.is_file()):
            raise ValueError('Unexpected entry in Dart candidate package')
        if path.is_dir():
            continue
        relative = path.relative_to(source)
        target = destination / relative
        target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        data = path.read_bytes()
        with target.open('xb') as stream:
            stream.write(data)
        files[relative.as_posix()] = hashlib.sha256(data).hexdigest()
    manifest_digest = files.pop('pubspec.yaml')
    if not files:
        raise ValueError('Dart candidate has no library files')
    inventory = json.dumps(files, sort_keys=True, separators=(',', ':')).encode()
    return {'lib_files': len(files), 'lib_sha256': hashlib.sha256(inventory).hexdigest(),
            'pubspec_sha256': manifest_digest}
