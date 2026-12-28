package migration_test

import (
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/internal/biz"
)

// requireOrder requires that sorts, which are JSON, put exactly these titles in this order.
func (s team) requireOrder(t *testing.T, token, members, sorts string, want ...string) {
	t.Helper()
	s.requireMatches(t, token, members+`"sorts":[`+sorts+`]`, want...)
}

func sortBy(field string, descending bool) string {
	return fmt.Sprintf(`{"field":%q,"descending":%t}`, field, descending)
}

// testHiddenNames sorts and groups by projects, lists and labels whose names only some of the
// viewers find elsewhere. The others must not learn them from an order or a cursor.
func testHiddenNames(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-names", "KILO")
	roles := s.roles(t)
	visitor, visitorToken := s.member(t, "query-names-visitor")
	assignee, assigneeToken := s.member(t, "query-names-assignee", s.role(t, "Assignee", grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "ASSIGNED_TO_ME", "")))
	creator, creatorToken := s.member(t, "query-names-creator", roles["Member"])
	projects := []project{s.project}
	for _, name := range []string{"ZULU", "BRAVO", "ALFA", "MIKE"} {
		p, _ := s.team.project(t, s.owner, name, selects(s.flow.ID), 201, "")
		projects = append(projects, p)
	}
	names := map[string]string{}
	for _, p := range projects {
		folder := s.folder(t, p, "Shared", "")
		list := s.team.list(t, p, p.Name, folder.ID)
		label, _ := s.label(t, s.owner, p.ID, `{"name":"`+p.Name+`","color":"#0091ff"}`, 201, "")
		names[p.ID], names[list.ID], names[label.ID] = p.Name, p.Name, p.Name
		// The visitor reaches two of the projects, and only the folder in the others.
		scope := folder.ID
		if p.Name == "KILO" || p.Name == "BRAVO" {
			scope = p.ID
		}
		s.assign(t, scope, visitor, roles["Guest"])
		s.addItem(t, creatorToken, list.ID, p.Name, `"labelIds":["`+label.ID+`"],"assignees":["`+assignee+`"]`, 201, "")
	}
	s.replace(t, s.owner, s.w.ID, creator, []workspaceRole{s.role(t, "Creator", grant("view", "CREATED_BY_ME", ""), grant("view_field", "CREATED_BY_ME", ""))}, []workspaceRole{roles["Member"]}, 200, "")

	const (
		byName  = "ALFA BRAVO KILO MIKE ZULU"
		reverse = "ZULU MIKE KILO BRAVO ALFA"
		newest  = "MIKE ALFA BRAVO ZULU KILO"
		oldest  = "KILO ZULU BRAVO ALFA MIKE"
	)
	for _, c := range []struct {
		viewer, token, field string
		up, down, groups     string
	}{
		{"owner", s.owner, "project", byName, reverse, byName},
		{"owner", s.owner, "list", byName, reverse, byName},
		{"owner", s.owner, "labels", byName, reverse, byName},
		{"visitor", visitorToken, "project", "BRAVO KILO MIKE ALFA ZULU", "KILO BRAVO MIKE ALFA ZULU", "BRAVO KILO ZULU ALFA MIKE"},
		{"visitor", visitorToken, "list", byName, reverse, byName},
		{"visitor", visitorToken, "labels", "BRAVO KILO MIKE ALFA ZULU", "KILO BRAVO MIKE ALFA ZULU", "BRAVO KILO ZULU ALFA MIKE"},
		{"assignee", assigneeToken, "project", newest, newest, oldest},
		{"assignee", assigneeToken, "list", newest, newest, oldest},
		{"assignee", assigneeToken, "labels", newest, newest, oldest},
		{"creator", creatorToken, "project", newest, newest, oldest},
		{"creator", creatorToken, "list", newest, newest, oldest},
		{"creator", creatorToken, "labels", newest, newest, oldest},
	} {
		t.Run(c.viewer+" by "+c.field, func(t *testing.T) {
			s.requireOrder(t, c.token, "", sortBy(c.field, false), strings.Fields(c.up)...)
			s.requireOrder(t, c.token, "", sortBy(c.field, true), strings.Fields(c.down)...)
			if got, want := s.query(t, c.token, `"groupBy":"`+c.field+`"`).groups(names), strings.ReplaceAll(c.groups, " ", " 1, ")+" 1"; got != want {
				t.Errorf("the groups are %s, want %s", got, want)
			}
			if c.up != newest {
				return
			}
			page := s.query(t, c.token, `"limit":1,"sorts":[`+sortBy(c.field, false)+`]`)
			if document, err := base64.RawURLEncoding.DecodeString(*page.NextCursor); err != nil || !strings.Contains(string(document), `"values":[null]`) {
				t.Errorf("the cursor holds %s (%v), want no name", document, err)
			}
		})
	}
	want := [][]string{{"BRAVO-1", "KILO-1"}, {"MIKE-1", "ALFA-1"}, {"ZULU-1"}}
	if got := s.pages(t, visitorToken, `"limit":2,"sorts":[`+sortBy("project", false)+`]`, 5); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("the pages by project are %v, want %v", got, want)
	}
}

// testFieldOrders sorts by each field that has an order, in both directions. Nothing but the
// field gives one of these orders both ways.
func testFieldOrders(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-order", "SORT")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	custom := s.everyField(t)
	s.field(t, "a_work_items", "Related", "work_items", "")
	s.enableEvery(t, "projects/"+s.project.ID)
	ada, adaToken := s.member(t, "query-order-ada", s.roles(t)["Member"])
	bob, bobToken := s.member(t, "query-order-bob", s.roles(t)["Member"])
	cyd, _ := s.member(t, "query-order-cyd", s.roles(t)["Member"])
	labels := map[string]string{}
	for _, name := range []string{"Alpha", "Beta", "Zeta"} {
		l, _ := s.label(t, s.owner, s.project.ID, `{"name":"`+name+`","color":"#0091ff"}`, 201, "")
		labels[name] = l.ID
	}
	low, high := s.newItem(t, s.list.ID, "Parent A", ""), s.newItem(t, s.list.ID, "Parent B", "")
	one, two := custom["multi_select"].option(t, "One"), custom["multi_select"].option(t, "Two")
	// Of several values, the first in the order of the field counts, also from the end.
	second, _ := s.addItem(t, bobToken, s.list.ID, "Second row", `"typeId":"`+types[2].ID+`","priorityId":"`+priorities[3].ID+`","labelIds":["`+labels["Beta"]+`"],`+assignment(bob, bob)+
		`,"startDate":"2026-01-10","dueDate":"2026-02-10","parentId":"`+high.ID+`","customFields":{"a_text":"beta","a_email":"b@example.test","a_percentage":"10","a_number":"10","a_currency":"10",
		"a_date":"2026-01-10","a_date_time":"2026-02-01T04:00:00Z","a_checkbox":true,"a_user":"`+bob+`","a_users":["`+bob+`"],"a_select":"`+custom["select"].option(t, "Two")+`","a_multi_select":["`+two+`"],"a_work_items":["`+high.ID+`"]}`, 201, "")
	bare := s.newItem(t, s.list.ID, "Bare row", `"typeId":"`+types[0].ID+`","priorityId":"","assignees":[]`)
	first, _ := s.addItem(t, adaToken, s.list.ID, "First row", `"typeId":"`+types[1].ID+`","priorityId":"`+priorities[0].ID+`","labelIds":["`+labels["Zeta"]+`","`+labels["Alpha"]+`"],`+assignment(ada, cyd, ada)+
		`,"startDate":"2026-01-09","dueDate":"2026-02-09","parentId":"`+low.ID+`","customFields":{"a_text":"Alpha","a_email":"a@example.test","a_percentage":"9.5","a_number":"9.5","a_currency":"9",
		"a_date":"2026-01-09","a_date_time":"2026-02-01T10:00:00+07:00","a_checkbox":false,"a_user":"`+ada+`","a_users":["`+cyd+`","`+ada+`"],"a_select":"`+custom["select"].option(t, "One")+`","a_multi_select":["`+two+`","`+one+`"],"a_work_items":["`+high.ID+`","`+low.ID+`"]}`, 201, "")
	for _, i := range []workItem{first, second, bare} {
		s.editItem(t, s.owner, i, `"description":"Touched"`, 200, "")
	}
	a.state.PlaceWorkItem(t, bare.ID, s.list.ID, s.flow.status(t, "Ready to Test"))
	a.state.PlaceWorkItem(t, second.ID, s.list.ID, s.flow.status(t, "Done"))

	orders := map[string][2]string{
		"title":         {"Bare First Second", "Second First Bare"},
		"status":        {"First Bare Second", "Second Bare First"},
		"status.effect": {"First Bare Second", "Second Bare First"},
		"type":          {"Bare First Second", "Second First Bare"},
		"created_by":    {"Bare First Second", "Second First Bare"},
		"created_at":    {"Second Bare First", "First Bare Second"},
		"updated_at":    {"First Second Bare", "Bare Second First"},
	}
	// What has no value comes last both ways.
	for _, field := range []string{"priority", "labels", "assignees", "primary_assignee", "start_date", "due_date", "parent", "a_text", "a_email", "a_percentage", "a_number", "a_currency",
		"a_date", "a_date_time", "a_checkbox", "a_user", "a_users", "a_select", "a_multi_select", "a_work_items"} {
		orders[field] = [2]string{"First Second Bare", "Second First Bare"}
	}
	for field, want := range orders {
		for n, descending := range []bool{false, true} {
			var rows []string
			for name := range strings.FieldsSeq(want[n]) {
				rows = append(rows, name+" row")
			}
			s.requireOrder(t, s.owner, `"query":"row",`, sortBy(field, descending), rows...)
		}
	}
}

// testMixedPages follows the pages of nested conditions over tied values, some of them hidden
// from the viewer.
func testMixedPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-mixed", "MIX")
	priorities := s.choices(t, priorityCatalog)
	s.enable(t, "projects/"+s.project.ID, activation(s.field(t, "cost", "Cost", "number", ""), true, false, ""))
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	id, token := s.member(t, "query-mixed-viewer", s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ASSIGNED_TO_ME", ""))...))
	s.assign(t, folder.ID, id, s.role(t, "Nothing"))
	mine, urgent, minor := `"assignees":["`+id+`"],`, `"priorityId":"`+priorities[0].ID+`"`, `"priorityId":"`+priorities[3].ID+`"`
	for _, i := range []struct{ list, title, members string }{
		{s.list.ID, "Kept", mine + urgent + "," + setting("cost", `"5"`)},
		{s.list.ID, "Kept", urgent + "," + setting("cost", `"1"`)}, // Hidden fields.
		{s.list.ID, "Kept", mine + minor + "," + setting("cost", `"5"`)},
		{closed.ID, "Kept", urgent + "," + setting("cost", `"5"`)}, // Hidden itself.
		{s.list.ID, "Kept", mine + urgent + "," + setting("cost", `"1"`)},
		{s.list.ID, "Kept", mine + minor + "," + setting("cost", `"9"`)}, // Too expensive.
		{s.list.ID, "Kept", minor + "," + setting("cost", `"9"`)},        // Hidden fields.
		{s.list.ID, "Kept", mine + urgent + "," + setting("cost", `"5"`)},
		{s.list.ID, "Kept", mine + urgent}, // Without a cost, but with a priority.
		{s.list.ID, "Other", mine + urgent + "," + setting("cost", `"5"`)},
	} {
		s.newItem(t, i.list, i.title, i.members)
	}
	filter := `"filter":` + allOf(condition("title", "contains", word("Kept")), anyOf(condition("cost", "less_than_or_equal", word("5")), allOf(condition("cost", "is_empty"), condition("priority", "is_empty"))))
	for _, c := range []struct {
		limit int
		sorts string
		want  [][]string
	}{
		{1, sortBy("priority", false) + "," + sortBy("cost", true), [][]string{{"MIX-8"}, {"MIX-1"}, {"MIX-5"}, {"MIX-3"}, {"MIX-7"}, {"MIX-2"}}},
		{2, sortBy("priority", false) + "," + sortBy("cost", true), [][]string{{"MIX-8", "MIX-1"}, {"MIX-5", "MIX-3"}, {"MIX-7", "MIX-2"}}},
		{4, sortBy("priority", true) + "," + sortBy("cost", false), [][]string{{"MIX-3", "MIX-5", "MIX-8", "MIX-1"}, {"MIX-7", "MIX-2"}}},
		{2, sortBy("cost", true), [][]string{{"MIX-8", "MIX-3"}, {"MIX-1", "MIX-5"}, {"MIX-7", "MIX-2"}}},
		{5, sortBy("cost", false), [][]string{{"MIX-5", "MIX-8", "MIX-3", "MIX-1", "MIX-7"}, {"MIX-2"}}},
	} {
		if got := s.pages(t, token, fmt.Sprintf(`%s,"limit":%d,"sorts":[%s]`, filter, c.limit, c.sorts), 6); !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("%d of [%s] at a time are %v, want %v", c.limit, c.sorts, got, c.want)
		}
	}
}

func testRelativeMonths(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-months", "MONTH")
	authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":"`+earlyZone+`"}`, s.owner, 200, "")
	steadily(t, func(t *testing.T, today, _ time.Time) {
		starts := func(offset int) time.Time {
			return time.Date(today.Year(), today.Month()+time.Month(offset), 1, 0, 0, 0, 0, time.UTC)
		}
		// The shortest month is among them, also when today is a day that it does not have.
		february := 1
		for starts(february).Month() != time.February {
			february++
		}
		offsets, stored := []int{-1, 0, 1, february}, []string{}
		for _, offset := range offsets {
			first, next := starts(offset), starts(offset+1)
			for _, day := range []time.Time{first.AddDate(0, 0, -1), first, next.AddDate(0, 0, -1), next} {
				stored = append(stored, day.Format(time.DateOnly))
			}
		}
		slices.Sort(stored)
		stored = slices.Compact(stored)
		for _, day := range stored {
			s.newItem(t, s.list.ID, day, `"dueDate":"`+day+`"`)
		}
		slices.Reverse(stored)
		for _, offset := range offsets {
			within := slices.DeleteFunc(slices.Clone(stored), func(day string) bool { return !strings.HasPrefix(day, starts(offset).Format("2006-01-")) })
			s.requireMatches(t, s.owner, `"filter":`+condition("due_date", "equals", relative("month", offset)), within...)
		}
	})
}

// testShiftedMidnights asks for a day that has no midnight and one that has two.
func testShiftedMidnights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-midnights", "CLOCK")
	s.enable(t, "projects/"+s.project.ID, activation(s.field(t, "noted", "Noted", "date_time", ""), true, false, ""))
	for _, at := range []string{
		// In São Paulo 2018-11-04 began at 01:00, one second after 23:59:59.
		"2018-11-04T02:59:59Z", "2018-11-04T03:00:00Z", "2018-11-05T01:59:59Z", "2018-11-05T02:00:00Z",
		// In Amman the hour from 00:00 to 01:00 came twice on 2021-10-29.
		"2021-10-28T20:59:59Z", "2021-10-28T21:00:00Z", "2021-10-29T21:59:59Z", "2021-10-29T22:00:00Z",
	} {
		s.newItem(t, s.list.ID, at, setting("noted", `"`+at+`"`))
	}
	for _, c := range []struct {
		zone, operator, day string
		want                []string
	}{
		{"America/Sao_Paulo", "equals", "2018-11-04", []string{"2018-11-05T01:59:59Z", "2018-11-04T03:00:00Z"}},
		{"America/Sao_Paulo", "before", "2018-11-04", []string{"2018-11-04T02:59:59Z"}},
		{"Asia/Amman", "equals", "2021-10-29", []string{"2021-10-29T21:59:59Z", "2021-10-28T21:00:00Z"}},
		{"Asia/Amman", "after", "2021-10-29", []string{"2021-10-29T22:00:00Z"}},
	} {
		s.requireMatches(t, s.owner, `"timeZone":"`+c.zone+`","filter":`+condition("noted", c.operator, word(c.day)), c.want...)
	}
}

// testCustomStatusEffect has a custom field whose key resembles the effect of the status.
func testCustomStatusEffect(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-effect", "TWIN")
	s.enable(t, "projects/"+s.project.ID, activation(s.field(t, "status_effect", "Side effect", "text", ""), true, false, ""))
	s.newItem(t, s.list.ID, "Loud", setting("status_effect", `"Rings a bell"`))
	s.newItem(t, s.list.ID, "Quiet", "")
	s.requireMatches(t, s.owner, `"filter":`+condition("status_effect", "contains", word("bell")), "Loud")
	s.requireOrder(t, s.owner, "", sortBy("status_effect", false), "Loud", "Quiet")
	s.requireMatches(t, s.owner, `"filter":`+condition("status.effect", "is_any_of", word("not_started")), "Quiet", "Loud")
	s.requireMatches(t, s.owner, `"filter":`+condition("status.effect", "is_any_of", word("completed")))
}

// testQueryWithoutPage runs a query as a worker does. HTTP refuses such limits.
func testQueryWithoutPage(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-counting", "COUNT")
	for _, title := range []string{"One", "Two"} {
		s.newItem(t, s.list.ID, title, "")
	}
	for _, limit := range []int{0, -1} {
		got, err := a.state.WorkItems(t).Query(t.Context(), biz.Actor{UserID: s.w.OwnerID, Identity: biz.StaffIdentity}, s.w.ID,
			biz.WorkItemQuery{GroupBy: "status.effect", Sorts: []biz.WorkItemSort{{Field: "title"}}}, "", limit)
		if err != nil || len(got.Items) != 0 || got.Cursor != "" || got.Total != 2 || !slices.Equal(got.Groups, []biz.ItemGroup{{Value: "not_started", Count: 2}}) {
			t.Errorf("a limit of %d finds %+v (%v), want no items and no cursor, but a total of 2 and one group", limit, got, err)
		}
	}
}
