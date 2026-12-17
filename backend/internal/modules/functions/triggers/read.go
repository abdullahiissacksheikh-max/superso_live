package triggers

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"time"
	"unicode/utf8"
)

type ListOptions struct {
	Limit                                     int
	Cursor, Status, Search, Sort, Environment string
}
type PageInfo struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}
type Page struct {
	Items []json.RawMessage `json:"items"`
	Page  PageInfo          `json:"page"`
}
type pageCursor struct {
	Purpose                           string
	Owner, Project, Function, Trigger uuid.UUID
	Status, Search, Sort, Environment string
	Snapshot, Time                    time.Time
	ID                                uuid.UUID
}

func (s *Store) ListTriggers(ctx context.Context, p Principal, fid uuid.UUID, o ListOptions) (Page, error) {
	return s.list(ctx, p, fid, uuid.Nil, o, false)
}
func (s *Store) ListDeliveries(ctx context.Context, p Principal, fid, tid uuid.UUID, o ListOptions) (Page, error) {
	if tid == uuid.Nil {
		return Page{}, ErrNotFound
	}
	return s.list(ctx, p, fid, tid, o, true)
}
func (s *Store) list(ctx context.Context, p Principal, fid, tid uuid.UUID, o ListOptions, deliveries bool) (Page, error) {
	out := Page{Items: []json.RawMessage{}}
	if s == nil || s.Cursors == nil {
		return out, ErrUnavailable
	}
	if o.Limit == 0 {
		o.Limit = 20
	}
	if o.Sort == "" {
		o.Sort = "-created_at"
	}
	if o.Limit < 1 || o.Limit > 100 || len(o.Cursor) > 2048 || !utf8.ValidString(o.Search) || strings.ContainsRune(o.Search, 0) || utf8.RuneCountInString(o.Search) > 100 || (o.Sort != "created_at" && o.Sort != "-created_at") || (o.Environment != "" && o.Environment != "development" && o.Environment != "production") {
		return out, ErrInvalid
	}
	purpose := "M40"
	if deliveries {
		purpose = "M47"
		if o.Status != "" && o.Status != "pending" && o.Status != "admitted" && o.Status != "skipped" && o.Status != "dead_letter" {
			return out, ErrInvalid
		}
	} else if o.Status != "" && o.Status != "enabled" && o.Status != "disabled" {
		return out, ErrInvalid
	}
	bind := pageCursor{Purpose: "functions.triggers." + purpose + "/1", Owner: p.DeveloperID, Project: p.ProjectID, Function: fid, Trigger: tid, Status: o.Status, Search: o.Search, Sort: o.Sort, Environment: o.Environment}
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
	tx, e := s.begin(ctx)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, e := lock(ctx, tx, p, fid, false)
	if e != nil {
		return out, e
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	if deliveries {
		var exists bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_triggers WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4)`, p.ProjectID, env, fid, tid).Scan(&exists); e != nil {
			return out, e
		}
		if !exists {
			return out, ErrNotFound
		}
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
	fields := `jsonb_build_object('id',b.id,'project_id',b.project_id,'environment',b.environment,'created_at',b.created_at,'function_id',b.function_id,'revision',b.revision,'name',b.name,'type',b.type,'enabled',b.enabled) || CASE WHEN b.event_type IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('event_type',b.event_type) END || CASE WHEN b.resource_filter IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('resource_filter',b.resource_filter) END || CASE WHEN b.input_template IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('input_template',b.input_template) END || CASE WHEN b.http_secret_version_id IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('http_secret_version_id',b.http_secret_version_id) END`
	table := "functions_triggers"
	extra := `b.function_id=$3 AND b.deleted_at IS NULL AND ($4='' OR b.enabled=($4='enabled')) AND ($5='' OR strpos(b.name,$5)>0 OR strpos(b.id::text,$5)>0)`
	target := fid
	if deliveries {
		table = "functions_deliveries"
		target = tid
		extra = `b.trigger_id=$3 AND ($4='' OR b.state=$4) AND ($5='' OR strpos(b.id::text,$5)>0)`
		fields = `jsonb_strip_nulls(jsonb_build_object('id',b.id,'project_id',b.project_id,'environment',b.environment,'created_at',b.created_at,'trigger_id',b.trigger_id,'event_id',b.event_id,'execution_id',coalesce(b.execution_id::text,to_jsonb(b)->>'document_execution_id',to_jsonb(b)->>'http_execution_id'),'state',b.state,'attempts',b.attempts,'reason',b.reason))`
	}
	order, op := "DESC", "<"
	if o.Sort == "created_at" {
		order, op = "ASC", ">"
	}
	q := `SELECT ` + fields + `,b.created_at,b.id FROM ` + table + ` b WHERE b.project_id=$1 AND b.environment=$2 AND ` + extra + ` AND b.created_at<=$6`
	args := []any{p.ProjectID, env, target, o.Status, o.Search, after.Snapshot, o.Limit + 1}
	if o.Cursor != "" {
		q += ` AND (b.created_at,b.id) ` + op + ` ($8,$9)`
		args = append(args, after.Time, after.ID)
	}
	q += ` ORDER BY b.created_at ` + order + `,b.id ` + order + ` LIMIT $7`
	rows, e := tx.QueryContext(ctx, q, args...)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	keys := []pageCursor{}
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
