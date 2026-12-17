package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/model"
)

// RulesRepository is retained for existing consumers and lightweight fixtures.
type RulesRepository interface {
	Upsert(context.Context, uuid.UUID, *string, model.RuleSet) (*model.Rules, error)
	Get(context.Context, uuid.UUID, *string) (*model.Rules, error)
	ListAll(context.Context, uuid.UUID) ([]*model.Rules, error)
	Deploy(context.Context, uuid.UUID, *string, string) error
	Delete(context.Context, uuid.UUID, string) error
}

// TransactionalRulesRepository provides one authoritative SQL implementation to
// dashboard and management. Tx callers must validate through RulesService; SQL
// methods handle scoping/CAS/history, not expression authorization.
type TransactionalRulesRepository interface {
	RulesRepository
	InProjectTx(context.Context, uuid.UUID, func(*sql.Tx) error) error
	GetLive(context.Context, uuid.UUID, *string) (*model.Rules, error)
	GetTx(context.Context, *sql.Tx, uuid.UUID, *string) (*model.Rules, error)
	GetHeadTx(context.Context, *sql.Tx, uuid.UUID, *string) (*model.Rules, error)
	ListAllTx(context.Context, *sql.Tx, uuid.UUID) ([]*model.Rules, error)
	UpsertTx(context.Context, *sql.Tx, uuid.UUID, *string, model.RuleSet, *int64, string) (*model.Rules, error)
	DeployTx(context.Context, *sql.Tx, uuid.UUID, *string, *int64, int, string) error
	DeleteTx(context.Context, *sql.Tx, uuid.UUID, string, *int64, string) error
	HistoryTx(context.Context, *sql.Tx, uuid.UUID, *string, int, int) ([]model.RuleRevision, error)
	RevisionTx(context.Context, *sql.Tx, uuid.UUID, *string, int) (*model.RuleRevision, error)
	RollbackTx(context.Context, *sql.Tx, uuid.UUID, *string, int, *int64, string) (*model.Rules, error)
}

type rulesRepository struct{ db *database.DB }

func NewRulesRepository(db *database.DB) RulesRepository { return &rulesRepository{db: db} }

// LockRuleProject is shared with policy/configuration writers. All graph writers
// acquire this before management project-head and rule resource locks.
func LockRuleProject(ctx context.Context, tx *sql.Tx, projectID uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "superso:project-graph:"+projectID.String())
	return err
}
func (r *rulesRepository) InProjectTx(ctx context.Context, projectID uuid.UUID, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = LockRuleProject(ctx, tx, projectID); err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func ruleScope(collection *string) string {
	if collection == nil {
		return ""
	}
	return *collection
}

const ruleColumns = `id,project_id,collection,rules,version,is_deployed,deployed_at,deployed_by,created_at,updated_at,head_revision,live_revision,live_rules,is_deleted`

type ruleScanner interface{ Scan(...interface{}) error }

func scanRules(row ruleScanner, projectID uuid.UUID, collection *string) (*model.Rules, error) {
	out := &model.Rules{}
	var col, actor sql.NullString
	var deployed sql.NullTime
	var live sql.NullInt64
	var raw, liveRaw []byte
	err := row.Scan(&out.ID, &out.ProjectID, &col, &raw, &out.Version, &out.IsDeployed, &deployed, &actor, &out.CreatedAt, &out.UpdatedAt, &out.HeadRevision, &live, &liveRaw, &out.IsDeleted)
	if errors.Is(err, sql.ErrNoRows) {
		return &model.Rules{ProjectID: projectID, Collection: collection, Rules: model.DefaultRuleSet}, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &out.Rules); err != nil {
		return nil, err
	}
	if col.Valid {
		out.Collection = &col.String
	}
	if deployed.Valid {
		out.DeployedAt = &deployed.Time
	}
	if actor.Valid {
		out.DeployedBy = &actor.String
	}
	if live.Valid {
		v := int(live.Int64)
		out.LiveRevision = &v
	}
	if len(liveRaw) > 0 {
		var rules model.RuleSet
		if err = json.Unmarshal(liveRaw, &rules); err != nil {
			return nil, err
		}
		out.LiveRules = &rules
	}
	// Legacy direct SQL fixtures/operators that explicitly deploy the current row
	// retain their behavior. New writes below always maintain both live columns.
	if out.IsDeployed {
		v := out.Version
		out.LiveRevision = &v
		rs := out.Rules
		out.LiveRules = &rs
	}
	return out, nil
}
func (r *rulesRepository) Get(ctx context.Context, p uuid.UUID, c *string) (*model.Rules, error) {
	return scanRules(r.db.QueryRowContext(ctx, `SELECT `+ruleColumns+` FROM db_rules WHERE project_id=$1 AND scope_key=$2 AND is_deleted=FALSE`, p, ruleScope(c)), p, c)
}
func (r *rulesRepository) GetTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string) (*model.Rules, error) {
	return scanRules(tx.QueryRowContext(ctx, `SELECT `+ruleColumns+` FROM db_rules WHERE project_id=$1 AND scope_key=$2 AND is_deleted=FALSE`, p, ruleScope(c)), p, c)
}

// GetHeadTx includes tombstones for safe initialization and explicit recovery.
func (r *rulesRepository) GetHeadTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string) (*model.Rules, error) {
	return scanRules(tx.QueryRowContext(ctx, `SELECT `+ruleColumns+` FROM db_rules WHERE project_id=$1 AND scope_key=$2`, p, ruleScope(c)), p, c)
}
func (r *rulesRepository) GetLive(ctx context.Context, p uuid.UUID, c *string) (*model.Rules, error) {
	out, err := r.Get(ctx, p, c)
	if err != nil {
		return nil, err
	}
	out.IsDeployed = out.LiveRevision != nil && out.LiveRules != nil
	if out.IsDeployed {
		out.Rules = *out.LiveRules
	} else {
		out.Rules = model.DefaultRuleSet
	}
	return out, nil
}
func listRules(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
}, p uuid.UUID) ([]*model.Rules, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+ruleColumns+` FROM db_rules WHERE project_id=$1 AND is_deleted=FALSE ORDER BY collection ASC NULLS FIRST`, p)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Rules{}
	for rows.Next() {
		v, e := scanRules(rows, p, nil)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *rulesRepository) ListAll(ctx context.Context, p uuid.UUID) ([]*model.Rules, error) {
	return listRules(ctx, r.db, p)
}
func (r *rulesRepository) ListAllTx(ctx context.Context, tx *sql.Tx, p uuid.UUID) ([]*model.Rules, error) {
	return listRules(ctx, tx, p)
}

func (r *rulesRepository) lockedHead(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, expected *int64) (*model.Rules, error) {
	if c != nil && *c == "" {
		return nil, fmt.Errorf("empty collection scope")
	}
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	h, err := scanRules(tx.QueryRowContext(ctx, `SELECT `+ruleColumns+` FROM db_rules WHERE project_id=$1 AND scope_key=$2 FOR UPDATE`, p, ruleScope(c)), p, c)
	if err != nil {
		return nil, err
	}
	if expected != nil && h.HeadRevision != *expected {
		return nil, model.ErrRuleVersionConflict
	}
	return h, nil
}
func ruleActor(actor string) string {
	if actor == "" {
		return "legacy:unknown"
	}
	return actor
}
func ruleEvent(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, head int64, revision *int, event, actor string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO db_rule_events(project_id,scope_key,head_revision,revision,event,actor_id) VALUES($1,$2,$3,$4,$5,$6)`, p, ruleScope(c), head, revision, event, ruleActor(actor))
	return err
}
func (r *rulesRepository) UpsertTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, rules model.RuleSet, expected *int64, actor string) (*model.Rules, error) {
	return r.saveTx(ctx, tx, p, c, rules, expected, actor, "save")
}
func (r *rulesRepository) saveTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, rules model.RuleSet, expected *int64, actor, source string) (*model.Rules, error) {
	h, err := r.lockedHead(ctx, tx, p, c, expected)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(rules)
	if err != nil {
		return nil, err
	}
	version := h.Version + 1
	head := h.HeadRevision + 1
	if h.Version == 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO db_rules(id,project_id,collection,rules,version,is_deployed,head_revision) VALUES($1,$2,$3,$4,$5,FALSE,$6)`, uuid.New(), p, c, raw, version, head)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE db_rules SET live_rules=CASE WHEN is_deployed THEN rules ELSE live_rules END,live_revision=CASE WHEN is_deployed THEN version ELSE live_revision END,rules=$3,version=$4,is_deployed=FALSE,head_revision=$5,is_deleted=FALSE,updated_at=NOW() WHERE project_id=$1 AND scope_key=$2`, p, ruleScope(c), raw, version, head)
	}
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO db_rule_revisions(project_id,scope_key,revision,rules,actor_id,source) VALUES($1,$2,$3,$4,$5,$6)`, p, ruleScope(c), version, raw, ruleActor(actor), source)
	if err != nil {
		return nil, err
	}
	if err = ruleEvent(ctx, tx, p, c, head, &version, source, actor); err != nil {
		return nil, err
	}
	return r.GetTx(ctx, tx, p, c)
}
func (r *rulesRepository) DeployTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, expected *int64, draftVersion int, actor string) error {
	h, err := r.lockedHead(ctx, tx, p, c, expected)
	if err != nil {
		return err
	}
	if h.Version == 0 || h.IsDeleted {
		return model.ErrRuleNotFound
	}
	if draftVersion != 0 && draftVersion != h.Version {
		return model.ErrRuleVersionConflict
	}
	_, err = tx.ExecContext(ctx, `UPDATE db_rules SET live_rules=rules,live_revision=version,is_deployed=TRUE,deployed_at=NOW(),deployed_by=$3,head_revision=head_revision+1,updated_at=NOW() WHERE project_id=$1 AND scope_key=$2`, p, ruleScope(c), ruleActor(actor))
	if err != nil {
		return err
	}
	if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
		return err
	}
	return ruleEvent(ctx, tx, p, c, h.HeadRevision+1, &h.Version, "deploy", actor)
}
func (r *rulesRepository) DeleteTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, collection string, expected *int64, actor string) error {
	if collection == "" {
		return model.ErrDefaultRuleRequired
	}
	c := &collection
	h, err := r.lockedHead(ctx, tx, p, c, expected)
	if err != nil {
		return err
	}
	if h.Version == 0 || h.IsDeleted {
		return model.ErrRuleNotFound
	}
	_, err = tx.ExecContext(ctx, `UPDATE db_rules SET is_deleted=TRUE,is_deployed=FALSE,live_rules=NULL,live_revision=NULL,head_revision=head_revision+1,updated_at=NOW() WHERE project_id=$1 AND scope_key=$2`, p, collection)
	if err != nil {
		return err
	}
	if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
		return err
	}
	return ruleEvent(ctx, tx, p, c, h.HeadRevision+1, nil, "delete", actor)
}
func (r *rulesRepository) RevisionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, version int) (*model.RuleRevision, error) {
	out := &model.RuleRevision{}
	var raw []byte
	err := tx.QueryRowContext(ctx, `SELECT project_id,scope_key,revision,rules,actor_id,source,created_at FROM db_rule_revisions WHERE project_id=$1 AND scope_key=$2 AND revision=$3`, p, ruleScope(c), version).Scan(&out.ProjectID, &out.ScopeKey, &out.Revision, &raw, &out.ActorID, &out.Source, &out.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrRuleNotFound
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(raw, &out.Rules)
	return out, err
}
func (r *rulesRepository) HistoryTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, before, limit int) ([]model.RuleRevision, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := tx.QueryContext(ctx, `SELECT project_id,scope_key,revision,rules,actor_id,source,created_at FROM db_rule_revisions WHERE project_id=$1 AND scope_key=$2 AND ($3=0 OR revision<$3) ORDER BY revision DESC LIMIT $4`, p, ruleScope(c), before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.RuleRevision{}
	for rows.Next() {
		var v model.RuleRevision
		var raw []byte
		if err = rows.Scan(&v.ProjectID, &v.ScopeKey, &v.Revision, &raw, &v.ActorID, &v.Source, &v.CreatedAt); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &v.Rules); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *rulesRepository) RollbackTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, c *string, version int, expected *int64, actor string) (*model.Rules, error) {
	v, err := r.RevisionTx(ctx, tx, p, c, version)
	if err != nil {
		return nil, err
	}
	return r.saveTx(ctx, tx, p, c, v.Rules, expected, actor, "rollback")
}
func (r *rulesRepository) Upsert(ctx context.Context, p uuid.UUID, c *string, rules model.RuleSet) (out *model.Rules, err error) {
	err = r.InProjectTx(ctx, p, func(tx *sql.Tx) error { var e error; out, e = r.UpsertTx(ctx, tx, p, c, rules, nil, ""); return e })
	return
}
func (r *rulesRepository) Deploy(ctx context.Context, p uuid.UUID, c *string, actor string) error {
	return r.InProjectTx(ctx, p, func(tx *sql.Tx) error { return r.DeployTx(ctx, tx, p, c, nil, 0, actor) })
}
func (r *rulesRepository) Delete(ctx context.Context, p uuid.UUID, c string) error {
	return r.InProjectTx(ctx, p, func(tx *sql.Tx) error { return r.DeleteTx(ctx, tx, p, c, nil, "") })
}
