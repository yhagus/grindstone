package migration_test

import (
	"fmt"
	"strings"
	"testing"
)

func (s workplace) projectReport(t *testing.T, token, measure, options string) deliveryReport {
	t.Helper()
	body := `{"projectId":"` + s.project.ID + `","measure":"` + measure + `"` + options + `}`
	b, _ := apiHTTP(t, s.base, "POST", s.path("analytics"), body, token, 200, "")
	return decoded[deliveryReport](t, b)
}

func testFlowAnalytics(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "analytics-flow", "FLOW")
	w, start := s.draw(t, s.flow, "Pending", "Ready to Test")
	w, complete := s.draw(t, w, "Ready to Test", "Done")
	w, reopen := s.draw(t, w, "Done", "Pending")
	owner := s.roles(t)["Owner"]
	s.permit(t, s.owner, w, []matrixChange{allow(owner, start), allow(owner, complete), allow(owner, reopen)}, 200, "")
	_, reader := s.member(t, "flow-reader", s.roles(t)["Member"])
	finance := s.folder(t, s.project, "Finance", "")
	invoices := s.team.list(t, s.project, "Invoices", finance.ID)
	done := s.newItem(t, invoices.ID, "Delivered", `"startDate":"2025-01-02"`)
	done, _ = s.submit(t, s.owner, done, start, "", 200, "")
	s.submit(t, s.owner, done, complete, "", 200, "")
	s.state.DateItemCreation(t, done.ID, "2025-01-01T09:00:00Z")
	s.state.DateTransition(t, done.ID, w.status(t, "Ready to Test"), "2025-01-03T09:00:00Z")
	s.state.DateTransition(t, done.ID, w.status(t, "Done"), "2025-01-06T09:00:00Z")

	const completionDay = `,"from":"2025-01-06","to":"2025-01-06","timeZone":"UTC"`
	got := s.projectReport(t, reader, "lead_time", completionDay)
	if got.Unit != "seconds" || got.Total != 432000 || len(got.Points) != 1 || got.Points[0].Value != 432000 || len(got.Rows) != 1 || got.Rows[0].Key != "FLOW-1" || got.Rows[0].Value != 432000 {
		t.Errorf("lead time = %+v, want five days from creation", got)
	}
	got = s.projectReport(t, reader, "cycle_time", completionDay)
	if got.Total != 259200 || len(got.Points) != 1 || got.Points[0].Label != "2025-01-06" || got.Points[0].Value != 259200 || len(got.Rows) != 1 || got.Rows[0].Key != "FLOW-1" || got.Rows[0].Value != 259200 {
		t.Errorf("cycle time = %+v, want three days from the transition to Ready to Test", got)
	}

	again := s.newItem(t, s.list.ID, "Reopened", "")
	again, _ = s.submit(t, s.owner, again, start, "", 200, "")
	again, _ = s.submit(t, s.owner, again, complete, "", 200, "")
	s.submit(t, s.owner, again, reopen, "", 200, "")
	s.state.DateItemCreation(t, again.ID, "2025-01-01T00:00:00Z")
	s.state.DateTransition(t, again.ID, w.status(t, "Ready to Test"), "2025-01-02T00:00:00Z")
	s.state.DateTransition(t, again.ID, w.status(t, "Done"), "2025-01-03T00:00:00Z")
	s.state.DateTransition(t, again.ID, w.status(t, "Pending"), "2025-01-05T00:00:00Z")
	waiting := s.newItem(t, invoices.ID, "Waiting", "")
	s.state.DateItemCreation(t, waiting.ID, "2025-01-04T12:00:00Z")

	require := func(measure, options string, total int, points, details string) {
		t.Helper()
		report := s.projectReport(t, reader, measure, options)
		var buckets, rows []string
		for _, pt := range report.Points {
			buckets = append(buckets, fmt.Sprintf("%s=%d", pt.Label, pt.Value))
		}
		for _, row := range report.Rows {
			rows = append(rows, fmt.Sprintf("%s/%s=%d", row.Label, row.Title, row.Value))
		}
		if report.Unit != "seconds" || report.Total != total || strings.Join(buckets, ",") != points || strings.Join(rows, ",") != details {
			t.Errorf("%s = %+v, want %d seconds, %s, %s", measure, report, total, points, details)
		}
	}
	const week = `,"from":"2025-01-01","to":"2025-01-06","timeZone":"UTC"`
	require("aging", week, 734400, "2025-01-01=518400,2025-01-04=216000", "2025-01-01/Reopened=518400,2025-01-04/Waiting=216000")
	require("bottlenecks", week, 561600, "Pending=475200,Ready to Test=86400", "Pending/Reopened=259200,Ready to Test/Reopened=86400,Pending/Waiting=216000")
	require("bottlenecks", completionDay, 172800, "Pending=172800", "Pending/Reopened=86400,Pending/Waiting=86400")
	require("aging", completionDay+`,"filter":`+allOf(condition("title", "equals", word("Waiting"))), 216000, "2025-01-04=216000", "2025-01-04/Waiting=216000")
	require("lead_time", week, 432000, "2025-01-06=432000", "2025-01-06/Delivered=432000")
	require("cycle_time", `,"from":"2025-01-03","to":"2025-01-04","timeZone":"UTC"`, 86400, "2025-01-03=86400", "2025-01-03/Reopened=86400")
	s.restrict(t, s.owner, finance, true, 200, "")
	require("aging", week, 518400, "2025-01-01=518400", "2025-01-01/Reopened=518400")
	require("bottlenecks", week, 345600, "Pending=259200,Ready to Test=86400", "Pending/Reopened=259200,Ready to Test/Reopened=86400")
	require("lead_time", week, 0, "", "")
	require("cycle_time", week, 0, "", "")
	require("aging", `,"from":"2024-12-31","to":"2024-12-31","timeZone":"UTC"`, 0, "", "")
}
