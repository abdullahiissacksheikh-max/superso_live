package custody

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"superso.io/core/internal/modules/functions/httpingress"
)

type recoveryHTTPKeyError struct {
	HTTPAuthKeys
	returned []byte
}

func (p *recoveryHTTPKeyError) RetainedHTTPWrappingKey(context.Context, *sql.Tx, httpingress.SecretScope) ([]byte, error) {
	p.returned = bytes.Repeat([]byte{71}, 32)
	return p.returned, errors.New("synthetic key retrieval failure")
}

func TestHTTPAuthRecoveryClearsOwnedKeyOnProviderError(t *testing.T) {
	f := newHTTPAuthFixture(t)
	keys := &recoveryHTTPKeyError{HTTPAuthKeys: f.provider}
	var err error
	f.auth, err = NewHTTPAuth(f.db, keys, f.provider)
	if err != nil {
		t.Fatal(err)
	}
	out, err := f.verify(true)
	if err == nil || out != (httpingress.Authenticated{}) || len(keys.returned) != 32 || !bytes.Equal(keys.returned, make([]byte, 32)) {
		t.Fatal("failed provider released authentication or retained owned key bytes")
	}
}

func TestHTTPAuthRecoveryCanceledCommitRollsBackNativeWrites(t *testing.T) {
	f := newHTTPAuthFixture(t)
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := f.auth.WithTransaction(parent, false, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := f.auth.VerifyHTTP(ctx, tx, f.trigger, f.headers, f.body); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE functions_triggers SET revision=revision+1 WHERE id=$1`, f.trigger); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if err == nil {
		t.Fatal("canceled owned transaction committed")
	}
	var revision int
	if err := f.db.QueryRow(`SELECT revision FROM functions_triggers WHERE id=$1`, f.trigger).Scan(&revision); err != nil || revision != 2 {
		t.Fatal("canceled callback writes survived rollback", revision, err)
	}
}

func TestHTTPAuthRecoveryHeaderBudgetCountsNamesWithoutValues(t *testing.T) {
	f := newHTTPAuthFixture(t)
	headers := f.headers.Clone()
	for n := 0; n < 60; n++ {
		name := fmt.Sprintf("X-Empty-%02d-", n)
		headers[name+strings.Repeat("e", 256-len(name))] = nil
	}
	fill := strings.Repeat("F", 256)
	headers[fill] = []string{""}
	size := 0
	for key, values := range headers {
		size += len(key)
		for _, value := range values {
			size += len(value)
		}
	}
	headers[fill][0] = strings.Repeat("v", 16385-size)
	if len(headers) != 64 {
		t.Fatal("invalid review header fixture")
	}
	// Map iteration varies. Every possible ordering must reject the same
	// over-budget map before key custody; empty value lists still cost bytes.
	for attempt := 0; attempt < 16; attempt++ {
		err := f.auth.WithTransaction(context.Background(), true, func(ctx context.Context, tx *sql.Tx) error {
			_, err := f.auth.VerifyHTTP(ctx, tx, f.trigger, http.Header(headers), f.body)
			return err
		})
		if !errors.Is(err, httpingress.ErrInvalid) || f.provider.keys != 0 {
			t.Fatal("over-budget empty-list header names reached native key authentication", err)
		}
	}
}
