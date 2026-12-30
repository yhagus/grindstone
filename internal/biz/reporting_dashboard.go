package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	DashboardChanged        Failure = "DASHBOARD_CHANGED"
	InvalidDashboardProject Failure = "INVALID_DASHBOARD_PROJECT"
	InvalidWidget           Failure = "INVALID_WIDGET"
)

// ReportingDashboard holds an ordered layout and copies of the reports, never their results.
type ReportingDashboard struct {
	ID, WorkspaceID, OwnerID, Name, Scope, ProjectID string
	Revision                                         int32
	Widgets                                          []ReportWidget
}

type ReportWidget struct {
	ID, Name, Presentation string
	Width                  int32
	Query                  AnalyticsQuery
}

// WidgetPlacement either keeps the indicated widget or adds a fresh copy of a personal report.
type WidgetPlacement struct {
	WidgetID, ReportID string
	Width              int32
}

type dashboardReader interface {
	ReportingDashboards(ctx context.Context, workspaceID, userID string) ([]ReportingDashboard, error)
	ReportingDashboard(ctx context.Context, workspaceID, id string) (ReportingDashboard, error)
}

type dashboardWriter interface {
	LockDashboardWorkspace(ctx context.Context, workspaceID string) error
	WriteDashboard(context.Context, ReportingDashboard) error
	DeleteDashboard(ctx context.Context, workspaceID, id string) error
}

func (d ReportingDashboard) visible(state AccessState, userID string) bool {
	switch d.Scope {
	case "personal":
		return d.OwnerID == userID
	case "project":
		return state.reachesProject(userID, d.ProjectID)
	case "workspace":
		return true
	}
	return false
}

func dashboardAccess(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string) (AccessState, error) {
	w, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return AccessState{}, err
	}
	return r.ActorWorkspaceAccess(ctx, actor, w.ID)
}

func (uc AnalyticsUsecase) Dashboards(ctx context.Context, actor Actor, workspaceID string) ([]ReportingDashboard, error) {
	var visible []ReportingDashboard
	err := uc.Repo.WithAnalyticsReader(ctx, func(r AnalyticsReader) error {
		state, err := dashboardAccess(ctx, r, actor, workspaceID)
		if err != nil {
			return err
		}
		list, err := r.ReportingDashboards(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		for _, d := range list {
			if d.visible(state, actor.UserID) {
				visible = append(visible, d)
			}
		}
		return nil
	})
	return visible, err
}

func reachDashboard(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID, id string) (ReportingDashboard, error) {
	state, err := dashboardAccess(ctx, r, actor, workspaceID)
	if err != nil {
		return ReportingDashboard{}, err
	}
	d, err := r.ReportingDashboard(ctx, workspaceID, id)
	if err != nil {
		return ReportingDashboard{}, err
	}
	if !d.visible(state, actor.UserID) {
		return ReportingDashboard{}, NotFound
	}
	return d, nil
}

func (uc AnalyticsUsecase) Dashboard(ctx context.Context, actor Actor, workspaceID, id string) (ReportingDashboard, map[string]AnalyticsResult, error) {
	var d ReportingDashboard
	results := map[string]AnalyticsResult{}
	err := uc.Repo.WithAnalyticsReader(ctx, func(r AnalyticsReader) error {
		var err error
		d, err = reachDashboard(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		for _, widget := range d.Widgets {
			result, err := EvaluateReport(ctx, r, actor, d.WorkspaceID, widget.Query)
			if err != nil {
				// A hidden field, removed source or invalid definition must not disclose
				// the refused part of the owner's query, or suppress other widgets.
				_, refused := errors.AsType[RefusedQuery](err)
				_, failed := errors.AsType[Failure](err)
				if refused || failed {
					continue
				}
				return err
			}
			results[widget.ID] = result
		}
		return nil
	})
	return d, results, err
}

// EvaluateWidget rechecks the audience and the source in the caller's snapshot.
// The private query is for internal use by the export worker and download checks.
func EvaluateWidget(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID, dashboardID, widgetID string, at time.Time) (SavedReport, AnalyticsResult, error) {
	d, err := reachDashboard(ctx, r, actor, workspaceID, dashboardID)
	if err != nil {
		return SavedReport{}, AnalyticsResult{}, err
	}
	for _, w := range d.Widgets {
		if w.ID != strings.ToLower(widgetID) {
			continue
		}
		result, err := evaluateReportAt(ctx, r, actor, d.WorkspaceID, w.Query, at)
		if err != nil {
			return SavedReport{}, AnalyticsResult{}, err
		}
		return SavedReport{ID: w.ID, WorkspaceID: d.WorkspaceID, OwnerID: d.OwnerID, Name: w.Name, Presentation: w.Presentation, Query: w.Query}, result, nil
	}
	return SavedReport{}, AnalyticsResult{}, NotFound
}

func (uc AnalyticsUsecase) SaveDashboard(ctx context.Context, actor Actor, d ReportingDashboard, placements []WidgetPlacement) (_ ReportingDashboard, err error) {
	event := AuditEvent{Action: "dashboard.create", TargetType: TargetWorkspace, TargetID: d.WorkspaceID}
	if d.ID != "" {
		event.Action = "dashboard.update"
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	d.OwnerID, d.Name, d.ProjectID = actor.UserID, strings.TrimSpace(d.Name), strings.ToLower(d.ProjectID)
	if (d.Scope == "project") != (d.ProjectID != "") {
		return ReportingDashboard{}, InvalidDashboardProject
	}
	err = uc.Repo.WithReportTransaction(ctx, actor.UserID, func(w ReportWriter) error {
		if err := w.LockDashboardWorkspace(ctx, d.WorkspaceID); err != nil {
			return err
		}
		state, err := dashboardAccess(ctx, w, actor, d.WorkspaceID)
		if err != nil {
			return err
		}
		if !d.visible(state, actor.UserID) {
			return NotFound
		}
		existing := map[string]ReportWidget{}
		if d.ID == "" {
			dashboards, err := w.ReportingDashboards(ctx, d.WorkspaceID, actor.UserID)
			if err != nil {
				return err
			}
			owned := 0
			for _, dashboard := range dashboards {
				if dashboard.OwnerID == actor.UserID {
					owned++
				}
			}
			if owned >= 100 {
				return ChoiceLimit
			}
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			d.ID = id.String()
		} else {
			previous, err := w.ReportingDashboard(ctx, d.WorkspaceID, d.ID)
			if err != nil {
				return err
			}
			if !previous.visible(state, actor.UserID) {
				return NotFound
			}
			if previous.OwnerID != actor.UserID {
				return Forbidden
			}
			if previous.Revision != d.Revision {
				return DashboardChanged
			}
			for _, widget := range previous.Widgets {
				existing[widget.ID] = widget
			}
		}
		d.Widgets = make([]ReportWidget, 0, len(placements))
		for _, p := range placements {
			widget, err := p.place(ctx, w, actor, d.WorkspaceID, existing)
			if err != nil {
				return err
			}
			d.Widgets = append(d.Widgets, widget)
		}
		d.Revision++
		return w.WriteDashboard(ctx, d)
	})
	return d, err
}

func (p WidgetPlacement) place(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, existing map[string]ReportWidget) (ReportWidget, error) {
	if (p.WidgetID == "") == (p.ReportID == "") {
		return ReportWidget{}, InvalidWidget
	}
	if p.WidgetID != "" {
		widget, ok := existing[strings.ToLower(p.WidgetID)]
		if !ok {
			return ReportWidget{}, InvalidWidget
		}
		delete(existing, widget.ID)
		widget.Width = p.Width
		return widget, nil
	}
	report, err := r.SavedReport(ctx, workspaceID, actor.UserID, p.ReportID)
	if err != nil {
		return ReportWidget{}, err
	}
	if _, err := EvaluateReport(ctx, r, actor, workspaceID, report.Query); err != nil {
		return ReportWidget{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReportWidget{}, err
	}
	return ReportWidget{ID: id.String(), Name: report.Name, Presentation: report.Presentation, Query: report.Query, Width: p.Width}, nil
}

func (uc AnalyticsUsecase) DeleteDashboard(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	event := AuditEvent{Action: "dashboard.delete", TargetType: TargetWorkspace, TargetID: workspaceID}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithReportTransaction(ctx, actor.UserID, func(w ReportWriter) error {
		if err := w.LockDashboardWorkspace(ctx, workspaceID); err != nil {
			return err
		}
		d, err := reachDashboard(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		if d.OwnerID != actor.UserID {
			return Forbidden
		}
		return w.DeleteDashboard(ctx, workspaceID, id)
	})
}
