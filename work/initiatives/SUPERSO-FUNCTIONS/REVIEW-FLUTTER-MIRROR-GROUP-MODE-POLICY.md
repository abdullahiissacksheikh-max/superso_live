# Mirror group-write preservation — independent policy review

Approved as a narrow inert engineering copy policy, subject to the conditions in the JSON record. This review relies on the reported ordinary compatibility result; no real manifest, installed source, copy or startup was accessed/run by this reviewer.

Preserving an original0664 regular-file mode is reasonable inside a fresh owned0700 root. Under normal POSIX permissions, a group member cannot traverse that private ancestor to access a descendant. Reject world-writable files, suid/sgid/sticky or other special bits and special file types. Keep exact source provenance/fingerprints and independent output inodes; never chmod originals or existing/global directories.

Assert the actual root is a real directory, owned by currenteuid, mode exactly0700 before descendants and before success. Add a positive0664 exact-preservation test and a negative/private-root assertion while retaining the unchanged25synthetic tests and0666/special-mode denials. Directoryprivacy is a POSIX statement, not proof about inherited ACLs, privileged or same-UID writers; applicable filesystem/ACL privacy remains a separate actual activation gate.

No architectural/runtime authority is changed. Code/correction review, actual manifest compatibility, copy, startup, privacy and client qualification are not passed by this policy decision.
