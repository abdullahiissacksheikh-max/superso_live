package workerapi

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/workerengine"
)

type artifactBody struct{ io.ReadCloser }

func (b artifactBody) Read(p []byte) (int, error) {
	n, e := b.ReadCloser.Read(p)
	var limit *http.MaxBytesError
	if errors.As(e, &limit) {
		return n, artifactclosure.ErrTooLarge
	}
	return n, e
}
func artifactProof(w http.ResponseWriter, r *http.Request) (workerengine.Proof, bool) {
	for _, h := range []string{"X-Lease-Token", "X-Lease-Generation", "X-Lease-Id"} {
		if len(r.Header.Values(h)) != 1 {
			writeError(w, 400, "VALIDATION_ERROR", "Exactly one lease proof header required")
			return workerengine.Proof{}, false
		}
	}
	g, e := strconv.ParseInt(r.Header.Get("X-Lease-Generation"), 10, 64)
	id, ie := uuid.Parse(r.Header.Get("X-Lease-Id"))
	p := workerengine.Proof{LeaseToken: r.Header.Get("X-Lease-Token"), Generation: g, LeaseID: id}
	if e != nil || ie != nil || !validProof(p) || strconv.FormatInt(g, 10) != r.Header.Get("X-Lease-Generation") {
		writeError(w, 400, "VALIDATION_ERROR", "Invalid lease proof")
		return workerengine.Proof{}, false
	}
	return p, true
}
func artifactError(w http.ResponseWriter, e error) {
	if errors.Is(e, artifactclosure.ErrValidation) {
		writeError(w, 422, "ARTIFACT_INVALID", "Artifact validation failed")
		return
	}
	if errors.Is(e, artifactclosure.ErrTooLarge) {
		writeError(w, 413, "PAYLOAD_TOO_LARGE", "Artifact exceeds byte limit")
		return
	}
	workerError(w, e)
}

// Mounted only by the private server's shared mTLS/current registry/rate guard.
func registerArtifacts(mux *http.ServeMux, registry Registry, service artifactclosure.Service) {
	mux.HandleFunc("PUT /internal/v1/functions/jobs/{jobId}/artifact", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		if identity.Pool != "build" {
			workerError(w, workerengine.ErrDenied)
			return
		}
		id, ok := jobID(w, r)
		if !ok {
			return
		}
		proof, ok := artifactProof(w, r)
		if !ok {
			return
		}
		media, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
		encoding := r.Header.Get("Content-Encoding")
		if e != nil || media != "application/octet-stream" || (encoding != "" && encoding != "identity") {
			writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "Unencoded binary artifact required")
			return
		}
		if r.ContentLength > artifact.MaxArtifactBytes {
			artifactError(w, artifactclosure.ErrTooLarge)
			return
		}
		if service == nil {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, artifact.MaxArtifactBytes)
		defer r.Body.Close()
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		ack, e := service.Upload(ctx, peer(identity), id, proof, artifactBody{r.Body})
		if e != nil {
			artifactError(w, e)
			return
		}
		workerData(w, ack)
	})
	mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/artifacts", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		if identity.Pool != "build" {
			workerError(w, workerengine.ErrDenied)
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
		var req artifactclosure.Register
		if _, ok = decodeWorker(w, r, &req, []string{"lease_token", "generation", "lease_id", "sha256", "size_bytes", "manifest_sha256", "sbom_sha256"}); !ok {
			return
		}
		if !validProof(req.Proof) || req.SizeBytes < 1 || req.SizeBytes > artifact.MaxArtifactBytes || !artifactHTTPDigest(req.SHA256) || !artifactHTTPDigest(req.ManifestSHA256) || !artifactHTTPDigest(req.SBOMSHA256) {
			writeError(w, 400, "VALIDATION_ERROR", "Invalid artifact registration")
			return
		}
		if service == nil {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		result, e := service.Register(ctx, peer(identity), id, req)
		if e != nil {
			artifactError(w, e)
			return
		}
		if result.ID == uuid.Nil || result.SHA256 != req.SHA256 || result.SizeBytes != req.SizeBytes || result.State != "quarantined" {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		w.WriteHeader(http.StatusCreated)
		workerData(w, result)
	})
}
func artifactHTTPDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
