package workerapi

import (
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerobjects"
)

func missingPrivateCapability(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}

func objectProof(r *http.Request) (workerengine.Proof, error) {
	var p workerengine.Proof
	for _, name := range []string{"X-Lease-Token", "X-Lease-Generation", "X-Lease-Id"} {
		if len(r.Header.Values(name)) != 1 {
			return p, workerengine.ErrInvalid
		}
	}
	p.LeaseToken = r.Header.Get("X-Lease-Token")
	if len(p.LeaseToken) < 32 || len(p.LeaseToken) > 256 {
		return p, workerengine.ErrInvalid
	}
	s := r.Header.Get("X-Lease-Generation")
	if len(s) < 1 || len(s) > 19 || strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) >= 0 || s[0] == '0' {
		return p, workerengine.ErrInvalid
	}
	var e error
	p.Generation, e = strconv.ParseInt(s, 10, 64)
	if e != nil || p.Generation < 1 {
		return p, workerengine.ErrInvalid
	}
	p.LeaseID, e = uuid.Parse(r.Header.Get("X-Lease-Id"))
	if e != nil || p.LeaseID == uuid.Nil {
		return p, workerengine.ErrInvalid
	}
	return p, nil
}
func registerObjects(mux *http.ServeMux, registry Registry, objects workerobjects.Service) {
	for _, kind := range []string{"source", "artifact"} {
		kind := kind
		mux.HandleFunc("GET /internal/v1/functions/jobs/{jobId}/"+kind, func(w http.ResponseWriter, r *http.Request) {
			identity, ok := authenticate(w, r, registry)
			if !ok {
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
			if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
				workerError(w, workerengine.ErrInvalid)
				return
			}
			if r.Body != nil {
				b, e := io.ReadAll(io.LimitReader(r.Body, 1))
				if e != nil || len(b) != 0 {
					workerError(w, workerengine.ErrInvalid)
					return
				}
			}
			if encoding := r.Header.Get("Content-Encoding"); encoding != "" && encoding != "identity" {
				writeError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "Encoded object requests are not supported")
				return
			}
			proof, e := objectProof(r)
			if e != nil {
				workerError(w, e)
				return
			}
			if missingPrivateCapability(objects) {
				workerError(w, workerengine.ErrUnavailable)
				return
			}
			body, n, e := objects.Download(r.Context(), peer(identity), id, proof, kind)
			if e != nil {
				if !missingPrivateCapability(body) {
					body.Close()
				}
				workerError(w, e)
				return
			}
			if missingPrivateCapability(body) || n < 1 || n > 100<<20 || kind == "source" && n > 10<<20 {
				if !missingPrivateCapability(body) {
					body.Close()
				}
				workerError(w, workerengine.ErrUnavailable)
				return
			}
			defer body.Close()
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.FormatInt(n, 10))
			w.Header().Set("Cache-Control", "no-store")
			if _, e = io.CopyN(w, body, n); e != nil {
				panic(http.ErrAbortHandler)
			}
		})
	}
}
