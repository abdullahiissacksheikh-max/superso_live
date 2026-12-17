package control

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	retentionPlanMaxRows  = 100
	retentionPlanMaxBytes = 128 << 10
)

// These types are internal service metadata, not an HTTP/SDK contract or an
// erasure credential. In particular, there is no deletion-eligibility result.
type RetentionProtection string
type RetentionKnownReason string
type RetentionUnknownCheck string

const (
	RetentionProtected            RetentionProtection   = "protected"
	RetentionUnknown              RetentionProtection   = "unknown"
	RetentionSuccessfulWindow     RetentionKnownReason  = "successful_version_window"
	RetentionActiveDeployment     RetentionKnownReason  = "active_deployment"
	RetentionPendingDeployment    RetentionKnownReason  = "preparing_or_ready_deployment"
	RetentionNonterminalExecution RetentionKnownReason  = "nonterminal_execution"
	RetentionReferencePartial     RetentionUnknownCheck = "reference_graph_partial"
	RetentionEpochUnverified      RetentionUnknownCheck = "unreference_epoch_unverified"
	RetentionSettlementUnchecked  RetentionUnknownCheck = "physical_settlement_not_checked"
)

type RetentionPlanStamp struct {
	ProjectID              uuid.UUID `json:"project_id"`
	Environment            string    `json:"environment"`
	FunctionID             uuid.UUID `json:"function_id"`
	OperationID            uuid.UUID `json:"operation_id"`
	Generation             int64     `json:"generation"`
	PolicyEpoch            int64     `json:"policy_epoch"`
	EffectivePolicySHA256  string    `json:"effective_policy_sha256"`
	VersionHeadNumber      int64     `json:"version_head_number"`
	SuccessfulWindowSHA256 string    `json:"successful_window_sha256"`
}

type RetentionPlanOptions struct {
	Limit               int
	BeforeVersionNumber int64
	ExpectedStamp       *RetentionPlanStamp
}

type RetentionVersionInspection struct {
	VersionID            uuid.UUID               `json:"version_id"`
	BuildID              uuid.UUID               `json:"build_id"`
	ArtifactObjectID     uuid.UUID               `json:"artifact_object_id"`
	Number               int64                   `json:"number"`
	BuildSuccessMetadata bool                    `json:"build_success_metadata"`
	StoredUnreferencedAt *time.Time              `json:"stored_unreferenced_at,omitempty"`
	Protection           RetentionProtection     `json:"protection"`
	KnownReasons         []RetentionKnownReason  `json:"known_reasons"`
	UnknownChecks        []RetentionUnknownCheck `json:"unknown_checks"`
}

type RetentionPlan struct {
	ProjectID                     uuid.UUID                    `json:"project_id"`
	Environment                   string                       `json:"environment"`
	FunctionID                    uuid.UUID                    `json:"function_id"`
	OperationID                   uuid.UUID                    `json:"operation_id"`
	OperationState                string                       `json:"operation_state"`
	ObservedAt                    time.Time                    `json:"observed_at"`
	EffectivePolicy               Retention                    `json:"effective_policy"`
	Stamp                         RetentionPlanStamp           `json:"stamp"`
	ProtectedSuccessfulVersionIDs []uuid.UUID                  `json:"protected_successful_version_ids"`
	Versions                      []RetentionVersionInspection `json:"versions"`
	HasMore                       bool                         `json:"has_more"`
	NextBeforeVersionNumber       *int64                       `json:"next_before_version_number,omitempty"`
	ReferenceEvaluation           string                       `json:"reference_evaluation"`
	AgeEvaluation                 string                       `json:"age_evaluation"`
}

func retentionPlanSHA(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", ErrUnavailable
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:]), nil
}

func retentionPlanHex(value string) bool {
	if len(value) != 64 || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func validRetentionPlanOptions(o RetentionPlanOptions) bool {
	if o.Limit < 1 || o.Limit > retentionPlanMaxRows || o.BeforeVersionNumber < 0 {
		return false
	}
	if o.BeforeVersionNumber == 0 {
		return o.ExpectedStamp == nil
	}
	if o.ExpectedStamp == nil {
		return false
	}
	e := o.ExpectedStamp
	return e.ProjectID != uuid.Nil && e.FunctionID != uuid.Nil && e.OperationID != uuid.Nil &&
		(e.Environment == "development" || e.Environment == "production") && e.Generation >= 0 && e.PolicyEpoch >= 0 &&
		e.VersionHeadNumber >= o.BeforeVersionNumber && retentionPlanHex(e.EffectivePolicySHA256) && retentionPlanHex(e.SuccessfulWindowSHA256)
}

type retentionWindowEntry struct {
	VersionID  uuid.UUID `json:"version_id"`
	Number     int64     `json:"number"`
	BuildID    uuid.UUID `json:"build_id"`
	BuildState string    `json:"build_state"`
}

func retentionSuccessfulWindow(ctx context.Context, tx *sql.Tx, p Principal, env string, fid uuid.UUID, count int) ([]retentionWindowEntry, error) {
	if count < 2 || count > 20 {
		return nil, ErrUnavailable
	}
	// Every page validates native version ancestry independently of both its
	// keyset and the successful-window filter. EXISTS returns one bounded boolean;
	// the enclosing transaction deadline also bounds a large-history scan. This
	// is only native ancestry validation, not complete reachability authority.
	var invalidAncestry bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM functions_versions v
 LEFT JOIN functions_builds b ON b.id=v.build_id AND b.project_id=v.project_id AND b.environment=v.environment AND b.function_id=v.function_id AND b.runtime_id=v.runtime_id
 LEFT JOIN functions_objects o ON o.id=v.object_id AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact'
 WHERE v.project_id=$1 AND v.environment=$2 AND v.function_id=$3 AND (b.id IS NULL OR o.id IS NULL)
 LIMIT 1)`, p.ProjectID, env, fid).Scan(&invalidAncestry); err != nil || invalidAncestry {
		return nil, ErrUnavailable
	}
	// Revoked runtimes do not erase successful historical commits. Only scoped
	// native build-success metadata is counted; this is not attestation validation.
	rows, err := tx.QueryContext(ctx, `SELECT v.id,v.number,v.build_id,b.state,o.id IS NOT NULL
 FROM functions_versions v
 JOIN functions_builds b ON b.id=v.build_id AND b.project_id=v.project_id AND b.environment=v.environment AND b.function_id=v.function_id AND b.runtime_id=v.runtime_id
 LEFT JOIN functions_objects o ON o.id=v.object_id AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact'
 WHERE v.project_id=$1 AND v.environment=$2 AND v.function_id=$3 AND b.state='succeeded'
 ORDER BY v.number DESC LIMIT $4`, p.ProjectID, env, fid, count)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer rows.Close()
	out := make([]retentionWindowEntry, 0, count)
	for rows.Next() {
		var entry retentionWindowEntry
		var ancestry bool
		if rows.Scan(&entry.VersionID, &entry.Number, &entry.BuildID, &entry.BuildState, &ancestry) != nil || !ancestry || entry.VersionID == uuid.Nil || entry.BuildID == uuid.Nil || entry.Number < 1 {
			return nil, ErrUnavailable
		}
		out = append(out, entry)
	}
	if rows.Err() != nil {
		return nil, ErrUnavailable
	}
	return out, nil
}

// PlanRetentionCleanup only observes a pending M31 operation. The writable
// transaction is needed for the existing native row-lock order, not row writes.
// It never claims, completes, erases, settles, prunes, invokes a provider, or
// substitutes this partial graph for the held authoritative reachability work.
func (s *Store) PlanRetentionCleanup(ctx context.Context, p Principal, operation uuid.UUID, o RetentionPlanOptions) (RetentionPlan, error) {
	var empty RetentionPlan
	if s == nil || s.DB == nil || ctx == nil {
		return empty, ErrUnavailable
	}
	if !p.valid() || operation == uuid.Nil {
		return empty, ErrNotFound
	}
	if !validRetentionPlanOptions(o) {
		return empty, ErrInvalid
	}
	var expected *RetentionPlanStamp
	if o.ExpectedStamp != nil {
		copy := *o.ExpectedStamp
		expected = &copy
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return empty, ErrUnavailable
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); err != nil {
		return empty, ErrUnavailable
	}
	env, err := lockedProject(ctx, tx, p, true)
	if err != nil {
		return empty, err
	}
	var fid uuid.UUID
	var kind, state string
	// Discover the resource under the project lock without taking operation first.
	err = tx.QueryRowContext(ctx, `SELECT resource_id,kind,state FROM functions_operations WHERE id=$1 AND project_id=$2 AND environment=$3`, operation, p.ProjectID, env).Scan(&fid, &kind, &state)
	if err == sql.ErrNoRows {
		return empty, ErrNotFound
	}
	if err != nil || fid == uuid.Nil {
		return empty, ErrUnavailable
	}
	if kind != "retention_cleanup" || state != "pending" {
		return empty, ErrConflict
	}
	var generation, epoch int64
	var raw []byte
	var active uuid.NullUUID
	err = tx.QueryRowContext(ctx, `SELECT generation,policy_epoch,
 CASE WHEN octet_length(retention_policy::text)<=512 THEN retention_policy ELSE NULL END,
 active_deployment_id FROM functions_functions
 WHERE id=$1 AND project_id=$2 AND environment=$3 AND state NOT IN ('deleting','deleted') FOR UPDATE`, fid, p.ProjectID, env).Scan(&generation, &epoch, &raw, &active)
	if err == sql.ErrNoRows {
		return empty, ErrNotFound
	}
	if err != nil || generation < 0 || epoch < 0 {
		return empty, ErrUnavailable
	}
	var lockedFunction uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT resource_id,kind,state FROM functions_operations WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, operation, p.ProjectID, env).Scan(&lockedFunction, &kind, &state)
	if err != nil {
		return empty, ErrUnavailable
	}
	if lockedFunction != fid || kind != "retention_cleanup" || state != "pending" {
		return empty, ErrConflict
	}
	policy, err := storedRetention(raw)
	if err != nil {
		return empty, ErrUnavailable
	}
	var observed time.Time
	if tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&observed) != nil {
		return empty, ErrUnavailable
	}
	observed = observed.UTC()
	if observed.Year() < 1 || observed.Year() > 9999 {
		return empty, ErrUnavailable
	}
	var activeVersion uuid.UUID
	if active.Valid {
		err = tx.QueryRowContext(ctx, `SELECT v.id FROM functions_deployments d JOIN functions_versions v
 ON v.id=d.version_id AND v.project_id=d.project_id AND v.environment=d.environment AND v.function_id=d.function_id
 WHERE d.id=$1 AND d.project_id=$2 AND d.environment=$3 AND d.function_id=$4`, active.UUID, p.ProjectID, env, fid).Scan(&activeVersion)
		if err != nil || activeVersion == uuid.Nil {
			return empty, ErrUnavailable
		}
	}
	var head int64
	if tx.QueryRowContext(ctx, `SELECT coalesce(max(number),0) FROM functions_versions WHERE project_id=$1 AND environment=$2 AND function_id=$3`, p.ProjectID, env, fid).Scan(&head) != nil || head < 0 {
		return empty, ErrUnavailable
	}
	window, err := retentionSuccessfulWindow(ctx, tx, p, env, fid, policy.SuccessfulVersions)
	if err != nil {
		return empty, err
	}
	policySHA, err := retentionPlanSHA(policy)
	if err != nil {
		return empty, err
	}
	windowSHA, err := retentionPlanSHA(window)
	if err != nil {
		return empty, err
	}
	stamp := RetentionPlanStamp{ProjectID: p.ProjectID, Environment: env, FunctionID: fid, OperationID: operation, Generation: generation, PolicyEpoch: epoch, EffectivePolicySHA256: policySHA, VersionHeadNumber: head, SuccessfulWindowSHA256: windowSHA}
	if expected != nil && *expected != stamp {
		return empty, ErrConflict
	}
	plan := RetentionPlan{ProjectID: p.ProjectID, Environment: env, FunctionID: fid, OperationID: operation, OperationState: "pending", ObservedAt: observed, EffectivePolicy: policy, Stamp: stamp, ProtectedSuccessfulVersionIDs: make([]uuid.UUID, 0, len(window)), Versions: []RetentionVersionInspection{}, ReferenceEvaluation: "partial", AgeEvaluation: "not_evaluated"}
	protected := make(map[uuid.UUID]bool, len(window))
	for _, entry := range window {
		plan.ProtectedSuccessfulVersionIDs = append(plan.ProtectedSuccessfulVersionIDs, entry.VersionID)
		protected[entry.VersionID] = true
	}
	rows, err := tx.QueryContext(ctx, `SELECT v.id,v.build_id,v.object_id,v.number,coalesce(b.state='succeeded',false),o.unreferenced_at,
 b.id IS NOT NULL AND o.id IS NOT NULL,
 EXISTS(SELECT 1 FROM functions_deployments d WHERE d.project_id=v.project_id AND d.environment=v.environment AND d.function_id=v.function_id AND d.version_id=v.id AND d.state IN ('preparing','ready')),
 EXISTS(SELECT 1 FROM functions_executions e JOIN functions_deployments d ON d.id=e.deployment_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id
 WHERE e.project_id=v.project_id AND e.environment=v.environment AND e.function_id=v.function_id AND d.version_id=v.id AND e.state IN ('queued','leased','running','retry_wait'))
 FROM functions_versions v
 LEFT JOIN functions_builds b ON b.id=v.build_id AND b.project_id=v.project_id AND b.environment=v.environment AND b.function_id=v.function_id AND b.runtime_id=v.runtime_id
 LEFT JOIN functions_objects o ON o.id=v.object_id AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact'
 WHERE v.project_id=$1 AND v.environment=$2 AND v.function_id=$3 AND ($4::bigint=0 OR v.number<$4)
 ORDER BY v.number DESC LIMIT $5`, p.ProjectID, env, fid, o.BeforeVersionNumber, o.Limit+1)
	if err != nil {
		return empty, ErrUnavailable
	}
	for rows.Next() {
		var row RetentionVersionInspection
		var unreferenced sql.NullTime
		var ancestry, pending, inflight bool
		if rows.Scan(&row.VersionID, &row.BuildID, &row.ArtifactObjectID, &row.Number, &row.BuildSuccessMetadata, &unreferenced, &ancestry, &pending, &inflight) != nil || !ancestry || row.VersionID == uuid.Nil || row.BuildID == uuid.Nil || row.ArtifactObjectID == uuid.Nil || row.Number < 1 {
			rows.Close()
			return empty, ErrUnavailable
		}
		if unreferenced.Valid {
			value := unreferenced.Time.UTC()
			if value.Year() < 1 || value.Year() > 9999 || value.After(observed) {
				rows.Close()
				return empty, ErrUnavailable
			}
			row.StoredUnreferencedAt = &value
		}
		row.KnownReasons = []RetentionKnownReason{}
		if protected[row.VersionID] {
			row.KnownReasons = append(row.KnownReasons, RetentionSuccessfulWindow)
		}
		if row.VersionID == activeVersion {
			row.KnownReasons = append(row.KnownReasons, RetentionActiveDeployment)
		}
		if pending {
			row.KnownReasons = append(row.KnownReasons, RetentionPendingDeployment)
		}
		if inflight {
			row.KnownReasons = append(row.KnownReasons, RetentionNonterminalExecution)
		}
		row.Protection = RetentionUnknown
		if len(row.KnownReasons) > 0 {
			row.Protection = RetentionProtected
		}
		row.UnknownChecks = []RetentionUnknownCheck{RetentionReferencePartial, RetentionEpochUnverified, RetentionSettlementUnchecked}
		plan.Versions = append(plan.Versions, row)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return empty, ErrUnavailable
	}
	if len(plan.Versions) > o.Limit {
		plan.HasMore = true
		plan.Versions = plan.Versions[:o.Limit]
		last := plan.Versions[len(plan.Versions)-1].Number
		plan.NextBeforeVersionNumber = &last
	}
	encoded, err := json.Marshal(plan)
	if err != nil || len(encoded) > retentionPlanMaxBytes || ctx.Err() != nil {
		return empty, ErrUnavailable
	}
	if tx.Commit() != nil {
		return empty, ErrUnavailable
	}
	return plan, nil
}
