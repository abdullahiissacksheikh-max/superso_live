package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
)

const (
	buildArtifact byte = iota + 1
	abortArtifact
	retireArtifact
	maintenanceArtifact
)

// Fixed-size protocol. No SQL, names, paths or fragments cross the socket.
// The durable job (or project-cleanup receipt) is the only source of artifacts.
type indexRequest struct {
	Version, Action        byte
	Project, Record, Lease uuid.UUID
	Ordinal                uint32
	Backend                int32
	Deadline               int64
}

var errWorker = errors.New("index worker unavailable or denied")

func (r *indexRepository) artifact(ctx context.Context, conn *sql.Conn, schema string, req indexRequest, item indexengine.Physical) error {
	if !r.workerConfigured {
		// Historical owner-only installations and isolated migration fixtures.
		// Never try inline DDL from a restricted role or after a worker error.
		var owner bool
		if err := conn.QueryRowContext(ctx, `SELECT relowner=current_user::regrole FROM pg_class WHERE oid='db_documents'::regclass`).Scan(&owner); err != nil || !owner {
			return errWorker
		}
		if req.Action == buildArtifact {
			_, err := conn.ExecContext(ctx, item.SQL)
			return err
		}
		return dropIndexArtifact(ctx, conn, schema, item.Name)
	}
	if schema != "public" || conn.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&req.Backend) != nil {
		return errWorker
	}
	req.Version = 1
	if err := requestArtifact(ctx, r.workerSocket, req); err != nil {
		return err
	}
	if req.Action != buildArtifact {
		var absent bool
		if conn.QueryRowContext(ctx, `SELECT to_regclass(quote_ident($1)||'.'||quote_ident($2)) IS NULL`, schema, item.Name).Scan(&absent) != nil || !absent {
			return errWorker
		}
	}
	return nil
}

func requestArtifact(ctx context.Context, path string, req indexRequest) error {
	owner, err := socketOwner(path, true)
	if err != nil {
		return errWorker
	}
	duration := 65 * time.Second
	if req.Action == buildArtifact {
		duration = 245 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()
	deadline, _ := ctx.Deadline()
	req.Deadline = deadline.UnixNano()
	c, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "unix", path)
	if err != nil {
		return errWorker
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	if !indexPeer(c.(*net.UnixConn), owner) || c.SetDeadline(deadline) != nil || binary.Write(c, binary.BigEndian, req) != nil {
		return errWorker
	}
	var response [1]byte
	if _, err = io.ReadFull(c, response[:]); err != nil {
		return errWorker
	}
	switch response[0] {
	case 1:
		return nil
	case 2:
		return &pgconn.PgError{Code: "23505"}
	}
	return errWorker
}

// IndexWorker is a local, bounded sidecar. Each operation uses one pinned
// direct database session. Never connect through a transaction pooler.
type IndexWorker struct {
	DB                             *sql.DB
	WorkerRole, APIRole, OwnerRole string
	APIUID                         int
}

func (w IndexWorker) check(ctx context.Context, conn *sql.Conn) error {
	var ready bool
	err := conn.QueryRowContext(ctx, `
 SELECT current_user=$1 AND session_user=$1 AND current_schema()='public'
 AND current_setting('standard_conforming_strings')='on'
 AND (SELECT relowner FROM pg_class WHERE oid='public.db_documents'::regclass)=$3::text::regrole
 AND (SELECT NOT rolinherit AND rolcanlogin FROM pg_roles WHERE rolname=$1)
 AND (SELECT NOT rolcanlogin AND has_schema_privilege(oid,'public','CREATE') FROM pg_roles WHERE rolname=$3)
 AND NOT EXISTS(SELECT FROM pg_roles WHERE rolname IN ($1,$2,$3) AND
    (rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls OR (rolname<>$3 AND has_schema_privilege(oid,'public','CREATE'))))
 AND NOT EXISTS(SELECT FROM pg_auth_members WHERE member=$3::text::regrole
     OR member=current_user::regrole AND (roleid<>$3::text::regrole OR admin_option OR NOT COALESCE((to_jsonb(pg_auth_members)->>'set_option')::boolean,true)))
 AND pg_has_role(current_user,$3::name,'MEMBER') AND NOT pg_has_role(current_user,$3::name,'USAGE')
 AND NOT pg_has_role($2::name,current_user,'MEMBER') AND NOT pg_has_role($2::name,$3::name,'MEMBER')
 AND NOT EXISTS(SELECT FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p','v','m','f') AND c.relowner IN (current_user::regrole,$3::text::regrole) AND c.oid<>'public.db_documents'::regclass)
 AND NOT EXISTS(SELECT FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p','v','m','f')
  AND (has_table_privilege(c.oid,'DELETE,TRUNCATE,TRIGGER')
   OR has_any_column_privilege(c.oid,'INSERT,UPDATE,REFERENCES')
   OR c.relname NOT IN ('db_indexes','db_index_jobs','db_project_index_maintenance') AND has_any_column_privilege(c.oid,'SELECT')
   OR c.oid<>'public.db_documents'::regclass AND (has_table_privilege($3::name,c.oid,'DELETE,TRUNCATE,TRIGGER')
   OR has_any_column_privilege($3::name,c.oid,'SELECT,INSERT,UPDATE,REFERENCES'))))
 AND NOT EXISTS(SELECT FROM (VALUES ('db_indexes'),('db_index_jobs'),('db_project_index_maintenance')) AS t(tbl)
 WHERE NOT has_table_privilege('public.'||tbl,'SELECT'))
 `, w.WorkerRole, w.APIRole, w.OwnerRole).Scan(&ready)
	if err != nil || !ready {
		return errWorker
	}
	return nil
}

func (w IndexWorker) Listen(ctx context.Context, path string) (*net.UnixListener, error) {
	uid, err := socketOwner(path, false)
	if err != nil || uid != os.Geteuid() || w.APIUID < 0 || w.DB == nil {
		return nil, errWorker
	}
	conn, err := w.DB.Conn(ctx)
	if err != nil {
		return nil, errWorker
	}
	defer discardWorkerSession(conn)
	if w.check(ctx, conn) != nil {
		return nil, errWorker
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, errWorker
	}
	if os.Chmod(path, 0660) != nil {
		l.Close()
		return nil, errWorker
	}
	return l, nil
}

func (w IndexWorker) Serve(ctx context.Context, l *net.UnixListener) error {
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	defer l.Close()
	var wg sync.WaitGroup
	defer wg.Wait()
	slots := make(chan struct{}, 8)
	for {
		c, err := l.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return errWorker
		}
		select {
		case slots <- struct{}{}:
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-slots }()
				defer c.Close()
				w.handle(ctx, c)
			}()
		default:
			c.Close()
		}
	}
}

func (w IndexWorker) handle(ctx context.Context, c *net.UnixConn) {
	var req indexRequest
	if !indexPeer(c, w.APIUID) || c.SetDeadline(time.Now().Add(2*time.Second)) != nil || binary.Read(c, binary.BigEndian, &req) != nil {
		return
	}
	deadline := time.Unix(0, req.Deadline)
	remaining := time.Until(deadline)
	if req.Version != 1 || req.Project == uuid.Nil || req.Record == uuid.Nil || req.Action < buildArtifact || req.Action > maintenanceArtifact || remaining <= 0 || remaining > 245*time.Second || (req.Action != buildArtifact && remaining > 65*time.Second) || c.SetDeadline(deadline) != nil {
		return
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	// Disconnect, unexpected input or request timeout cancels server DDL too.
	go func() { var b [1]byte; c.Read(b[:]); cancel() }()
	result := byte(0)
	err := w.execute(ctx, req)
	if err == nil {
		result = 1
	} else if safeIndexFailure(err) == "UNIQUE_CONFLICT" {
		result = 2
	}
	c.Write([]byte{result})
}

func (w IndexWorker) execute(ctx context.Context, req indexRequest) error {
	conn, err := w.DB.Conn(ctx)
	if err != nil {
		return errWorker
	}
	defer discardWorkerSession(conn)
	if w.check(ctx, conn) != nil {
		return errWorker
	}
	if _, err = conn.ExecContext(ctx, `SET lock_timeout='5s';SET statement_timeout='4min'`); err != nil {
		return errWorker
	}
	defer resetIndexSession(conn)
	// Order abandoned requests with retries, including project deletion.
	key := "superso:index-worker:" + req.Project.String()
	if _, err = conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended($1,0))`, key); err != nil {
		return errWorker
	}
	defer unlockIndexSession(conn, key)
	lock := "superso:index-job:" + req.Record.String()
	if req.Action == maintenanceArtifact {
		lock = "superso:index-project-maintenance:" + req.Project.String()
	}
	var held bool
	if err = conn.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM pg_locks l JOIN pg_stat_activity a USING(pid)
 WHERE l.locktype='advisory' AND l.granted AND l.mode='ExclusiveLock' AND l.objsubid=1
 AND l.database=(SELECT oid FROM pg_database WHERE datname=current_database())
 AND l.classid::bigint=(hashtextextended($1,0)>>32 & 4294967295) AND l.objid::bigint=(hashtextextended($1,0) & 4294967295)
 AND l.pid=$2 AND a.usename=$3)`, lock, req.Backend, w.APIRole).Scan(&held); err != nil || !held {
		return errWorker
	}
	if req.Action == maintenanceArtifact {
		return w.workerMaintenance(ctx, conn, req)
	}
	return w.workerJob(ctx, conn, req)
}

func (w IndexWorker) workerMaintenance(ctx context.Context, conn *sql.Conn, req indexRequest) error {
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var raw []byte
	if err = tx.QueryRowContext(ctx, `SELECT manifest FROM db_project_index_maintenance WHERE project_id=$1 AND receipt_id=$2 AND state='cleaning'`, req.Project, req.Record).Scan(&raw); err != nil {
		return err
	}
	var stored maintenanceManifest
	fresh, err := (&indexRepository{}).maintenanceManifest(ctx, tx, req.Project)
	if err != nil || json.Unmarshal(raw, &stored) != nil || validateMaintenanceArtifacts(fresh) != nil || int64(req.Ordinal) >= int64(len(fresh.Artifacts)) {
		return errWorker
	}
	before, _ := maintenanceJSON(stored)
	after, _ := maintenanceJSON(fresh)
	if string(before) != string(after) || tx.Commit() != nil {
		return errWorker
	}
	return w.drop(ctx, conn, fresh.Artifacts[req.Ordinal])
}

func (w IndexWorker) workerJob(ctx context.Context, conn *sql.Conn, req indexRequest) error {
	job, err := scanIndexJob(conn.QueryRowContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 AND id=$2`, req.Project, req.Record))
	if err != nil {
		return err
	}
	current, err := scanIndex(conn.QueryRowContext(ctx, `SELECT `+indexLifecycleColumns+` FROM db_indexes WHERE project_id=$1 AND id=$2`, req.Project, job.IndexID))
	if err != nil {
		return err
	}
	var def model.Index
	if json.Unmarshal(job.Definition, &def) != nil || def.ProjectID != req.Project || def.ID != current.ID || def.Collection != current.Collection || def.Revision != job.SourceRevision {
		return errWorker
	}
	a, _ := indexengine.Fingerprint(&def)
	b, _ := indexengine.Fingerprint(current)
	if a == "" || a != b {
		return errWorker
	}
	generation := job.Generation
	names := job.PhysicalNames
	if req.Action == retireArtifact {
		if job.State != "activated" && job.State != "recovery_required" || current.Revision != job.SourceRevision+1 || current.Generation != job.Generation {
			return errWorker
		}
		if job.Action == "delete" {
			if current.State != "deleting" {
				return errWorker
			}
		} else {
			generation--
		}
		names = job.PreviousNames
	} else {
		if job.Action == "delete" || current.Generation+1 != job.Generation || current.Revision != job.SourceRevision {
			return errWorker
		}
		if req.Action == buildArtifact {
			var live bool
			if job.State != "building" || job.LeaseID == nil || *job.LeaseID != req.Lease || conn.QueryRowContext(ctx, `SELECT lease_until>clock_timestamp() FROM db_index_jobs WHERE id=$1 AND state='building' AND lease_id=$2`, job.ID, req.Lease).Scan(&live) != nil || !live {
				return errWorker
			}
		} else if !slices.Contains([]string{"building", "prepared", "recovery_required", "queued"}, job.State) {
			return errWorker
		}
	}
	physical, err := indexengine.Compile(&def, generation, "public")
	if err != nil || len(names) != len(physical) || int64(req.Ordinal) >= int64(len(names)) {
		return errWorker
	}
	item := physical[req.Ordinal]
	if names[req.Ordinal] != item.Name {
		return errWorker
	}
	if req.Action == buildArtifact {
		return w.ddl(ctx, conn, item.SQL)
	}
	return w.drop(ctx, conn, item.Name)
}

// Never return a connection that could carry a role, lock or altered timeout
// to the pool, including on cancellation or an ambiguous network response.
func discardWorkerSession(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}

func (w IndexWorker) drop(ctx context.Context, conn *sql.Conn, name string) error {
	stmt, err := boundDropStatement(ctx, conn, "public", name)
	if err != nil {
		return err
	}
	return w.ddl(ctx, conn, stmt)
}

// Concurrent index creation cannot run in a transaction. Enter the NOLOGIN
// table-owner role for one compiler-produced statement only. Never elevate the
// API or the worker's validation and catalog queries.
func (w IndexWorker) ddl(ctx context.Context, conn *sql.Conn, stmt string) (result error) {
	if _, err := conn.ExecContext(ctx, "SET ROLE "+indexengine.QuoteIdentifier(w.OwnerRole)); err != nil {
		return errWorker
	}
	defer func() {
		reset, cancel := context.WithTimeout(context.Background(), indexCleanupTimeout)
		defer cancel()
		if _, err := conn.ExecContext(reset, "RESET ROLE"); err != nil {
			discardWorkerSession(conn)
			result = errWorker
		}
	}()
	_, result = conn.ExecContext(ctx, stmt)
	return result
}
