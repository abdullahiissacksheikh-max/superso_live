package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	authmodel "superso.io/core/internal/modules/auth/model"
)

var ErrFunctionsSubjectDenied = errors.New("Functions bound subject denied")
var ErrFunctionsSubjectUnavailable = errors.New("Functions bound subject unavailable")

// FunctionsSubjectScope is detached native metadata, never a credential or a
// guest-selected subject. Runtime must verify original application/key/subject,
// current tenant/config/grants/lease on this SAME transaction before and after
// native calls. Syntax validation here does not authenticate a constructed value.
type FunctionsSubjectScope struct {
	ProjectID, KeyID, SubjectID  uuid.UUID
	Environment, ActorType, Mode string
}

// FunctionsSubjectMetadata is an explicit minimal projection. Identifiers are
// linkable personal data; no contact, role, provider or full model is returned.
type FunctionsSubjectMetadata struct {
	ID       uuid.UUID `json:"id"`
	PublicID *string   `json:"public_id"`
}

type FunctionsSubjectMetadataReader interface {
	Database() *sql.DB
	ReadFunctionsSubject(context.Context, *sql.Tx, FunctionsSubjectScope) (FunctionsSubjectMetadata, error)
	CheckFunctionsSubject(context.Context, *sql.Tx, FunctionsSubjectScope) error
	SnapshotFunctionsSubject(context.Context, *sql.Tx, FunctionsSubjectScope) (string, error)
}

type FunctionsSubjectReader struct{ db *sql.DB }

var _ FunctionsSubjectMetadataReader = (*FunctionsSubjectReader)(nil)

func NewFunctionsSubjectReader(db *sql.DB) (*FunctionsSubjectReader, error) {
	if db == nil {
		return nil, ErrFunctionsSubjectUnavailable
	}
	return &FunctionsSubjectReader{db: db}, nil
}
func (s *FunctionsSubjectReader) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.db
}

func (s *FunctionsSubjectReader) valid(ctx context.Context, tx *sql.Tx, scope FunctionsSubjectScope) error {
	if s == nil || s.db == nil || ctx == nil || ctx.Err() != nil || tx == nil {
		return ErrFunctionsSubjectUnavailable
	}
	if scope.ProjectID == uuid.Nil || scope.KeyID == uuid.Nil || scope.SubjectID == uuid.Nil || scope.ActorType != "application" || scope.Mode != "caller" || (scope.Environment != "development" && scope.Environment != "production") {
		return ErrFunctionsSubjectDenied
	}
	return nil
}

// No Functions tables, full-user rows, provider IDs, passwords or tokens enter
// this projection. The provider-sensitive native predicate stays inside SQL.
const functionsSubjectFrom = ` FROM auth_users u
 JOIN projects p ON p.id=u.project_id
 JOIN admins a ON a.id=p.developer_id
 WHERE u.id=$1 AND u.project_id=$2 AND p.environment::text=$3
 AND p.status='active' AND NOT p.is_archived AND a.status='active'
 AND NOT u.disabled AND u.deleted_at IS NULL AND (` + authmodel.IdentityVerifiedSQL + `)`

func functionsSubjectError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrFunctionsSubjectDenied
	}
	return ErrFunctionsSubjectUnavailable
}

// Check deliberately ignores public_id. A known operation replays its original
// encrypted projection after current authority checks; a new operation is a new
// read. This method neither refreshes nor rewrites a retained broker result.
func (s *FunctionsSubjectReader) CheckFunctionsSubject(ctx context.Context, tx *sql.Tx, scope FunctionsSubjectScope) error {
	if err := s.valid(ctx, tx, scope); err != nil {
		return err
	}
	var id uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT u.id`+functionsSubjectFrom, scope.SubjectID, scope.ProjectID, scope.Environment).Scan(&id); err != nil {
		return functionsSubjectError(err)
	}
	if id != scope.SubjectID || ctx.Err() != nil {
		return ErrFunctionsSubjectUnavailable
	}
	return nil
}

// Snapshot fences native mutations within a CURRENT call. It is not a stable
// operation fingerprint: historical successful replay may return its original
// projection after eligibility checks even when the current public ID changed.
// Oversized TEXT contributes only a bounded validity marker/length, never its
// unbounded contents. NULL, empty and current bounded aliases remain distinct.
func (s *FunctionsSubjectReader) SnapshotFunctionsSubject(ctx context.Context, tx *sql.Tx, scope FunctionsSubjectScope) (string, error) {
	if err := s.valid(ctx, tx, scope); err != nil {
		return "", err
	}
	var hash string
	query := `SELECT encode(sha256(convert_to(jsonb_build_array(u.id,p.id,p.environment,p.developer_id,p.status,p.is_archived,a.status,u.disabled,u.deleted_at,` + authmodel.IdentityVerifiedSQL + `,$4::uuid,$5::text,$6::text,
 CASE WHEN u.public_id IS NULL THEN 'null' WHEN octet_length(u.public_id)<=64 THEN 'bounded' ELSE 'oversized' END,
 octet_length(u.public_id),CASE WHEN octet_length(u.public_id)<=64 THEN u.public_id ELSE NULL END)::text,'UTF8')),'hex')` + functionsSubjectFrom
	if err := tx.QueryRowContext(ctx, query, scope.SubjectID, scope.ProjectID, scope.Environment, scope.KeyID, scope.ActorType, scope.Mode).Scan(&hash); err != nil {
		return "", functionsSubjectError(err)
	}
	if len(hash) != 64 || ctx.Err() != nil {
		return "", ErrFunctionsSubjectUnavailable
	}
	return hash, nil
}

// Read uses the actual Runtime-owned transaction. sql.Tx has no owning-DB
// accessor: Database() is composition identity, not proof that arbitrary Tx is
// owned by this reader. This helper never binds/adopts Tx or begins another one.
func (s *FunctionsSubjectReader) ReadFunctionsSubject(ctx context.Context, tx *sql.Tx, scope FunctionsSubjectScope) (FunctionsSubjectMetadata, error) {
	var out FunctionsSubjectMetadata
	if err := s.valid(ctx, tx, scope); err != nil {
		return out, err
	}
	var public sql.NullString
	var bounded bool
	// CASE prevents loading an oversized TEXT value into Go before its bound is
	// checked. Valid NULL and empty native values retain their distinct meanings.
	err := tx.QueryRowContext(ctx, `SELECT u.id,CASE WHEN octet_length(u.public_id)<=64 THEN u.public_id ELSE NULL END,(u.public_id IS NULL OR octet_length(u.public_id)<=64)`+functionsSubjectFrom, scope.SubjectID, scope.ProjectID, scope.Environment).Scan(&out.ID, &public, &bounded)
	if err != nil {
		return FunctionsSubjectMetadata{}, functionsSubjectError(err)
	}
	if !bounded || out.ID != scope.SubjectID || ctx.Err() != nil {
		return FunctionsSubjectMetadata{}, ErrFunctionsSubjectUnavailable
	}
	if public.Valid {
		if !utf8.ValidString(public.String) || len(public.String) > 64 {
			return FunctionsSubjectMetadata{}, ErrFunctionsSubjectUnavailable
		}
		for _, r := range public.String {
			if unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
				return FunctionsSubjectMetadata{}, ErrFunctionsSubjectUnavailable
			}
		}
		value := public.String
		out.PublicID = &value
	}
	encoded, err := json.Marshal(out)
	defer clear(encoded)
	if err != nil || len(encoded) > 512 || ctx.Err() != nil {
		return FunctionsSubjectMetadata{}, ErrFunctionsSubjectUnavailable
	}
	return out, nil
}
