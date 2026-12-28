package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

func (s *CycleService) GetCycleReport(ctx context.Context, in *v1.GetCycleReportRequest) (*v1.CycleReport, error) {
	report, err := s.Cycles.Report(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId)
	if err != nil {
		return nil, err
	}
	out := &v1.CycleReport{ScaleName: optional(report.ScaleName)}
	if w := report.Workload; w != nil {
		out.Workload = &v1.CycleReport_Workload{Unassigned: itemProgressView(w.Unassigned)}
		for _, share := range w.People {
			out.Workload.People = append(out.Workload.People, &v1.CycleReport_Workload_Share{Person: personView(share.Person), Progress: itemProgressView(share.Progress)})
		}
	}
	if scope := report.Scope; scope != nil {
		out.Scope = &v1.CycleReport_Scope{InitialCount: int32(scope.Initial.Count), InitialEstimate: optional(scope.Initial.Estimate),
			Added: scopeChangeView(scope.Added), Removed: scopeChangeView(scope.Removed)}
	}
	return out, nil
}

func (s *CycleService) ListCycleResults(ctx context.Context, in *v1.ListCycleResultsRequest) (*v1.ListCycleResultsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	results, total, err := s.Cycles.Results(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.CycleId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListCycleResultsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, r := range results {
		out.Items = append(out.Items, cycleResultView(r))
	}
	return out, nil
}

func cycleClosureReply(closed biz.CycleClosure, err error) (*v1.CycleClosure, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.CycleClosure{Cycle: cycleView(closed.ReachedCycle)}
	if t := closed.Transfer; t != nil {
		out.Transfer = &v1.CycleClosure_Transfer{TransferredCount: int32(t.Transferred), HiddenCount: int32(t.Hidden), SkippedCount: int32(t.Skipped)}
	}
	return out, nil
}

func scopeChangeView(share biz.ScopeShare) *v1.CycleReport_Scope_Change {
	view := &v1.CycleReport_Scope_Change{Count: int32(share.Count), Estimate: optional(share.Estimate)}
	for _, i := range share.Items {
		view.Items = append(view.Items, &v1.CycleReport_Scope_Item{Id: i.ID, Key: i.Key, Title: i.Title, IsTrashed: i.Trashed})
	}
	return view
}

func cycleResultView(r biz.CycleResult) *v1.CycleResult {
	view := &v1.CycleResult{Id: r.ID, Key: r.Key, Title: r.Title, EstimateLabel: r.Estimate, IsAdded: r.Added, IsTransferred: r.Transferred, IsTrashed: r.Trashed,
		Status: &v1.CycleResult_Status{Name: r.Status.Name, Color: r.Status.Color, Category: r.CategoryName, Effect: string(r.Status.Effect)}}
	if r.ShowsAssignees {
		view.Assignees = &v1.CycleResult_People{}
		for _, p := range r.Assignees {
			view.Assignees.Values = append(view.Assignees.Values, personView(p))
		}
	}
	return view
}
