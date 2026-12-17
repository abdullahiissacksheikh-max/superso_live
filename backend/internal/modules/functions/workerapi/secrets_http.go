package workerapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workersecrets"
	"superso.io/core/pkg/response"
)

// Mounted exclusively beneath the private server's shared verified mTLS registry
// and durable rate guard. Secret values are never logged or returned publicly.
func registerSecrets(mux *http.ServeMux, registry Registry, service workersecrets.Service) {
	mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/secrets/resolve", func(w http.ResponseWriter, r *http.Request) {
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
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		material, err := service.Resolve(ctx, peer(identity), id, proof)
		defer material.Destroy()
		if err != nil {
			workerError(w, err)
			return
		}
		if ctx.Err() != nil || !workersecrets.ValidMaterial(material) {
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		// Keep the only encoded copy bounded and clear it after writing to the verified
		// supervisor. No credentials or cipher/wrapping metadata enter the response.
		body, err := json.Marshal(response.Response{Success: true, Message: "Worker operation accepted", Data: material})
		if err != nil || len(body) > 100<<10 {
			clear(body)
			workerError(w, workerengine.ErrUnavailable)
			return
		}
		defer clear(body)
		if _, err = w.Write(body); err != nil {
			return
		}
	})
}
