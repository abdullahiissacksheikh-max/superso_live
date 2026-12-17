package control

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func retentionScanPages(t *testing.T) (Principal, uuid.UUID, []RetentionPlan) {
	t.Helper()
	p := Principal{ProjectID: uuid.New(), DeveloperID: uuid.New()}
	op, fid := uuid.New(), uuid.New()
	policy := Retention{30, 2}
	hash, err := retentionPlanSHA(policy)
	if err != nil {
		t.Fatal(err)
	}
	windowHash, err := retentionPlanSHA([]retentionWindowEntry{})
	if err != nil {
		t.Fatal(err)
	}
	stamp := RetentionPlanStamp{ProjectID: p.ProjectID, Environment: "development", FunctionID: fid, OperationID: op, Generation: 1, PolicyEpoch: 1, EffectivePolicySHA256: hash, VersionHeadNumber: 3, SuccessfulWindowSHA256: windowHash}
	pages := make([]RetentionPlan, 2)
	for i := range pages {
		number := int64(3 - i)
		next := number
		pages[i] = RetentionPlan{ProjectID: p.ProjectID, Environment: "development", FunctionID: fid, OperationID: op, OperationState: "pending", ObservedAt: time.Date(2026, 12, 14, 0, 0, i, 0, time.UTC), EffectivePolicy: policy, Stamp: stamp, ProtectedSuccessfulVersionIDs: []uuid.UUID{}, ReferenceEvaluation: "partial", AgeEvaluation: "not_evaluated", Versions: []RetentionVersionInspection{{VersionID: uuid.New(), BuildID: uuid.New(), ArtifactObjectID: uuid.New(), Number: number, Protection: RetentionUnknown, KnownReasons: []RetentionKnownReason{}, UnknownChecks: []RetentionUnknownCheck{RetentionReferencePartial, RetentionEpochUnverified, RetentionSettlementUnchecked}}}}
		if i == 0 {
			pages[i].HasMore = true
			pages[i].NextBeforeVersionNumber = &next
		}
	}
	return p, op, pages
}

func TestRetentionScanProgressAndDetachedObservations(t *testing.T) {
	p, op, pages := retentionScanPages(t)
	calls := 0
	read := func(ctx context.Context, got Principal, id uuid.UUID, o RetentionPlanOptions) (RetentionPlan, error) {
		if got != p || id != op || o.Limit != 1 {
			t.Fatal("scope/limit changed")
		}
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 10*time.Second {
			t.Fatal("missing finite deadline")
		}
		if calls == 0 {
			if o.BeforeVersionNumber != 0 || o.ExpectedStamp != nil {
				t.Fatal("first-page request")
			}
		} else {
			if o.BeforeVersionNumber != 3 || o.ExpectedStamp == nil || *o.ExpectedStamp != pages[0].Stamp {
				t.Fatal("continuation request")
			}
		}
		v := pages[calls]
		calls++
		return v, nil
	}
	got, err := scanRetention(context.Background(), p, op, RetentionScanOptions{1, 2}, read)
	if err != nil || got.VersionCount != 2 || len(got.Pages) != 2 || calls != 2 {
		t.Fatal(got, err, calls)
	}
	pages[0].Versions[0].UnknownChecks[0] = "mutated"
	if got.Pages[0].Versions[0].UnknownChecks[0] != RetentionReferencePartial {
		t.Fatal("retained reader alias")
	}
}

func TestRetentionScanInvalidOptionsNeverRead(t *testing.T) {
	p, op, _ := retentionScanPages(t)
	for _, o := range []RetentionScanOptions{{0, 1}, {101, 1}, {1, 0}, {1, 11}, {-1, 1}} {
		got, err := scanRetention(context.Background(), p, op, o, func(context.Context, Principal, uuid.UUID, RetentionPlanOptions) (RetentionPlan, error) {
			t.Fatal("invalid options read")
			return RetentionPlan{}, nil
		})
		if !errors.Is(err, ErrInvalid) || !reflect.DeepEqual(got, RetentionScan{}) {
			t.Fatal(got, err)
		}
	}
	var s *Store
	if _, err := s.ScanRetentionCleanup(context.Background(), p, op, RetentionScanOptions{1, 1}); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestRetentionScanFailureAndPageBudgetDiscardPartial(t *testing.T) {
	for _, failure := range []string{"reader_error", "budget"} {
		t.Run(failure, func(t *testing.T) {
			p, op, pages := retentionScanPages(t)
			calls := 0
			sentinel := errors.New("synthetic failure")
			max := 2
			if failure == "budget" {
				max = 1
			}
			got, err := scanRetention(context.Background(), p, op, RetentionScanOptions{1, max}, func(context.Context, Principal, uuid.UUID, RetentionPlanOptions) (RetentionPlan, error) {
				calls++
				if calls == 2 {
					return RetentionPlan{}, sentinel
				}
				return pages[0], nil
			})
			if err == nil || !reflect.DeepEqual(got, RetentionScan{}) || calls != max {
				t.Fatal(got, err, calls)
			}
			if failure == "reader_error" && !errors.Is(err, sentinel) {
				t.Fatal("lost reader error", err)
			}
		})
	}
}

func TestRetentionScanMalformedContinuationDenies(t *testing.T) {
	for _, change := range []string{"stamp", "policy", "scope", "duplicate", "ascending", "cursor", "empty", "clock", "unknown_checks", "authority_label"} {
		t.Run(change, func(t *testing.T) {
			p, op, pages := retentionScanPages(t)
			switch change {
			case "stamp":
				pages[1].Stamp.PolicyEpoch++
			case "policy":
				pages[1].EffectivePolicy.UnreferencedDays++
			case "scope":
				pages[1].FunctionID = uuid.New()
			case "duplicate":
				pages[1].Versions[0].VersionID = pages[0].Versions[0].VersionID
			case "ascending":
				pages[1].Versions[0].Number = 4
			case "cursor":
				n := int64(2)
				pages[1].NextBeforeVersionNumber = &n
			case "empty":
				pages[1].Versions = nil
			case "clock":
				pages[1].ObservedAt = pages[0].ObservedAt.Add(-time.Second)
			case "unknown_checks":
				pages[1].Versions[0].UnknownChecks = nil
			case "authority_label":
				pages[1].ReferenceEvaluation = "complete"
			}
			calls := 0
			got, err := scanRetention(context.Background(), p, op, RetentionScanOptions{1, 2}, func(context.Context, Principal, uuid.UUID, RetentionPlanOptions) (RetentionPlan, error) {
				v := pages[calls]
				calls++
				return v, nil
			})
			if err == nil || !reflect.DeepEqual(got, RetentionScan{}) {
				t.Fatal("partial/malformed success", got, err)
			}
		})
	}
}

func TestRetentionScanCancellationBeforeAndAfterRead(t *testing.T) {
	for _, when := range []string{"before", "after"} {
		t.Run(when, func(t *testing.T) {
			p, op, pages := retentionScanPages(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			if when == "before" {
				cancel()
			}
			got, err := scanRetention(ctx, p, op, RetentionScanOptions{1, 2}, func(context.Context, Principal, uuid.UUID, RetentionPlanOptions) (RetentionPlan, error) {
				calls++
				cancel()
				return pages[0], nil
			})
			if err == nil || !reflect.DeepEqual(got, RetentionScan{}) || (when == "before" && calls != 0) || (when == "after" && calls != 1) {
				t.Fatal(got, err, calls)
			}
		})
	}
}

func TestRetentionScanEmptyHistory(t *testing.T) {
	p, op, pages := retentionScanPages(t)
	page := pages[0]
	page.Versions = []RetentionVersionInspection{}
	page.Stamp.VersionHeadNumber = 0
	page.HasMore = false
	page.NextBeforeVersionNumber = nil
	got, err := scanRetention(context.Background(), p, op, RetentionScanOptions{1, 1}, func(context.Context, Principal, uuid.UUID, RetentionPlanOptions) (RetentionPlan, error) {
		return page, nil
	})
	if err != nil || len(got.Pages) != 1 || got.VersionCount != 0 {
		t.Fatal(got, err)
	}
}
