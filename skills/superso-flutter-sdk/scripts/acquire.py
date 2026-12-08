"""Retrieve an exact Superso Flutter pub.dev version and verify its digest."""

from datetime import datetime
from hashlib import sha256
from io import BytesIO
import json
from pathlib import Path, PurePosixPath
import sys
import tarfile
from urllib.request import urlopen
from zoneinfo import ZoneInfo


def download(url):
    with urlopen(url, timeout=30) as response:
        return response.read()


def main():
    if len(sys.argv) != 3:
        raise SystemExit('Usage: acquire.py VERSION NEW_OUTPUT_DIRECTORY')
    version, destination = sys.argv[1:]
    dest = Path(destination)
    dest.mkdir(parents=True)
    registry_url = 'https://pub.dev/api/packages/superso_flutter_sdk'
    registry = json.loads(download(registry_url))
    release = next(v for v in registry['versions'] if v['version'] == version)
    pubspec = release['pubspec']
    if (pubspec['name'], pubspec['version']) != ('superso_flutter_sdk', version):
        raise ValueError('Package identity mismatch')
    archive_url = release['archive_url']
    if not archive_url.startswith('https://pub.dev/api/archives/'):
        raise ValueError('Unexpected archive origin')
    blob = download(archive_url)
    digest = sha256(blob).hexdigest()
    if digest != release['archive_sha256']:
        raise ValueError('Archive digest mismatch')
    (dest / 'package.tgz').write_bytes(blob)
    files = []
    seen = set()
    with tarfile.open(fileobj=BytesIO(blob), mode='r:gz') as archive:
        for member in archive.getmembers():
            relative = PurePosixPath(member.name)
            if (not relative.parts or relative.is_absolute() or '..' in relative.parts
                    or not (member.isdir() or member.isfile())
                    or relative in seen):
                raise ValueError(f'Unexpected archive member {member.name}')
            seen.add(relative)
            if member.isfile():
                with archive.extractfile(member) as source:
                    files.append({'path': str(relative), 'size': member.size,
                                  'sha256': sha256(source.read()).hexdigest()})
        archive.extractall(dest / 'package', filter='data')
    provenance = {
        'package': pubspec['name'], 'version': version,
        'publishedUtc': release['published'],
        'retrievedDate': datetime.now(ZoneInfo('Africa/Nairobi')).date().isoformat(),
        'metadataUrl': registry_url, 'archiveUrl': archive_url,
        'sha256': digest, 'publisherSha256': release['archive_sha256'],
        'archiveBytes': len(blob), 'pubspec': pubspec,
        'files': sorted(files, key=lambda x: x['path']),
    }
    (dest / 'provenance.json').write_text(json.dumps(provenance, indent=2) + '\n')
    print(f"Verified {pubspec['name']} {version} archive {digest}, {len(files)} files")


if __name__ == '__main__':
    main()
