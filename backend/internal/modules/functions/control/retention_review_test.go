package control

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"testing"
)

// Independent real-SQL counterexample. Only stored function policy may use the
// approved {} default; an original successful mutation cache has exact2fields.
func TestReviewRetentionReplayRejectsDefaultFallbackOrDifferentPolicy(t *testing.T) {
	s, p, fid := retentionFixture(t)
	ctx := context.Background()
	for _, tc := range []struct {
		request Retention
		corrupt string
	}{{Retention{7, 2}, `{}`}, {Retention{30, 5}, `{}`}, {Retention{7, 2}, `{"unreferenced_days":90,"successful_versions":20}`}} {
		key := uuid.New()
		if _, e := s.PutRetention(ctx, p, fid, key, tc.request); e != nil {
			t.Fatal(e)
		}
		if _, e := s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=$2 WHERE project_id=$1 AND key=$3 AND operation='M31'`, p.ProjectID, tc.corrupt, key); e != nil {
			t.Fatal(e)
		}
		if _, e := s.PutRetention(ctx, p, fid, key, tc.request); !errors.Is(e, ErrUnavailable) {
			t.Fatalf("malformed/different cached outcome accepted for %v from %s: %v", tc.request, tc.corrupt, e)
		}
	}
}
func TestReviewRetentionDefaultIsReadOnlyAndEnqueueIsNotGarbageCollection(t *testing.T) {
	s, p, fid := retentionFixture(t)
	ctx := context.Background()
	before := []byte{}
	if e := s.DB.QueryRow(`SELECT retention_policy FROM functions_functions WHERE id=$1`, fid).Scan(&before); e != nil {
		t.Fatal(e)
	}
	q, e := s.GetRetention(ctx, p, fid)
	if e != nil || q != (Retention{30, 5}) {
		t.Fatal(q, e)
	}
	var raw []byte
	var count int
	s.DB.QueryRow(`SELECT retention_policy FROM functions_functions WHERE id=$1`, fid).Scan(&raw)
	s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_operations)+(SELECT count(*) FROM functions_audit)+(SELECT count(*) FROM functions_idempotency)`).Scan(&count)
	var fields map[string]any
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 0 || string(raw) != string(before) || count != 0 {
		t.Fatal("GET rewrote default or produced work", string(raw), count)
	}
	if _, e = s.PutRetention(ctx, p, fid, uuid.New(), Retention{7, 2}); e != nil {
		t.Fatal(e)
	}
	var pending, completed int
	s.DB.QueryRow(`SELECT count(*) FILTER(WHERE state='pending'),count(*) FILTER(WHERE state='succeeded' OR completed_at IS NOT NULL) FROM functions_operations WHERE resource_id=$1`, fid).Scan(&pending, &completed)
	if pending != 1 || completed != 0 {
		t.Fatal("enqueue fabricated physical GC", pending, completed)
	}
}
func TestReviewRetentionEnvironmentAndOwnerAncestry(t *testing.T) {
	s, p, fid := retentionFixture(t)
	ctx := context.Background()
	var otherProject uuid.UUID
	if e := s.DB.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Other retention','other-retention-review') RETURNING id`, p.DeveloperID).Scan(&otherProject); e != nil {
		t.Fatal(e)
	}
	wrong := Principal{ProjectID: otherProject, DeveloperID: p.DeveloperID}
	if _, e := s.GetRetention(ctx, wrong, fid); !errors.Is(e, ErrNotFound) {
		t.Fatal("cross-project read", e)
	}
	if _, e := s.PutRetention(ctx, wrong, fid, uuid.New(), Retention{7, 2}); !errors.Is(e, ErrNotFound) {
		t.Fatal("cross-project write", e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_functions SET environment='production' WHERE id=$1`, fid); e != nil {
		t.Fatal(e)
	}
	if _, e := s.GetRetention(ctx, p, fid); !errors.Is(e, ErrNotFound) {
		t.Fatal("wrong environment read", e)
	}
	if _, e := s.PutRetention(ctx, p, fid, uuid.New(), Retention{7, 2}); !errors.Is(e, ErrNotFound) {
		t.Fatal("wrong environment write", e)
	}
	var ops int
	s.DB.QueryRow(`SELECT count(*) FROM functions_operations`).Scan(&ops)
	if ops != 0 {
		t.Fatal("denied request queued GC", ops)
	}
}
