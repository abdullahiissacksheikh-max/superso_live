package broker

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"reflect"
	"regexp"

	"superso.io/core/internal/modules/functions/logpolicy"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// OperationKeyPolicy independently qualifies dedicated operation-MAC custody on
// each use, including retained versions referenced by initiated operations. It
// never falls back to capability-signing, JWT, wrapping or engineering keys.
type OperationKeyPolicy interface {
	Allow(context.Context, *sql.Tx, Scope, string) error
}
type OperationMACKeys struct {
	active string
	keys   map[string][]byte
	policy OperationKeyPolicy
}

var operationKeyID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func NewOperationMACKeys(active string, keys map[string][]byte, p OperationKeyPolicy) (*OperationMACKeys, error) {
	if !operationKeyID.MatchString(active) || missingBrokerProvider(p) {
		return nil, security.ErrUnavailable
	}
	s := &OperationMACKeys{active: active, keys: map[string][]byte{}, policy: p}
	for id, k := range keys {
		if !operationKeyID.MatchString(id) || len(k) != 32 {
			return nil, security.ErrUnavailable
		}
		s.keys[id] = append([]byte(nil), k...)
	}
	if s.keys[active] == nil {
		return nil, security.ErrUnavailable
	}
	return s, nil
}
func missingBrokerProvider(v any) bool {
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
func detachedScope(s Scope) Scope {
	v := logpolicy.DetachedScope(workerlogs.Scope{Job: s.Job, Lease: s.Lease})
	s.Job = v.Job
	s.Lease = v.Lease
	return s
}
func (s *OperationMACKeys) Fingerprint(ctx context.Context, tx *sql.Tx, scope Scope, id string, raw []byte) (string, string, error) {
	if s == nil || tx == nil || missingBrokerProvider(s.policy) || len(raw) > (64<<10)+4096 || ctx.Err() != nil {
		return "", "", security.ErrUnavailable
	}
	if id == "" {
		id = s.active
	}
	key := s.keys[id]
	if len(key) != 32 {
		return "", "", security.ErrUnavailable
	}
	supplied := detachedScope(scope)
	if s.policy.Allow(ctx, tx, supplied, id) != nil || !reflect.DeepEqual(supplied, scope) || ctx.Err() != nil {
		return "", "", security.ErrUnavailable
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("superso.functions.broker-operation-fingerprint/1\x00"))
	mac.Write(raw)
	supplied = detachedScope(scope)
	if s.policy.Allow(ctx, tx, supplied, id) != nil || !reflect.DeepEqual(supplied, scope) || ctx.Err() != nil {
		return "", "", security.ErrUnavailable
	}
	return id, hex.EncodeToString(mac.Sum(nil)), nil
}
