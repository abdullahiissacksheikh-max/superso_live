package workerapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workersecrets"
)

// Cached identity models the central private mTLS/current-registry/rate guard,
// independently covered by workerapi's actual TLS fixtures. No public auth path.
type secretHTTPFixture struct {
	calls    int
	err      error
	material workersecrets.Material
}

func (f *secretHTTPFixture) Resolve(_ context.Context, p workerengine.Peer, id uuid.UUID, proof workerengine.Proof) (workersecrets.Material, error) {
	f.calls++
	return f.material, f.err
}
func secretRequest(mux *http.ServeMux, pool, raw, encoding string, verified bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/internal/v1/functions/jobs/"+uuid.NewString()+"/secrets/resolve", strings.NewReader(raw))
	r.Header.Set("Content-Type", "application/json")
	if encoding != "" {
		r.Header.Set("Content-Encoding", encoding)
	}
	if verified {
		r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: pool, CertificateFingerprint: strings.Repeat("f", 64)}))
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}
func secretProofJSON() string {
	b, _ := json.Marshal(workerengine.Proof{LeaseID: uuid.New(), Generation: 1, LeaseToken: strings.Repeat("x", 32)})
	return string(b)
}
func TestSecretsTransportExactPrivateContractAndZeroing(t *testing.T) {
	value := []byte("synthetic-value-only")
	version := uuid.New()
	f := &secretHTTPFixture{material: workersecrets.Material{Bindings: []workersecrets.Binding{{Name: "TOKEN", VersionID: version, Value: value}}}}
	mux := http.NewServeMux()
	registerSecrets(mux, nil, f)
	w := secretRequest(mux, "execution", secretProofJSON(), "", true)
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || f.calls != 1 {
		t.Fatal("private secret response", w.Code)
	}
	var response struct {
		Success bool                       `json:"success"`
		Data    map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal(w.Body.Bytes(), &response) != nil || !response.Success || len(response.Data) != 1 {
		t.Fatal("unexpected secret response fields")
	}
	var bindings []map[string]string
	if json.Unmarshal(response.Data["bindings"], &bindings) != nil || len(bindings) != 1 || len(bindings[0]) != 3 || bindings[0]["name"] != "TOKEN" || bindings[0]["version_id"] != version.String() || bindings[0]["value_base64"] != base64.StdEncoding.EncodeToString([]byte("synthetic-value-only")) {
		t.Fatal("noncanonical SecretMaterial fields")
	}
	for _, b := range value {
		if b != 0 {
			t.Fatal("transport retained plaintext buffer")
		}
	}
	if strings.Contains(w.Body.String(), "synthetic-value-only") || strings.Contains(w.Body.String(), "wrapped_key") || strings.Contains(w.Body.String(), "ciphertext") {
		t.Fatal("private response exposed unintended material")
	}
}
func TestSecretsTransportStrictProofAndTypedErrors(t *testing.T) {
	for _, mode := range []string{"alias", "unknown", "null", "duplicate", "generation", "size", "encoding", "build", "readiness", "unverified", "missing", "typednil", "denied", "stale", "quota", "unavailable", "invalid-result"} {
		t.Run(mode, func(t *testing.T) {
			f := &secretHTTPFixture{material: workersecrets.Material{Bindings: []workersecrets.Binding{}}}
			var service workersecrets.Service = f
			raw := secretProofJSON()
			pool := "execution"
			encoding := ""
			verified := true
			want := 400
			switch mode {
			case "alias":
				raw = strings.Replace(raw, "generation", "Generation", 1)
			case "unknown":
				raw = strings.TrimSuffix(raw, "}") + `,"secret_id":"forged"}`
			case "null":
				raw = strings.Replace(raw, `"generation":1`, `"generation":null`, 1)
			case "duplicate":
				raw = strings.TrimSuffix(raw, "}") + `,"generation":1}`
			case "generation":
				raw = strings.Replace(raw, `"generation":1`, `"generation":0`, 1)
			case "size":
				raw = strings.Repeat("x", (320<<10)+1)
				want = 413
			case "encoding":
				encoding = "gzip"
				want = 415
			case "build", "readiness":
				pool = mode
				want = 403
			case "unverified":
				verified = false
				want = 401
			case "missing":
				service = nil
				want = 503
			case "typednil":
				var missing *secretHTTPFixture
				service = missing
				want = 503
			case "denied":
				f.err = workerengine.ErrDenied
				want = 403
			case "stale":
				f.err = workerengine.ErrStale
				want = 409
			case "quota":
				f.err = workerengine.ErrQuota
				want = 429
			case "unavailable":
				f.err = workersecrets.ErrUnavailable
				want = 503
			case "invalid-result":
				f.material.Bindings = []workersecrets.Binding{{Name: "SUPERSO_SYSTEM", VersionID: uuid.New(), Value: []byte("synthetic")}}
				want = 503
			}
			mux := http.NewServeMux()
			registerSecrets(mux, nil, service)
			w := secretRequest(mux, pool, raw, encoding, verified)
			if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("secret transport status", mode, w.Code, want)
			}
			if want == 400 || want == 413 || want == 415 || mode == "build" || mode == "readiness" || mode == "unverified" {
				if f.calls != 0 {
					t.Fatal("invalid secret request reached provider")
				}
			}
			if strings.Contains(w.Body.String(), "synthetic") {
				t.Fatal("error leaked secret bytes")
			}
		})
	}
}
