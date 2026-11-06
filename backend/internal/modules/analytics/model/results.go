package model

import "time"

// Bucket granularities.
const (
	BucketHour = "hour"
	BucketDay  = "day"
)

// Outcome values.
const (
	OutcomeSuccess    = "success"
	OutcomeFailure    = "failure"
	OutcomeOther      = "other"       // tracked source, row neither success nor failure
	OutcomeNotTracked = "not_tracked" // source does not record outcomes
)

// Source status values.
const (
	StatusOK          = "ok"
	StatusError       = "error"
	StatusUnavailable = "unavailable"
)

// Range is a validated, project-scoped query window [From, To).
type Range struct {
	From             time.Time
	To               time.Time
	Location         *time.Location
	TimezoneName     string
	TimezoneFallback bool // the project timezone was invalid; UTC used
	Bucket           string
}

// SeriesPoint is one bucket of one source.
type SeriesPoint struct {
	Bucket    time.Time
	Events    int64
	Successes int64
	Failures  int64
}

// ActivityRow is one safe activity record.
type ActivityRow struct {
	ID         string
	OccurredAt time.Time
	Service    string
	Action     string
	Detail     string
	Outcome    string
}

// EndUserStats are end-user counts in a range.
type EndUserStats struct {
	Active int64 // distinct users with recorded auth activity
	New    int64 // auth_users rows created in the range
}
