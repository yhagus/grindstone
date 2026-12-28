package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// within writes the member of a query for the work items in a range of days.
func within(from, to string) string {
	return `"schedule":{"from":"` + from + `","to":"` + to + `"}`
}

const undated = `"schedule":{"undated":true}`

// testScheduledQueries finds work items by their place in the calendar, for viewers who may
// view both dates, one of them, or none.
func testScheduledQueries(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-schedule", "PLAN")
	id, dueOnly := s.member(t, "query-schedule-due", s.role(t, "Due dates", append(all("folder.view", "work_item.view"),
		grant("view_field", "ALL", "due_date"), grant("view_field", "ASSIGNED_TO_ME", "start_date"))...))
	_, blind := s.member(t, "query-schedule-blind", s.role(t, "No dates", all("folder.view", "work_item.view")...))
	for _, i := range []struct{ title, start, due, members string }{
		{"Ends before", "2026-03-01", "2026-03-09", ""},
		{"Ends on the first", "2026-03-01", "2026-03-10", ""},
		{"Within", "2026-03-12", "2026-03-14", ""},
		{"Around", "2026-01-01", "2026-12-31", ""},
		{"Assigned", "2026-01-01", "2026-12-31", `,"assignees":["` + id + `"]`},
		{"Starts on the last", "2026-03-20", "2026-03-31", ""},
		{"Starts after", "2026-03-21", "2026-03-31", ""},
		{"Due on the last", "", "2026-03-20", ""},
		{"Due after", "", "2026-03-21", ""},
		{"Start on the first", "2026-03-10", "", ""},
		{"Start before", "2026-03-09", "", ""},
		{"Undated", "", "", ""},
	} {
		s.newItem(t, s.list.ID, i.title, `"startDate":"`+i.start+`","dueDate":"`+i.due+`"`+i.members)
	}
	march := within("2026-03-10", "2026-03-20")
	for _, c := range []struct {
		viewer, token, members string
		want                   []string
	}{
		{"owner", s.owner, march, []string{"Start on the first", "Due on the last", "Starts on the last", "Assigned", "Around", "Within", "Ends on the first"}},
		{"owner", s.owner, within("2026-03-13", "2026-03-13"), []string{"Assigned", "Around", "Within"}},
		{"owner", s.owner, within("2025-01-01", "2025-12-31"), nil},
		{"owner", s.owner, undated, []string{"Undated"}},
		// Without its start, a work item is where it is due. That it began earlier shows nowhere.
		{"viewer of due dates", dueOnly, march, []string{"Due on the last", "Assigned", "Within", "Ends on the first"}},
		{"viewer of due dates", dueOnly, within("2026-03-12", "2026-03-13"), []string{"Assigned"}},
		{"viewer of due dates", dueOnly, within("2026-12-31", "2026-12-31"), []string{"Assigned", "Around"}},
		{"viewer of due dates", dueOnly, undated, []string{"Undated", "Start before", "Start on the first"}},
		{"viewer without dates", blind, march, nil},
		{"viewer without dates", blind, undated, []string{"Undated", "Start before", "Start on the first", "Due after", "Due on the last", "Starts after", "Starts on the last", "Assigned", "Around", "Within", "Ends on the first", "Ends before"}},
		// Beside the other members of a query.
		{"owner", s.owner, march + `,"query":"first"`, []string{"Start on the first", "Ends on the first"}},
		{"owner", s.owner, march + `,"listId":"` + unknownID + `"`, nil},
		{"owner", s.owner, march + `,"archived":true`, nil},
		{"owner", s.owner, march + `,"filter":` + anyOf(condition("title", "contains", word("within")), condition("due_date", "is_empty")), []string{"Start on the first", "Within"}},
		{"owner", s.owner, march + `,"sorts":[{"field":"start_date"},{"field":"title"}]`, []string{"Around", "Assigned", "Ends on the first", "Start on the first", "Within", "Starts on the last", "Due on the last"}},
		{"viewer of due dates", dueOnly, march + `,"sorts":[{"field":"start_date"}]`, []string{"Assigned", "Due on the last", "Within", "Ends on the first"}},
	} {
		t.Run(c.viewer, func(t *testing.T) { s.requireMatches(t, c.token, c.members, c.want...) })
	}

	byDay := march + `,"groupBy":"due_date"`
	if got := s.query(t, s.owner, byDay); got.groups(nil) != "2026-03-10 1, 2026-03-14 1, 2026-03-20 1, 2026-03-31 1, 2026-12-31 2, - 1" || got.Total != 7 {
		t.Errorf("the days are %s of %d, want only those in the range", got.groups(nil), got.Total)
	}
	if got := s.query(t, dueOnly, march+`,"groupBy":"start_date"`); got.groups(nil) != "2026-01-01 1, - 3" || got.Total != 4 {
		t.Errorf("the visible starts are %s of %d, want 2026-01-01 1, - 3 of 4", got.groups(nil), got.Total)
	}
	s.refuseQuery(t, blind, undated+`,"groupBy":"due_date"`, "groupBy")
	filled := s.show(t, s.owner, byDay+`,"groupLimit":1`)
	if lines, want := filled.filled(map[string]string{"": "-"}), []string{"2026-03-10 1: PLAN-2", "2026-03-14 1: PLAN-3", "2026-03-20 1: PLAN-8", "2026-03-31 1: PLAN-6", "2026-12-31 2: PLAN-5 ...", "- 1: PLAN-10"}; !slices.Equal(lines, want) {
		t.Fatalf("the days start as %q, want %q", lines, want)
	}
	rest := fmt.Sprintf(`,"group":"2026-12-31","cursor":%q`, *filled.Groups[4].NextCursor)
	if got := s.query(t, s.owner, byDay+rest); !slices.Equal(titles(got.Items), []string{"Around"}) || got.Total != 7 || got.NextCursor != nil {
		t.Errorf("the rest of the day is %q of %d, want Around of 7", titles(got.Items), got.Total)
	}
	s.refuseQuery(t, s.owner, within("2026-03-10", "2026-03-21")+`,"groupBy":"due_date"`+rest, "cursor")

	first := s.query(t, s.owner, march+`,"limit":3`)
	if got := titles(first.Items); !slices.Equal(got, []string{"Start on the first", "Due on the last", "Starts on the last"}) || first.Total != 7 || first.NextCursor == nil {
		t.Fatalf("the first page is %q of %d, want the three newest of 7 and a cursor", got, first.Total)
	}
	next := fmt.Sprintf(`,"cursor":%q`, *first.NextCursor)
	if got := s.query(t, s.owner, march+next); !slices.Equal(titles(got.Items), []string{"Assigned", "Around", "Within", "Ends on the first"}) || got.Total != 7 {
		t.Errorf("the second page is %q of %d, want the other four of 7", titles(got.Items), got.Total)
	}
	for _, other := range []string{undated, within("2026-03-10", "2026-03-21"), `"query":""`} {
		s.refuseQuery(t, s.owner, other+next, "cursor")
	}
}

// testRefusedSchedules names what is wrong with a range of days.
func testRefusedSchedules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-unscheduled", "SPAN")
	s.newItem(t, s.list.ID, "Long ago", `"startDate":"2026-01-01"`)
	// 400 days, both included, and one more.
	s.requireMatches(t, s.owner, within("2026-01-01", "2027-02-04"), "Long ago")
	s.refuseQuery(t, s.owner, within("2026-01-01", "2027-02-05"), "schedule.to")
	for _, c := range []struct {
		schedule string
		want     []string
	}{
		{`{}`, []string{"schedule"}},
		{`{"undated":false}`, []string{"schedule"}},
		{`{"undated":true,"from":"2026-01-01","to":"2026-01-02"}`, []string{"schedule"}},
		{`{"undated":true,"to":"2026-01-02"}`, []string{"schedule"}},
		{`{"from":"2026-01-01"}`, []string{"schedule.to"}},
		{`{"to":"2026-01-01"}`, []string{"schedule.from"}},
		{`{"from":"2026-01-02","to":"2026-01-01"}`, []string{"schedule.to"}},
		{`{"from":"2026-02-30","to":"soon"}`, []string{"schedule.from", "schedule.to"}},
		{`{"from":"","to":"2026-01-01T00:00:00Z"}`, []string{"schedule.from", "schedule.to"}},
		{`{"from":"0000-01-01","to":"2026-01-01"}`, []string{"schedule.from"}},
		{`{"from":"2026-01-01","to":"2026-01-02","until":"2026-01-03"}`, []string{"schedule.until"}},
	} {
		s.refuseQuery(t, s.owner, `"schedule":`+c.schedule, c.want...)
	}
	s.refuseQuery(t, s.owner, `"schedule":{},"itemIds":["`+unknownID+`"],"groupBy":"nowhere"`, "groupBy", "schedule")
}

// testQueriedIDs asks which of some work items are in a view.
func testQueriedIDs(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-ids", "PICKED")
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	viewer, token := s.member(t, "query-ids-viewer", s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ASSIGNED_TO_ME", ""))...))
	s.assign(t, folder.ID, viewer, s.role(t, "Nothing"))
	other := a.newWorkplace(t, "query-ids-other", "ELSE")
	foreign := other.newItem(t, other.list.ID, "Foreign", "")
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+viewer+`"],"dueDate":"2026-05-05"`)
	theirs := s.newItem(t, s.list.ID, "Theirs", `"dueDate":"2026-05-05"`)
	hidden := s.newItem(t, closed.ID, "Hidden", `"dueDate":"2026-05-05"`)
	gone := s.newItem(t, s.list.ID, "Gone", "")
	put := s.newItem(t, s.list.ID, "Put away", "")
	s.newItem(t, s.list.ID, "Not asked for", `"dueDate":"2026-05-05"`)
	s.discard(t, s.owner, "work_item", gone.ID)
	apiHTTP(t, a.base, "POST", s.path("work-items/"+put.ID+"/archive"), `{"updatedAt":"`+written(put.UpdatedAt)+`"}`, s.owner, 200, "")

	asked := `"itemIds":` + jsonList([]string{hidden.ID, foreign.ID, gone.ID, put.ID, unknownID, strings.ToUpper(mine.ID), theirs.ID, mine.ID})
	may := `,` + within("2026-05-01", "2026-05-31")
	for _, c := range []struct {
		name, token, members string
		want                 []string
	}{
		{"the owner", s.owner, asked, []string{"Hidden", "Theirs", "Mine"}},
		{"a viewer", token, asked, []string{"Theirs", "Mine"}},
		{"archived ones", s.owner, asked + `,"archived":true`, []string{"Put away"}},
		{"a place", s.owner, asked + `,"folderId":"` + folder.ID + `"`, []string{"Hidden"}},
		{"a filter", s.owner, asked + `,"filter":` + condition("assignees", "is_empty"), []string{"Hidden", "Theirs"}},
		{"a filter by what is hidden", token, asked + `,"filter":` + condition("due_date", "is_empty"), []string{"Theirs"}},
		{"a range", s.owner, asked + may, []string{"Hidden", "Theirs", "Mine"}},
		{"a range for a viewer", token, asked + may, []string{"Mine"}},
		{"undated for a viewer", token, asked + `,` + undated, []string{"Theirs"}},
		{"none of them", token, `"itemIds":["` + hidden.ID + `","` + foreign.ID + `"]`, nil},
	} {
		t.Run(c.name, func(t *testing.T) { s.requireMatches(t, c.token, c.members, c.want...) })
	}
	names := map[string]string{viewer: "Viewer"}
	if got := s.query(t, token, asked+`,"groupBy":"assignees"`); got.groups(names) != "Viewer 1, - 1" || got.Total != 2 {
		t.Errorf("the groups are %s of %d, want Viewer 1, - 1 of 2", got.groups(names), got.Total)
	}
	filled := s.show(t, s.owner, asked+`,"groupBy":"due_date","groupLimit":2`)
	if lines := filled.filled(nil); !slices.Equal(lines, []string{"2026-05-05 3: PICKED-3 PICKED-2 ..."}) {
		t.Fatalf("the groups start as %q, want the two newest of 3", lines)
	}
	if got := s.query(t, s.owner, asked+fmt.Sprintf(`,"groupBy":"due_date","group":"2026-05-05","cursor":%q`, *filled.Groups[0].NextCursor)); !slices.Equal(titles(got.Items), []string{"Mine"}) {
		t.Errorf("the rest of the group is %q, want Mine", titles(got.Items))
	}
	first := s.query(t, s.owner, asked+`,"limit":2`)
	next := fmt.Sprintf(`,"cursor":%q`, *first.NextCursor)
	if got := s.query(t, s.owner, asked+next); !slices.Equal(titles(got.Items), []string{"Mine"}) || got.Total != 3 {
		t.Errorf("the second page is %q of %d, want Mine of 3", titles(got.Items), got.Total)
	}
	s.refuseQuery(t, s.owner, `"itemIds":["`+mine.ID+`"]`+next, "cursor")

	// No IDs are not all of them.
	s.refuseQuery(t, s.owner, `"itemIds":[]`, "itemIds")
	s.refuseQuery(t, s.owner, `"itemIds":["here"]`, "itemIds")
	s.refuseQuery(t, s.owner, `"itemIds":`+jsonList(slices.Repeat([]string{mine.ID}, 101)), "itemIds")
	s.requireMatches(t, s.owner, `"itemIds":`+jsonList(slices.Repeat([]string{mine.ID}, 100)), "Mine")
}
