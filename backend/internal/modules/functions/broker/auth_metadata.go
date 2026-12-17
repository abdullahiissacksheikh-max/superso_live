package broker

import (
	"context"
	"encoding/json"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	authservice "superso.io/core/internal/modules/auth/service"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
)

const authSubjectAction = security.AuthSubjectMetadataAction
const authSubjectResource = security.AuthSubjectMetadataResource
const authSubjectMaxBytes = security.AuthSubjectCandidateMaxBytes

// AuthMetadata is an UNREGISTERED candidate. Only the actual Runtime may provide
// its private bound read closure. Generic Authority is not an actor/key/TX proof.
// Neither the public parser nor ordinary Runtime.Call dispatches this action.
type AuthMetadata struct {
	Guard    OperationGuard
	MaxBytes int
	read     func(context.Context) (authservice.FunctionsSubjectMetadata, error)
}

func authSubjectInput(raw []byte, max int) bool {
	if max < 1 || len(raw) > max || fnruntime.ValidateJSON(raw, 64<<10) != nil {
		return false
	}
	var obj map[string]json.RawMessage
	return json.Unmarshal(raw, &obj) == nil && obj != nil && len(obj) == 0
}
func authSubjectAlias(s *string) bool {
	if s == nil {
		return true
	}
	if !utf8.ValidString(*s) || len(*s) > 64 {
		return false
	}
	for _, r := range *s {
		if unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return false
		}
	}
	return true
}
func authSubjectProjection(raw []byte, subject uuid.UUID, max int) (json.RawMessage, error) {
	if subject == uuid.Nil || max < 1 || max > authSubjectMaxBytes || len(raw) > max || fnruntime.ValidateJSON(raw, max) != nil {
		return nil, security.ErrDenied
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 2 || fields["id"] == nil || fields["public_id"] == nil {
		return nil, security.ErrDenied
	}
	var spelling string
	var public *string
	if json.Unmarshal(fields["id"], &spelling) != nil || spelling != subject.String() || json.Unmarshal(fields["public_id"], &public) != nil || !authSubjectAlias(public) {
		return nil, security.ErrDenied
	}
	out, err := json.Marshal(struct {
		ID       uuid.UUID `json:"id"`
		PublicID *string   `json:"public_id"`
	}{subject, public})
	if err != nil || len(out) > max {
		return nil, security.ErrDenied
	}
	return out, nil
}
func (a AuthMetadata) Call(ctx context.Context, authority Authority, r Request) (out json.RawMessage, retErr error) {
	defer func() {
		if retErr != nil {
			clear(out)
			out = nil
		}
	}()
	if ctx == nil || ctx.Err() != nil {
		return nil, security.ErrUnavailable
	}
	if missingBrokerProvider(a.Guard) || a.read == nil || a.MaxBytes < 1 || a.MaxBytes > authSubjectMaxBytes {
		return nil, security.ErrUnavailable
	}
	if authority.ProjectID == uuid.Nil || r.OperationID == uuid.Nil || r.Action != authSubjectAction || r.Resource != authSubjectResource || !authSubjectInput(r.Input, a.MaxBytes) {
		return nil, security.ErrDenied
	}
	if authority.Mode != "caller" || authority.SubjectID == "" {
		return nil, security.ErrActorRequired
	}
	subject, e := uuid.Parse(authority.SubjectID)
	if e != nil || subject == uuid.Nil {
		return nil, security.ErrActorRequired
	}
	if e = security.AuthorizeAuthSubjectCandidate(r.Action, r.Resource, authority.SubjectID, authority.Mode, authority.PriorCalls, authority.Layers...); e != nil {
		return nil, e
	}
	result, e := a.Guard.Execute(ctx, authority, r, func() (json.RawMessage, error) {
		if ctx == nil || ctx.Err() != nil {
			return nil, security.ErrUnavailable
		}
		row, e := a.read(ctx)
		if e != nil {
			return nil, e
		}
		if row.ID != subject || !authSubjectAlias(row.PublicID) {
			return nil, security.ErrDenied
		}
		// Explicit projection; future native DTO additions cannot leak automatically.
		body, e := json.Marshal(struct {
			ID       uuid.UUID `json:"id"`
			PublicID *string   `json:"public_id"`
		}{row.ID, row.PublicID})
		if e != nil {
			return nil, security.ErrUnavailable
		}
		defer clear(body)
		if ctx.Err() != nil {
			return nil, security.ErrUnavailable
		}
		return authSubjectProjection(body, subject, a.MaxBytes)
	})
	defer clear(result)
	if e != nil {
		return nil, e
	}
	// Guard replay bypasses the fresh read callback. Validate the historical DTO
	// against the original bound subject too; do not compare it with today's alias.
	out, e = authSubjectProjection(result, subject, a.MaxBytes)
	if e != nil {
		return nil, e
	}
	return out, nil
}
