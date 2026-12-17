package managementcore

import (
	"context"
	"database/sql"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

func (a *Adapter) readIndex(ctx context.Context, tx *sql.Tx, p uuid.UUID, route string, query url.Values) (any, string, error) {
	if a.Indexes == nil {
		return nil, "", problem(503, "MANAGEMENT_UNAVAILABLE")
	}
	if route == "/database/indexes" {
		return a.Indexes.ListTx(ctx, tx, p, query)
	}
	if len(query) > 0 {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) < 3 || len(parts) > 4 {
		return nil, "", problem(404, "RESOURCE_NOT_FOUND")
	}
	id, err := uuid.Parse(parts[2])
	if err != nil {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	var value IndexView
	if len(parts) == 4 {
		if parts[3] != "status" {
			return nil, "", problem(404, "RESOURCE_NOT_FOUND")
		}
		value, err = a.Indexes.Status(ctx, tx, p, id)
	} else {
		value, err = a.Indexes.GetTx(ctx, tx, p, id)
	}
	if err != nil {
		return nil, "", err
	}
	// Resource GET supplies the revision consumed by mutation If-Match. Status
	// polling has a separate observational ETag, including fresh physical state.
	if len(parts) == 3 {
		return value, value.Revision, nil
	}
	hash, err := contentDigest(value)
	return value, hash, err
}
