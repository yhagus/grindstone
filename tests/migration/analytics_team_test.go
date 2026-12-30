package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func testTeamAnalytics(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("workload", func(t *testing.T) { testWorkloadAnalytics(t, a) })
	t.Run("effort", func(t *testing.T) { testEffortAnalytics(t, a) })
	t.Run("approval duration", func(t *testing.T) { testApprovalAnalytics(t, a) })
}

func testWorkloadAnalytics(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "analytics-team", "TEAM")
	member := s.roles(t)["Member"]
	ada, reader := s.member(t, "team-ada", member)
	bob, _ := s.member(t, "team-bob", member)
	_, blind := s.member(t, "team-blind", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	w, finish := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, w, []matrixChange{allow(s.roles(t)["Owner"], finish)}, 200, "")
	shared := s.newItem(t, s.list.ID, "Joint", assignment(ada, ada, bob))
	alone := s.newItem(t, s.list.ID, "Finish", assignment(ada, ada))
	bare := s.newItem(t, s.list.ID, "Available", "")
	s.submit(t, s.owner, alone, finish, "", 200, "")
	s.state.DateItemCreation(t, shared.ID, "2025-01-01T10:00:00Z")
	s.state.DateItemCreation(t, alone.ID, "2025-01-02T10:00:00Z")
	s.state.DateItemCreation(t, bare.ID, "2025-01-03T10:00:00Z")
	s.state.DateTransition(t, alone.ID, s.flow.status(t, "Done"), "2025-01-04T10:00:00Z")
	const day = `,"from":"2025-01-04","to":"2025-01-04","timeZone":"UTC"`
	report := s.projectReport(t, reader, "workload", day)
	var points, rows []string
	for _, pt := range report.Points {
		points = append(points, fmt.Sprintf("%s=%d", pt.Label, pt.Value))
	}
	for _, row := range report.Rows {
		rows = append(rows, row.Label+"/"+row.Title+"/"+row.Effect)
	}
	if report.Total != 4 || report.Unit != "assignments" || strings.Join(points, ",") != "team-ada=2,team-bob=1,=1" ||
		strings.Join(rows, ",") != "team-ada/Joint/not_started,team-ada/Finish/completed,team-bob/Joint/not_started,/Available/not_started" {
		t.Errorf("workload = %+v, want both assignees, one completion and one unassigned item", report)
	}
	after := s.projectReport(t, reader, "workload", `,"from":"2025-01-05","to":"2025-01-05"`)
	if after.Total != 3 || len(after.Rows) != 3 {
		t.Errorf("after completion = %+v, want three open assignments", after)
	}
	filtered := s.projectReport(t, reader, "workload", day+`,"filter":`+allOf(condition("assignees", "is_empty")))
	if filtered.Total != 1 || len(filtered.Rows) != 1 || filtered.Rows[0].Title != "Available" {
		t.Errorf("unassigned = %+v, want Available", filtered)
	}
	hidden := s.projectReport(t, blind, "workload", day)
	if hidden.Total != 0 || len(hidden.Rows)+len(hidden.Points) != 0 || slices.Contains(hidden.GroupFields, "assignees") {
		t.Errorf("hidden assignments = %+v, want no groups or counts", hidden)
	}
}

func testEffortAnalytics(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "analytics-effort", "TIME")
	_, reader := s.member(t, "effort-ada", s.roles(t)["Member"])
	_, blind := s.member(t, "effort-blind", s.role(t, "Blind", all("folder.view", "work_item.view", "time_entry.view_others")...))
	scale, _ := s.scale(t, s.owner, "Working days", "DAYS", `[{"label":"Half day","amount":"0.5"}]`, 201, "")
	s.chooseScale(t, s.project.ID, scale.ID)
	item := s.newItem(t, s.list.ID, "Guide", estimate(scale.value(t, "Half day")))
	other, _ := s.team.project(t, s.owner, "OTHER", selects(s.flow.ID), 201, "")
	other, _ = s.patch(t, s.owner, other, `"timeTracking":true`, 200, "")
	elsewhere := s.newItem(t, s.team.list(t, other, "Elsewhere", "").ID, "Other", "")
	s.enterTime(t, s.owner, elsewhere.ID, "Other project", span("2026-03-03T10:00:00Z", 120), 201, "")
	s.enterTime(t, s.owner, item.ID, "Call", span("2026-03-03T16:30:00Z", 60), 201, "")
	s.enterTime(t, reader, item.ID, "Edit", span("2026-03-03T13:00:00Z", 60), 201, "")
	const day = `,"from":"2026-03-03","to":"2026-03-03","timeZone":"Asia/Jakarta"`
	report := s.projectReport(t, s.owner, "effort", day)
	if report.Total != 5400 || report.Unit != "seconds" || len(report.Points) != 2 || report.Points[0].Label != "TIME" ||
		report.Points[0].Segment != "actual" || report.Points[0].Value != 5400 || report.Points[1].Segment != "estimated" || report.Points[1].Value != 14400 ||
		len(report.Rows) != 2 || report.Rows[0].Key != "TIME-1" || report.Rows[0].Value != 5400 || report.Rows[1].Value != 14400 {
		t.Errorf("effort = %+v, want 90 minutes recorded and four hours estimated", report)
	}
	later := s.projectReport(t, s.owner, "effort", `,"from":"2026-03-04","to":"2026-03-04","timeZone":"Asia/Jakarta"`)
	if later.Total != 1800 || len(later.Rows) != 2 || later.Rows[0].Value != 1800 {
		t.Errorf("after midnight = %+v, want 30 minutes recorded", later)
	}
	own := s.projectReport(t, reader, "effort", day)
	if own.Total != 3600 || len(own.Rows) != 2 || own.Rows[0].Value != 3600 {
		t.Errorf("own effort = %+v, want Ada's hour only", own)
	}
	hidden := s.projectReport(t, blind, "effort", day)
	if hidden.Total != 5400 || len(hidden.Rows) != 1 || len(hidden.Points) != 1 || slices.Contains(hidden.GroupFields, "estimate") {
		t.Errorf("restricted effort = %+v, want only recorded time", hidden)
	}
	points := s.scales(t)[0]
	s.chooseScale(t, s.project.ID, points.ID)
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), estimate(points.value(t, "3")), 200, "")
	report = s.projectReport(t, s.owner, "effort", day)
	if report.Total != 5400 || len(report.Rows) != 1 || len(report.Points) != 2 || report.Points[1].Segment != "incompatible" || report.Points[1].Value != 0 {
		t.Errorf("effort in points = %+v, want only recorded time and an incompatible scale", report)
	}
	s.project.UpdatedAt = s.chooseScale(t, s.project.ID, "").UpdatedAt
	s.patch(t, s.owner, s.project, `"timeTracking":false`, 200, "")
	report = s.projectReport(t, s.owner, "effort", day)
	if report.Total != 5400 || len(report.Rows) != 1 || len(report.Points) != 2 || report.Points[0].Segment != "tracking_disabled" || report.Points[1].Segment != "estimation_disabled" {
		t.Errorf("disabled settings = %+v, want prior time and both switches off", report)
	}
}

func testApprovalAnalytics(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "analytics-review", "REV")
	member := s.roles(t)["Member"]
	ada, reader := s.member(t, "review-ada", member)
	bob, second := s.member(t, "review-bob", member)
	cleo, third := s.member(t, "review-cleo", member)
	_, edge := s.draw(t, s.flow, "Pending", "Done")
	finance := s.folder(t, s.project, "Finance", "")
	list := s.team.list(t, s.project, "Invoices", finance.ID)
	item := s.newItem(t, list.ID, "Release", "")
	r, _ := s.requestApproval(t, s.owner, item.ID, requesting(edge, reviewStep(2, ada, bob), reviewStep(1, cleo)), 201, "")
	s.decide(t, reader, item.ID, r.ID, decision(1, 0, ""), 201, "")
	if got := s.projectReport(t, reader, "approval_duration", ""); len(got.Rows)+len(got.Points) != 0 {
		t.Errorf("partial review = %+v, want no closed step", got)
	}
	s.decide(t, second, item.ID, r.ID, decision(1, 0, ""), 201, "")
	s.decide(t, third, item.ID, r.ID, decision(1, 1, ""), 201, "")
	s.state.DateSubmission(t, r.ID, "2025-01-01T19:00:00Z")
	s.state.DateDecision(t, r.ID, ada, "2025-01-01T20:00:00Z")
	s.state.DateDecision(t, r.ID, bob, "2025-01-01T22:00:00Z")
	s.state.DateDecision(t, r.ID, cleo, "2025-01-02T02:00:00Z")
	other := s.newItem(t, s.list.ID, "Draft", "")
	draft, _ := s.requestApproval(t, s.owner, other.ID, requesting(edge, reviewStep(1, ada)), 201, "")
	s.decide(t, reader, other.ID, draft.ID, decision(1, 0, "Revise"), 201, "")
	s.state.DateSubmission(t, draft.ID, "2025-01-01T19:00:00Z")
	s.state.DateDecision(t, draft.ID, ada, "2025-01-01T19:15:00Z")
	const period = `,"from":"2025-01-01","to":"2025-01-02","timeZone":"UTC"`
	filter := `,"filter":` + allOf(condition("title", "equals", word("Release")))
	report := s.projectReport(t, reader, "approval_duration", period+filter)
	if report.Total != 25200 || report.Unit != "seconds" || len(report.Points) != 2 || report.Points[0].Label != "1" || report.Points[0].Value != 10800 ||
		report.Points[1].Label != "2" || report.Points[1].Value != 14400 || len(report.Rows) != 2 || report.Rows[0].Key != "REV-1" ||
		report.Rows[0].Value != 10800 || report.Rows[1].Value != 14400 || report.Rows[1].At != "2025-01-02T02:00:00Z" {
		t.Errorf("approval = %+v, want three hours in parallel then four hours in sequence", report)
	}
	later := s.projectReport(t, reader, "approval_duration", `,"from":"2025-01-02","to":"2025-01-02"`)
	if later.Total != 14400 || len(later.Rows) != 1 || later.Rows[0].Label != "2" {
		t.Errorf("later = %+v, want only the second step with its full duration", later)
	}
	s.restrict(t, s.owner, finance, true, 200, "")
	got := s.projectReport(t, reader, "approval_duration", period)
	if got.Total != 900 || len(got.Points) != 1 || got.Points[0].Segment != "rejected" || len(got.Rows) != 1 || got.Rows[0].Title != "Draft" {
		t.Errorf("restricted review = %+v, want just the 15 minute rejection", got)
	}
}
