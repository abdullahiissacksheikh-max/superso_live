// Package service assembles Analytics responses from the read-only sources.
//
// Reliability rules:
//   - Each source is queried independently. A failing source is reported
//     with status "error" and null counts and is excluded from totals; the
//     response is marked partial. Failures are never turned into zeros.
//   - A service without a per-event table is reported as "unavailable" with a
//     reason — distinct from a measured zero.
//   - Every query is scoped to the project and bounded by the validated range.
package service

import (
	"context"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"superso.io/core/internal/modules/analytics/dto"
	anErrors "superso.io/core/internal/modules/analytics/errors"
	"superso.io/core/internal/modules/analytics/model"
	"superso.io/core/internal/modules/analytics/repository"
	"superso.io/core/internal/modules/analytics/validator"
)

// maxConcurrentQueries bounds parallel source queries per request (the
// shared connection pool holds 25 connections).
const maxConcurrentQueries = 4

// queryFailedMessage is the only error text exposed for a failed source.
const queryFailedMessage = "this source could not be read; totals exclude it"

// ProjectContext is the project information the response echoes.
type ProjectContext struct {
	ID          uuid.UUID
	Environment string
	Timezone    string
}

// Service builds Analytics responses.
type Service interface {
	Sources() []model.Source
	// TimezoneSupported reports whether the database can bucket in name.
	TimezoneSupported(ctx context.Context, name string) (bool, error)
	Overview(ctx context.Context, p ProjectContext, r model.Range, services []string) (*dto.OverviewResponse, error)
	Activity(ctx context.Context, p ProjectContext, r model.Range, services []string, outcome string, limit, offset int) (*dto.ActivityResponse, error)
}

type service struct {
	repo    repository.Repository
	sources []model.Source
	now     func() time.Time
}

// New constructs the Service. sources is normally model.DefaultSources().
func New(repo repository.Repository, sources []model.Source) Service {
	return &service{repo: repo, sources: sources, now: time.Now}
}

func (s *service) Sources() []model.Source { return s.sources }

func (s *service) TimezoneSupported(ctx context.Context, name string) (bool, error) {
	return s.repo.TimezoneSupported(ctx, name)
}

func (s *service) selected(services []string) []model.Source {
	if len(services) == 0 {
		return s.sources
	}
	want := map[string]bool{}
	for _, n := range services {
		want[n] = true
	}
	var out []model.Source
	for _, src := range s.sources {
		if want[src.Service] {
			out = append(out, src)
		}
	}
	return out
}

func rangeInfo(r model.Range) dto.RangeInfo {
	return dto.RangeInfo{
		From: r.From.UTC().Format(time.RFC3339), To: r.To.UTC().Format(time.RFC3339),
		Timezone: r.TimezoneName, TimezoneFallback: r.TimezoneFallback, Bucket: r.Bucket,
	}
}

// forEach runs fn for every source concurrently (bounded).
func forEach(srcs []model.Source, fn func(i int, src model.Source)) {
	sem := make(chan struct{}, maxConcurrentQueries)
	var wg sync.WaitGroup
	for i, src := range srcs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, src model.Source) {
			defer func() { <-sem; wg.Done() }()
			fn(i, src)
		}(i, src)
	}
	wg.Wait()
}

func i64(v int64) *int64 { return &v }

func (s *service) Overview(ctx context.Context, p ProjectContext, r model.Range, services []string) (*dto.OverviewResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.QueryTimeout)
	defer cancel()

	srcs := s.selected(services)
	series := make([][]model.SeriesPoint, len(srcs))
	errs := make([]error, len(srcs))
	var available []model.Source
	for _, src := range srcs {
		if src.Available() {
			available = append(available, src)
		}
	}
	idx := map[string]int{}
	for i, src := range srcs {
		idx[src.Service] = i
	}
	forEach(available, func(_ int, src model.Source) {
		i := idx[src.Service]
		series[i], errs[i] = s.repo.Series(ctx, src, p.ID, r)
	})

	// End users come from Authentication; computed when it is included.
	var endUsers *model.EndUserStats
	endUsersStatus := "not_requested"
	if _, ok := idx[model.ServiceAuth]; ok {
		eu, err := s.repo.EndUsers(ctx, p.ID, r)
		if err != nil {
			slog.Error("analytics: end-user query failed", "project_id", p.ID, "error", err)
			endUsersStatus = model.StatusError
		} else {
			endUsers, endUsersStatus = &eu, model.StatusOK
		}
	}

	resp := &dto.OverviewResponse{
		Range:       rangeInfo(r),
		Project:     dto.ProjectInfo{Environment: p.Environment, Timezone: p.Timezone},
		GeneratedAt: s.now().UTC().Format(time.RFC3339),
	}
	resp.KPIs.EndUsersStatus = endUsersStatus
	if endUsers != nil {
		resp.KPIs.ActiveEndUsers, resp.KPIs.NewEndUsers = i64(endUsers.Active), i64(endUsers.New)
	}
	if endUsersStatus == model.StatusError {
		resp.Partial = true
	}

	starts := validator.BucketStarts(r)
	buckets := make(map[int64]*dto.SeriesPoint, len(starts))
	var order []int64
	addBucket := func(t time.Time) *dto.SeriesPoint {
		k := t.Unix()
		if b, ok := buckets[k]; ok {
			return b
		}
		b := &dto.SeriesPoint{BucketStart: t.UTC().Format(time.RFC3339), ByService: map[string]int64{}}
		buckets[k] = b
		order = append(order, k)
		return b
	}
	for _, t := range starts {
		addBucket(t)
	}

	okCount, availableCount, okTracked := 0, 0, 0
	var total, tracked, succ, fail int64
	var okServices []string
	for i, src := range srcs {
		st := dto.ServiceStat{
			Service: src.Service, Label: src.Label, Source: src.Table,
			OutcomeTracked: src.OutcomeTracked(), Description: src.Description,
			OutcomeNote: src.OutcomeNote, UnavailableReason: src.UnavailableReason,
		}
		switch {
		case !src.Available():
			st.Status = model.StatusUnavailable
		case errs[i] != nil:
			availableCount++
			st.Status, st.Error = model.StatusError, queryFailedMessage
			resp.Partial = true
			slog.Error("analytics: source query failed", "project_id", p.ID, "service", src.Service, "error", errs[i])
		default:
			availableCount++
			okCount++
			okServices = append(okServices, src.Service)
			st.Status = model.StatusOK
			var ev, sc, fl int64
			for _, pt := range series[i] {
				ev += pt.Events
				sc += pt.Successes
				fl += pt.Failures
				b := addBucket(pt.Bucket)
				b.Events += pt.Events
				b.Successes += pt.Successes
				b.Failures += pt.Failures
				b.ByService[src.Service] += pt.Events
			}
			st.Events = i64(ev)
			if src.OutcomeTracked() {
				okTracked++
				st.Successes, st.Failures = i64(sc), i64(fl)
				tracked += ev
				succ += sc
				fail += fl
			}
			total += ev
		}
		resp.Services = append(resp.Services, st)
	}
	if availableCount > 0 && okCount == 0 {
		return nil, anErrors.ErrAllSourcesFailed
	}
	if okCount > 0 {
		resp.KPIs.TotalEvents = i64(total)
	}
	if okTracked > 0 {
		resp.KPIs.OutcomeTrackedEvents, resp.KPIs.Successes, resp.KPIs.Failures = i64(tracked), i64(succ), i64(fail)
		if d := succ + fail; d > 0 {
			rate := float64(fail) / float64(d)
			resp.KPIs.FailureRate = &rate
		}
	}
	// Every readable service reports a measured value (zero included) in
	// every bucket.
	for _, k := range order {
		for _, svc := range okServices {
			if _, ok := buckets[k].ByService[svc]; !ok {
				buckets[k].ByService[svc] = 0
			}
		}
	}

	sort.Slice(order, func(a, b int) bool { return order[a] < order[b] })
	resp.Series = make([]dto.SeriesPoint, 0, len(order))
	for _, k := range order {
		resp.Series = append(resp.Series, *buckets[k])
	}
	return resp, nil
}

func (s *service) Activity(ctx context.Context, p ProjectContext, r model.Range, services []string, outcome string, limit, offset int) (*dto.ActivityResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.QueryTimeout)
	defer cancel()

	resp := &dto.ActivityResponse{Range: rangeInfo(r), Limit: limit, Offset: offset, Items: []dto.ActivityItem{}}
	var query []model.Source
	for _, src := range s.selected(services) {
		switch {
		case !src.Available():
			resp.Sources = append(resp.Sources, dto.SourceStatus{Service: src.Service, Status: model.StatusUnavailable, Reason: src.UnavailableReason})
		case outcome != "" && !src.OutcomeTracked():
			resp.Sources = append(resp.Sources, dto.SourceStatus{Service: src.Service, Status: "excluded", Reason: "this source does not record success or failure"})
		default:
			query = append(query, src)
		}
	}

	// Each source returns its newest offset+limit+1 rows; merging them gives
	// the exact page across sources.
	want := offset + limit + 1
	rows := make([][]model.ActivityRow, len(query))
	errs := make([]error, len(query))
	forEach(query, func(i int, src model.Source) {
		rows[i], errs[i] = s.repo.Activity(ctx, src, p.ID, r, outcome, want)
	})

	var merged []model.ActivityRow
	okCount := 0
	for i, src := range query {
		if errs[i] != nil {
			resp.Partial = true
			resp.Sources = append(resp.Sources, dto.SourceStatus{Service: src.Service, Status: model.StatusError, Reason: queryFailedMessage})
			slog.Error("analytics: activity query failed", "project_id", p.ID, "service", src.Service, "error", errs[i])
			continue
		}
		okCount++
		resp.Sources = append(resp.Sources, dto.SourceStatus{Service: src.Service, Status: model.StatusOK})
		merged = append(merged, rows[i]...)
	}
	if len(query) > 0 && okCount == 0 {
		return nil, anErrors.ErrAllSourcesFailed
	}
	SortActivity(merged)

	end := offset + limit
	resp.HasMore = len(merged) > end
	if offset < len(merged) {
		if end > len(merged) {
			end = len(merged)
		}
		for _, a := range merged[offset:end] {
			resp.Items = append(resp.Items, dto.ActivityItem{
				ID: a.Service + ":" + a.ID, OccurredAt: a.OccurredAt.UTC().Format(time.RFC3339Nano),
				Service: a.Service, Action: a.Action, Detail: a.Detail, Outcome: a.Outcome,
			})
		}
	}
	return resp, nil
}

// SortActivity orders rows newest first with a stable, total tie-break.
func SortActivity(rows []model.ActivityRow) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if !a.OccurredAt.Equal(b.OccurredAt) {
			return a.OccurredAt.After(b.OccurredAt)
		}
		if a.Service != b.Service {
			return a.Service < b.Service
		}
		return a.ID > b.ID
	})
}
