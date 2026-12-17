package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	dberrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/repository"
)

// Preview collection metadata through the same Core service so local references
// resolve to the exact IDs/rule heads that apply will create. Caller owns a
// savepoint and rolls all preview effects back before returning the frozen plan.
func (a *Adapter) previewDeclaredCollections(ctx context.Context, tx *sql.Tx, p uuid.UUID, declarations []json.RawMessage) ([]management.Command, map[string]string, error) {
	commands := []management.Command{}
	dependencies := map[string]string{}
	if len(declarations) == 0 {
		return commands, dependencies, nil
	}
	if err := a.collectionDependency(); err != nil {
		return nil, nil, err
	}
	specs := []collectionSpec{}
	seen := map[string]bool{}
	for _, raw := range declarations {
		var spec collectionSpec
		if err := decode(raw, &spec); err != nil {
			return nil, nil, err
		}
		if seen[spec.Path] {
			return nil, nil, problem(400, "VALIDATION_FAILED")
		}
		seen[spec.Path] = true
		specs = append(specs, spec)
	}
	sort.Slice(specs, func(i, j int) bool {
		depthI, depthJ := strings.Count(specs[i].Path, "/"), strings.Count(specs[j].Path, "/")
		if depthI != depthJ {
			return depthI < depthJ
		}
		return specs[i].Path < specs[j].Path
	})
	for _, spec := range specs {
		raw, _ := json.Marshal(spec)
		normalized, parent, err := a.normalizeCollection(ctx, tx, p, raw)
		if err != nil {
			return nil, nil, err
		}
		current, err := a.Collections.Repository.GetManagedTx(ctx, tx, p, spec.Path)
		if err == nil {
			if current.IsDeleted || current.ManagedTombstone {
				return nil, nil, problem(409, "COLLECTION_TOMBSTONED")
			}
			if spec.Name != "" && current.Name != spec.Name {
				return nil, nil, problem(409, "COLLECTION_NAME_CONFLICT")
			}
			if (parent == nil) != (current.ParentPath == nil) || (parent != nil && *parent != *current.ParentPath) {
				return nil, nil, problem(422, "COLLECTION_DEPENDENCY")
			}
			continue
		}
		if !errors.Is(err, dberrors.ErrCollectionNotFound) {
			return nil, nil, collectionError(err)
		}
		raw, _ = json.Marshal(normalized)
		id := "collection-" + repository.ManagedCollectionID(p, spec.Path).String()
		command := management.Command{ID: id, Method: "POST", Route: "/database/collections", Spec: raw}
		parts := strings.Split(spec.Path, "/")
		if len(parts) > 1 {
			if dependency := dependencies[strings.Join(parts[:len(parts)-2], "/")]; dependency != "" {
				command.Dependencies = []string{dependency}
			}
		}
		if _, err = a.applyCollection(ctx, tx, p, command); err != nil {
			return nil, nil, err
		}
		commands = append(commands, command)
		dependencies[spec.Path] = id
	}
	return commands, dependencies, nil
}
