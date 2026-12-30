package timesheet

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"grindstone/internal/biz"
)

// Report uses the same file writers and spreadsheet safeguards as a timesheet.
// An aggregate and its details share the same group and series columns.
func (Renderer) Report(ctx context.Context, format string, report biz.ReportDocument) ([]byte, error) {
	r := report.Result
	number := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	l := layout{title: "Report", at: report.GeneratedAt, facts: [][2]string{
		{"Name", plain(report.Name)}, {"Measure", string(r.Measure)}, {"From", r.From}, {"To", r.To},
		{"Unit", r.Unit}, {"Total", number(r.Total)}, {"Generated at", report.GeneratedAt.Format(momentLayout)},
	}}
	var series []column
	if r.GroupBy != "" {
		l.facts = append(l.facts, [2]string{"Group by", plain(r.GroupBy)})
		series = append(series, column{"Group", 26})
	}
	if r.SegmentBy != "" {
		l.facts = append(l.facts, [2]string{"Segment by", plain(r.SegmentBy)})
		series = append(series, column{"Breakdown", 26})
	}
	if r.Measure != biz.CountMeasure {
		series = append(series, column{"Label", 24}, column{"Series", 24})
	}
	series = append(series, column{"Value", 15})
	values := func(group biz.AnalyticsGroup, label, segment string, value float64) []cell {
		var cells []cell
		if r.GroupBy != "" {
			cells = append(cells, text(group.Group))
		}
		if r.SegmentBy != "" {
			cells = append(cells, text(group.Breakdown))
		}
		if r.Measure != biz.CountMeasure {
			cells = append(cells, text(label), text(segment))
		}
		return append(cells, cell{text: number(value), number: &value})
	}
	points := table{title: "Summary", columns: series}
	for _, p := range r.Points {
		points.rows = append(points.rows, values(p.AnalyticsGroup, p.Label, p.Segment, p.Value))
	}
	details := table{title: "Details", columns: slices.Concat([]column{{"Work item", 21}, {"Title", 50}}, series)}
	showAt := slices.ContainsFunc(r.Rows, func(row biz.AnalyticsRow) bool { return row.At != "" })
	showEffect := slices.ContainsFunc(r.Rows, func(row biz.AnalyticsRow) bool { return row.Effect != "" })
	showCarried := slices.ContainsFunc(r.Rows, func(row biz.AnalyticsRow) bool { return row.Carried })
	if showAt {
		details.columns = append(details.columns, column{"At", 37})
	}
	if showEffect {
		details.columns = append(details.columns, column{"Effect", 21})
	}
	if showCarried {
		details.columns = append(details.columns, column{"Carried", 16})
	}
	for _, row := range r.Rows {
		cells := append([]cell{text(row.Key), text(row.Title)}, values(row.AnalyticsGroup, row.Label, row.Segment, row.Value)...)
		if showAt {
			cells = append(cells, text(row.At))
		}
		if showEffect {
			cells = append(cells, text(string(row.Effect)))
		}
		if showCarried {
			cells = append(cells, text(strconv.FormatBool(row.Carried)))
		}
		details.rows = append(details.rows, cells)
	}
	l.tables = []table{points, details}
	switch biz.TimesheetFormat(format) {
	case biz.TimesheetCSV:
		return renderCSV(l)
	case biz.TimesheetXLSX:
		return renderXLSX(ctx, l)
	case biz.TimesheetPDF:
		return renderPDF(ctx, l)
	default:
		return nil, fmt.Errorf("unknown report format %q", format)
	}
}
