package model

import "time"

// Write-time sentinel values a caller can embed in a document's data payload,
// documented in docs/database.md (§8 Data Types — ServerTimestamp, Increment)
// and used by the SDK's serverTimestamp()/increment() helpers
// (supersosdk/src/database/types.ts). Resolved server-side by
// ResolveSentinels before a document is persisted — the caller-supplied
// string/object is never stored verbatim.
const (
	// SentinelServerTimestamp, when a field's value is exactly this string,
	// is replaced with the server's current UTC time.
	SentinelServerTimestamp = "__server_timestamp__"
	// sentinelIncrementKey is the single key of the {"__increment__": N}
	// object sentinel — the field is set to (its current stored value, or 0
	// if missing/non-numeric/no existing document) plus N.
	sentinelIncrementKey = "__increment__"
)

// ResolveSentinels walks data recursively (through nested objects; array
// elements are left untouched — no sentinel use case documented for that
// today) and resolves every ServerTimestamp/Increment sentinel it finds.
// existing is the document's current stored data (nil on Create, where
// there is no current value — an Increment sentinel with no existing
// document behaves as if the current value were 0, matching the
// Firestore-style convention this platform's docs describe elsewhere for
// missing fields).
//
// Returns a new map; the input data is not mutated, so a caller that holds
// onto its own reference to the original payload (e.g. for an error message)
// is unaffected.
func ResolveSentinels(data map[string]interface{}, existing map[string]interface{}, now time.Time) map[string]interface{} {
	if data == nil {
		return nil
	}
	// FormatTimestamp (timeformat.go) is this module's single canonical
	// timestamp string — RFC3339 with fixed millisecond precision, always
	// normalized to UTC regardless of now's Location. Previously this used
	// a bare, second-precision `"...Z"` literal duplicated independently of
	// the handler layer's own (also-since-consolidated) formatting.
	resolvedAt := FormatTimestamp(now)

	out := make(map[string]interface{}, len(data))
	for k, v := range data {
		switch val := v.(type) {
		case string:
			if val == SentinelServerTimestamp {
				out[k] = resolvedAt
			} else {
				out[k] = val
			}

		case map[string]interface{}:
			if delta, ok := incrementDelta(val); ok {
				out[k] = resolveIncrement(existing, k, delta)
				continue
			}
			var nestedExisting map[string]interface{}
			if existing != nil {
				if e, ok := existing[k].(map[string]interface{}); ok {
					nestedExisting = e
				}
			}
			out[k] = ResolveSentinels(val, nestedExisting, now)

		default:
			out[k] = v
		}
	}
	return out
}

// incrementDelta reports whether v is exactly {"__increment__": <number>}
// and, if so, returns the numeric delta. JSON numbers decode to float64
// through encoding/json's default map[string]interface{} unmarshaling,
// which is what every caller here (BodyParser, json.Unmarshal) uses.
func incrementDelta(v map[string]interface{}) (float64, bool) {
	if len(v) != 1 {
		return 0, false
	}
	raw, ok := v[sentinelIncrementKey]
	if !ok {
		return 0, false
	}
	n, ok := raw.(float64)
	return n, ok
}

// resolveIncrement computes the new value for an Increment sentinel at key,
// against existing's current value. Missing existing document, missing
// field, or a non-numeric current value are all treated as a current value
// of 0 — the same "missing/mismatched is excluded, never an error" posture
// query_repository.go's safeNumericExpr already uses for reads.
func resolveIncrement(existing map[string]interface{}, key string, delta float64) float64 {
	if existing == nil {
		return delta
	}
	cur, ok := existing[key]
	if !ok {
		return delta
	}
	n, ok := cur.(float64)
	if !ok {
		return delta
	}
	return n + delta
}
