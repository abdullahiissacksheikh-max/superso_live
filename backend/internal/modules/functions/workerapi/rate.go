package workerapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"superso.io/core/internal/modules/functions/workerrate"
)

// RequestLimiter is mandatory on the private listener. Actual SQL accounting is
// independent of worker job transactions and commits before any domain locks.
// Simulated implementations belong only in explicitly named test fixtures.
type RequestLimiter interface {
	Consume(context.Context, Worker, bool) error
}
type SQLRequestLimiter struct{ DB *sql.DB }

func (s SQLRequestLimiter) Consume(ctx context.Context, w Worker, claim bool) error {
	return (workerrate.Store{DB: s.DB}).Consume(ctx, workerrate.Identity{WorkerID: w.ID, Pool: w.Pool, CertificateFingerprint: w.CertificateFingerprint}, claim)
}

type workerContextKey struct{}

func requestRateError(w http.ResponseWriter, e error) {
	var limited *workerrate.RateError
	switch {
	case errors.As(e, &limited) && limited.RetryAfterSeconds >= 1 && limited.RetryAfterSeconds <= 60:
		w.Header().Set("Retry-After", strconv.Itoa(limited.RetryAfterSeconds))
		writeError(w, 429, "RATE_LIMITED", "Worker request rate exceeded")
	case errors.Is(e, workerrate.ErrUnauthorized):
		writeError(w, 401, "UNAUTHENTICATED", "Worker identity denied")
	default:
		writeError(w, 503, "SERVICE_UNAVAILABLE", "Worker request accounting unavailable")
	}
}
