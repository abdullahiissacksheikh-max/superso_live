package deletion

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"time"
	"unicode/utf8"
)

type AuditOptions struct {
	Limit                                     int
	Cursor, Status, Search, Sort, Environment string
}
type PageInfo struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}
type AuditPage struct {
	Items []json.RawMessage `json:"items"`
	Page  PageInfo          `json:"page"`
}
type auditCursor struct {
	Purpose                           string
	Owner, Project                    uuid.UUID
	Status, Search, Sort, Environment string
	Snapshot, Time                    time.Time
	ID                                uuid.UUID
}

// ListAudit is M59. Projection deliberately excludes private audit.metadata.
func (s *Store) ListAudit(ctx context.Context, p Principal, o AuditOptions) (AuditPage, error) {
	out := AuditPage{Items: []json.RawMessage{}}
	if o.Limit == 0 {
		o.Limit = 20
	}
	if s == nil || s.Cursors == nil {
		return out, ErrUnavailable
	}
	if o.Limit < 1 || o.Limit > 100 || len(o.Cursor) > 2048 || !utf8.ValidString(o.Search) || strings.ContainsRune(o.Search, 0) || utf8.RuneCountInString(o.Search) > 100 || !utf8.ValidString(o.Status) || strings.ContainsRune(o.Status, 0) || utf8.RuneCountInString(o.Status) > 32 || (o.Sort != "" && o.Sort != "created_at" && o.Sort != "-created_at") || (o.Environment != "" && o.Environment != "development" && o.Environment != "production") {
		return out, ErrInvalid
	}
	if o.Sort == "" {
		o.Sort = "-created_at"
	}
	bind := auditCursor{Purpose: "functions.audit.M59/1", Owner: p.DeveloperID, Project: p.ProjectID, Status: o.Status, Search: o.Search, Sort: o.Sort, Environment: o.Environment}
	after := bind
	if o.Cursor != "" {
		b, e := s.Cursors.Open(o.Cursor)
		if e != nil {
			return out, ErrInvalid
		}
		if json.Unmarshal(b, &after) != nil || after.Snapshot.IsZero() || after.Time.IsZero() || after.ID == uuid.Nil || after.Time.After(after.Snapshot) {
			return out, ErrInvalid
		}
		shape := after
		shape.Snapshot = time.Time{}
		shape.Time = time.Time{}
		shape.ID = uuid.Nil
		if shape != bind {
			return out, ErrInvalid
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := begin(ctx, s)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, e := lockProject(ctx, tx, p, false)
	if e != nil {
		return out, e
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return out, e
	}
	if o.Cursor == "" {
		after.Snapshot = now
	} else if after.Snapshot.After(now) {
		return out, ErrInvalid
	}
	bind.Snapshot = after.Snapshot
	order, op := "DESC", "<"
	if o.Sort == "created_at" {
		order, op = "ASC", ">"
	}
	q := `SELECT jsonb_build_object('id',id,'project_id',project_id,'environment',environment,'created_at',created_at,'actor_id',actor_id,'actor_type',actor_type,'action',action,'resource_id',resource_id,'request_id',request_id,'outcome',outcome),created_at,id FROM functions_audit WHERE project_id=$1 AND environment=$2 AND ($3='' OR outcome=$3) AND ($4='' OR strpos(action,$4)>0 OR strpos(id::text,$4)>0) AND created_at<=$5`
	args := []any{p.ProjectID, env, o.Status, o.Search, after.Snapshot, o.Limit + 1}
	if o.Cursor != "" {
		q += ` AND (created_at,id) ` + op + ` ($7,$8)`
		args = append(args, after.Time, after.ID)
	}
	q += ` ORDER BY created_at ` + order + `,id ` + order + ` LIMIT $6`
	rows, e := tx.QueryContext(ctx, q, args...)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	keys := []auditCursor{}
	for rows.Next() {
		var raw json.RawMessage
		k := bind
		if e = rows.Scan(&raw, &k.Time, &k.ID); e != nil {
			return out, e
		}
		out.Items = append(out.Items, raw)
		keys = append(keys, k)
	}
	if e = rows.Err(); e != nil {
		return out, e
	}
	rows.Close()
	if len(out.Items) > o.Limit {
		out.Items = out.Items[:o.Limit]
		b, _ := json.Marshal(keys[o.Limit-1])
		token, e := s.Cursors.Seal(b)
		if e != nil {
			return out, e
		}
		out.Page = PageInfo{&token, true}
	}
	return out, tx.Commit()
}
