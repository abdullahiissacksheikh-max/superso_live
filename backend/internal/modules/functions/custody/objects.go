// Package custody connects native transactional authority and accounting to the
// encrypted private gateway. It provisions no keys and installs no default host,
// policy, plaintext reader, physical quota or runtime qualification.
package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"time"

	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
)

var ErrUnavailable = errors.New("native encrypted custody unavailable")

// Access is supplied only after native authority validation. Gateway policy and
// physical quota adapters must use this transaction rather than reacquire Core
// locks through another connection. This is not a guest capability or host claim.
type Access struct {
	Transaction *sql.Tx
	Object      buildplane.ObjectSpec
	Operation   string
}
type accessKey struct{}

func CurrentAccess(ctx context.Context) (Access, bool) {
	a, ok := ctx.Value(accessKey{}).(Access)
	return a, ok && a.Transaction != nil
}

type Objects struct {
	Gateway     buildplane.Gateway
	ReceiptKeys map[string]ed25519.PublicKey
}

func absent(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func clock(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var t time.Time
	if tx == nil {
		return t, ErrUnavailable
	}
	e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&t)
	return t, e
}
func (o *Objects) receipt(ctx context.Context, tx *sql.Tx, s buildplane.Signed, want buildplane.ObjectSpec) error {
	if o == nil || len(s.Payload) == 0 || len(s.Payload) > 16<<10 || len(s.KeyID) < 1 || len(s.KeyID) > 128 {
		return ErrUnavailable
	}
	key := o.ReceiptKeys[s.KeyID]
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, append([]byte("superso.functions.private-object/1\x00"), s.Payload...), s.Signature) {
		return ErrUnavailable
	}
	var r buildplane.ObjectReceipt
	d := json.NewDecoder(bytes.NewReader(s.Payload))
	d.DisallowUnknownFields()
	if d.Decode(&r) != nil {
		return ErrUnavailable
	}
	b, e := json.Marshal(r)
	if e != nil || !bytes.Equal(b, s.Payload) {
		return ErrUnavailable
	}
	now, e := clock(ctx, tx)
	if e != nil {
		return e
	}
	if r.Object != want || r.EncryptionProtocol != "superso.functions.envelope-aes256gcm/1" || !validDigest(r.EvidenceSHA256) || r.IssuedAt.IsZero() || r.IssuedAt.After(now.Add(5*time.Second)) || !r.ExpiresAt.After(now) || !r.ExpiresAt.After(r.IssuedAt) || r.ExpiresAt.Sub(r.IssuedAt) > time.Hour {
		return ErrUnavailable
	}
	return nil
}
func objectSpec(s accounting.Scope, o accounting.Object) buildplane.ObjectSpec {
	return buildplane.ObjectSpec{ID: o.ID, ProjectID: s.ProjectID, Environment: s.Environment, Kind: o.Kind, SHA256: o.SHA256, StorageKey: o.StorageKey, SizeBytes: o.SizeBytes}
}

// open verifies both a fresh signed envelope receipt and all decrypted bytes.
// Gateway.Open also authenticates cipher chunks, current keys and revocation.
func (o *Objects) open(ctx context.Context, tx *sql.Tx, s buildplane.ObjectSpec, limit int64) ([]byte, error) {
	if o == nil || absent(o.Gateway) || tx == nil || s.SizeBytes < 1 || s.SizeBytes > limit {
		return nil, ErrUnavailable
	}
	ctx = context.WithValue(ctx, accessKey{}, Access{tx, s, "open"})
	rd, r, e := o.Gateway.Open(ctx, s)
	if e != nil {
		return nil, ErrUnavailable
	}
	if absent(rd) {
		return nil, ErrUnavailable
	}
	defer rd.Close()
	if e = o.receipt(ctx, tx, r, s); e != nil {
		return nil, e
	}
	raw, e := io.ReadAll(io.LimitReader(rd, s.SizeBytes+1))
	if e != nil || int64(len(raw)) != s.SizeBytes || digest(raw) != s.SHA256 {
		clear(raw)
		return nil, ErrUnavailable
	}
	if e = rd.Close(); e != nil {
		clear(raw)
		return nil, ErrUnavailable
	}
	if e = o.receipt(ctx, tx, r, s); e != nil {
		clear(raw)
		return nil, e
	}
	return raw, nil
}
func (o *Objects) put(ctx context.Context, tx *sql.Tx, s buildplane.ObjectSpec, raw []byte) error {
	if o == nil || absent(o.Gateway) || tx == nil || int64(len(raw)) != s.SizeBytes || digest(raw) != s.SHA256 {
		return ErrUnavailable
	}
	ctx = context.WithValue(ctx, accessKey{}, Access{tx, s, "put"})
	r, e := o.Gateway.Put(ctx, s, bytes.NewReader(raw))
	if e != nil {
		return ErrUnavailable
	}
	return o.receipt(ctx, tx, r, s)
}
