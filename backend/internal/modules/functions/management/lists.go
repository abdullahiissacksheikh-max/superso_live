package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"time"
	"unicode/utf8"
)

type cursor struct {
	Snapshot time.Time `json:"snapshot"`
	Time     time.Time `json:"t"`
	ID       uuid.UUID `json:"i"`
	Binding  string    `json:"b"`
}

func options(o ListOptions, search bool) (ListOptions, error) {
	if o.Limit == 0 {
		o.Limit = 20
	}
	if o.Limit < 1 || o.Limit > 100 || len(o.Cursor) > 2048 || o.Status != "" || len(o.Search) > 100 || !utf8.ValidString(o.Search) || strings.ContainsRune(o.Search, 0) || !search && o.Search != "" || o.Sort != "" && o.Sort != "created_at" && o.Sort != "-created_at" || o.Environment != "" && o.Environment != "development" && o.Environment != "production" {
		return o, ErrInvalid
	}
	if o.Sort == "" {
		o.Sort = "-created_at"
	}
	return o, nil
}
func binding(p Principal, parent uuid.UUID, operation string, o ListOptions) string {
	b, _ := json.Marshal(struct {
		Project, Owner, Parent               uuid.UUID
		Operation, Search, Sort, Environment string
	}{p.ProjectID, p.DeveloperID, parent, operation, o.Search, o.Sort, o.Environment})
	return hash(b)
}
func listIDs(ctx context.Context, tx *sql.Tx, table, where string, args []any, o ListOptions, bind string, signer *fncursor.Signer) ([]uuid.UUID, PageInfo, error) {
	ids := []uuid.UUID{}
	var page PageInfo
	var after cursor
	if o.Cursor != "" {
		b, err := signer.Open(o.Cursor)
		if err != nil || json.Unmarshal(b, &after) != nil || after.ID == uuid.Nil || after.Time.IsZero() || after.Snapshot.IsZero() || after.Binding != bind {
			return ids, page, ErrInvalid
		}
	}
	if o.Cursor == "" {
		if err := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&after.Snapshot); err != nil {
			return ids, page, err
		}
	}
	// table/where are package-owned SQL constants. User filters are placeholders.
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	query := `SELECT id,created_at FROM ` + table + ` WHERE ` + where
	order, compare := "DESC", "<"
	if o.Sort == "created_at" {
		order, compare = "ASC", ">"
	}
	if o.Cursor != "" {
		n := len(args)
		query += ` AND (created_at,id) ` + compare + ` ($` + itoa(n+1) + `,$` + itoa(n+2) + `)`
		args = append(args, after.Time, after.ID)
	}
	args = append(args, after.Snapshot)
	query += ` AND created_at<=$` + itoa(len(args))
	query += ` ORDER BY created_at ` + order + `,id ` + order + ` LIMIT $` + itoa(len(args)+1)
	args = append(args, o.Limit+1)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return ids, page, err
	}
	defer rows.Close()
	type row struct {
		id      uuid.UUID
		created time.Time
	}
	found := []row{}
	for rows.Next() {
		var r row
		if err = rows.Scan(&r.id, &r.created); err != nil {
			return ids, page, err
		}
		found = append(found, r)
	}
	if err = rows.Err(); err != nil {
		return ids, page, err
	}
	if len(found) > o.Limit {
		page.HasMore = true
		found = found[:o.Limit]
		last := found[len(found)-1]
		b, _ := json.Marshal(cursor{Time: last.created, ID: last.id, Binding: bind, Snapshot: after.Snapshot})
		v, e := signer.Seal(b)
		if e != nil {
			return ids, page, e
		}
		page.NextCursor = &v
	}
	for _, r := range found {
		ids = append(ids, r.id)
	}
	return ids, page, nil
}
func itoa(n int) string {
	const digits = "0123456789"
	if n < 10 {
		return string(digits[n])
	}
	return itoa(n/10) + string(digits[n%10])
}
func (s *Store) ListSecrets(ctx context.Context, p Principal, o ListOptions) (Page[Secret], error) {
	out := Page[Secret]{Items: []Secret{}}
	var err error
	o, err = options(o, true)
	if err != nil {
		return out, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := project(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	ids, page, err := listIDs(ctx, tx, "functions_secrets", `project_id=$1 AND environment=$2 AND deleted_at IS NULL AND ($3='' OR strpos(lower(name),lower($3))>0)`, []any{p.ProjectID, env, o.Search}, o, binding(p, uuid.Nil, "M48", o), s.Cursors)
	if err != nil {
		return out, err
	}
	out.Page = page
	for _, id := range ids {
		secret, e := scanSecret(tx.QueryRowContext(ctx, `SELECT `+secretColumns+` FROM functions_secrets WHERE id=$1`, id))
		if e != nil {
			return out, e
		}
		out.Items = append(out.Items, secret)
	}
	return out, tx.Commit()
}
func (s *Store) ListSecretVersions(ctx context.Context, p Principal, secret uuid.UUID, o ListOptions) (Page[SecretVersion], error) {
	out := Page[SecretVersion]{Items: []SecretVersion{}}
	var err error
	o, err = options(o, false)
	if err != nil {
		return out, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := project(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	if _, err = scanSecret(tx.QueryRowContext(ctx, `SELECT `+secretColumns+` FROM functions_secrets WHERE id=$1 AND project_id=$2 AND environment=$3 AND deleted_at IS NULL`, secret, p.ProjectID, env)); err != nil {
		return out, err
	}
	ids, page, err := listIDs(ctx, tx, "functions_secret_versions", `project_id=$1 AND environment=$2 AND secret_id=$3`, []any{p.ProjectID, env, secret}, o, binding(p, secret, "M52", o), s.Cursors)
	if err != nil {
		return out, err
	}
	out.Page = page
	for _, id := range ids {
		version, e := scanVersion(tx.QueryRowContext(ctx, `SELECT `+versionColumns+` FROM functions_secret_versions WHERE id=$1`, id))
		if e != nil {
			return out, e
		}
		out.Items = append(out.Items, version)
	}
	return out, tx.Commit()
}
func (s *Store) ListConfigurations(ctx context.Context, p Principal, functionID uuid.UUID, o ListOptions) (Page[Configuration], error) {
	out := Page[Configuration]{Items: []Configuration{}}
	var err error
	o, err = options(o, false)
	if err != nil {
		return out, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := project(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	if err = function(ctx, tx, p, env, functionID, false); err != nil {
		return out, err
	}
	ids, page, err := listIDs(ctx, tx, "functions_configurations", `project_id=$1 AND environment=$2 AND function_id=$3`, []any{p.ProjectID, env, functionID}, o, binding(p, functionID, "M22", o), s.Cursors)
	if err != nil {
		return out, err
	}
	out.Page = page
	for _, id := range ids {
		config, e := readConfiguration(ctx, tx, p, env, functionID, id)
		if e != nil {
			return out, e
		}
		out.Items = append(out.Items, config)
	}
	return out, tx.Commit()
}
