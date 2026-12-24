package artifactchain

import (
	"errors"
	"os"
	"syscall"
)

// checkOwner re-reads the open file and requires exactly mode and group gid.
func checkOwner(f *os.File, mode os.FileMode, gid uint32) error {
	fi, e := f.Stat()
	if e != nil {
		return e
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st.Gid != gid || fi.Mode().Perm() != mode {
		return errors.New("owner")
	}
	return nil
}
