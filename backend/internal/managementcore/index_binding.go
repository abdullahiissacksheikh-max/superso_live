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

// A staged result is not authority to choose another resource. Bind every
// physical command to its durable project/operation job and frozen definition
// before any metadata generation is activated.
func (a *IndexAdapter) validateActivationBindings(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command, staged []management.Step) error {
	jobs, err := repository.IndexJobsTx(ctx, tx, p, op)
	if err != nil {
		return err
	}
	byResource := map[string]model.IndexJob{}
	for _, job := range jobs {
		key := job.IndexID.String()
		if _, exists := byResource[key]; exists {
			return problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		byResource[key] = job
	}
	byID := map[string]management.Step{}
	usedJobs := map[uuid.UUID]bool{}
	for _, step := range staged {
		if _, exists := byID[step.ID]; exists {
			return problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		byID[step.ID] = step
	}
	for _, command := range commands {
		if !isIndexCommand(command) {
			continue
		}
		step, ok := byID[command.ID]
		if !ok || step.State != "staged" {
			return problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		if command.Method == "PATCH" && strings.HasSuffix(command.Route, "/ttl") {
			continue
		}
		job, ok := byResource[step.ResourceID]
		if !ok || step.Revision != strconv.FormatInt(job.SourceRevision, 10) {
			return problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		if usedJobs[job.ID] {
			return problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		usedJobs[job.ID] = true
		if command.Route == "/database/indexes" && command.Method == "POST" {
			if command.ExpectedRevision != "" && command.ExpectedRevision != "0" {
				return problem(409, "INDEX_PREPARATION_REQUIRED")
			}
			if job.Action != "create" {
				return problem(409, "INDEX_PREPARATION_REQUIRED")
			}
			wanted, _, err := a.normalize(ctx, tx, p, command.Spec)
			if err != nil {
				return err
			}
			var stored model.Index
			if err = json.Unmarshal(job.Definition, &stored); err != nil {
				return problem(409, "INDEX_PREPARATION_REQUIRED")
			}
			wantDigest, err := indexengine.Fingerprint(wanted)
			if err != nil {
				return indexError(err)
			}
			storedDigest, err := indexengine.Fingerprint(&stored)
			if err != nil {
				return indexError(err)
			}
			if stored.ID != job.IndexID || stored.ProjectID != p || stored.Collection != wanted.Collection || stored.Name != wanted.Name || wantDigest != storedDigest || !sameJSON(stored.TTL, wanted.TTL) {
				return problem(409, "INDEX_PREPARATION_REQUIRED")
			}
		} else {
			parts := strings.Split(strings.Trim(command.Route, "/"), "/")
			if len(parts) < 3 || parts[2] != step.ResourceID || command.ExpectedRevision != step.Revision {
				return problem(409, "INDEX_PREPARATION_REQUIRED")
			}
			switch {
			case command.Method == "DELETE" && len(parts) == 3:
				if job.Action != "delete" {
					return problem(409, "INDEX_PREPARATION_REQUIRED")
				}
				var empty struct{}
				if err = decode(command.Spec, &empty); err != nil {
					return err
				}
			case command.Method == "POST" && len(parts) == 4 && parts[3] == "rebuild":
				var spec struct {
					ExpectedGeneration string `json:"expected_generation"`
				}
				if err = decode(command.Spec, &spec); err != nil {
					return err
				}
				if job.Action != "rebuild" || spec.ExpectedGeneration != strconv.Itoa(job.Generation-1) {
					return problem(409, "INDEX_PREPARATION_REQUIRED")
				}
			default:
				return problem(409, "INDEX_PREPARATION_REQUIRED")
			}
		}
	}
	if len(usedJobs) != len(jobs) {
		return problem(409, "INDEX_PREPARATION_REQUIRED")
	}
	return nil
}
