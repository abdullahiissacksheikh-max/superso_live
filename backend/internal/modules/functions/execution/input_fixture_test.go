package execution_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sync"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
)

// SIMULATED custody/MAC qualification only: actual SQL ledger, no encryption,
// filesystem, gateway, keys, sandbox or handler is qualified by this fixture.
type publicationFixture struct {
	delay                 float64
	db                    *sql.DB
	mu                    sync.Mutex
	active                string
	fail, failAfterCharge bool
	calls                 int
	last                  []byte
}

func (p *publicationFixture) Database() *sql.DB { return p.db }
func inputFixtureDigest(raw []byte) string      { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
func inputFixtureMAC(scope execution.InputScope, key, sha string) string {
	b, _ := json.Marshal([]any{scope.Principal.ProjectID, scope.Principal.Environment, scope.Principal.KeyID, scope.Principal.OwnerID, scope.Principal.SubjectID, sha})
	h := hmac.New(sha256.New, []byte("isolated-synthetic-test-mac-"+key))
	_, _ = h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}
func (p *publicationFixture) Fingerprint(_ context.Context, _ *sql.Tx, s execution.InputScope, key string, raw json.RawMessage) (execution.InputFingerprint, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if key == "" {
		key = p.active
		if key == "" {
			key = "fixture-v1"
		}
	}
	if key != "fixture-v1" && key != "fixture-v2" {
		return execution.InputFingerprint{}, errors.New("synthetic key unavailable")
	}
	return execution.InputFingerprint{KeyID: key, MAC: inputFixtureMAC(s, key, inputFixtureDigest(raw)), PlaintextBytes: len(raw)}, nil
}
func (p *publicationFixture) Plan(ctx context.Context, tx *sql.Tx, s execution.InputScope, sha string, size int64) (execution.InputPlan, error) {
	v := execution.InputPlan{ObjectID: uuid.New(), NewBytes: size}
	var state string
	e := tx.QueryRowContext(ctx, `SELECT id,storage_charge_state FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3`, s.Principal.ProjectID, s.Principal.Environment, sha).Scan(&v.ObjectID, &state)
	if e == nil && state == "charged" {
		v.NewBytes = 0
	}
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return v, e
	}
	return v, nil
}
func (p *publicationFixture) Publish(ctx context.Context, tx *sql.Tx, a execution.AuthorizedInput, raw json.RawMessage) (execution.PublishedInput, error) {
	p.mu.Lock()
	p.calls++
	p.last = append([]byte(nil), raw...)
	fail, after := p.fail, p.failAfterCharge
	p.mu.Unlock()
	if fail {
		return execution.PublishedInput{}, execution.ErrUnavailable
	}
	if inputFixtureDigest(raw) != a.InputSHA256 || len(raw) != a.PlaintextBytes {
		return execution.PublishedInput{}, execution.ErrUnavailable
	}
	l := accounting.Ledger{}
	scope := accounting.Scope{ProjectID: a.Scope.Principal.ProjectID, Environment: a.Scope.Principal.Environment}
	var exists bool
	if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE id=$1)`, a.ObjectID).Scan(&exists); e != nil {
		return execution.PublishedInput{}, e
	}
	if !exists {
		if e := l.InsertUncharged(ctx, tx, scope, accounting.Object{ID: a.ObjectID, Kind: "input", SHA256: a.InputSHA256, StorageKey: "synthetic-input-" + a.ObjectID.String(), SizeBytes: int64(len(raw)), State: "verified"}); e != nil {
			return execution.PublishedInput{}, e
		}
	}
	if a.NewBytes > 0 {
		hold, e := l.ReserveDirect(ctx, tx, scope, a.NewBytes)
		if e != nil {
			return execution.PublishedInput{}, e
		}
		if e = l.ChargeDirect(ctx, tx, hold, a.ObjectID); e != nil {
			return execution.PublishedInput{}, e
		}
	}
	if p.delay > 0 {
		if _, e := tx.ExecContext(ctx, `SELECT pg_sleep($1)`, p.delay); e != nil {
			return execution.PublishedInput{}, e
		}
	}
	if after {
		return execution.PublishedInput{}, execution.ErrUnavailable
	}
	return execution.PublishedInput{ObjectID: a.ObjectID}, nil
}
func (p *publicationFixture) VerifyInputAtKey(ctx context.Context, tx *sql.Tx, s execution.InputScope, id uuid.UUID, key string) (execution.VerifiedInput, error) {
	if key != "fixture-v1" && key != "fixture-v2" {
		return execution.VerifiedInput{}, execution.ErrUnavailable
	}
	var sha string
	var size int
	e := tx.QueryRowContext(ctx, `SELECT sha256,size_bytes FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 AND kind='input' AND state='verified'`, id, s.Principal.ProjectID, s.Principal.Environment).Scan(&sha, &size)
	return execution.VerifiedInput{RequestFingerprint: inputFixtureMAC(s, key, sha), PlaintextBytes: size}, e
}
