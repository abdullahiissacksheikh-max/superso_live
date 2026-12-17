package workerapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"superso.io/core/internal/modules/functions/workerlogs"
)

// registerLogs is mounted only by the private Server's shared current mTLS and
// durable request-rate guard. Never register it in Core's public Fiber router.
func registerLogs(mux *http.ServeMux, registry Registry, logs workerlogs.Service) {
	mux.HandleFunc("POST /internal/v1/functions/jobs/{jobId}/logs", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authenticate(w, r, registry)
		if !ok {
			return
		}
		id, ok := jobID(w, r)
		if !ok {
			return
		}
		if encoding := r.Header.Get("Content-Encoding"); encoding != "" && encoding != "identity" {
			writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "Encoded log bodies are not supported")
			return
		}
		var req workerlogs.Append
		if _, ok = decodeWorker(w, r, &req, []string{"lease_token", "generation", "lease_id", "sequence", "sha256", "content"}); !ok {
			return
		}
		if len(req.Content) > 64<<10 {
			writeError(w, 413, "PAYLOAD_TOO_LARGE", "Log chunk exceeds byte limit")
			return
		}
		if logs == nil {
			workerError(w, workerlogs.ErrUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		ack, e := logs.Append(ctx, peer(identity), id, req)
		if e != nil {
			var rate *workerlogs.RateError
			if errors.As(e, &rate) {
				seconds := int64((rate.After + time.Second - 1) / time.Second)
				if seconds < 1 {
					seconds = 1
				}
				w.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
				writeError(w, 429, "RATE_LIMITED", "Log stream byte rate exceeded")
				return
			}
			workerError(w, e)
			return
		}
		workerData(w, ack)
	})
}
