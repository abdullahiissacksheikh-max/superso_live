package application

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func capabilityMissing(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}

// InvokeAuthorized is shared by the distinct native owner and application HTTP
// boundaries. The durable service reauthorizes the supplied native identity;
// this method accepts no credentials and changes no public actor resolver.
func (h Handler) InvokeAuthorized(ctx context.Context, p execution.Principal, req execution.InputAdmission) (Outcome, int, error) {
	var out Outcome
	if capabilityMissing(h.Service) {
		return out, 0, ErrUnavailable
	}
	if req.FunctionID == uuid.Nil || req.IdempotencyKey == uuid.Nil || req.Mode != "sync" && req.Mode != "async" || fnruntime.ValidateJSON(req.Input, 256<<10) != nil {
		return out, 0, ErrInvalid
	}
	admission, ok := h.Service.(TransactionalAdmission)
	if !ok || req.Mode == "sync" && (capabilityMissing(h.Waiter) || capabilityMissing(h.Results)) {
		return out, 0, ErrUnavailable
	}
	req.Input = append([]byte(nil), req.Input...)
	defer clear(req.Input)
	accepted, err := admission.AdmitWithInput(ctx, p, req)
	if err != nil {
		return out, 0, err
	}
	e := accepted.Execution
	if accepted.Kind != "accepted" || e.ID == uuid.Nil || e.ProjectID != p.ProjectID || e.Environment != p.Environment || e.FunctionID != req.FunctionID {
		return out, 0, ErrUnavailable
	}
	if req.Mode == "async" {
		return Outcome{Kind: "accepted", Execution: e}, 202, nil
	}
	waitCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	err = h.Waiter.Wait(waitCtx, p, e.ID)
	if err != nil && !errors.Is(err, ErrPending) && !errors.Is(err, context.DeadlineExceeded) {
		return out, 0, err
	}
	// A wake-up is not proof. Recheck current invocation visibility and all
	// immutable ancestry before consulting independently verified result custody.
	current, err := h.Service.InvocationStatus(ctx, p, e.ID)
	if err != nil {
		return out, 0, err
	}
	if current.ID != e.ID || current.ProjectID != p.ProjectID || current.Environment != p.Environment || current.FunctionID != req.FunctionID || current.DeploymentID != e.DeploymentID {
		return out, 0, ErrUnavailable
	}
	e = current
	if !terminal(e.State) {
		return Outcome{Kind: "accepted", Execution: e}, 202, nil
	}
	r, err := h.readResult(ctx, p, e, "A01")
	if errors.Is(err, ErrPending) || errors.Is(err, ErrExpired) {
		return Outcome{Kind: "accepted", Execution: e}, 202, nil
	}
	if err != nil {
		return out, 0, err
	}
	return Outcome{Kind: "completed", Execution: e, Result: &r}, 200, nil
}

// ResultAuthorized preserves current actor visibility and exact owner route
// ancestry. A nil result provider cannot turn terminal SQL metadata into output.
func (h Handler) ResultAuthorized(ctx context.Context, p execution.Principal, fid, eid uuid.UUID) (Result, error) {
	if capabilityMissing(h.Service) || fid == uuid.Nil || eid == uuid.Nil {
		return Result{}, ErrUnavailable
	}
	e, err := h.Service.Status(ctx, p, eid)
	if err != nil {
		return Result{}, err
	}
	if e.ID != eid || e.ProjectID != p.ProjectID || e.Environment != p.Environment || e.FunctionID != fid {
		return Result{}, execution.ErrNotFound
	}
	if !terminal(e.State) {
		return Result{}, ErrPending
	}
	return h.readResult(ctx, p, e, "A03")
}
