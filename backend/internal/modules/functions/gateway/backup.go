package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"os"
	"sort"
	"strings"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"syscall"
	"time"
)

func inspect(ctx context.Context, f *os.File, v Vault) (ObjectSpec, error) {
	h, _, e := readProtectedHeader(ctx, f, v)
	return h.Object, e
}
func objectList(root *os.Root, max int) ([]string, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	names := []string{}
	count := 0
	for {
		files, e := dir.Readdir(128)
		for _, f := range files {
			count++
			if count > max+16 {
				return nil, ErrQuota
			}
			if strings.HasSuffix(f.Name(), ".object") {
				if len(f.Name()) != 71 || !validDigest(strings.TrimSuffix(f.Name(), ".object")) {
					return nil, ErrIntegrity
				}
				names = append(names, f.Name())
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
	}
	sort.Strings(names)
	return names, nil
}

// Backup verifies actual encrypted bytes and full plaintext digest before copying
// ciphertext to the injected approved sink. No plaintext backup file is created.
func (s *Store) Backup(ctx context.Context, sink BackupSink) (Signed, error) {
	if s == nil || nilish(sink) {
		return Signed{}, ErrUnavailable
	}
	release, err := s.lock(ctx, false)
	if err != nil {
		return Signed{}, err
	}
	defer release()
	permit, err := s.authorize(ctx, "backup", ObjectSpec{})
	if err != nil {
		return Signed{}, err
	}
	names, err := objectList(s.data, permit.MaxObjects)
	if err != nil {
		return Signed{}, err
	}
	m := BackupManifest{Version: 1, JournalRoot: s.host.JournalRoot, CreatedAt: time.Now(), Objects: []ObjectSpec{}}
	for _, name := range names {
		f, err := openRegular(s.data, name)
		if err != nil {
			return Signed{}, err
		}
		spec, err := inspect(ctx, f, s.options.Vault)
		if err == nil && fileName(spec) != name {
			err = ErrIntegrity
		}
		if err == nil {
			erased := s.notErased(spec)
			if errors.Is(erased, ErrErased) {
				f.Close()
				continue
			}
			if erased != nil {
				err = erased
			}
		}
		if err == nil {
			_, err = s.authorize(ctx, "backup-object", spec)
		}
		if err == nil {
			_, err = f.Seek(0, io.SeekStart)
		}
		if err == nil {
			err = verify(ctx, f, spec, s.options.Vault)
		}
		if err == nil {
			_, err = f.Seek(0, io.SeekStart)
		}
		if err == nil {
			err = sink.Put(ctx, spec, io.LimitReader(f, cipherBound(spec)))
		}
		f.Close()
		if err != nil {
			return Signed{}, err
		}
		m.Objects = append(m.Objects, spec)
	}
	if _, err = s.authorize(ctx, "backup", ObjectSpec{}); err != nil {
		return Signed{}, err
	}
	raw, err := json.Marshal(m)
	if err != nil || len(raw) > 4<<20 {
		return Signed{}, ErrQuota
	}
	defer clear(raw)
	snapshotID := uuid.NewString()
	encrypted, err := s.options.Vault.SealMetadata(ctx, "backup/"+snapshotID, raw)
	if err != nil {
		return Signed{}, err
	}
	protected, err := json.Marshal(protectedBackup{Protocol: "superso.functions.encrypted-backup/1", ID: snapshotID, Metadata: encrypted})
	if err != nil || len(protected) > 8<<20 {
		return Signed{}, ErrQuota
	}
	signed, err := s.options.Signer.Sign(ctx, "superso.functions.object-backup/1", protected)
	if err != nil || !bytes.Equal(signed.Payload, protected) || verifySigned(signed, s.options.SignerKeys, "superso.functions.object-backup/1") != nil {
		return Signed{}, ErrUnavailable
	}
	if err = sink.Commit(ctx, signed); err != nil {
		return Signed{}, err
	}
	return signed, nil
}

// Restore is disabled for ordinary reads/writes until the entire signed manifest
// is verified against current protected revocations and current external policy.
// The current journal is never restored from the old object backup.
func (s *Store) Restore(ctx context.Context, snapshot Signed, source BackupSource) (RestoreResult, error) {
	var out RestoreResult
	if s == nil || nilish(source) {
		return out, ErrUnavailable
	}
	if verifySigned(snapshot, s.options.SignerKeys, "superso.functions.object-backup/1") != nil || fnruntime.ValidateJSON(snapshot.Payload, 8<<20) != nil {
		return out, ErrIntegrity
	}
	if _, err := s.authorize(ctx, "restore", ObjectSpec{}); err != nil {
		return out, err
	}
	var protected protectedBackup
	decoder := json.NewDecoder(bytes.NewReader(snapshot.Payload))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&protected) != nil || protected.Protocol != "superso.functions.encrypted-backup/1" {
		return out, ErrIntegrity
	}
	snapshotID, err := uuid.Parse(protected.ID)
	if err != nil || snapshotID == uuid.Nil || snapshotID.String() != protected.ID {
		return out, ErrIntegrity
	}
	encoded, _ := json.Marshal(protected)
	if !bytes.Equal(encoded, snapshot.Payload) {
		return out, ErrIntegrity
	}
	plain, err := s.options.Vault.OpenMetadata(ctx, "backup/"+protected.ID, protected.Metadata)
	if err != nil {
		return out, err
	}
	defer clear(plain)
	if fnruntime.ValidateJSON(plain, 4<<20) != nil {
		return out, ErrIntegrity
	}
	var m BackupManifest
	decoder = json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&m) != nil || m.Version != 1 || m.JournalRoot != s.host.JournalRoot || m.CreatedAt.IsZero() || m.CreatedAt.After(time.Now().Add(2*time.Second)) || len(m.Objects) > 10000 {
		return out, ErrIntegrity
	}
	seen := map[string]bool{}
	for _, spec := range m.Objects {
		valid, err := canonical(spec)
		if err != nil || valid != spec || seen[identity(spec)] {
			return out, ErrIntegrity
		}
		seen[identity(spec)] = true
	}
	release, err := s.lock(ctx, true)
	if err != nil {
		return out, err
	}
	defer release()
	permit, err := s.authorize(ctx, "restore", ObjectSpec{})
	if err != nil {
		return out, err
	}
	if len(m.Objects) > permit.MaxObjects {
		return out, ErrQuota
	}
	if err = s.restoreTarget(m, snapshot, permit); err != nil {
		return out, err
	}
	// No overwrite of this crash fence; a prior interrupted restore may resume only
	// with the exact same signed manifest. Its durable marker is a payload hash.
	marker := []byte(digest(snapshot.Payload))
	err = durableFile(s.data, ".restore-incomplete", marker)
	if errors.Is(err, os.ErrExist) {
		f, e := openRegular(s.data, ".restore-incomplete")
		if e != nil {
			return out, ErrDenied
		}
		old, e := io.ReadAll(io.LimitReader(f, 65))
		f.Close()
		if e != nil || !bytes.Equal(old, marker) {
			return out, ErrConflict
		}
	} else if err != nil {
		return out, err
	}
	for _, spec := range m.Objects {
		if e := s.notErased(spec); errors.Is(e, ErrErased) {
			out.SkippedRevoked++
			if e = s.data.Remove(fileName(spec)); e != nil && !isMissing(e) {
				return out, e
			}
			if e = syncDir(s.data); e != nil {
				return out, e
			}
			if e = s.options.Quota.Erased(ctx, spec); e != nil {
				return out, e
			}
			continue
		} else if e != nil {
			return out, e
		}
		if _, err = s.authorize(ctx, "restore-object", spec); err != nil {
			return out, err
		}
		if err = s.restoreOne(ctx, spec, source, permit); err != nil {
			return out, err
		}
		out.Restored++
	}
	if _, err = s.authorize(ctx, "restore", ObjectSpec{}); err != nil {
		return out, err
	}
	if err = s.data.Remove(".restore-incomplete"); err != nil {
		return out, err
	}
	if err = syncDir(s.data); err != nil {
		return out, err
	}
	return out, nil
}
func (s *Store) restoreOne(ctx context.Context, spec ObjectSpec, source BackupSource, permit PolicyClaim) error {
	if f, e := openRegular(s.data, fileName(spec)); e == nil {
		defer f.Close()
		if err := verify(ctx, f, spec, s.options.Vault); err != nil {
			return err
		}
		return s.options.Quota.Reconcile(ctx, spec, true)
	} else if !isMissing(e) {
		return e
	}
	bound := cipherBound(spec)
	if err := s.capacity(permit, bound); err != nil {
		return err
	}
	lease, err := s.options.Quota.Reserve(ctx, spec, bound)
	if err != nil || lease == "" {
		return ErrQuota
	}
	published := false
	defer func() {
		if !published {
			_ = s.options.Quota.Aborted(ctx, lease, spec)
		}
	}()
	input, err := source.Open(ctx, spec)
	if err != nil {
		return err
	}
	defer input.Close()
	temp := ".tmp-" + uuid.NewString()
	f, err := s.data.OpenFile(temp, os.O_RDWR|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer func() { f.Close(); s.data.Remove(temp) }()
	n, err := io.Copy(f, io.LimitReader(input, bound+1))
	if err != nil || n > bound {
		return ErrIntegrity
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err = verify(ctx, f, spec, s.options.Vault); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = s.data.Link(temp, fileName(spec)); err != nil {
		return ErrConflict
	}
	published = true
	if err = s.data.Remove(temp); err != nil {
		return err
	}
	if err = syncDir(s.data); err != nil {
		return err
	}
	return s.options.Quota.Published(ctx, lease, spec)
}

// Fresh roots contain only the custody lock. Resume requires this exact signed
// ciphertext snapshot fence; existing published objects must all be manifested.
// This check precedes fence creation, preserving a working root on bad overlays.
func (s *Store) restoreTarget(m BackupManifest, snapshot Signed, permit PolicyClaim) error {
	expected := []byte(digest(snapshot.Payload))
	resume := false
	if marker, err := openRegular(s.data, ".restore-incomplete"); err == nil {
		raw, e := io.ReadAll(io.LimitReader(marker, 65))
		marker.Close()
		if e != nil || !bytes.Equal(raw, expected) {
			return ErrConflict
		}
		resume = true
	} else if !isMissing(err) {
		return ErrDenied
	}
	allowed := map[string]bool{}
	for _, spec := range m.Objects {
		allowed[fileName(spec)] = true
	}
	dir, err := s.data.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	count := 0
	for {
		entries, e := dir.Readdir(128)
		for _, entry := range entries {
			count++
			if count > permit.MaxObjects+16 {
				return ErrQuota
			}
			if !entry.Mode().IsRegular() || entry.Mode().Perm() != 0600 {
				return ErrDenied
			}
			name := entry.Name()
			if name == "custody.lock" {
				continue
			}
			if !resume {
				return ErrConflict
			}
			if name == ".restore-incomplete" || allowed[name] {
				continue
			}
			if strings.HasPrefix(name, ".tmp-") {
				id, parseErr := uuid.Parse(strings.TrimPrefix(name, ".tmp-"))
				if parseErr == nil && ".tmp-"+id.String() == name {
					continue
				}
			}
			return ErrConflict
		}
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
	}
}
