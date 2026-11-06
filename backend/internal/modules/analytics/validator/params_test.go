package validator

import (
	"testing"
	"time"

	"superso.io/core/internal/modules/analytics/model"
)

var now = time.Date(2026, 11, 3, 15, 30, 0, 0, time.UTC)

func TestDefaultRangeIsLast7DaysDaily(t *testing.T) {
	r, errs := ParseRange("", "", "UTC", now)
	if errs != nil {
		t.Fatal(errs)
	}
	if !r.To.Equal(now) || r.To.Sub(r.From) != 7*24*time.Hour || r.Bucket != model.BucketDay {
		t.Fatalf("%+v", r)
	}
}

func TestDateBoundsUseProjectTimezoneAndInclusiveEnd(t *testing.T) {
	r, errs := ParseRange("2026-11-01", "2026-11-02", "Africa/Nairobi", now)
	if errs != nil {
		t.Fatal(errs)
	}
	// Nairobi is UTC+3: 2026-11-01 00:00 local = 2026-10-31 21:00 UTC; the end
	// date is inclusive, so the window ends 2026-11-03 00:00 local.
	if r.From != time.Date(2026, 10, 31, 21, 0, 0, 0, time.UTC) || r.To != time.Date(2026, 11, 2, 21, 0, 0, 0, time.UTC) {
		t.Fatalf("from=%v to=%v", r.From, r.To)
	}
	if r.Bucket != model.BucketHour || r.TimezoneName != "Africa/Nairobi" || r.TimezoneFallback {
		t.Fatalf("%+v", r)
	}
}

func TestRFC3339Accepted(t *testing.T) {
	r, errs := ParseRange("2026-11-03T10:00:00Z", "2026-11-03T12:00:00+00:00", "UTC", now)
	if errs != nil || r.To.Sub(r.From) != 2*time.Hour || r.Bucket != model.BucketHour {
		t.Fatalf("%+v %v", r, errs)
	}
}

func TestBucketSwitchesToDailyAbove48Hours(t *testing.T) {
	r, _ := ParseRange("2026-11-01T00:00:00Z", "2026-11-03T00:00:00Z", "UTC", now)
	if r.Bucket != model.BucketHour {
		t.Fatal("exactly 48h must be hourly")
	}
	r, _ = ParseRange("2026-11-01T00:00:00Z", "2026-11-03T00:00:01Z", "UTC", now)
	if r.Bucket != model.BucketDay {
		t.Fatal(">48h must be daily")
	}
}

func TestInvalidRangesRejected(t *testing.T) {
	cases := map[string][2]string{
		"garbage from":   {"yesterday", ""},
		"garbage to":     {"", "2026/11/01"},
		"from after to":  {"2026-11-02", "2026-11-01"},
		"equal bounds":   {"2026-11-01T00:00:00Z", "2026-11-01T00:00:00Z"},
		"over 90 days":   {"2026-01-01", "2026-11-01"},
		"far future end": {"2026-11-01", "2026-12-31"},
	}
	for name, c := range cases {
		if _, errs := ParseRange(c[0], c[1], "UTC", now); len(errs) == 0 {
			t.Errorf("%s: expected a validation error", name)
		}
	}
	if _, errs := ParseRange("2026-08-05T15:30:00Z", "2026-11-03T15:30:00Z", "UTC", now); errs != nil {
		t.Errorf("exactly 90 days must be accepted: %v", errs)
	}
}

func TestInvalidTimezoneFallsBackToUTCAndIsFlagged(t *testing.T) {
	for _, tz := range []string{"", "Not/AZone"} {
		r, errs := ParseRange("", "", tz, now)
		if errs != nil || r.TimezoneName != "UTC" || !r.TimezoneFallback {
			t.Fatalf("%q: %+v %v", tz, r, errs)
		}
	}
}

func TestBucketStartsCoverRangeWithoutGaps(t *testing.T) {
	r, _ := ParseRange("2026-11-01", "2026-11-03", "Africa/Nairobi", now.Add(48*time.Hour))
	got := BucketStarts(r)
	if len(got) != 3 {
		t.Fatalf("want 3 daily buckets, got %d", len(got))
	}
	if got[0] != r.From || got[2] != time.Date(2026, 11, 2, 21, 0, 0, 0, time.UTC) {
		t.Fatalf("%v", got)
	}
	h, _ := ParseRange("2026-11-03T10:30:00Z", "2026-11-03T13:00:00Z", "UTC", now)
	hb := BucketStarts(h)
	// 10:00 (partial), 11:00, 12:00
	if len(hb) != 3 || hb[0] != time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC) {
		t.Fatalf("%v", hb)
	}
}

func TestBucketStartsAcrossDSTAreLocalMidnights(t *testing.T) {
	// America/New_York leaves DST on 2026-11-01.
	r, errs := ParseRange("2026-10-31", "2026-11-02", "America/New_York", now)
	if errs != nil {
		t.Fatal(errs)
	}
	ny, _ := time.LoadLocation("America/New_York")
	for _, b := range BucketStarts(r) {
		l := b.In(ny)
		if l.Hour() != 0 || l.Minute() != 0 {
			t.Fatalf("bucket %v is not local midnight", l)
		}
	}
}

func TestServicesOutcomePage(t *testing.T) {
	srcs := model.DefaultSources()
	s, errs := ParseServices(" ai, database ,ai", srcs)
	if errs != nil || len(s) != 2 || s[0] != "ai" || s[1] != "database" {
		t.Fatalf("%v %v", s, errs)
	}
	if _, errs := ParseServices("ai,logs", srcs); errs == nil {
		t.Fatal("unknown service must be rejected")
	}
	if s, errs := ParseServices("", srcs); s != nil || errs != nil {
		t.Fatal("empty = all")
	}
	if _, errs := ParseOutcome("other"); errs == nil {
		t.Fatal("bad outcome accepted")
	}
	if o, errs := ParseOutcome("failure"); errs != nil || o != "failure" {
		t.Fatal("failure rejected")
	}
	if l, o, errs := ParsePage("", ""); errs != nil || l != DefaultPageSize || o != 0 {
		t.Fatal("defaults")
	}
	for _, c := range [][2]string{{"0", ""}, {"101", ""}, {"x", ""}, {"", "-1"}, {"", "5001"}} {
		if _, _, errs := ParsePage(c[0], c[1]); errs == nil {
			t.Errorf("%v accepted", c)
		}
	}
	if l, o, errs := ParsePage("100", "5000"); errs != nil || l != 100 || o != 5000 {
		t.Fatal("upper bounds rejected")
	}
}

func TestDailyBucketsWhenMidnightDoesNotExist(t *testing.T) {
	// America/Havana jumps 00:00 → 01:00 on 2026-03-08; that day starts at
	// 01:00 CDT = 05:00Z (PostgreSQL's date_trunc gives the same instant).
	r, errs := ParseRange("2026-03-07", "2026-03-10", "America/Havana", time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC))
	if errs != nil {
		t.Fatal(errs)
	}
	got := BucketStarts(r)
	want := []time.Time{
		time.Date(2026, 3, 7, 5, 0, 0, 0, time.UTC),
		time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC),
		time.Date(2026, 3, 9, 4, 0, 0, 0, time.UTC),
		time.Date(2026, 3, 10, 4, 0, 0, 0, time.UTC),
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("bucket %d = %v, want %v (all %v)", i, got[i], want[i], got)
		}
	}
}
