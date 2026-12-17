package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

type indexDeclaration struct {
	CollectionID       string             `json:"collection_id"`
	Name               string             `json:"name"`
	IndexType          model.IndexType    `json:"index_type"`
	Fields             []model.IndexField `json:"fields"`
	ExpireAfterSeconds *int64             `json:"expire_after_seconds,omitempty"`
	TTL                *IndexTTLSpec      `json:"ttl,omitempty"`
}

// Catalog verification is read in the same snapshot transaction. Internal SQL
// names never enter exported configuration or diagnostics.
func indexCatalogReadyTx(ctx context.Context, tx *sql.Tx, index *model.Index) (bool, error) {
	if len(index.PhysicalNames) == 0 {
		return false, nil
	}
	for _, name := range index.PhysicalNames {
		var valid bool
		e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_index pi JOIN pg_class pc ON pc.oid=pi.indexrelid JOIN pg_namespace ns ON ns.oid=pc.relnamespace WHERE ns.nspname=current_schema() AND pc.relname=$1 AND pi.indisvalid AND pi.indisready)`, name).Scan(&valid)
		if e != nil {
			return false, e
		}
		if !valid {
			return false, nil
		}
	}
	return true, nil
}
func (a *Adapter) exportIndexes(ctx context.Context, tx *sql.Tx, p uuid.UUID, collectionIDs map[string]string) ([]json.RawMessage, []any, error) {
	desired := []json.RawMessage{}
	observed := []any{}
	rows, e := tx.QueryContext(ctx, "SELECT id FROM db_indexes WHERE project_id=$1 ORDER BY collection,name,id", p)
	if e != nil {
		return nil, nil, e
	}
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return nil, nil, e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, nil, e
	}
	for _, id := range ids {
		idx, e := repository.ReadManagedIndexTx(ctx, tx, p, id)
		if e != nil {
			return nil, nil, e
		}
		catalog, e := indexCatalogReadyTx(ctx, tx, idx)
		if e != nil {
			return nil, nil, e
		}
		ref := collectionIDs[idx.Collection]
		if ref == "" {
			ref = "ref:" + idx.Collection
		}
		var ttl *IndexTTLSpec
		if idx.TTL != nil {
			ttl = &IndexTTLSpec{State: idx.TTL.State, GraceSeconds: idx.TTL.GraceSeconds, CatchUpThrough: idx.TTL.CatchUpThrough}
		}
		spec := indexDeclaration{ref, idx.Name, idx.IndexType, idx.Fields, idx.ExpireAfterSeconds, ttl}
		observed = append(observed, map[string]any{"id": id, "definition": spec, "revision": strconv.FormatInt(idx.Revision, 10), "state": idx.State, "status": idx.Status, "implementation_state": idx.ImplementationState, "generation": strconv.Itoa(idx.Generation), "physical_verified": idx.PhysicalVerified, "physical_catalog_verified": catalog, "constraint_enforced": idx.ConstraintEnforced})
		// Pull must never silently promote a legacy dashboard definition into a real
		// constraint, nor recreate cancelled/deleted/pending resources on apply.
		if idx.ImplementationState != "managed" || idx.State != "ready" {
			continue
		}
		raw, e := json.Marshal(spec)
		if e != nil {
			return nil, nil, e
		}
		desired = append(desired, raw)
	}
	return desired, observed, nil
}

func (a *Adapter) planDeclaredIndexes(ctx context.Context, tx *sql.Tx, p uuid.UUID, declarations []json.RawMessage, collectionDependencies map[string]string) ([]management.Command, error) {
	commands := []management.Command{}
	seen := map[string]bool{}
	if len(declarations) > 0 && a.Indexes == nil {
		return nil, problem(422, "CAPABILITY_UNSUPPORTED")
	}
	for _, raw := range declarations {
		var declaration indexDeclaration
		if e := decode(raw, &declaration); e != nil {
			return nil, e
		}
		collection := declaration.CollectionID
		if strings.HasPrefix(collection, "ref:") {
			if e := tx.QueryRowContext(ctx, "SELECT id::text FROM db_collections WHERE project_id=$1 AND path=$2 AND is_deleted=FALSE AND managed_tombstone=FALSE", p, strings.TrimPrefix(collection, "ref:")).Scan(&collection); e != nil {
				return nil, mapped(e)
			}
		}
		id, e := uuid.Parse(collection)
		if e != nil {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		requestedTTL := declaration.TTL
		definitionTTL := requestedTTL
		if declaration.IndexType == model.IndexTypeTTL {
			grace := int64(86400)
			if requestedTTL != nil {
				grace = requestedTTL.GraceSeconds
			}
			definitionTTL = &IndexTTLSpec{State: "paused", GraceSeconds: grace}
		}
		spec := IndexSpec{CollectionID: id, Name: declaration.Name, IndexType: declaration.IndexType, Fields: declaration.Fields, ExpireAfterSeconds: declaration.ExpireAfterSeconds, TTL: definitionTTL}
		normalizedRaw, e := json.Marshal(spec)
		if e != nil {
			return nil, e
		}
		wanted, normalized, e := a.Indexes.normalize(ctx, tx, p, normalizedRaw)
		if e != nil {
			return nil, e
		}
		if requestedTTL == nil && wanted.IndexType == model.IndexTypeTTL {
			requestedTTL = normalized.TTL
		}
		key := wanted.Collection + "\x00" + wanted.Name
		if seen[key] {
			return nil, problem(422, "INDEX_COMMAND_CONFLICT")
		}
		seen[key] = true
		rows, e := tx.QueryContext(ctx, "SELECT id FROM db_indexes WHERE project_id=$1 AND collection=$2 AND name=$3 AND state<>'deleted' ORDER BY id", p, wanted.Collection, wanted.Name)
		if e != nil {
			return nil, e
		}
		matches := []uuid.UUID{}
		for rows.Next() {
			var v uuid.UUID
			if e = rows.Scan(&v); e != nil {
				rows.Close()
				return nil, e
			}
			matches = append(matches, v)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
		if len(matches) > 1 {
			return nil, problem(409, "AMBIGUOUS_INDEX_DEFINITION")
		}
		if len(matches) == 0 {
			if requestedTTL != nil && (requestedTTL.State != "paused" || requestedTTL.CatchUpThrough != nil) {
				return nil, problem(422, "TTL_REQUIRES_SEPARATE_AUTHORIZED_ACTIVATION")
			}
			raw, e = json.Marshal(normalized)
			if e != nil {
				return nil, e
			}
			command := management.Command{ID: "index-create-" + id.String() + "-" + wanted.Name, Method: "POST", Route: "/database/indexes", Spec: raw}
			if dep := collectionDependencies[wanted.Collection]; dep != "" {
				command.Dependencies = []string{dep}
			}
			commands = append(commands, command)
			continue
		}
		current, e := repository.ReadManagedIndexTx(ctx, tx, p, matches[0])
		if e != nil {
			return nil, e
		}
		desiredHash, e := indexengine.Fingerprint(wanted)
		if e != nil {
			return nil, indexError(e)
		}
		currentHash, e := indexengine.Fingerprint(current)
		if e != nil {
			return nil, indexError(e)
		}
		if desiredHash != currentHash {
			return nil, problem(409, "INDEX_DEFINITION_CONFLICT")
		}
		catalog, e := indexCatalogReadyTx(ctx, tx, current)
		if e != nil {
			return nil, e
		}
		ttlChanged := false
		if requestedTTL != nil {
			if requestedTTL.State != "paused" && requestedTTL.State != "active" || requestedTTL.GraceSeconds < 86400 || requestedTTL.State == "paused" && requestedTTL.CatchUpThrough != nil {
				return nil, problem(422, "INDEX_VALUE_INVALID")
			}
			var existing *IndexTTLSpec
			if current.TTL != nil {
				existing = &IndexTTLSpec{State: current.TTL.State, GraceSeconds: current.TTL.GraceSeconds, CatchUpThrough: current.TTL.CatchUpThrough}
			}
			ttlChanged = !sameJSON(existing, requestedTTL)
		}
		ready := current.ImplementationState == "managed" && current.State == "ready" && current.PhysicalVerified && catalog
		if !ready {
			if ttlChanged {
				return nil, problem(422, "INDEX_REBUILD_BEFORE_TTL_UPDATE")
			}
			raw, _ = json.Marshal(map[string]string{"expected_generation": strconv.Itoa(current.Generation)})
			commands = append(commands, management.Command{ID: "index-rebuild-" + current.ID.String(), Method: "POST", Route: "/database/indexes/" + current.ID.String() + "/rebuild", ExpectedRevision: strconv.FormatInt(current.Revision, 10), Spec: raw})
			continue
		}
		if ttlChanged {
			raw, _ = json.Marshal(requestedTTL)
			commands = append(commands, management.Command{ID: "index-ttl-" + current.ID.String(), Method: "PATCH", Route: "/database/indexes/" + current.ID.String() + "/ttl", ExpectedRevision: strconv.FormatInt(current.Revision, 10), Spec: raw})
		}
	}
	return commands, nil
}

func (a *PreparedCoreAdapter) Snapshot(ctx context.Context, tx *sql.Tx, p uuid.UUID) (json.RawMessage, map[string]any, error) {
	raw, capabilities, e := a.Adapter.Snapshot(ctx, tx, p)
	if e != nil {
		return nil, nil, e
	}
	capabilities["physical_indexes"] = true
	if config, ok := capabilities["declarative_configuration"].(map[string]any); ok {
		config["indexes"] = true
	}
	return raw, capabilities, nil
}
