package biz

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

const (
	ReportFiles                 = "reports"
	InvalidReportSource Failure = "INVALID_REPORT_SOURCE"
)

// ReportSource names an immutable private report or an immutable widget in a
// dashboard. It carries no filter operands, names, results or access grants.
type ReportSource struct {
	ReportID, DashboardID, WidgetID string
}

type ReportDocument struct {
	Name        string
	Result      AnalyticsResult
	GeneratedAt time.Time
}

func (s ReportSource) evaluate(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, at time.Time) (ReportDocument, error) {
	var report SavedReport
	var result AnalyticsResult
	var err error
	switch {
	case s.ReportID != "" && s.DashboardID == "" && s.WidgetID == "":
		report, err = r.SavedReport(ctx, workspaceID, actor.UserID, s.ReportID)
		if err == nil {
			result, err = evaluateReportAt(ctx, r, actor, workspaceID, report.Query, at)
		}
	case s.ReportID == "" && s.DashboardID != "" && s.WidgetID != "":
		report, result, err = EvaluateWidget(ctx, r, actor, workspaceID, s.DashboardID, s.WidgetID, at)
	default:
		return ReportDocument{}, InvalidReportSource
	}
	if err != nil {
		// A refusal must not identify a hidden field or the owner's operands.
		_, refused := errors.AsType[RefusedQuery](err)
		_, failed := errors.AsType[Failure](err)
		if refused || failed {
			return ReportDocument{}, NotFound
		}
		return ReportDocument{}, err
	}
	result.FilterFields, result.GroupFields = nil, nil
	return ReportDocument{Name: report.Name, Result: result, GeneratedAt: at.UTC()}, nil
}

// Include identities as well as displayed values. Identical totals cannot
// substitute for different people, groups, time contributions or work items.
func (d ReportDocument) digest() (string, error) {
	body, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

func (e FileExport) checkReport(ctx context.Context, r AnalyticsReader, actor Actor, digest string) error {
	doc, err := e.Definition.ReportSource.evaluate(ctx, r, actor, e.WorkspaceID, *e.GeneratedAt)
	if errors.Is(err, NotFound) {
		return ExportOutdated
	}
	if err != nil {
		return err
	}
	current, err := doc.digest()
	if err != nil {
		return err
	}
	if current != digest {
		return ExportOutdated
	}
	return nil
}
