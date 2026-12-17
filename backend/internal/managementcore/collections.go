package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
	"superso.io/core/internal/modules/database/validator"
)

// CollectionCursor is the coordinator's authenticated, project-bound cursor port.
// Domain/filter/revision binding is supplied as kind; no unsigned client offsets.
type CollectionCursor interface {
	EncodeResourceCursor(uuid.UUID, string, int64) string
	DecodeResourceCursor(uuid.UUID, string, string) (int64, error)
}
type CollectionAdapter struct {
	Service    service.ManagedCollectionService
	Repository repository.ManagedCollectionRepository
	Cursor     CollectionCursor
}

func NewCollectionAdapter(s service.CollectionService, r repository.CollectionRepository, c CollectionCursor) (*CollectionAdapter, error) {
	managed, ok := s.(service.ManagedCollectionService)
	repo, rok := r.(repository.ManagedCollectionRepository)
	if !ok || !rok || c == nil {
		return nil, errors.New("managed collection services and authenticated cursor required")
	}
	return &CollectionAdapter{managed, repo, c}, nil
}

type collectionSpec struct {
	Path                  string     `json:"path"`
	Name                  string     `json:"name,omitempty"`
	ParentID              *uuid.UUID `json:"parent_id,omitempty"`
	AdoptRuleHeadRevision *string    `json:"adopt_rule_head_revision,omitempty"`
}
type collectionView struct {
	ID          uuid.UUID  `json:"id"`
	Path        string     `json:"path"`
	Name        string     `json:"name"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty"`
	Revision    string     `json:"revision"`
	State       string     `json:"state"`
	RuleScope   string     `json:"rule_scope"`
	IndexIDs    []string   `json:"index_ids"`
	RoleSources []string   `json:"role_source_references"`
}

func collectionError(e error) error {
	if e == nil {
		return nil
	}
	if errors.Is(e, model.ErrCollectionVersionConflict) {
		return problem(409, "VERSION_CONFLICT")
	}
	if errors.Is(e, model.ErrCollectionDependency) {
		return problem(422, "COLLECTION_DEPENDENCY")
	}
	var d *dbErrors.DatabaseError
	if errors.As(e, &d) {
		if d.Code == "COLLECTION_NOT_FOUND" {
			return management.ErrNotFound
		}
		return problem(d.StatusCode, d.Code)
	}
	return mapped(e)
}
func (a *Adapter) collectionDependency() error {
	if a.Collections == nil {
		return problem(503, "MANAGEMENT_UNAVAILABLE")
	}
	return nil
}
func (a *Adapter) collectionByID(ctx context.Context, tx *sql.Tx, p, id uuid.UUID) (*model.Collection, error) {
	var path string
	e := tx.QueryRowContext(ctx, `SELECT path FROM db_collections WHERE project_id=$1 AND id=$2`, p, id).Scan(&path)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, management.ErrNotFound
	}
	if e != nil {
		return nil, e
	}
	c, e := a.Collections.Repository.GetManagedTx(ctx, tx, p, path)
	return c, collectionError(e)
}

// ParentID identifies the ancestor collection; Core ParentPath is its document path.
func (a *Adapter) normalizeCollection(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage) (collectionSpec, *string, error) {
	var s collectionSpec
	if e := decode(raw, &s); e != nil {
		return s, nil, problem(400, "VALIDATION_FAILED")
	}
	if e := validator.ValidateCollectionPath(s.Path); e != nil {
		return s, nil, collectionError(e)
	}
	if s.AdoptRuleHeadRevision != nil {
		if v, e := number(*s.AdoptRuleHeadRevision); e != nil || v == nil || *v <= 0 || strconv.FormatInt(*v, 10) != *s.AdoptRuleHeadRevision {
			return s, nil, problem(400, "VALIDATION_FAILED")
		}
	}
	parts := strings.Split(s.Path, "/")
	if s.Name == "" {
		s.Name = parts[len(parts)-1]
	}
	var parent *string
	if len(parts) > 1 {
		v := strings.Join(parts[:len(parts)-1], "/")
		parent = &v
	}
	if s.ParentID != nil {
		c, e := a.collectionByID(ctx, tx, p, *s.ParentID)
		if e != nil {
			return s, nil, e
		}
		if len(parts) < 3 || c.Path != strings.Join(parts[:len(parts)-2], "/") || c.IsDeleted || c.ManagedTombstone {
			return s, nil, problem(422, "COLLECTION_DEPENDENCY")
		}
	}
	return s, parent, nil
}

// provisionCollection keeps validation and approved application on the same
// native service path. Adoption is explicit and preserves existing rule state.
func (a *Adapter) provisionCollection(ctx context.Context, tx *sql.Tx, p uuid.UUID, s collectionSpec, parent *string, actor uuid.UUID) (*model.Collection, error) {
	zero := int64(0)
	if s.AdoptRuleHeadRevision == nil {
		return a.Collections.Service.ProvisionTx(ctx, tx, p, s.Path, s.Name, parent, &zero, actor.String())
	}
	subject, ok := management.ActorFromContext(ctx)
	if !ok || subject.ProjectID != p || subject.ActorID == uuid.Nil || subject.ActorID != actor {
		return nil, problem(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	head, e := number(*s.AdoptRuleHeadRevision)
	if e != nil || head == nil || *head <= 0 {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	native, ok := a.Collections.Service.(service.LegacyRuleCollectionAdoptionService)
	if !ok {
		return nil, problem(503, "MANAGEMENT_UNAVAILABLE")
	}
	return native.AdoptLegacyRuleCollectionTx(ctx, tx, p, s.Path, s.Name, parent, &zero, *head, actor.String())
}

func (a *Adapter) applyCollection(ctx context.Context, tx *sql.Tx, p uuid.UUID, c management.Command) (management.Step, error) {
	step := management.Step{ResourceID: c.Route}
	if e := a.collectionDependency(); e != nil {
		return step, e
	}
	actor, ok := management.ActorFromContext(ctx)
	if !ok || actor.ProjectID != p || actor.ActorID == uuid.Nil {
		return step, problem(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	var result *model.Collection
	var e error
	if c.Route == "/database/collections" && c.Method == "POST" {
		s, parent, err := a.normalizeCollection(ctx, tx, p, c.Spec)
		if err != nil {
			return step, err
		}
		// Creation asserts absence. Retry identity is owned by the coordinator.
		if _, err = a.Collections.Repository.GetManagedTx(ctx, tx, p, s.Path); err == nil {
			return step, problem(409, "COLLECTION_EXISTS")
		} else if !errors.Is(err, dbErrors.ErrCollectionNotFound) {
			return step, collectionError(err)
		}
		if c.ExpectedRevision != "" && c.ExpectedRevision != "0" {
			return step, problem(409, "VERSION_CONFLICT")
		}
		result, e = a.provisionCollection(ctx, tx, p, s, parent, actor.ActorID)
	} else {
		parts := strings.Split(strings.Trim(c.Route, "/"), "/")
		if len(parts) < 3 || len(parts) > 4 || parts[0] != "database" || parts[1] != "collections" {
			return step, problem(422, "CAPABILITY_UNSUPPORTED")
		}
		id, err := uuid.Parse(parts[2])
		if err != nil {
			return step, problem(400, "VALIDATION_FAILED")
		}
		current, err := a.collectionByID(ctx, tx, p, id)
		if err != nil {
			return step, err
		}
		expected, err := number(c.ExpectedRevision)
		if err != nil {
			return step, err
		}
		if len(parts) == 3 && c.Method == "DELETE" {
			var in struct {
				Mode             string `json:"mode"`
				ConfirmationName string `json:"confirmation_name"`
			}
			if err = decode(c.Spec, &in); err != nil || in.Mode != "soft_delete" {
				return step, problem(400, "VALIDATION_FAILED")
			}
			result, e = a.Collections.Service.SoftDeleteTx(ctx, tx, p, current.Path, *expected, in.ConfirmationName, actor.ActorID.String())
		} else if len(parts) == 4 && parts[3] == "restore" && c.Method == "POST" {
			var in struct {
				TombstoneRevision string `json:"tombstone_revision"`
			}
			if err = decode(c.Spec, &in); err != nil {
				return step, problem(400, "VALIDATION_FAILED")
			}
			if in.TombstoneRevision != c.ExpectedRevision {
				return step, problem(409, "VERSION_CONFLICT")
			}
			result, e = a.Collections.Service.RestoreTx(ctx, tx, p, current.Path, *expected, actor.ActorID.String())
		} else {
			return step, problem(422, "CAPABILITY_UNSUPPORTED")
		}
	}
	if e != nil {
		return step, collectionError(e)
	}
	step.ResourceID = result.ID.String()
	step.Revision = strconv.FormatInt(result.ManagedRevision, 10)
	return step, nil
}
func (a *Adapter) collectionDTO(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *model.Collection) (collectionView, error) {
	out := collectionView{ID: c.ID, Path: c.Path, Name: c.Name, Revision: strconv.FormatInt(c.ManagedRevision, 10), State: "active", RuleScope: c.ID.String(), IndexIDs: []string{}, RoleSources: []string{}}
	if c.IsDeleted {
		out.State = "deleted"
	} else if c.ManagedTombstone {
		out.State = "tombstoned"
	}
	parts := strings.Split(c.Path, "/")
	if len(parts) > 1 {
		var id uuid.UUID
		e := tx.QueryRowContext(ctx, `SELECT id FROM db_collections WHERE project_id=$1 AND path=$2`, p, strings.Join(parts[:len(parts)-2], "/")).Scan(&id)
		if e == nil {
			out.ParentID = &id
		} else if !errors.Is(e, sql.ErrNoRows) {
			return out, e
		}
	}
	rows, e := tx.QueryContext(ctx, `SELECT id::text FROM db_indexes WHERE project_id=$1 AND collection=$2 ORDER BY id`, p, c.Path)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return out, e
		}
		out.IndexIDs = append(out.IndexIDs, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	uses := func(v any) bool {
		for _, source := range authz.MustParseOrDeny(v).RoleCollections() {
			if source == c.Path || strings.HasPrefix(source, c.Path+"/") {
				return true
			}
		}
		return false
	}
	rules, e := a.RulesRepo.ListAllTx(ctx, tx, p)
	if e != nil {
		return out, e
	}
	for _, r := range rules {
		scope := "default"
		if r.Collection != nil {
			scope = *r.Collection
		}
		for _, version := range []struct {
			name string
			set  *model.RuleSet
		}{{"draft", &r.Rules}, {"live", r.LiveRules}} {
			if version.set == nil {
				continue
			}
			s := version.set
			if uses(s.Read) || uses(s.Write) || uses(s.List) || uses(s.Create) || uses(s.Update) || uses(s.Delete) {
				out.RoleSources = append(out.RoleSources, "rules:"+scope+":"+version.name)
			}
		}
	}
	policyRows, e := tx.QueryContext(ctx, `SELECT name,expression FROM project_policies WHERE project_id=$1 ORDER BY name`, p)
	if e != nil {
		return out, e
	}
	for policyRows.Next() {
		var name string
		var raw []byte
		if e = policyRows.Scan(&name, &raw); e != nil {
			policyRows.Close()
			return out, e
		}
		var v any
		if e = json.Unmarshal(raw, &v); e != nil {
			policyRows.Close()
			return out, e
		}
		if uses(v) {
			out.RoleSources = append(out.RoleSources, "policy:"+name)
		}
	}
	e = policyRows.Err()
	policyRows.Close()
	sort.Strings(out.RoleSources)
	return out, e
}

func (a *Adapter) readCollection(ctx context.Context, tx *sql.Tx, p uuid.UUID, route string, query url.Values) (any, string, error) {
	if e := a.collectionDependency(); e != nil {
		return nil, "", e
	}
	if e := management.LockProject(ctx, tx, p); e != nil {
		return nil, "", e
	}
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) == 3 && parts[0] == "database" && parts[1] == "collections" {
		if len(query) > 0 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		id, e := uuid.Parse(parts[2])
		if e != nil {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		c, e := a.collectionByID(ctx, tx, p, id)
		if e != nil {
			return nil, "", e
		}
		v, e := a.collectionDTO(ctx, tx, p, c)
		return v, v.Revision, e
	}
	if route != "/database/collections" {
		return nil, "", problem(422, "CAPABILITY_UNSUPPORTED")
	}
	for key, values := range query {
		if len(values) != 1 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		switch key {
		case "path", "parent_id", "state", "limit", "cursor":
		default:
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	limit := 50
	if query.Get("limit") != "" {
		n, e := strconv.Atoi(query.Get("limit"))
		if e != nil || n < 1 || n > 100 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		limit = n
	}
	path := query.Get("path")
	if path != "" {
		if e := validator.ValidateCollectionPath(path); e != nil {
			return nil, "", collectionError(e)
		}
	}
	state := query.Get("state")
	if state != "" && state != "active" && state != "tombstoned" && state != "deleted" {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	parentPath := ""
	if v := query.Get("parent_id"); v != "" {
		id, e := uuid.Parse(v)
		if e != nil {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		c, e := a.collectionByID(ctx, tx, p, id)
		if e != nil {
			return nil, "", e
		}
		parentPath = c.Path
	}
	var rev int64
	if e := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)`, p).Scan(&rev); e != nil {
		return nil, "", e
	}
	filterDigest, e := contentDigest(map[string]any{"path": path, "parent": query.Get("parent_id"), "state": state, "revision": rev, "limit": limit})
	if e != nil {
		return nil, "", e
	}
	kind := "collections:" + filterDigest
	offset, e := a.Collections.Cursor.DecodeResourceCursor(p, kind, query.Get("cursor"))
	if e != nil {
		return nil, "", e
	}
	if offset < 0 || offset > 1000000 {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	rows, e := tx.QueryContext(ctx, `SELECT id FROM db_collections WHERE project_id=$1 AND ($2='' OR path=$2) AND ($3='' OR (left(parent_path,length($3)+1)=$3||'/' AND position('/' IN substring(parent_path FROM length($3)+2))=0)) AND ($4='' OR ($4='deleted' AND is_deleted) OR ($4='tombstoned' AND NOT is_deleted AND managed_tombstone) OR ($4='active' AND NOT is_deleted AND NOT managed_tombstone)) ORDER BY id LIMIT $5 OFFSET $6`, p, path, parentPath, state, limit+1, offset)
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
		next = a.Collections.Cursor.EncodeResourceCursor(p, kind, offset+int64(limit))
	}
	items := []collectionView{}
	for _, id := range ids {
		c, e := a.collectionByID(ctx, tx, p, id)
		if e != nil {
			return nil, "", e
		}
		v, e := a.collectionDTO(ctx, tx, p, c)
		if e != nil {
			return nil, "", e
		}
		items = append(items, v)
	}
	version := strconv.FormatInt(rev, 10)
	return map[string]any{"items": items, "next_cursor": next, "project_revision": version}, version, nil
}

// Validation invokes the same Core provisioning path under a savepoint, then
// rolls all writes back. It is not deployment authority or a duplicate validator.
func (a *Adapter) validateCollection(ctx context.Context, tx *sql.Tx, p uuid.UUID, raw json.RawMessage) (management.Validation, error) {
	out := management.Validation{Errors: []management.Diagnostic{}, Warnings: []management.Diagnostic{}, Dependencies: []string{}}
	if e := a.collectionDependency(); e != nil {
		return out, e
	}
	if e := management.LockProject(ctx, tx, p); e != nil {
		return out, e
	}
	var rev int64
	if e := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)`, p).Scan(&rev); e != nil {
		return out, e
	}
	out.ProjectRevision = strconv.FormatInt(rev, 10)
	spec, parent, e := a.normalizeCollection(ctx, tx, p, raw)
	if e == nil {
		if _, existing := a.Collections.Repository.GetManagedTx(ctx, tx, p, spec.Path); existing == nil {
			e = problem(409, "COLLECTION_EXISTS")
		} else if !errors.Is(existing, dbErrors.ErrCollectionNotFound) {
			e = collectionError(existing)
		}
	}
	if e == nil {
		if _, e = tx.ExecContext(ctx, "SAVEPOINT management_collection_validation"); e != nil {
			return out, e
		}
		actor := uuid.Nil
		if subject, ok := management.ActorFromContext(ctx); ok && subject.ProjectID == p {
			actor = subject.ActorID
		}
		_, previewErr := a.provisionCollection(ctx, tx, p, spec, parent, actor)
		if _, e = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT management_collection_validation"); e != nil {
			return out, e
		}
		if _, e = tx.ExecContext(ctx, "RELEASE SAVEPOINT management_collection_validation"); e != nil {
			return out, e
		}
		e = collectionError(previewErr)
	}
	if e != nil {
		code := "VALIDATION_FAILED"
		var f *management.Fault
		if errors.As(e, &f) {
			code = f.Code
		}
		out.Errors = append(out.Errors, management.Diagnostic{Path: "/", Code: code})
		return out, nil
	}
	out.Valid = true
	out.Normalized = spec
	out.Digest, e = contentDigest(spec)
	if spec.ParentID != nil {
		out.Dependencies = append(out.Dependencies, "collection:"+spec.ParentID.String())
	}
	return out, e
}

// collectionImpact supplies the coordinator's authoritative preview. It contains
// metadata/counts only, never document values; mutation remains in Core services.
func (a *Adapter) collectionImpact(ctx context.Context, tx *sql.Tx, p uuid.UUID, c management.Command) (map[string]any, error) {
	if e := a.collectionDependency(); e != nil {
		return nil, e
	}
	if c.Route == "/database/collections" && c.Method == "POST" {
		s, _, e := a.normalizeCollection(ctx, tx, p, c.Spec)
		if e != nil {
			return nil, e
		}
		if s.AdoptRuleHeadRevision != nil {
			return map[string]any{"operation": "adopt_legacy_rule_metadata", "path": s.Path, "expected_rule_head_revision": *s.AdoptRuleHeadRevision, "existing_rules_preserved": true, "deny_live_initialization": false, "confirmation_names": []string{s.Path}, "affected_collections": []any{}, "documents_deleted": false}, nil
		}
		return map[string]any{"operation": "provision", "path": s.Path, "deny_live_initialization": true, "confirmation_names": []string{}, "affected_collections": []any{}, "documents_deleted": false}, nil
	}
	parts := strings.Split(strings.Trim(c.Route, "/"), "/")
	if len(parts) < 3 {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	id, e := uuid.Parse(parts[2])
	if e != nil {
		return nil, problem(400, "VALIDATION_FAILED")
	}
	target, e := a.collectionByID(ctx, tx, p, id)
	if e != nil {
		return nil, e
	}
	rows, e := tx.QueryContext(ctx, `SELECT path FROM db_collections WHERE project_id=$1 AND (path=$2 OR left(path,length($2)+1)=$2||'/') ORDER BY path`, p, target.Path)
	if e != nil {
		return nil, e
	}
	paths := []string{}
	for rows.Next() {
		var path string
		if e = rows.Scan(&path); e != nil {
			rows.Close()
			return nil, e
		}
		paths = append(paths, path)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	affected := []collectionView{}
	for _, path := range paths {
		v, e := a.Collections.Repository.GetManagedTx(ctx, tx, p, path)
		if e != nil {
			return nil, collectionError(e)
		}
		dto, e := a.collectionDTO(ctx, tx, p, v)
		if e != nil {
			return nil, e
		}
		affected = append(affected, dto)
	}
	var documents int64
	if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM db_documents WHERE project_id=$1 AND (collection=$2 OR left(collection,length($2)+1)=$2||'/')`, p, target.Path).Scan(&documents); e != nil {
		return nil, e
	}
	operation := "soft_delete"
	confirm := []string{target.Name}
	if len(parts) == 4 && parts[3] == "restore" {
		operation = "restore_deny_live"
		confirm = []string{}
	}
	return map[string]any{"operation": operation, "target": target.ID, "affected_collections": affected, "retained_documents": documents, "documents_deleted": false, "confirmation_names": confirm, "ttl_automatically_reactivated": false, "recovery_limits": []string{"restore installs deny-live rules; it does not restore purged documents or enable access"}}, nil
}
