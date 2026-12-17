// Package function is an authored compile fixture only. The isolated builder
// substitutes the validated tenant module's package function during generation.
package function

import (
	"context"
	"encoding/json"
)

func Handler(ctx context.Context, input json.RawMessage) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return map[string]any{"fixture": true}, nil
}
