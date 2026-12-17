package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
)

// IndexMaintenanceAudit is an injected append-only, same-Tx audit boundary.
// Arguments are project, authenticated owner, durable receipt, fixed event.
// It must not invoke an external-mutation snapshot around physical cleanup.
type IndexMaintenanceAudit func(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, uuid.UUID, string) error

type ProjectIndexMaintenanceRepository interface {
	SetProjectMaintenanceAudit(IndexMaintenanceAudit)
	CleanupProjectIndexes(context.Context, uuid.UUID) error
}

func (r *indexRepository) SetProjectMaintenanceAudit(a IndexMaintenanceAudit) {
	r.hooksMu.Lock()
	defer r.hooksMu.Unlock()
	r.maintenanceAudit = a
}
func maintenanceConflict() error {
	return &dbErrors.DatabaseError{Code: "PROJECT_INDEX_MAINTENANCE", Message: "project index cleanup requires a safe retry", StatusCode: 409}
}

type maintenanceIndex struct {
	ID                                   uuid.UUID
	Revision                             int64
	Generation                           int
	Names                                []string
	LegacyName                           *string
	State                                string
	Implementation                       string
	PhysicalVerified, ConstraintEnforced bool
}
type maintenanceJob struct {
	ID, IndexID     uuid.UUID
	Generation      int
	SourceRevision  int64
	Definition      json.RawMessage
	Names, Previous []string
}
type maintenanceManifest struct {
	ProjectID uuid.UUID          `json:"project_id"`
	Indexes   []maintenanceIndex `json:"indexes"`
	Jobs      []maintenanceJob   `json:"jobs"`
	Artifacts []string           `json:"artifacts"`
}

func (r *indexRepository) maintenanceManifest(ctx context.Context, tx *sql.Tx, p uuid.UUID) (maintenanceManifest, error) {
	m := maintenanceManifest{ProjectID: p, Indexes: []maintenanceIndex{}, Jobs: []maintenanceJob{}, Artifacts: []string{}}
	rows, e := tx.QueryContext(ctx, `SELECT `+indexLifecycleColumns+` FROM db_indexes WHERE project_id=$1 ORDER BY id`, p)
	if e != nil {
		return m, e
	}
	indexes := []*model.Index{}
	for rows.Next() {
		i, e := scanIndex(rows)
		if e != nil {
			rows.Close()
			return m, e
		}
		indexes = append(indexes, i)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return m, e
	}
	names := map[string]bool{}
	for _, i := range indexes {
		m.Indexes = append(m.Indexes, maintenanceIndex{i.ID, i.Revision, i.Generation, i.PhysicalNames, i.PgIndexName, i.State, i.ImplementationState, i.PhysicalVerified, i.ConstraintEnforced})
		for _, n := range i.PhysicalNames {
			names[n] = true
		}
	}
	rows, e = tx.QueryContext(ctx, `SELECT `+indexJobColumns+` FROM db_index_jobs WHERE project_id=$1 ORDER BY id`, p)
	if e != nil {
		return m, e
	}
	for rows.Next() {
		j, e := scanIndexJob(rows)
		if e != nil {
			rows.Close()
			return m, e
		}
		m.Jobs = append(m.Jobs, maintenanceJob{j.ID, j.IndexID, j.Generation, j.SourceRevision, j.Definition, j.PhysicalNames, j.PreviousNames})
		for _, n := range append(append([]string{}, j.PhysicalNames...), j.PreviousNames...) {
			names[n] = true
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return m, e
	}
	for n := range names {
		m.Artifacts = append(m.Artifacts, n)
	}
	sort.Strings(m.Artifacts)
	return m, nil
}
func maintenanceJSON(m maintenanceManifest) ([]byte, error) { return json.Marshal(m) }
func maintenanceOwner(ctx context.Context, tx *sql.Tx, p, actor uuid.UUID) error {
	var owner uuid.UUID
	var status string
	var archived bool
	e := tx.QueryRowContext(ctx, `SELECT developer_id,status,COALESCE((to_jsonb(projects)->>'is_archived')::boolean,FALSE) FROM projects WHERE id=$1 FOR UPDATE`, p).Scan(&owner, &status, &archived)
	if e != nil {
		return e
	}
	if owner != actor || status != "archived" || !archived {
		return dbErrors.ErrAccessDenied
	}
	return nil
}

// CleanupProjectIndexes runs only after the project service has authoritatively
// archived an owned project and supplied that owner as mutation context.
func (r *indexRepository) CleanupProjectIndexes(ctx context.Context, p uuid.UUID) error {
	details, ok := authz.MutationDetails(ctx)
	actor, e := uuid.Parse(details.Actor)
	if !ok || details.Action != "projects.delete" || e != nil || actor == uuid.Nil || p == uuid.Nil {
		return dbErrors.ErrAccessDenied
	}
	r.hooksMu.RLock()
	audit := r.maintenanceAudit
	r.hooksMu.RUnlock()
	tx, e := r.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = maintenanceOwner(ctx, tx, p, actor); e != nil {
		return e
	}
	if e = LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	manifest, e := r.maintenanceManifest(ctx, tx, p)
	if e != nil {
		return e
	}
	raw, e := maintenanceJSON(manifest)
	if e != nil {
		return e
	}
	var receipt, storedActor uuid.UUID
	var state string
	var stored []byte
	e = tx.QueryRowContext(ctx, `SELECT receipt_id,actor_id,state,manifest FROM db_project_index_maintenance WHERE project_id=$1 FOR UPDATE`, p).Scan(&receipt, &storedActor, &state, &stored)
	if errors.Is(e, sql.ErrNoRows) {
		// No physical effect has begun: reject unsupported bindings before
		// installing an irreversible deletion hold. Ordinary legacy metadata
		// and empty projects retain their archive/restore semantics.
		if e = validateMaintenanceArtifacts(manifest); e != nil {
			return e
		}
		if !hasProjectPhysicalDependency(manifest) {
			return nil
		}
		if audit == nil {
			return maintenanceConflict()
		}
		// Bump parent and resource tuple versions only for durable destructive
		// intent, so stale writers serialize with this receipt's commit.
		if _, e = tx.ExecContext(ctx, `UPDATE projects SET status=status WHERE id=$1`, p); e != nil {
			return e
		}
		receipt = uuid.New()
		state = "cleaning"
		if e = bumpCollectionFenceTx(ctx, tx, p); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO db_project_index_maintenance(project_id,receipt_id,actor_id,state,manifest)VALUES($1,$2,$3,'cleaning',$4)`, p, receipt, actor, raw); e != nil {
			return e
		}
		if e = audit(ctx, tx, p, actor, receipt, "project.index_cleanup_started"); e != nil {
			return e
		}
	} else if e != nil {
		return e
	} else {
		if storedActor != actor {
			return dbErrors.ErrAccessDenied
		}
		if state == "ready" {
			var previous maintenanceManifest
			if e = json.Unmarshal(stored, &previous); e != nil {
				return e
			}
			if e = tx.Commit(); e != nil {
				return e
			}
			return r.verifyMaintenanceAbsent(ctx, previous.Artifacts)
		}
		var previous maintenanceManifest
		if e = json.Unmarshal(stored, &previous); e != nil {
			return e
		}
		before, _ := maintenanceJSON(previous)
		if string(before) != string(raw) {
			return maintenanceConflict()
		}
		if audit == nil {
			return maintenanceConflict()
		}
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	// A second process may retry, but only one owns the cleanup session. Durable
	// receipt guards remain effective after session loss or process interruption.
	conn, e := r.db.Conn(ctx)
	if e != nil {
		return e
	}
	defer conn.Close()
	key := "superso:index-project-maintenance:" + p.String()
	var locked bool
	if e = conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&locked); e != nil {
		return e
	}
	if !locked {
		return maintenanceConflict()
	}
	defer unlockIndexSession(conn, key)
	for _, j := range manifest.Jobs {
		jobKey := "superso:index-job:" + j.ID.String()
		if e = conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, jobKey).Scan(&locked); e != nil {
			return e
		}
		if !locked {
			return maintenanceConflict()
		}
		defer unlockIndexSession(conn, jobKey)
	}
	if e = validateMaintenanceArtifacts(manifest); e != nil {
		return e
	}
	var schema string
	if e = conn.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); e != nil {
		return e
	}
	if _, e = conn.ExecContext(ctx, `SET lock_timeout='2s';SET statement_timeout='60s'`); e != nil {
		return e
	}
	defer resetIndexSession(conn)
	for ordinal, name := range manifest.Artifacts {
		if e = r.artifact(ctx, conn, schema, indexRequest{Action: maintenanceArtifact, Project: p, Record: receipt, Ordinal: uint32(ordinal)}, indexengine.Physical{Name: name}); e != nil {
			return maintenanceConflict()
		}
	}
	tx, e = r.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = maintenanceOwner(ctx, tx, p, actor); e != nil {
		return e
	}
	if e = LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	var currentReceipt uuid.UUID
	var currentState string
	if e = tx.QueryRowContext(ctx, `SELECT receipt_id,state FROM db_project_index_maintenance WHERE project_id=$1 FOR UPDATE`, p).Scan(&currentReceipt, &currentState); e != nil {
		return e
	}
	if currentReceipt != receipt || currentState != "cleaning" {
		return maintenanceConflict()
	}
	current, e := r.maintenanceManifest(ctx, tx, p)
	if e != nil {
		return e
	}
	check, _ := maintenanceJSON(current)
	if string(check) != string(raw) {
		return maintenanceConflict()
	}
	for _, name := range manifest.Artifacts {
		var exists bool
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1)`, name).Scan(&exists); e != nil {
			return e
		}
		if exists {
			return maintenanceConflict()
		}
	}
	if _, e = tx.ExecContext(ctx, `SELECT set_config('superso.project_index_maintenance',$1,TRUE)`, receipt.String()); e != nil {
		return e
	}
	if e = bumpCollectionFenceTx(ctx, tx, p); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE db_indexes SET state='deleted',status='disabled',physical_verified=FALSE,constraint_enforced=FALSE,physical_names='[]',supported_query_signatures='[]',revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND implementation_state<>'legacy_definition' AND (state<>'deleted' OR physical_verified OR constraint_enforced OR jsonb_array_length(physical_names)>0)`, p); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE db_index_jobs SET state='cancelled',lease_id=NULL,lease_until=NULL,updated_at=NOW() WHERE project_id=$1 AND state NOT IN ('completed','cancelled')`, p); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE db_project_index_maintenance SET state='ready',updated_at=NOW() WHERE project_id=$1 AND receipt_id=$2 AND state='cleaning'`, p, receipt); e != nil {
		return e
	}
	if e = audit(ctx, tx, p, actor, receipt, "project.index_cleanup_completed"); e != nil {
		return e
	}
	return tx.Commit()
}
func validateMaintenanceArtifacts(m maintenanceManifest) error {
	allowed := map[string]bool{}
	for _, i := range m.Indexes {
		if i.LegacyName != nil {
			return maintenanceConflict()
		}
		if i.Implementation == "legacy_definition" && (len(i.Names) > 0 || i.PhysicalVerified || i.ConstraintEnforced) {
			return maintenanceConflict()
		}
		// Native compiler emits one or two artifacts. Enumerate only the
		// canonical names for this recorded resource/generation.
		if i.Generation > 0 {
			for _, n := range indexengine.PhysicalNames(i.ID, i.Generation, 2) {
				allowed[n] = true
			}
		}
	}
	for _, j := range m.Jobs {
		var definition model.Index
		if json.Unmarshal(j.Definition, &definition) != nil || definition.ID != j.IndexID || definition.ProjectID != m.ProjectID {
			return maintenanceConflict()
		}
		physical, e := indexengine.Compile(&definition, j.Generation, "public")
		if e != nil {
			return maintenanceConflict()
		}
		for _, v := range physical {
			allowed[v.Name] = true
		}
		if j.Generation > 1 {
			previous, e := indexengine.Compile(&definition, j.Generation-1, "public")
			if e != nil {
				return maintenanceConflict()
			}
			for _, v := range previous {
				allowed[v.Name] = true
			}
		}
	}
	for _, name := range m.Artifacts {
		if !allowed[name] {
			return maintenanceConflict()
		}
	}
	return nil
}
func (r *indexRepository) verifyMaintenanceAbsent(ctx context.Context, names []string) error {
	for _, name := range names {
		var exists bool
		if e := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1)`, name).Scan(&exists); e != nil {
			return e
		}
		if exists {
			return maintenanceConflict()
		}
	}
	return nil
}

// GuardProjectIndexMaintenanceTx is the shared ordinary mutation boundary.
// A receipt remains active in both cleaning and ready until its parent DELETE.
// The row-version fence serializes stale snapshot writers with initial receipt
// creation. Callers keep this transaction for the resource mutation they guard.
func GuardProjectIndexMaintenanceTx(ctx context.Context, tx *sql.Tx, p uuid.UUID) error {
	if _, e := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended($1,0))`, "superso:project-graph:"+p.String()); e != nil {
		return e
	}
	var version int64
	if e := tx.QueryRowContext(ctx, `SELECT version FROM db_collection_project_fences WHERE project_id=$1 FOR SHARE`, p).Scan(&version); e != nil {
		return e
	}
	var held bool
	if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM db_project_index_maintenance WHERE project_id=$1)`, p).Scan(&held); e != nil {
		return e
	}
	if held {
		return maintenanceConflict()
	}
	return nil
}

func hasProjectPhysicalDependency(m maintenanceManifest) bool {
	if len(m.Jobs) > 0 || len(m.Artifacts) > 0 {
		return true
	}
	for _, i := range m.Indexes {
		if i.LegacyName != nil || i.PhysicalVerified || i.ConstraintEnforced || len(i.Names) > 0 || (i.Implementation != "legacy_definition" && i.State != "deleted") {
			return true
		}
	}
	return false
}
