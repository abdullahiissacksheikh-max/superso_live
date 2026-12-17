package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strconv"
	"strings"
	"time"
)

const runtimeColumns = `runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,status,capabilities,family`

func scanRuntime(s scanner) (Runtime, error) {
	var r Runtime
	err := s.Scan(&r.ID, &r.Language, &r.ToolchainVersion, &r.ImageDigest, &r.AdapterDigest, &r.OS, &r.Arch, &r.Protocol, &r.Status, &r.Capabilities, &r.Family)
	return r, err
}
func (o ListOptions) validateRuntime() error {
	v := o
	v.Status = ""
	if e := v.validate(); e != nil {
		return e
	}
	if o.Status != "" && o.Status != "qualified" && o.Status != "disabled" && o.Status != "revoked" {
		return ErrInvalid
	}
	return nil
}
func (s *Store) Runtimes(ctx context.Context, p Principal, o ListOptions) (RuntimePage, error) {
	if s == nil || s.DB == nil {
		return RuntimePage{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out := RuntimePage{Items: []Runtime{}}
	if e := o.validateRuntime(); e != nil {
		return out, e
	}
	var after cursor
	if o.Cursor != "" {
		b, e := s.Cursors.Open(o.Cursor)
		if e != nil || json.Unmarshal(b, &after) != nil || after.ID == uuid.Nil || after.Time.IsZero() || after.Snapshot.IsZero() || after.Binding != "runtime:"+o.binding(p) {
			return out, ErrInvalid
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := lockedProject(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	if o.Environment != "" && o.Environment != env {
		return out, ErrConflict
	}
	if o.Cursor == "" {
		if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&after.Snapshot); err != nil {
			return out, err
		}
	}
	op, order := "<", "DESC"
	if o.Sort == "created_at" {
		op, order = ">", "ASC"
	}
	args := []any{o.Status, o.Search, o.Limit + 1}
	q := `SELECT ` + runtimeColumns + `,created_at,id FROM functions_runtimes WHERE status='qualified' AND ($1='' OR status=$1) AND ($2='' OR strpos(lower(runtime_key),lower($2))>0 OR strpos(lower(language),lower($2))>0)`
	if o.Cursor != "" {
		q += ` AND (created_at,id) ` + op + ` ($4,$5)`
		args = append(args, after.Time, after.ID)
	}
	args = append(args, after.Snapshot)
	// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
	q += ` AND created_at<=$` + strconv.Itoa(len(args))
	q += ` ORDER BY created_at ` + order + `,id ` + order + ` LIMIT $3`
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var keys []cursor
	for rows.Next() {
		var r Runtime
		var k cursor
		err = rows.Scan(&r.ID, &r.Language, &r.ToolchainVersion, &r.ImageDigest, &r.AdapterDigest, &r.OS, &r.Arch, &r.Protocol, &r.Status, &r.Capabilities, &r.Family, &k.Time, &k.ID)
		if err != nil {
			return out, err
		}
		out.Items = append(out.Items, r)
		keys = append(keys, k)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	rows.Close()
	if len(out.Items) > o.Limit {
		out.Page.HasMore = true
		out.Items = out.Items[:o.Limit]
		k := keys[o.Limit-1]
		k.Binding = "runtime:" + o.binding(p)
		k.Snapshot = after.Snapshot
		b, _ := json.Marshal(k)
		v, e := s.Cursors.Seal(b)
		if e != nil {
			return out, e
		}
		out.Page.NextCursor = &v
	}
	return out, tx.Commit()
}
func (s *Store) Runtime(ctx context.Context, p Principal, key string) (Runtime, error) {
	if s == nil || s.DB == nil {
		return Runtime{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if !runtimePattern.MatchString(key) || strings.TrimSpace(key) != key {
		return Runtime{}, ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Runtime{}, err
	}
	defer tx.Rollback()
	if _, err = lockedProject(ctx, tx, p, false); err != nil {
		return Runtime{}, err
	}
	r, err := scanRuntime(tx.QueryRowContext(ctx, `SELECT `+runtimeColumns+` FROM functions_runtimes WHERE runtime_key=$1`, key))
	if errors.Is(err, sql.ErrNoRows) {
		return Runtime{}, ErrNotFound
	}
	if err != nil {
		return Runtime{}, err
	}
	return r, tx.Commit()
}
