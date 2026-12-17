package workerapi

import (
	"bytes"
	"github.com/google/uuid"
	"net/http"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workersecrets"
	"testing"
)

func TestSecretsRecoveryErrorDestroysReturnedServiceBytes(t *testing.T) {
	value := []byte("synthetic reviewer private material")
	f := &secretHTTPFixture{err: workerengine.ErrDenied, material: workersecrets.Material{Bindings: []workersecrets.Binding{{Name: "TOKEN", VersionID: uuid.New(), Value: value}}}}
	mux := http.NewServeMux()
	registerSecrets(mux, nil, f)
	w := secretRequest(mux, "execution", secretProofJSON(), "", true)
	if w.Code != 403 || !bytes.Equal(value, make([]byte, len(value))) || bytes.Contains(w.Body.Bytes(), []byte("bindings")) {
		t.Fatal("failed private W11 response retained/exposed bytes", w.Code)
	}
}
