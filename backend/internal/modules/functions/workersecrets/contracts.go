// Package workersecrets resolves only immutable assigned secret versions for an
// authenticated execution supervisor. It provisions no keys or guest credentials.
package workersecrets

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

var ErrUnavailable = errors.New("qualified assigned secrets unavailable")

// Authority must qualify W11 secret release to the original physical supervisor,
// runtime, configuration/grant policy and current key custody. A capture-policy
// validator is not implicitly W11 authority. Identity is a stable opaque SHA256.
// The supplied scope is detached and must never be mutated by a provider.
type Authority interface {
	Validate(context.Context, *sql.Tx, workerlogs.Scope) (string, error)
}

type Binding struct {
	Name      string    `json:"name"`
	VersionID uuid.UUID `json:"version_id"`
	// encoding/json emits []byte as the canonical base64 string on the wire.
	Value []byte `json:"value_base64"`
}

func (Binding) String() string   { return "assigned-secret(REDACTED)" }
func (Binding) GoString() string { return "assigned-secret(REDACTED)" }

type Material struct {
	Bindings []Binding `json:"bindings"`
}

func (Material) String() string   { return "assigned-secret-material(REDACTED)" }
func (Material) GoString() string { return "assigned-secret-material(REDACTED)" }
func (m *Material) Destroy() {
	if m != nil {
		for i := range m.Bindings {
			clear(m.Bindings[i].Value)
			m.Bindings[i].Value = nil
		}
		m.Bindings = nil
	}
}

type Service interface {
	Resolve(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof) (Material, error)
}
