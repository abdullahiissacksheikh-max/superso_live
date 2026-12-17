package workerapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/pkg/response"
)

type engineHeartbeat struct{ workerengine.Service }

func (e engineHeartbeat) Heartbeat(ctx context.Context, w Worker, id uuid.UUID, h Heartbeat) (orchestration.LeaseStatus, error) {
	s, err := e.Service.Heartbeat(ctx, peer(w), id, workerengine.HeartbeatRequest{Proof: workerengine.Proof{LeaseID: h.LeaseID, Generation: h.Generation, LeaseToken: h.LeaseToken}, Phase: h.Phase, ObservedMemoryBytes: h.ObservedMemoryBytes})
	if errors.Is(err, workerengine.ErrStale) || errors.Is(err, workerengine.ErrConflict) {
		err = persistence.ErrLeaseLost
	}
	if errors.Is(err, workerengine.ErrInvalid) {
		err = orchestration.ErrInvalid
	}
	return s, err
}
func peer(w Worker) workerengine.Peer {
	return workerengine.Peer{ID: w.ID, Pool: w.Pool, CertificateFingerprint: w.CertificateFingerprint}
}
func authenticate(w http.ResponseWriter, r *http.Request, registry Registry) (Worker, bool) {
	if identity, ok := r.Context().Value(workerContextKey{}).(Worker); ok {
		return identity, true
	}
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
		writeError(w, 401, "UNAUTHENTICATED", "Verified worker certificate required")
		return Worker{}, false
	}
	sum := sha256.Sum256(r.TLS.PeerCertificates[0].Raw)
	fp := hex.EncodeToString(sum[:])
	identity, err := registry.Authenticate(r.Context(), fp)
	if err != nil {
		if errors.Is(err, ErrUnavailable) {
			writeError(w, 503, "SERVICE_UNAVAILABLE", "Worker registry unavailable")
		} else {
			writeError(w, 401, "UNAUTHENTICATED", "Worker identity denied")
		}
		return Worker{}, false
	}
	if identity.ID == uuid.Nil || identity.CertificateFingerprint != fp {
		writeError(w, 401, "UNAUTHENTICATED", "Worker identity denied")
		return Worker{}, false
	}
	return identity, true
}
func workerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, workerengine.ErrInvalid):
		writeError(w, 400, "VALIDATION_ERROR", "Invalid worker operation")
	case errors.Is(err, workerengine.ErrDenied):
		writeError(w, 403, "FORBIDDEN", "Worker operation denied")
	case errors.Is(err, workerengine.ErrStale), errors.Is(err, workerengine.ErrConflict):
		writeError(w, 409, "STALE_LEASE", "Worker authority is stale or conflicting")
	case errors.Is(err, workerengine.ErrQuota):
		// Backoff hint only; capacity is checked again on retry.
		w.Header().Set("Retry-After", "1")
		writeError(w, 429, "RATE_LIMITED", "Worker capacity unavailable")
	default:
		writeError(w, 503, "SERVICE_UNAVAILABLE", "Worker operation unavailable")
	}
}
func decodeWorker(w http.ResponseWriter, r *http.Request, v any, required []string) (map[string]json.RawMessage, bool) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "JSON content type required")
		return nil, false
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 320<<10))
	if err != nil {
		writeError(w, 413, "PAYLOAD_TOO_LARGE", "Worker request exceeds limit")
		return nil, false
	}
	defer clear(b)
	var fields map[string]json.RawMessage
	if fnruntime.ValidateJSON(b, 320<<10) != nil || json.Unmarshal(b, &fields) != nil || fields == nil {
		writeError(w, 400, "VALIDATION_ERROR", "Invalid worker request")
		return nil, false
	}
	allowed := map[string]bool{}
	for _, k := range required {
		allowed[k] = true
	}
	switch v.(type) {
	case *workerengine.Finish:
		for _, k := range []string{"artifact_id", "output", "protocol_valid", "error_code"} {
			allowed[k] = true
		}
	}
	for k := range fields {
		if !allowed[k] {
			writeError(w, 400, "VALIDATION_ERROR", "Unknown worker field")
			return nil, false
		}
	}
	for _, k := range required {
		raw, ok := fields[k]
		if !ok || bytes.Equal(raw, []byte("null")) {
			writeError(w, 400, "VALIDATION_ERROR", "Missing worker field")
			return nil, false
		}
	}
	for k, raw := range fields {
		if k != "output" && bytes.Equal(raw, []byte("null")) {
			writeError(w, 400, "VALIDATION_ERROR", "Null worker field")
			return nil, false
		}
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil {
		writeError(w, 400, "VALIDATION_ERROR", "Invalid worker fields")
		return nil, false
	}
	return fields, true
}
func validProof(p workerengine.Proof) bool {
	return p.LeaseID != uuid.Nil && p.Generation >= 1 && len(p.LeaseToken) >= 32 && len(p.LeaseToken) <= 256
}
func jobID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("jobId"))
	if err != nil || id == uuid.Nil {
		writeError(w, 404, "NOT_FOUND", "Job not found")
		return uuid.Nil, false
	}
	return id, true
}
func workerData(w http.ResponseWriter, v any) error {
	encoded, err := json.Marshal(response.Response{Success: true, Message: "Worker operation accepted", Data: v})
	if err != nil || len(encoded)+1 > fnruntime.MaxFrameBytes {
		clear(encoded)
		workerError(w, workerengine.ErrUnavailable)
		return workerengine.ErrUnavailable
	}
	encoded = append(encoded, '\n')
	defer clear(encoded)
	_, err = w.Write(encoded)
	return err
}

var runtimeKey = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)

func registerEngine(mux *http.ServeMux, registry Registry, engine workerengine.Service) {
	mux.HandleFunc("POST /internal/v1/functions/jobs/claim", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		var req workerengine.ClaimRequest
		if _, ok = decodeWorker(w, r, &req, []string{"pool", "claim_request_id", "runtime_ids"}); !ok {
			return
		}
		if req.Pool != identity.Pool || req.ClaimRequestID == uuid.Nil || len(req.RuntimeIDs) < 1 || len(req.RuntimeIDs) > 20 {
			writeError(w, 400, "VALIDATION_ERROR", "Invalid worker claim")
			return
		}
		seen := map[string]bool{}
		for _, key := range req.RuntimeIDs {
			if !runtimeKey.MatchString(key) || seen[key] {
				writeError(w, 400, "VALIDATION_ERROR", "Invalid runtime keys")
				return
			}
			seen[key] = true
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		lease, err := engine.Claim(ctx, peer(identity), req)
		if err != nil {
			workerError(w, err)
			return
		}
		if lease == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		workerData(w, lease)
	})
	mux.HandleFunc("GET /internal/v1/functions/jobs/{jobId}/assignment", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		id, ok := jobID(w, r)
		if !ok {
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			writeError(w, 400, "VALIDATION_ERROR", "Assignment request must not contain a body")
			return
		}
		for _, h := range []string{"X-Lease-Token", "X-Lease-Id", "X-Lease-Generation"} {
			if len(r.Header.Values(h)) != 1 {
				writeError(w, 400, "VALIDATION_ERROR", "Unique lease proof headers required")
				return
			}
		}
		generation, err := strconv.ParseInt(r.Header.Get("X-Lease-Generation"), 10, 64)
		leaseID, e := uuid.Parse(r.Header.Get("X-Lease-Id"))
		proof := workerengine.Proof{LeaseToken: r.Header.Get("X-Lease-Token"), LeaseID: leaseID, Generation: generation}
		if err != nil || e != nil || !validProof(proof) {
			writeError(w, 400, "VALIDATION_ERROR", "Invalid lease proof")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		assignment, err := engine.Assignment(ctx, peer(identity), id, proof)
		proof.LeaseToken = ""
		if err != nil {
			workerError(w, err)
			return
		}
		workerData(w, assignment)
	})
	mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/complete", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		id, ok := jobID(w, r)
		if !ok {
			return
		}
		var req workerengine.Finish
		fields, ok := decodeWorker(w, r, &req, []string{"lease_token", "generation", "lease_id", "kind", "duration_ms", "cpu_ms", "peak_memory_bytes", "logs_incomplete", "outcome", "cold_start_ms"})
		if !ok {
			return
		}
		if !validFinish(req, fields) || req.Kind != identity.Pool {
			writeError(w, 400, "VALIDATION_ERROR", "Invalid completion proof")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		ack, err := engine.Complete(ctx, peer(identity), id, req)
		req.LeaseToken = ""
		if err != nil {
			workerError(w, err)
			return
		}
		workerData(w, ack)
	})
}
func validFinish(r workerengine.Finish, fields map[string]json.RawMessage) bool {
	if !validProof(r.Proof) || r.DurationMS < 0 || r.CPUMS < 0 || r.PeakMemoryBytes < 0 || r.ColdStartMS < 0 {
		return false
	}
	if r.Kind != "build" && r.Kind != "execution" && r.Kind != "readiness" {
		return false
	}
	_, artifact := fields["artifact_id"]
	_, output := fields["output"]
	_, protocol := fields["protocol_valid"]
	_, code := fields["error_code"]
	if r.Outcome == "succeeded" {
		if code {
			return false
		}
		switch r.Kind {
		case "build":
			return artifact && r.ArtifactID != nil && *r.ArtifactID != uuid.Nil && !output && !protocol
		case "execution":
			return output && !artifact && !protocol && len(r.Output) <= 256<<10
		case "readiness":
			return protocol && r.ProtocolValid != nil && *r.ProtocolValid && !artifact && !output
		}
	}
	return (r.Outcome == "failed" || r.Outcome == "timed_out" || r.Outcome == "canceled" || r.Outcome == "uncertain") && code && len(r.ErrorCode) >= 1 && len(r.ErrorCode) <= 64 && !artifact && !output && !protocol
}
