package migration_test

import (
	"strings"
	"testing"
)

// defining writes the member of a view for a definition with only options.
func defining(options string) string { return `"definition":{"options":` + options + `}` }

// withOptions is a definition without another choice.
func withOptions(options string) string {
	return strings.TrimSuffix(bareDefinition, "}") + `,"options":` + options + `}`
}

// drawing writes one entry of the links of a Gantt view.
func drawing(kindID, first string) string {
	return `{"kindId":"` + kindID + `","first":"` + first + `"}`
}

// testViewOptions keeps the settings of each layout as they were saved.
func testViewOptions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-options", "SHAPE")
	s.enable(t, "projects/"+s.project.ID, activation(s.field(t, "cost", "Cost", "number", ""), true, false, ""))
	blocks, depends := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Depends on")
	whole := `{"spreadsheet":{"columnWidths":{"title":800,"cost":60,"status.effect":120}},"calendar":{"scale":"week"},"gantt":{"scale":"day","links":[` +
		drawing(depends.ID, "inward") + `,` + drawing(strings.ToUpper(blocks.ID), "outward") + `]},"timeline":{"scale":"quarter"}}`
	for _, options := range []string{
		whole,
		`{"calendar":{"scale":"month"},"gantt":{"scale":"week"},"timeline":{"scale":"week"}}`,
		`{"gantt":{"scale":"month"},"timeline":{"scale":"month"}}`,
		// Links that nobody chose are something else than none.
		`{"gantt":{"links":[]}}`,
		`{"gantt":{}}`,
		`{"spreadsheet":{"columnWidths":{}},"calendar":{},"timeline":{}}`,
		`{}`,
	} {
		v := s.newTab(t, s.owner, "Shaped", defining(options))
		requireDefinition(t, v, withOptions(options))
		requireDefinition(t, s.readTab(t, s.owner, v.ID, 200, ""), withOptions(options))
		requireProblems(t, v)
		s.dropTab(t, s.owner, v.ID, 204, "")
	}

	// They stay with another layout and in a copy, and go with a definition without them.
	v := s.newTab(t, s.owner, "Whole", defining(whole))
	v, _ = s.editTab(t, s.owner, v, `"layout":"gantt"`, 200, "")
	requireDefinition(t, v, withOptions(whole))
	requireDefinition(t, s.copyTab(t, s.owner, v.ID, "", 201, ""), withOptions(whole))
	v, _ = s.editTab(t, s.owner, v, `"definition":{}`, 200, "")
	requireDefinition(t, v, bareDefinition)

	at := "definition.options."
	for _, c := range []struct {
		name, options string
		want          []string
	}{
		{"a narrow column", `{"spreadsheet":{"columnWidths":{"title":59}}}`, []string{at + "spreadsheet.columnWidths"}},
		{"a wide column", `{"spreadsheet":{"columnWidths":{"title":801}}}`, []string{at + "spreadsheet.columnWidths"}},
		{"a column of no key", `{"spreadsheet":{"columnWidths":{"Not a key":100}}}`, []string{at + "spreadsheet.columnWidths"}},
		{"an unknown column with a dot", `{"spreadsheet":{"columnWidths":{"status.nowhere":100}}}`, []string{at + "spreadsheet.columnWidths.status.nowhere"}},
		{"an unknown column", `{"spreadsheet":{"columnWidths":{"title":100,"nowhere":100}}}`, []string{at + "spreadsheet.columnWidths.nowhere"}},
		{"unknown scales", `{"calendar":{"scale":"day"},"gantt":{"scale":"quarter"},"timeline":{"scale":"day"}}`, []string{at + "calendar.scale", at + "gantt.scale", at + "timeline.scale"}},
		{"an empty scale", `{"calendar":{"scale":""}}`, []string{at + "calendar.scale"}},
		{"kinds that are not there or have one name", `{"gantt":{"links":[` + drawing(unknownID, "outward") + `,` + drawing(blocks.ID, "outward") + `,` + drawing(s.kindNamed(t, "Relates to").ID, "outward") + `]}}`,
			[]string{at + "gantt.links.0.kindId", at + "gantt.links.2.kindId"}},
		{"no kind and no end", `{"gantt":{"links":[{}]}}`, []string{at + "gantt.links"}},
		{"an unknown end", `{"gantt":{"links":[` + drawing(blocks.ID, "last") + `]}}`, []string{at + "gantt.links"}},
		{"a kind twice", `{"gantt":{"links":[` + drawing(blocks.ID, "outward") + `,` + drawing(strings.ToUpper(blocks.ID), "inward") + `]}}`, []string{at + "gantt.links"}},
		{"unknown members", `{"board":{},"gantt":{"zoom":1}}`, []string{at + "board", at + "gantt.zoom"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.tab(t, s.owner, "Refused", defining(c.options), 400, "VALIDATION_FAILED")
			requireFields(t, b, c.want...)
			_, b = s.editTab(t, s.owner, v, defining(c.options), 400, "VALIDATION_FAILED")
			requireFields(t, b, c.want...)
		})
	}
	requireDefinition(t, s.readTab(t, s.owner, v.ID, 200, ""), bareDefinition)
}

// testBrokenViewOptions removes what the options of a view name.
func testBrokenViewOptions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-worn", "WORN")
	cost := s.field(t, "cost", "Cost", "number", "")
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""))
	tests, _ := s.kind(t, s.owner, `{"name":"Tests","inverseName":"Tested by","isDirectional":true}`, 201, "")
	feeds, _ := s.kind(t, s.owner, `{"name":"Feeds","inverseName":"Fed by","isDirectional":true}`, 201, "")
	blocks := s.kindNamed(t, "Blocks")
	widths, links := `{"columnWidths":{"cost":120,"title":300}}`, `{"links":[`+drawing(tests.ID, "inward")+`,`+drawing(blocks.ID, "outward")+`,`+drawing(feeds.ID, "outward")+`]}`
	options := `{"spreadsheet":` + widths + `,"gantt":` + links + `}`
	v := s.newTab(t, s.owner, "Worn", shared+defining(options))

	// Another name of a kind changes nothing.
	s.rename(t, s.owner, tests, `"name":"Checks","inverseName":"Checked by"`, 200, "")
	requireProblems(t, s.readTab(t, s.owner, v.ID, 200, ""))
	s.dropKind(t, s.owner, tests.ID, 204, "")
	s.dropKind(t, s.owner, feeds.ID, 204, "")
	s.enable(t, "projects/"+s.project.ID)
	s.undefine(t, s.owner, cost.ID, 204, "")
	v = s.readTab(t, s.owner, v.ID, 200, "")
	requireDefinition(t, v, withOptions(options))
	requireProblems(t, v, "definition.options.spreadsheet.columnWidths.cost", "definition.options.gantt.links.0.kindId", "definition.options.gantt.links.2.kindId")

	v, _ = s.editTab(t, s.owner, v, `"name":"Renamed"`, 200, "")
	requireDefinition(t, v, withOptions(options))
	// One goes, the others stay, also at another position and beside something new.
	repaired := `{"spreadsheet":` + widths + `,"calendar":{"scale":"week"},"gantt":{"scale":"day","links":[` + drawing(blocks.ID, "inward") + `,` + drawing(feeds.ID, "outward") + `]}}`
	v, _ = s.editTab(t, s.owner, v, defining(repaired), 200, "")
	requireDefinition(t, v, withOptions(repaired))
	requireProblems(t, v, "definition.options.spreadsheet.columnWidths.cost", "definition.options.gantt.links.1.kindId")
	for _, c := range []struct{ name, options, want string }{
		{"the other end first", `{"gantt":{"links":[` + drawing(feeds.ID, "inward") + `]}}`, "definition.options.gantt.links.0.kindId"},
		{"a removed kind that comes back", `{"gantt":{"links":[` + drawing(tests.ID, "inward") + `]}}`, "definition.options.gantt.links.0.kindId"},
		{"another width of a removed field", `{"spreadsheet":{"columnWidths":{"cost":121}}}`, "definition.options.spreadsheet.columnWidths.cost"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.editTab(t, s.owner, v, defining(c.options), 400, "VALIDATION_FAILED")
			requireFields(t, b, c.want)
		})
	}
	v, _ = s.editTab(t, s.owner, v, defining(`{"spreadsheet":{"columnWidths":{"title":300}},"gantt":{"links":[`+drawing(blocks.ID, "outward")+`]}}`), 200, "")
	requireProblems(t, v)
}

// testHiddenColumns shares the widths of columns with somebody for whom one does not exist.
func testHiddenColumns(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-columns", "COLUMN")
	s.enable(t, "projects/"+s.project.ID, activation(s.field(t, "salary", "Salary", "number", ""), true, false, ""))
	_, manager := s.member(t, "view-columns-manager", s.role(t, "Manager", append(all("folder.view", "work_item.view", "list.update"), grant("view_field", "ALL", "due_date"))...))
	options := `{"spreadsheet":{"columnWidths":{"due_date":100,"salary":200}},"gantt":{"links":[` + drawing(s.kindNamed(t, "Blocks").ID, "outward") + `]}}`
	v := s.newTab(t, s.owner, "Paid", shared+`"listId":"`+s.list.ID+`",`+defining(options))
	found := s.readTab(t, manager, v.ID, 200, "")
	requireDefinition(t, found, withOptions(options))
	requireProblems(t, found, "definition.options.spreadsheet.columnWidths.salary")
	edited, _ := s.editTab(t, manager, found, defining(`{"spreadsheet":{"columnWidths":{"due_date":150,"salary":200}}}`), 200, "")
	requireProblems(t, edited, "definition.options.spreadsheet.columnWidths.salary")
	requireProblems(t, s.readTab(t, s.owner, v.ID, 200, ""))
	for _, key := range []string{"salary", "missing"} {
		_, b := s.tab(t, manager, "Own", defining(`{"spreadsheet":{"columnWidths":{"`+key+`":200}}}`), 400, "VALIDATION_FAILED")
		requireFields(t, b, "definition.options.spreadsheet.columnWidths."+key)
	}
}
