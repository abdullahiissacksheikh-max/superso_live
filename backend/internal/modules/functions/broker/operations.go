package broker

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

type nativeOperationGuard struct {
	runtime *Runtime
	peer    workerengine.Peer
	token   string
	request Call
}

func semanticBrokerRequest(scope Scope, r Call) []byte {
	raw, _ := json.Marshal(struct {
		Execution, Configuration             uuid.UUID
		ActorType                            string
		ActorKeyID                           uuid.UUID
		SubjectID, Service, Action, Resource string
		Input                                json.RawMessage
	}{scope.Claims.ExecutionID, scope.Claims.ConfigurationID, scope.Claims.ActorType, scope.Claims.ActorKeyID, scope.Claims.SubjectID, r.Service, r.Action, r.Resource, r.Input})
	return raw
}
func lookupBrokerOperation(ctx context.Context, tx *sql.Tx, scope Scope, operationID uuid.UUID) (accounting.BrokerOperation, bool, error) {
	var id uuid.UUID
	err := tx.QueryRowContext(ctx, `SELECT id FROM functions_service_operations WHERE execution_id=$1 AND operation_id=$2 AND project_id=$3 AND environment=$4 FOR UPDATE`, scope.Claims.ExecutionID, operationID, scope.Claims.ProjectID, scope.Claims.Environment).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return accounting.BrokerOperation{}, false, nil
	}
	if err != nil {
		return accounting.BrokerOperation{}, false, err
	}
	o, err := (accounting.Ledger{}).InspectBrokerOperation(ctx, tx, accounting.Scope{ProjectID: scope.Claims.ProjectID, Environment: scope.Claims.Environment}, id)
	return o, true, err
}
func matchingBrokerOperation(o accounting.BrokerOperation, r Call) bool {
	return o.ExecutionID == r.ExecutionID && o.OperationID == r.OperationID && o.Service == r.Service && o.Action == r.Action && o.Resource == r.Resource
}
func (g *nativeOperationGuard) Execute(ctx context.Context, provided Authority, r Request, fn func() (json.RawMessage, error)) (out json.RawMessage, retErr error) {
	defer func() {
		if retErr != nil {
			clear(out)
			out = nil
		}
	}()
	s, req := g.runtime, g.request
	if fn == nil || r.OperationID != req.OperationID || r.Action != req.Action || r.Resource != req.Resource || !bytes.Equal(r.Input, req.Input) {
		return nil, security.ErrDenied
	}
	var operation accounting.BrokerOperation
	var admissionScope Scope
	var auth Authority
	var known bool
	err := s.Engine.WithCapabilityAuthority(ctx, g.peer, g.token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		scope, a, current, maxBytes, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
		if err != nil {
			return err
		}
		if provided.Mode != current.Mode || provided.ProjectID != current.ProjectID || provided.SubjectID != current.SubjectID || !reflect.DeepEqual(provided.Layers, current.Layers) {
			return security.ErrDenied
		}
		o, exists, err := lookupBrokerOperation(ctx, tx, scope, req.OperationID)
		if err != nil {
			return err
		}
		if exists && !matchingBrokerOperation(o, req) {
			return ErrConflict
		}
		scope.Operation = o
		key := ""
		if exists {
			key = o.FingerprintKeyID
		}
		logical, err := logicalBrokerSnapshot(ctx, tx, scope)
		if err != nil {
			return err
		}
		semantic := semanticBrokerRequest(scope, req)
		defer clear(semantic)
		supplied := detachedScope(scope)
		id, hash, err := s.Fingerprints.Fingerprint(ctx, tx, supplied, key, semantic)
		if err != nil || !operationKeyID.MatchString(id) || !brokerSHA(hash) || key != "" && id != key || !reflect.DeepEqual(supplied, scope) {
			return security.ErrUnavailable
		}
		after, err := logicalBrokerSnapshot(ctx, tx, scope)
		if err != nil || after != logical {
			return security.ErrUnavailable
		}
		// A fingerprint key-policy callback shares the caller's transaction. Recheck
		// canonical configuration BODY, current actor and all effective policy
		// layers before either replay or the durable initiation commit. Matching
		// only the stored content_hash field is not configuration integrity.
		afterScope, afterAuthority, afterCurrent, afterMax, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
		afterScope.Operation = o
		if err != nil || !reflect.DeepEqual(afterScope, scope) || !reflect.DeepEqual(afterAuthority, a) || !reflect.DeepEqual(afterCurrent, current) || afterMax != maxBytes {
			return security.ErrUnavailable
		}
		if exists {
			if hash != o.RequestHash {
				return ErrConflict
			}
			if o.State == "pending" {
				return ErrPending
			}
			if o.State == "uncertain" {
				return ErrUncertain
			}
			if o.State != "succeeded" || !o.SettledAt.Valid || !o.ResultObjectID.Valid {
				return security.ErrUnavailable
			}
			known = true
			operation = o
			admissionScope = scope
			auth = current
			return nil
		}
		var calls, outstanding int
		var allKnown bool
		if tx.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE state IN ('pending','uncertain')),coalesce(bool_and(response_reserved_bytes IS NOT NULL AND response_consumed_bytes IS NOT NULL AND fingerprint_key_id IS NOT NULL),true) FROM functions_service_operations WHERE execution_id=$1`, c.ExecutionID).Scan(&calls, &outstanding, &allKnown) != nil || !allKnown {
			return security.ErrUnavailable
		}
		if calls >= a.Policy.MaxCalls || outstanding >= a.Policy.MaxOutstanding {
			return workerengine.ErrQuota
		}
		if req.Service == "auth" {
			_, _, err = a.authorizeAuthSubjectCandidate(req, c.SubjectID, calls)
		} else {
			_, _, err = a.authorize(req, c.SubjectID, calls)
		}
		if err != nil {
			return err
		}
		init := accounting.BrokerInitiation{Scope: accounting.Scope{ProjectID: c.ProjectID, Environment: c.Environment}, ID: uuid.New(), ExecutionID: c.ExecutionID, AttemptID: c.AttemptID, OperationID: req.OperationID, ConfigurationID: c.ConfigurationID, LeaseID: c.LeaseID, Generation: c.Generation, Service: req.Service, Action: req.Action, Resource: req.Resource, RequestHash: hash, FingerprintKeyID: id, MaxResponseBytes: int64(maxBytes)}
		ledger := accounting.Ledger{}
		if req.Service == "auth" {
			err = ledger.ReserveAuthSubjectCandidateResponse(ctx, tx, init)
		} else {
			err = ledger.ReserveBrokerResponse(ctx, tx, init)
		}
		if err != nil {
			return err
		}
		operation, err = ledger.InspectBrokerOperation(ctx, tx, init.Scope, init.ID)
		scope.Operation = operation
		admissionScope = scope
		auth = current
		return err
	})
	if err != nil {
		return nil, err
	}
	if known {
		// Stored data is not exempt from today's native collection/role rules. This
		// read-only rule evaluation runs OUTSIDE the Core metadata transaction.
		if req.Service == "auth" {
			err = g.authReplayEligibility(ctx)
		} else {
			err = s.authorizeReplayRule(ctx, auth, r, int(admissionScope.MaxResponseBytes))
		}
		if err != nil {
			return nil, err
		}
		err = s.Engine.WithCapabilityAuthority(ctx, g.peer, g.token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
			scope, beforeAuthority, beforeCurrent, beforeMax, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
			if err != nil {
				return err
			}
			o, exists, err := lookupBrokerOperation(ctx, tx, scope, req.OperationID)
			if err != nil || !exists || !reflect.DeepEqual(o, operation) {
				return security.ErrUnavailable
			}
			scope.Operation = o
			result, err := s.Results.ReadBrokerResult(ctx, tx, scope)
			if err != nil {
				return err
			}
			// Cipher/key/receipt adapters are callback boundaries too. A valid
			// receipt cannot authorize writes to actual configuration or current
			// actor/policy. Revalidate canonical body after IO before exposure.
			afterScope, afterAuthority, afterCurrent, afterMax, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
			afterScope.Operation = o
			if err != nil || !reflect.DeepEqual(afterScope, scope) || !reflect.DeepEqual(afterAuthority, beforeAuthority) || !reflect.DeepEqual(afterCurrent, beforeCurrent) || afterMax != beforeMax {
				clear(result)
				return security.ErrUnavailable
			}
			body, err := canonicalBrokerJSON(result, int(scope.MaxResponseBytes))
			clear(result)
			if err != nil {
				return err
			}
			encoded, _ := json.Marshal(Result{OperationID: req.OperationID, Output: body})
			if len(encoded) > scope.Claims.MaxResponseBytes {
				clear(body)
				return security.ErrDenied
			}
			out = body
			return nil
		})
		return out, err
	}
	// Pending intent and response hold have committed. From this initiation point,
	// crashes or any callback failure are uncertain and NEVER trigger blind resend.
	uncertain := func() error { g.markUncertain(ctx, operation.ID); return ErrUncertain }
	err = s.Engine.WithCapabilityAuthority(ctx, g.peer, g.token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		scope, _, _, _, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
		if err != nil {
			return err
		}
		o, exists, err := lookupBrokerOperation(ctx, tx, scope, req.OperationID)
		if err != nil || !exists || !reflect.DeepEqual(o, operation) || o.State != "pending" {
			return ErrUncertain
		}
		return nil
	})
	if err != nil {
		return nil, uncertain()
	}
	// Frozen Database.Call invokes native Rules and Documents only here. No Core
	// locks remain, and context expires no later than capability/lease/deadline.
	result, err := fn()
	if err != nil {
		clear(result)
		return nil, uncertain()
	}
	defer clear(result)
	body, err := canonicalBrokerJSON(result, int(admissionScope.MaxResponseBytes))
	if err != nil {
		return nil, uncertain()
	}
	defer clear(body)
	encoded, _ := json.Marshal(Result{OperationID: req.OperationID, Output: body})
	if len(encoded) > admissionScope.Claims.MaxResponseBytes {
		return nil, uncertain()
	}
	err = s.Engine.WithCapabilityAuthority(ctx, g.peer, g.token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		scope, beforeAuthority, beforeCurrent, beforeMax, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
		if err != nil {
			return err
		}
		o, exists, err := lookupBrokerOperation(ctx, tx, scope, req.OperationID)
		if err != nil || !exists || !reflect.DeepEqual(o, operation) {
			return ErrUncertain
		}
		scope.Operation = o
		id, err := s.Results.PublishBrokerResult(ctx, tx, scope, body)
		if err != nil {
			return err
		}
		after, err := (accounting.Ledger{}).InspectBrokerOperation(ctx, tx, o.Scope, o.ID)
		if err != nil || after.State != "succeeded" || !after.SettledAt.Valid || !after.ResultObjectID.Valid || after.ResultObjectID.UUID != id {
			return security.ErrUnavailable
		}
		scope.Operation = after
		// Publication and the final authenticated read are independent callback
		// boundaries. Recheck native service eligibility as well as Functions
		// authority after each; a valid cipher cannot retain revoked access.
		publishedScope, publishedAuthority, publishedCurrent, publishedMax, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
		publishedScope.Operation = after
		if err != nil || !reflect.DeepEqual(publishedScope, scope) || !reflect.DeepEqual(publishedAuthority, beforeAuthority) || !reflect.DeepEqual(publishedCurrent, beforeCurrent) || publishedMax != beforeMax {
			return security.ErrUnavailable
		}
		verified, err := s.Results.ReadBrokerResult(ctx, tx, scope)
		defer clear(verified)
		if err != nil || !bytes.Equal(body, verified) {
			return security.ErrUnavailable
		}
		afterScope, afterAuthority, afterCurrent, afterMax, err := s.currentCall(ctx, tx, g.peer, j, l, c, req)
		afterScope.Operation = after
		if err != nil || !reflect.DeepEqual(afterScope, scope) || !reflect.DeepEqual(afterAuthority, beforeAuthority) || !reflect.DeepEqual(afterCurrent, beforeCurrent) || afterMax != beforeMax {
			return security.ErrUnavailable
		}
		return nil
	})
	if err != nil {
		return nil, uncertain()
	}
	return bytes.Clone(body), nil
}
func (g *nativeOperationGuard) markUncertain(ctx context.Context, id uuid.UUID) {
	// Failure to record this follow-up leaves the original durable pending intent,
	// which is equally non-retryable and is normalized by native terminal recovery.
	_ = g.runtime.Engine.WithCapabilityAuthority(ctx, g.peer, g.token, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, c brokercap.Claims) error {
		_, _, _, _, err := g.runtime.currentCall(ctx, tx, g.peer, j, l, c, g.request)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_service_operations SET state='uncertain',updated_at=clock_timestamp() WHERE id=$1 AND execution_id=$2 AND state='pending' AND response_settled_at IS NULL`, id, c.ExecutionID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_attempts SET side_effect_state='uncertain',updated_at=clock_timestamp() WHERE id=$1 AND execution_id=$2`, c.AttemptID, c.ExecutionID)
		return err
	})
}
