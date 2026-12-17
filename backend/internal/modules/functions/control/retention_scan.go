package control

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"time"

	"github.com/google/uuid"
)

const retentionScanMaxPages = 10

// RetentionScanOptions has no defaults. Exhausting MaxPages is an error, not a
// successful truncated scan. This is an internal observation API only.
type RetentionScanOptions struct{ PageSize, MaxPages int }

// RetentionScan contains independent current observations, not one database
// snapshot, complete reachability proof, cleanup authority or deletion plan.
// References can change between pages without changing the planner stamp.
type RetentionScan struct {
	Pages        []RetentionPlan `json:"pages"`
	VersionCount int             `json:"version_count"`
}

type retentionPageReader func(context.Context, Principal, uuid.UUID, RetentionPlanOptions) (RetentionPlan, error)

// ScanRetentionCleanup retains the planner's owner/current-operation checks on
// every page. It performs no operation claim/completion or other row writes.
func (s *Store) ScanRetentionCleanup(ctx context.Context, p Principal, operation uuid.UUID, options RetentionScanOptions) (RetentionScan, error) {
	if s == nil || s.DB == nil {
		return RetentionScan{}, ErrUnavailable
	}
	return scanRetention(ctx, p, operation, options, s.PlanRetentionCleanup)
}

func scanRetention(ctx context.Context, p Principal, operation uuid.UUID, options RetentionScanOptions, read retentionPageReader) (RetentionScan, error) {
	empty := RetentionScan{}
	if ctx == nil || read == nil {
		return empty, ErrUnavailable
	}
	if !p.valid() || operation == uuid.Nil {
		return empty, ErrNotFound
	}
	if options.PageSize < 1 || options.PageSize > retentionPlanMaxRows || options.MaxPages < 1 || options.MaxPages > retentionScanMaxPages {
		return empty, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result := RetentionScan{Pages: make([]RetentionPlan, 0, options.MaxPages)}
	var stamp RetentionPlanStamp
	var policy Retention
	var window []uuid.UUID
	var previousTime time.Time
	var before int64
	seen := make(map[uuid.UUID]bool)
	for n := 0; n < options.MaxPages; n++ {
		if ctx.Err() != nil {
			return empty, ErrUnavailable
		}
		request := RetentionPlanOptions{Limit: options.PageSize, BeforeVersionNumber: before}
		if n > 0 {
			copy := stamp
			request.ExpectedStamp = &copy
		}
		page, err := read(ctx, p, operation, request)
		if err != nil {
			return empty, err
		}
		if ctx.Err() != nil {
			return empty, ErrUnavailable
		}
		if page.ProjectID != p.ProjectID || page.OperationID != operation || page.FunctionID == uuid.Nil || page.OperationState != "pending" || page.ReferenceEvaluation != "partial" || page.AgeEvaluation != "not_evaluated" || page.ProjectID != page.Stamp.ProjectID || page.OperationID != page.Stamp.OperationID || page.FunctionID != page.Stamp.FunctionID || page.Environment != page.Stamp.Environment {
			return empty, ErrUnavailable
		}
		// Reuse the planner's stamp shape validation without requiring a nonempty
		// history; zero is a valid head only for an empty scan.
		probe := RetentionPlanOptions{Limit: 1, BeforeVersionNumber: 1, ExpectedStamp: &page.Stamp}
		if page.Stamp.VersionHeadNumber < 0 || (page.Stamp.VersionHeadNumber == 0 && len(page.Versions) != 0) {
			return empty, ErrUnavailable
		}
		if page.Stamp.VersionHeadNumber == 0 {
			probe.ExpectedStamp = new(RetentionPlanStamp)
			*probe.ExpectedStamp = page.Stamp
			probe.ExpectedStamp.VersionHeadNumber = 1
		}
		if !validRetentionPlanOptions(probe) || page.EffectivePolicy.validate() != nil || len(page.ProtectedSuccessfulVersionIDs) > page.EffectivePolicy.SuccessfulVersions || len(page.Versions) > options.PageSize || page.ObservedAt.IsZero() || page.ObservedAt.Year() < 1 || page.ObservedAt.Year() > 9999 {
			return empty, ErrUnavailable
		}
		policySHA, err := retentionPlanSHA(page.EffectivePolicy)
		if err != nil || policySHA != page.Stamp.EffectivePolicySHA256 {
			return empty, ErrUnavailable
		}
		if n == 0 {
			stamp = page.Stamp
			policy = page.EffectivePolicy
			window = append([]uuid.UUID(nil), page.ProtectedSuccessfulVersionIDs...)
		} else if page.Stamp != stamp || page.EffectivePolicy != policy || !slices.Equal(page.ProtectedSuccessfulVersionIDs, window) || page.ObservedAt.Before(previousTime) {
			return empty, ErrConflict
		}
		windowSeen := make(map[uuid.UUID]bool, len(window))
		for _, id := range window {
			if id == uuid.Nil || windowSeen[id] {
				return empty, ErrUnavailable
			}
			windowSeen[id] = true
		}
		last := before
		for i, row := range page.Versions {
			if row.VersionID == uuid.Nil || row.BuildID == uuid.Nil || row.ArtifactObjectID == uuid.Nil || seen[row.VersionID] || row.Number < 1 || row.Number > stamp.VersionHeadNumber || ((n > 0 || i > 0) && row.Number >= last) || (row.Protection != RetentionProtected && row.Protection != RetentionUnknown) || len(row.KnownReasons) > 4 || !reflect.DeepEqual(row.UnknownChecks, []RetentionUnknownCheck{RetentionReferencePartial, RetentionEpochUnverified, RetentionSettlementUnchecked}) {
				return empty, ErrUnavailable
			}
			if (row.Protection == RetentionProtected) != (len(row.KnownReasons) > 0) {
				return empty, ErrUnavailable
			}
			lastReason := -1
			for _, reason := range row.KnownReasons {
				index := slices.Index([]RetentionKnownReason{RetentionSuccessfulWindow, RetentionActiveDeployment, RetentionPendingDeployment, RetentionNonterminalExecution}, reason)
				if index <= lastReason {
					return empty, ErrUnavailable
				}
				lastReason = index
			}
			if row.StoredUnreferencedAt != nil && (row.StoredUnreferencedAt.Year() < 1 || row.StoredUnreferencedAt.Year() > 9999 || row.StoredUnreferencedAt.After(page.ObservedAt)) {
				return empty, ErrUnavailable
			}
			seen[row.VersionID] = true
			last = row.Number
		}
		if page.HasMore {
			if len(page.Versions) != options.PageSize || page.NextBeforeVersionNumber == nil || *page.NextBeforeVersionNumber != last || last < 1 || (before > 0 && last >= before) {
				return empty, ErrUnavailable
			}
		} else if page.NextBeforeVersionNumber != nil || (n > 0 && len(page.Versions) == 0) {
			return empty, ErrUnavailable
		}
		encoded, err := json.Marshal(page)
		if err != nil || len(encoded) > retentionPlanMaxBytes {
			return empty, ErrUnavailable
		}
		// Detach retained observations from the reader's slices, pointers and buffers.
		var detached RetentionPlan
		if json.Unmarshal(encoded, &detached) != nil {
			return empty, ErrUnavailable
		}
		result.Pages = append(result.Pages, detached)
		result.VersionCount += len(page.Versions)
		previousTime = page.ObservedAt
		if !page.HasMore {
			if ctx.Err() != nil {
				return empty, ErrUnavailable
			}
			return result, nil
		}
		before = last
	}
	return empty, ErrUnavailable
}
