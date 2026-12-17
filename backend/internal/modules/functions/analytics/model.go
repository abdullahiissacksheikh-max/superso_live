// Package analytics reads exact forward-only native Functions observations.
// Unknown history never becomes a zero count or a null latency observation.
package analytics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrInvalid = errors.New("invalid analytics interval or filter")
var ErrNotFound = errors.New("analytics project or function not found")
var ErrUnavailable = errors.New("exact analytics coverage unavailable")

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Options struct {
	From, To   *time.Time
	FunctionID *uuid.UUID
}
type Usage struct {
	From           time.Time `json:"from"`
	To             time.Time `json:"to"`
	ExecutionCount int64     `json:"execution_count"`
	CPUMS          int64     `json:"cpu_ms"`
	MemoryMiBMS    int64     `json:"memory_mib_ms"`
	StorageBytes   int64     `json:"storage_bytes"`
	BrokerCalls    int64     `json:"broker_calls"`
}
type Bucket struct {
	At            time.Time `json:"at"`
	Success       int64     `json:"success"`
	Failed        int64     `json:"failed"`
	TimedOut      int64     `json:"timed_out"`
	QueueP95MS    *int64    `json:"queue_p95_ms"`
	DurationP95MS *int64    `json:"duration_p95_ms"`
}
type Metrics struct {
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Buckets []Bucket  `json:"buckets"`
}
type Service interface {
	Usage(context.Context, Principal, Options) (Usage, error)
	Metrics(context.Context, Principal, Options) (Metrics, error)
}
type Store struct{ DB *sql.DB }
type interval struct{ from, to, sqlFrom, sqlTo time.Time }

func ceilMicro(t time.Time) time.Time {
	t = t.UTC()
	floor := t.Truncate(time.Microsecond)
	if t.After(floor) {
		return floor.Add(time.Microsecond)
	}
	return floor
}
func bounds(o Options, now time.Time) (interval, error) {
	to := now.UTC()
	if o.To != nil {
		to = o.To.UTC()
	}
	from := to.Add(-24 * time.Hour)
	if o.From != nil {
		from = o.From.UTC()
	}
	if !from.Before(to) || to.After(now) || to.Sub(from) > 31*24*time.Hour || (o.FunctionID != nil && *o.FunctionID == uuid.Nil) {
		return interval{}, ErrInvalid
	}
	return interval{from, to, ceilMicro(from), ceilMicro(to)}, nil
}
