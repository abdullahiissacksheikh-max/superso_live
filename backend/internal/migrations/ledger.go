package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"time"
)

const LockID int64 = 74321051

var ErrLedger = errors.New("migration ledger or database role incompatible")
var ErrBusy = errors.New("migration in progress")
var revisionPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)
var digestPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Never return a connection carrying a session lock to a pool. A dedicated
// direct connection cannot transparently reconnect after a backend dies.
func locked(ctx context.Context, db *sql.DB, run func(*sql.Conn) error) error {
	c, e := db.Conn(ctx)
	if e != nil {
		return ErrLedger
	}
	defer func() { _ = c.Raw(func(any) error { return driver.ErrBadConn }); _ = c.Close() }()
	var ok bool
	if c.QueryRowContext(ctx, "SELECT pg_catalog.pg_try_advisory_lock($1)", LockID).Scan(&ok) != nil {
		return ErrLedger
	}
	if !ok {
		return ErrBusy
	}
	return run(c)
}

type queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func held(ctx context.Context, c queryer) error {
	var ok bool
	if c.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM pg_catalog.pg_locks
 WHERE locktype='advisory' AND pid=pg_catalog.pg_backend_pid() AND classid=0 AND objid=$1 AND objsubid=1 AND mode='ExclusiveLock' AND granted)`, LockID).Scan(&ok) != nil || !ok {
		return ErrBusy
	}
	return nil
}

func hash(b []byte) string     { d := sha256.Sum256(b); return hex.EncodeToString(d[:]) }
func fingerprint(x any) string { b, _ := json.Marshal(x); return hash(b) }

type entry struct {
	ID                     int64
	Name, Source, Revision string
	Adopted                bool
}
type inventory struct {
	Ledger, Legacy bool
	Journal        string
	Applied        []entry
}

func inspect(ctx context.Context, c queryer, all []Migration, release bool) (inventory, []Migration, error) {
	var v inventory
	names := map[string]string{}
	for _, m := range all {
		if m.Name == "" || m.SQL == "" || names[m.Name] != "" {
			return v, nil, ErrLedger
		}
		names[m.Name] = hash([]byte(m.SQL))
	}
	if len(names) == 0 {
		return v, nil, ErrLedger
	}
	var attempts bool
	var cols int
	e := c.QueryRowContext(ctx, `SELECT to_regclass('public.schema_migrations') IS NOT NULL,
 to_regclass('public.schema_migration_attempts') IS NOT NULL,
 (SELECT count(*) FROM pg_catalog.pg_attribute WHERE attrelid=to_regclass('public.schema_migrations')
 AND attname IN ('source_sha256','release_revision','started_at','adopted') AND NOT attisdropped)`).Scan(&v.Ledger, &attempts, &cols)
	if e != nil || cols != 0 && cols != 4 || attempts != (cols == 4) {
		return v, nil, ErrLedger
	}
	if !v.Ledger {
		var empty bool
		if !release || c.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT FROM pg_catalog.pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('r','p','m','f'))`).Scan(&empty) != nil || !empty {
			return v, nil, ErrLedger
		}
		return v, all, nil
	}
	v.Legacy = cols == 0
	query := `SELECT id,name,source_sha256,release_revision,adopted,started_at IS NOT NULL AND applied_at>=started_at FROM ONLY public.schema_migrations ORDER BY id`
	if v.Legacy {
		if !release {
			return v, nil, ErrLedger
		}
		query = `SELECT id,name,'','',false,applied_at IS NOT NULL FROM ONLY public.schema_migrations ORDER BY id`
	}
	rows, e := c.QueryContext(ctx, query)
	if e != nil {
		return v, nil, ErrLedger
	}
	defer rows.Close()
	var last int64
	for rows.Next() {
		var r entry
		var valid bool
		if rows.Scan(&r.ID, &r.Name, &r.Source, &r.Revision, &r.Adopted, &valid) != nil || !valid || r.ID <= last || names[r.Name] == "" || !v.Legacy && (names[r.Name] != r.Source || !revisionPattern.MatchString(r.Revision)) {
			return v, nil, ErrLedger
		}
		last = r.ID
		delete(names, r.Name)
		v.Applied = append(v.Applied, r)
	}
	if rows.Err() != nil {
		return v, nil, ErrLedger
	}
	if release && !v.Legacy {
		// Pin interrupted and failed attempts too. Retrying a partial run
		// requires explicit review of the changed history.
		if c.QueryRowContext(ctx, `SELECT encode(sha256(convert_to(coalesce(string_agg(
        jsonb_build_array(id,version,name,source_sha256,release_revision,extract(epoch FROM started_at),extract(epoch FROM finished_at),outcome)::text,',' ORDER BY id),''),'UTF8')),'hex') FROM public.schema_migration_attempts`).Scan(&v.Journal) != nil {
			return v, nil, ErrLedger
		}

		var coherent bool
		if c.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT FROM public.schema_migrations m
 FULL JOIN (SELECT * FROM public.schema_migration_attempts WHERE outcome IN ('applied','adopted')) a
 ON a.version=m.id AND a.name=m.name AND a.source_sha256=m.source_sha256 AND a.release_revision=m.release_revision
 AND m.adopted=(a.outcome='adopted') AND a.finished_at>=a.started_at WHERE m.id IS NULL OR a.version IS NULL)`).Scan(&coherent) != nil || !coherent {
			return v, nil, ErrLedger
		}
	}
	var pending []Migration
	for _, m := range all {
		if names[m.Name] != "" {
			pending = append(pending, m)
		}
	}
	return v, pending, nil
}

// CheckRuntime is deliberately unconditional for ordinary API and media startup.
// The shared transaction lock keeps a partially upgraded ledger from becoming ready.
func CheckRuntime(ctx context.Context, db *sql.DB, stage string, media bool, all []Migration) error {
	return checkRuntime(ctx, db, stage, media, all, nil, false, false)
}

// CheckOwnerRuntime keeps the normal role, ownership, migration lock and exact
// ledger checks. Only the required application privileges differ.
func CheckOwnerRuntime(ctx context.Context, db *sql.DB, stage string, all []Migration, setup bool) error {
	return checkRuntime(ctx, db, stage, false, all, &setup, false, false)
}

// CheckOwnerProjectsRuntime admits only a closed owner portal with project CRUD.
func CheckOwnerProjectsRuntime(ctx context.Context, db *sql.DB, stage string, all []Migration) error {
	closed := false
	return checkRuntime(ctx, db, stage, false, all, &closed, true, false)
}

// CheckOwnerProjectAPIRuntime admits only the closed projects profile plus API key management.
func CheckOwnerProjectAPIRuntime(ctx context.Context, db *sql.DB, stage string, all []Migration) error {
	closed := false
	return checkRuntime(ctx, db, stage, false, all, &closed, true, true)
}

func checkRuntime(ctx context.Context, db *sql.DB, stage string, media bool, all []Migration, ownerSetup *bool, projects, keys bool) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return ErrLedger
	}
	defer tx.Rollback()
	var ok bool
	if tx.QueryRowContext(ctx, `SELECT pg_catalog.current_schema()='public' AND pg_catalog.pg_try_advisory_xact_lock_shared($1)`, LockID).Scan(&ok) != nil || !ok {
		return ErrBusy
	}
	if _, e = tx.ExecContext(ctx, "SET LOCAL search_path=pg_catalog,public"); e != nil {
		return ErrLedger
	}
	var user, name string
	if tx.QueryRowContext(ctx, `SELECT current_user,current_database(),session_user=current_user
 AND NOT (rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls)
 AND NOT has_schema_privilege('public','CREATE') AND NOT has_database_privilege(current_database(),'CREATE')
 AND NOT has_table_privilege('public.schema_migrations','INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
 AND NOT has_any_column_privilege('public.schema_migrations','INSERT,UPDATE,REFERENCES')
 AND NOT has_table_privilege('public.schema_migration_attempts','INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
 AND NOT has_any_column_privilege('public.schema_migration_attempts','INSERT,UPDATE,REFERENCES')
 AND NOT has_sequence_privilege(pg_get_serial_sequence('public.schema_migration_attempts','id'),'USAGE,UPDATE')
 AND NOT has_sequence_privilege(pg_get_serial_sequence('public.schema_migrations','id'),'USAGE,UPDATE')
 AND has_table_privilege('public.schema_migrations','SELECT')
 AND NOT EXISTS(SELECT FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('r','p','S') AND pg_has_role(relowner,'MEMBER'))
 FROM pg_roles WHERE rolname=current_user`).Scan(&user, &name, &ok) != nil || !ok {
		return ErrLedger
	}
	role, mediaRole := "", ""
	switch stage {
	case "development":
		role, mediaRole = "superso_dev_local", "superso_dev_media"
	case "staging":
		role, mediaRole = "superso_stage_local", "superso_stage_media"
	case "production":
		role, mediaRole = "superso_live", "superso_production_media"
	default:
		return ErrLedger
	}
	if name != "superso_"+stage && (stage == "production" || name != "ops_"+stage && name != "ops_"+stage+"_restored" && name != "upgrade") {
		return ErrLedger
	}
	if media {
		role = mediaRole
	}
	if user != role {
		return ErrLedger
	}
	if ownerSetup != nil {
		if err := checkOwnerGrants(ctx, tx, *ownerSetup, projects, keys); err != nil {
			return err
		}
	} else if err := checkServiceGrants(ctx, tx, media); err != nil {
		return err
	}
	if _, pending, e := inspect(ctx, tx, all, false); e != nil || len(pending) > 0 {
		return ErrLedger
	}
	return tx.Commit()
}

func checkServiceGrants(ctx context.Context, tx *sql.Tx, media bool) error {
	var ok bool
	tables := []string{"admins", "projects", "api_keys", "db_documents"}
	if media {
		tables = []string{"live_processing_jobs"}
	}
	for _, t := range tables {
		if tx.QueryRowContext(ctx, `SELECT has_table_privilege($1,'SELECT') AND has_table_privilege($1,'UPDATE')`, "public."+t).Scan(&ok) != nil || !ok {
			return ErrLedger
		}
	}
	// The AFTER INSERT trigger on projects runs as the calling role and
	// writes only the fence's project_id. Honor a column-only grant.
	if !media && (tx.QueryRowContext(ctx, `SELECT NOT has_any_column_privilege('public.projects','INSERT')
 OR has_column_privilege('public.db_collection_project_fences','project_id','INSERT')`).Scan(&ok) != nil || !ok) {
		return ErrLedger
	}
	if media && (tx.QueryRowContext(ctx, `SELECT NOT has_any_column_privilege('public.admins','SELECT,INSERT,UPDATE') AND NOT has_table_privilege('public.admins','DELETE,TRUNCATE')
 AND NOT has_any_column_privilege('public.api_keys','SELECT,INSERT,UPDATE') AND NOT has_table_privilege('public.api_keys','DELETE,TRUNCATE')
 AND has_table_privilege('public.media_worker_events','SELECT') AND has_table_privilege('public.media_worker_events','INSERT')
 AND has_sequence_privilege(pg_get_serial_sequence('public.media_worker_events','seq'),'USAGE')`).Scan(&ok) != nil || !ok) {
		return ErrLedger
	}
	return nil
}
