package managementcore

// Management index orchestration reuses Core's durable physical lifecycle. This
// file contains no DDL and grants no authority to runtime SDK credentials.
import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

type IndexAdapter struct {
	Service    service.ManagedIndexService
	Repository repository.ManagedIndexRepository
	Cursor     CollectionCursor
}

func NewIndexAdapter(s service.IndexService, r repository.IndexRepository, c CollectionCursor) (*IndexAdapter, error) {
	ms, ok := s.(service.ManagedIndexService)
	mr, rok := r.(repository.ManagedIndexRepository)
	if !ok || !rok || c == nil {
		return nil, errors.New("managed index services and authenticated cursor required")
	}
	return &IndexAdapter{ms, mr, c}, nil
}

// IndexSpec contains definitions only; IDs, generations, physical names and
// activation cutoffs are server state and cannot be supplied by a client.
type IndexSpec struct {
	CollectionID       uuid.UUID          `json:"collection_id"`
	Name               string             `json:"name"`
	IndexType          model.IndexType    `json:"index_type"`
	Fields             []model.IndexField `json:"fields"`
	ExpireAfterSeconds *int64             `json:"expire_after_seconds,omitempty"`
	TTL                *IndexTTLSpec      `json:"ttl,omitempty"`
}
type IndexTTLSpec struct {
	State          string     `json:"state"`
	GraceSeconds   int64      `json:"grace_seconds"`
	CatchUpThrough *time.Time `json:"catch_up_through,omitempty"`
}
type IndexView struct {
	ID                       uuid.UUID          `json:"id"`
	CollectionID             uuid.UUID          `json:"collection_id"`
	Name                     string             `json:"name"`
	IndexType                model.IndexType    `json:"index_type"`
	Fields                   []model.IndexField `json:"fields"`
	Revision                 string             `json:"revision"`
	State                    string             `json:"state"`
	Status                   model.IndexStatus  `json:"status"`
	ImplementationState      string             `json:"implementation_state"`
	Generation               string             `json:"generation"`
	PhysicalVerified         bool               `json:"physical_verified"`
	ConstraintEnforced       bool               `json:"constraint_enforced"`
	DefinitionFingerprint    string             `json:"definition_fingerprint"`
	SupportedQuerySignatures []string           `json:"supported_query_signatures"`
	ExpireAfterSeconds       *int64             `json:"expire_after_seconds,omitempty"`
	TTL                      *model.IndexTTL    `json:"ttl,omitempty"`
	LastHeartbeat            *time.Time         `json:"last_heartbeat,omitempty"`
	SafeError                string             `json:"safe_error,omitempty"`
}

func indexError(e error) error {
	if e == nil {
		return nil
	}
	if errors.Is(e, sql.ErrNoRows) || errors.Is(e, dbErrors.ErrIndexNotFound) {
		return management.ErrNotFound
	}
	switch {
	case errors.Is(e, model.ErrIndexVersionConflict):
		return problem(409, "VERSION_CONFLICT")
	case errors.Is(e, model.ErrIndexQuota):
		return problem(429, "QUOTA_EXCEEDED")
	case errors.Is(e, model.ErrIndexUnauthorized):
		return problem(403, "MANAGEMENT_FORBIDDEN")
	case errors.Is(e, model.ErrIndexLeaseLost):
		return problem(409, "INDEX_BUILD_LEASE_LOST")
	case errors.Is(e, model.ErrIndexRecoveryRequired):
		return problem(409, "INDEX_RECOVERY_REQUIRED")
	case errors.Is(e, model.ErrIndexPreparationRequired):
		return problem(409, "INDEX_PREPARATION_REQUIRED")
	case errors.Is(e, model.ErrTTLDeleterUnavailable):
		return problem(503, "TTL_DELETER_UNAVAILABLE")
	case errors.Is(e, indexengine.ErrDefinition):
		return problem(422, "INDEX_VALUE_INVALID")
	}
	var d *dbErrors.DatabaseError
	if errors.As(e, &d) {
		return problem(d.StatusCode, d.Code)
	}
	return mapped(e)
}
func (a *IndexAdapter) normalize(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage) (*model.Index, IndexSpec, error) {
	return a.normalizePlanned(ctx, tx, p, raw, nil)
}

// planned is internal, validated from approved collection commands under the graph lock.
func (a *IndexAdapter) normalizePlanned(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage, planned map[uuid.UUID]string) (*model.Index, IndexSpec, error) {
	var s IndexSpec
	if e := decode(raw, &s); e != nil {
		return nil, s, problem(400, "VALIDATION_FAILED")
	}
	if s.CollectionID == uuid.Nil {
		return nil, s, problem(400, "VALIDATION_FAILED")
	}
	var path string
	var deleted, tombstone bool
	e := tx.QueryRowContext(ctx, `SELECT path,is_deleted,managed_tombstone FROM db_collections WHERE project_id=$1 AND id=$2`, p, s.CollectionID).Scan(&path, &deleted, &tombstone)
	if errors.Is(e, sql.ErrNoRows) {
		var exists bool
		path, exists = planned[s.CollectionID]
		if !exists {
			return nil, s, management.ErrNotFound
		}
		e = nil
	}
	if e != nil {
		return nil, s, e
	}
	if deleted || tombstone {
		return nil, s, problem(409, "COLLECTION_TOMBSTONED")
	}
	if e = repository.GuardCollectionTx(ctx, tx, p, path); e != nil {
		return nil, s, collectionError(repository.NormalizeCollectionError(e))
	}
	// Normalize public ASC/DESC to Core's canonical lowercase enum.
	for i := range s.Fields {
		s.Fields[i].Order = strings.ToLower(s.Fields[i].Order)
	}
	idx := &model.Index{ProjectID: p, Collection: path, Name: s.Name, IndexType: s.IndexType, Fields: s.Fields, ExpireAfterSeconds: s.ExpireAfterSeconds}
	if s.IndexType == model.IndexTypeTTL && s.TTL == nil {
		s.TTL = &IndexTTLSpec{State: "paused", GraceSeconds: 86400}
	}
	if s.TTL != nil {
		idx.TTL = &model.IndexTTL{State: s.TTL.State, GraceSeconds: s.TTL.GraceSeconds, CatchUpThrough: s.TTL.CatchUpThrough}
	}
	if e = a.Service.Validate(idx); e != nil {
		return nil, s, indexError(e)
	}
	return idx, s, nil
}
func indexViewTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, idx *model.Index) (IndexView, error) {
	var c uuid.UUID
	if e := tx.QueryRowContext(ctx, `SELECT id FROM db_collections WHERE project_id=$1 AND path=$2`, p, idx.Collection).Scan(&c); e != nil {
		return IndexView{}, indexError(e)
	}
	fields := idx.Fields
	if fields == nil {
		fields = []model.IndexField{}
	}
	signatures := idx.SupportedQuerySignatures
	if signatures == nil {
		signatures = []string{}
	}
	return IndexView{ID: idx.ID, CollectionID: c, Name: idx.Name, IndexType: idx.IndexType, Fields: fields, Revision: strconv.FormatInt(idx.Revision, 10), State: idx.State, Status: idx.Status, ImplementationState: idx.ImplementationState, Generation: strconv.Itoa(idx.Generation), PhysicalVerified: idx.PhysicalVerified, ConstraintEnforced: idx.ConstraintEnforced, DefinitionFingerprint: idx.Fingerprint, SupportedQuerySignatures: signatures, ExpireAfterSeconds: idx.ExpireAfterSeconds, TTL: idx.TTL}, nil
}

// GetTx is a metadata snapshot. Status performs a fresh physical catalog check.
func (a *IndexAdapter) GetTx(ctx context.Context, tx *sql.Tx, p, id uuid.UUID) (IndexView, error) {
	idx, e := repository.ReadManagedIndexTx(ctx, tx, p, id)
	if e != nil {
		return IndexView{}, indexError(e)
	}
	return indexViewTx(ctx, tx, p, idx)
}
func (a *IndexAdapter) Status(ctx context.Context, tx *sql.Tx, p, id uuid.UUID) (IndexView, error) {
	idx, e := a.Service.Status(ctx, p, id)
	if e != nil {
		return IndexView{}, indexError(e)
	}
	v, e := indexViewTx(ctx, tx, p, idx)
	if e != nil {
		return v, e
	}
	if idx.ErrorMessage != nil {
		v.SafeError = safeIndexCode(*idx.ErrorMessage)
	}
	var heartbeat sql.NullTime
	if e = tx.QueryRowContext(ctx, `SELECT max(last_heartbeat) FROM db_index_jobs WHERE project_id=$1 AND index_id=$2`, p, id).Scan(&heartbeat); e != nil {
		return v, e
	}
	if heartbeat.Valid {
		v.LastHeartbeat = &heartbeat.Time
	}
	return v, nil
}
func safeIndexCode(s string) string {
	switch s {
	case "INDEX_PHYSICAL_INVALID", "INDEX_BUILD_FAILED", "INDEX_RECOVERY_REQUIRED", "INDEX_BUILD_LEASE_LOST", "INDEX_PREPARATION_UNAUTHORIZED", "INDEX_RETIRE_FAILED", "INDEX_VALUE_INVALID", "UNIQUE_CONFLICT", "QUOTA_EXCEEDED":
		return s
	}
	return "INDEX_BUILD_FAILED"
}
func (a *IndexAdapter) ListTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, q url.Values) (any, string, error) {
	if e := management.LockProject(ctx, tx, p); e != nil {
		return nil, "", e
	}
	for k, values := range q {
		if len(values) != 1 || (k != "collection_id" && k != "state" && k != "cursor" && k != "limit") {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	var revision int64
	if e := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)`, p).Scan(&revision); e != nil {
		return nil, "", e
	}
	path := ""
	if q.Get("collection_id") != "" {
		id, e := uuid.Parse(q.Get("collection_id"))
		if e != nil {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		if e = tx.QueryRowContext(ctx, `SELECT path FROM db_collections WHERE project_id=$1 AND id=$2`, p, id).Scan(&path); e != nil {
			return nil, "", indexError(e)
		}
	}
	state := q.Get("state")
	switch state {
	case "", "declared", "validating", "queued", "building", "ready", "failed", "cancelled", "deleting", "deleted":
	default:
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	limit := 50
	if q.Get("limit") != "" {
		n, e := strconv.Atoi(q.Get("limit"))
		if e != nil || n < 1 || n > 100 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		limit = n
	}
	sum := sha256.Sum256([]byte(strconv.Itoa(limit) + "\x00" + q.Get("collection_id") + "\x00" + state + "\x00" + strconv.FormatInt(revision, 10)))
	kind := "indexes:" + hex.EncodeToString(sum[:])
	var offset int64
	if q.Get("cursor") != "" {
		var e error
		offset, e = a.Cursor.DecodeResourceCursor(p, kind, q.Get("cursor"))
		if e != nil {
			return nil, "", e
		}
		if offset < 0 || offset > 1000000 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	rows, e := tx.QueryContext(ctx, `SELECT id FROM db_indexes WHERE project_id=$1 AND ($2='' OR collection=$2) AND ($3='' OR state=$3) ORDER BY id LIMIT $4 OFFSET $5`, p, path, state, limit+1, offset)
	if e != nil {
		return nil, "", e
	}
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return nil, "", e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, "", e
	}
	var next any
	if len(ids) > limit {
		ids = ids[:limit]
		next = a.Cursor.EncodeResourceCursor(p, kind, offset+int64(limit))
	}
	out := []IndexView{}
	for _, id := range ids {
		v, e := a.GetTx(ctx, tx, p, id)
		if e != nil {
			return nil, "", e
		}
		out = append(out, v)
	}
	return map[string]any{"items": out, "next_cursor": next, "project_revision": strconv.FormatInt(revision, 10)}, strconv.FormatInt(revision, 10), nil
}
func (a *IndexAdapter) ValidateTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage) (management.Validation, error) {
	out := management.Validation{Errors: []management.Diagnostic{}, Warnings: []management.Diagnostic{}, Dependencies: []string{}}
	if e := management.LockProject(ctx, tx, p); e != nil {
		return out, e
	}
	var rev int64
	if e := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)`, p).Scan(&rev); e != nil {
		return out, e
	}
	out.ProjectRevision = strconv.FormatInt(rev, 10)
	idx, spec, e := a.normalize(ctx, tx, p, raw)
	if e == nil {
		fingerprint, err := indexengine.Fingerprint(idx)
		if err != nil {
			return out, err
		}
		var duplicate bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM db_indexes WHERE project_id=$1 AND collection=$2 AND state<>'deleted' AND (name=$3 OR (definition_fingerprint<>'' AND definition_fingerprint=$4)))`, p, idx.Collection, idx.Name, fingerprint).Scan(&duplicate); err != nil {
			return out, err
		}
		if duplicate {
			e = indexError(dbErrors.ErrIndexExists)
		}
	}
	if e != nil {
		var f *management.Fault
		if !errors.As(e, &f) {
			return out, e
		}
		out.Errors = append(out.Errors, management.Diagnostic{Path: "index", Code: f.Code})
		return out, nil
	}
	out.Valid = true
	out.Normalized = spec
	out.Dependencies = append(out.Dependencies, spec.CollectionID.String())
	out.Digest, e = contentDigest(spec)
	if e != nil {
		return out, e
	}
	if spec.IndexType == model.IndexTypeUnique {
		out.Warnings = append(out.Warnings, management.Diagnostic{Path: "index_type", Code: "UNIQUE_PREPARATION_ENFORCES_BEFORE_ACTIVATION"})
	}
	if spec.IndexType == model.IndexTypeTTL {
		out.Warnings = append(out.Warnings, management.Diagnostic{Path: "ttl", Code: "TTL_REQUIRES_SEPARATE_AUTHORIZED_ACTIVATION"})
	}
	return out, nil
}
func requireIndexActor(ctx context.Context, p uuid.UUID, destructive bool) error {
	return requireIndexPhaseActor(ctx, p, destructive, false)
}
func requireIndexPhaseActor(ctx context.Context, p uuid.UUID, destructive, preview bool) error {
	a, ok := management.ActorFromContext(ctx)
	if !ok || a.ProjectID != p || a.ActorID == uuid.Nil {
		return problem(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if preview {
		if !a.Has("configuration.plan") && !(a.Has("configuration.read") && a.Has("indexes.read")) {
			return problem(403, "MANAGEMENT_FORBIDDEN")
		}
	} else if !a.Has("indexes.write") || !a.Has("configuration.apply") || destructive && !a.Has("resources.delete") {
		return problem(403, "MANAGEMENT_FORBIDDEN")
	}
	if !a.ExpiresAt.After(time.Now()) {
		return problem(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	return nil
}
func isIndexCommand(c management.Command) bool {
	return c.Route == "/database/indexes" || strings.HasPrefix(c.Route, "/database/indexes/")
}

// StageTx must be committed durably once before Prepare. Retrying this method is
// coordinator-owned and must use recorded steps, rather than re-enqueue jobs.
func (a *IndexAdapter) StageTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command) ([]management.Step, error) {
	return a.stageTx(ctx, tx, p, op, commands, false, nil)
}
func (a *IndexAdapter) stageTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command, preview bool, planned map[uuid.UUID]string) ([]management.Step, error) {
	out := []management.Step{}
	if op == uuid.Nil {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	if e := management.LockProject(ctx, tx, p); e != nil {
		return nil, e
	}
	seenIDs := map[string]bool{}
	seenResources := map[string]bool{}
	for _, c := range commands {
		if !isIndexCommand(c) {
			continue
		}
		if c.ID == "" || seenIDs[c.ID] {
			return nil, problem(400, "VALIDATION_FAILED")
		}
		seenIDs[c.ID] = true
		step := management.Step{ID: c.ID, State: "staged"}
		if c.Route == "/database/indexes" && c.Method == "POST" {
			idx, _, e := a.normalizePlanned(ctx, tx, p, c.Spec, planned)
			if e != nil {
				return nil, e
			}
			if e = requireIndexPhaseActor(ctx, p, idx.IndexType == model.IndexTypeTTL, preview); e != nil {
				return nil, e
			}
			if c.ExpectedRevision != "" && c.ExpectedRevision != "0" {
				return nil, problem(409, "VERSION_CONFLICT")
			}
			zero := int64(0)
			job, e := a.Service.EnqueueTx(ctx, tx, p, op, idx, &zero, "create")
			if e != nil {
				return nil, indexError(e)
			}
			step.ResourceID = job.IndexID.String()
			step.Revision = "1"
		} else {
			parts := strings.Split(strings.Trim(c.Route, "/"), "/")
			if len(parts) < 3 || len(parts) > 4 {
				return nil, problem(400, "VALIDATION_FAILED")
			}
			id, e := uuid.Parse(parts[2])
			if e != nil {
				return nil, problem(400, "VALIDATION_FAILED")
			}
			if seenResources[id.String()] {
				return nil, problem(422, "INDEX_COMMAND_CONFLICT")
			}
			seenResources[id.String()] = true
			idx, e := repository.ReadManagedIndexTx(ctx, tx, p, id)
			if e != nil {
				return nil, indexError(e)
			}
			expected, e := number(c.ExpectedRevision)
			if e != nil {
				return nil, e
			}
			if idx.Revision != *expected {
				return nil, problem(409, "VERSION_CONFLICT")
			}
			step.ResourceID = id.String()
			step.Revision = c.ExpectedRevision
			action := ""
			switch {
			case len(parts) == 3 && c.Method == "DELETE":
				var empty struct{}
				if e = decode(c.Spec, &empty); e != nil {
					return nil, problem(400, "VALIDATION_FAILED")
				}
				action = "delete"
			case len(parts) == 4 && parts[3] == "rebuild" && c.Method == "POST":
				var s struct {
					ExpectedGeneration string `json:"expected_generation"`
				}
				if e = decode(c.Spec, &s); e != nil {
					return nil, problem(400, "VALIDATION_FAILED")
				}
				if s.ExpectedGeneration != strconv.Itoa(idx.Generation) {
					return nil, problem(409, "VERSION_CONFLICT")
				}
				action = "rebuild"
			case len(parts) == 4 && parts[3] == "ttl" && c.Method == "PATCH":
				var s IndexTTLSpec
				if e = decode(c.Spec, &s); e != nil {
					return nil, problem(400, "VALIDATION_FAILED")
				}
				if idx.State != "ready" || !idx.PhysicalVerified {
					return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
				}
				if idx.IndexType != model.IndexTypeTTL || s.GraceSeconds < 86400 || (s.State != "paused" && s.State != "active") || s.State == "paused" && s.CatchUpThrough != nil {
					return nil, problem(422, "INDEX_VALUE_INVALID")
				}
			default:
				return nil, problem(422, "CAPABILITY_UNSUPPORTED")
			}
			if e = requireIndexPhaseActor(ctx, p, action == "delete" || action == "", preview); e != nil {
				return nil, e
			}
			if action != "" {
				if _, e = a.Service.EnqueueTx(ctx, tx, p, op, idx, expected, action); e != nil {
					return nil, indexError(e)
				}
			}
		}
		out = append(out, step)
	}
	return out, nil
}
func (a *IndexAdapter) Prepare(ctx context.Context, p, op uuid.UUID) error {
	jobs, e := a.Service.Jobs(ctx, p, op)
	if e != nil {
		return indexError(e)
	}
	if len(jobs) == 0 {
		return nil
	}
	return indexError(a.Service.Prepare(ctx, p, op))
}
func (a *IndexAdapter) Retire(ctx context.Context, p, op uuid.UUID) error {
	jobs, e := a.Service.Jobs(ctx, p, op)
	if e != nil {
		return indexError(e)
	}
	if len(jobs) == 0 {
		return nil
	}
	return indexError(a.Service.Retire(ctx, p, op))
}
func (a *IndexAdapter) Abort(ctx context.Context, p, op uuid.UUID) error {
	jobs, e := a.Service.Jobs(ctx, p, op)
	if e != nil {
		return indexError(e)
	}
	if len(jobs) == 0 {
		return nil
	}
	return indexError(a.Service.Abort(ctx, p, op))
}
func (a *IndexAdapter) Jobs(ctx context.Context, p, op uuid.UUID) ([]model.IndexJob, error) {
	return a.Service.Jobs(ctx, p, op)
}
func (a *IndexAdapter) ActivateTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command, staged []management.Step) ([]management.Step, error) {
	if e := requireIndexActor(ctx, p, false); e != nil {
		return nil, e
	}
	if e := a.validateActivationBindings(ctx, tx, p, op, commands, staged); e != nil {
		return nil, e
	}
	for _, c := range commands {
		if !isIndexCommand(c) {
			continue
		}
		sensitive := c.Method == "DELETE" || c.Method == "PATCH"
		if c.Route == "/database/indexes" && c.Method == "POST" {
			var spec IndexSpec
			if e := decode(c.Spec, &spec); e != nil {
				return nil, problem(400, "VALIDATION_FAILED")
			}
			sensitive = spec.IndexType == model.IndexTypeTTL
		}
		if e := requireIndexActor(ctx, p, sensitive); e != nil {
			return nil, e
		}
	}
	physical := false
	for _, c := range commands {
		if isIndexCommand(c) && !(c.Method == "PATCH" && strings.HasSuffix(c.Route, "/ttl")) {
			physical = true
		}
	}
	if physical {
		if e := a.Service.ActivateTx(ctx, tx, p, op); e != nil {
			return nil, indexError(e)
		}
	}
	out := []management.Step{}
	for _, c := range commands {
		if !isIndexCommand(c) {
			continue
		}
		var st *management.Step
		for i := range staged {
			if staged[i].ID == c.ID {
				st = &staged[i]
				break
			}
		}
		if st == nil || st.State != "staged" {
			return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		id, e := uuid.Parse(st.ResourceID)
		if e != nil {
			return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
		}
		if c.Route != "/database/indexes" {
			parts := strings.Split(strings.Trim(c.Route, "/"), "/")
			if len(parts) < 3 || parts[2] != st.ResourceID || st.Revision != c.ExpectedRevision {
				return nil, problem(409, "INDEX_PREPARATION_REQUIRED")
			}
		}
		if c.Method == "PATCH" && strings.HasSuffix(c.Route, "/ttl") {
			if e = requireIndexActor(ctx, p, true); e != nil {
				return nil, e
			}
			var s IndexTTLSpec
			if e = decode(c.Spec, &s); e != nil {
				return nil, problem(400, "VALIDATION_FAILED")
			}
			expected, e := number(c.ExpectedRevision)
			if e != nil {
				return nil, e
			}
			if e = a.Service.UpdateTTLTx(ctx, tx, p, op, id, *expected, model.IndexTTL{State: s.State, GraceSeconds: s.GraceSeconds, CatchUpThrough: s.CatchUpThrough}); e != nil {
				return nil, indexError(e)
			}
		}
		idx, e := repository.ReadManagedIndexTx(ctx, tx, p, id)
		if e != nil {
			return nil, indexError(e)
		}
		out = append(out, management.Step{ID: c.ID, ResourceID: id.String(), Revision: strconv.FormatInt(idx.Revision, 10), State: "activated"})
	}
	return out, nil
}

// PreviewTx simulates metadata staging only. It never prepares physical DDL or
// grants apply authority; every write is rolled back before returning.
func (a *IndexAdapter) PreviewTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, commands []management.Command) (map[string]any, error) {
	if e := requireIndexPhaseActor(ctx, p, false, true); e != nil {
		return nil, e
	}
	if e := management.LockProject(ctx, tx, p); e != nil {
		return nil, e
	}
	if _, e := tx.ExecContext(ctx, "SAVEPOINT management_index_preview"); e != nil {
		return nil, e
	}
	staged, previewErr := a.stageTx(ctx, tx, p, op, commands, true, nil)
	if _, e := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT management_index_preview"); e != nil {
		return nil, e
	}
	if _, e := tx.ExecContext(ctx, "RELEASE SAVEPOINT management_index_preview"); e != nil {
		return nil, e
	}
	if previewErr != nil {
		return nil, previewErr
	}
	unique, ttl, destructive := false, false, false
	before := []IndexView{}
	definitions := []IndexSpec{}
	for _, c := range commands {
		if !isIndexCommand(c) {
			continue
		}
		if c.Method == "DELETE" {
			destructive = true
		}
		if c.Route == "/database/indexes" && c.Method == "POST" {
			_, spec, e := a.normalize(ctx, tx, p, c.Spec)
			if e != nil {
				return nil, e
			}
			definitions = append(definitions, spec)
			unique = unique || spec.IndexType == model.IndexTypeUnique
			ttl = ttl || spec.IndexType == model.IndexTypeTTL
		}
		if c.Route != "/database/indexes" {
			parts := strings.Split(strings.Trim(c.Route, "/"), "/")
			id, e := uuid.Parse(parts[2])
			if e != nil {
				return nil, problem(400, "VALIDATION_FAILED")
			}
			v, e := a.GetTx(ctx, tx, p, id)
			if e != nil {
				return nil, e
			}
			before = append(before, v)
			unique = unique || v.IndexType == model.IndexTypeUnique && c.Method != "DELETE"
			ttl = ttl || v.IndexType == model.IndexTypeTTL
		}
		if c.Method == "PATCH" && strings.HasSuffix(c.Route, "/ttl") {
			ttl = true
			destructive = true
		}
	}
	return map[string]any{"resources_before": before, "proposed_definitions": definitions, "staged_candidates": staged, "candidate_ids_are_preview_only": true, "unique_preparation_enforces_before_activation": unique, "ttl_requires_explicit_authorized_activation": ttl, "destructive": destructive, "documents_deleted_during_index_delete": false, "limitations": []string{"metadata validation does not build a physical index or prove data compatibility; unique preparation may enforce before activation"}}, nil
}
