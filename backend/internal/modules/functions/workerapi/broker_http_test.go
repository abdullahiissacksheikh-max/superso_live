package workerapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Transport-only fixtures reuse the centrally verified cached private identity;
// real native capability/Rules/Documents/cipher integration is tested in custody.
type brokerHTTPFixture struct {
	calls, issues int
	err           error
	badResult     bool
}

func (f *brokerHTTPFixture) Issue(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof) (broker.Capability, error) {
	f.issues++
	return broker.Capability{Token: "sfc1.owned-fixture.signature", ExpiresAt: time.Now().UTC().Add(30 * time.Second), PolicyEpoch: 0}, f.err
}
func (f *brokerHTTPFixture) Call(_ context.Context, _ workerengine.Peer, _ string, r broker.Call) (broker.Result, error) {
	f.calls++
	id := r.OperationID
	if f.badResult {
		id = uuid.New()
	}
	return broker.Result{OperationID: id, Output: json.RawMessage(`{"safe":true}`)}, f.err
}
func brokerWireRequest() broker.Call {
	return broker.Call{ExecutionID: uuid.New(), AttemptID: uuid.New(), Generation: 1, OperationID: uuid.New(), Service: "database", Action: "database.document.get", Resource: "database/collections/items/documents/id", Input: json.RawMessage(`{}`)}
}
func brokerSend(mux *http.ServeMux, path, body, pool, token string, verified bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if verified {
		r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: pool, CertificateFingerprint: strings.Repeat("f", 64)}))
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}
func TestBrokerPrivateExactCapabilityAndCallContracts(t *testing.T) {
	f := &brokerHTTPFixture{}
	mux := http.NewServeMux()
	registerBroker(mux, nil, f)
	proof, _ := json.Marshal(workerengine.Proof{LeaseID: uuid.New(), Generation: 1, LeaseToken: strings.Repeat("x", 32)})
	w := brokerSend(mux, "/internal/v1/functions/jobs/"+uuid.NewString()+"/capability", string(proof), "execution", "", true)
	if w.Code != 200 || f.issues != 1 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("capability wire", w.Code)
	}
	var c struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal(w.Body.Bytes(), &c) != nil || len(c.Data) != 3 || c.Data["token"] == nil || c.Data["expires_at"] == nil || c.Data["policy_epoch"] == nil {
		t.Fatal("capability exposed wrong fields")
	}
	req := brokerWireRequest()
	raw, _ := json.Marshal(req)
	w = brokerSend(mux, "/internal/v1/functions/broker/call", string(raw), "execution", "sfc1.fixture.signature", true)
	if w.Code != 200 || f.calls != 1 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("broker call wire", w.Code)
	}
	var result struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Data) != 2 || result.Data["operation_id"] == nil || result.Data["output"] == nil {
		t.Fatal("wrong BrokerResult fields")
	}
}
func TestBrokerPrivateStrictBodyAuthorityAndTypedErrors(t *testing.T) {
	for _, mode := range []string{"missing-cap", "unverified", "build", "readiness", "alias", "unknown", "duplicate", "null", "zero-id", "action", "input-shape", "max-properties", "size", "pending", "uncertain", "conflict", "actor", "denied", "bad-result", "typednil"} {
		t.Run(mode, func(t *testing.T) {
			f := &brokerHTTPFixture{}
			var service broker.Service = f
			req := brokerWireRequest()
			raw, _ := json.Marshal(req)
			body := string(raw)
			token := "sfc1.fixture.signature"
			pool := "execution"
			verified := true
			want := 400
			switch mode {
			case "missing-cap":
				token = ""
				want = 401
			case "unverified":
				verified = false
				want = 401
			case "build", "readiness":
				pool = mode
				want = 403
			case "alias":
				body = strings.Replace(body, "execution_attempt_id", "attempt_id", 1)
			case "unknown":
				body = strings.TrimSuffix(body, "}") + `,"project_id":"forged"}`
			case "duplicate":
				body = strings.TrimSuffix(body, "}") + `,"lease_generation":1}`
			case "null":
				body = strings.Replace(body, `"lease_generation":1`, `"lease_generation":null`, 1)
			case "zero-id":
				req.OperationID = uuid.Nil
				b, _ := json.Marshal(req)
				body = string(b)
			case "action":
				req.Action = "database.sql"
				b, _ := json.Marshal(req)
				body = string(b)
			case "input-shape":
				req.Input = json.RawMessage(`{"unexpected":true}`)
				b, _ := json.Marshal(req)
				body = string(b)
			case "max-properties":
				data := map[string]int{}
				for i := 0; i < 101; i++ {
					data[uuid.NewString()] = 1
				}
				req.Action = "database.document.create"
				req.Input, _ = json.Marshal(map[string]any{"data": data})
				b, _ := json.Marshal(req)
				body = string(b)
			case "size":
				body = strings.Repeat("x", (64<<10)+1)
				want = 413
			case "pending":
				f.err = broker.ErrPending
				want = 409
			case "uncertain":
				f.err = broker.ErrUncertain
				want = 409
			case "conflict":
				f.err = broker.ErrConflict
				want = 409
			case "actor":
				f.err = security.ErrActorRequired
				want = 409
			case "denied":
				f.err = security.ErrDenied
				want = 403
			case "bad-result":
				f.badResult = true
				want = 503
			case "typednil":
				var missing *brokerHTTPFixture
				service = missing
				want = 503
			}
			mux := http.NewServeMux()
			registerBroker(mux, nil, service)
			w := brokerSend(mux, "/internal/v1/functions/broker/call", body, pool, token, verified)
			if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("broker error wire", mode, w.Code, want)
			}
			if want == 400 || want == 401 || want == 413 || mode == "build" || mode == "readiness" {
				if f.calls != 0 {
					t.Fatal("invalid broker request dispatched")
				}
			}
		})
	}
}
