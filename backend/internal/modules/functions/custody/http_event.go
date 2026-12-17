package custody

import (
	"context"
	"database/sql"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	h "superso.io/core/internal/modules/functions/httpingress"
)

// WithVerifiedHTTP owns the bounded buffer, attempt charge and both custody
// transactions. The private consumer must verify the producer and atomically
// persist delivery, input and execution in tx. This method is not a public Ack.
func (a *HTTPAuth) WithVerifiedHTTP(ctx context.Context, budget *h.BodyBudget, limit int, id uuid.UUID, headers http.Header, reader io.Reader, consume func(context.Context, *sql.Tx, h.Authenticated, h.SignedEventInput) error) (time.Duration, error) {
	if ctx == nil || a == nil || a.Database() == nil || budget == nil || consume == nil || id == uuid.Nil || limit < 1 || limit > 1000 {
		return 0, ErrUnavailable
	}
	var content string
	total := 0
	for key, values := range headers {
		total += len(key)
		for _, v := range values {
			total += len(v)
		}
		if total > 16384 || len(headers) > 64 {
			return 0, h.ErrInvalid
		}
		switch {
		case strings.EqualFold(key, "Content-Encoding"):
			return 0, h.ErrUnsupportedMedia
		case strings.EqualFold(key, "Content-Type"):
			if content != "" || len(values) != 1 || values[0] == "" {
				return 0, h.ErrInvalid
			}
			content = values[0]
		}
	}
	typ, params, err := mime.ParseMediaType(content)
	if err != nil || typ != "application/json" || len(params) > 0 && (len(params) != 1 || !strings.EqualFold(params["charset"], "utf-8")) {
		return 0, h.ErrUnsupportedMedia
	}
	headers = headers.Clone()
	body, err := budget.Read(ctx, reader, h.MaxEventEnvelopeBytes)
	if err != nil {
		return 0, err
	}
	defer body.Close()
	wait, err := h.ConsumeAttempt(ctx, a.Database(), id, limit)
	if wait > 0 || err != nil {
		return wait, err
	}
	err = body.WithBytes(func(raw []byte) error {
		var first h.Authenticated
		if err := a.WithTransaction(ctx, true, func(c context.Context, tx *sql.Tx) error {
			v, e := a.VerifyHTTP(c, tx, id, headers, raw)
			first = v
			return e
		}); err != nil {
			return err
		}
		event, err := h.MapSignedEvent(raw)
		if err != nil {
			return err
		}
		defer clear(event.Input)
		return a.WithTransaction(ctx, false, func(c context.Context, tx *sql.Tx) error {
			var fenced bool
			if tx.QueryRowContext(c, "SELECT pg_try_advisory_xact_lock(1398097486,1793)").Scan(&fenced) != nil || !fenced {
				return ErrUnavailable
			}
			s := first.Scope
			var lock uuid.UUID
			for _, q := range []struct {
				sql string
				id  uuid.UUID
			}{
				{"SELECT id FROM projects WHERE id=$1 FOR UPDATE", s.ProjectID},
				{"SELECT id FROM functions_functions WHERE id=$1 FOR UPDATE", s.FunctionID},
				{"SELECT id FROM functions_triggers WHERE id=$1 AND input_template IS NULL AND resource_filter IS NULL FOR UPDATE", id},
				{"SELECT id FROM functions_secrets WHERE id=$1 FOR SHARE", s.SecretID},
				{"SELECT id FROM functions_secret_versions WHERE id=$1 FOR SHARE", s.SecretVersionID},
			} {
				if tx.QueryRowContext(c, q.sql, q.id).Scan(&lock) != nil || lock != q.id {
					return ErrUnavailable
				}
			}
			recheck := func() error {
				v, e := a.VerifyHTTP(c, tx, id, headers, raw)
				if e != nil {
					return e
				}
				if v != first {
					return ErrUnavailable
				}
				return nil
			}
			if err := recheck(); err != nil {
				return err
			}
			if err := consume(c, tx, first, event); err != nil {
				return err
			}
			return recheck()
		})
	})
	return 0, err
}
