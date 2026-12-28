package migration_test

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
)

// requirePages requires the keys on each page of a query that finds total work items.
func (s team) requirePages(t *testing.T, token, members string, total int, want ...string) {
	t.Helper()
	got := []string{}
	for _, page := range s.pages(t, token, members, total) {
		got = append(got, strings.Join(page, " "))
	}
	if !slices.Equal(got, want) {
		t.Errorf("the pages of %s are %q, want %q", members, got, want)
	}
}

// requireGroups requires the groups by a field, as itemMatches.groups writes them, and the total.
func (s team) requireGroups(t *testing.T, token, field string, names map[string]string, total int, want string) {
	t.Helper()
	if got := s.query(t, token, `"groupBy":"`+field+`"`); got.groups(names) != want || got.Total != total {
		t.Errorf("the groups by %s are %s of %d, want %s of %d", field, got.groups(names), got.Total, want, total)
	}
}

// testQueriedEstimates chooses work by its estimate in projects with different scales.
func testQueriedEstimates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-estimates", "HOUR")
	scales := s.scales(t)
	points, shirts, hours := scales[0], scales[2], scales[3]
	s.chooseScale(t, s.project.ID, hours.ID)
	sized, plain := s.itemsIn(t, "SHIRT", s.flow), s.itemsIn(t, "PLAIN", s.flow)
	s.chooseScale(t, sized.project.ID, shirts.ID)
	half, two, sixteen, large := hours.value(t, "0.5"), hours.value(t, "2"), hours.value(t, "16"), shirts.value(t, "L")
	long := s.newItem(t, s.list.ID, "Long", estimate(sixteen))
	s.newItem(t, s.list.ID, "Short", estimate(two))
	s.newItem(t, s.list.ID, "Open", "")
	s.newItem(t, s.list.ID, "Short too", estimate(two))
	s.newItem(t, sized.list.ID, "Large", estimate(large))
	s.newItem(t, plain.list.ID, "Plain", "")
	s.newItem(t, s.list.ID, "Shortest", estimate(half))

	is := func(ids ...string) string {
		operands := make([]string, len(ids))
		for n, id := range ids {
			operands[n] = word(id)
		}
		return `"filter":` + condition("estimate", "is_any_of", operands...)
	}
	in := func(projectID string) string { return `"projectId":"` + projectID + `",` }
	s.requireMatches(t, s.owner, in(s.project.ID)+is(two), "Short too", "Short")
	s.requireMatches(t, s.owner, is(large, strings.ToUpper(sixteen)), "Large", "Long")
	s.requireMatches(t, s.owner, `"filter":`+condition("estimate", "is_none_of", word(two)), "Shortest", "Plain", "Large", "Open", "Long")
	s.requireMatches(t, s.owner, `"filter":`+condition("estimate", "is_empty"), "Plain", "Open")
	s.requireMatches(t, s.owner, `"filter":`+condition("estimate", "is_not_empty"), "Shortest", "Large", "Short too", "Short", "Long")
	s.requireMatches(t, s.owner, is(unknownID))
	s.refuseQuery(t, s.owner, is("2"), "filter.condition.operands.0")
	s.refuseQuery(t, s.owner, `"filter":`+condition("estimate", "greater_than", word("2")), "filter.condition.operator")

	// By the place of the scale, then by that of the value, and never by the label.
	s.requirePages(t, s.owner, `"limit":2,"sorts":[`+sortBy("estimate", false)+`]`, 7, "SHIRT-1 HOUR-5", "HOUR-4 HOUR-2", "HOUR-1 PLAIN-1", "HOUR-3")
	s.requirePages(t, s.owner, `"limit":3,"sorts":[`+sortBy("estimate", true)+`]`, 7, "HOUR-1 HOUR-4 HOUR-2", "HOUR-5 SHIRT-1 PLAIN-1", "HOUR-3")
	names := map[string]string{half: "0.5h", two: "2h", sixteen: "16h", large: "L", points.value(t, "8"): "8p"}
	s.requireGroups(t, s.owner, "estimate", names, 7, "L 1, 0.5h 1, 2h 2, 16h 1, - 2")
	s.requirePages(t, s.owner, `"limit":1,"groupBy":"estimate","group":"`+two+`"`, 7, "HOUR-4", "HOUR-2")

	// Only the present scale of a project counts.
	s.chooseScale(t, s.project.ID, points.ID)
	s.requireMatches(t, s.owner, is(half, two, sixteen))
	s.requireMatches(t, s.owner, in(s.project.ID)+`"filter":`+condition("estimate", "is_empty"), "Shortest", "Short too", "Open", "Short", "Long")
	s.editItem(t, s.owner, s.readItem(t, s.owner, long.ID), estimate(points.value(t, "8")), 200, "")
	s.requireGroups(t, s.owner, "estimate", names, 7, "8p 1, L 1, - 5")
	s.chooseScale(t, s.project.ID, "")
	s.requireMatches(t, s.owner, is(two, sixteen, points.value(t, "8")))
	s.requireGroups(t, s.owner, "estimate", names, 7, "L 1, - 6")
	s.chooseScale(t, s.project.ID, hours.ID)
	s.requireMatches(t, s.owner, is(two, sixteen), "Short too", "Short", "Long")
}

// testQueriedCycles plans a cycle from the work of two folders.
func testQueriedCycles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-cycles", "PLAN")
	p := s.project.ID
	api := s.team.list(t, s.project, "API", s.folder(t, s.project, "Backend", "").ID)
	screens := s.team.list(t, s.project, "Screens", s.folder(t, s.project, "Mobile", "").ID)
	endpoint, screen := s.newItem(t, api.ID, "Endpoint", ""), s.newItem(t, screens.ID, "Screen", "")
	button, elsewhere := s.newItem(t, screens.ID, "Button", ""), s.newItem(t, s.list.ID, "Elsewhere", "")
	// Neither the dates nor the IDs are in the order of the names.
	may := s.newCycle(t, p, "A May", "2027-05-01", "2027-05-31")
	march := s.newCycle(t, p, "March", "2027-03-01", "2027-03-31")
	april := s.newCycle(t, p, "Late April", "2027-04-01", "2027-04-30")
	s.commit(t, s.owner, p, march, itemIDs(button), 200, "")

	in := func(cycles ...cycle) string {
		operands := make([]string, len(cycles))
		for n, c := range cycles {
			operands[n] = word(c.ID)
		}
		return `"filter":` + condition("cycles", "is_any_of", operands...)
	}
	free := `"filter":` + allOf(condition("list", "is_any_of", word(api.ID), word(screens.ID)), condition("cycles", "is_empty"))
	s.requireMatches(t, s.owner, free, "Screen", "Endpoint")
	s.commit(t, s.owner, p, april, itemIDs(s.query(t, s.owner, free).Items...), 200, "")
	s.requireMatches(t, s.owner, free)
	s.requireCommitted(t, s.owner, p, april, "Screen", "Endpoint")
	s.requireMatches(t, s.owner, in(april), "Screen", "Endpoint")

	// In several cycles a work item still counts once.
	s.commit(t, s.owner, p, march, itemIDs(screen), 200, "")
	s.commit(t, s.owner, p, may, itemIDs(endpoint, elsewhere), 200, "")
	s.requireMatches(t, s.owner, in(march, april), "Button", "Screen", "Endpoint")
	s.requireMatches(t, s.owner, `"filter":`+condition("cycles", "is_none_of", word(april.ID)), "Elsewhere", "Button")
	names := map[string]string{march.ID: "March", april.ID: "April", may.ID: "May"}
	s.requireGroups(t, s.owner, "cycles", names, 4, "May 2, April 2, March 2")
	s.requirePages(t, s.owner, `"limit":1,"groupBy":"cycles","group":"`+april.ID+`"`, 4, "PLAN-2", "PLAN-1")
	// The first of several names counts, also from the end.
	s.requirePages(t, s.owner, `"limit":3,"sorts":[`+sortBy("cycles", false)+`]`, 4, "PLAN-4 PLAN-1 PLAN-2", "PLAN-3")
	s.requirePages(t, s.owner, `"limit":2,"sorts":[`+sortBy("cycles", true)+`]`, 4, "PLAN-3 PLAN-2", "PLAN-4 PLAN-1")

	// What left a cycle is no longer in it, and what a closed one had still is.
	s.withdraw(t, s.owner, p, may, elsewhere.ID, 204, "")
	s.requireMatches(t, s.owner, `"filter":`+condition("cycles", "is_empty"), "Elsewhere")
	s.startCycle(t, s.owner, p, march.ID, 200, "")
	s.closeCycle(t, s.owner, p, march, "", 200, "")
	s.requireMatches(t, s.owner, in(march), "Button", "Screen")

	// A closed cycle keeps what moved away, but there it is a cycle of another project.
	away := s.itemsIn(t, "AWAY", s.flow)
	s.relocate(t, s.owner, away.list.ID, acceptingLoss, 200, "", s.readItem(t, s.owner, button.ID))
	s.requireMatches(t, s.owner, `"projectId":"`+away.project.ID+`",`+in(march))
	s.requireMatches(t, s.owner, in(march), "Screen")
	s.requireCommitted(t, s.owner, p, march, "Button", "Screen")
	deletion := s.discard(t, s.owner, "project", p)
	s.requireMatches(t, s.owner, in(march))
	s.requireGroups(t, s.owner, "cycles", names, 1, "- 1")
	s.restore(t, s.owner, deletion, "{}", 204, "")
	s.requireMatches(t, s.owner, in(march), "Screen")
}

// testQueriedModules chooses work by its modules, also by an archived one.
func testQueriedModules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-modules", "MOD")
	p := s.project.ID
	// Their names are in another order than their IDs.
	search, billing := s.newModule(t, p, "Search"), s.newModule(t, p, "Billing")
	none, both := s.newItem(t, s.list.ID, "None", ""), s.newItem(t, s.list.ID, "Both", "")
	invoice, index := s.newItem(t, s.list.ID, "Invoice", ""), s.newItem(t, s.list.ID, "Index", "")
	receipt := s.newItem(t, s.list.ID, "Receipt", "")
	s.group(t, s.owner, p, billing, itemIDs(both, invoice, receipt), 200, "")
	s.group(t, s.owner, p, search, itemIDs(both, index), 200, "")
	names := map[string]string{billing.ID: "Billing", search.ID: "Search"}
	require := func(when string) {
		t.Helper()
		t.Log(when)
		s.requireMatches(t, s.owner, `"filter":`+condition("modules", "is_any_of", word(billing.ID)), "Receipt", "Invoice", "Both")
		s.requireMatches(t, s.owner, `"filter":`+condition("modules", "is_any_of", word(billing.ID), word(search.ID)), "Receipt", "Index", "Invoice", "Both")
		s.requireMatches(t, s.owner, `"filter":`+allOf(condition("modules", "is_any_of", word(billing.ID)), condition("modules", "is_any_of", word(search.ID))), "Both")
		s.requireMatches(t, s.owner, `"filter":`+condition("modules", "is_none_of", word(billing.ID)), "Index", "None")
		s.requireMatches(t, s.owner, `"filter":`+condition("modules", "is_empty"), "None")
		s.requireGroups(t, s.owner, "modules", names, 5, "Billing 3, Search 2, - 1")
		s.requirePages(t, s.owner, `"limit":2,"sorts":[`+sortBy("modules", false)+`]`, 5, "MOD-5 MOD-3", "MOD-2 MOD-4", "MOD-1")
		s.requirePages(t, s.owner, `"limit":2,"sorts":[`+sortBy("modules", true)+`]`, 5, "MOD-4 MOD-5", "MOD-3 MOD-2", "MOD-1")
		s.requirePages(t, s.owner, `"limit":2,"groupBy":"modules","group":"`+billing.ID+`"`, 5, "MOD-5 MOD-3", "MOD-2")
	}
	require("while both are active")
	s.shelveModule(t, s.owner, p, billing, true, 200, "")
	require("while one is archived")
	s.group(t, s.owner, p, search, itemIDs(none), 200, "")
	s.requireMatches(t, s.owner, `"filter":`+condition("modules", "is_empty"))
}

// testHiddenPlanning queries as people who may view the planning of some of the work only.
func testHiddenPlanning(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "query-planning", "VEIL")
	p := s.project.ID
	hours := s.scales(t)[3]
	s.chooseScale(t, p, hours.ID)
	folder := s.folder(t, s.project, "Open", "")
	open := s.team.list(t, s.project, "Open", folder.ID)
	low, high := hours.value(t, "1"), hours.value(t, "8")
	// What is hidden would come first in every order by it, and last by the age of the work.
	hidden := s.newItem(t, s.list.ID, "Hidden", estimate(low))
	shown := s.newItem(t, open.ID, "Shown", estimate(high))
	s.newItem(t, open.ID, "Bare", "")
	secret, known := s.newCycle(t, p, "A secret", "2027-01-01", "2027-01-31"), s.newCycle(t, p, "Known", "2027-02-01", "2027-02-28")
	s.commit(t, s.owner, p, secret, itemIDs(hidden), 200, "")
	s.commit(t, s.owner, p, known, itemIDs(hidden, shown), 200, "")
	private, public := s.newModule(t, p, "A private"), s.newModule(t, p, "Public")
	s.group(t, s.owner, p, private, itemIDs(hidden), 200, "")
	s.group(t, s.owner, p, public, itemIDs(hidden, shown), 200, "")

	partlyID, partly := s.member(t, "query-planning-partly", s.role(t, "Bare view", all("folder.view", "work_item.view")...))
	s.assign(t, folder.ID, partlyID, s.roles(t)["Guest"])
	guestID, guest := s.member(t, "query-planning-guest")
	s.assign(t, folder.ID, guestID, s.roles(t)["Guest"])
	_, unable := s.member(t, "query-planning-unable", s.role(t, "Dates", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "due_date"))...))
	names := map[string]string{low: "1h", high: "8h", secret.ID: "Secret", known.ID: "Known", private.ID: "Private", public.ID: "Public"}
	for _, c := range []struct{ field, hidden, shown, all, some, guest string }{
		{"estimate", low, high, "1h 1, 8h 1, - 1", "8h 1, - 2", "8h 1, - 1"},
		{"cycles", secret.ID, known.ID, "Secret 1, Known 2, - 1", "Known 1, - 2", "Known 1, - 1"},
		{"modules", private.ID, public.ID, "Private 1, Public 2, - 1", "Public 1, - 2", "Public 1, - 1"},
	} {
		t.Run(c.field, func(t *testing.T) {
			is := func(id string) string { return `"filter":` + condition(c.field, "is_any_of", word(id)) }
			s.requireMatches(t, s.owner, is(c.hidden), "Hidden")
			s.requireGroups(t, s.owner, c.field, names, 3, c.all)

			// Without the right to the field the work item is there, and counts as having no value.
			s.requireMatches(t, partly, is(c.hidden))
			s.requireMatches(t, partly, is(c.shown), "Shown")
			s.requireMatches(t, partly, `"filter":`+condition(c.field, "is_none_of", word(c.hidden)), "Bare", "Shown", "Hidden")
			s.requireMatches(t, partly, `"filter":`+condition(c.field, "is_empty"), "Bare", "Hidden")
			s.requireGroups(t, partly, c.field, names, 3, c.some)
			for _, descending := range []bool{false, true} {
				s.requireOrder(t, partly, "", sortBy(c.field, descending), "Shown", "Bare", "Hidden")
			}
			page := s.query(t, partly, `"limit":2,"sorts":[`+sortBy(c.field, false)+`]`)
			if document, err := base64.RawURLEncoding.DecodeString(*page.NextCursor); err != nil || !strings.Contains(string(document), `"values":[null]`) {
				t.Errorf("the cursor holds %s (%v), want no value", document, err)
			}

			// A guest of the folder finds nothing about the rest of the project.
			s.requireMatches(t, guest, is(c.hidden))
			s.requireMatches(t, guest, is(c.shown), "Shown")
			s.requireGroups(t, guest, c.field, names, 2, c.guest)
			s.requireOrder(t, guest, "", sortBy(c.field, false), "Shown", "Bare")

			uses := func(key string) string {
				return `"filter":` + condition(key, "is_empty") + `,"sorts":[` + sortBy(key, false) + `],"groupBy":"` + key + `"`
			}
			where := []string{"filter.condition.field", "groupBy", "sorts.0.field"}
			unknown := s.refuseQuery(t, unable, uses("nowhere"), where...)
			if got := s.refuseQuery(t, unable, uses(c.field), where...); string(got) != string(unknown) {
				t.Errorf("refused with %s, want the answer for an unknown field %s", got, unknown)
			}
		})
	}
}
