package migration_test

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"
)

// testMyWork reads the personal groups of members on a server of its own.
func testMyWork(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("groups around midnight", func(t *testing.T) { testMyWorkGroups(t, a) })
	t.Run("the rest of the query", func(t *testing.T) { testNarrowedMyWork(t, a) })
	t.Run("delegation", func(t *testing.T) { testDelegatedWork(t, a) })
	t.Run("a new date", func(t *testing.T) { testRescheduledWork(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenMyWork(t, a) })
	t.Run("a cleared inbox", func(t *testing.T) { testMyWorkBesideInbox(t, a) })
	t.Run("workspaces and memberships", func(t *testing.T) { testMyWorkAccess(t, a) })
	t.Run("saved selections", func(t *testing.T) { testMyWorkViews(t, a) })
	t.Run("live", func(t *testing.T) { testLiveMyWork(t, a) })
}

// myWork has the keys in each group, with a space between them and the newest first.
type myWork struct {
	today, overdue, upcoming, noDueDate, created, subscribed, delegated, completed string
}

// myWorkCounts are the numbers of work items in the groups.
type myWorkCounts struct {
	Today, Overdue, Upcoming, NoDueDate, Created, Subscribed, Delegated, Completed int
}

func (s team) myWorkCounts(t *testing.T, token, query string) myWorkCounts {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("my-work/counts"+query), "", token, 200, "")
	return decoded[myWorkCounts](t, b)
}

// requireMyWork requires exactly these work items in each group, and the same numbers.
func (s team) requireMyWork(t *testing.T, token string, want myWork) {
	t.Helper()
	keys := func(group string) string {
		t.Helper()
		found := s.query(t, token, `"myWork":"`+group+`"`)
		keys := make([]string, len(found.Items))
		for n, i := range found.Items {
			keys[n] = i.Key
		}
		if found.Total != len(keys) {
			t.Errorf("%s counts %d work items and shows %q", group, found.Total, keys)
		}
		return strings.Join(keys, " ")
	}
	got := myWork{keys("today"), keys("overdue"), keys("upcoming"), keys("no_due_date"), keys("created"), keys("subscribed"), keys("delegated"), keys("completed")}
	if got != want {
		t.Errorf("my work is\n%+v\nwant\n%+v", got, want)
	}
	number := func(keys string) int { return len(strings.Fields(keys)) }
	counted := myWorkCounts{number(want.today), number(want.overdue), number(want.upcoming), number(want.noDueDate), number(want.created), number(want.subscribed), number(want.delegated), number(want.completed)}
	if got := s.myWorkCounts(t, token, ""); got != counted {
		t.Errorf("the counts are %+v, want %+v", got, counted)
	}
}

func due(day time.Time) string { return `"dueDate":"` + day.Format(time.DateOnly) + `"` }

func testMyWorkGroups(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-days", "DAY")
	member := s.roles(t)["Member"]
	ada, token := s.member(t, "my-work-ada", member)
	bob, _ := s.member(t, "my-work-bob", member)
	categories := s.categories(t)
	ending, _ := s.design(t, s.owner, `{"name":"Ending","statuses":[`+newStatus("Pending", "#8b8d98", categories[1].ID)+","+newStatus("Dropped", "#e5484d", categories[4].ID)+`]}`, 201, "")
	far, _ := s.team.project(t, s.owner, "FAR", selects(ending.ID), 201, "")
	away := s.team.list(t, far, "Away", "")
	mine := assignment("", ada)
	steadily(t, func(t *testing.T, early, late time.Time) {
		s.newItem(t, s.list.ID, "Before both", mine+","+due(late.AddDate(0, 0, -1)))
		s.newItem(t, s.list.ID, "On the late day", mine+","+due(late))
		s.newItem(t, s.list.ID, "On the early day", mine+","+due(early))
		s.newItem(t, away.ID, "After both", assignment("", ada, bob)+","+due(early.AddDate(0, 0, 1)))
		s.newItem(t, away.ID, "Undated", mine)
		done := s.newItem(t, s.list.ID, "Done", mine+","+due(late.AddDate(0, 0, -1)))
		s.deliver(t, done, "Done")
		dropped := s.newItem(t, away.ID, "Dropped", mine+","+due(early))
		s.state.PlaceWorkItem(t, dropped.ID, away.ID, ending.status(t, "Dropped"))
		shelved := s.newItem(t, s.list.ID, "Shelved", mine+","+due(early))
		s.shelve(t, s.owner, shelved, true, 200, "")
		s.addItem(t, token, s.list.ID, "Own", due(early), 201, "")
		handed, _ := s.addItem(t, token, s.list.ID, "Handed over", assignment("", bob), 201, "")
		s.follow(t, token, "DELETE", handed.ID, 200, "")
		s.follow(t, token, "PUT", s.newItem(t, s.list.ID, "Followed", assignment("", bob)).ID, 200, "")
		s.newItem(t, s.list.ID, "Of others", assignment("", bob)+","+due(early))

		want := myWork{today: "DAY-3", overdue: "DAY-2 DAY-1", upcoming: "FAR-1", noDueDate: "FAR-2", created: "DAY-7 DAY-6",
			subscribed: "DAY-8 DAY-6 FAR-2 FAR-1 DAY-3 DAY-2 DAY-1", delegated: "DAY-7", completed: "FAR-3 DAY-4"}
		authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":"`+earlyZone+`"}`, token, 200, "")
		s.requireMyWork(t, token, want)
		// The same work items, for somebody whose day began later.
		authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":"`+lateZone+`"}`, token, 200, "")
		want.today, want.overdue, want.upcoming = "DAY-2", "DAY-1", "FAR-1 DAY-3"
		s.requireMyWork(t, token, want)
		// The preferences win over the device, which decides for those who left it to it.
		counts := s.myWorkCounts(t, token, "?timeZone="+earlyZone)
		if counts.Today != 1 || counts.Overdue != 1 || counts.Upcoming != 2 {
			t.Errorf("the counts by the preferences are %+v, want 1 today, 1 overdue and 2 upcoming", counts)
		}
		authHTTP(t, a.base, "PATCH", "me/preferences", `{"timeZone":""}`, token, 200, "")
		counts = s.myWorkCounts(t, token, "?timeZone="+earlyZone)
		if counts.Today != 1 || counts.Overdue != 2 || counts.Upcoming != 1 {
			t.Errorf("the counts by the device are %+v, want 1 today, 2 overdue and 1 upcoming", counts)
		}
		s.requireMatches(t, token, `"myWork":"today","timeZone":"`+lateZone+`"`, "On the late day")
	})
	b, _ := apiHTTP(t, a.base, "GET", s.path("my-work/counts?timeZone=Nowhere/Else"), "", token, 400, "VALIDATION_FAILED")
	requireFields(t, b, "timeZone")
	s.refuseQuery(t, token, `"myWork":"mine"`, "myWork")
}

func testNarrowedMyWork(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-narrowed", "NAR")
	far, _ := s.team.project(t, s.owner, "WIDE", selects(s.flow.ID), 201, "")
	away := s.team.list(t, far, "Away", "")
	ada, token := s.member(t, "my-work-narrowed-ada", s.roles(t)["Member"])
	for _, i := range []struct{ list, title, date string }{{s.list.ID, "Alpha", "2027-03-03"}, {away.ID, "Beta", "2027-03-01"}, {s.list.ID, "Gamma", "2027-03-02"}} {
		s.newItem(t, i.list, i.title, assignment("", ada)+`,"startDate":"`+i.date+`"`)
	}
	s.newItem(t, s.list.ID, "Gamma of others", "")
	const group = `"myWork":"no_due_date"`
	s.requireMatches(t, token, group, "Gamma", "Beta", "Alpha")
	s.requireMatches(t, token, group+`,"sorts":[{"field":"start_date"}]`, "Beta", "Gamma", "Alpha")
	s.requireMatches(t, token, group+`,"projectId":"`+far.ID+`"`, "Beta")
	s.requireMatches(t, token, group+`,"query":"gamma"`, "Gamma")
	s.requireMatches(t, token, group+`,"filter":`+anyOf(condition("title", "contains", word("a")), condition("priority", "is_empty")), "Gamma", "Beta", "Alpha")
	s.requireMatches(t, token, group+`,"filter":`+condition("start_date", "before", word("2027-03-03")), "Gamma", "Beta")
	s.requireMatches(t, token, group+`,"schedule":{"from":"2027-03-02","to":"2027-03-03"}`, "Gamma", "Alpha")

	names := map[string]string{s.project.ID: "NAR", far.ID: "WIDE"}
	if got := s.query(t, token, group+`,"groupBy":"project","groupLimit":1`); got.groups(names) != "NAR 2, WIDE 1" || got.Total != 3 {
		t.Errorf("the projects are %s of %d, want NAR 2, WIDE 1 of 3", got.groups(names), got.Total)
	}
	const paged = group + `,"limit":2`
	if got, want := s.pages(t, token, paged, 3), [][]string{{"NAR-2", "WIDE-1"}, {"NAR-1"}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("the pages are %v, want %v", got, want)
	}
	cursor := *s.query(t, token, paged).NextCursor
	s.refuseQuery(t, token, `"myWork":"subscribed","limit":2,"cursor":"`+cursor+`"`, "cursor")
	s.refuseQuery(t, token, `"limit":2,"cursor":"`+cursor+`"`, "cursor")
}

// testDelegatedWork changes assignees and who assigned them.
func testDelegatedWork(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-handed", "HAND")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "my-work-handed-ada", member)
	bob, bobToken := s.member(t, "my-work-handed-bob", member)
	cleo, _ := s.member(t, "my-work-handed-cleo", member)
	const delegated = `"myWork":"delegated"`
	item := s.newItem(t, s.list.ID, "Ship", assignment("", ada))
	s.requireMatches(t, s.owner, delegated, "Ship")
	// Whoever takes work for themselves delegates nothing.
	item, _ = s.editItem(t, bobToken, item, assignment(bob, ada, bob), 200, "")
	s.requireMatches(t, bobToken, delegated)
	item, _ = s.editItem(t, adaToken, item, assignment(bob, ada, bob, cleo), 200, "")
	s.requireMatches(t, adaToken, delegated, "Ship")
	// An assignee who stays keeps who assigned them, and one who returns does not.
	item, _ = s.editItem(t, bobToken, item, assignment(cleo, ada, cleo), 200, "")
	s.requireMatches(t, bobToken, delegated)
	s.requireMatches(t, s.owner, delegated, "Ship")
	item, _ = s.editItem(t, bobToken, item, assignment(cleo, cleo), 200, "")
	s.requireMatches(t, s.owner, delegated)
	item, _ = s.editItem(t, bobToken, item, assignment(cleo, ada, cleo), 200, "")
	s.requireMatches(t, s.owner, delegated)
	s.requireMatches(t, bobToken, delegated, "Ship")
	s.requireMatches(t, adaToken, delegated, "Ship")
	s.deliver(t, item, "Done")
	s.requireMatches(t, bobToken, delegated)
}

func testRescheduledWork(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-moved", "MOV")
	ada, token := s.member(t, "my-work-moved-ada", s.roles(t)["Member"])
	bob, reader := s.member(t, "my-work-moved-bob", s.role(t, "Reader", all("folder.view", "work_item.view", "work_item.view_field")...))
	item := s.newItem(t, s.list.ID, "Plan", assignment("", ada, bob)+`,"dueDate":"2020-01-31"`)
	s.requireMyWork(t, token, myWork{overdue: "MOV-1", subscribed: "MOV-1"})
	s.editItem(t, reader, item, `"dueDate":"2100-01-31"`, 403, "AUTH_FORBIDDEN")
	s.requireMyWork(t, reader, myWork{overdue: "MOV-1", subscribed: "MOV-1"})
	if got := s.readItem(t, reader, item.ID); *got.DueDate != "2020-01-31" {
		t.Errorf("after the refused change the work item is due on %q, want 2020-01-31", *got.DueDate)
	}
	s.editItem(t, token, item, `"dueDate":"2100-01-31"`, 200, "")
	s.requireMyWork(t, token, myWork{upcoming: "MOV-1", subscribed: "MOV-1"})
	s.requireMyWork(t, reader, myWork{upcoming: "MOV-1", subscribed: "MOV-1"})
}

// testHiddenMyWork takes from a viewer the fields on which groups depend.
func testHiddenMyWork(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-hidden", "HID")
	bob, _ := s.member(t, "my-work-hidden-bob", s.roles(t)["Member"])
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view", "work_item.view_field", "work_item.create", "work_item.edit_field")...)
	ada, token := s.member(t, "my-work-hidden-ada", viewer)
	s.newItem(t, s.list.ID, "Late", assignment("", ada)+`,"dueDate":"2020-01-31"`)
	s.newItem(t, s.list.ID, "Undated", assignment("", ada))
	s.addItem(t, token, s.list.ID, "Handed over", assignment("", bob), 201, "")
	const followed = "HID-3 HID-2 HID-1"
	s.requireMyWork(t, token, myWork{overdue: "HID-1", noDueDate: "HID-2", created: "HID-3", subscribed: followed, delegated: "HID-3"})

	// A work item with a hidden date is like one without any.
	bare := all("folder.view", "work_item.view")
	viewer = s.edit(t, s.owner, viewer, `"grants":`+jsonOf(append(slices.Clone(bare), grant("view_field", "ALL", "assignees"))), 200, "")
	s.requireMyWork(t, token, myWork{noDueDate: "HID-2 HID-1", created: "HID-3", subscribed: followed, delegated: "HID-3"})
	page := s.query(t, token, `"myWork":"no_due_date","limit":1`)
	if document, err := base64.RawURLEncoding.DecodeString(*page.NextCursor); err != nil || strings.Contains(string(document), "2020-01-31") {
		t.Errorf("the cursor holds %s (%v), want no hidden date", document, err)
	}
	// Without the assignees no group tells whom a work item is assigned to, or that it is.
	viewer = s.edit(t, s.owner, viewer, `"grants":`+jsonOf(append(slices.Clone(bare), grant("view_field", "ALL", "due_date"))), 200, "")
	s.requireMyWork(t, token, myWork{created: "HID-3", subscribed: followed})
	s.edit(t, s.owner, viewer, `"grants":`+jsonOf(all("folder.view")), 200, "")
	s.requireMyWork(t, token, myWork{})
}

func testMyWorkBesideInbox(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-inbox", "BOX")
	ada, token := s.member(t, "my-work-inbox-ada", s.roles(t)["Member"])
	s.newItem(t, s.list.ID, "Ship", assignment("", ada))
	s.settle(t)
	entry := s.inbox(t, token, "").Items[0]
	s.sort(t, token, `{"groupKeys":["`+entry.GroupKey+`"],"isRead":true,"isArchived":true}`, inboxCounts{})
	s.requireMyWork(t, token, myWork{noDueDate: "BOX-1", subscribed: "BOX-1"})
}

func testMyWorkAccess(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "my-work-here", "HERE"), a.newWorkplace(t, "my-work-there", "THERE")
	member := s.roles(t)["Member"]
	ada, token := s.member(t, "my-work-both", member)
	other.state.AddMember(t, other.w.ID, ada)
	other.assign(t, other.w.ID, ada, other.roles(t)["Member"])
	s.newItem(t, s.list.ID, "Here", assignment("", ada))
	other.newItem(t, other.list.ID, "There", assignment("", ada))
	s.requireMyWork(t, token, myWork{noDueDate: "HERE-1", subscribed: "HERE-1"})
	other.requireMyWork(t, token, myWork{noDueDate: "THERE-1", subscribed: "THERE-1"})
	s.requireMyWork(t, s.owner, myWork{created: "HERE-1", subscribed: "HERE-1", delegated: "HERE-1"})

	// Without a role the work items are out of reach, and without the membership everything is.
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{member}, 200, "")
	s.requireMyWork(t, token, myWork{})
	apiHTTP(t, s.base, "DELETE", s.path("members/"+ada), "", s.owner, 204, "")
	apiHTTP(t, s.base, "GET", s.path("my-work/counts"), "", token, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "POST", s.path("work-item-query"), `{"myWork":"today"}`, token, 404, "NOT_FOUND")
	other.requireMyWork(t, token, myWork{noDueDate: "THERE-1", subscribed: "THERE-1"})
	apiHTTP(t, s.base, "GET", s.path("my-work/counts"), "", a.token, 403, "AUTH_FORBIDDEN")
}

func testMyWorkViews(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "my-views", "VIEWS"), a.newWorkplace(t, "my-views-there", "AWAY")
	ada, token := s.member(t, "my-views-ada", s.roles(t)["Member"])
	other.state.AddMember(t, other.w.ID, ada)
	other.assign(t, other.w.ID, ada, other.roles(t)["Member"])
	s.newItem(t, s.list.ID, "Ship", assignment("", ada))
	s.newItem(t, s.list.ID, "Test", assignment("", ada))
	const place, in = "inMyWork=true", `"inMyWork":true,`

	definition := `{"query":"","archived":false,"filter":` + condition("title", "contains", word("sh")) + `,"sorts":[],"groupBy":"status","myWork":"no_due_date"}`
	ships := s.newTab(t, token, "Ships", in+`"definition":`+definition)
	requireDefinition(t, s.readTab(t, token, ships.ID, 200, ""), definition)
	if !ships.InMyWork || ships.Visibility != "personal" || !ships.CanEdit {
		t.Errorf("created %+v, want a personal view in My Work", ships)
	}
	s.requireShown(t, token, ships, "Ship")
	// My Work and the workspace have tabs and orders of their own.
	everywhere := s.newTab(t, token, "Everywhere", "")
	second := s.copyTab(t, token, ships.ID, `{"name":"Second"}`, 201, "")
	s.requireTabs(t, token, place, "Ships", "Second")
	s.requireTabs(t, token, "", "Everywhere")
	if got := s.arrangeTabs(t, token, in, second, everywhere, ships); !slices.Equal(got, []string{"Second", "Ships"}) {
		t.Errorf("arranged %q, want Second and Ships", got)
	}
	s.requireTabs(t, token, place, "Second", "Ships")
	s.arrangeTabs(t, token, "", everywhere)
	s.requireTabs(t, token, place, "Second", "Ships")
	// Nobody else finds them, and neither does the same person in another workspace.
	other.requireTabs(t, token, place)
	other.readTab(t, token, ships.ID, 404, "NOT_FOUND")
	s.requireTabs(t, s.owner, place)
	s.readTab(t, s.owner, ships.ID, 404, "NOT_FOUND")
	s.dropTab(t, s.owner, ships.ID, 404, "NOT_FOUND")

	ships, _ = s.editTab(t, token, ships, `"name":"Late ships","definition":{"myWork":"overdue"}`, 200, "")
	requireDefinition(t, ships, `{"query":"","archived":false,"sorts":[],"groupBy":"","myWork":"overdue"}`)
	_, b := s.editTab(t, token, ships, `"visibility":"shared"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "visibility")
	_, b = s.tab(t, token, "Ours", in+shared, 400, "VALIDATION_FAILED")
	requireFields(t, b, "visibility")
	_, b = s.tab(t, token, "Both", in+`"listId":"`+s.list.ID+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "inMyWork")
	b, _ = apiHTTP(t, a.base, "GET", s.path("work-item-views?"+place+"&projectId="+s.project.ID), "", token, 400, "VALIDATION_FAILED")
	requireFields(t, b, "inMyWork")
	_, b = s.tab(t, token, "Wrong", in+`"definition":{"myWork":"mine"}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "definition.myWork")

	// They end with the membership.
	apiHTTP(t, s.base, "DELETE", s.path("members/"+ada), "", s.owner, 204, "")
	apiHTTP(t, s.base, "GET", s.path("work-item-views?"+place), "", token, 404, "NOT_FOUND")
	s.state.AddMember(t, s.w.ID, ada)
	s.requireTabs(t, token, place)
}

// testLiveMyWork changes who follows a work item, which only the follower hears of.
func testLiveMyWork(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "my-work-live", "RUN")
	member := s.roles(t)["Member"]
	_, adaToken := s.member(t, "my-work-live-ada", member)
	_, bobToken := s.member(t, "my-work-live-bob", member)
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.settle(t)
	mine, second, theirs := watch(t, a.base, adaToken, s.w.ID), watch(t, a.base, adaToken, s.w.ID), watch(t, a.base, bobToken, s.w.ID)
	discussed := `{"type":"comments","workspaceId":"` + s.w.ID + `","changed":["` + item.ID + `"]}`
	for _, method := range []string{"PUT", "DELETE", "PUT"} {
		s.follow(t, adaToken, method, item.ID, 200, "")
		// A repetition changes nothing.
		s.follow(t, adaToken, method, item.ID, 200, "")
		mine.expectChanged(t, s.team, item)
		second.expectChanged(t, s.team, item)
	}
	// The first comment of somebody makes them follow, and the next one does not.
	s.said(t, bobToken, item.ID, "", "One")
	theirs.expectChanged(t, s.team, item)
	theirs.expect(t, discussed)
	mine.expect(t, discussed)
	s.said(t, bobToken, item.ID, "", "Two")
	theirs.expect(t, discussed)
	mine.expect(t, discussed)
	theirs.expectNoneBefore(t, s, s.liveMarker(t, theirs))
}
