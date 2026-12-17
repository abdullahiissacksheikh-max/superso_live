package managementcore

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/repository"
)

// PreparedCoreAdapter bridges durable coordinator phases to authoritative Core
// services. It does not own leases, approval checks, snapshots or phase commits.
// The coordinator must fence and commit Stage before invoking Prepare, and must
// not publish success before Retire and Finalize have completed.
type PreparedCoreAdapter struct{ *Adapter }

var _ management.PreparedAdapter = (*PreparedCoreAdapter)(nil)

func NewPreparedAdapter(core *Adapter) (*PreparedCoreAdapter, error) {
	if core == nil || core.Indexes == nil || core.Collections == nil {
		return nil, errors.New("managed Core dependencies required")
	}
	return &PreparedCoreAdapter{core}, nil
}
func (a *PreparedCoreAdapter) RequiresPreparation(commands []management.Command) bool {
	for _, c := range commands {
		if isIndexCommand(c) {
			return true
		}
	}
	return false
}

// Reject a dependency graph that native preparation cannot safely execute:
// restoration stays tombstoned until activation, while physical staging/builds
// deliberately guard the persisted collection. Use a separately approved
// deny-live restore, then a fresh index plan; never relax the runtime guard.
func (a *PreparedCoreAdapter) restoreIndexDependencies(ctx context.Context, tx *sql.Tx, p uuid.UUID, commands []management.Command) error {
	restored := []string{}
	created := map[uuid.UUID]string{}
	for _, c := range commands {
		if c.Method == "POST" && c.Route == "/database/collections" {
			var spec collectionSpec
			if e := decode(c.Spec, &spec); e != nil {
				return e
			}
			created[repository.ManagedCollectionID(p, spec.Path)] = spec.Path
		}
		parts := strings.Split(strings.Trim(c.Route, "/"), "/")
		if c.Method != "POST" || len(parts) != 4 || parts[0] != "database" || parts[1] != "collections" || parts[3] != "restore" {
			continue
		}
		id, e := uuid.Parse(parts[2])
		if e != nil {
			return problem(400, "VALIDATION_FAILED")
		}
		var path string
		if e = tx.QueryRowContext(ctx, `SELECT path FROM db_collections WHERE project_id=$1 AND id=$2`, p, id).Scan(&path); e != nil {
			return mapped(e)
		}
		restored = append(restored, path)
	}
	if len(restored) == 0 {
		return nil
	}
	for _, c := range commands {
		if !isIndexCommand(c) {
			continue
		}
		var path string
		if c.Method == "POST" && c.Route == "/database/indexes" {
			var spec IndexSpec
			if e := decode(c.Spec, &spec); e != nil {
				return e
			}
			e := tx.QueryRowContext(ctx, `SELECT path FROM db_collections WHERE project_id=$1 AND id=$2`, p, spec.CollectionID).Scan(&path)
			if errors.Is(e, sql.ErrNoRows) {
				var ok bool
				path, ok = created[spec.CollectionID]
				if !ok {
					return mapped(e)
				}
			} else if e != nil {
				return mapped(e)
			}
		} else {
			parts := strings.Split(strings.Trim(c.Route, "/"), "/")
			if len(parts) < 3 {
				return problem(400, "VALIDATION_FAILED")
			}
			id, e := uuid.Parse(parts[2])
			if e != nil {
				return problem(400, "VALIDATION_FAILED")
			}
			if e = tx.QueryRowContext(ctx, `SELECT collection FROM db_indexes WHERE project_id=$1 AND id=$2`, p, id).Scan(&path); e != nil {
				return mapped(e)
			}
		}
		for _, ancestor := range restored {
			if path == ancestor || strings.HasPrefix(path, ancestor+"/") {
				return problem(422, "COLLECTION_RESTORE_REQUIRES_SEPARATE_PLAN")
			}
		}
	}
	return nil
}

// plannedCollections validates actual collection provisioning under a savepoint,
// then removes every simulated metadata/rule/history/fence effect. The enclosing
// graph lock remains held until the durable staging transaction ends.
func (a *PreparedCoreAdapter) plannedCollections(ctx context.Context, tx *sql.Tx, p uuid.UUID, commands []management.Command) (out map[uuid.UUID]string, err error) {
	out = map[uuid.UUID]string{}
	if err = repository.LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "SAVEPOINT management_prepared_collections"); err != nil {
		return nil, err
	}
	defer func() {
		if _, e := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT management_prepared_collections"); e != nil {
			err = e
		}
		if _, e := tx.ExecContext(ctx, "RELEASE SAVEPOINT management_prepared_collections"); e != nil {
			err = e
		}
	}()
	for _, c := range commands {
		if c.Method != "POST" || c.Route != "/database/collections" {
			continue
		}
		var spec collectionSpec
		if err = decode(c.Spec, &spec); err != nil {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		var step management.Step
		step, err = a.Adapter.Apply(ctx, tx, p, c)
		if err != nil {
			return nil, err
		}
		id := repository.ManagedCollectionID(p, spec.Path)
		if step.ResourceID != id.String() {
			return nil, problem(409, "VERSION_CONFLICT")
		}
		out[id] = spec.Path
	}
	return out, nil
}
func (a *PreparedCoreAdapter) Stage(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command) ([]management.Step, error) {
	if err := checkPreparedCommands(ctx, p, commands); err != nil {
		return nil, err
	}
	planned, err := a.plannedCollections(ctx, tx, p, commands)
	if err != nil {
		return nil, err
	}
	return a.Indexes.stageTx(ctx, tx, p, op, commands, false, planned)
}
func (a *PreparedCoreAdapter) Prepare(ctx context.Context, p, op uuid.UUID) error {
	return a.Indexes.Prepare(ctx, p, op)
}
func (a *PreparedCoreAdapter) Retire(ctx context.Context, p, op uuid.UUID) error {
	return a.Indexes.Retire(ctx, p, op)
}
func (a *PreparedCoreAdapter) Abort(ctx context.Context, p, op uuid.UUID) error {
	return a.Indexes.Abort(ctx, p, op)
}

func checkPreparedCommands(ctx context.Context, p uuid.UUID, commands []management.Command) error {
	actor, ok := management.ActorFromContext(ctx)
	if !ok || actor.ProjectID != p || actor.ActorID == uuid.Nil || !actor.Has("configuration.apply") {
		return problem(403, "MANAGEMENT_FORBIDDEN")
	}
	seen := map[string]bool{}
	for _, c := range commands {
		if c.ID == "" || seen[c.ID] {
			return problem(400, "VALIDATION_FAILED")
		}
		seen[c.ID] = true
		for _, scope := range c.RequiredScopes {
			if !actor.Has(scope) {
				return problem(403, "MANAGEMENT_FORBIDDEN")
			}
		}
	}
	return nil
}

// All metadata commands execute exactly once in approved order. Index activation
// is batched by the authoritative service, after collection metadata exists, in
// the same transaction. Results preserve approved command order.
func (a *PreparedCoreAdapter) Activate(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command, staged []management.Step) ([]management.Step, error) {
	if err := checkPreparedCommands(ctx, p, commands); err != nil {
		return nil, err
	}
	byID := map[string]management.Step{}
	for _, c := range commands {
		if isIndexCommand(c) {
			continue
		}
		step, err := a.Adapter.Apply(ctx, tx, p, c)
		if err != nil {
			return nil, err
		}
		step.ID = c.ID
		step.State = "activated"
		byID[c.ID] = step
	}
	steps, err := a.Indexes.ActivateTx(ctx, tx, p, op, commands, staged)
	if err != nil {
		return nil, err
	}
	for _, step := range steps {
		byID[step.ID] = step
	}
	out := make([]management.Step, 0, len(commands))
	for _, c := range commands {
		step, ok := byID[c.ID]
		if !ok {
			return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		out = append(out, step)
	}
	return out, nil
}

// Retiring a deleted index advances its revision again. Refresh results only
// after durable retirement; snapshot/revision creation remains coordinator-owned.
func (a *PreparedCoreAdapter) Finalize(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command, steps []management.Step) ([]management.Step, error) {
	if err := checkPreparedCommands(ctx, p, commands); err != nil {
		return nil, err
	}
	jobs, err := repository.IndexJobsTx(ctx, tx, p, op)
	if err != nil {
		return nil, err
	}
	for _, job := range jobs {
		if job.State != "completed" {
			return nil, problem(409, "INDEX_RECOVERY_REQUIRED")
		}
	}
	byID := map[string]management.Step{}
	for _, step := range steps {
		if _, exists := byID[step.ID]; exists {
			return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		byID[step.ID] = step
	}
	if len(steps) != len(commands) {
		return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
	}
	// Reuse authoritative durable job/definition binding before reading final
	// revisions; do not accept an unrelated resource merely because it is ready.
	bound := make([]management.Step, 0, len(commands))
	for _, c := range commands {
		if !isIndexCommand(c) {
			continue
		}
		step, ok := byID[c.ID]
		if !ok {
			return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		step.State = "staged"
		if c.Route != "/database/indexes" {
			parts := strings.Split(strings.Trim(c.Route, "/"), "/")
			if len(parts) < 3 || parts[2] != step.ResourceID {
				return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
			}
		}
		if c.Method == "PATCH" {
			step.Revision = c.ExpectedRevision
		} else {
			found := false
			for _, job := range jobs {
				if job.IndexID.String() == step.ResourceID {
					step.Revision = strconv.FormatInt(job.SourceRevision, 10)
					found = true
					break
				}
			}
			if !found {
				return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
			}
		}
		bound = append(bound, step)
	}
	if err = a.Indexes.validateActivationBindings(ctx, tx, p, op, commands, bound); err != nil {
		return nil, err
	}
	out := make([]management.Step, 0, len(commands))
	for _, c := range commands {
		step, ok := byID[c.ID]
		if !ok || step.State != "activated" {
			return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		if isIndexCommand(c) {
			id, e := uuid.Parse(step.ResourceID)
			if e != nil {
				return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
			}
			idx, e := repository.ReadManagedIndexTx(ctx, tx, p, id)
			if e != nil {
				return nil, indexError(e)
			}
			if c.Method == "DELETE" {
				if idx.State != "deleted" {
					return nil, problem(409, "INDEX_RECOVERY_REQUIRED")
				}
			} else if idx.State != "ready" || !idx.PhysicalVerified {
				return nil, problem(409, "INDEX_RECOVERY_REQUIRED")
			}
			step.Revision = strconv.FormatInt(idx.Revision, 10)
		}
		out = append(out, step)
	}
	return out, nil
}

// Validate preserves Core's metadata impact calculation, then previews indexes
// against a rolled-back authoritative simulation of the same metadata commands.
// Preview permission is never converted into configuration.apply authority.
func (a *PreparedCoreAdapter) Validate(ctx context.Context, tx *sql.Tx, p uuid.UUID, commands []management.Command) (impact map[string]any, err error) {
	if !a.RequiresPreparation(commands) {
		return a.Adapter.Validate(ctx, tx, p, commands)
	}
	if err = a.restoreIndexDependencies(ctx, tx, p, commands); err != nil {
		return nil, err
	}
	metadata := []management.Command{}
	for _, c := range commands {
		if !isIndexCommand(c) {
			metadata = append(metadata, c)
		}
	}
	impact, err = a.Adapter.Validate(ctx, tx, p, metadata)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "SAVEPOINT management_prepared_preview"); err != nil {
		return nil, err
	}
	defer func() {
		if _, e := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT management_prepared_preview"); e != nil {
			err = e
		}
		if _, e := tx.ExecContext(ctx, "RELEASE SAVEPOINT management_prepared_preview"); e != nil {
			err = e
		}
	}()
	for _, c := range metadata {
		if _, err = a.Adapter.Apply(ctx, tx, p, c); err != nil {
			return nil, err
		}
	}
	var indexImpact map[string]any
	indexImpact, err = a.Indexes.PreviewTx(ctx, tx, p, uuid.New(), commands)
	if err != nil {
		return nil, err
	}
	impact["index_changes"] = indexImpact
	if indexImpact["destructive"] == true {
		impact["destructive"] = true
	}
	names, _ := impact["confirmation_names"].([]string)
	if before, ok := indexImpact["resources_before"].([]IndexView); ok {
		for _, c := range commands {
			if isIndexCommand(c) && c.Method == "DELETE" {
				for _, v := range before {
					if c.Route == "/database/indexes/"+v.ID.String() {
						names = append(names, v.Name)
					}
				}
			}
		}
	}
	impact["confirmation_names"] = names
	impact["counts"] = map[string]int{"commands": len(commands)}
	return impact, nil
}
