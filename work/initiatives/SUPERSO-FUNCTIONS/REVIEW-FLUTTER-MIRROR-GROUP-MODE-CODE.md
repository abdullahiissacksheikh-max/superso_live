# Mirror group-mode code delta — independent review

Scoped PASSED:27synthetic methods,0failure/skip, all4source/fixture hashes stable before/after. No real manifest/source/copy/startup or held gates were accessed/run. Historical25-method review remains tied to its earlier1a04source; this new result covers1896source and updated18author+8originalreviewer+1supplemental tests.

The mode predicate now accepts manifest-bound group-write regular files, preserving their exact modes, while world-write and special bits remain rejected. New owned_root checks the actual root is a real currenteuid-owned exact0700 directory, with canonical unaliased path and stable dev/inode; checks occur after freshcreation and before ready. Failure-marker writes also revalidate the private original root and are omitted if it was replaced/weakened. Existing source/path/hash/size/mode/mtime/inode checks are unchanged.

The0664positive preserves both original and copiedmode within0700; the weakened-root negative denies ready. All prior FM01–08 reviewer cases remain unchanged and pass. No further finding in this bounded delta. POSIX directoryprivacy is not an inherited-ACL or privileged/sameUID isolation claim. Real-manifest compatibility, actual copying, privacy/startup and client tests remain separate gates.

Source/results/freeze: `.run/functions/flutter-mirror-independent/group-mode-frozen-review.json`. Root owns source task lifecycle integration.
