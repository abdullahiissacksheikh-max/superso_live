package broker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/security"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

type metadataFixture struct {
	row   *storagemodel.FileMetadata
	calls int
	err   error
}

func (*metadataFixture) MetadataDatabase() *sql.DB { return nil }
func (*metadataFixture) CheckFileMetadataAccess(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, int) error {
	return nil
}

func (f *metadataFixture) GetFileMetadata(context.Context, uuid.UUID, uuid.UUID, int) (*storagemodel.FileMetadata, error) {
	f.calls++
	return f.row, f.err
}

func TestStorageMetadataStrictProjectionAndPreflight(t *testing.T) {
	project, id := uuid.New(), uuid.New()
	resource := "storage/files/" + id.String()
	grant := security.Grant{Service: "storage", Actions: []string{"storage.file.metadata"}, Resources: []string{resource}, Mode: "service", MaxCalls: 100}
	a := Authority{ProjectID: project, Mode: "service", Layers: [][]security.Grant{{grant}}}
	request := Request{uuid.New(), "storage.file.metadata", resource, json.RawMessage(`{}`)}
	f := &metadataFixture{row: &storagemodel.FileMetadata{ID: id, ProjectID: project, BucketID: uuid.New(), Name: "report.txt", MIMEType: "text/plain", SizeBytes: 19}}
	s := Storage{Files: f, Guard: &guard{}, MaxBytes: 4096}
	result, err := s.Call(context.Background(), a, request)
	var fields map[string]json.RawMessage
	if err != nil || json.Unmarshal(result, &fields) != nil || len(fields) != 4 || fields["id"] == nil || fields["name"] == nil || fields["size_bytes"] == nil || fields["mime_type"] == nil {
		t.Fatal("approved native projection", err)
	}
	for _, input := range []string{`null`, `[]`, `{"extra":true}`, `{} {}`, `{"x":1,"x":2}`} {
		copy := request
		copy.Input = json.RawMessage(input)
		before := f.calls
		if _, err := s.Call(context.Background(), a, copy); err == nil || before != f.calls {
			t.Fatal("invalid input reached native read")
		}
	}
	caller := a
	caller.Mode = "caller"
	before := f.calls
	if _, err = s.Call(context.Background(), caller, request); err == nil || f.calls != before {
		t.Fatal("unsupported caller mode reached native read")
	}
	for _, max := range []int{0, -1, 256<<10 + 1} {
		copy := s
		copy.MaxBytes = max
		if _, err = copy.Call(context.Background(), a, request); err == nil {
			t.Fatal("unbounded cap accepted")
		}
	}
	var absent *metadataFixture
	s.Files = absent
	if _, err = s.Call(context.Background(), a, request); !errors.Is(err, security.ErrUnavailable) {
		t.Fatal("typed nil native service", err)
	}
}

func TestStorageMetadataValidatesNativeIdentityAndSerializedByteLimit(t *testing.T) {
	for _, mode := range []string{"foreign-project", "wrong-file", "missing-bucket", "negative-size", "invalid-utf8", "escaped-byte-limit", "native-error"} {
		t.Run(mode, func(t *testing.T) {
			p, id := uuid.New(), uuid.New()
			resource := "storage/files/" + id.String()
			grant := security.Grant{Service: "storage", Actions: []string{"storage.file.metadata"}, Resources: []string{resource}, Mode: "service", MaxCalls: 1}
			a := Authority{ProjectID: p, Mode: "service", Layers: [][]security.Grant{{grant}}}
			f := &metadataFixture{row: &storagemodel.FileMetadata{ID: id, ProjectID: p, BucketID: uuid.New(), Name: "small", MIMEType: "text/plain", SizeBytes: 0}}
			max := 4096
			switch mode {
			case "foreign-project":
				f.row.ProjectID = uuid.New()
			case "wrong-file":
				f.row.ID = uuid.New()
			case "missing-bucket":
				f.row.BucketID = uuid.Nil
			case "negative-size":
				f.row.SizeBytes = -1
			case "invalid-utf8":
				f.row.Name = string([]byte{255})
			case "escaped-byte-limit":
				f.row.Name = "\x01\x01\x01\x01"
				max = 32
			case "native-error":
				f.err = errors.New("synthetic private native error")
			}
			result, err := (Storage{Files: f, Guard: &guard{}, MaxBytes: max}).Call(context.Background(), a, Request{uuid.New(), "storage.file.metadata", resource, json.RawMessage(`{}`)})
			if err == nil || len(result) != 0 {
				t.Fatal("invalid projection released", err)
			}
		})
	}
}
