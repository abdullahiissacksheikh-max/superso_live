package gateway

import (
	"context"
	"github.com/google/uuid"
	"io"
	"os"
	"strings"
	"syscall"
	"time"
)

type CleanupResult struct{ Removed, Unreconciled int }

// CleanupOrphans removes only generated, owned encrypted quarantine files older
// than24hours under the exclusive custody lock. Missing key/proof never releases
// a native reservation; it reports Unreconciled for trusted operator recovery.
func (s *Store) CleanupOrphans(ctx context.Context, limit int) (CleanupResult, error) {
	var out CleanupResult
	if s == nil {
		return out, ErrUnavailable
	}
	if limit < 1 || limit > 100 {
		return out, ErrDenied
	}
	release, err := s.lock(ctx, true)
	if err != nil {
		return out, err
	}
	defer release()
	permit, err := s.authorize(ctx, "cleanup", ObjectSpec{})
	if err != nil {
		return out, err
	}
	dir, err := s.data.Open(".")
	if err != nil {
		return out, err
	}
	defer dir.Close()
	seen := 0
	for {
		files, e := dir.Readdir(128)
		for _, info := range files {
			seen++
			if seen > permit.MaxObjects+16 {
				return out, ErrQuota
			}
			if out.Removed >= limit {
				return out, nil
			}
			name := info.Name()
			if !strings.HasPrefix(name, ".tmp-") {
				continue
			}
			id, parseErr := uuid.Parse(strings.TrimPrefix(name, ".tmp-"))
			if parseErr != nil || ".tmp-"+id.String() != name || time.Since(info.ModTime()) < 24*time.Hour {
				continue
			}
			stat, ok := info.Sys().(*syscall.Stat_t)
			if !ok || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || int(stat.Uid) != os.Geteuid() {
				return out, ErrDenied
			}
			f, e := s.data.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
			if e != nil {
				return out, e
			}
			actual, e := f.Stat()
			if e != nil || !os.SameFile(info, actual) {
				f.Close()
				return out, ErrDenied
			}
			spec, proofErr := inspect(ctx, f, s.options.Vault)
			if proofErr == nil {
				_, proofErr = f.Seek(0, io.SeekStart)
			}
			if proofErr == nil {
				proofErr = verify(ctx, f, spec, s.options.Vault)
			}
			f.Close()
			if e = s.data.Remove(name); e != nil {
				return out, e
			}
			if e = syncDir(s.data); e != nil {
				return out, e
			}
			out.Removed++
			if proofErr != nil {
				out.Unreconciled++
				continue
			}
			present := false
			if object, e := openRegular(s.data, fileName(spec)); e == nil {
				proofErr = verify(ctx, object, spec, s.options.Vault)
				object.Close()
				present = proofErr == nil
			} else if !isMissing(e) {
				proofErr = e
			}
			if proofErr != nil {
				out.Unreconciled++
				continue
			}
			if e = s.options.Quota.Reconcile(ctx, spec, present); e != nil {
				out.Unreconciled++
			}
		}
		if e == io.EOF {
			return out, nil
		}
		if e != nil {
			return out, e
		}
	}
}
