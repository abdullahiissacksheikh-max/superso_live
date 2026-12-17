package workerapi

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"strings"
	"time"

	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/pkg/response"
)

func nativeBrokerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, broker.ErrConflict), errors.Is(err, accounting.ErrConflict):
		writeError(w, 409, "IDEMPOTENCY_CONFLICT", "Broker operation identity conflicts")
	case errors.Is(err, broker.ErrPending):
		writeError(w, 409, "OPERATION_PENDING", "Broker operation already initiated")
	case errors.Is(err, broker.ErrUncertain):
		writeError(w, 409, "UNCERTAIN_EFFECTS", "Broker operation outcome is uncertain")
	case errors.Is(err, security.ErrActorRequired):
		writeError(w, 409, "ACTOR_CONTEXT_REQUIRED", "Original application actor required")
	case errors.Is(err, security.ErrDenied), errors.Is(err, brokercap.ErrDenied):
		workerError(w, workerengine.ErrDenied)
	case errors.Is(err, accounting.ErrQuota):
		workerError(w, workerengine.ErrQuota)
	default:
		workerError(w, err)
	}
}

// Registered ONLY under the native private mTLS/current registry/durable rate
// guard. No application key/JWT, raw lease token or guest identity fallback.
func registerBroker(mux *http.ServeMux, registry Registry, service broker.Service) {
	mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/capability", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		if identity.Pool != "execution" {
			workerError(w, workerengine.ErrDenied)
			return
		}
		if r.URL.RawQuery != "" {
			workerError(w, workerengine.ErrInvalid)
			return
		}
		id, ok := jobID(w, r)
		if !ok {
			return
		}
		if e := r.Header.Get("Content-Encoding"); e != "" && e != "identity" {
			writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "Unencoded JSON required")
			return
		}
		var proof workerengine.Proof
		if _, ok = decodeWorker(w, r, &proof, []string{"lease_token", "generation", "lease_id"}); !ok {
			return
		}
		if !validProof(proof) {
			workerError(w, workerengine.ErrInvalid)
			return
		}
		if missingPrivateCapability(service) {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		out, err := service.Issue(r.Context(), peer(identity), id, proof)
		if err != nil {
			nativeBrokerError(w, err)
			return
		}
		now := time.Now().UTC()
		if len(out.Token) < 1 || len(out.Token) > brokercap.MaxTokenBytes || out.PolicyEpoch < 0 || !out.ExpiresAt.After(now) || out.ExpiresAt.After(now.Add(time.Minute+5*time.Second)) {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		workerData(w, out)
	})
	mux.HandleFunc("POST /internal/v1/functions/broker/call", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		if identity.Pool != "execution" {
			workerError(w, workerengine.ErrDenied)
			return
		}
		if r.URL.RawQuery != "" {
			workerError(w, workerengine.ErrInvalid)
			return
		}
		if len(r.Header.Values("Authorization")) != 1 {
			writeError(w, 401, "UNAUTHENTICATED", "Execution capability required")
			return
		}
		scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
		if !found || !strings.EqualFold(scheme, "Bearer") || len(token) < 1 || len(token) > brokercap.MaxTokenBytes || strings.ContainsAny(token, " \t\r\n") {
			writeError(w, 401, "UNAUTHENTICATED", "Execution capability required")
			return
		}
		if e := r.Header.Get("Content-Encoding"); e != "" && e != "identity" {
			writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "Unencoded JSON required")
			return
		}
		if r.ContentLength > 64<<10 {
			writeError(w, 413, "PAYLOAD_TOO_LARGE", "Broker request exceeds limit")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		var req broker.Call
		if _, ok = decodeWorker(w, r, &req, []string{"execution_id", "execution_attempt_id", "lease_generation", "operation_id", "service", "action", "resource", "input"}); !ok {
			return
		}
		if req.ExecutionID == uuid.Nil || req.AttemptID == uuid.Nil || req.OperationID == uuid.Nil || req.Generation < 1 {
			workerError(w, workerengine.ErrInvalid)
			return
		}
		if !broker.ValidWireCall(req) {
			workerError(w, workerengine.ErrInvalid)
			return
		}
		if missingPrivateCapability(service) {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		out, err := service.Call(r.Context(), peer(identity), token, req)
		defer clear(out.Output)
		if err != nil {
			nativeBrokerError(w, err)
			return
		}
		if out.OperationID != req.OperationID || fnruntime.ValidateJSON(out.Output, 256<<10) != nil {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		encoded, err := json.Marshal(out)
		if err != nil || len(encoded) > 256<<10 {
			clear(encoded)
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		clear(encoded)
		body, err := json.Marshal(response.Response{Success: true, Message: "Broker operation completed", Data: out})
		if err != nil || len(body) > (256<<10)+1024 {
			clear(body)
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		defer clear(body)
		_, _ = w.Write(body)
	})
}
