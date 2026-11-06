// Package validator parses and bounds Analytics query parameters.
package validator

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // project timezones resolve even on hosts without zoneinfo

	"superso.io/core/internal/modules/analytics/model"
)

// Bounds.
const (
	MaxRange          = 90 * 24 * time.Hour
	DefaultRange      = 7 * 24 * time.Hour
	HourlyBucketLimit = 48 * time.Hour // ranges up to this use hourly buckets
	MaxFutureSkew     = 24 * time.Hour
	DefaultPageSize   = 50
	MaxPageSize       = 100
	MaxOffset         = 5000
)

// Errors maps a query parameter to a message (same shape as the Auth
// module's 422 validation errors).
type Errors map[string]string

// ResolveLocation returns the project's timezone, or UTC (fallback=true) when
// it is empty or unknown.
func ResolveLocation(name string) (*time.Location, string, bool) {
	// "Local" resolves to the server's zone in Go and is unknown to
	// PostgreSQL; it is never a valid project timezone for reporting.
	if strings.TrimSpace(name) == "" || strings.EqualFold(strings.TrimSpace(name), "Local") {
		return time.UTC, "UTC", true
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC, "UTC", true
	}
	return loc, name, false
}

// parseBound accepts RFC 3339 or YYYY-MM-DD (a local date in loc). A date used
// as the end bound is inclusive: it ends at the start of the following day.
func parseBound(v string, loc *time.Location, isEnd bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	d, err := time.ParseInLocation("2006-01-02", v, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("must be RFC 3339 or YYYY-MM-DD")
	}
	if isEnd {
		d = d.AddDate(0, 0, 1)
	}
	return d, nil
}

// ParseRange validates from/to for a project timezone. Defaults: the last 7
// days ending now. The window is [from, to), at most 90 days.
func ParseRange(fromStr, toStr, tzName string, now time.Time) (model.Range, Errors) {
	errs := Errors{}
	loc, name, fallback := ResolveLocation(tzName)
	r := model.Range{Location: loc, TimezoneName: name, TimezoneFallback: fallback}

	to := now
	if s := strings.TrimSpace(toStr); s != "" {
		t, err := parseBound(s, loc, true)
		if err != nil {
			errs["to"] = err.Error()
		} else {
			to = t
		}
	}
	from := to.Add(-DefaultRange)
	if s := strings.TrimSpace(fromStr); s != "" {
		t, err := parseBound(s, loc, false)
		if err != nil {
			errs["from"] = err.Error()
		} else {
			from = t
		}
	}
	if len(errs) > 0 {
		return r, errs
	}
	switch {
	case !from.Before(to):
		errs["from"] = "from must be before to"
	case to.Sub(from) > MaxRange+time.Hour: // +1h: a 90-day local range may span a DST change
		errs["to"] = "the range must be 90 days or shorter"
	case to.After(now.Add(MaxFutureSkew)):
		errs["to"] = "to must not be in the future"
	}
	if len(errs) > 0 {
		return r, errs
	}
	r.From, r.To = from.UTC(), to.UTC()
	r.Bucket = model.BucketDay
	if r.To.Sub(r.From) <= HourlyBucketLimit {
		r.Bucket = model.BucketHour
	}
	return r, nil
}

// ParseServices parses a comma-separated service list. Empty means all.
func ParseServices(v string, sources []model.Source) ([]string, Errors) {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil, nil
	}
	seen := map[string]bool{}
	var out []string
	for _, s := range strings.Split(v, ",") {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		if !model.KnownService(sources, s) {
			return nil, Errors{"services": fmt.Sprintf("unknown service %q", s)}
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
}

// ParseOutcome validates the activity outcome filter ("" = all).
func ParseOutcome(v string) (string, Errors) {
	switch v = strings.TrimSpace(v); v {
	case "", model.OutcomeSuccess, model.OutcomeFailure:
		return v, nil
	}
	return "", Errors{"outcome": "outcome must be 'success' or 'failure'"}
}

// ParsePage validates limit/offset.
func ParsePage(limitStr, offsetStr string) (int, int, Errors) {
	errs := Errors{}
	limit, offset := DefaultPageSize, 0
	if s := strings.TrimSpace(limitStr); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > MaxPageSize {
			errs["limit"] = fmt.Sprintf("limit must be between 1 and %d", MaxPageSize)
		} else {
			limit = n
		}
	}
	if s := strings.TrimSpace(offsetStr); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > MaxOffset {
			errs["offset"] = fmt.Sprintf("offset must be between 0 and %d", MaxOffset)
		} else {
			offset = n
		}
	}
	if len(errs) > 0 {
		return 0, 0, errs
	}
	return limit, offset, nil
}

// BucketStarts returns every bucket start in r, in the range's timezone, so
// buckets without events are reported as true zeros.
func BucketStarts(r model.Range) []time.Time {
	loc := r.Location
	if loc == nil {
		loc = time.UTC
	}
	l := r.From.In(loc)
	var out []time.Time
	if r.Bucket == model.BucketHour {
		cur := time.Date(l.Year(), l.Month(), l.Day(), l.Hour(), 0, 0, 0, loc)
		for i := 0; cur.Before(r.To) && i < 24*95; i++ {
			out = append(out, cur.UTC())
			cur = cur.Add(time.Hour)
		}
		return out
	}
	// Daily: step the calendar date, not the instant. Where clocks jump
	// forward at midnight (e.g. America/Havana), local 00:00 does not exist;
	// the day then starts at its first existing instant, as in PostgreSQL.
	y, m, d := l.Date()
	for i := 0; i < 95; i++ {
		day := time.Date(y, m, d+i, 12, 0, 0, 0, loc).Day()
		cur := time.Date(y, m, d+i, 0, 0, 0, 0, loc)
		for j := 0; cur.In(loc).Day() != day && j < 3; j++ {
			cur = cur.Add(time.Hour)
		}
		if !cur.Before(r.To) {
			break
		}
		out = append(out, cur.UTC())
	}
	return out
}
