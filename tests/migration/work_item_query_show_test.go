package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// shownItem is a work item of a query that asks for fields.
type shownItem struct {
	workItem
	CustomFields map[string]any
}

// shownMatches is what itemMatches leaves out.
type shownMatches struct {
	Items  []shownItem
	Total  int
	Groups []struct {
		Value      string
		Count      int
		Items      *[]shownItem
		NextCursor *string
	}
	NextCursor *string
	References *[]struct{ ID, Key, Title string }
}

func (s team) show(t *testing.T, token, members string) shownMatches {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-query"), "{"+members+"}", token, 200, "")
	return decoded[shownMatches](t, b)
}

// values writes each work item as "<title> <custom fields as JSON>".
func (m shownMatches) values() []string {
	lines := []string{}
	for _, i := range m.Items {
		lines = append(lines, i.Title+" "+jsonOf(i.CustomFields))
	}
	return lines
}

// referred writes each reference as "<key> <title>", and "absent" when there is no list.
func (m shownMatches) referred() string {
	if m.References == nil {
		return "absent"
	}
	names := []string{}
	for _, r := range *m.References {
		names = append(names, r.Key+" "+r.Title)
	}
	return strings.Join(names, ", ")
}

// testChosenFields asks for the values of some custom fields with the work items.
func testChosenFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-chosen", "PICK")
	cost, related, lead := s.field(t, "cost", "Cost", "number", ""), s.field(t, "related", "Related", "work_items", ""), s.field(t, "lead", "Lead", "user", "")
	local, old := s.field(t, "local", "Local", "text", ""), s.field(t, "old", "Old", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""), activation(related, true, false, ""), activation(lead, true, false, ""), activation(old, true, false, ""))
	secret, open := s.folder(t, s.project, "Secret", ""), s.folder(t, s.project, "Open", "")
	secretList, openList := s.team.list(t, s.project, "Secret", secret.ID), s.team.list(t, s.project, "Open", open.ID)
	s.enable(t, "lists/"+openList.ID, activation(local, true, false, ""))
	viewer, token := s.member(t, "query-chosen-viewer", s.role(t, "Narrow", append(all("folder.view", "work_item.view"),
		grant("view_field", "ASSIGNED_TO_ME", ""), grant("edit_field", "ASSIGNED_TO_ME", "cost"), grant("edit_field", "ALL", "related"))...))
	s.assign(t, secret.ID, viewer, s.role(t, "Nothing"))
	s.assign(t, open.ID, viewer, s.roles(t)["Guest"])

	hidden := s.newItem(t, secretList.ID, "Hidden", "")
	blind := s.newItem(t, s.list.ID, "Blind", `"customFields":{"cost":"9","related":["`+hidden.ID+`"],"lead":"`+viewer+`"}`)
	s.newItem(t, s.list.ID, "Mine", `"assignees":["`+viewer+`"],"customFields":{"cost":"7.5","related":["`+hidden.ID+`","`+blind.ID+`"],"lead":"`+viewer+`"}`)
	s.newItem(t, openList.ID, "Open", `"customFields":{"related":["`+hidden.ID+`"],"local":"Here","old":"Kept"}`)
	// The list goes without the field from here on, but the value stays.
	s.enable(t, "lists/"+openList.ID, activation(local, true, false, ""), activation(old, false, false, ""))
	s.newItem(t, openList.ID, "Bare", "")
	names := strings.NewReplacer(hidden.ID, "HIDDEN", blind.ID, "BLIND", viewer, "VIEWER")

	chosen := `"fields":["related","cost","lead","local","old"]`
	for _, c := range []struct {
		viewer, token string
		want          []string
		references    string
		editable      []string
	}{
		{"owner", s.owner, []string{
			`Bare {"cost":null,"lead":null,"local":null,"related":null}`,
			`Open {"cost":null,"lead":null,"local":"Here","old":"Kept","related":["HIDDEN"]}`,
			`Mine {"cost":"7.5","lead":"VIEWER","old":null,"related":["HIDDEN","BLIND"]}`,
			`Blind {"cost":"9","lead":"VIEWER","old":null,"related":["HIDDEN"]}`,
			`Hidden {"cost":null,"lead":null,"old":null,"related":null}`,
		}, "PICK-1 Hidden, PICK-2 Blind", []string{"cost lead local related", "cost lead local old related", "cost lead old related", "cost lead old related", "cost lead old related"}},
		{"viewer", token, []string{
			`Bare {"cost":null,"lead":null,"local":null,"related":null}`,
			`Open {"cost":null,"lead":null,"local":"Here","old":"Kept","related":null}`,
			`Mine {"cost":"7.5","lead":"VIEWER","old":null,"related":["BLIND"]}`,
			`Blind {}`,
		}, "PICK-2 Blind", []string{"", "", "cost related", ""}},
	} {
		got := s.show(t, c.token, chosen)
		lines := got.values()
		for i := range lines {
			lines[i] = names.Replace(lines[i])
		}
		if !slices.Equal(lines, c.want) || got.referred() != c.references {
			t.Errorf("the %s sees\n%s\nwith %s, want\n%s\nwith %s", c.viewer, strings.Join(lines, "\n"), got.referred(), strings.Join(c.want, "\n"), c.references)
		}
		editable := []string{}
		for _, i := range got.Items {
			keys := slices.DeleteFunc(slices.Clone(i.EditableFields), func(key string) bool {
				return !slices.Contains([]string{"cost", "related", "lead", "local", "old"}, key)
			})
			slices.Sort(keys)
			editable = append(editable, strings.Join(keys, " "))
		}
		if !slices.Equal(editable, c.editable) {
			t.Errorf("the %s may edit %q, want %q", c.viewer, editable, c.editable)
		}
	}

	// Only the chosen fields come along, and none unless asked.
	if got := s.show(t, s.owner, `"query":"Blind","fields":["cost","cost"]`); !slices.Equal(got.values(), []string{`Blind {"cost":"9"}`}) || got.referred() != "" {
		t.Errorf("one field shows %q with %q, want the cost alone without references", got.values(), got.referred())
	}
	plain, _ := apiHTTP(t, s.base, "POST", s.path("work-item-query"), `{"groupBy":"status"}`, s.owner, 200, "")
	for _, member := range []string{"customFields", "references"} {
		if strings.Contains(string(plain), `"`+member+`"`) {
			t.Errorf("a query without fields answers with %s: %s", member, plain)
		}
	}
	// What a page shows does not matter to the next one.
	first := s.query(t, s.owner, `"limit":4`)
	if next := s.show(t, s.owner, fmt.Sprintf(`"limit":4,"cursor":%q,"fields":["cost"]`, *first.NextCursor)); !slices.Equal(next.values(), []string{`Hidden {"cost":null}`}) {
		t.Errorf("the second page shows %q, want Hidden with its cost", next.values())
	}

	_, narrow := s.member(t, "query-chosen-narrow", s.role(t, "Cost only", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "cost"))...))
	s.refuseQuery(t, narrow, `"fields":["cost","related"]`, "fields.1")
	s.refuseQuery(t, s.owner, `"fields":["nowhere","cost","title"],"groupBy":"nowhere"`, "fields.0", "fields.2", "groupBy")
	s.refuseQuery(t, s.owner, `"fields":`+jsonList(slices.Repeat([]string{"cost"}, 51)), "fields")
}

// testFilledFieldTypes compares the values in a query with those of a single work item.
func testFilledFieldTypes(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-types", "KIND")
	custom := s.everyField(t)
	s.enableEvery(t, "projects/"+s.project.ID)
	s.newItem(t, s.list.ID, "Full", `"customFields":{"a_text":"Some text","a_long_text":"One\nTwo","a_url":"https://example.test/a","a_email":"someone@example.test","a_percentage":"12.5","a_number":"-4.25",
		"a_currency":"15000","a_date":"2026-02-28","a_date_time":"2026-02-01T10:00:00+07:00","a_checkbox":false,"a_user":"`+s.w.OwnerID+`","a_users":["`+s.w.OwnerID+`"],"a_select":"`+custom["select"].option(t, "Two")+
		`","a_multi_select":["`+custom["multi_select"].option(t, "One")+`"]}`)
	got := s.show(t, s.owner, `"fields":["a_text","a_long_text","a_url","a_email","a_percentage","a_number","a_currency","a_date","a_date_time","a_checkbox","a_user","a_users","a_select","a_multi_select"]`)
	names := strings.NewReplacer(s.w.OwnerID, "OWNER", custom["select"].option(t, "Two"), "TWO", custom["multi_select"].option(t, "One"), "ONE")
	want := `Full {"a_checkbox":false,"a_currency":"15000","a_date":"2026-02-28","a_date_time":"2026-02-01T03:00:00Z","a_email":"someone@example.test","a_long_text":"One\nTwo","a_multi_select":["ONE"],` +
		`"a_number":"-4.25","a_percentage":"12.5","a_select":"TWO","a_text":"Some text","a_url":"https://example.test/a","a_user":"OWNER","a_users":["OWNER"]}`
	if lines := got.values(); len(lines) != 1 || names.Replace(lines[0]) != want {
		t.Errorf("the values are %q, want %s", lines, want)
	}
}

// filled writes each group as "<name> <count>: <keys>", with "..." when more follow and
// "unfilled" without work items.
func (m shownMatches) filled(names map[string]string) []string {
	lines := []string{}
	for _, g := range m.Groups {
		name, named := names[g.Value]
		if !named {
			name = g.Value
		}
		line := fmt.Sprintf("%s %d:", name, g.Count)
		if g.Items == nil {
			line += " unfilled"
		} else {
			for _, i := range *g.Items {
				line += " " + i.Key
			}
		}
		if g.NextCursor != nil {
			line += " ..."
		}
		lines = append(lines, line)
	}
	return lines
}

// testFilledGroups gets the first work items of every group at once, and the rest of each
// with its cursor.
func testFilledGroups(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-filled", "FILL")
	priorities := s.choices(t, priorityCatalog)
	s.enable(t, "projects/"+s.project.ID, activation(s.field(t, "cost", "Cost", "number", ""), true, false, ""), activation(s.field(t, "checked", "Checked", "checkbox", ""), true, false, ""))
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	ada, adaToken := s.member(t, "query-filled-ada", s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ASSIGNED_TO_ME", ""))...))
	bob, _ := s.member(t, "query-filled-bob", s.roles(t)["Member"])
	s.assign(t, folder.ID, ada, s.role(t, "Nothing"))
	urgent, low := `"priorityId":"`+priorities[0].ID+`"`, `"priorityId":"`+priorities[3].ID+`"`
	for n, i := range []struct {
		list, priority, custom string
		people                 []string
	}{
		{s.list.ID, urgent, `"cost":"1","checked":true`, []string{ada, bob}},
		{s.list.ID, urgent, `"cost":"2"`, []string{bob}},
		{s.list.ID, low, `"checked":false`, []string{ada}},
		{s.list.ID, urgent, ``, nil},
		{closed.ID, urgent, `"cost":"5"`, []string{bob}},
		{s.list.ID, low, `"cost":"6","checked":true`, []string{ada, bob}},
		{s.list.ID, urgent, `"cost":"7"`, []string{bob}},
	} {
		s.newItem(t, i.list, fmt.Sprintf("Row %d", n+1), i.priority+`,"assignees":`+jsonList(i.people)+`,"customFields":{`+i.custom+`}`)
	}
	names := map[string]string{ada: "Ada", bob: "Bob", "": "-", priorities[0].ID: "Urgent", priorities[3].ID: "Low"}
	byPriority := `"sorts":[{"field":"priority"}]`
	for _, c := range []struct {
		name, token, members string
		total                int
		first                []string
		// whole has every work item of each group, in order.
		whole []string
	}{
		{"ties among assignees", s.owner, `"groupBy":"assignees",` + byPriority, 7,
			[]string{"Ada 3: FILL-1 FILL-6 ...", "Bob 5: FILL-7 FILL-5 ...", "- 1: FILL-4"},
			[]string{"FILL-1 FILL-6 FILL-3", "FILL-7 FILL-5 FILL-2 FILL-1 FILL-6", "FILL-4"}},
		{"the newest first", s.owner, `"groupBy":"priority"`, 7,
			[]string{"Urgent 5: FILL-7 FILL-5 ...", "Low 2: FILL-6 FILL-3"},
			[]string{"FILL-7 FILL-5 FILL-4 FILL-2 FILL-1", "FILL-6 FILL-3"}},
		{"without a value, last", s.owner, `"groupBy":"checked","sorts":[{"field":"cost","descending":true}]`, 7,
			[]string{"false 1: FILL-3", "true 2: FILL-6 FILL-1", "- 4: FILL-7 FILL-5 ..."},
			[]string{"FILL-3", "FILL-6 FILL-1", "FILL-7 FILL-5 FILL-2 FILL-4"}},
		{"a filter", s.owner, `"groupBy":"assignees","filter":` + condition("cost", "is_not_empty"), 5,
			[]string{"Ada 2: FILL-6 FILL-1", "Bob 5: FILL-7 FILL-6 ..."},
			[]string{"FILL-6 FILL-1", "FILL-7 FILL-6 FILL-5 FILL-2 FILL-1"}},
		// Whoever sees the people only on what they are assigned to finds nothing else in the
		// groups, and nothing of the closed list.
		{"a restricted viewer", adaToken, `"groupBy":"assignees",` + byPriority, 6,
			[]string{"Ada 3: FILL-1 FILL-6 ...", "Bob 2: FILL-1 FILL-6", "- 3: FILL-7 FILL-4 ..."},
			[]string{"FILL-1 FILL-6 FILL-3", "FILL-1 FILL-6", "FILL-7 FILL-4 FILL-2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := s.show(t, c.token, c.members+`,"groupLimit":2`)
			if lines := got.filled(names); !slices.Equal(lines, c.first) || got.Total != c.total || len(got.Items) != 0 || got.NextCursor != nil {
				t.Fatalf("the groups start as %q of %d beside %q, want %q of %d and nothing else", lines, got.Total, got.values(), c.first, c.total)
			}
			for n, g := range got.Groups {
				keys := []string{}
				for _, i := range *g.Items {
					keys = append(keys, i.Key)
				}
				if g.NextCursor != nil {
					for _, page := range s.pages(t, c.token, fmt.Sprintf(`%s,"group":%q,"limit":1,"cursor":%q`, c.members, g.Value, *g.NextCursor), c.total) {
						keys = append(keys, page...)
					}
				}
				if whole := strings.Join(keys, " "); whole != c.whole[n] {
					t.Errorf("the group %s holds %s, want %s", names[g.Value], whole, c.whole[n])
				}
			}
		})
	}

	shown := s.show(t, adaToken, `"groupBy":"assignees","groupLimit":1,"fields":["cost"]`)
	costs := []string{}
	for _, g := range shown.Groups {
		costs = append(costs, shownMatches{Items: *g.Items}.values()...)
	}
	if want := []string{`Row 6 {"cost":"6"}`, `Row 6 {"cost":"6"}`, `Row 7 {}`}; !slices.Equal(costs, want) {
		t.Errorf("the groups show %q, want %q", costs, want)
	}
	if got := s.show(t, s.owner, `"groupBy":"status","groupLimit":1,"query":"Nothing"`); len(got.Groups) != 0 || got.Total != 0 {
		t.Errorf("a query that finds nothing has %+v, want no groups", got)
	}
	plain, _ := apiHTTP(t, s.base, "POST", s.path("work-item-query"), `{"groupBy":"assignees","limit":1}`, s.owner, 200, "")
	if groups := decoded[struct{ Groups []map[string]any }](t, plain).Groups; len(groups) != 3 || len(groups[0]) != 2 {
		t.Errorf("groups without a limit are %v, want a value and a count each", groups)
	}

	cursor := *s.query(t, s.owner, `"groupBy":"assignees","limit":1`).NextCursor
	s.refuseQuery(t, s.owner, `"groupLimit":1`, "groupLimit")
	s.refuseQuery(t, s.owner, `"groupLimit":1,"groupBy":"assignees","group":""`, "groupLimit")
	s.refuseQuery(t, s.owner, fmt.Sprintf(`"groupLimit":1,"groupBy":"assignees","cursor":%q`, cursor), "groupLimit")
	s.refuseQuery(t, s.owner, `"groupLimit":1,"groupBy":"nowhere"`, "groupBy")
	for _, limit := range []string{"0", "101"} {
		s.refuseQuery(t, s.owner, `"groupBy":"assignees","groupLimit":`+limit, "groupLimit")
	}
}

// testManyFilledGroups has more groups than one answer fills.
func testManyFilledGroups(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-days", "DAYS")
	for n := range 51 {
		s.newItem(t, s.list.ID, "Row", `"dueDate":"`+time.Date(2026, 1, 1+n, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)+`"`)
	}
	s.newItem(t, s.list.ID, "Row", "")
	lines := s.show(t, s.owner, `"groupBy":"due_date","groupLimit":1`).filled(map[string]string{"": "-"})
	if len(lines) != 52 {
		t.Fatalf("there are %d groups, want 52", len(lines))
	}
	for n, want := range map[int]string{0: "2026-01-01 1: DAYS-1", 49: "2026-02-19 1: DAYS-50", 50: "2026-02-20 1: unfilled", 51: "- 1: unfilled"} {
		if lines[n] != want {
			t.Errorf("group %d is %s, want %s", n, lines[n], want)
		}
	}
}
