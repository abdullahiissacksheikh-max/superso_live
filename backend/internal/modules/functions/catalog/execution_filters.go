package catalog

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Exact UTC strings bind the cursor; rounded values are only SQL grid bounds.
type executionFilters struct {
	deployment, from, to string
	sqlFrom, sqlTo       time.Time
}

var historyTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-][0-9]{2}:[0-9]{2})$`)

func historyTime(raw string) (time.Time, time.Time, error) {
	if len(raw) > 35 || !historyTimestamp.MatchString(raw) {
		return time.Time{}, time.Time{}, ErrInvalid
	}
	if raw[len(raw)-1] != 'Z' {
		offset := raw[len(raw)-6:]
		if offset[1:3] > "23" || offset[4:6] > "59" {
			return time.Time{}, time.Time{}, ErrInvalid
		}
	}
	exact, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil || exact.Year() < 1 {
		return time.Time{}, time.Time{}, ErrInvalid
	}
	exact = exact.UTC()
	if exact.Year() < 1 || exact.Year() > 9999 {
		return time.Time{}, time.Time{}, ErrInvalid
	}
	rounded := exact
	if remainder := exact.Nanosecond() % 1000; remainder != 0 {
		rounded = exact.Add(time.Duration(1000 - remainder))
	}
	if rounded.Year() < 1 || rounded.Year() > 9999 {
		return time.Time{}, time.Time{}, ErrInvalid
	}
	return exact, rounded, nil
}

func normalizeExecutionFilters(kind Kind, o Options) (executionFilters, error) {
	var f executionFilters
	if o.DeploymentID == "" && o.From == "" && o.To == "" {
		return f, nil
	}
	if kind != Executions {
		return f, ErrInvalid
	}
	if o.DeploymentID != "" {
		id, err := uuid.Parse(o.DeploymentID)
		if err != nil || id == uuid.Nil || len(o.DeploymentID) != 36 || !strings.EqualFold(id.String(), o.DeploymentID) {
			return f, ErrInvalid
		}
		f.deployment = id.String()
	}
	if o.From == "" && o.To == "" {
		return f, nil
	}
	if o.From == "" || o.To == "" {
		return f, ErrInvalid
	}
	from, sqlFrom, err := historyTime(o.From)
	if err != nil {
		return f, err
	}
	to, sqlTo, err := historyTime(o.To)
	if err != nil {
		return f, err
	}
	if !from.Before(to) {
		return f, ErrInvalid
	}
	f.from, f.to = from.Format(time.RFC3339Nano), to.Format(time.RFC3339Nano)
	f.sqlFrom, f.sqlTo = sqlFrom, sqlTo
	return f, nil
}
