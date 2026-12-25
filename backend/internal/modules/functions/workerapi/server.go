// Package workerapi is the separate private worker transport. It is never
// mounted in the public Core router and cannot launch tenant source code.
package workerapi

import (
	"bytes"
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/functions/workerobjects"
	"superso.io/core/internal/modules/functions/workersecrets"
	"superso.io/core/pkg/response"
)

var ErrUnavailable = errors.New("private worker control unavailable")
var ErrUnauthorized = errors.New("worker identity denied")

type Worker struct {
	ID                           uuid.UUID
	Pool, CertificateFingerprint string
}
type Registry interface {
	Authenticate(context.Context, string) (Worker, error)
}

// SQLRegistry binds the actual verified peer certificate to one active pool.
// Heartbeat accounting is internal metadata and never returns credential bytes.
type SQLRegistry struct{ DB *sql.DB }

func (s SQLRegistry) Authenticate(ctx context.Context, fingerprint string) (Worker, error) {
	if s.DB == nil {
		return Worker{}, ErrUnavailable
	}
	if len(fingerprint) != 64 {
		return Worker{}, ErrUnauthorized
	}
	ctx, cancel := context.WithTimeout(ctx, 11*time.Second)
	defer cancel()
	var w Worker
	e := s.DB.QueryRowContext(ctx, `UPDATE functions_workers SET last_heartbeat_at=clock_timestamp(),updated_at=clock_timestamp() WHERE certificate_fingerprint=$1 AND state='active' AND revoked_at IS NULL RETURNING id,pool,certificate_fingerprint`, fingerprint).Scan(&w.ID, &w.Pool, &w.CertificateFingerprint)
	if errors.Is(e, sql.ErrNoRows) {
		return Worker{}, ErrUnauthorized
	}
	if e != nil {
		return Worker{}, ErrUnavailable
	}
	if w.Pool != "build" && w.Pool != "execution" && w.Pool != "readiness" {
		return Worker{}, ErrUnauthorized
	}
	return w, nil
}

type Heartbeat struct {
	LeaseToken          string    `json:"lease_token"`
	Generation          int64     `json:"generation"`
	Phase               string    `json:"phase"`
	ObservedMemoryBytes *uint64   `json:"observed_memory_bytes,omitempty"`
	LeaseID             uuid.UUID `json:"lease_id"`
}

// Heartbeater must resolve the admitted immutable authority/epoch and perform
// fenced SQL mutation. Looking up today's epoch is not a substitute. A nil
// backend prevents listener construction; simulated implementations are tests.
type Heartbeater interface {
	Heartbeat(context.Context, Worker, uuid.UUID, Heartbeat) (orchestration.LeaseStatus, error)
}
type Options struct {
	Launch    *launch.Issuer
	TLS       *tls.Config
	Registry  Registry
	Backend   Heartbeater
	Engine    workerengine.Service
	Logs      workerlogs.Service
	Objects   workerobjects.Service
	Secrets   workersecrets.Service
	Artifacts artifactclosure.Service
	Broker    broker.Service
	Limiter   RequestLimiter
}
type Server struct{ server *http.Server }

func New(o Options) (*Server, error) {
	if o.Backend == nil && o.Engine != nil {
		o.Backend = engineHeartbeat{o.Engine}
	}
	if o.TLS == nil || len(o.TLS.Certificates) == 0 || o.TLS.ClientCAs == nil || o.TLS.ClientAuth != tls.RequireAndVerifyClientCert || o.TLS.MinVersion < tls.VersionTLS13 || (o.TLS.MaxVersion != 0 && o.TLS.MaxVersion < tls.VersionTLS13) || o.TLS.InsecureSkipVerify || o.Registry == nil || o.Backend == nil || o.Limiter == nil {
		return nil, ErrUnavailable
	}
	tlsConfig := o.TLS.Clone()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, 404, "NOT_FOUND", "Worker route not found")
	})
	mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/heartbeat", func(w http.ResponseWriter, r *http.Request) { heartbeat(w, r, o.Registry, o.Backend) })
	if o.Engine != nil {
		registerEngine(mux, o.Registry, o.Engine)
		if o.Launch != nil {
			if o.Launch.Engine == nil || o.Launch.Engine != o.Engine {
				return nil, ErrUnavailable
			}
			mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/confirm", func(w http.ResponseWriter, r *http.Request) {
				who, ok := authenticate(w, r, o.Registry)
				if !ok {
					return
				}
				id, ok := jobID(w, r)
				if !ok {
					return
				}
				var challenge launch.Challenge
				if _, ok = decodeWorker(w, r, &challenge, []string{"lease_id", "generation", "lease_token", "random", "seal", "final"}); !ok {
					return
				}
				if !validProof(challenge.Proof) || len(challenge.Random) != 32 {
					workerError(w, workerengine.ErrInvalid)
					return
				}
				confirm, err := o.Launch.Confirm(r.Context(), peer(who), id, challenge)
				if err != nil {
					workerError(w, err)
					return
				}
				workerData(w, confirm)
			})
			mux.HandleFunc("GET /internal/v1/functions/jobs/{jobId}/launch", func(w http.ResponseWriter, r *http.Request) {
				who, ok := authenticate(w, r, o.Registry)
				if !ok {
					return
				}
				id, ok := jobID(w, r)
				if !ok {
					return
				}
				proof, err := objectProof(r)
				if err != nil || r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
					workerError(w, workerengine.ErrInvalid)
					return
				}
				packet, err := o.Launch.Issue(r.Context(), peer(who), id, proof)
				if err != nil {
					workerError(w, err)
					return
				}
				defer clear(packet.Signed.Payload)
				body, err := json.Marshal(response.Response{Success: true, Data: packet})
				if err != nil || len(body) > 2<<20 {
					workerError(w, workerengine.ErrUnavailable)
					return
				}
				defer clear(body)
				_, _ = w.Write(body)
			})
		}
	}
	registerLogs(mux, o.Registry, o.Logs)
	registerObjects(mux, o.Registry, o.Objects)
	registerSecrets(mux, o.Registry, o.Secrets)
	registerArtifacts(mux, o.Registry, o.Artifacts)
	registerBroker(mux, o.Registry, o.Broker)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}
				writeError(w, 503, "SERVICE_UNAVAILABLE", "Worker operation unavailable")
			}
		}()
		identity, ok := authenticate(w, r, o.Registry)
		if !ok {
			return
		}
		claim := r.Method == "POST" && r.URL.Path == "/internal/v1/functions/jobs/claim"
		if err := o.Limiter.Consume(r.Context(), identity, claim); err != nil {
			requestRateError(w, err)
			return
		}
		if r.URL.RawQuery != "" {
			writeError(w, 400, "VALIDATION_ERROR", "Worker query parameters are not accepted")
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, identity))
		mux.ServeHTTP(w, r)
	})
	return &Server{server: &http.Server{Handler: handler, TLSConfig: tlsConfig, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}}, nil
}

// Serve rejects wildcard/public bind addresses even if a caller supplies a
// listener. Host/port are operator configuration, never baked into SDK contracts.
func (s *Server) Serve(listener net.Listener) error {
	if listener == nil {
		return ErrUnavailable
	}
	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || addr.IP == nil || (!addr.IP.IsLoopback() && !addr.IP.IsPrivate()) {
		return ErrUnavailable
	}
	return s.server.Serve(tls.NewListener(listener, s.server.TLSConfig))
}
func (s *Server) Shutdown(ctx context.Context) error { return s.server.Shutdown(ctx) }
func writeError(w http.ResponseWriter, status int, code, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response.Response{Success: false, Error: &response.ErrorDetail{Code: code, Message: message}})
}
func heartbeat(w http.ResponseWriter, r *http.Request, registry Registry, backend Heartbeater) {
	worker, ok := authenticate(w, r, registry)
	if !ok {
		return
	}
	job, e := uuid.Parse(r.PathValue("jobId"))
	if e != nil || job == uuid.Nil {
		writeError(w, 404, "NOT_FOUND", "Job not found")
		return
	}
	media, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || media != "application/json" {
		writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "JSON content type required")
		return
	}
	body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 320<<10))
	if e != nil {
		writeError(w, 413, "PAYLOAD_TOO_LARGE", "Worker request exceeds limit")
		return
	}
	defer clear(body)
	if fnruntime.ValidateJSON(body, 320<<10) != nil {
		writeError(w, 400, "VALIDATION_ERROR", "Invalid worker request")
		return
	}
	var required map[string]json.RawMessage
	if json.Unmarshal(body, &required) != nil || required == nil {
		writeError(w, 400, "VALIDATION_ERROR", "Invalid heartbeat")
		return
	}
	allowed := map[string]bool{"lease_token": true, "generation": true, "phase": true, "lease_id": true, "observed_memory_bytes": true}
	for key, raw := range required {
		if !allowed[key] {
			writeError(w, 400, "VALIDATION_ERROR", "Unknown heartbeat field")
			return
		}
		if string(raw) == "null" {
			writeError(w, 400, "VALIDATION_ERROR", "Null heartbeat field")
			return
		}
	}
	for _, key := range []string{"lease_token", "generation", "phase", "lease_id"} {
		if raw, ok := required[key]; !ok || string(raw) == "null" {
			writeError(w, 400, "VALIDATION_ERROR", "Missing heartbeat proof")
			return
		}
	}
	var req Heartbeat
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if dec.Decode(&req) != nil || req.LeaseID == uuid.Nil || req.Generation < 1 || len(req.LeaseToken) < 32 || len(req.LeaseToken) > 256 || (req.Phase != "leased" && req.Phase != "running") || (req.ObservedMemoryBytes != nil && *req.ObservedMemoryBytes > math.MaxInt64) {
		writeError(w, 400, "VALIDATION_ERROR", "Invalid heartbeat")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	status, e := backend.Heartbeat(ctx, worker, job, req)
	req.LeaseToken = ""
	if e != nil {
		if errors.Is(e, persistence.ErrLeaseLost) {
			writeError(w, 409, "STALE_LEASE", "Worker lease is stale")
		} else if errors.Is(e, orchestration.ErrInvalid) {
			writeError(w, 400, "VALIDATION_ERROR", "Invalid heartbeat")
		} else {
			writeError(w, 503, "SERVICE_UNAVAILABLE", "Worker operation unavailable")
		}
		return
	}
	if status.ExpiresAt.IsZero() || status.PolicyEpoch < 0 {
		writeError(w, 503, "SERVICE_UNAVAILABLE", "Invalid worker response")
		return
	}
	_ = json.NewEncoder(w).Encode(response.Response{Success: true, Message: "Lease heartbeat accepted", Data: status})
}
