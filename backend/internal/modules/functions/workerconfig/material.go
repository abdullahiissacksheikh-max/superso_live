package workerconfig

import "os"

// ReadServiceFile applies the same inode, mode, size, ownership and alias
// checks as the worker. The caller pins the directory and clears the result.
func ReadServiceFile(root *os.Root, name string, limit int) ([]byte, error) {
	return readRoleCredential(root, name, uint32(os.Geteuid()), limit)
}
