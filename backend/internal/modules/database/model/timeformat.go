package model

import "time"

// ── Database Time Architecture ──────────────────────────────────────────
//
// This file is the SINGLE place a server-managed time.Time is converted to
// its wire (JSON string) representation anywhere in the database module —
// documents, collections, indexes, audit logs, rules, saved queries, query
// history. See docs/database.md's "Database Time Architecture" section for
// the full rationale; the short version:
//
//  1. The backend stores every timestamp as PostgreSQL TIMESTAMPTZ (already
//     the case for every table in this module — see migrations/*.sql) and
//     works with it internally as UTC.
//  2. FormatTimestamp is the ONLY function that turns a time.Time into the
//     string every handler puts on the wire. It always calls .UTC() itself,
//     rather than trusting that every caller/repository/driver already
//     attached a UTC Location — so there is exactly one place this
//     normalization can ever be missing, not fifteen.
//  3. The format is fixed-precision ISO-8601 (RFC3339 with exactly three
//     fractional digits — e.g. "2026-07-29T19:29:22.748Z"), matching the
//     shape JavaScript's Date.toISOString() produces for client-supplied
//     timestamps, so server metadata and client document-data timestamps
//     are visually/structurally consistent even though they mean different
//     things (see Principle 3 / the Time Architecture doc section).
//  4. `Z07:00` is a real Go timezone verb, not a literal character — if a
//     time.Time ever carried a non-UTC offset (it shouldn't, but this
//     function no longer has to assume that), the output would honestly
//     show that offset instead of silently mislabeling a wall-clock value
//     as UTC. This replaces the module's previous per-call-site pattern of
//     `t.Format("2006-01-02T15:04:05Z")` — a literal, unconditional "Z"
//     appended regardless of the value's actual Location — with a format
//     that cannot lie about its own timezone.

// ISO8601 is this module's single canonical timestamp format.
const ISO8601 = "2006-01-02T15:04:05.000Z07:00"

// FormatTimestamp converts a server-managed time.Time (created_at,
// updated_at, etc.) into its canonical wire string. Always normalizes to UTC
// first — safe to call regardless of what Location the value already has.
func FormatTimestamp(t time.Time) string {
	return t.UTC().Format(ISO8601)
}

// FormatTimestampPtr formats an optional server-managed timestamp
// (deleted_at, last_used_at, deployed_at, ...), returning nil when t is nil
// so the field is omitted from the JSON response exactly as before.
func FormatTimestampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := FormatTimestamp(*t)
	return &s
}
