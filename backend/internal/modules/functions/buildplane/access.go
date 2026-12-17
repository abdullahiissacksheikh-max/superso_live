package buildplane

import (
	"context"
	"database/sql"
)

type sourceAccessKey struct{}
type sourceAccess struct {
	tx        *sql.Tx
	operation string
	spec      ObjectSpec
}

func forSource(ctx context.Context, tx *sql.Tx, operation string, spec ObjectSpec) context.Context {
	return context.WithValue(ctx, sourceAccessKey{}, sourceAccess{tx, operation, spec})
}

// CurrentSource is visible only during native buildplane gateway calls.
func CurrentSource(ctx context.Context) (*sql.Tx, string, ObjectSpec) {
	v, _ := ctx.Value(sourceAccessKey{}).(sourceAccess)
	return v.tx, v.operation, v.spec
}
