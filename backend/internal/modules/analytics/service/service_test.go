package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	anErrors "superso.io/core/internal/modules/analytics/errors"
	"superso.io/core/internal/modules/analytics/model"
	"superso.io/core/internal/modules/analytics/validator"
)

// fakeRepo returns canned data per service.
type fakeRepo struct {
	series   map[string][]model.SeriesPoint
	activity map[string][]model.ActivityRow
	fail     map[string]bool
	endFail  bool
	end      model.EndUserStats
	mu       sync.Mutex
	limits   map[string]int
}

func (f *fakeRepo) TimezoneSupported(context.Context, string) (bool, error) { return true, nil }

func (f *fakeRepo) Series(_ context.Context, src model.Source, _ uuid.UUID, _ model.Range) ([]model.SeriesPoint, error) {
	if f.fail[src.Service] {
		return nil, errors.New("boom")
	}
	return f.series[src.Service], nil
}

func (f *fakeRepo) Activity(_ context.Context, src model.Source, _ uuid.UUID, _ model.Range, outcome string, limit int) ([]model.ActivityRow, error) {
	if f.fail[src.Service] {
		return nil, errors.New("boom")
	}
	f.mu.Lock()
	if f.limits == nil {
		f.limits = map[string]int{}
	}
	f.limits[src.Service] = limit
	f.mu.Unlock()
	var out []model.ActivityRow
	for _, a := range f.activity[src.Service] {
		if outcome == "" || a.Outcome == outcome {
			out = append(out, a)
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeRepo) EndUsers(context.Context, uuid.UUID, model.Range) (model.EndUserStats, error) {
	if f.endFail {
		return model.EndUserStats{}, errors.New("boom")
	}
	return f.end, nil
}

var (
	now  = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	proj = ProjectContext{ID: uuid.New(), Environment: "development", Timezone: "UTC"}
)

func rng(t *testing.T) model.Range {
	r, errs := validator.ParseRange("2026-11-01", "2026-11-03", "UTC", now)
	if errs != nil {
		t.Fatal(errs)
	}
	return r
}

func day(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

func TestOverviewTotalsRatesAndZeroBuckets(t *testing.T) {
	f := &fakeRepo{
		series: map[string][]model.SeriesPoint{
			model.ServiceAuth: {{Bucket: day(1), Events: 4}},
			model.ServiceAI:   {{Bucket: day(1), Events: 3, Successes: 2, Failures: 1}, {Bucket: day(3), Events: 5, Successes: 5}},
			// payments: measured zero (no rows)
		},
		end: model.EndUserStats{Active: 2, New: 1},
	}
	svc := New(f, model.DefaultSources())
	out, err := svc.Overview(context.Background(), proj, rng(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	k := out.KPIs
	if *k.TotalEvents != 12 || *k.OutcomeTrackedEvents != 8 || *k.Successes != 7 || *k.Failures != 1 {
		t.Fatalf("kpis %+v", k)
	}
	if k.FailureRate == nil || *k.FailureRate != 1.0/8.0 {
		t.Fatalf("failure rate %v", k.FailureRate)
	}
	if *k.ActiveEndUsers != 2 || *k.NewEndUsers != 1 || k.EndUsersStatus != "ok" || out.Partial {
		t.Fatalf("%+v partial=%v", k, out.Partial)
	}
	if len(out.Series) != 3 {
		t.Fatalf("want 3 buckets (Nov 1-3), got %d", len(out.Series))
	}
	if out.Series[1].Events != 0 || out.Series[1].ByService[model.ServiceAI] != 0 {
		t.Fatalf("empty middle bucket must be a measured zero: %+v", out.Series[1])
	}
	if out.Series[2].ByService[model.ServiceAI] != 5 || out.Series[0].ByService[model.ServiceAuth] != 4 {
		t.Fatalf("%+v", out.Series)
	}
	for _, s := range out.Services {
		switch s.Service {
		case model.ServicePayments:
			if s.Status != "ok" || s.Events == nil || *s.Events != 0 {
				t.Fatalf("payments measured zero: %+v", s)
			}
		case model.ServiceAPIKeys:
			if s.Status != "unavailable" || s.Events != nil || s.UnavailableReason == "" {
				t.Fatalf("api keys must be unavailable, not zero: %+v", s)
			}
		case model.ServiceAuth:
			if s.OutcomeTracked || s.Successes != nil || s.Failures != nil {
				t.Fatalf("auth has no outcome: %+v", s)
			}
		}
	}
}

func TestOverviewNoOutcomeDataGivesNullRate(t *testing.T) {
	svc := New(&fakeRepo{}, model.DefaultSources())
	out, err := svc.Overview(context.Background(), proj, rng(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	if *out.KPIs.TotalEvents != 0 || *out.KPIs.Successes != 0 || out.KPIs.FailureRate != nil {
		t.Fatalf("%+v", out.KPIs)
	}
}

func TestOverviewSourceFailureIsPartialNotZero(t *testing.T) {
	f := &fakeRepo{
		series: map[string][]model.SeriesPoint{model.ServiceDatabase: {{Bucket: day(2), Events: 10}}},
		fail:   map[string]bool{model.ServiceAI: true},
	}
	out, err := New(f, model.DefaultSources()).Overview(context.Background(), proj, rng(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Partial || *out.KPIs.TotalEvents != 10 {
		t.Fatalf("partial=%v total=%d", out.Partial, *out.KPIs.TotalEvents)
	}
	for _, s := range out.Services {
		if s.Service == model.ServiceAI && (s.Status != "error" || s.Events != nil || s.Error == "") {
			t.Fatalf("failed source must be error with null counts: %+v", s)
		}
	}
	for _, b := range out.Series {
		if _, ok := b.ByService[model.ServiceAI]; ok {
			t.Fatal("failed source must not appear in the series")
		}
	}
}

func TestOverviewEndUserFailureIsNullAndPartial(t *testing.T) {
	out, err := New(&fakeRepo{endFail: true}, model.DefaultSources()).Overview(context.Background(), proj, rng(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Partial || out.KPIs.ActiveEndUsers != nil || out.KPIs.EndUsersStatus != "error" {
		t.Fatalf("%+v", out.KPIs)
	}
}

func TestOverviewAllSourcesFailed(t *testing.T) {
	f := &fakeRepo{fail: map[string]bool{model.ServiceAI: true}}
	if _, err := New(f, model.DefaultSources()).Overview(context.Background(), proj, rng(t), []string{"ai"}); !errors.Is(err, anErrors.ErrAllSourcesFailed) {
		t.Fatalf("want ErrAllSourcesFailed, got %v", err)
	}
}

func TestOverviewServiceFilter(t *testing.T) {
	f := &fakeRepo{series: map[string][]model.SeriesPoint{
		model.ServiceAI: {{Bucket: day(1), Events: 1, Successes: 1}}, model.ServiceAuth: {{Bucket: day(1), Events: 9}},
	}}
	out, err := New(f, model.DefaultSources()).Overview(context.Background(), proj, rng(t), []string{"ai"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Services) != 1 || *out.KPIs.TotalEvents != 1 || out.KPIs.EndUsersStatus != "not_requested" {
		t.Fatalf("%+v", out)
	}
}

func row(svc, id string, minute int, outcome string) model.ActivityRow {
	return model.ActivityRow{ID: id, Service: svc, OccurredAt: day(2).Add(time.Duration(minute) * time.Minute), Action: "x", Outcome: outcome}
}

func TestActivityMergedPaginationAcrossSources(t *testing.T) {
	f := &fakeRepo{activity: map[string][]model.ActivityRow{
		model.ServiceAI:       {row("ai", "a3", 50, "success"), row("ai", "a2", 30, "failure"), row("ai", "a1", 10, "success")},
		model.ServiceDatabase: {row("database", "d2", 40, "not_tracked"), row("database", "d1", 20, "not_tracked")},
	}}
	svc := New(f, model.DefaultSources())
	var ids []string
	for offset := 0; ; offset += 2 {
		out, err := svc.Activity(context.Background(), proj, rng(t), []string{"ai", "database"}, "", 2, offset)
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range out.Items {
			ids = append(ids, it.ID)
		}
		if !out.HasMore {
			break
		}
	}
	want := []string{"ai:a3", "database:d2", "ai:a2", "database:d1", "ai:a1"}
	if len(ids) != len(want) {
		t.Fatalf("got %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("got %v want %v", ids, want)
		}
	}
	if f.limits["ai"] != 4+2+1 {
		t.Fatalf("each source is bounded by offset+limit+1, got %d", f.limits["ai"])
	}
}

func TestActivityOutcomeFilterExcludesUntrackedSources(t *testing.T) {
	f := &fakeRepo{activity: map[string][]model.ActivityRow{
		model.ServiceAI:   {row("ai", "a2", 30, "failure"), row("ai", "a1", 10, "success")},
		model.ServiceAuth: {row("auth", "u1", 40, "not_tracked")},
	}}
	out, err := New(f, model.DefaultSources()).Activity(context.Background(), proj, rng(t), nil, "failure", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 1 || out.Items[0].ID != "ai:a2" {
		t.Fatalf("%+v", out.Items)
	}
	st := map[string]string{}
	for _, s := range out.Sources {
		st[s.Service] = s.Status
	}
	if st["auth"] != "excluded" || st["api_keys"] != "unavailable" || st["ai"] != "ok" {
		t.Fatalf("%v", st)
	}
}

func TestActivityPartialAndAllFailed(t *testing.T) {
	f := &fakeRepo{
		activity: map[string][]model.ActivityRow{model.ServiceAI: {row("ai", "a1", 10, "success")}},
		fail:     map[string]bool{model.ServiceDatabase: true},
	}
	out, err := New(f, model.DefaultSources()).Activity(context.Background(), proj, rng(t), []string{"ai", "database"}, "", 50, 0)
	if err != nil || !out.Partial || len(out.Items) != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	if _, err := New(f, model.DefaultSources()).Activity(context.Background(), proj, rng(t), []string{"database"}, "", 50, 0); !errors.Is(err, anErrors.ErrAllSourcesFailed) {
		t.Fatalf("want all-failed, got %v", err)
	}
}

func TestActivityOffsetBeyondEndIsEmpty(t *testing.T) {
	f := &fakeRepo{activity: map[string][]model.ActivityRow{model.ServiceAI: {row("ai", "a1", 10, "success")}}}
	out, err := New(f, model.DefaultSources()).Activity(context.Background(), proj, rng(t), []string{"ai"}, "", 50, 100)
	if err != nil || len(out.Items) != 0 || out.HasMore {
		t.Fatalf("%+v %v", out, err)
	}
}

func TestOverviewUntrackedSelectionHasNullOutcomeKPIs(t *testing.T) {
	f := &fakeRepo{series: map[string][]model.SeriesPoint{model.ServiceMedia: {{Bucket: day(1), Events: 4}}}}
	out, err := New(f, model.DefaultSources()).Overview(context.Background(), proj, rng(t), []string{"media"})
	if err != nil {
		t.Fatal(err)
	}
	k := out.KPIs
	if k.TotalEvents == nil || *k.TotalEvents != 4 || k.Successes != nil || k.Failures != nil || k.OutcomeTrackedEvents != nil || k.FailureRate != nil {
		t.Fatalf("outcome KPIs must be null for a service that records no outcomes: %+v", k)
	}
	out, err = New(f, model.DefaultSources()).Overview(context.Background(), proj, rng(t), []string{"api_keys"})
	if err != nil {
		t.Fatal(err)
	}
	if out.KPIs.TotalEvents != nil || out.Services[0].Status != "unavailable" {
		t.Fatalf("a selection with no data source must have null totals: %+v", out.KPIs)
	}
}
