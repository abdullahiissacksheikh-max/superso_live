# Independent protected credential reader source review

The scoped source review passed for credentials.go SHA-256 5c7b73237506a0c60ba54e2aa4e7e6e8d1663e47e63660663ea00cd8388a5dd4 and credentials_test.go SHA-256 f6fc3a3cd109ad97b2c6c5287082b877d7b0c64cd6ef54f72e8626250f7b3208. See .run/functions/worker-credential-reader-author/frozen-source.json for exact source identity. Five synthetic fixture methods are authored and unrun.

The reader is Linux/Darwin-specific and accepts only an already trusted directory handle, a bounded basename and the explicit effective UID. The pre-open check rejects an existing non-regular, symlink, non-owner or multiply linked file. O_NOFOLLOW and the nonblocking descriptor flags preserve the path boundary and avoid waiting on a race to a FIFO. Before reading, the descriptor must match the preflight inode, owner, size, mode and modification time. The postflight repeats file identity checks. Reads are bounded to the configured cap plus one byte, with failed buffers cleared and errors free of secret values and paths.

The same-UID process and directory-handle provenance remain caller trust obligations. These checks do not establish ACL safety, hostile same-UID resistance, target systemd credential directory compatibility or any activation authority. No real file was opened, no tests or Go compiler ran, and no credentials were retrieved.
