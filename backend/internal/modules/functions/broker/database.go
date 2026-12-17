// Package broker exposes named guarded native service actions to the trusted
// supervisor. There is no guest HTTP proxy or raw database connection here.
package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
)

type Rules interface {
	Evaluate(context.Context, uuid.UUID, string, string, *string) (bool, error)
	EnsureDefault(context.Context, uuid.UUID, string, string) error
}
type Documents interface {
	Get(context.Context, uuid.UUID, string, string) (*model.Document, error)
	Create(context.Context, uuid.UUID, string, string, map[string]interface{}, *string) (*model.Document, error)
	Update(context.Context, uuid.UUID, string, string, map[string]interface{}, *string) (*model.Document, error)
	Delete(context.Context, uuid.UUID, string, string, *string) error
}

// Authority is filled only by supervisor/mTLS validation. GuestBrokerRequest
// contains no project, subject, policy, deployment or credential fields.
type Authority struct {
	Mode       string // admitted configuration mode, never chosen by the guest
	ProjectID  uuid.UUID
	SubjectID  string
	Layers     [][]security.Grant
	PriorCalls int
}
type Request struct {
	OperationID uuid.UUID       `json:"operation_id"`
	Action      string          `json:"action"`
	Resource    string          `json:"resource"`
	Input       json.RawMessage `json:"input"`
}

// OperationGuard must online-validate lease/epoch/deadline and reserve budgets,
// then deduplicate operation ID + hash and preserve uncertain native effects.
// Native domain mutations are not in its SQL transaction: an uncertain outcome
// must never be automatically replayed. Missing guard denies all dispatch.
type OperationGuard interface {
	Execute(context.Context, Authority, Request, func() (json.RawMessage, error)) (json.RawMessage, error)
}
type Database struct {
	Rules     Rules
	Documents Documents
	Guard     OperationGuard
}

func (d Database) Call(ctx context.Context, a Authority, r Request) (json.RawMessage, error) {
	if d.Guard == nil || d.Rules == nil || d.Documents == nil {
		return nil, security.ErrUnavailable
	}
	if a.ProjectID == uuid.Nil || r.OperationID == uuid.Nil {
		return nil, security.ErrDenied
	}
	action, e := security.ParseAction(r.Action, r.Resource)
	if e != nil {
		return nil, e
	}
	if action.Service != "database" {
		return nil, security.ErrUnavailable
	}
	if e = security.Authorize(r.Action, r.Resource, a.SubjectID, a.Mode, a.PriorCalls, a.Layers...); e != nil {
		return nil, e
	}
	if fnruntime.ValidateJSON(r.Input, 64<<10) != nil {
		return nil, security.ErrDenied
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(r.Input, &fields) != nil || fields == nil {
		return nil, security.ErrDenied
	}
	mutates := r.Action == "database.document.create" || r.Action == "database.document.update"
	var data map[string]interface{}
	if mutates {
		if len(fields) != 1 || fields["data"] == nil || json.Unmarshal(fields["data"], &data) != nil || data == nil {
			return nil, security.ErrDenied
		}
	} else if len(fields) != 0 {
		return nil, security.ErrDenied
	}
	p := strings.Split(action.Resource, "/")
	collection, docID := p[2], p[4]
	operation := map[string]string{"database.document.get": "read", "database.document.create": "create", "database.document.update": "update", "database.document.delete": "delete"}[r.Action]
	var subject *string
	if a.Mode == "caller" && a.SubjectID != "" {
		v := a.SubjectID
		subject = &v
	}
	return d.Guard.Execute(ctx, a, r, func() (json.RawMessage, error) {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if operation == "create" {
			if e := d.Rules.EnsureDefault(ctx, a.ProjectID, collection, "system:write-init"); e != nil {
				return nil, security.ErrDenied
			}
		}
		allowed, e := d.Rules.Evaluate(ctx, a.ProjectID, collection, operation, subject)
		if e != nil || !allowed {
			return nil, security.ErrDenied
		}
		var doc *model.Document
		switch operation {
		case "read":
			doc, e = d.Documents.Get(ctx, a.ProjectID, collection, docID)
		case "create":
			doc, e = d.Documents.Create(ctx, a.ProjectID, collection, docID, data, subject)
		case "update":
			doc, e = d.Documents.Update(ctx, a.ProjectID, collection, docID, data, subject)
		case "delete":
			e = d.Documents.Delete(ctx, a.ProjectID, collection, docID, subject)
			if e == nil {
				return json.RawMessage(`{"deleted":true}`), nil
			}
		}
		if e != nil {
			return nil, errors.New("functions native database operation failed")
		}
		if doc == nil || doc.ProjectID != a.ProjectID || doc.Collection != collection || doc.DocID != docID || doc.ID == uuid.Nil || doc.Data == nil {
			return nil, security.ErrDenied
		}
		result, e := json.Marshal(struct {
			ID    uuid.UUID              `json:"id"`
			DocID string                 `json:"doc_id"`
			Data  map[string]interface{} `json:"data"`
		}{doc.ID, doc.DocID, doc.Data})
		if e != nil || fnruntime.ValidateJSON(result, 256<<10) != nil {
			return nil, security.ErrDenied
		}
		// Do not leak owner metadata, provider configuration, internal row ancestry.
		return bytes.Clone(result), nil
	})
}
