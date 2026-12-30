package biz

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

// SavedReport is a private definition. A dashboard may copy it but must
// evaluate its own copy for the current viewer every time.
type SavedReport struct {
	ID, WorkspaceID, OwnerID, Name, Presentation string
	Query                                        AnalyticsQuery
}

type ReportWriter interface {
	dashboardWriter
	AnalyticsReader
	InsertReport(context.Context, SavedReport) error
	DeleteReport(ctx context.Context, workspaceID, ownerID, id string) error
}

func (uc AnalyticsUsecase) Reports(ctx context.Context, actor Actor, workspaceID string) ([]SavedReport, error) {
	var reports []SavedReport
	err := uc.Repo.WithAnalyticsReader(ctx, func(r AnalyticsReader) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		reports, err = r.SavedReports(ctx, workspace.ID, actor.UserID)
		return err
	})
	return reports, err
}

// Report releases the definition only after successful reevaluation.
func (uc AnalyticsUsecase) Report(ctx context.Context, actor Actor, workspaceID, id string) (SavedReport, AnalyticsResult, error) {
	var report SavedReport
	var result AnalyticsResult
	err := uc.Repo.WithAnalyticsReader(ctx, func(r AnalyticsReader) error {
		var err error
		report, err = r.SavedReport(ctx, workspaceID, actor.UserID, id)
		if err != nil {
			return err
		}
		result, err = EvaluateReport(ctx, r, actor, workspaceID, report.Query)
		return err
	})
	if err != nil {
		return SavedReport{}, AnalyticsResult{}, err
	}
	return report, result, nil
}

func (uc AnalyticsUsecase) Save(ctx context.Context, actor Actor, report SavedReport) (_ SavedReport, err error) {
	event := AuditEvent{Action: "report.create", TargetType: TargetWorkspace, TargetID: report.WorkspaceID}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if fits, err := storableDocument(report.Query, maxViewDefinition); err != nil {
		return SavedReport{}, err
	} else if !fits {
		return SavedReport{}, UnstorableDefinition
	}
	id, err := uuid.NewV7()
	if err != nil {
		return SavedReport{}, err
	}
	report.ID, report.OwnerID, report.Name = id.String(), actor.UserID, strings.TrimSpace(report.Name)
	err = uc.Repo.WithReportTransaction(ctx, actor.UserID, func(w ReportWriter) error {
		if _, err := EvaluateReport(ctx, w, actor, report.WorkspaceID, report.Query); err != nil {
			return err
		}
		reports, err := w.SavedReports(ctx, report.WorkspaceID, actor.UserID)
		if err != nil {
			return err
		}
		if len(reports) >= 100 {
			return ChoiceLimit
		}
		return w.InsertReport(ctx, report)
	})
	return report, err
}

// Delete permits removing an unusable definition without disclosing it.
func (uc AnalyticsUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	event := AuditEvent{Action: "report.delete", TargetType: TargetWorkspace, TargetID: workspaceID}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithReportTransaction(ctx, actor.UserID, func(w ReportWriter) error {
		if _, err := w.MemberWorkspace(ctx, workspaceID, actor.UserID); err != nil {
			return err
		}
		return w.DeleteReport(ctx, workspaceID, actor.UserID, id)
	})
}
