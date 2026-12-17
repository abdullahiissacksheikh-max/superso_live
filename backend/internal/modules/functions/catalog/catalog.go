// Package catalog provides explicit owner wire projections. It never materializes
// private objects, accepts table names, or exposes worker/actor/secret columns.
package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"superso.io/core/internal/modules/functions/cursor"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var ErrInvalid = errors.New("invalid functions catalog request")
var ErrNotFound = errors.New("functions catalog resource not found")
var ErrConflict = errors.New("functions catalog environment conflict")

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Kind string

const (
	Sources     Kind = "sources"
	Builds      Kind = "builds"
	Versions    Kind = "versions"
	Deployments Kind = "deployments"
	Executions  Kind = "executions"
)

type definition struct {
	table, join, fields string
	states              []string
}

const common = `'id',b.id,'project_id',b.project_id,'environment',b.environment,'created_at',b.created_at,'function_id',b.function_id`

var definitions = map[Kind]definition{
	Sources:     {"functions_sources", ` JOIN functions_objects o ON o.id=b.object_id AND o.project_id=b.project_id AND o.environment=b.environment`, common + `,'sha256',o.sha256,'manifest',b.manifest,'size_bytes',o.size_bytes,'state',b.state`, []string{"quarantined", "validated", "rejected"}},
	Builds:      {"functions_builds", "", common + `,'source_id',b.source_id,'state',b.state,'version_id',(SELECT v.id FROM functions_versions v WHERE v.build_id=b.id AND v.project_id=b.project_id AND v.environment=b.environment AND v.function_id=b.function_id),'error_code',b.error_code,'logs_incomplete',b.logs_incomplete,'cancel_requested',b.cancel_requested_at IS NOT NULL`, []string{"queued", "leased", "running", "succeeded", "failed", "canceled", "timed_out", "retry_wait"}},
	Versions:    {"functions_versions", ` JOIN functions_objects o ON o.id=b.object_id AND o.project_id=b.project_id AND o.environment=b.environment JOIN functions_runtimes r ON r.id=b.runtime_id`, common + `,'build_id',b.build_id,'number',b.number,'artifact_id',b.object_id,'runtime_id',r.runtime_key,'sha256',o.sha256`, nil},
	Deployments: {"functions_deployments", "", common + `,'version_id',b.version_id,'configuration_id',b.configuration_id,'state',b.state,'generation',b.activation_generation,'cancel_requested',b.cancel_requested_at IS NOT NULL`, []string{"preparing", "ready", "failed", "canceled", "active", "superseded"}},
	Executions:  {"functions_executions", "", common + `,'deployment_id',b.deployment_id,'state',b.state,'attempt_count',b.attempt_count,'deadline_at',b.deadline_at,'cancel_requested',b.cancel_requested_at IS NOT NULL,'error_code',b.error_code,'logs_incomplete',b.logs_incomplete`, []string{"queued", "leased", "running", "retry_wait", "succeeded", "failed", "timed_out", "canceled", "dead_letter"}},
}

type Store struct {
	DB      *sql.DB
	Cursors *cursor.Signer
}
type Options struct {
	Limit                                     int
	Cursor, Status, Search, Sort, Environment string
	DeploymentID, From, To                    string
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
	Snapshot                          time.Time `json:"snapshot"`
	Time                              time.Time `json:"t"`
	ID                                uuid.UUID `json:"i"`
	Owner, Project, Function          uuid.UUID
	Kind                              Kind
	Status, Search, Sort, Environment string
	DeploymentID                      string `json:"deployment_id,omitempty"`
	From                              string `json:"from,omitempty"`
	To                                string `json:"to,omitempty"`
}

func validate(kind Kind, o Options) (definition, error) {
	if _, err := normalizeExecutionFilters(kind, o); err != nil {
		return definition{}, err
	}
	d, ok := definitions[kind]
	if !ok || o.Limit < 1 || o.Limit > 100 || len(o.Cursor) > 2048 || !utf8.ValidString(o.Search) || strings.ContainsRune(o.Search, 0) || utf8.RuneCountInString(o.Search) > 100 || (o.Sort != "" && o.Sort != "created_at" && o.Sort != "-created_at") || (o.Environment != "" && o.Environment != "development" && o.Environment != "production") {
		return d, ErrInvalid
	}
	if o.Status != "" {
		found := false
		for _, v := range d.states {
			found = found || v == o.Status
		}
		if !found {
			return d, ErrInvalid
		}
	}
	return d, nil
}
func ancestry(ctx context.Context, tx *sql.Tx, p Principal, fid uuid.UUID) (string, error) {
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || fid == uuid.Nil {
		return "", ErrNotFound
	}
	var env string
	e := tx.QueryRowContext(ctx, `SELECT environment::text FROM projects WHERE id=$1 AND developer_id=$2 FOR SHARE`, p.ProjectID, p.DeveloperID).Scan(&env)
	if errors.Is(e, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if e != nil {
		return "", e
	}
	if env != "development" && env != "production" {
		return "", ErrConflict
	}
	var id uuid.UUID
	e = tx.QueryRowContext(ctx, `SELECT id FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 AND state!='deleted' FOR SHARE`, fid, p.ProjectID, env).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return env, e
}
func projection(d definition) string {
	return `jsonb_strip_nulls(jsonb_build_object(` + d.fields + `))`
}
func (s *Store) Get(ctx context.Context, p Principal, fid, id uuid.UUID, kind Kind) (json.RawMessage, error) {
	d, ok := definitions[kind]
	if !ok {
		return nil, ErrInvalid
	}
	if id == uuid.Nil {
		return nil, ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	env, e := ancestry(ctx, tx, p, fid)
	if e != nil {
		return nil, e
	}
	var out json.RawMessage
	e = tx.QueryRowContext(ctx, `SELECT `+projection(d)+` FROM `+d.table+` b `+d.join+` WHERE b.project_id=$1 AND b.environment=$2 AND b.function_id=$3 AND b.id=$4`, p.ProjectID, env, fid, id).Scan(&out)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return out, nil
}
func (s *Store) List(ctx context.Context, p Principal, fid uuid.UUID, kind Kind, o Options) (Page, error) {
	out := Page{Items: []json.RawMessage{}}
	d, e := validate(kind, o)
	if e != nil {
		return out, e
	}
	if o.Sort == "" {
		o.Sort = "-created_at"
	}
	filters, _ := normalizeExecutionFilters(kind, o) // validated above
	bind := pageCursor{DeploymentID: filters.deployment, From: filters.from, To: filters.to, Owner: p.DeveloperID, Project: p.ProjectID, Function: fid, Kind: kind, Status: o.Status, Search: o.Search, Sort: o.Sort, Environment: o.Environment}
	after := bind
	if o.Cursor != "" {
		// Decode from zero: omitted optional fields must not inherit new query filters.
		after = pageCursor{}
		b, err := s.Cursors.Open(o.Cursor)
		if err != nil || json.Unmarshal(b, &after) != nil || after.ID == uuid.Nil || after.Time.IsZero() || after.Snapshot.IsZero() {
			if errors.Is(err, cursor.ErrUnavailable) {
				return out, err
			}
			return out, ErrInvalid
		}
		copy := after
		copy.Snapshot = time.Time{}
		copy.Time = time.Time{}
		copy.ID = uuid.Nil
		if copy != bind {
			return out, ErrInvalid
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, e := ancestry(ctx, tx, p, fid)
	if e != nil {
		return out, e
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	if filters.deployment != "" {
		var id uuid.UUID
		e = tx.QueryRowContext(ctx, `SELECT id FROM functions_deployments WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, filters.deployment, p.ProjectID, env, fid).Scan(&id)
		if errors.Is(e, sql.ErrNoRows) {
			return out, ErrNotFound
		}
		if e != nil {
			return out, e
		}
	}
	if o.Cursor == "" {
		if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&after.Snapshot); e != nil {
			return out, e
		}
	}
	bind.Snapshot = after.Snapshot
	args := []any{p.ProjectID, env, fid, o.Search, o.Limit + 1}
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	q := `SELECT ` + projection(d) + `,b.created_at,b.id FROM ` + d.table + ` b ` + d.join + ` WHERE b.project_id=$1 AND b.environment=$2 AND b.function_id=$3 AND ($4='' OR strpos(b.id::text,$4)>0)`
	if o.Status != "" {
		args = append(args, o.Status)
		q += ` AND b.state=$6`
	}
	if filters.deployment != "" {
		args = append(args, filters.deployment)
		q += ` AND b.deployment_id=$` + itoa(len(args))
	}
	if filters.from != "" {
		args = append(args, filters.sqlFrom, filters.sqlTo)
		q += ` AND b.created_at >= $` + itoa(len(args)-1) + ` AND b.created_at < $` + itoa(len(args))
	}
	op, order := "<", "DESC"
	if o.Sort == "created_at" {
		op, order = ">", "ASC"
	}
	if o.Cursor != "" {
		n := len(args) + 1
		args = append(args, after.Time, after.ID)
		q += ` AND (b.created_at,b.id) ` + op + ` ($` + itoa(n) + `,$` + itoa(n+1) + `)`
	}
	args = append(args, after.Snapshot)
	q += ` AND b.created_at<=$` + itoa(len(args))
	q += ` ORDER BY b.created_at ` + order + `,b.id ` + order + ` LIMIT $5`
	rows, e := tx.QueryContext(ctx, q, args...)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	var last []pageCursor
	for rows.Next() {
		var item json.RawMessage
		k := bind
		if e = rows.Scan(&item, &k.Time, &k.ID); e != nil {
			return out, e
		}
		out.Items = append(out.Items, item)
		last = append(last, k)
	}
	if e = rows.Err(); e != nil {
		return out, e
	}
	rows.Close()
	if len(out.Items) > o.Limit {
		out.Items = out.Items[:o.Limit]
		b, _ := json.Marshal(last[o.Limit-1])
		v, e := s.Cursors.Seal(b)
		if e != nil {
			return out, e
		}
		out.Page = PageInfo{&v, true}
	}
	return out, tx.Commit()
}
func itoa(n int) string {
	const digits = "0123456789"
	if n < 10 {
		return string(digits[n])
	}
	return itoa(n/10) + string(digits[n%10])
}
