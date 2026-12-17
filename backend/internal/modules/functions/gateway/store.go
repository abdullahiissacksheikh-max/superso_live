package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"os"
	"superso.io/core/internal/modules/functions/buildplane"
	"syscall"
	"time"
)

func (s *Store) receipt(ctx context.Context, op string, spec ObjectSpec) (Signed, error) {
	permit, err := s.authorize(ctx, op, spec)
	if err != nil {
		return Signed{}, err
	}
	if err := s.notErased(spec); err != nil {
		return Signed{}, err
	}
	if err = s.currentKeys(ctx, spec); err != nil {
		return Signed{}, err
	}
	now := time.Now()
	payload, _ := json.Marshal(ObjectReceipt{Object: spec, EncryptionProtocol: Protocol, EvidenceSHA256: permit.EvidenceSHA256, IssuedAt: now, ExpiresAt: permit.ExpiresAt})
	signed, err := s.options.Signer.Sign(ctx, "superso.functions.private-object/1", payload)
	if err != nil || !bytes.Equal(signed.Payload, payload) || verifySigned(signed, s.options.SignerKeys, "superso.functions.private-object/1") != nil {
		return Signed{}, ErrUnavailable
	}
	if err = s.currentKeys(ctx, spec); err != nil {
		return Signed{}, err
	}
	if _, err = s.authorize(ctx, op, spec); err != nil {
		return Signed{}, err
	}
	if err = s.notErased(spec); err != nil {
		return Signed{}, err
	}
	return signed, nil
}
func (s *Store) currentKeys(ctx context.Context, spec ObjectSpec) error {
	f, err := openRegular(s.data, fileName(spec))
	if err != nil {
		return err
	}
	defer f.Close()
	h, _, err := readProtectedHeader(ctx, f, s.options.Vault)
	if err != nil {
		return err
	}
	if h.Object != spec {
		return ErrIntegrity
	}
	return s.options.Vault.Check(ctx, spec, h.Wrapped.KeyID)
}
func (s *Store) Put(ctx context.Context, spec ObjectSpec, input io.Reader) (out Signed, retErr error) {
	if s == nil || nilish(input) {
		return out, ErrUnavailable
	}
	spec, err := canonical(spec)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	release, err := s.lock(ctx, true)
	if err != nil {
		return out, err
	}
	defer release()
	permit, err := s.authorize(ctx, "put", spec)
	if err != nil {
		return out, err
	}
	if err = s.notErased(spec); err != nil {
		return out, err
	}
	// Conservative encrypted overhead includes canonical header, final tag and every
	// chunk's length/tag. Counters concern physical custody, never customer billing.
	physicalBound := cipherBound(spec)
	lease, err := s.options.Quota.Reserve(ctx, spec, physicalBound)
	if err != nil || lease == "" {
		return out, ErrQuota
	}
	published := false
	defer func() {
		if !published {
			_ = s.options.Quota.Aborted(ctx, lease, spec)
		}
	}()
	name := fileName(spec)
	if existing, e := openRegular(s.data, name); e == nil {
		defer existing.Close()
		if e = verify(ctx, existing, spec, s.options.Vault); e != nil {
			return out, ErrConflict
		}
		if e = existing.Sync(); e != nil {
			return out, e
		}
		if e = syncDir(s.data); e != nil {
			return out, e
		}
		published = true
		if e = s.options.Quota.Published(ctx, lease, spec); e != nil {
			return out, ErrUnavailable
		}
		return s.receipt(ctx, "put", spec)
	} else if !isMissing(e) {
		return out, e
	}
	if err = s.capacity(permit, physicalBound); err != nil {
		return out, err
	}
	temp := ".tmp-" + uuid.NewString()
	f, err := s.data.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return out, err
	}
	defer func() { f.Close(); s.data.Remove(temp) }()
	if err = encode(ctx, f, spec, s.options.Vault, input); err != nil {
		return out, err
	}
	if err = f.Sync(); err != nil {
		return out, err
	}
	if err = f.Close(); err != nil {
		return out, err
	}
	// Reopen durable encrypted quarantine under CURRENT metadata/wrap key
	// policy. Revocation during input consumption cannot publish a new object.
	checked, e := openRegular(s.data, temp)
	if e != nil {
		return out, e
	}
	e = verify(ctx, checked, spec, s.options.Vault)
	checked.Close()
	if e != nil {
		return out, e
	}
	if err = s.data.Link(temp, name); err != nil {
		return out, ErrConflict
	}
	published = true
	if err = s.data.Remove(temp); err != nil {
		return out, err
	}
	if err = syncDir(s.data); err != nil {
		return out, err
	}
	if err = s.options.Quota.Published(ctx, lease, spec); err != nil {
		return out, ErrUnavailable
	}
	return s.receipt(ctx, "put", spec)
}
func (s *Store) Stat(ctx context.Context, spec ObjectSpec) (Signed, error) {
	if s == nil {
		return Signed{}, ErrUnavailable
	}
	spec, err := canonical(spec)
	if err != nil {
		return Signed{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	release, err := s.lock(ctx, false)
	if err != nil {
		return Signed{}, err
	}
	defer release()
	if _, err = s.authorize(ctx, "stat", spec); err != nil {
		return Signed{}, err
	}
	if err = s.notErased(spec); err != nil {
		return Signed{}, err
	}
	f, err := openRegular(s.data, fileName(spec))
	if err != nil {
		return Signed{}, err
	}
	defer f.Close()
	if err = verify(ctx, f, spec, s.options.Vault); err != nil {
		return Signed{}, err
	}
	if err = f.Sync(); err != nil {
		return Signed{}, err
	}
	if err = syncDir(s.data); err != nil {
		return Signed{}, err
	}
	return s.receipt(ctx, "stat", spec)
}
func (s *Store) Open(ctx context.Context, spec ObjectSpec) (io.ReadCloser, Signed, error) {
	if s == nil {
		return nil, Signed{}, ErrUnavailable
	}
	spec, err := canonical(spec)
	if err != nil {
		return nil, Signed{}, err
	}
	release, err := s.lock(ctx, false)
	if err != nil {
		return nil, Signed{}, err
	}
	owned := true
	defer func() {
		if owned {
			release()
		}
	}()
	permit, err := s.authorize(ctx, "open", spec)
	if err != nil {
		return nil, Signed{}, err
	}
	if err = s.notErased(spec); err != nil {
		return nil, Signed{}, err
	}
	readCtx, cancel := context.WithDeadline(ctx, permit.ExpiresAt)
	defer func() {
		if owned {
			cancel()
		}
	}()
	f, err := openRegular(s.data, fileName(spec))
	if err != nil {
		return nil, Signed{}, err
	}
	defer func() {
		if owned {
			f.Close()
		}
	}()
	if err = verify(readCtx, f, spec, s.options.Vault); err != nil {
		return nil, Signed{}, err
	}
	if err = f.Sync(); err != nil {
		return nil, Signed{}, err
	}
	if err = syncDir(s.data); err != nil {
		return nil, Signed{}, err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, Signed{}, err
	}
	reader, err := newDecrypt(readCtx, f, spec, s.options.Vault, nil, func() { cancel(); release() })
	if err != nil {
		return nil, Signed{}, err
	}
	reader.check = func() error {
		if e := s.notErased(spec); e != nil {
			return e
		}
		if e := s.options.Vault.Check(readCtx, spec, reader.h.Wrapped.KeyID); e != nil {
			return e
		}
		_, e := s.authorize(readCtx, "open", spec)
		return e
	}
	receipt, err := s.receipt(readCtx, "open", spec)
	if err != nil {
		return nil, Signed{}, err
	}
	// Expiring file/lock custody prevents abandoned authorized readers from holding
	// storage resources beyond their original signed authorization lease.
	reader.mu.Lock()
	timer := time.AfterFunc(time.Until(permit.ExpiresAt), func() { reader.Close() })
	reader.timerStop = timer.Stop
	reader.mu.Unlock()
	owned = false
	return reader, receipt, nil
}
func projectMarker(spec ObjectSpec) string {
	return digest([]byte(spec.ProjectID.String())) + ".project"
}
func (s *Store) marker(name string, spec ObjectSpec, project bool) error {
	f, err := openRegular(s.journal, name)
	if isMissing(err) {
		return nil
	}
	if err != nil {
		return ErrDenied
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (16<<10)+1))
	if err != nil || len(raw) > 16<<10 {
		return ErrDenied
	}
	var signed Signed
	if json.Unmarshal(raw, &signed) != nil || verifySigned(signed, s.options.JournalKeys, "superso.functions.object-erasure/1") != nil {
		return ErrDenied
	}
	var record tombstone
	if json.Unmarshal(signed.Payload, &record) != nil || record.Version != 1 || record.ProjectID != spec.ProjectID.String() || (!project && record.Environment != spec.Environment) || (project && record.Environment != "*") || record.ErasedAt.IsZero() {
		return ErrDenied
	}
	if project && record.ObjectID != "" || !project && record.ObjectID != spec.ID.String() {
		return ErrDenied
	}
	return ErrErased
}
func (s *Store) notErased(spec ObjectSpec) error {
	if e := s.marker(projectMarker(spec), spec, true); e != nil {
		return e
	}
	return s.marker(identity(spec)+".erased", spec, false)
}
func (s *Store) writeMarker(ctx context.Context, spec ObjectSpec, project bool) error {
	name := identity(spec) + ".erased"
	id := spec.ID.String()
	if project {
		name = projectMarker(spec)
		id = ""
	}
	if e := s.marker(name, spec, project); errors.Is(e, ErrErased) {
		return nil
	} else if e != nil {
		return e
	}
	environment := spec.Environment
	if project {
		environment = "*"
	}
	raw, _ := json.Marshal(tombstone{Version: 1, ObjectID: id, ProjectID: spec.ProjectID.String(), Environment: environment, ErasedAt: time.Now()})
	signed, err := s.options.JournalSigner.Sign(ctx, "superso.functions.object-erasure/1", raw)
	if err != nil {
		return ErrUnavailable
	}
	if !bytes.Equal(signed.Payload, raw) || verifySigned(signed, s.options.JournalKeys, "superso.functions.object-erasure/1") != nil {
		return ErrUnavailable
	}
	encoded, _ := json.Marshal(signed)
	if err = durableFile(s.journal, name, encoded); errors.Is(err, os.ErrExist) {
		if e := s.marker(name, spec, project); errors.Is(e, ErrErased) {
			return nil
		}
	}
	return err
}

// Delete persists protected erasure intent BEFORE unlink. A failed unlink or
// quota reconciliation remains unreadable and can be safely retried.
func (s *Store) Delete(ctx context.Context, spec ObjectSpec) error {
	if s == nil {
		return ErrUnavailable
	}
	spec, err := canonical(spec)
	if err != nil {
		return err
	}
	// Durable logical revocation does not wait for a reader's physical data lock.
	if _, err = s.authorize(ctx, "delete", spec); err != nil {
		return err
	}
	if err = s.writeMarker(ctx, spec, false); err != nil {
		return err
	}
	release, err := s.lock(ctx, true)
	if err != nil {
		return err
	}
	defer release()
	if _, err = s.authorize(ctx, "delete", spec); err != nil {
		return err
	}
	if err = s.data.Remove(fileName(spec)); err != nil && !isMissing(err) {
		return err
	}
	if err = syncDir(s.data); err != nil {
		return err
	}
	return s.options.Quota.Erased(ctx, spec)
}

// RevokeProject is private operator/lifecycle authority, not a tenant API. Current
// protected journal then denies every object ID from an older project backup.
func (s *Store) RevokeProject(ctx context.Context, spec ObjectSpec) error {
	if s == nil || spec.ProjectID == uuid.Nil || spec.Environment != "development" && spec.Environment != "production" {
		return ErrDenied
	}
	spec = ObjectSpec{ProjectID: spec.ProjectID, Environment: spec.Environment}
	if _, err := s.authorize(ctx, "revoke-project", spec); err != nil {
		return err
	}
	return s.writeMarker(ctx, spec, true)
}

var _ buildplane.Gateway = (*Store)(nil)
