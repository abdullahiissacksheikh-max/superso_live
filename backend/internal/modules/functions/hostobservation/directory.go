package hostobservation

import (
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"syscall"
)

// Directory is deployment-derived. Never choose it from a ticket, socket or
// environment variable. The physical authority has group read but no write.
func Directory(id uuid.UUID) string {
	return filepath.Join("/var/lib/superso-functions/observations", id.String())
}

func OpenDirectory(id uuid.UUID, gid uint32) (*os.Root, error) {
	path := Directory(id)
	if id == uuid.Nil || gid == 0 || gid == ^uint32(0) {
		return nil, denied
	}
	for parent := path; ; parent = filepath.Dir(parent) {
		info, e := os.Lstat(parent)
		if e != nil || !info.IsDir() || info.Mode().Perm()&0022 != 0 {
			return nil, denied
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Uid != 0 {
			return nil, denied
		}
		if parent == path && (info.Mode()&(os.ModeSetgid|os.ModeSetuid|os.ModeSticky|0777) != os.ModeSetgid|0750 || st.Gid != gid) {
			return nil, denied
		}
		if parent == "/" {
			break
		}
	}
	return os.OpenRoot(path)
}
