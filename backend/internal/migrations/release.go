package migrations

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Plan is recomputed under the migration lock before any persistent write.
type Plan struct {
	Stage         string   `json:"stage"`
	Revision      string   `json:"revision"`
	BinarySHA256  string   `json:"binary_sha256"`
	CatalogSHA256 string   `json:"catalog_sha256"`
	HistorySHA256 string   `json:"history_sha256"`
	Legacy        bool     `json:"legacy"`
	Functions     bool     `json:"functions"`
	Pending       []string `json:"pending"`
}

type Release struct {
	Stage, Revision, BinarySHA256 string
	Functions                     bool
	FixtureGrants                 func(context.Context, *sql.Conn) error
	Target                        func(context.Context, *sql.Conn) error
	Approve                       func(Plan) error // nil means plan only
}

// Migrate owns one backend for the whole operation. Unknown, modified or
// incomplete provenance is never treated as a missing migration. A historical
// name-only ledger requires approval over its exact inventory and new catalog.
func Migrate(ctx context.Context, db *sql.DB, all []Migration, r Release) (plan Plan, err error) {
	if db == nil || r.Target == nil || !revisionPattern.MatchString(r.Revision) || !digestPattern.MatchString(r.BinarySHA256) {
		return plan, ErrLedger
	}
	err = locked(ctx, db, func(c *sql.Conn) error {
		if r.Target(ctx, c) != nil {
			return ErrLedger
		}
		if _, e := c.ExecContext(ctx, "SET search_path=public"); e != nil {
			return ErrLedger
		}
		v, pending, e := inspect(ctx, c, all, true)
		if e != nil {
			return e
		}
		plan = Plan{Stage: r.Stage, Revision: r.Revision, BinarySHA256: r.BinarySHA256, CatalogSHA256: fingerprint(all), HistorySHA256: fingerprint(v), Legacy: v.Legacy, Functions: r.Functions, Pending: []string{}}
		for _, m := range pending {
			plan.Pending = append(plan.Pending, m.Name)
		}
		if r.Approve == nil {
			return held(ctx, c)
		}
		if r.Approve(plan) != nil {
			return errors.New("migration approval or backup unavailable")
		}
		if e = held(ctx, c); e != nil {
			return e
		}
		if !v.Ledger || v.Legacy {
			if e = bootstrap(ctx, c, v, all, r.Revision); e != nil {
				return e
			}
		}
		for _, m := range pending {
			if e = applyRelease(ctx, c, m, r.Revision); e != nil {
				return e
			}
		}
		if _, pending, e := inspect(ctx, c, all, true); e != nil || len(pending) != 0 {
			return ErrLedger
		}
		if r.FixtureGrants != nil && (held(ctx, c) != nil || r.FixtureGrants(ctx, c) != nil) {
			return ErrLedger
		}
		return held(ctx, c)
	})
	return
}

func bootstrap(ctx context.Context, c *sql.Conn, v inventory, all []Migration, revision string) error {
	tx, e := c.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if e != nil {
		return ErrLedger
	}
	defer tx.Rollback()
	if !v.Ledger {
		if _, e = tx.ExecContext(ctx, `CREATE TABLE public.schema_migrations(id BIGSERIAL PRIMARY KEY,name VARCHAR(255) NOT NULL UNIQUE,applied_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp())`); e != nil {
			return ErrLedger
		}
	}
	if _, e = tx.ExecContext(ctx, `ALTER TABLE public.schema_migrations ADD COLUMN source_sha256 text,ADD COLUMN release_revision text,ADD COLUMN started_at timestamptz,ADD COLUMN adopted boolean;
 CREATE TABLE public.schema_migration_attempts (
 id bigserial PRIMARY KEY,version bigint UNIQUE,name text NOT NULL,source_sha256 text NOT NULL,release_revision text NOT NULL,
 started_at timestamptz NOT NULL DEFAULT clock_timestamp(),finished_at timestamptz,
 outcome text NOT NULL CHECK(outcome IN ('started','failed','applied','adopted')));`); e != nil {
		return ErrLedger
	}
	sources := map[string]string{}
	for _, m := range all {
		sources[m.Name] = hash([]byte(m.SQL))
	}
	for _, r := range v.Applied {
		if _, e = tx.ExecContext(ctx, `WITH m AS (UPDATE public.schema_migrations SET source_sha256=$1,release_revision=$2,started_at=applied_at,adopted=true WHERE id=$3 AND name=$4 RETURNING *)
  INSERT INTO public.schema_migration_attempts(version,name,source_sha256,release_revision,started_at,finished_at,outcome) SELECT id,name,source_sha256,release_revision,statement_timestamp(),clock_timestamp(),'adopted' FROM m`, sources[r.Name], revision, r.ID, r.Name); e != nil {
			return ErrLedger
		}
	}
	if _, e = tx.ExecContext(ctx, `ALTER TABLE public.schema_migrations ALTER COLUMN source_sha256 SET NOT NULL,ALTER COLUMN release_revision SET NOT NULL,ALTER COLUMN started_at SET NOT NULL,ALTER COLUMN adopted SET NOT NULL`); e != nil || held(ctx, tx) != nil {
		return ErrLedger
	}
	if e = tx.Commit(); e != nil {
		return ErrLedger
	}
	return nil
}

func applyRelease(ctx context.Context, c *sql.Conn, m Migration, revision string) (err error) {
	if e := held(ctx, c); e != nil {
		return e
	}
	var attempt int64
	if c.QueryRowContext(ctx, `INSERT INTO public.schema_migration_attempts(name,source_sha256,release_revision,outcome) VALUES($1,$2,$3,'started') RETURNING id`, m.Name, hash([]byte(m.SQL)), revision).Scan(&attempt) != nil {
		return ErrLedger
	}
	defer func() {
		if err != nil {
			// On disconnect leave a visible interrupted attempt. Never reacquire a
			// different connection to manufacture a terminal record.
			finish, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if held(finish, c) == nil {
				_, _ = c.ExecContext(finish, `UPDATE public.schema_migration_attempts SET finished_at=clock_timestamp(),outcome='failed' WHERE id=$1 AND outcome='started'`, attempt)
			}
		}
	}()
	tx, e := c.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if e != nil {
		return ErrLedger
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, m.SQL); e != nil {
		return errors.New("migration failed: " + m.Name)
	}
	res, e := tx.ExecContext(ctx, `WITH inserted AS (
  INSERT INTO public.schema_migrations(name,source_sha256,release_revision,started_at,applied_at,adopted)
  SELECT name,source_sha256,release_revision,started_at,clock_timestamp(),false FROM public.schema_migration_attempts WHERE id=$1 AND outcome='started' RETURNING id)
 UPDATE public.schema_migration_attempts SET outcome='applied',version=inserted.id,finished_at=clock_timestamp() FROM inserted WHERE public.schema_migration_attempts.id=$1`, attempt)
	if e != nil {
		return ErrLedger
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 || held(ctx, tx) != nil {
		return ErrLedger
	}
	if tx.Commit() != nil {
		return ErrLedger
	}
	return nil
}
