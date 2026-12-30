package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

type deliveryReport struct {
	Measure, Unit, From, To   string
	FilterFields, GroupFields []string
	Closed                    bool
	Total                     int
	Points                    []struct {
		Label, Segment, Group, Breakdown string
		Value                            int
	}
	Rows []struct {
		ItemID, Key, Title, Label, Segment, At, Effect, Group, Breakdown string
		Carried                                                          bool
		Value                                                            int
	}
}

func (s workplace) deliveryReport(t *testing.T, token string, c cycle, measure, options string) deliveryReport {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("analytics"), `{"projectId":"`+s.project.ID+`","cycleId":"`+c.ID+`","measure":"`+measure+`"`+options+`}`, token, 200, "")
	return decoded[deliveryReport](t, b)
}

func testDeliveryAnalytics(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "analytics-delivery", "SHIP")
	p := s.project.ID
	w, finish := s.draw(t, s.flow, "Pending", "Done")
	w, reopen := s.draw(t, w, "Done", "Pending")
	w, cancel := s.draw(t, w, "Pending", "Ready to Test")
	s.recategorize(t, s.owner, s.categories(t)[2], `"isStarted":false,"isCancelled":true`, 200, "")
	owner := s.roles(t)["Owner"]
	s.permit(t, s.owner, w, []matrixChange{allow(owner, finish), allow(owner, reopen), allow(owner, cancel)}, 200, "")
	finance := s.folder(t, s.project, "Finance", "")
	invoices := s.team.list(t, s.project, "Invoices", finance.ID)
	_, reader := s.member(t, "analytics-viewer", s.roles(t)["Member"])
	done := s.newItem(t, invoices.ID, "Delivered", "")
	again := s.newItem(t, s.list.ID, "Reopened", "")
	dropped := s.newItem(t, s.list.ID, "Cancelled", "")
	removed := s.newItem(t, s.list.ID, "Removed", "")
	late := s.newItem(t, s.list.ID, "Late", "")
	c := s.active(t, p, done, again, dropped, removed)
	s.commit(t, s.owner, p, c, itemIDs(late), 200, "")
	s.withdraw(t, s.owner, p, c, removed.ID, 204, "")
	s.submit(t, s.owner, s.readItem(t, s.owner, dropped.ID), cancel, "", 200, "")
	s.submit(t, s.owner, s.readItem(t, s.owner, done.ID), finish, "", 200, "")
	again, _ = s.submit(t, s.owner, s.readItem(t, s.owner, again.ID), finish, "", 200, "")
	s.submit(t, s.owner, again, reopen, "", 200, "")
	got := s.deliveryReport(t, s.owner, c, "velocity", "")
	if got.Measure != "velocity" || got.Unit != "items" || got.Closed || got.Total != 1 || len(got.Points) != 1 || got.Points[0].Label != "January" || got.Points[0].Value != 1 || len(got.Rows) != 1 || got.Rows[0].Key != "SHIP-1" || got.Rows[0].Title != "Delivered" {
		t.Errorf("active velocity = %+v, want just Delivered in January", got)
	}

	s.state.DateCycle(t, c.ID, "2025-01-01T00:00:00Z")
	s.state.DateMembership(t, c.ID, removed.ID, "2025-01-02T09:00:00Z")
	s.state.DateMembership(t, c.ID, late.ID, "2025-01-03T09:00:00Z")
	s.state.DateTransition(t, dropped.ID, w.status(t, "Ready to Test"), "2025-01-02T10:00:00Z")
	s.state.DateTransition(t, again.ID, w.status(t, "Done"), "2025-01-02T11:00:00Z")
	s.state.DateTransition(t, again.ID, w.status(t, "Pending"), "2025-01-03T12:00:00Z")
	s.state.DateTransition(t, done.ID, w.status(t, "Done"), "2025-01-04T13:00:00Z")

	const dates = `,"from":"2025-01-01","to":"2025-01-04","timeZone":"UTC"`
	require := func(token, measure, extra string, closed bool, total int, points, rows string) {
		t.Helper()
		report := s.deliveryReport(t, token, c, measure, dates+extra)
		var buckets, items []string
		for _, pt := range report.Points {
			buckets = append(buckets, fmt.Sprintf("%s%s=%d", pt.Label, pt.Segment, pt.Value))
		}
		for _, row := range report.Rows {
			title := row.Title
			if row.Carried {
				title += "*"
			}
			items = append(items, fmt.Sprintf("%s%s=%s", row.Label, row.Segment, title))
		}
		if report.From != "2025-01-01" || report.To != "2025-01-04" || report.Closed != closed || report.Total != total || strings.Join(buckets, ",") != points || strings.Join(items, ",") != rows {
			t.Errorf("%s: got %+v, want %d, %s, %s", measure, report, total, points, rows)
		}
	}
	compare := func(closed bool) {
		t.Helper()
		carry := ""
		if closed {
			carry = "*"
		}
		require(reader, "burndown", "", closed, 2, "2025-01-01=4,2025-01-02=1,2025-01-03=3,2025-01-04=2",
			"2025-01-01=Delivered,2025-01-01=Reopened"+carry+",2025-01-01=Cancelled,2025-01-01=Removed,2025-01-02=Delivered,2025-01-03=Delivered,2025-01-03=Reopened"+carry+",2025-01-03=Late"+carry+",2025-01-04=Reopened"+carry+",2025-01-04=Late"+carry)
		require(reader, "burnup", "", closed, 1, "2025-01-01=0,2025-01-02=1,2025-01-03=0,2025-01-04=1", "2025-01-02=Reopened"+carry+",2025-01-04=Delivered")
		require(reader, "scope_changes", "", closed, 2, "2025-01-02removed=1,2025-01-03added=1", "2025-01-02removed=Removed,2025-01-03added=Late"+carry)
		require(reader, "velocity", "", closed, 1, "January=1", "January=Delivered")
		require(reader, "throughput", "", closed, 1, "2025-01-01=0,2025-01-02=0,2025-01-03=0,2025-01-04=1", "2025-01-04=Delivered")
		require(reader, "velocity", `,"filter":`+allOf(anyOf(condition("title", "equals", word("Removed")), condition("title", "equals", word("Late")))), closed, 0, "January=0", "")
	}
	compare(false)
	february := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	s.closeCycle(t, s.owner, p, c, into(february), 200, "")
	s.state.DateClosure(t, c.ID, "2025-01-04T18:00:00Z")
	clipped := s.deliveryReport(t, reader, c, "burndown", `,"from":"2025-01-02","to":"2025-01-09"`)
	if clipped.To != "2025-01-04" || clipped.Total != 2 || len(clipped.Points) != 3 {
		t.Errorf("after closure: %+v, want the last 3 days with 2 remaining", clipped)
	}
	s.requireCommitted(t, s.owner, p, february, "Late", "Reopened")
	s.recategorize(t, s.owner, s.categories(t)[3], `"isCompleted":false,"isStarted":true`, 200, "")
	compare(true)
	s.restrict(t, s.owner, finance, true, 200, "")
	require(reader, "velocity", "", true, 0, "January=0", "")
	require(reader, "burnup", "", true, 0, "2025-01-01=0,2025-01-02=1,2025-01-03=0,2025-01-04=0", "2025-01-02=Reopened*")
	_, limited := s.member(t, "analytics-limited", s.role(t, "Limited", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "cycles"))...))
	elsewhere := s.itemsIn(t, "OTHER", s.flow)
	narrowID, narrow := s.member(t, "analytics-scoped")
	s.assign(t, p, narrowID, s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "cycles"))...))
	s.assign(t, elsewhere.project.ID, narrowID, s.roles(t)["Member"])
	private := s.field(t, "cost", "Cost", "number", "")
	s.enable(t, "projects/"+elsewhere.project.ID, activation(private, true, false, ""))
	fields := s.deliveryReport(t, narrow, c, "velocity", dates)
	if slices.Contains(fields.FilterFields, "cost") || slices.Contains(fields.FilterFields, "estimate") || slices.Contains(fields.GroupFields, "assignees") || !slices.Contains(fields.GroupFields, "status") || !slices.Contains(fields.FilterFields, "cycles") {
		t.Errorf("restricted fields: %+v", fields)
	}
	hidden := allOf(condition("estimate", "is_empty"))
	b, _ := apiHTTP(t, s.base, "POST", s.path("analytics"), `{"projectId":"`+p+`","cycleId":"`+c.ID+`","measure":"burndown","filter":`+hidden+`}`, limited, 400, "VALIDATION_FAILED")
	requireFields(t, b, "filter.all.0.condition.field")
}
