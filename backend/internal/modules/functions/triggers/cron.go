package triggers

import (
	"context"
	"strconv"
	"strings"
	"time"
)

type cronSpec struct {
	fields [5]map[int]bool
	wild   [5]bool
}

func parseCron(expr string) (cronSpec, error) {
	var c cronSpec
	parts := strings.Fields(expr)
	if len(expr) > 100 || len(parts) != 5 {
		return c, ErrInvalid
	}
	bounds := [][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}
	for i, p := range parts {
		c.fields[i] = map[int]bool{}
		c.wild[i] = strings.HasPrefix(p, "*")
		for _, term := range strings.Split(p, ",") {
			split := strings.Split(term, "/")
			if len(split) > 2 || split[0] == "" {
				return c, ErrInvalid
			}
			step := 1
			var e error
			if len(split) == 2 {
				step, e = strconv.Atoi(split[1])
				if e != nil || step < 1 || step > bounds[i][1]-bounds[i][0]+1 {
					return c, ErrInvalid
				}
			}
			lo, hi := bounds[i][0], bounds[i][1]
			if split[0] != "*" {
				r := strings.Split(split[0], "-")
				if len(r) > 2 {
					return c, ErrInvalid
				}
				lo, e = strconv.Atoi(r[0])
				if e != nil {
					return c, ErrInvalid
				}
				hi = lo
				if len(r) == 2 {
					hi, e = strconv.Atoi(r[1])
					if e != nil {
						return c, ErrInvalid
					}
				} else if len(split) == 2 {
					hi = bounds[i][1]
				}
			}
			if lo < bounds[i][0] || hi > bounds[i][1] || lo > hi {
				return c, ErrInvalid
			}
			for v := lo; v <= hi; v += step {
				n := v
				if i == 4 && v == 7 {
					n = 0
				}
				c.fields[i][n] = true
			}
		}
		if len(c.fields[i]) == 0 {
			return c, ErrInvalid
		}
	}
	return c, nil
}
func (c cronSpec) matches(t time.Time) bool {
	if !c.fields[0][t.Minute()] || !c.fields[1][t.Hour()] || !c.fields[3][int(t.Month())] {
		return false
	}
	dom, dow := c.fields[2][t.Day()], c.fields[4][int(t.Weekday())]
	if c.wild[2] || c.wild[4] {
		return dom && dow
	}
	return dom || dow
}

// Iterate physical UTC minutes: DST gaps produce no occurrence and repeated
// local minutes have distinct UTC occurrences. No local-wall-clock dedupe key.
// Bounded five-year search supports leap days; cancellation checked every1024.
func (c cronSpec) next(ctx context.Context, after time.Time, loc *time.Location) (time.Time, error) {
	t := after.UTC().Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < 5*366*24*60; i++ {
		if i%1024 == 0 {
			if ctx.Err() != nil {
				return time.Time{}, ErrUnavailable
			}
		}
		if c.matches(t.In(loc)) {
			return t, nil
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}, ErrInvalid
}
func (c cronSpec) latest(ctx context.Context, now, notBefore time.Time, loc *time.Location) (time.Time, error) {
	t := now.UTC().Truncate(time.Minute)
	for i := 0; i < 5*366*24*60 && !t.Before(notBefore); i++ {
		if i%1024 == 0 && ctx.Err() != nil {
			return time.Time{}, ErrUnavailable
		}
		if c.matches(t.In(loc)) {
			return t, nil
		}
		t = t.Add(-time.Minute)
	}
	return time.Time{}, ErrInvalid
}
func validateSchedule(r SchedulePut) (cronSpec, *time.Location, error) {
	c, e := parseCron(r.Cron)
	if e != nil {
		return c, nil, e
	}
	if len(r.Timezone) > 100 || r.Timezone == "" || r.Timezone == "Local" || r.ExpectedRevision < 0 || (r.Overlap != "skip" && r.Overlap != "queue") || r.Misfire != "coalesce_latest" {
		return c, nil, ErrInvalid
	}
	loc, e := time.LoadLocation(r.Timezone)
	if e != nil {
		return c, nil, ErrInvalid
	}
	return c, loc, nil
}
