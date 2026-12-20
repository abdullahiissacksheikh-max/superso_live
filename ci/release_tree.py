"""Measure an immutable installed release against controller-owned expectations."""
import hashlib
import json
import os
from pathlib import Path
import re
import stat


def require(ok):
    if not ok:
        raise ValueError('installed release rejected')


def inventory(root, files, executables):
    """Run under the host lock. The parent and mount namespace are host-controlled."""
    root = Path(root)
    require(root.is_absolute() and root.resolve(strict=True) == root)
    require(files and set(executables) <= files.keys())
    directories = {'.'}
    for name, pin in files.items():
        path = Path(name)
        require(re.fullmatch(r'[a-zA-Z0-9_.-]+(?:/[a-zA-Z0-9_.-]+)*', name)
                and not {'.', '..'}.intersection(name.split('/'))
                and re.fullmatch('[a-f0-9]{64}', pin))
        directories.update(map(str, path.parents))
    require(not directories.intersection(files))
    flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    uid = os.geteuid()
    entries = {}

    def visit(fd, name, device):
        before = os.fstat(fd)
        directory = name in directories
        mode = 0o555 if directory or name in executables else 0o444
        require(before.st_dev == device and before.st_uid == uid
                and stat.S_IMODE(before.st_mode) == mode)
        if directory:
            require(stat.S_ISDIR(before.st_mode))
            entries[name] = ['directory', mode]
            for child in sorted(os.listdir(fd)):
                rel = child if name == '.' else name + '/' + child
                require(rel in directories or rel in files)
                meta = os.stat(child, dir_fd=fd, follow_symlinks=False)
                require(stat.S_ISDIR(meta.st_mode) if rel in directories else stat.S_ISREG(meta.st_mode))
                sub = os.open(child, flags | (os.O_DIRECTORY if rel in directories else 0), dir_fd=fd)
                try:
                    require(os.path.samestat(meta, os.fstat(sub)))
                    visit(sub, rel, device)
                finally:
                    os.close(sub)
        else:
            require(stat.S_ISREG(before.st_mode) and before.st_nlink == 1)
            h = hashlib.sha256()
            while block := os.read(fd, 1024 * 1024):
                h.update(block)
            require(h.hexdigest() == files[name])
            entries[name] = ['file', mode, h.hexdigest()]
        after = os.fstat(fd)
        require(before.st_ctime_ns == after.st_ctime_ns and before.st_mtime_ns == after.st_mtime_ns
                and before.st_size == after.st_size)

    fd = os.open(root, flags | os.O_DIRECTORY)
    try:
        st = os.fstat(fd)
        visit(fd, '.', st.st_dev)
        require(os.path.samestat(st, root.lstat()))
    finally:
        os.close(fd)
    require(entries.keys() == directories | files.keys())
    return hashlib.sha256(json.dumps(entries, sort_keys=True, separators=(',', ':')).encode()).hexdigest()


def owner_tree(root):
    from portal_receipt import FILES, REVISION
    require(Path(root).name == REVISION)
    return inventory(root, FILES, {'api', 'migrate'})
