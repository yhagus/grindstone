package migration_test

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// testQueriedWorkItems filters, sorts, groups and pages work items on a server of its own.
func testQueriedWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("nested filters", func(t *testing.T) { testNestedFilters(t, a) })
	t.Run("pages of equal values", func(t *testing.T) { testTiedPages(t, a) })
	t.Run("cursors", func(t *testing.T) { testQueryCursors(t, a) })
	t.Run("the viewer", func(t *testing.T) { testQueryViewers(t, a) })
	t.Run("the week and month of the viewer", func(t *testing.T) { testRelativePeriods(t, a) })
	t.Run("fields hidden everywhere", func(t *testing.T) { testUnusableFields(t, a) })
	t.Run("fields hidden on some work items", func(t *testing.T) { testPartlyHiddenFields(t, a) })
	t.Run("hidden references", func(t *testing.T) { testHiddenReferences(t, a) })
	t.Run("many references", func(t *testing.T) { testManyReferences(t, a) })
	t.Run("every field", func(t *testing.T) { testEveryQueryField(t, a) })
	t.Run("the order of every field", func(t *testing.T) { testFieldOrders(t, a) })
	t.Run("names hidden from the viewer", func(t *testing.T) { testHiddenNames(t, a) })
	t.Run("pages of nested conditions", func(t *testing.T) { testMixedPages(t, a) })
	t.Run("relative months", func(t *testing.T) { testRelativeMonths(t, a) })
	t.Run("days without a midnight or with two", func(t *testing.T) { testShiftedMidnights(t, a) })
	t.Run("a custom field like the effect of the status", func(t *testing.T) { testCustomStatusEffect(t, a) })
	t.Run("no page", func(t *testing.T) { testQueryWithoutPage(t, a) })
	t.Run("groups", func(t *testing.T) { testQueryGroups(t, a) })
	t.Run("chosen custom fields", func(t *testing.T) { testChosenFields(t, a) })
	t.Run("custom fields of every type", func(t *testing.T) { testFilledFieldTypes(t, a) })
	t.Run("the start of every group", func(t *testing.T) { testFilledGroups(t, a) })
	t.Run("the start of many groups", func(t *testing.T) { testManyFilledGroups(t, a) })
	t.Run("a place in the calendar", func(t *testing.T) { testScheduledQueries(t, a) })
	t.Run("a wrong range of days", func(t *testing.T) { testRefusedSchedules(t, a) })
	t.Run("some work items", func(t *testing.T) { testQueriedIDs(t, a) })
	t.Run("places", func(t *testing.T) { testQueryPlaces(t, a) })
	t.Run("refusals", func(t *testing.T) { testRefusedQueries(t, a) })
	t.Run("estimates", func(t *testing.T) { testQueriedEstimates(t, a) })
	t.Run("cycles", func(t *testing.T) { testQueriedCycles(t, a) })
	t.Run("modules", func(t *testing.T) { testQueriedModules(t, a) })
	t.Run("hidden planning", func(t *testing.T) { testHiddenPlanning(t, a) })
	t.Run("planned work", func(t *testing.T) { testFilteredPlanning(t, a) })
	t.Run("planned work out of reach", func(t *testing.T) { testPlanningOutOfReach(t, a) })
	t.Run("lost rights to planned work", func(t *testing.T) { testPlanningRightsLost(t, a) })
}

// itemMatches is a page of a query. Groups cover all pages.
type itemMatches struct {
	Items  []workItem
	Total  int
	Groups []struct {
		Value string
		Count int
	}
	NextCursor *string
}

// groups writes each group as "<value> <count>", with "-" for the one without a value. names
// has what to write for a value, itself without an entry.
func (m itemMatches) groups(names map[string]string) string {
	groups := []string{}
	for _, g := range m.Groups {
		name, named := names[g.Value]
		if !named {
			name = g.Value
		}
		if g.Value == "" {
			name = "-"
		}
		groups = append(groups, fmt.Sprintf("%s %d", name, g.Count))
	}
	return strings.Join(groups, ", ")
}

// query asks for work items as the owner of token. members are those of the request as JSON.
func (s team) query(t *testing.T, token, members string) itemMatches {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-query"), "{"+members+"}", token, 200, "")
	return decoded[itemMatches](t, b)
}

// refuseQuery requires a refusal of exactly these members of the request.
func (s team) refuseQuery(t *testing.T, token, members string, want ...string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-query"), "{"+members+"}", token, 400, "VALIDATION_FAILED")
	requireFields(t, b, want...)
	return b
}

// requireMatches requires that the query finds exactly these titles in this order, on one
// page and counted.
func (s team) requireMatches(t *testing.T, token, members string, want ...string) {
	t.Helper()
	got := s.query(t, token, members)
	if found := titles(got.Items); !slices.Equal(found, append([]string{}, want...)) || got.Total != len(want) || got.NextCursor != nil {
		t.Errorf("%s finds %q of %d, want %q", members, found, got.Total, want)
	}
}

// condition writes a node of an expression. operands are JSON.
func condition(field, operator string, operands ...string) string {
	return fmt.Sprintf(`{"condition":{"field":%q,"operator":%q,"operands":[%s]}}`, field, operator, strings.Join(operands, ","))
}

func allOf(nodes ...string) string { return `{"all":[` + strings.Join(nodes, ",") + `]}` }
func anyOf(nodes ...string) string { return `{"any":[` + strings.Join(nodes, ",") + `]}` }
func word(text string) string      { return fmt.Sprintf(`{"text":%q}`, text) }

func testNestedFilters(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-nested", "NEST")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	score, stage := s.field(t, "score", "Score", "number", ""), s.field(t, "stage", "Stage", "select", `{"options":[{"name":"Late","color":"#0091ff"},{"name":"Early","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(score, true, false, ""), activation(stage, true, false, ""))
	late, early := stage.option(t, "Late"), stage.option(t, "Early")
	urgent, low := `"priorityId":"`+priorities[0].ID+`"`, `"priorityId":"`+priorities[3].ID+`"`
	bug, feature := `"typeId":"`+types[1].ID+`"`, `"typeId":"`+types[2].ID+`"`
	for _, i := range []struct{ title, members string }{
		{"Urgent bug", urgent + "," + bug + `,"customFields":{"score":"1","stage":"` + late + `"}`},
		{"Low bug", low + "," + bug + `,"customFields":{"score":"9.5"}`},
		{"Low feature", low + "," + feature + `,"customFields":{"score":"10","stage":"` + early + `"}`},
		{"Urgent feature", urgent + "," + feature + `,"customFields":{"stage":"` + early + `"}`},
		{"Bare", `"priorityId":""`},
	} {
		s.newItem(t, s.list.ID, i.title, i.members)
	}
	isBug := condition("type", "is_any_of", word(types[1].ID))
	for _, c := range []struct {
		filter string
		want   []string
	}{
		{allOf(isBug, anyOf(condition("priority", "is_any_of", word(priorities[0].ID)), condition("score", "greater_than", word("9")))), []string{"Low bug", "Urgent bug"}},
		{anyOf(allOf(isBug, condition("score", "less_than", word("9.5"))), allOf(condition("stage", "is_any_of", word(early)), condition("score", "is_empty"))), []string{"Urgent feature", "Urgent bug"}},
		{condition("score", "between", word("9.50"), word("10")), []string{"Low feature", "Low bug"}},
		{condition("stage", "is_none_of", word(strings.ToUpper(early))), []string{"Bare", "Low bug", "Urgent bug"}},
		{condition("priority", "is_empty"), []string{"Bare"}},
	} {
		s.requireMatches(t, s.owner, `"filter":`+c.filter, c.want...)
	}
	s.requireMatches(t, s.owner, "", "Bare", "Urgent feature", "Low feature", "Low bug", "Urgent bug")
}

const me = `{"me":true}`

func relative(unit string, offset int) string {
	return fmt.Sprintf(`{"relativeDate":{"unit":%q,"offset":%d}}`, unit, offset)
}

// pages follows the cursors of a query and returns the keys on each page.
func (s team) pages(t *testing.T, token, members string, total int) [][]string {
	t.Helper()
	pages, cursor := [][]string{}, ""
	for {
		page := s.query(t, token, members+cursor)
		if page.Total != total {
			t.Errorf("page %d of %s counts %d, want %d", len(pages)+1, members, page.Total, total)
		}
		keys := []string{}
		for _, i := range page.Items {
			keys = append(keys, i.Key)
		}
		pages = append(pages, keys)
		if page.NextCursor == nil {
			return pages
		}
		if len(pages) > 20 {
			t.Fatalf("%s does not end: %v", members, pages)
		}
		cursor = fmt.Sprintf(`,"cursor":%q`, *page.NextCursor)
	}
}

func testTiedPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-tied", "TIE")
	priorities := s.choices(t, priorityCatalog)
	size, stage, noted := s.field(t, "size", "Size", "number", ""), s.field(t, "stage", "Stage", "select", `{"options":[{"name":"Zeta","color":"#0091ff"},{"name":"Alpha","color":"#0091ff"}]}`), s.field(t, "noted", "Noted", "date_time", "")
	s.enable(t, "projects/"+s.project.ID, activation(size, true, false, ""), activation(stage, true, false, ""), activation(noted, true, false, ""))
	zeta, alpha := stage.option(t, "Zeta"), stage.option(t, "Alpha")
	for n, i := range []struct {
		priority int
		custom   string
	}{
		{0, `"size":"2","stage":"` + alpha + `"`}, {3, `"size":"10"`}, {0, `"stage":"` + zeta + `"`}, {3, `"size":"2","stage":"` + alpha + `","noted":"2026-02-01T10:00:00.123456Z"`},
		{0, `"size":"10","stage":"` + zeta + `"`}, {1, `"noted":"2026-02-01T17:00:00.123456+07:00"`}, {3, `"size":"2"`},
	} {
		s.newItem(t, s.list.ID, "Kept "+fmt.Sprint(n+1), `"priorityId":"`+priorities[i.priority].ID+`","customFields":{`+i.custom+`}`)
	}
	s.newItem(t, s.list.ID, "Other", "")
	for _, c := range []struct {
		sorts string
		want  [][]string
	}{
		{``, [][]string{{"TIE-7", "TIE-6"}, {"TIE-5", "TIE-4"}, {"TIE-3", "TIE-2"}, {"TIE-1"}}},
		{`{"field":"priority"}`, [][]string{{"TIE-5", "TIE-3"}, {"TIE-1", "TIE-6"}, {"TIE-7", "TIE-4"}, {"TIE-2"}}},
		{`{"field":"priority","descending":true}`, [][]string{{"TIE-7", "TIE-4"}, {"TIE-2", "TIE-6"}, {"TIE-5", "TIE-3"}, {"TIE-1"}}},
		{`{"field":"size"}`, [][]string{{"TIE-7", "TIE-4"}, {"TIE-1", "TIE-5"}, {"TIE-2", "TIE-6"}, {"TIE-3"}}},
		{`{"field":"size","descending":true}`, [][]string{{"TIE-5", "TIE-2"}, {"TIE-7", "TIE-4"}, {"TIE-1", "TIE-6"}, {"TIE-3"}}},
		// Options come in their order, not by name.
		{`{"field":"stage"}`, [][]string{{"TIE-5", "TIE-3"}, {"TIE-4", "TIE-1"}, {"TIE-7", "TIE-6"}, {"TIE-2"}}},
		{`{"field":"noted","descending":true}`, [][]string{{"TIE-6", "TIE-4"}, {"TIE-7", "TIE-5"}, {"TIE-3", "TIE-2"}, {"TIE-1"}}},
		{`{"field":"size"},{"field":"priority","descending":true},{"field":"title"}`, [][]string{{"TIE-4", "TIE-7"}, {"TIE-1", "TIE-2"}, {"TIE-5", "TIE-6"}, {"TIE-3"}}},
	} {
		if got := s.pages(t, s.owner, `"query":"Kept","limit":2,"sorts":[`+c.sorts+`]`, 7); !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("sorted by [%s] the pages are %v, want %v", c.sorts, got, c.want)
		}
	}
}

func testQueryCursors(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-cursors", "TURN")
	_, other := s.member(t, "query-cursors-other", s.roles(t)["Member"])
	for _, title := range []string{"One", "Two", "Three"} {
		s.newItem(t, s.list.ID, title, `"dueDate":"2026-03-04"`)
	}
	query := `"sorts":[{"field":"due_date"}],"limit":1`
	cursor := *s.query(t, s.owner, query).NextCursor
	with := func(members, cursor string) string { return fmt.Sprintf(`%s,"cursor":%q`, members, cursor) }
	// The size of a page can change between two pages.
	if got := s.query(t, s.owner, with(`"sorts":[{"field":"due_date"}],"limit":5`, cursor)); !slices.Equal(titles(got.Items), []string{"Two", "One"}) {
		t.Errorf("the rest is %q, want Two and One", titles(got.Items))
	}
	document, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(document), "2026-03-04") {
		t.Fatalf("the cursor holds %s, want the due date to tamper with", document)
	}
	// Another identity would end the cursors that clients got from an earlier version.
	identity := sha256.Sum256([]byte(`{"WorkspaceID":"` + s.w.ID + `","UserID":"` + s.w.OwnerID + `","Query":{"ProjectID":"","ListID":"","FolderID":"","Query":"","Archived":false,` +
		`"Expression":null,"Sorts":[{"Field":"due_date","Descending":false}],"GroupBy":"","Group":null,"TimeZone":""}}`))
	if want := base64.RawURLEncoding.EncodeToString(identity[:]); !strings.Contains(string(document), `"query":"`+want+`"`) {
		t.Errorf("the cursor holds %s, want the query %s", document, want)
	}
	forged := func(old, changed string) string {
		return base64.RawURLEncoding.EncodeToString([]byte(strings.Replace(string(document), old, changed, 1)))
	}
	for name, c := range map[string]struct{ token, members string }{
		"another order":    {s.owner, with(`"sorts":[{"field":"due_date","descending":true}],"limit":1`, cursor)},
		"another filter":   {s.owner, with(query+`,"filter":`+condition("title", "contains", word("T")), cursor)},
		"another place":    {s.owner, with(query+`,"listId":"`+s.list.ID+`"`, cursor)},
		"another viewer":   {other, with(query, cursor)},
		"no cursor":        {s.owner, with(query, "next")},
		"no date":          {s.owner, with(query, forged("2026-03-04", "2026-03-99"))},
		"one more value":   {s.owner, with(query, forged(`["2026-03-04"`, `["2026-03-04","2026-03-04"`))},
		"an empty address": {s.owner, with(query, forged(`"id":"`, `"id":"x`))},
	} {
		t.Run(name, func(t *testing.T) { s.refuseQuery(t, c.token, c.members, "cursor") })
	}
}

// The local days of these two zones always differ, by 25 hours.
const (
	earlyZone = "Pacific/Kiritimati"
	lateZone  = "Pacific/Niue"
)

// steadily runs check with the present days in earlyZone and lateZone. Every day begins at a
// full hour in both, so it waits for a near one to pass, or a day could end during check.
func steadily(t *testing.T, check func(t *testing.T, early, late time.Time)) {
	t.Helper()
	days := func() (early, late time.Time) {
		var days [2]time.Time
		for i, name := range []string{earlyZone, lateZone} {
			zone, err := time.LoadLocation(name)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().In(zone)
			days[i] = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		}
		return days[0], days[1]
	}
	early, late := days()
	if time.Now().UTC().Minute() == 59 {
		time.Sleep(time.Until(time.Now().Truncate(time.Hour).Add(time.Hour + time.Second)))
		early, late = days()
	}
	check(t, early, late)
}

func testQueryViewers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-viewers", "VIEW")
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	auditor := s.field(t, "auditor", "Auditor", "user", "")
	s.enable(t, "projects/"+s.project.ID, activation(auditor, true, false, ""))
	reader := s.role(t, "Reader", all("folder.view", "work_item.view", "work_item.view_field")...)
	ada, adaToken := s.member(t, "query-viewers-ada", reader)
	bob, bobToken := s.member(t, "query-viewers-bob", reader)
	// Nothing reaches Bob in the folder.
	s.assign(t, folder.ID, bob, s.role(t, "Nothing"))
	authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":"`+earlyZone+`"}`, adaToken, 200, "")
	authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":"`+lateZone+`"}`, bobToken, 200, "")
	s.newItem(t, s.list.ID, "Ada", `"assignees":["`+ada+`"]`)
	s.newItem(t, s.list.ID, "Bob", `"assignees":["`+bob+`"]`)
	s.newItem(t, s.list.ID, "Both", `"assignees":["`+ada+`","`+bob+`"]`)
	s.newItem(t, s.list.ID, "Audited", setting("auditor", `"`+bob+`"`))
	s.newItem(t, closed.ID, "Closed", `"assignees":["`+ada+`"]`)

	mine := `"filter":` + anyOf(condition("assignees", "is_any_of", me), condition("auditor", "is_any_of", me))
	s.requireMatches(t, adaToken, mine, "Closed", "Both", "Ada")
	s.requireMatches(t, bobToken, mine, "Audited", "Both", "Bob")
	s.requireMatches(t, bobToken, `"filter":`+condition("assignees", "is_none_of", me), "Audited", "Ada")
	s.requireMatches(t, adaToken, `"filter":`+condition("created_by", "is_any_of", me))
	s.requireMatches(t, bobToken, "", "Audited", "Both", "Bob", "Ada")

	steadily(t, func(t *testing.T, early, late time.Time) {
		for day := late.AddDate(0, 0, -1); !day.After(early); day = day.AddDate(0, 0, 1) {
			s.newItem(t, s.list.ID, "Due "+day.Format(time.DateOnly), `"dueDate":"`+day.Format(time.DateOnly)+`"`)
		}
		dueEarly, dueLate := "Due "+early.Format(time.DateOnly), "Due "+late.Format(time.DateOnly)
		today := `"filter":` + condition("due_date", "equals", relative("day", 0))
		s.requireMatches(t, adaToken, today, dueEarly)
		s.requireMatches(t, bobToken, today, dueLate)
		// The preferences win over the device, which decides for those who left it to it.
		s.requireMatches(t, adaToken, today+`,"timeZone":"`+lateZone+`"`, dueEarly)
		s.requireMatches(t, s.owner, today+`,"timeZone":"`+lateZone+`"`, dueLate)
		s.requireMatches(t, s.owner, today+`,"timeZone":"`+earlyZone+`"`, dueEarly)
		s.requireMatches(t, bobToken, `"filter":`+condition("due_date", "before", relative("day", 0)), "Due "+late.AddDate(0, 0, -1).Format(time.DateOnly))
		s.requireMatches(t, adaToken, `"filter":`+condition("due_date", "after", relative("day", 0)))
		// A day of a moment is one of the viewer too.
		created := `"query":"Both","filter":` + condition("created_at", "equals", word(early.Format(time.DateOnly)))
		s.requireMatches(t, adaToken, created, "Both")
		s.requireMatches(t, bobToken, created)
	})
}

func testRelativePeriods(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-periods", "WEEK")
	steadily(t, func(t *testing.T, today, _ time.Time) {
		stored := []string{}
		for n := -8; n <= 8; n++ {
			day := today.AddDate(0, 0, n).Format(time.DateOnly)
			stored = append(stored, day)
			s.newItem(t, s.list.ID, day, `"startDate":"`+day+`"`)
		}
		slices.Reverse(stored)
		// Counted from the calendar: the first day of a week is the latest one with its name.
		for name, first := range map[string]time.Weekday{"monday": time.Monday, "saturday": time.Saturday, "sunday": time.Sunday} {
			authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":"`+earlyZone+`","firstWeekday":"`+name+`"}`, s.owner, 200, "")
			start := today
			for start.Weekday() != first {
				start = start.AddDate(0, 0, -1)
			}
			from, to := start.Format(time.DateOnly), start.AddDate(0, 0, 7).Format(time.DateOnly)
			within, before, after := []string{}, []string{}, []string{}
			for _, day := range stored {
				switch {
				case day < from:
					before = append(before, day)
				case day >= to:
					after = append(after, day)
				default:
					within = append(within, day)
				}
			}
			week := relative("week", 0)
			s.requireMatches(t, s.owner, `"filter":`+condition("start_date", "equals", week), within...)
			s.requireMatches(t, s.owner, `"filter":`+condition("start_date", "before", week), before...)
			s.requireMatches(t, s.owner, `"filter":`+condition("start_date", "after", week), after...)
			s.requireMatches(t, s.owner, `"filter":`+condition("start_date", "on_or_before", week), append(slices.Clone(within), before...)...)
			s.requireMatches(t, s.owner, `"filter":`+condition("start_date", "between", relative("week", -1), week), append(slices.Clone(within), slices.DeleteFunc(slices.Clone(before), func(day string) bool {
				return day < start.AddDate(0, 0, -7).Format(time.DateOnly)
			})...)...)
		}
		month := today.Format("2006-01")
		within := slices.DeleteFunc(slices.Clone(stored), func(day string) bool { return !strings.HasPrefix(day, month) })
		s.requireMatches(t, s.owner, `"filter":`+condition("start_date", "equals", relative("month", 0)), within...)
	})
}

func testUnusableFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-unusable", "HIDE")
	secret, gone := s.field(t, "secret", "Secret", "checkbox", ""), s.field(t, "gone", "Gone", "checkbox", "")
	s.enable(t, "projects/"+s.project.ID, activation(secret, true, false, ""))
	_, token := s.member(t, "query-unusable-viewer", s.role(t, "Titles", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "priority"), grant("view_field", "ALL", "gone"))...))
	s.newItem(t, s.list.ID, "Plain", `"dueDate":"2026-01-02","customFields":{"secret":true}`)
	uses := func(key string) string {
		return `"filter":` + allOf(condition("title", "contains", word("Plain")), anyOf(condition(key, "is_empty"))) + `,"sorts":[{"field":"title"},{"field":"` + key + `"}],"groupBy":"` + key + `"`
	}
	where := []string{"filter.all.1.any.0.condition.field", "groupBy", "sorts.1.field"}
	unknown := s.refuseQuery(t, token, uses("nowhere"), where...)
	for _, key := range []string{"secret", "due_date", "assignees", "sub_items", "Title"} {
		if got := s.refuseQuery(t, token, uses(key), where...); string(got) != string(unknown) {
			t.Errorf("%q is refused with %s, want the answer for an unknown field %s", key, got, unknown)
		}
	}
	// Until it is removed, the other field is one like all.
	if got := s.query(t, token, uses("gone")); got.Total != 1 || got.groups(nil) != "- 1" {
		t.Errorf("finds %+v by a field without a value, want one work item", got)
	}
	s.undefine(t, s.owner, gone.ID, 204, "")
	if got := s.refuseQuery(t, token, uses("gone"), where...); string(got) != string(unknown) {
		t.Errorf("a removed field is refused with %s, want %s", got, unknown)
	}
	if got := s.query(t, s.owner, uses("secret")); got.Total != 0 {
		t.Errorf("the owner finds %+v without the secret, want nothing", got)
	}
}

func testPartlyHiddenFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-partly", "PART")
	cost, team := s.field(t, "cost", "Cost", "number", ""), s.field(t, "team", "Team", "multi_select", `{"options":[{"name":"Red","color":"#0091ff"},{"name":"Blue","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""), activation(team, true, false, ""))
	folder := s.folder(t, s.project, "Open", "")
	open := s.team.list(t, s.project, "Open", folder.ID)
	red, blue := team.option(t, "Red"), team.option(t, "Blue")
	id, token := s.member(t, "query-partly-viewer", s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ASSIGNED_TO_ME", ""))...))
	s.assign(t, folder.ID, id, s.roles(t)["Guest"])
	fields := func(cost, due string, options ...string) string {
		return `"dueDate":"` + due + `","customFields":{"cost":"` + cost + `","team":` + jsonList(options) + `}`
	}
	// The hidden values fall while the IDs rise, so that an order by them would show.
	s.newItem(t, s.list.ID, "Hidden high", fields("9", "2026-01-09", red))
	s.newItem(t, open.ID, "Open", fields("5", "2026-01-05", red, blue))
	s.newItem(t, s.list.ID, "Hidden low", fields("1", "2026-01-01", blue))
	s.newItem(t, s.list.ID, "Assigned", `"assignees":["`+id+`"],`+fields("7", "2026-01-07", blue))
	s.newItem(t, open.ID, "Bare", "")
	for _, c := range []struct {
		members string
		want    []string
	}{
		{`"filter":` + condition("cost", "greater_than", word("0")), []string{"Assigned", "Open"}},
		{`"filter":` + condition("cost", "equals", word("9")), nil},
		{`"filter":` + condition("cost", "does_not_equal", word("5")), []string{"Bare", "Assigned", "Hidden low", "Hidden high"}},
		{`"filter":` + condition("cost", "does_not_equal", word("9")), []string{"Bare", "Assigned", "Hidden low", "Open", "Hidden high"}},
		{`"filter":` + condition("cost", "is_empty"), []string{"Bare", "Hidden low", "Hidden high"}},
		{`"filter":` + condition("cost", "is_not_empty"), []string{"Assigned", "Open"}},
		{`"filter":` + condition("team", "is_none_of", word(red)), []string{"Bare", "Assigned", "Hidden low", "Hidden high"}},
		{`"filter":` + condition("due_date", "on_or_before", word("2026-01-05")), []string{"Open"}},
		{`"filter":` + anyOf(condition("cost", "equals", word("1")), allOf(condition("title", "contains", word("hidden")), condition("due_date", "is_empty"))), []string{"Hidden low", "Hidden high"}},
		{`"sorts":[{"field":"cost"}]`, []string{"Open", "Assigned", "Bare", "Hidden low", "Hidden high"}},
		{`"sorts":[{"field":"cost","descending":true}]`, []string{"Assigned", "Open", "Bare", "Hidden low", "Hidden high"}},
		{`"sorts":[{"field":"due_date","descending":true}]`, []string{"Assigned", "Open", "Bare", "Hidden low", "Hidden high"}},
	} {
		s.requireMatches(t, token, c.members, c.want...)
	}
	names := map[string]string{red: "Red", blue: "Blue"}
	for groupBy, want := range map[string][2]string{
		"team":     {"Red 1, Blue 2, - 3", "Red 2, Blue 3, - 1"},
		"due_date": {"2026-01-05 1, 2026-01-07 1, - 3", "2026-01-01 1, 2026-01-05 1, 2026-01-07 1, 2026-01-09 1, - 1"},
	} {
		for i, viewer := range []string{token, s.owner} {
			if got := s.query(t, viewer, `"groupBy":"`+groupBy+`"`); got.groups(names) != want[i] || got.Total != 5 {
				t.Errorf("viewer %d sees the groups %s of %d by %s, want %s of 5", i, got.groups(names), got.Total, groupBy, want[i])
			}
		}
	}
	if got := s.query(t, token, `"groupBy":"team","group":""`); !slices.Equal(titles(got.Items), []string{"Bare", "Hidden low", "Hidden high"}) {
		t.Errorf("without a team are %q, want the bare and both hidden ones", titles(got.Items))
	}
	// No page tells the hidden values, and neither does its cursor.
	page := s.query(t, token, `"sorts":[{"field":"cost"}],"limit":4`)
	if document, err := base64.RawURLEncoding.DecodeString(*page.NextCursor); err != nil || !strings.Contains(string(document), `"values":[null]`) {
		t.Errorf("the cursor holds %s (%v), want no value", document, err)
	}
}

// testHiddenReferences refers to a work item that the viewer may not view.
func testHiddenReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-references", "REF")
	related := s.field(t, "related", "Related", "work_items", "")
	s.enable(t, "projects/"+s.project.ID, activation(related, true, false, ""))
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	id, token := s.member(t, "query-references-viewer", s.roles(t)["Guest"])
	s.assign(t, folder.ID, id, s.role(t, "Nothing"))
	hidden, shown := s.newItem(t, closed.ID, "Hidden", ""), s.newItem(t, s.list.ID, "Shown", "")
	s.newItem(t, s.list.ID, "Below hidden", `"parentId":"`+hidden.ID+`","customFields":{"related":["`+hidden.ID+`"]}`)
	s.newItem(t, s.list.ID, "Below shown", `"parentId":"`+shown.ID+`","customFields":{"related":["`+hidden.ID+`","`+shown.ID+`"]}`)
	names := map[string]string{hidden.ID: "Hidden", shown.ID: "Shown"}
	for _, key := range []string{"parent", "related"} {
		s.requireMatches(t, token, `"filter":`+condition(key, "is_any_of", word(hidden.ID)))
		s.requireMatches(t, token, `"filter":`+condition(key, "is_not_empty"), "Below shown")
		s.requireMatches(t, token, `"sorts":[{"field":"`+key+`"}]`, "Below shown", "Below hidden", "Shown")
		if got := s.query(t, token, `"groupBy":"`+key+`"`).groups(names); got != "Shown 1, - 2" {
			t.Errorf("groups by %s = %s, want Shown 1, - 2", key, got)
		}
		s.refuseQuery(t, token, `"groupBy":"`+key+`","group":"Hidden"`, "group")
		s.requireMatches(t, s.owner, `"filter":`+condition(key, "is_empty"), "Shown", "Hidden")
	}
	if got := s.query(t, s.owner, `"groupBy":"related"`).groups(names); got != "Hidden 2, Shown 1, - 2" {
		t.Errorf("the owner sees the groups %s, want Hidden 2, Shown 1, - 2", got)
	}
}

// testManyReferences keeps a look at each parent from taking longer with every other work
// item, which a request does not survive.
func testManyReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-many", "MANY")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	a.state.InsertSubItems(t, parent.ID, 5000, false)
	got := s.query(t, s.owner, `"groupBy":"parent","sorts":[{"field":"parent"}],"limit":1`)
	if groups := got.groups(map[string]string{parent.ID: "Parent"}); groups != "Parent 5000, - 1" || got.Total != 5001 {
		t.Errorf("groups by the parent = %s of %d, want Parent 5000, - 1 of 5001", groups, got.Total)
	}
	filled := s.show(t, s.owner, `"groupBy":"parent","sorts":[{"field":"parent"}],"groupLimit":2`)
	if lines, want := filled.filled(map[string]string{parent.ID: "Parent", "": "-"}), []string{"Parent 5000: MANY-5001 MANY-5000 ...", "- 1: MANY-1"}; !slices.Equal(lines, want) {
		t.Errorf("the groups by the parent start as %q, want %q", lines, want)
	}
}

// testEveryQueryField compares, sorts and groups by each field with a work item that has a
// value in all of them, beside a bare one.
func testEveryQueryField(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-every", "EACH")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	custom := s.everyField(t)
	custom["work_items"] = s.field(t, "a_work_items", "Related", "work_items", "")
	s.enableEvery(t, "projects/"+s.project.ID)
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	other, _ := s.member(t, "query-every-other", s.roles(t)["Member"])
	bare := s.newItem(t, s.list.ID, "Bare", `"priorityId":""`)
	one, two, owner := custom["multi_select"].option(t, "One"), custom["multi_select"].option(t, "Two"), s.w.OwnerID
	list := s.team.list(t, s.project, "Full", "")
	full := s.newItem(t, list.ID, "Full 100%", `"typeId":"`+types[1].ID+`","priorityId":"`+priorities[0].ID+`","description":"Long story","labelIds":["`+api.ID+`"],`+assignment(owner, owner, other)+
		`,"startDate":"2026-01-01","dueDate":"2026-01-31","reviewLink":"https://example.test/pull/1","parentId":"`+bare.ID+`","customFields":{"a_text":"Some text","a_long_text":"One\nTwo","a_url":"https://example.test/a",
		"a_email":"someone@example.test","a_percentage":"12.5","a_number":"-4.25","a_currency":"15000","a_date":"2026-02-28","a_date_time":"2026-02-01T10:00:00+07:00","a_checkbox":false,
		"a_user":"`+other+`","a_users":["`+owner+`","`+other+`"],"a_select":"`+custom["select"].option(t, "Two")+`","a_multi_select":["`+one+`","`+two+`"],"a_work_items":["`+bare.ID+`"]}`)
	id := func(id string) [2]string { return [2]string{word(id), word(unknownID)} }
	number := func(n string) [2]string { return [2]string{word(n), word("99")} }
	date := func(day string) [2]string { return [2]string{word(day), word("2020-01-01")} }
	for _, c := range []struct {
		field, operator string
		// The first operand finds the full one alone, and the second one nothing.
		operands [2]string
		group    string
	}{
		{"title", "contains", [2]string{word("L 100%"), word("L_100")}, "none"},
		{"title", "equals", [2]string{word("full 100%"), word("Full")}, "none"},
		{"description", "contains", [2]string{word("STORY"), word("%")}, "none"},
		{"status", "is_any_of", [2]string{}, ""},
		{"type", "is_any_of", id(types[1].ID), ""},
		{"priority", "is_any_of", id(priorities[0].ID), ""},
		{"labels", "is_any_of", id(api.ID), ""},
		{"assignees", "is_any_of", id(other), ""},
		{"primary_assignee", "is_any_of", [2]string{me, word(other)}, ""},
		{"start_date", "equals", date("2026-01-01"), ""},
		{"due_date", "equals", date("2026-01-31"), ""},
		{"review_link", "contains", [2]string{word("pull/1"), word("pull/2")}, "none"},
		{"list", "is_any_of", id(list.ID), ""},
		{"parent", "is_any_of", id(bare.ID), ""},
		{"created_at", "equals", [2]string{word(written(full.CreatedAt)), word("2026-01-01T00:00:00Z")}, "none"},
		{"updated_at", "equals", [2]string{word(written(full.UpdatedAt)), word("2026-01-01T00:00:00Z")}, "none"},
		{"a_text", "equals", [2]string{word("some TEXT"), word("Some")}, "none"},
		{"a_long_text", "contains", [2]string{word("two"), word("three")}, "none"},
		{"a_url", "contains", [2]string{word("example"), word("other")}, "none"},
		{"a_email", "contains", [2]string{word("@example"), word("@other")}, "none"},
		{"a_percentage", "equals", number("12.50"), "none"},
		{"a_number", "equals", number("-4.25"), "none"},
		{"a_currency", "greater_than_or_equal", [2]string{word("15000"), word("15001")}, "none"},
		{"a_date", "equals", date("2026-02-28"), ""},
		{"a_date_time", "equals", [2]string{word("2026-02-01T03:00:00Z"), word("2026-02-01T10:00:00Z")}, "none"},
		{"a_checkbox", "equals", [2]string{`{"boolean":false}`, `{"boolean":true}`}, "false"},
		{"a_user", "is_any_of", [2]string{word(other), me}, ""},
		{"a_users", "is_any_of", [2]string{me, word(unknownID)}, ""},
		{"a_select", "is_any_of", [2]string{word(custom["select"].option(t, "Two")), word(custom["select"].option(t, "One"))}, ""},
		{"a_multi_select", "is_any_of", [2]string{word(two), ""}, ""},
		{"a_work_items", "is_any_of", id(bare.ID), ""},
	} {
		if c.operands[0] != "" {
			s.requireMatches(t, s.owner, `"filter":`+condition(c.field, c.operator, c.operands[0]), "Full 100%")
		}
		if c.operands[1] != "" {
			s.requireMatches(t, s.owner, `"filter":`+condition(c.field, c.operator, c.operands[1]))
		}
		if !slices.Contains([]string{"description", "review_link", "a_long_text", "a_url"}, c.field) {
			if got := s.query(t, s.owner, `"sorts":[{"field":"`+c.field+`"}],"limit":1`); got.Total != 2 || got.NextCursor == nil {
				t.Errorf("sorted by %s it finds %+v, want the first of two", c.field, got)
			} else if next := s.query(t, s.owner, fmt.Sprintf(`"sorts":[{"field":%q}],"limit":1,"cursor":%q`, c.field, *got.NextCursor)); len(next.Items) != 1 || next.Items[0].ID == got.Items[0].ID || next.NextCursor != nil {
				t.Errorf("sorted by %s the second page is %+v, want the other one alone", c.field, next)
			}
		}
		if c.group == "none" {
			s.refuseQuery(t, s.owner, `"groupBy":"`+c.field+`"`, "groupBy")
			continue
		}
		grouped := s.query(t, s.owner, `"groupBy":"`+c.field+`"`)
		if len(grouped.Groups) == 0 || c.group != "" && grouped.Groups[0].Value != c.group {
			t.Errorf("groups by %s are %+v, want at least one, first %q", c.field, grouped.Groups, c.group)
		}
		for _, g := range grouped.Groups {
			if got := s.query(t, s.owner, fmt.Sprintf(`"groupBy":%q,"group":%q`, c.field, g.Value)); len(got.Items) != g.Count || got.Total != 2 {
				t.Errorf("the group %q by %s holds %d of %d, want its %d of 2", g.Value, c.field, len(got.Items), got.Total, g.Count)
			}
		}
	}
	for key, unordered := range map[string]bool{"description": true, "review_link": true, "a_long_text": true, "a_url": true, "title": false} {
		if unordered {
			s.refuseQuery(t, s.owner, `"sorts":[{"field":"`+key+`"}]`, "sorts.0.field")
		}
	}
}

func testQueryGroups(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-groups", "BAND")
	pending, ready, done := s.flow.status(t, "Pending"), s.flow.status(t, "Ready to Test"), s.flow.status(t, "Done")
	ada, _ := s.member(t, "query-groups-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "query-groups-bob", s.roles(t)["Member"])
	place := func(title, status string, assignees ...string) {
		i := s.newItem(t, s.list.ID, title, `"assignees":`+jsonList(assignees))
		a.state.PlaceWorkItem(t, i.ID, s.list.ID, status)
	}
	place("One", done, bob)
	place("Two", pending, ada, bob)
	place("Three", ready)
	place("Four", pending, bob)
	place("Five", pending)
	names := map[string]string{pending: "Pending", ready: "Ready", done: "Done", ada: "Ada", bob: "Bob"}
	for _, c := range []struct{ groupBy, want string }{
		{"status", "Pending 3, Ready 1, Done 1"},
		{"status.effect", "not_started 3, in_progress 1, completed 1"},
		{"assignees", "Ada 1, Bob 3, - 2"},
	} {
		if got := s.query(t, s.owner, `"groupBy":"`+c.groupBy+`"`); got.groups(names) != c.want || got.Total != 5 {
			t.Errorf("groups by %s = %s of %d, want %s of 5", c.groupBy, got.groups(names), got.Total, c.want)
		}
	}
	filtered := s.query(t, s.owner, `"groupBy":"status","filter":`+condition("assignees", "is_not_empty"))
	if got := filtered.groups(names); got != "Pending 2, Done 1" || filtered.Total != 3 {
		t.Errorf("groups of the assigned ones = %s of %d, want Pending 2, Done 1 of 3", got, filtered.Total)
	}
	bobs := `"groupBy":"assignees","group":"` + strings.ToUpper(bob) + `","sorts":[{"field":"title"}],"limit":2`
	if got := s.pages(t, s.owner, bobs, 5); !slices.EqualFunc(got, [][]string{{"BAND-4", "BAND-1"}, {"BAND-2"}}, slices.Equal) {
		t.Errorf("the pages of the group are %v, want BAND-4 and BAND-1, then BAND-2", got)
	}
	if got := s.query(t, s.owner, `"groupBy":"assignees","group":"`+unknownID+`"`); len(got.Items) != 0 || got.groups(names) != "Ada 1, Bob 3, - 2" {
		t.Errorf("a group without items shows %+v, want none and all groups", got)
	}
	s.refuseQuery(t, s.owner, `"group":""`, "group")
	s.refuseQuery(t, s.owner, `"groupBy":"status.effect","group":"started"`, "group")
	s.refuseQuery(t, s.owner, `"groupBy":"title","group":"One"`, "groupBy")
}

func testQueryPlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-places", "HERE")
	outer := s.folder(t, s.project, "Outer", "")
	inner := s.folder(t, s.project, "Inner", outer.ID)
	beside := s.folder(t, s.project, "Beside", "")
	near, _ := s.team.project(t, s.owner, "NEAR", selects(s.flow.ID), 201, "")
	in := s.team.list(t, s.project, "In", outer.ID)
	for _, i := range []struct{ list, title string }{
		{s.list.ID, "Root"}, {in.ID, "Outer"}, {s.team.list(t, s.project, "Deep", inner.ID).ID, "Inner"}, {s.team.list(t, s.project, "By", beside.ID).ID, "Beside"}, {s.team.list(t, near, "Near", "").ID, "Near"},
	} {
		s.newItem(t, i.list, i.title, "")
	}
	put := s.newItem(t, in.ID, "Put away", "")
	apiHTTP(t, a.base, "POST", s.path("work-items/"+put.ID+"/archive"), `{"updatedAt":"`+written(put.UpdatedAt)+`"}`, s.owner, 200, "")
	for _, c := range []struct {
		members string
		want    []string
	}{
		{`"projectId":"` + s.project.ID + `"`, []string{"Beside", "Inner", "Outer", "Root"}},
		{`"folderId":"` + strings.ToUpper(outer.ID) + `"`, []string{"Inner", "Outer"}},
		{`"folderId":"` + inner.ID + `"`, []string{"Inner"}},
		{`"listId":"` + in.ID + `"`, []string{"Outer"}},
		{`"folderId":"` + in.ID + `"`, nil},
		{`"folderId":"` + unknownID + `"`, nil},
		{`"folderId":"` + outer.ID + `","archived":true`, []string{"Put away"}},
		{`"folderId":"` + outer.ID + `","query":"here-3"`, []string{"Inner"}},
		{`"projectId":"` + s.project.ID + `","filter":` + condition("title", "contains", word("e")), []string{"Beside", "Inner", "Outer"}},
		{`"filter":` + condition("project", "is_none_of", word(s.project.ID)), []string{"Near"}},
	} {
		s.requireMatches(t, s.owner, c.members, c.want...)
	}
	id, token := s.member(t, "query-places-insider")
	s.assign(t, inner.ID, id, s.roles(t)["Guest"])
	s.requireMatches(t, token, `"folderId":"`+outer.ID+`"`, "Inner")
	s.requireMatches(t, token, `"folderId":"`+beside.ID+`"`)
	s.refuseQuery(t, s.owner, `"projectId":"`+s.project.ID+`","listId":"`+in.ID+`"`, "folderId", "listId", "projectId")
	apiHTTP(t, a.base, "POST", s.path("work-item-query"), "{}", a.newTeam(t, "query-places-stranger").owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("work-item-query"), "{}", a.token, 403, "AUTH_FORBIDDEN")
}

func testRefusedQueries(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-refusals", "DENY")
	stage := s.field(t, "stage", "Stage", "select", `{"options":[{"name":"Late","color":"#0091ff"}]}`)
	checked := s.field(t, "checked", "Checked", "checkbox", "")
	s.enable(t, "projects/"+s.project.ID, activation(stage, true, false, ""), activation(checked, true, false, ""))
	s.newItem(t, s.list.ID, "Unseen", "")
	right := condition("title", "contains", word("Unseen"))
	// Everything that is wrong is named at once, and what is right is not.
	s.refuseQuery(t, s.owner, `"groupBy":"description","sorts":[{"field":"title"},{"field":"nowhere"}],"filter":`+allOf(right, condition("title", "before", word("2026-01-01")), anyOf(
		condition("nowhere", "is_empty"), right, condition("due_date", "between", word("2026-01-01")), condition("stage", "is_any_of", word(stage.option(t, "Late")), word(unknownID), me))),
		"filter.all.1.condition.operator", "filter.all.2.any.0.condition.field", "filter.all.2.any.2.condition.operands", "filter.all.2.any.3.condition.operands.1", "filter.all.2.any.3.condition.operands.2",
		"groupBy", "sorts.1.field")
	nested := func(groups int) string {
		return strings.Repeat(`{"all":[`, groups) + right + strings.Repeat("]}", groups)
	}
	s.requireMatches(t, s.owner, `"filter":`+nested(5), "Unseen")
	s.requireMatches(t, s.owner, `"filter":`+anyOf(slices.Repeat([]string{right}, 100)...), "Unseen")
	for _, c := range []struct{ filter, want string }{
		{nested(6), "filter.all.0.all.0.all.0.all.0.all.0"},
		{anyOf(slices.Repeat([]string{right}, 101)...), "filter"},
		{`{}`, "filter"},
		{`{"all":[]}`, "filter"},
		{allOf(`{"any":[]}`), "filter.all.0"},
		{`{"all":[` + right + `],"any":[` + right + `]}`, "filter"},
		{`{"all":[` + right + `],"or":[]}`, "filter.or"},
		{condition("title", "matches", word("a")), "filter.condition.operator"},
		{condition("title", "is_empty"), "filter.condition.operator"},
		{condition("status", "contains", word("a")), "filter.condition.operator"},
		{condition("due_date", "is_empty", word("2026-01-01")), "filter.condition.operands"},
		{condition("type", "is_any_of"), "filter.condition.operands"},
		{condition("title", "contains", word(" ")), "filter.condition.operands.0"},
		{condition("title", "contains", `{"text":"\u0000"}`), "filter.condition.operands.0"},
		{condition("title", "contains", word(strings.Repeat("a", 1001))), "filter.condition.operands.0"},
		{condition("title", "contains", me), "filter.condition.operands.0"},
		{condition("type", "is_any_of", word("Bug")), "filter.condition.operands.0"},
		{condition("type", "is_any_of", me), "filter.condition.operands.0"},
		{condition("assignees", "is_any_of", `{"me":false}`), "filter.condition.operands.0"},
		{condition("assignees", "is_any_of", `{"me":true,"text":"`+unknownID+`"}`), "filter.condition.operands.0"},
		{condition("assignees", "is_any_of", `{}`), "filter.condition.operands.0"},
		{condition("status.effect", "is_any_of", word("started")), "filter.condition.operands.0"},
		{condition("checked", "equals", word("true")), "filter.condition.operands.0"},
		{condition("due_date", "before", word("2026-02-30")), "filter.condition.operands.0"},
		{condition("due_date", "before", word("2026-02-01T00:00:00Z")), "filter.condition.operands.0"},
		{condition("due_date", "before", relative("year", 0)), "filter.condition.operands.0"},
		{condition("due_date", "before", relative("day", 10001)), "filter.condition.operands.0"},
		{condition("created_at", "after", word("0001-01-01T00:00:00+01:00")), "filter.condition.operands.0"},
	} {
		s.refuseQuery(t, s.owner, `"filter":`+c.filter, c.want)
	}
	s.refuseQuery(t, s.owner, `"timeZone":"Asia/Atlantis"`, "timeZone")
	s.refuseQuery(t, s.owner, `"limit":101,"listId":"here","sorts":[`+strings.Join(slices.Repeat([]string{`{"field":"title"}`}, 4), ",")+`]`, "limit", "listId", "sorts")
}
