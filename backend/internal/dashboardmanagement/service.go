package dashboardmanagement

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
)

type OwnerSession struct {
	ProjectID, OwnerID uuid.UUID
	SessionVersion     int64
}
type CreateRequest struct {
	Kind                     Kind
	Command                  *management.Command
	BaseRevision             string
	PriorRecoveryOperationID *uuid.UUID
	IdempotencyKey           uuid.UUID
}

// View deliberately contains no credential or internal grant identity.
type View struct {
	ID        uuid.UUID             `json:"id"`
	Kind      Kind                  `json:"kind"`
	State     State                 `json:"state"`
	ExpiresAt time.Time             `json:"expires_at"`
	Plan      *PlanView             `json:"plan,omitempty"`
	Approval  *ApprovalView         `json:"approval,omitempty"`
	Operation *management.Operation `json:"operation,omitempty"`
}

// PlanView omits the internal grant and intent markers entirely.
type PlanView struct {
	ID                  uuid.UUID            `json:"id"`
	ProjectID           uuid.UUID            `json:"project_id"`
	Digest              string               `json:"digest"`
	BaseRevision        string               `json:"base_revision"`
	Commands            []management.Command `json:"commands"`
	Impact              map[string]any       `json:"impact"`
	ExpiresAt           time.Time            `json:"expires_at"`
	Status              string               `json:"status"`
	RecoveryOperationID *uuid.UUID           `json:"recovery_operation_id,omitempty"`
}

// coordinatorPort permits deterministic lost-response tests while production
// construction still requires the canonical coordinator implementation.
type coordinatorPort interface {
	Plan(context.Context, management.Actor, management.PlanInput, string) (*management.Plan, error)
	GetPlan(context.Context, management.Actor, uuid.UUID) (*management.Plan, error)
	GetApproval(context.Context, management.Actor, uuid.UUID) (*management.Approval, error)
	GetOperation(context.Context, management.Actor, uuid.UUID) (*management.Operation, error)
	Apply(context.Context, management.Actor, uuid.UUID, uuid.UUID, uuid.UUID, string, string) (*management.Operation, error)
	Cancel(context.Context, management.Actor, uuid.UUID, string) (*management.Operation, error)
}
type Service struct {
	db          *sql.DB
	auth        *managementauth.Service
	coordinator coordinatorPort
}

func NewService(db *sql.DB, auth *managementauth.Service, coordinator *management.Service) (*Service, error) {
	if db == nil || auth == nil || coordinator == nil {
		return nil, errors.New("dashboard management dependencies required")
	}
	return &Service{db, auth, coordinator}, nil
}
func denied() error {
	return &management.Fault{Status: 403, Code: "DASHBOARD_INTENT_BINDING_INVALID", Message: "DASHBOARD_INTENT_BINDING_INVALID"}
}
func conflict() error {
	return &management.Fault{Status: 409, Code: "DASHBOARD_INTENT_CONFLICT", Message: "DASHBOARD_INTENT_CONFLICT"}
}
func revision(s string) (int64, error) {
	n, e := strconv.ParseInt(s, 10, 64)
	if e != nil || n < 0 || strconv.FormatInt(n, 10) != s {
		return 0, denied()
	}
	return n, nil
}
func encode(v any) ([]byte, string, error) {
	b, e := json.Marshal(v)
	if e != nil {
		return nil, "", e
	}
	var x any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if e = d.Decode(&x); e != nil {
		return nil, "", e
	}
	b, e = json.Marshal(x)
	h := sha256.Sum256(b)
	return b, hex.EncodeToString(h[:]), e
}
func scopesFor(commands []management.Command) []string {
	out := []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "operations.cancel"}
	for _, c := range commands {
		out = append(out, c.RequiredScopes...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
func normalizeRequest(r CreateRequest) (management.PlanInput, error) {
	if _, e := revision(r.BaseRevision); e != nil {
		return management.PlanInput{}, e
	}
	in := management.PlanInput{BaseRevision: r.BaseRevision}
	if r.Kind == KindIndexRecover {
		if r.Command != nil || r.PriorRecoveryOperationID == nil || *r.PriorRecoveryOperationID == uuid.Nil {
			return in, denied()
		}
		id := *r.PriorRecoveryOperationID
		in.RecoveryOperationID = &id
		return in, nil
	}
	if r.Command == nil || r.PriorRecoveryOperationID != nil {
		return in, denied()
	}
	c, e := management.NormalizeDashboardIntentCommand(*r.Command)
	if e != nil {
		return in, e
	}
	if len(c.Dependencies) > 0 {
		return in, denied()
	}
	valid := false
	switch r.Kind {
	case KindIndexCreate:
		valid = c.Method == "POST" && c.Route == "/database/indexes"
	case KindIndexRebuild:
		valid = c.Method == "POST" && strings.HasSuffix(c.Route, "/rebuild")
	case KindIndexDelete:
		valid = c.Method == "DELETE"
	case KindIndexTTL:
		valid = c.Method == "PATCH" && strings.HasSuffix(c.Route, "/ttl")
	}
	if !valid {
		return in, denied()
	}
	in.Commands = []management.Command{c}
	return in, nil
}

const columns = `id,project_id,owner_id,session_version,grant_id,kind,request,request_digest,base_revision,create_idempotency_key,apply_idempotency_key,state,plan_id,operation_id,prior_recovery_operation_id,expires_at,created_at,updated_at,revoked_at`

func load(ctx context.Context, tx *sql.Tx, id uuid.UUID, lock bool) (Intent, error) {
	var i Intent
	q := `SELECT ` + columns + ` FROM management_dashboard_intents WHERE id=$1`
	if lock {
		q += ` FOR UPDATE`
	}
	e := tx.QueryRowContext(ctx, q, id).Scan(&i.ID, &i.ProjectID, &i.OwnerID, &i.SessionVersion, &i.GrantID, &i.Kind, &i.Request, &i.RequestDigest, &i.BaseRevision, &i.CreateIdempotencyKey, &i.ApplyIdempotencyKey, &i.State, &i.PlanID, &i.OperationID, &i.PriorRecoveryOperationID, &i.ExpiresAt, &i.CreatedAt, &i.UpdatedAt, &i.RevokedAt)
	return i, e
}
func (s *Service) begin(ctx context.Context) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
}
func identity(i Intent, o OwnerSession) bool {
	return i.ProjectID == o.ProjectID && i.OwnerID == o.OwnerID && i.SessionVersion == o.SessionVersion
}
func actor(i Intent, g managementauth.Grant) management.Actor {
	expiry := i.ExpiresAt
	if g.ExpiresAt.Before(expiry) {
		expiry = g.ExpiresAt
	}
	id := i.ID
	return management.Actor{DashboardIntentID: &id, GrantID: g.ID, ProjectID: i.ProjectID, ActorID: i.OwnerID, Scopes: slices.Clone(g.Scopes), ExpiresAt: expiry}
}
func (s *Service) owned(ctx context.Context, o OwnerSession, id uuid.UUID) (Intent, management.Actor, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return Intent{}, management.Actor{}, e
	}
	defer tx.Rollback()
	i, e := load(ctx, tx, id, false)
	if e != nil {
		return i, management.Actor{}, e
	}
	if !identity(i, o) {
		return i, management.Actor{}, denied()
	}
	i, a, e := s.fence(ctx, tx, i, nil)
	return i, a, e
}

// Create can resume an inert planning intent. An uncertain coordinator response
// never revokes or marks it failed: durable links are re-read first.
func (s *Service) Create(ctx context.Context, o OwnerSession, r CreateRequest, rid string) (*View, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if r.IdempotencyKey == uuid.Nil {
		return nil, denied()
	}
	in, e := normalizeRequest(r)
	if e != nil {
		return nil, e
	}
	raw, hash, e := encode(in)
	if e != nil {
		return nil, e
	}
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = s.auth.ValidateDashboardOwnerTx(ctx, tx, o.ProjectID, o.OwnerID, o.SessionVersion); e != nil {
		return nil, e
	}
	var id uuid.UUID
	e = tx.QueryRowContext(ctx, `SELECT id FROM management_dashboard_intents WHERE project_id=$1 AND owner_id=$2 AND create_idempotency_key=$3`, o.ProjectID, o.OwnerID, r.IdempotencyKey).Scan(&id)
	if e == nil {
		i, er := load(ctx, tx, id, false)
		if er != nil {
			return nil, er
		}
		if !identity(i, o) || i.Kind != r.Kind || i.RequestDigest != hash {
			return nil, conflict()
		}
	} else if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	} else {
		id = uuid.New()
		cs := in.Commands
		if in.RecoveryOperationID != nil {
			cs, e = s.priorCommands(ctx, tx, o.ProjectID, o.OwnerID, *in.RecoveryOperationID, map[uuid.UUID]bool{})
			if e != nil {
				return nil, e
			}
		}
		scopes := scopesFor(cs)
		if in.RecoveryOperationID != nil {
			scopes = append(scopes, "indexes.write", "resources.delete")
			slices.Sort(scopes)
			scopes = slices.Compact(scopes)
		}
		g, er := s.auth.IssueDashboardIntentGrantTx(ctx, tx, managementauth.DashboardIntentGrantRequest{ProjectID: o.ProjectID, ActorID: o.OwnerID, DashboardIntentID: id, SessionVersion: o.SessionVersion, Scopes: scopes}, rid)
		if er != nil {
			return nil, er
		}
		base, _ := revision(in.BaseRevision)
		_, e = tx.ExecContext(ctx, `INSERT INTO management_dashboard_intents(id,project_id,owner_id,session_version,grant_id,kind,request,request_digest,base_revision,create_idempotency_key,apply_idempotency_key,prior_recovery_operation_id,expires_at,created_at)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`, id, o.ProjectID, o.OwnerID, o.SessionVersion, g.ID, r.Kind, raw, hash, base, r.IdempotencyKey, uuid.New(), in.RecoveryOperationID, g.ExpiresAt, g.CreatedAt)
		if e != nil {
			return nil, e
		}
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	i, a, e := s.owned(ctx, o, id)
	if e != nil {
		return nil, e
	}
	if i.PlanID == nil {
		_, planErr := s.coordinator.Plan(ctx, a, in, rid)
		v, readErr := s.Get(ctx, o, id)
		if readErr == nil && v.Plan != nil {
			return v, nil
		}
		if planErr != nil {
			return nil, planErr
		}
		return v, readErr
	}
	return s.Get(ctx, o, id)
}
func (s *Service) Get(ctx context.Context, o OwnerSession, id uuid.UUID) (*View, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	i, a, e := s.owned(ctx, o, id)
	if e != nil {
		return nil, e
	}
	v := &View{ID: i.ID, Kind: i.Kind, State: i.State, ExpiresAt: a.ExpiresAt}
	if i.PlanID != nil {
		p, err := s.coordinator.GetPlan(ctx, a, *i.PlanID)
		if err != nil {
			return nil, err
		}
		v.Plan = &PlanView{p.ID, p.ProjectID, p.Digest, p.BaseRevision, p.Commands, p.Impact, p.ExpiresAt, p.Status, p.RecoveryOperationID}
		approval, err := s.coordinator.GetApproval(ctx, a, p.ID)
		if err != nil && !errors.Is(err, management.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			v.Approval = safeApproval(approval)
		}
	}
	if i.OperationID != nil {
		v.Operation, e = s.coordinator.GetOperation(ctx, a, *i.OperationID)
		if e != nil {
			return nil, e
		}
	}
	return v, nil
}
func (s *Service) Apply(ctx context.Context, o OwnerSession, id, approval uuid.UUID, digest, rid string) (*View, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	i, a, e := s.owned(ctx, o, id)
	if e != nil {
		return nil, e
	}
	if i.PlanID == nil {
		return nil, conflict()
	}
	p, e := s.coordinator.GetPlan(ctx, a, *i.PlanID)
	if e != nil {
		return nil, e
	}
	if p.Digest != digest {
		return nil, conflict()
	}
	_, applyErr := s.coordinator.Apply(ctx, a, *i.PlanID, approval, i.ApplyIdempotencyKey, strconv.FormatInt(i.BaseRevision, 10), rid)
	v, readErr := s.Get(ctx, o, id)
	if readErr == nil && v.Operation != nil {
		return v, nil
	}
	if applyErr != nil {
		return nil, applyErr
	}
	return v, readErr
}
func (s *Service) Cancel(ctx context.Context, o OwnerSession, id uuid.UUID, rid string) (*View, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	i, a, e := s.owned(ctx, o, id)
	if e != nil {
		return nil, e
	}
	if i.OperationID == nil {
		return nil, conflict()
	}
	_, cancelErr := s.coordinator.Cancel(ctx, a, *i.OperationID, rid)
	if cancelErr != nil {
		return nil, cancelErr
	}
	return s.Get(ctx, o, id)
}
