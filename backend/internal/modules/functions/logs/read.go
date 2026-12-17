package logs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func (s *Store) Build(ctx context.Context, p Principal, fid, bid uuid.UUID, o Options) (Page, error) {
	return s.read(ctx, p, fid, bid, "build", o)
}
func (s *Store) Execution(ctx context.Context, p Principal, fid, eid uuid.UUID, o Options) (Page, error) {
	return s.read(ctx, p, fid, eid, "execution", o)
}
func (s *Store) Deployment(ctx context.Context, p Principal, fid, did uuid.UUID, o Options) (Page, error) {
	return s.read(ctx, p, fid, did, "deployment", o)
}
func readerAvailable(r Reader) bool {
	if r == nil {
		return false
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return !v.IsNil()
	}
	return true
}
func sameAfter(a, b *int64) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
func purpose(kind string) string {
	return "superso.functions.logs." + map[string]string{"build": "M16", "execution": "M36", "deployment": "M61"}[kind] + "/1"
}
func (s *Store) read(ctx context.Context, p Principal, fid, rid uuid.UUID, kind string, o Options) (Page, error) {
	out := Page{Items: []Item{}}
	if s == nil || s.DB == nil || s.Cursors == nil {
		return out, ErrUnavailable
	}
	if o.Limit == 0 {
		o.Limit = 20
	}
	if o.Limit < 1 || o.Limit > 100 || len(o.Cursor) > 2048 || o.AfterSequence != nil && (*o.AfterSequence < 0 || *o.AfterSequence > maxSafeSequence) {
		return out, ErrInvalid
	}
	b := bookmark{Purpose: purpose(kind), Owner: p.DeveloperID, Project: p.ProjectID, Function: fid, Resource: rid, Kind: kind, AfterSequence: o.AfterSequence}
	continuing := o.Cursor != ""
	if continuing {
		raw, err := s.Cursors.Open(o.Cursor)
		if err != nil || fnruntime.ValidateJSON(raw, 2048) != nil {
			return out, ErrInvalid
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&b) != nil || b.Purpose != purpose(kind) || b.Owner != p.DeveloperID || b.Project != p.ProjectID || b.Function != fid || b.Resource != rid || b.Kind != kind || !sameAfter(b.AfterSequence, o.AfterSequence) || b.Snapshot.IsZero() {
			return out, ErrInvalid
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); err != nil {
		return out, err
	}
	if _, err = tx.ExecContext(ctx, `SET LOCAL statement_timeout='3s'`); err != nil {
		return out, err
	}
	env, state, incomplete, err := lockedResource(ctx, tx, p, fid, rid, kind)
	if err != nil {
		return out, err
	}
	var clock time.Time
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&clock); err != nil {
		return out, err
	}
	if continuing && (b.Environment != env || b.Snapshot.After(clock)) {
		return out, ErrInvalid
	}
	scope := Scope{Principal: p, Environment: env, Kind: kind, FunctionID: fid, ResourceID: rid}
	h, err := loadHistory(ctx, tx, scope, terminalParent(kind, state), incomplete, clock)
	if err != nil {
		return out, err
	}
	if continuing && b.Position.Valid {
		j, jo := h.jobs[b.Position.JobID]
		l, lo := h.leases[b.Position.LeaseID]
		if !jo || !lo || !j.created.Equal(b.Position.JobTime) || l.job != j.id || l.generation != b.Position.Generation || b.Position.Sequence < 0 || b.Position.Sequence > maxSafeSequence || b.Position.ChunkID == uuid.Nil {
			return out, ErrUnavailable
		}
	} else if b.Position != (position{}) {
		return out, ErrInvalid
	}
	if b.AfterSequence != nil {
		if b.AnchorLease == uuid.Nil {
			if b.AnchorJob != uuid.Nil || len(h.leases) > 1 {
				return out, ErrInvalid
			}
			for _, l := range h.leases {
				b.AnchorLease = l.id
				b.AnchorJob = l.job
			}
		} else if l, ok := h.leases[b.AnchorLease]; !ok || l.job != b.AnchorJob {
			return out, ErrUnavailable
		}
	} else if b.AnchorJob != uuid.Nil || b.AnchorLease != uuid.Nil {
		return out, ErrInvalid
	}
	if !continuing || b.Poll {
		b.Snapshot = clock
	}
	b.Environment = env
	// Validate current metadata, then honor the fixed-page snapshot. A closed
	// collection with newer rows must advance through a poll boundary, not report
	// complete while silently excluding rows committed after an older snapshot.
	all, truncated, err := loadChunks(ctx, tx, scope, h, clock)
	if err != nil {
		return out, err
	}
	eligible := []chunk{}
	outside := false
	for _, c := range all {
		if b.Position.Valid && !less(b.Position, c.pos) {
			continue
		}
		if b.AfterSequence != nil && c.lease == b.AnchorLease && c.sequence <= *b.AfterSequence {
			continue
		}
		if c.created.After(b.Snapshot) {
			outside = true
			continue
		}
		eligible = append(eligible, c)
	}
	more := len(eligible) > o.Limit
	if more {
		eligible = eligible[:o.Limit]
	}
	if len(all) > 0 && !readerAvailable(s.Reader) {
		return out, ErrUnavailable
	}
	if len(eligible) > 0 {
		ledger := accounting.Ledger{}
		as := accounting.Scope{ProjectID: p.ProjectID, Environment: env}
		if err = ledger.LockScope(ctx, tx, as, false); err != nil {
			return out, ErrUnavailable
		}
		for _, c := range eligible {
			charge, e := ledger.Inspect(ctx, tx, as, c.object)
			if e != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != charge.Object.SizeBytes || charge.Object.Kind != "log" || charge.Object.State != "verified" || charge.Object.SHA256 != c.sha || charge.Object.SizeBytes > maxChunk {
				return Page{}, ErrUnavailable
			}
			l := h.leases[c.lease]
			readScope := scope
			readScope.JobID = l.job
			readScope.LeaseID = l.id
			readScope.WorkerID = l.worker
			readScope.Generation = l.generation
			content, e := s.Reader.Read(ctx, tx, readScope, charge.Object)
			if e != nil || ctx.Err() != nil || !utf8.Valid(content) || len(content) > maxChunk || int64(len(content)) != charge.Object.SizeBytes {
				return Page{}, ErrUnavailable
			}
			digest := sha256.Sum256(content)
			if hex.EncodeToString(digest[:]) != c.sha {
				return Page{}, ErrUnavailable
			}
			out.Items = append(out.Items, Item{Sequence: c.sequence, Timestamp: c.created, Source: "worker", Severity: "unspecified", Message: string(content)})
			b.Position = c.pos
		}
	}
	out.Truncated = truncated
	out.Complete = h.closed && !more && !outside
	if more || !out.Complete {
		b.Poll = !more
		raw, e := json.Marshal(b)
		if e != nil {
			return Page{}, ErrUnavailable
		}
		token, e := s.Cursors.Seal(raw)
		if e != nil || len(token) > 2048 {
			return Page{}, ErrUnavailable
		}
		out.NextCursor = &token
	}
	if err = tx.Commit(); err != nil {
		return Page{}, err
	}
	return out, nil
}
