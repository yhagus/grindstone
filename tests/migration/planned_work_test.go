package migration_test

import (
	"fmt"
	"strings"
	"testing"
)

// plannedWork is a project whose first cycle was closed into the second one, which is active.
// The folder Vault is restricted. Its work items are
//
//	key     title    points  folder  modules           cycles                status
//	PLAN-1  Login    5       Open    Auth, Billing     First                 Done
//	PLAN-2  Invoice  8       Open    Billing, Reports  First, Second, March  Pending
//	PLAN-3  Payment  3       Open    Auth, Billing     First, Second         Done
//	PLAN-4  Ledger   13      Vault   Billing, Reports  First, Second         Pending
//	PLAN-5  Keys     2       Vault   Auth              First                 Done
//	PLAN-6  Export           Open    Billing           Second                Pending
//	PLAN-7  Audit    21      Vault   Auth, Billing     Second                Ready to Test
//	PLAN-8  Loose    1       Open                                            Pending
//	PLAN-9  Reset    5       Open    Auth                                    Pending
//
// PLAN-3 was done after the closure of First, and PLAN-7 came into Second after its start.
type plannedWork struct {
	workplace
	open, vault            node
	openList, vaultList    node
	items                  map[string]workItem // by key, as created
	first, second, march   cycle
	auth, billing, reports module
	points                 estimationScale
	// names are those of the values of all planning fields, by ID.
	names map[string]string
}

// plannedPoints are the estimates of plannedWork by key.
var plannedPoints = map[string]int{"PLAN-1": 5, "PLAN-2": 8, "PLAN-3": 3, "PLAN-4": 13, "PLAN-5": 2, "PLAN-7": 21, "PLAN-8": 1, "PLAN-9": 5}

func (a identityAdmin) newPlannedWork(t *testing.T, slug string) plannedWork {
	t.Helper()
	s := a.newTeam(t, slug)
	flow, finish := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Done")
	flow, begin := s.draw(t, flow, "Pending", "Ready to Test")
	place := s.itemsIn(t, "PLAN", flow)
	w := plannedWork{workplace: workplace{s, flow, place.project, place.list}, items: map[string]workItem{}, points: s.scales(t)[0], names: map[string]string{}}
	p := w.project.ID
	w.chooseScale(t, p, w.points.ID)
	w.open, w.vault = w.folder(t, w.project, "Open", ""), w.folder(t, w.project, "Vault", "")
	w.openList, w.vaultList = w.team.list(t, w.project, "Open", w.open.ID), w.team.list(t, w.project, "Vault", w.vault.ID)
	for _, i := range []struct {
		list          node
		title, points string
	}{{w.openList, "Login", "5"}, {w.openList, "Invoice", "8"}, {w.openList, "Payment", "3"}, {w.vaultList, "Ledger", "13"}, {w.vaultList, "Keys", "2"},
		{w.openList, "Export", ""}, {w.vaultList, "Audit", "21"}, {w.openList, "Loose", "1"}, {w.openList, "Reset", "5"}} {
		members := ""
		if i.points != "" {
			members = estimate(w.points.value(t, i.points))
		}
		created := w.newItem(t, i.list.ID, i.title, members)
		w.items[created.Key] = created
	}
	_, worker := w.worker(t, slug+"-worker", flow, finish, begin)
	submit := func(key string, e transition) {
		w.submit(t, worker, w.readItem(t, worker, w.items[key].ID), e, "", 200, "")
	}

	// The order of the names is not that of the IDs.
	w.billing, w.reports, w.auth = w.newModule(t, p, "Billing"), w.newModule(t, p, "Reports"), w.newModule(t, p, "Auth")
	w.group(t, w.owner, p, w.billing, w.ids("PLAN-1", "PLAN-2", "PLAN-3", "PLAN-4", "PLAN-6", "PLAN-7"), 200, "")
	w.group(t, w.owner, p, w.reports, w.ids("PLAN-2", "PLAN-4"), 200, "")
	w.group(t, w.owner, p, w.auth, w.ids("PLAN-1", "PLAN-3", "PLAN-5", "PLAN-7", "PLAN-9"), 200, "")

	w.second, w.march = w.newCycle(t, p, "Second", "2027-02-01", "2027-02-28"), w.newCycle(t, p, "March", "2027-03-01", "2027-03-31")
	w.first = w.newCycle(t, p, "First", "2027-01-01", "2027-01-31")
	w.commit(t, w.owner, p, w.first, w.ids("PLAN-1", "PLAN-2", "PLAN-3", "PLAN-4", "PLAN-5"), 200, "")
	w.commit(t, w.owner, p, w.second, w.ids("PLAN-6"), 200, "")
	w.commit(t, w.owner, p, w.march, w.ids("PLAN-2"), 200, "")
	w.startCycle(t, w.owner, p, w.first.ID, 200, "")
	submit("PLAN-1", finish)
	submit("PLAN-5", finish)
	requireClosure(t, first(w.closeCycle(t, w.owner, p, w.first, into(w.second), 200, "")), "CLOSED to Second: 3 transferred, 0 hidden, 0 skipped")
	w.startCycle(t, w.owner, p, w.second.ID, 200, "")
	w.commit(t, w.owner, p, w.second, w.ids("PLAN-7"), 200, "")
	submit("PLAN-3", finish)
	submit("PLAN-7", begin)
	w.vault, _ = w.restrict(t, w.owner, w.vault, true, 200, "")

	for _, c := range []cycle{w.first, w.second, w.march} {
		w.names[c.ID] = c.Name
	}
	for _, m := range []module{w.auth, w.billing, w.reports} {
		w.names[m.ID] = m.Name
	}
	for _, v := range w.points.Values {
		w.names[v.ID] = v.Label + "p"
	}
	return w
}

// ids returns the IDs of the work items with these keys.
func (w plannedWork) ids(keys ...string) []string {
	ids := make([]string, len(keys))
	for n, key := range keys {
		ids[n] = w.items[key].ID
	}
	return ids
}

// lead adds a member who leads the project with the Vault.
func (w plannedWork) lead(t *testing.T, name string) (token string) {
	t.Helper()
	id, token := w.member(t, name)
	w.assign(t, w.project.ID, id, w.roles(t)["Admin"])
	w.assign(t, w.vault.ID, id, w.roles(t)["Admin"])
	return token
}

// guest adds a member who reaches nothing but the folder Open.
func (w plannedWork) guest(t *testing.T, name string) (id, token string) {
	t.Helper()
	id, token = w.member(t, name)
	w.assign(t, w.open.ID, id, w.roles(t)["Guest"])
	return id, token
}

// inAny and inNone write conditions on a field with the IDs of its values.
func inAny(field string, ids ...string) string  { return amongst(field, "is_any_of", ids) }
func inNone(field string, ids ...string) string { return amongst(field, "is_none_of", ids) }

func amongst(field, operator string, ids []string) string {
	operands := make([]string, len(ids))
	for n, id := range ids {
		operands[n] = word(id)
	}
	return condition(field, operator, operands...)
}

// keysOf returns the keys of the work items in their order.
func keysOf(items []workItem) string {
	keys := make([]string, len(items))
	for n, i := range items {
		keys[n] = i.Key
	}
	return strings.Join(keys, " ")
}

// requireKeys requires that the expression finds exactly these keys, the newest first.
func (w plannedWork) requireKeys(t *testing.T, token, expression, want string) []workItem {
	t.Helper()
	found := w.query(t, token, `"limit":100,"filter":`+expression)
	if got := keysOf(found.Items); got != want || found.Total != len(strings.Fields(want)) {
		t.Errorf("%s finds %q of %d, want %q", expression, got, found.Total, want)
	}
	return found.Items
}

func (w plannedWork) cycleTally(t *testing.T, token string, c cycle) tally {
	t.Helper()
	return decoded[tally](t, w.readCycle(t, token, w.project.ID, c.ID, 200, "").Progress)
}

func (w plannedWork) moduleTally(t *testing.T, token string, m module) tally {
	t.Helper()
	return decoded[tally](t, w.readModule(t, token, w.project.ID, m.ID, 200, "").Progress)
}

func (w plannedWork) projectTally(t *testing.T, token string) tally {
	t.Helper()
	b, _ := apiHTTP(t, w.base, "GET", w.path("projects/"+w.project.ID+"/progress"), "", token, 200, "")
	return decoded[tally](t, b)
}

// requireAgreement requires progress and what the expression finds to be about the same work:
// as many work items, and the points of the keys that were found. Both have literal values.
func (w plannedWork) requireAgreement(t *testing.T, token string, progress tally, expression, keys, want string) {
	t.Helper()
	if progress.String() != want {
		t.Errorf("the progress of %s is %q, want %q", expression, progress, want)
	}
	points := 0
	found := w.requireKeys(t, token, expression, keys)
	for _, i := range found {
		points += plannedPoints[i.Key]
	}
	if progress.Total != len(found) || progress.Estimates == nil || progress.Estimates.Total == nil || *progress.Estimates.Total != fmt.Sprint(points) {
		t.Errorf("the progress is %q beside %d work items of %d points for %s", progress, len(found), points, expression)
	}
}

// testFilteredPlanning combines modules, cycles and estimates, before anybody loses access.
func testFilteredPlanning(t *testing.T, a identityAdmin) {
	w := a.newPlannedWork(t, "planned-filters")
	lead := w.lead(t, "planned-filters-lead")
	_, guest := w.guest(t, "planned-filters-guest")
	readerID, reader := w.member(t, "planned-filters-reader")
	w.assign(t, w.project.ID, readerID, w.roles(t)["Guest"])
	thirteen, eight := w.points.value(t, "13"), w.points.value(t, "8")
	billing := inAny("modules", w.billing.ID)

	t.Run("a nested expression", func(t *testing.T) {
		nested := `"filter":` + allOf(billing, anyOf(inAny("cycles", w.first.ID), allOf(inAny("cycles", w.second.ID), condition("estimate", "is_empty"))), inNone("estimate", eight))
		w.requirePages(t, lead, `"limit":2,`+nested, 4, "PLAN-6 PLAN-4", "PLAN-3 PLAN-1")
		w.requirePages(t, guest, `"limit":2,`+nested, 3, "PLAN-6 PLAN-3", "PLAN-1")
		w.requirePages(t, lead, `"limit":3,"sorts":[`+sortBy("estimate", true)+`],`+nested, 4, "PLAN-4 PLAN-1 PLAN-3", "PLAN-6")
		other := `"filter":` + anyOf(allOf(inAny("modules", w.auth.ID), condition("cycles", "is_empty")), allOf(inAny("modules", w.reports.ID), inAny("estimate", eight, thirteen)))
		w.requirePages(t, lead, `"limit":2,`+other, 3, "PLAN-9 PLAN-4", "PLAN-2")
		w.requirePages(t, guest, `"limit":2,`+other, 2, "PLAN-9 PLAN-2")
	})

	t.Run("one module across two cycles", func(t *testing.T) {
		inFirst, inSecond := inAny("cycles", w.first.ID), inAny("cycles", w.second.ID)
		for _, c := range []struct{ cycles, lead, guest string }{
			{inFirst, "PLAN-4 PLAN-3 PLAN-2 PLAN-1", "PLAN-3 PLAN-2 PLAN-1"},
			{inSecond, "PLAN-7 PLAN-6 PLAN-4 PLAN-3 PLAN-2", "PLAN-6 PLAN-3 PLAN-2"},
			{inAny("cycles", w.first.ID, w.second.ID), "PLAN-7 PLAN-6 PLAN-4 PLAN-3 PLAN-2 PLAN-1", "PLAN-6 PLAN-3 PLAN-2 PLAN-1"},
			{allOf(inFirst, inSecond), "PLAN-4 PLAN-3 PLAN-2", "PLAN-3 PLAN-2"},
		} {
			w.requireKeys(t, lead, allOf(billing, c.cycles), c.lead)
			w.requireKeys(t, guest, allOf(billing, c.cycles), c.guest)
		}
	})

	t.Run("one work item in two modules and two cycles", func(t *testing.T) {
		both := allOf(inAny("modules", w.auth.ID, w.billing.ID), inAny("cycles", w.first.ID, w.second.ID), inAny("estimate", w.points.value(t, "3")))
		for _, token := range []string{lead, guest} {
			if found := w.requireKeys(t, token, both, "PLAN-3"); len(found) == 1 && found[0].ID != w.items["PLAN-3"].ID {
				t.Errorf("PLAN-3 is %s, want the work item from before the transfer, %s", found[0].ID, w.items["PLAN-3"].ID)
			}
		}
		w.requireAddress(t, w.owner, "PLAN-3", "PLAN-3")
	})

	t.Run("the groups count it in each", func(t *testing.T) {
		for _, c := range []struct{ field, lead, guest string }{
			{"modules", "Auth 5, Billing 6, Reports 2, - 1", "Auth 3, Billing 4, Reports 1, - 1"},
			{"cycles", "First 5, March 1, Second 5, - 2", "First 3, March 1, Second 3, - 2"},
			{"estimate", "1p 1, 2p 1, 3p 1, 5p 2, 8p 1, 13p 1, 21p 1, - 1", "1p 1, 3p 1, 5p 2, 8p 1, - 1"},
		} {
			w.requireGroups(t, lead, c.field, w.names, 9, c.lead)
			w.requireGroups(t, guest, c.field, w.names, 6, c.guest)
		}
	})

	t.Run("progress agrees", func(t *testing.T) {
		// First has the statuses of its closure, when PLAN-3 was not done.
		w.requireAgreement(t, lead, w.cycleTally(t, lead, w.first), inAny("cycles", w.first.ID), "PLAN-5 PLAN-4 PLAN-3 PLAN-2 PLAN-1", "3 0 2 0, 7 of 31 POINTS, 0 without")
		w.requireAgreement(t, guest, w.cycleTally(t, guest, w.first), inAny("cycles", w.first.ID), "PLAN-3 PLAN-2 PLAN-1", "2 0 1 0, 5 of 16 POINTS, 0 without")
		w.requireAgreement(t, lead, w.cycleTally(t, lead, w.second), inAny("cycles", w.second.ID), "PLAN-7 PLAN-6 PLAN-4 PLAN-3 PLAN-2", "3 1 1 0, 3 of 45 POINTS, 1 without")
		w.requireAgreement(t, guest, w.cycleTally(t, guest, w.second), inAny("cycles", w.second.ID), "PLAN-6 PLAN-3 PLAN-2", "2 0 1 0, 3 of 11 POINTS, 1 without")
		w.requireAgreement(t, lead, w.moduleTally(t, lead, w.billing), billing, "PLAN-7 PLAN-6 PLAN-4 PLAN-3 PLAN-2 PLAN-1", "3 1 2 0, 8 of 50 POINTS, 1 without")
		w.requireAgreement(t, guest, w.moduleTally(t, guest, w.billing), billing, "PLAN-6 PLAN-3 PLAN-2 PLAN-1", "2 0 2 0, 8 of 16 POINTS, 1 without")
		w.requireAgreement(t, lead, w.moduleTally(t, lead, w.auth), inAny("modules", w.auth.ID), "PLAN-9 PLAN-7 PLAN-5 PLAN-3 PLAN-1", "1 1 3 0, 10 of 36 POINTS, 0 without")
		w.requireAgreement(t, guest, w.moduleTally(t, guest, w.auth), inAny("modules", w.auth.ID), "PLAN-9 PLAN-3 PLAN-1", "1 0 2 0, 8 of 13 POINTS, 0 without")
		w.requireAgreement(t, lead, w.moduleTally(t, lead, w.reports), inAny("modules", w.reports.ID), "PLAN-4 PLAN-2", "2 0 0 0, 0 of 21 POINTS, 0 without")
		w.requireAgreement(t, guest, w.moduleTally(t, guest, w.reports), inAny("modules", w.reports.ID), "PLAN-2", "1 0 0 0, 0 of 8 POINTS, 0 without")

		project := inAny("project", w.project.ID)
		w.requireAgreement(t, lead, w.projectTally(t, lead), project, "PLAN-9 PLAN-8 PLAN-7 PLAN-6 PLAN-5 PLAN-4 PLAN-3 PLAN-2 PLAN-1", "5 1 3 0, 10 of 58 POINTS, 1 without")
		w.requireAgreement(t, reader, w.projectTally(t, reader), project, "PLAN-9 PLAN-8 PLAN-6 PLAN-3 PLAN-2 PLAN-1", "4 0 2 0, 8 of 22 POINTS, 1 without")
		// Who reaches only a folder finds its work, and no progress of the project.
		w.requireKeys(t, guest, project, "PLAN-9 PLAN-8 PLAN-6 PLAN-3 PLAN-2 PLAN-1")
		apiHTTP(t, w.base, "GET", w.path("projects/"+w.project.ID+"/progress"), "", guest, 404, "NOT_FOUND")

		// What the filter finds in each status is what the live progress counts there.
		for _, c := range []struct{ expression, lead, guest string }{
			{inAny("cycles", w.second.ID), "not_started 3, in_progress 1, completed 1", "not_started 2, completed 1"},
			{billing, "not_started 3, in_progress 1, completed 2", "not_started 2, completed 2"},
		} {
			for token, want := range map[string]string{lead: c.lead, guest: c.guest} {
				if got := w.query(t, token, `"groupBy":"status.effect","filter":`+c.expression).groups(nil); got != want {
					t.Errorf("%s has the statuses %s, want %s", c.expression, got, want)
				}
			}
		}
	})
}

// from writes the member of a query that continues after a page.
func from(cursor string) string { return fmt.Sprintf(`,"cursor":%q`, cursor) }

// cursorAt returns the cursor of a page that shows want and is not the last one.
func (w plannedWork) cursorAt(t *testing.T, token, members string, limit int, want string) string {
	t.Helper()
	page := w.query(t, token, members+fmt.Sprintf(`,"limit":%d`, limit))
	if got := keysOf(page.Items); got != want || page.NextCursor == nil {
		t.Fatalf("the page of %s is %q, want %q and another one", members, got, want)
	}
	return *page.NextCursor
}

// requireRest requires what follows the cursor of an earlier page now.
func (w plannedWork) requireRest(t *testing.T, token, members, cursor string, total int, want string) {
	t.Helper()
	if got := w.query(t, token, members+from(cursor)); keysOf(got.Items) != want || got.Total != total || got.NextCursor != nil {
		t.Errorf("after the earlier page of %s come %q of %d, want %q of %d", members, keysOf(got.Items), got.Total, want, total)
	}
}

// requireSameAnswer requires that a query answers for the hidden ID, byte for byte, as for one
// that nothing has.
func (w plannedWork) requireSameAnswer(t *testing.T, token, field, hidden string) {
	t.Helper()
	for _, members := range []string{
		`"filter":` + inAny(field, "ID"), `"filter":` + inNone(field, "ID"),
		`"filter":` + allOf(condition(field, "is_not_empty"), inNone(field, "ID")),
		`"filter":` + anyOf(condition(field, "is_empty"), inAny(field, "ID")),
		`"groupBy":"` + field + `","group":"ID"`, `"sorts":[` + sortBy(field, true) + `],"filter":` + inNone(field, "ID"),
	} {
		answer := func(id string) string {
			b, _ := apiHTTP(t, w.base, "POST", w.path("work-item-query"), "{"+strings.ReplaceAll(members, "ID", id)+"}", token, 200, "")
			return string(b)
		}
		if got, want := answer(hidden), answer(unknownID); got != want {
			t.Errorf("%s answers for a hidden ID\n%s\nwant as for an unknown one\n%s", members, got, want)
		}
	}
}

// testPlanningOutOfReach takes work away from the guest of a folder, first one work item and
// then the folder, while they hold cursors of earlier pages.
func testPlanningOutOfReach(t *testing.T, a identityAdmin) {
	w := a.newPlannedWork(t, "planned-reach")
	p := w.project.ID
	lead := w.lead(t, "planned-reach-lead")
	guestID, guest := w.guest(t, "planned-reach-guest")
	byEstimate, byCycles, byModules := `"sorts":[`+sortBy("estimate", true)+`]`, `"sorts":[`+sortBy("cycles", false)+`]`, `"sorts":[`+sortBy("modules", true)+`]`
	// Each of these pages ends with the work item that leaves.
	estimates := w.cursorAt(t, guest, byEstimate, 1, "PLAN-2")
	cycles := w.cursorAt(t, guest, byCycles, 2, "PLAN-3 PLAN-2")
	modules := w.cursorAt(t, guest, byModules, 2, "PLAN-6 PLAN-2")
	w.requireRest(t, guest, byEstimate, estimates, 6, "PLAN-9 PLAN-1 PLAN-3 PLAN-8 PLAN-6")
	w.requireScope(t, guest, p, w.second, "3 (11); 0 (0); 0 (0)")
	w.requireScope(t, lead, p, w.second, "4 (24); 1 (21): Audit; 0 (0)")

	w.relocate(t, w.owner, w.vaultList.ID, "", 200, "", w.readItem(t, w.owner, w.items["PLAN-2"].ID))
	t.Run("a work item in the restricted folder", func(t *testing.T) {
		w.requireAgreement(t, guest, w.cycleTally(t, guest, w.first), inAny("cycles", w.first.ID), "PLAN-3 PLAN-1", "1 0 1 0, 5 of 8 POINTS, 0 without")
		w.requireAgreement(t, guest, w.cycleTally(t, guest, w.second), inAny("cycles", w.second.ID), "PLAN-6 PLAN-3", "1 0 1 0, 3 of 3 POINTS, 1 without")
		w.requireAgreement(t, guest, w.moduleTally(t, guest, w.billing), inAny("modules", w.billing.ID), "PLAN-6 PLAN-3 PLAN-1", "1 0 2 0, 8 of 8 POINTS, 1 without")
		w.requireAgreement(t, lead, w.cycleTally(t, lead, w.first), inAny("cycles", w.first.ID), "PLAN-5 PLAN-4 PLAN-3 PLAN-2 PLAN-1", "3 0 2 0, 7 of 31 POINTS, 0 without")
		for field, want := range map[string]string{"modules": "Auth 3, Billing 3, - 1", "cycles": "First 2, Second 2, - 2", "estimate": "1p 1, 3p 1, 5p 2, - 1"} {
			w.requireGroups(t, guest, field, w.names, 5, want)
		}
		w.requirePages(t, guest, byEstimate+`,"limit":2`, 5, "PLAN-9 PLAN-1", "PLAN-3 PLAN-8", "PLAN-6")
		w.requireRest(t, guest, byEstimate, estimates, 5, "PLAN-9 PLAN-1 PLAN-3 PLAN-8 PLAN-6")
		w.requireRest(t, guest, byCycles, cycles, 5, "PLAN-1 PLAN-6 PLAN-9 PLAN-8")
		w.requireRest(t, guest, byModules, modules, 5, "PLAN-9 PLAN-3 PLAN-1 PLAN-8")
		w.requireScope(t, guest, p, w.first, "2 (8); 0 (0); 0 (0)")
		w.requireScope(t, guest, p, w.second, "2 (3); 0 (0); 0 (0)")
		w.requireWorkload(t, guest, p, w.first, "nobody: 1 0 1 0, 5 of 8 POINTS, 0 without")
		w.requireResults(t, guest, p, w.first, `Payment Pending/Unstarted/not_started "3" [] transferred`, `Login Done/Completed/completed "5" []`)

		// What only the hidden work leads to is as if it did not exist, also when negated.
		w.readCycle(t, guest, p, w.march.ID, 404, "NOT_FOUND")
		w.readModule(t, guest, p, w.reports.ID, 404, "NOT_FOUND")
		w.requireSameAnswer(t, guest, "cycles", w.march.ID)
		w.requireSameAnswer(t, guest, "modules", w.reports.ID)
		w.requireSameAnswer(t, guest, "estimate", w.points.value(t, "8"))
		w.requireKeys(t, guest, inNone("cycles", w.march.ID), "PLAN-9 PLAN-8 PLAN-6 PLAN-3 PLAN-1")
		w.requireKeys(t, guest, condition("modules", "is_empty"), "PLAN-8")
		w.requireKeys(t, guest, condition("estimate", "is_empty"), "PLAN-6")
	})

	// They keep a folder without work, so that they may still ask about planning.
	guestRole, side := w.roles(t)["Guest"], w.folder(t, w.project, "Side", "")
	w.assign(t, side.ID, guestID, guestRole)
	w.replace(t, w.owner, w.open.ID, guestID, nil, []workspaceRole{guestRole}, 200, "")
	findNothing := func(t *testing.T) {
		t.Helper()
		w.requireMatches(t, guest, "")
		for _, path := range []string{w.cyclePath(p, "/"+w.first.ID), w.cyclePath(p, "/"+w.first.ID+"/report"), w.cyclePath(p, "/"+w.first.ID+"/results"),
			w.cyclePath(p, "/"+w.second.ID), w.cyclePath(p, "/"+w.second.ID+"/report"), w.modulePath(p, "/"+w.billing.ID), w.path("projects/" + p + "/progress")} {
			apiHTTP(t, w.base, "GET", path, "", guest, 404, "NOT_FOUND")
		}
	}
	t.Run("the whole folder", func(t *testing.T) {
		findNothing(t)
		w.requireCycles(t, guest, p)
		w.requireModules(t, guest, p, "")
		for _, c := range []struct{ members, cursor string }{{byEstimate, estimates}, {byCycles, cycles}, {byModules, modules}} {
			w.requireRest(t, guest, c.members, c.cursor, 0, "")
		}
		for field, hidden := range map[string]string{"cycles": w.first.ID, "modules": w.billing.ID, "estimate": w.points.value(t, "5")} {
			w.requireGroups(t, guest, field, w.names, 0, "")
			w.requireSameAnswer(t, guest, field, hidden)
		}
	})

	w.replace(t, w.owner, side.ID, guestID, nil, []workspaceRole{guestRole}, 200, "")
	t.Run("the whole project", func(t *testing.T) {
		findNothing(t)
		for _, path := range []string{w.cyclePath(p, ""), w.modulePath(p, "")} {
			apiHTTP(t, w.base, "GET", path, "", guest, 404, "NOT_FOUND")
		}
		for _, c := range []struct{ field, members, cursor string }{{"estimate", byEstimate, estimates}, {"cycles", byCycles, cycles}, {"modules", byModules, modules}} {
			unknown := w.refuseQuery(t, guest, strings.ReplaceAll(c.members, c.field, "nowhere")+from(c.cursor), "sorts.0.field")
			if got := w.refuseQuery(t, guest, c.members+from(c.cursor), "sorts.0.field"); string(got) != string(unknown) {
				t.Errorf("%s is refused with %s, want the answer for an unknown field %s", c.field, got, unknown)
			}
		}
	})
}

// testPlanningRightsLost takes the right to one planning field away, first for the work in the
// Vault and then everywhere, while the work items themselves stay visible.
func testPlanningRightsLost(t *testing.T, a identityAdmin) {
	w := a.newPlannedWork(t, "planned-rights")
	p := w.project.ID
	viewing := func(fields ...string) []roleGrant {
		grants := all("folder.view", "work_item.view")
		for _, f := range fields {
			grants = append(grants, grant("view_field", "ALL", f))
		}
		return grants
	}
	outside, inside := w.role(t, "Planner", viewing("estimate", "cycles", "modules")...), w.role(t, "Vault planner", viewing("estimate", "cycles", "modules")...)
	id, viewer := w.member(t, "planned-rights-viewer")
	w.assign(t, p, id, outside)
	w.assign(t, w.vault.ID, id, inside)
	const everything = "PLAN-9 PLAN-8 PLAN-7 PLAN-6 PLAN-5 PLAN-4 PLAN-3 PLAN-2 PLAN-1"
	allow := func(r *workspaceRole, fields ...string) {
		t.Helper()
		*r = w.edit(t, w.owner, *r, `"grants":`+jsonOf(viewing(fields...)), 200, "")
	}
	tallies := func(first, second, billing, project string) {
		t.Helper()
		for name, c := range map[string]struct {
			got  tally
			want string
		}{"First": {w.cycleTally(t, viewer, w.first), first}, "Second": {w.cycleTally(t, viewer, w.second), second},
			"Billing": {w.moduleTally(t, viewer, w.billing), billing}, "the project": {w.projectTally(t, viewer), project}} {
			if c.got.String() != c.want {
				t.Errorf("the progress of %s is %q, want %q", name, c.got, c.want)
			}
		}
	}
	const wholeFirst, wholeSecond = "3 0 2 0, 7 of 31 POINTS, 0 without", "3 1 1 0, 3 of 45 POINTS, 1 without"
	const wholeBilling, wholeProject = "3 1 2 0, 8 of 50 POINTS, 1 without", "5 1 3 0, 10 of 58 POINTS, 1 without"
	refused := func(t *testing.T, field, sorts, cursor string) {
		t.Helper()
		members := func(key string) string {
			return strings.ReplaceAll(sorts, field, key) + `,"groupBy":"` + key + `","filter":` + anyOf(condition(key, "is_empty"), inNone(key, unknownID)) + from(cursor)
		}
		where := []string{"filter.any.0.condition.field", "filter.any.1.condition.field", "groupBy", "sorts.0.field"}
		unknown := w.refuseQuery(t, viewer, members("nowhere"), where...)
		if got := w.refuseQuery(t, viewer, members(field), where...); string(got) != string(unknown) {
			t.Errorf("%s is refused with %s, want %s", field, got, unknown)
		}
		w.requireMatches(t, viewer, `"query":"Ledger"`, "Ledger")
	}

	t.Run("cycles", func(t *testing.T) {
		sorts := `"sorts":[` + sortBy("cycles", false) + `]`
		cursor := w.cursorAt(t, viewer, sorts, 2, "PLAN-5 PLAN-4")
		w.requireRest(t, viewer, sorts, cursor, 9, "PLAN-3 PLAN-2 PLAN-1 PLAN-7 PLAN-6 PLAN-9 PLAN-8")
		allow(&inside, "estimate", "modules")
		w.requireKeys(t, viewer, inAny("cycles", w.first.ID), "PLAN-3 PLAN-2 PLAN-1")
		// As #62 has it, a hidden value is none: it meets a negated condition and is_empty.
		w.requireKeys(t, viewer, inNone("cycles", w.first.ID), "PLAN-9 PLAN-8 PLAN-7 PLAN-6 PLAN-5 PLAN-4")
		w.requireKeys(t, viewer, condition("cycles", "is_empty"), "PLAN-9 PLAN-8 PLAN-7 PLAN-5 PLAN-4")
		w.requireKeys(t, viewer, allOf(inAny("modules", w.billing.ID), condition("cycles", "is_empty")), "PLAN-7 PLAN-4")
		w.requireGroups(t, viewer, "cycles", w.names, 9, "First 3, March 1, Second 3, - 5")
		w.requireRest(t, viewer, sorts, cursor, 9, "PLAN-3 PLAN-2 PLAN-1 PLAN-6 PLAN-9 PLAN-8 PLAN-7 PLAN-5 PLAN-4")
		w.requireCycled(t, viewer, w.items["PLAN-4"].ID, "absent")
		tallies("2 0 1 0, 5 of 16 POINTS, 0 without", "2 0 1 0, 3 of 11 POINTS, 1 without", wholeBilling, wholeProject)
		w.requireScope(t, viewer, p, w.second, "3 (11); 0 (0); 0 (0)")
		w.requireResults(t, viewer, p, w.first, `Payment Pending/Unstarted/not_started "3" transferred`, `Invoice Pending/Unstarted/not_started "8" transferred`, `Login Done/Completed/completed "5"`)

		allow(&outside, "estimate", "modules")
		refused(t, "cycles", sorts, cursor)
		tallies("0 0 0 0", "0 0 0 0", wholeBilling, wholeProject)
		w.requireScope(t, viewer, p, w.second, "0; 0; 0")
		w.requireResults(t, viewer, p, w.first)
		allow(&outside, "estimate", "cycles", "modules")
		allow(&inside, "estimate", "cycles", "modules")
	})

	t.Run("modules", func(t *testing.T) {
		sorts := `"sorts":[` + sortBy("modules", false) + `]`
		cursor := w.cursorAt(t, viewer, sorts, 2, "PLAN-9 PLAN-7")
		w.requireRest(t, viewer, sorts, cursor, 9, "PLAN-5 PLAN-3 PLAN-1 PLAN-6 PLAN-4 PLAN-2 PLAN-8")
		allow(&inside, "estimate", "cycles")
		w.requireKeys(t, viewer, inAny("modules", w.auth.ID, w.reports.ID), "PLAN-9 PLAN-3 PLAN-2 PLAN-1")
		w.requireKeys(t, viewer, inNone("modules", w.billing.ID), "PLAN-9 PLAN-8 PLAN-7 PLAN-5 PLAN-4")
		w.requireKeys(t, viewer, condition("modules", "is_empty"), "PLAN-8 PLAN-7 PLAN-5 PLAN-4")
		w.requireGroups(t, viewer, "modules", w.names, 9, "Auth 3, Billing 4, Reports 1, - 4")
		w.requireRest(t, viewer, sorts, cursor, 9, "PLAN-3 PLAN-1 PLAN-6 PLAN-2 PLAN-8 PLAN-7 PLAN-5 PLAN-4")
		w.requireGrouped(t, viewer, w.items["PLAN-4"].ID, "absent")
		tallies(wholeFirst, wholeSecond, "2 0 2 0, 8 of 16 POINTS, 1 without", wholeProject)

		allow(&outside, "estimate", "cycles")
		refused(t, "modules", sorts, cursor)
		tallies(wholeFirst, wholeSecond, "0 0 0 0", wholeProject)
		allow(&outside, "estimate", "cycles", "modules")
		allow(&inside, "estimate", "cycles", "modules")
	})

	t.Run("estimate", func(t *testing.T) {
		sorts := `"sorts":[` + sortBy("estimate", true) + `]`
		cursor := w.cursorAt(t, viewer, sorts, 2, "PLAN-7 PLAN-4")
		w.requireRest(t, viewer, sorts, cursor, 9, "PLAN-2 PLAN-9 PLAN-1 PLAN-3 PLAN-5 PLAN-8 PLAN-6")
		thirteen := w.points.value(t, "13")
		w.requireKeys(t, viewer, inNone("estimate", thirteen), "PLAN-9 PLAN-8 PLAN-7 PLAN-6 PLAN-5 PLAN-3 PLAN-2 PLAN-1")
		allow(&inside, "cycles", "modules")
		w.requireKeys(t, viewer, inAny("estimate", thirteen), "")
		w.requireKeys(t, viewer, inNone("estimate", thirteen), everything)
		w.requireKeys(t, viewer, condition("estimate", "is_empty"), "PLAN-7 PLAN-6 PLAN-5 PLAN-4")
		w.requireKeys(t, viewer, condition("estimate", "is_not_empty"), "PLAN-9 PLAN-8 PLAN-3 PLAN-2 PLAN-1")
		w.requireGroups(t, viewer, "estimate", w.names, 9, "1p 1, 3p 1, 5p 2, 8p 1, - 4")
		w.requireRest(t, viewer, sorts, cursor, 9, "PLAN-2 PLAN-9 PLAN-1 PLAN-3 PLAN-8 PLAN-7 PLAN-6 PLAN-5 PLAN-4")
		w.requireEstimate(t, viewer, w.items["PLAN-4"].ID, "absent")
		// The work counts, but neither its points nor that it has some.
		tallies("3 0 2 0, 5 of 16 POINTS, 0 without", "3 1 1 0, 3 of 11 POINTS, 1 without", "3 1 2 0, 8 of 16 POINTS, 1 without", "5 1 3 0, 8 of 22 POINTS, 1 without")
		w.requireScope(t, viewer, p, w.second, "4 (11); 1 (0): Audit; 0 (0)")
		w.requireResults(t, viewer, p, w.first, `Keys Done/Completed/completed`, `Ledger Pending/Unstarted/not_started transferred`, `Payment Pending/Unstarted/not_started "3" transferred`,
			`Invoice Pending/Unstarted/not_started "8" transferred`, `Login Done/Completed/completed "5"`)

		allow(&outside, "cycles", "modules")
		refused(t, "estimate", sorts, cursor)
		tallies("3 0 2 0", "3 1 1 0", "3 1 2 0", "5 1 3 0")
		w.requireScope(t, viewer, p, w.second, "4; 1: Audit; 0")
		w.requireResults(t, viewer, p, w.first, `Keys Done/Completed/completed`, `Ledger Pending/Unstarted/not_started transferred`, `Payment Pending/Unstarted/not_started transferred`,
			`Invoice Pending/Unstarted/not_started transferred`, `Login Done/Completed/completed`)
	})
}
