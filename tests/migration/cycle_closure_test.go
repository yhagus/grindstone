package migration_test

import (
	"encoding/base64"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// tally is the progress of a set of work items as one reader sees it.
type tally struct {
	Total, NotStarted, InProgress, Completed, Cancelled int
	Estimates                                           *struct {
		Unit, Total, Completed *string
		UnestimatedCount       int
	}
}

// String writes the counts by effect, then the estimates, as in
// "1 0 25 0, 50 of 58 HOURS, 0 without".
func (p tally) String() string {
	text := fmt.Sprintf("%d %d %d %d", p.NotStarted, p.InProgress, p.Completed, p.Cancelled)
	if p.Total != p.NotStarted+p.InProgress+p.Completed+p.Cancelled {
		text += fmt.Sprintf(" of %d", p.Total)
	}
	if e := p.Estimates; e != nil {
		if e.Total != nil && e.Completed != nil && e.Unit != nil {
			text += ", " + *e.Completed + " of " + *e.Total + " " + *e.Unit
		}
		text += fmt.Sprintf(", %d without", e.UnestimatedCount)
	}
	return text
}

func (s team) requireTally(t *testing.T, token, projectID string, c cycle, want string) {
	t.Helper()
	if got := decoded[tally](t, s.readCycle(t, token, projectID, c.ID, 200, "").Progress).String(); got != want {
		t.Errorf("the progress of %s is %q, want %q", c.Name, got, want)
	}
}

// cycleClosure is what a closure or a transfer answers.
type cycleClosure struct {
	Cycle struct {
		cycle
		ClosedAt      *time.Time
		TransferredTo *struct{ ID, Name string }
	}
	Transfer *struct{ TransferredCount, HiddenCount, SkippedCount int }
}

// String writes the state, the destination and the counts, as in
// "CLOSED to February: 1 transferred, 0 hidden, 2 skipped".
func (c cycleClosure) String() string {
	text := c.Cycle.State
	if c.Cycle.TransferredTo != nil {
		text += " to " + c.Cycle.TransferredTo.Name
	}
	if n := c.Transfer; n != nil {
		text += fmt.Sprintf(": %d transferred, %d hidden, %d skipped", n.TransferredCount, n.HiddenCount, n.SkippedCount)
	}
	return text
}

// into writes the destination of unfinished work.
func into(c cycle) string { return `{"destinationId":"` + c.ID + `"}` }

func (s team) closeCycle(t *testing.T, token, projectID string, c cycle, body string, status int, code string) (cycleClosure, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.cyclePath(projectID, "/"+c.ID+"/close"), body, token, status, code)
	return decoded[cycleClosure](t, b), b
}

func (s team) transfer(t *testing.T, token, projectID string, c cycle, body string, status int, code string) (cycleClosure, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.cyclePath(projectID, "/"+c.ID+"/transfer"), body, token, status, code)
	return decoded[cycleClosure](t, b), b
}

func requireClosure(t *testing.T, got cycleClosure, want string) {
	t.Helper()
	if got.String() != want {
		t.Errorf("the closure answers %q, want %q", got, want)
	}
}

// cycleReport compares the plan of a cycle with its delivery as one reader sees it.
type cycleReport struct {
	ScaleName *string
	Workload  *struct {
		People []struct {
			Person   person
			Progress tally
		}
		Unassigned tally
	}
	Scope *struct {
		InitialCount    int
		InitialEstimate *string
		Added, Removed  scopeChange
	}
}

type scopeChange struct {
	Count    int
	Estimate *string
	Items    []struct {
		ID, Key, Title string
		IsTrashed      bool
	}
}

// String writes the change as "2 (5): One, Two trashed".
func (c scopeChange) String() string {
	names := []string{}
	for _, i := range c.Items {
		name := i.Title
		if i.IsTrashed {
			name += " trashed"
		}
		names = append(names, name)
	}
	return strings.TrimSuffix(sumOf(c.Count, c.Estimate)+": "+strings.Join(names, ", "), ": ")
}

func sumOf(count int, estimate *string) string {
	if estimate == nil {
		return strconv.Itoa(count)
	}
	return fmt.Sprintf("%d (%s)", count, *estimate)
}

func (s team) cycleReport(t *testing.T, token, projectID string, c cycle) cycleReport {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.cyclePath(projectID, "/"+c.ID+"/report"), "", token, 200, "")
	return decoded[cycleReport](t, b)
}

// requireWorkload requires the shares of the work as lines "name: tally", the last one for
// nobody.
func (s team) requireWorkload(t *testing.T, token, projectID string, c cycle, want ...string) {
	t.Helper()
	got := []string{}
	if w := s.cycleReport(t, token, projectID, c).Workload; w != nil {
		for _, share := range w.People {
			got = append(got, share.Person.Name+": "+share.Progress.String())
		}
		got = append(got, "nobody: "+w.Unassigned.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the workload of %s is\n%s\nwant\n%s", c.Name, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// requireScope requires the scope as "start; added; removed", or "absent".
func (s team) requireScope(t *testing.T, token, projectID string, c cycle, want string) {
	t.Helper()
	got := "absent"
	if scope := s.cycleReport(t, token, projectID, c).Scope; scope != nil {
		got = sumOf(scope.InitialCount, scope.InitialEstimate) + "; " + scope.Added.String() + "; " + scope.Removed.String()
	}
	if got != want {
		t.Errorf("the scope of %s is %q, want %q", c.Name, got, want)
	}
}

// cycleResult is a work item as it was at the closure.
type cycleResult struct {
	ID, Key, Title                    string
	Status                            struct{ Name, Color, Category, Effect string }
	EstimateLabel                     *string
	Assignees                         []person
	IsAdded, IsTransferred, IsTrashed bool
}

// String writes the result as "Title Status/Category/effect estimate [ada bob] added …".
func (r cycleResult) String() string {
	text := r.Title + " " + r.Status.Name + "/" + r.Status.Category + "/" + r.Status.Effect
	if r.EstimateLabel != nil {
		text += " " + strconv.Quote(*r.EstimateLabel)
	}
	if r.Assignees != nil {
		names := []string{}
		for _, p := range r.Assignees {
			names = append(names, p.Name)
		}
		text += " [" + strings.Join(names, " ") + "]"
	}
	for _, mark := range []struct {
		word  string
		holds bool
	}{{" added", r.IsAdded}, {" transferred", r.IsTransferred}, {" trashed", r.IsTrashed}} {
		if mark.holds {
			text += mark.word
		}
	}
	return text
}

func (s team) cycleResults(t *testing.T, token, projectID string, c cycle, query string) (results []cycleResult, total int) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.cyclePath(projectID, "/"+c.ID+"/results?"+query), "", token, 200, "")
	page := decoded[struct {
		Items []cycleResult
		Total int
	}](t, b)
	return page.Items, page.Total
}

// requireResults requires the work items of the closure, the newest first, as String writes
// them.
func (s team) requireResults(t *testing.T, token, projectID string, c cycle, want ...string) {
	t.Helper()
	results, total := s.cycleResults(t, token, projectID, c, "limit=100")
	got := []string{}
	for _, r := range results {
		got = append(got, r.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) || total != len(want) {
		t.Errorf("%s had %d work items\n%s\nwant\n%s", c.Name, total, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// active has the owner plan a cycle for January, choose its work items and start it.
func (s team) active(t *testing.T, projectID string, items ...workItem) cycle {
	t.Helper()
	c := s.newCycle(t, projectID, "January", "2027-01-01", "2027-01-31")
	if len(items) > 0 {
		s.commit(t, s.owner, projectID, c, itemIDs(items...), 200, "")
	}
	s.startCycle(t, s.owner, projectID, c.ID, 200, "")
	return c
}

// deliver puts the work item into the status with that name.
func (s workplace) deliver(t *testing.T, i workItem, status string) {
	t.Helper()
	s.state.PlaceWorkItem(t, i.ID, i.ListID, s.flow.status(t, status))
}

// testCycleClosures closes cycles on a server of its own.
func testCycleClosures(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("results that last", func(t *testing.T) { testLastingResults(t, a) })
	t.Run("later changes", func(t *testing.T) { testChangesAfterClosure(t, a) })
	t.Run("scope and workload", func(t *testing.T) { testCycleReports(t, a) })
	t.Run("a transfer", func(t *testing.T) { testCycleTransfer(t, a) })
	t.Run("what stays behind", func(t *testing.T) { testSkippedTransfers(t, a) })
	t.Run("refused destinations", func(t *testing.T) { testRefusedTransfers(t, a) })
	t.Run("a destination that is deleted", func(t *testing.T) { testDeletedDestination(t, a) })
	t.Run("who may close a cycle", func(t *testing.T) { testClosureAuthority(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenResults(t, a) })
	t.Run("a guest of one folder", func(t *testing.T) { testResultsOfAGuest(t, a) })
	t.Run("work that left the project", func(t *testing.T) { testResultsOutOfReach(t, a) })
	t.Run("sizes and no estimates", func(t *testing.T) { testUnmeasuredResults(t, a) })
	t.Run("races", func(t *testing.T) { testClosureRaces(t, a) })
}

// testLastingResults follows January of ADR 0009, which closes with 25 completed work items.
func testLastingResults(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-results", "JAN")
	p := s.project.ID
	hours := s.scales(t)[3]
	s.chooseScale(t, p, hours.ID)
	finance := s.folder(t, s.project, "Finance", "")
	invoices := s.team.list(t, s.project, "Invoices", finance.ID)
	fullID, full := s.member(t, "closure-full", s.roles(t)["Member"])
	readerID, reader := s.member(t, "closure-reader", s.roles(t)["Member"])
	var items []workItem
	for n := range 25 {
		list := s.list
		if n < 3 {
			list = invoices
		}
		items = append(items, s.newItem(t, list.ID, fmt.Sprintf("Delivered %d", n+1), estimate(hours.value(t, "2"))))
		s.deliver(t, items[n], "Done")
	}
	left := s.newItem(t, s.list.ID, "Left", estimate(hours.value(t, "8")))
	january := s.active(t, p, append(items, left)...)
	february := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	s.requireTally(t, reader, p, january, "1 0 25 0, 50 of 58 HOURS, 0 without")

	seen := a.audited(t)
	closed, b := s.closeCycle(t, s.owner, p, january, into(february), 200, "")
	requireClosure(t, closed, "CLOSED to February: 1 transferred, 0 hidden, 0 skipped")
	if closed.Cycle.ClosedAt == nil || time.Since(*closed.Cycle.ClosedAt).Abs() > time.Minute || !closed.Cycle.UpdatedAt.After(january.UpdatedAt) || closed.Cycle.TransferredTo.ID != february.ID {
		t.Errorf("the closure answers %s, want the time, a later update and February", b)
	}
	// Every repetition answers the same and leaves one snapshot and one new membership.
	for range 2 {
		if _, again := s.closeCycle(t, s.owner, p, january, into(february), 200, ""); !sameJSON(t, again, string(b)) {
			t.Errorf("the repeated closure answers %s, want %s", again, b)
		}
		if _, again := s.closeCycle(t, s.owner, p, january, "", 200, ""); !sameJSON(t, again, string(b)) {
			t.Errorf("the repeated closure without a destination answers %s, want %s", again, b)
		}
		if _, again := s.transfer(t, s.owner, p, january, into(february), 200, ""); !sameJSON(t, again, string(b)) {
			t.Errorf("the repeated transfer answers %s, want %s", again, b)
		}
	}
	requireAudit(t, a, seen, "cycle.close", "success "+s.w.ID+` {"cycle_id": "`+january.ID+`", "project_id": "`+p+`", "destination_id": "`+february.ID+`"}`)
	requireAudit(t, a, seen, "cycle.transfer")
	if got := s.state.CycleMemberships(t, left.ID); !slices.Equal(got, []string{"January open", "February open"}) {
		t.Errorf("the memberships are %q, want the original one and one in February", got)
	}
	s.requireCycled(t, s.owner, left.ID, "February PLANNED")
	s.requireCommitted(t, s.owner, p, february, "Left")
	entries, _ := s.history(t, s.owner, left.ID, "limit=100")
	if got, want := entries[0].describe(), "updated by closure-results: cycles ["+reference(january.ID, "January")+"] to ["+reference(february.ID, "February")+"]"; got != want || len(entries) != 3 {
		t.Errorf("the history has %d entries and ends with %s, want 3 and %s", len(entries), got, want)
	}

	// February counts work differently, and hides the invoices from the reader.
	completed := s.categories(t)[3]
	s.recategorize(t, s.owner, completed, `"name":"Shipped","isCompleted":false,"isStarted":true`, 200, "")
	s.restrict(t, s.owner, finance, true, 200, "")
	s.assign(t, finance.ID, fullID, s.roles(t)["Member"])
	for name, c := range map[string]struct{ token, live, closed string }{
		"the full viewer": {full, "1 25 0 0, 0 of 58 HOURS, 0 without", "1 0 25 0, 50 of 58 HOURS, 0 without"},
		"the reader":      {reader, "1 22 0 0, 0 of 52 HOURS, 0 without", "1 0 22 0, 44 of 52 HOURS, 0 without"},
	} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p+"/progress"), "", c.token, 200, "")
		if got := decoded[tally](t, b).String(); got != c.live {
			t.Errorf("%s sees the live progress %q, want %q", name, got, c.live)
		}
		s.requireTally(t, c.token, p, january, c.closed)
		s.requireWorkload(t, c.token, p, january, "nobody: "+c.closed)
	}
	if _, total := s.cycleResults(t, reader, p, january, "limit=1"); total != 23 {
		t.Errorf("the reader finds %d results, want 23", total)
	}
	results, total := s.cycleResults(t, full, p, january, "page=2&limit=25")
	if total != 26 || len(results) != 1 || results[0].String() != `Delivered 1 Done/Completed/completed "2" []` {
		t.Errorf("the second page has %v of %d, want the oldest of 26 as it was", results, total)
	}
	s.requireScope(t, reader, p, january, "23 (52); 0 (0); 0 (0)")

	// Access that returns shows the same facts again.
	s.assign(t, finance.ID, readerID, s.roles(t)["Guest"])
	s.requireTally(t, reader, p, january, "1 0 25 0, 50 of 58 HOURS, 0 without")
}

// testChangesAfterClosure changes everything that the results come from.
func testChangesAfterClosure(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-changes", "AFTER")
	p := s.project.ID
	hours, points := s.scales(t)[3], s.scales(t)[0]
	s.chooseScale(t, p, hours.ID)
	ada, _ := s.member(t, "closure-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "closure-bob", s.roles(t)["Member"])
	away := s.itemsIn(t, "AWAY", s.flow)
	done := s.newItem(t, s.list.ID, "Done", estimate(hours.value(t, "4"))+","+assignment(ada, ada, bob))
	moving := s.newItem(t, s.list.ID, "Moving", estimate(hours.value(t, "0.5"))+","+assignment(bob, bob))
	binned, shelved := s.newItem(t, s.list.ID, "Binned", ""), s.newItem(t, s.list.ID, "Shelved", estimate(hours.value(t, "8")))
	inside := s.newItem(t, s.team.list(t, s.project, "Inside", s.folder(t, s.project, "Folder", "").ID).ID, "Inside", "")
	dropped := s.newItem(t, s.list.ID, "Dropped", estimate(hours.value(t, "1")))
	s.deliver(t, done, "Done")
	january := s.active(t, p, done, moving, binned, shelved, inside, dropped)
	s.withdraw(t, s.owner, p, january, dropped.ID, 204, "")
	requireClosure(t, first(s.closeCycle(t, s.owner, p, january, "", 200, "")), "CLOSED")

	want := []string{`Inside Pending/Unstarted/not_started "" []`, `Shelved Pending/Unstarted/not_started "8" []`, `Binned Pending/Unstarted/not_started "" []`,
		`Moving Pending/Unstarted/not_started "0.5" [closure-bob]`, `Done Done/Completed/completed "4" [closure-ada closure-bob]`}
	workload := []string{"closure-ada: 0 0 1 0, 4 of 4 HOURS, 0 without", "closure-bob: 1 0 1 0, 4 of 4.5 HOURS, 0 without", "nobody: 3 0 0 0, 0 of 8 HOURS, 2 without"}
	require := func(when string) {
		t.Helper()
		t.Log(when)
		s.requireResults(t, s.owner, p, january, want...)
		s.requireTally(t, s.owner, p, january, "4 0 1 0, 4 of 12.5 HOURS, 2 without")
		s.requireWorkload(t, s.owner, p, january, workload...)
		s.requireScope(t, s.owner, p, january, "6 (13.5); 0 (0); 1 (1): Dropped")
	}
	require("at the closure")

	done, _ = s.editItem(t, s.owner, s.readItem(t, s.owner, done.ID), `"title":"Renamed","assignees":[],"primaryAssigneeId":"",`+estimate(hours.value(t, "40")), 200, "")
	s.rescale(t, s.owner, hours, `"name":"Time"`, 200, "")
	s.recategorize(t, s.owner, s.categories(t)[1], `"name":"Dropped","isCancelled":true`, 200, "")
	w := s.reread(t, s.flow)
	s.retire(t, s.owner, w, s.foresee(t, s.owner, w, "Done").ImpactRevision, []string{replacing(w.status(t, "Done"), w.status(t, "Pending"))}, 200, "")
	require("after edits")
	s.chooseScale(t, p, points.ID)
	s.relocate(t, s.owner, away.list.ID, acceptingLoss, 200, "", s.readItem(t, s.owner, moving.ID))
	s.shelve(t, s.owner, s.readItem(t, s.owner, shelved.ID), true, 200, "")
	apiHTTP(t, a.base, "POST", s.path("leave"), "", a.signIn(t, "closure-bob").AccessToken, 204, "")
	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	require("after a move, another scale and the end of two memberships")

	deletion := s.discard(t, s.owner, "work_item", binned.ID)
	s.discard(t, s.owner, "folder", inside.folderID(t, s))
	want[0], want[2] = want[0]+" trashed", want[2]+" trashed"
	require("in the Trash")

	// Whoever does not reach the project of a moved work item no longer finds it here either.
	watcherID, watcher := s.member(t, "closure-watcher")
	s.assign(t, p, watcherID, s.roles(t)["Guest"])
	s.requireTally(t, watcher, p, january, "3 0 1 0, 4 of 12 HOURS, 2 without")
	s.assign(t, away.project.ID, watcherID, s.roles(t)["Guest"])
	s.requireTally(t, watcher, p, january, "4 0 1 0, 4 of 12.5 HOURS, 2 without")

	// Only a purge takes the facts away.
	s.purge(t, s.owner, deletion, 204, "")
	s.requireTally(t, s.owner, p, january, "3 0 1 0, 4 of 12.5 HOURS, 1 without")
}

// folderID returns the folder that contains the list of the work item.
func (i workItem) folderID(t *testing.T, s workplace) string {
	t.Helper()
	list, _ := s.node(t, s.owner, node{Kind: "list", ID: i.ListID}, 200, "")
	return list.ParentID
}

// first drops the body that a request returns beside its answer.
func first[A, B any](answer A, _ B) A { return answer }

// testCycleReports compares an active cycle with the same one after its closure.
func testCycleReports(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-reports", "PLAN")
	p := s.project.ID
	points := s.scales(t)[0]
	s.chooseScale(t, p, points.ID)
	ada, _ := s.member(t, "report-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "report-bob", s.roles(t)["Member"])
	early := s.newItem(t, s.list.ID, "Early", estimate(points.value(t, "3")))
	kept := s.newItem(t, s.list.ID, "Kept", estimate(points.value(t, "5"))+","+assignment(ada, ada))
	leaving := s.newItem(t, s.list.ID, "Leaving", estimate(points.value(t, "8")))
	returning := s.newItem(t, s.list.ID, "Returning", estimate(points.value(t, "1")))
	late := s.newItem(t, s.list.ID, "Late", estimate(points.value(t, "13"))+","+assignment(bob, ada, bob))
	brief := s.newItem(t, s.list.ID, "Brief", estimate(points.value(t, "2")))
	c := s.newCycle(t, p, "January", "2027-01-01", "2027-01-31")
	s.commit(t, s.owner, p, c, itemIDs(early, kept, leaving, returning), 200, "")
	s.withdraw(t, s.owner, p, c, early.ID, 204, "")
	s.requireScope(t, s.owner, p, c, "absent")
	s.requireWorkload(t, s.owner, p, c, "report-ada: 1 0 0 0, 0 of 5 POINTS, 0 without", "nobody: 2 0 0 0, 0 of 9 POINTS, 0 without")
	apiHTTP(t, a.base, "GET", s.cyclePath(p, "/"+c.ID+"/results"), "", s.owner, 409, "CYCLE_NOT_CLOSED")
	s.startCycle(t, s.owner, p, c.ID, 200, "")
	s.requireScope(t, s.owner, p, c, "3 (14); 0 (0); 0 (0)")

	s.withdraw(t, s.owner, p, c, leaving.ID, 204, "")
	s.withdraw(t, s.owner, p, c, returning.ID, 204, "")
	s.requireScope(t, s.owner, p, c, "3 (14); 0 (0); 2 (9): Leaving, Returning")
	s.commit(t, s.owner, p, c, itemIDs(returning, late, brief), 200, "")
	s.withdraw(t, s.owner, p, c, brief.ID, 204, "")
	s.deliver(t, kept, "Done")
	s.deliver(t, returning, "Ready to Test")
	workload := []string{"report-ada: 1 0 1 0, 5 of 18 POINTS, 0 without", "report-bob: 1 0 0 0, 0 of 13 POINTS, 0 without", "nobody: 0 1 0 0, 0 of 1 POINTS, 0 without"}
	require := func() {
		t.Helper()
		// Three at the start and two more without two are three. The one that came and went is in both.
		s.requireScope(t, s.owner, p, c, "3 (14); 2 (15): Late, Brief; 2 (10): Leaving, Brief")
		s.requireWorkload(t, s.owner, p, c, workload...)
		s.requireTally(t, s.owner, p, c, "1 1 1 0, 5 of 19 POINTS, 0 without")
		if got := s.cycleReport(t, s.owner, p, c).ScaleName; got == nil || *got != "Fibonacci" {
			t.Errorf("the scale is %v, want Fibonacci", got)
		}
	}
	require()
	next := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	requireClosure(t, first(s.closeCycle(t, s.owner, p, c, into(next), 200, "")), "CLOSED to February: 2 transferred, 0 hidden, 0 skipped")
	// The transfer took nothing out of January.
	require()
	s.requireResults(t, s.owner, p, c, `Late Pending/Unstarted/not_started "13" [report-ada report-bob] added transferred`,
		`Returning Ready to Test/Started/in_progress "1" [] transferred`, `Kept Done/Completed/completed "5" [report-ada]`)
	late = s.readItem(t, s.owner, late.ID)
	s.editItem(t, s.owner, late, estimate(points.value(t, "21")), 200, "")
	s.withdraw(t, s.owner, p, next, returning.ID, 204, "")
	require()
	// What went to the Trash since the closure stays in both parts, marked.
	s.discard(t, s.owner, "work_item", brief.ID)
	s.requireScope(t, s.owner, p, c, "3 (14); 2 (15): Late, Brief trashed; 2 (10): Leaving, Brief trashed")

	// An archived work item is no part of the live report, but one of the results.
	e := s.newItem(t, s.list.ID, "Aside", estimate(points.value(t, "2")))
	s.startCycle(t, s.owner, p, next.ID, 200, "")
	s.commit(t, s.owner, p, next, itemIDs(e), 200, "")
	gone := s.newItem(t, s.list.ID, "Gone", estimate(points.value(t, "2")))
	s.commit(t, s.owner, p, next, itemIDs(gone), 200, "")
	s.shelve(t, s.owner, s.readItem(t, s.owner, e.ID), true, 200, "")
	s.discard(t, s.owner, "work_item", gone.ID)
	s.requireScope(t, s.owner, p, next, "1 (21); 0 (0); 0 (0)")
	s.requireTally(t, s.owner, p, next, "1 0 0 0, 0 of 21 POINTS, 0 without")
	s.closeCycle(t, s.owner, p, next, "", 200, "")
	s.requireScope(t, s.owner, p, next, "1 (21); 1 (2): Aside; 0 (0)")
	s.requireTally(t, s.owner, p, next, "2 0 0 0, 0 of 23 POINTS, 0 without")
}

func testCycleTransfer(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-transfer", "CARRY")
	p := s.project.ID
	closed := s.folder(t, s.project, "Closed", "")
	secret := s.newItem(t, s.team.list(t, s.project, "Secret", closed.ID).ID, "Secret", "")
	open, started, done, both := s.newItem(t, s.list.ID, "Open", ""), s.newItem(t, s.list.ID, "Started", ""), s.newItem(t, s.list.ID, "Done", ""), s.newItem(t, s.list.ID, "Both", "")
	s.deliver(t, started, "Ready to Test")
	s.deliver(t, done, "Done")
	february, march := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28"), s.newCycle(t, p, "March", "2027-03-01", "2027-03-31")
	s.commit(t, s.owner, p, february, itemIDs(both), 200, "")
	s.commit(t, s.owner, p, march, itemIDs(open), 200, "")
	january := s.active(t, p, open, started, done, both, secret)
	// The planner may neither see the secret nor change the cycles of any work item.
	plannerID, planner := s.member(t, "transfer-planner", s.role(t, "Planner", all("folder.view", "work_item.view", "work_item.view_field", "cycle.manage")...))
	s.assign(t, closed.ID, plannerID, s.role(t, "Nothing", all("cycle.manage")...))

	changes, seen := a.state.CountEvents(t, "work_item.changed"), a.audited(t)
	s.transfer(t, planner, p, january, into(february), 409, "CYCLE_NOT_CLOSED")
	requireClosure(t, first(s.closeCycle(t, planner, p, january, "", 200, "")), "CLOSED")
	s.requireCycled(t, s.owner, open.ID, "March PLANNED")
	s.requireCycled(t, s.owner, started.ID, "")
	if got := a.state.CountEvents(t, "work_item.changed") - changes; got != 0 {
		t.Errorf("the closure announced %d changes, want none", got)
	}
	// The transfer can come later, and a repeated closure can bring it as well.
	requireClosure(t, first(s.closeCycle(t, planner, p, january, into(february), 200, "")), "CLOSED to February: 4 transferred, 1 hidden, 0 skipped")
	requireClosure(t, first(s.transfer(t, planner, p, january, `{"destinationId":"`+strings.ToUpper(february.ID)+`"}`, 200, "")), "CLOSED to February: 4 transferred, 1 hidden, 0 skipped")
	requireClosure(t, first(s.transfer(t, s.owner, p, january, into(february), 200, "")), "CLOSED to February: 4 transferred, 0 hidden, 0 skipped")
	s.transfer(t, planner, p, january, into(march), 409, "CYCLE_ALREADY_TRANSFERRED")
	s.closeCycle(t, planner, p, january, into(march), 409, "CYCLE_ALREADY_TRANSFERRED")
	if got := a.state.CountEvents(t, "work_item.changed") - changes; got != 3 {
		t.Errorf("the transfer announced %d changes, want 3 without the one that was there", got)
	}
	base := `"cycle_id": "` + january.ID + `", "project_id": "` + p + `"`
	requireAudit(t, a, seen, "cycle.close", "success "+s.w.ID+" {"+base+"}", "success "+s.w.ID+" {"+base+`, "destination_id": "`+february.ID+`"}`,
		"failure CYCLE_ALREADY_TRANSFERRED "+s.w.ID+" {"+base+`, "destination_id": "`+march.ID+`"}`)
	requireAudit(t, a, seen, "cycle.transfer", "failure CYCLE_NOT_CLOSED "+s.w.ID+" {"+base+`, "destination_id": "`+february.ID+`"}`,
		"failure CYCLE_ALREADY_TRANSFERRED "+s.w.ID+" {"+base+`, "destination_id": "`+march.ID+`"}`)

	s.requireCommitted(t, s.owner, p, february, "Both", "Started", "Open", "Secret")
	s.requireCommitted(t, planner, p, february, "Both", "Started", "Open")
	s.requireCycled(t, s.owner, open.ID, "February PLANNED; March PLANNED")
	s.requireCycled(t, s.owner, done.ID, "")
	for _, c := range []struct {
		item workItem
		want []string
	}{{open, []string{"January open", "February open", "March open"}}, {both, []string{"January open", "February open"}}, {done, []string{"January open"}}, {secret, []string{"January open", "February open"}}} {
		if got := a.state.CycleMemberships(t, c.item.ID); !slices.Equal(got, c.want) {
			t.Errorf("the memberships of %s are %q, want %q", c.item.Title, got, c.want)
		}
	}
	// The history names who carried it forward and where it comes from.
	entries, _ := s.history(t, s.owner, open.ID, "limit=1")
	from, to, later := reference(january.ID, "January"), reference(february.ID, "February"), reference(march.ID, "March")
	if got, want := entries[0].describe(), "updated by transfer-planner: cycles ["+from+","+later+"] to ["+to+","+later+"]"; got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}
	s.requireResults(t, planner, p, january, "Both Pending/Unstarted/not_started [] transferred", "Done Done/Completed/completed []",
		"Started Ready to Test/Started/in_progress [] transferred", "Open Pending/Unstarted/not_started [] transferred")

	// The work goes on from there, into a cycle that is active already.
	s.startCycle(t, s.owner, p, february.ID, 200, "")
	s.deliver(t, open, "Done")
	requireClosure(t, first(s.closeCycle(t, s.owner, p, february, into(march), 200, "")), "CLOSED to March: 3 transferred, 0 hidden, 0 skipped")
	s.requireTally(t, s.owner, p, january, "3 1 1 0")
	s.requireTally(t, s.owner, p, february, "2 1 1 0")
	// Nothing changes a closed cycle, whose dates no longer bind anybody.
	s.commit(t, s.owner, p, january, itemIDs(open), 409, "CYCLE_CLOSED")
	s.withdraw(t, s.owner, p, january, open.ID, 409, "CYCLE_CLOSED")
	s.startCycle(t, s.owner, p, january.ID, 409, "CYCLE_NOT_PLANNED")
	s.dropCycle(t, s.owner, p, january.ID, 409, "CYCLE_NOT_PLANNED")
}

// testSkippedTransfers lets work items change between the closure and the transfer.
func testSkippedTransfers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-skipped", "SKIP")
	p := s.project.ID
	away := s.itemsIn(t, "ELSE", s.flow)
	s.allowParallel(t, s.owner, p, true, 200, "")
	item := func(title string) workItem { return s.newItem(t, s.list.ID, title, "") }
	stays, finished, moved, trashed, archived, busy, returned := item("Stays"), item("Finished"), item("Moved"), item("Trashed"), item("Archived"), item("Busy"), item("Returned")
	january := s.active(t, p, stays, finished, moved, trashed, archived, busy, returned)
	february, side := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28"), s.newCycle(t, p, "Side", "2027-01-15", "2027-02-15")
	s.closeCycle(t, s.owner, p, january, "", 200, "")
	s.deliver(t, finished, "Done")
	s.relocate(t, s.owner, away.list.ID, "", 200, "", s.readItem(t, s.owner, moved.ID))
	back := s.readItem(t, s.owner, returned.ID)
	s.relocate(t, s.owner, s.list.ID, "", 200, "", first(s.relocated(t, away.list.ID, back)))
	s.discard(t, s.owner, "work_item", trashed.ID)
	s.shelve(t, s.owner, s.readItem(t, s.owner, archived.ID), true, 200, "")
	s.commit(t, s.owner, p, side, itemIDs(busy), 200, "")
	s.startCycle(t, s.owner, p, side.ID, 200, "")

	requireClosure(t, first(s.transfer(t, s.owner, p, january, into(february), 200, "")), "CLOSED to February: 2 transferred, 0 hidden, 5 skipped")
	s.requireCommitted(t, s.owner, p, february, "Returned", "Stays")
	s.requireCycled(t, s.owner, busy.ID, "Side ACTIVE")
	s.requireCycled(t, s.owner, archived.ID, "")
	// Later the work items may do what they want. That was the only transfer.
	s.shelve(t, s.owner, s.readItem(t, s.owner, archived.ID), false, 200, "")
	requireClosure(t, first(s.transfer(t, s.owner, p, january, into(february), 200, "")), "CLOSED to February: 2 transferred, 0 hidden, 5 skipped")
	s.requireCommitted(t, s.owner, p, february, "Returned", "Stays")
	s.requireTally(t, s.owner, p, january, "7 0 0 0")

	// Without anything left the transfer is done as well, also into an active cycle.
	s.deliver(t, busy, "Done")
	s.startCycle(t, s.owner, p, february.ID, 200, "")
	requireClosure(t, first(s.closeCycle(t, s.owner, p, side, into(february), 200, "")), "CLOSED to February: 0 transferred, 0 hidden, 0 skipped")
}

// relocated moves a work item to another list as the owner and returns it there.
func (s team) relocated(t *testing.T, listID string, i workItem) (workItem, moved) {
	t.Helper()
	m, _ := s.relocate(t, s.owner, listID, "", 200, "", i)
	return s.readItem(t, s.owner, i.ID), m
}

func testRefusedTransfers(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "closure-refusals", "DEST"), a.newWorkplace(t, "closure-refusals-elsewhere", "THERE")
	p := s.project.ID
	other, _ := s.team.project(t, s.owner, "OTHER", "", 201, "")
	s.allowParallel(t, s.owner, p, true, 200, "")
	item := s.newItem(t, s.list.ID, "Item", "")
	past := s.newCycle(t, p, "Past", "2027-01-10", "2027-01-20")
	s.startCycle(t, s.owner, p, past.ID, 200, "")
	s.closeCycle(t, s.owner, p, past, "", 200, "")
	january := s.active(t, p, item)
	destinations := map[string]cycle{
		"another project":   s.newCycle(t, other.ID, "Foreign", "2027-02-01", "2027-02-28"),
		"another workspace": elsewhere.newCycle(t, elsewhere.project.ID, "Foreign", "2027-02-01", "2027-02-28"),
		"nowhere":           {ID: unknownID},
		"a closed cycle":    past,
		"itself":            january,
		"an earlier start":  s.newCycle(t, p, "Earlier", "2026-12-31", "2027-03-31"),
		"the same start":    s.newCycle(t, p, "Beside", "2027-01-01", "2027-03-31"),
	}
	refuse := func(attempt func(*testing.T, string, string, cycle, string, int, string) (cycleClosure, []byte)) {
		t.Helper()
		for name, to := range destinations {
			t.Run(name, func(t *testing.T) {
				_, b := attempt(t, s.owner, p, january, into(to), 400, "VALIDATION_FAILED")
				requireFields(t, b, "destinationId")
			})
		}
		_, b := attempt(t, s.owner, p, january, `{"destinationId":"next"}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, "destinationId")
	}
	// The refusal of the destination takes the closure back.
	refuse(s.closeCycle)
	if got := s.readCycle(t, s.owner, p, january.ID, 200, ""); got.State != "ACTIVE" {
		t.Errorf("after the refusals the cycle is %s, want it active", got.State)
	}
	s.closeCycle(t, s.owner, p, january, "", 200, "")
	refuse(s.transfer)
	_, b := s.transfer(t, s.owner, p, january, "{}", 400, "VALIDATION_FAILED")
	requireFields(t, b, "destinationId")
	s.requireCycled(t, s.owner, item.ID, "")

	planned := s.newCycle(t, p, "Planned", "2027-05-01", "2027-05-31")
	s.closeCycle(t, s.owner, p, planned, "", 409, "CYCLE_NOT_ACTIVE")
	s.closeCycle(t, s.owner, other.ID, january, "", 404, "NOT_FOUND")
	s.closeCycle(t, s.owner, p, cycle{ID: unknownID}, "", 404, "NOT_FOUND")
	s.transfer(t, s.owner, p, cycle{ID: unknownID}, into(planned), 404, "NOT_FOUND")

	// A repetition is about the same cycle, whatever became of it.
	s.transfer(t, s.owner, p, january, into(planned), 200, "")
	s.replan(t, s.owner, p, planned, `"startDate":"2026-01-01"`, 200, "")
	requireClosure(t, first(s.transfer(t, s.owner, p, january, into(planned), 200, "")), "CLOSED to Planned: 1 transferred, 0 hidden, 0 skipped")
	s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	s.closeCycle(t, s.owner, p, january, "", 409, "PROJECT_ARCHIVED")
	s.transfer(t, s.owner, p, january, into(planned), 409, "PROJECT_ARCHIVED")
	s.requireTally(t, s.owner, p, january, "1 0 0 0")
}

func testDeletedDestination(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-deleted", "UNDO")
	p := s.project.ID
	one, two := s.newItem(t, s.list.ID, "One", ""), s.newItem(t, s.list.ID, "Two", "")
	january, february := s.active(t, p, one, two), s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	s.closeCycle(t, s.owner, p, january, into(february), 200, "")
	s.dropCycle(t, s.owner, p, february.ID, 204, "")
	// The work is in no cycle again, so it can go to another one.
	requireClosure(t, first(s.closeCycle(t, s.owner, p, january, "", 200, "")), "CLOSED")
	s.requireResults(t, s.owner, p, january, "Two Pending/Unstarted/not_started []", "One Pending/Unstarted/not_started []")
	s.deliver(t, two, "Done")
	march := s.newCycle(t, p, "March", "2027-03-01", "2027-03-31")
	requireClosure(t, first(s.transfer(t, s.owner, p, january, into(march), 200, "")), "CLOSED to March: 1 transferred, 0 hidden, 1 skipped")
	s.requireResults(t, s.owner, p, january, "Two Pending/Unstarted/not_started []", "One Pending/Unstarted/not_started [] transferred")
	s.requireCommitted(t, s.owner, p, march, "One")
}

func testClosureAuthority(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "closure-rights", "ALLOW"), a.newTeam(t, "closure-rights-elsewhere")
	p := s.project.ID
	hidden, _ := s.team.project(t, s.owner, "HIDDEN", `"visibility":"private"`, 201, "")
	january, february, secret := s.active(t, p), s.newCycle(t, p, "February", "2027-02-01", "2027-02-28"), s.newCycle(t, hidden.ID, "Secret", "2027-01-01", "2027-01-31")
	_, member := s.member(t, "closure-rights-member", s.roles(t)["Member"])
	attempt := func(token, projectID string, c cycle, status int, code string) {
		t.Helper()
		s.closeCycle(t, token, projectID, c, "", status, code)
		s.transfer(t, token, projectID, c, into(february), status, code)
	}
	read := func(token, projectID string, c cycle, status int, code string) {
		t.Helper()
		for _, rest := range []string{"/report", "/results"} {
			apiHTTP(t, a.base, "GET", s.cyclePath(projectID, "/"+c.ID+rest), "", token, status, code)
		}
	}
	refuse := func() {
		t.Helper()
		attempt(member, p, january, 403, "AUTH_FORBIDDEN")
		for _, outsider := range []struct {
			token, project string
			cycle          cycle
			status         int
			code           string
		}{{member, hidden.ID, secret, 404, "NOT_FOUND"}, {elsewhere.owner, p, january, 404, "NOT_FOUND"}, {a.token, p, january, 403, "AUTH_FORBIDDEN"}, {"", p, january, 401, "AUTH_UNAUTHENTICATED"}} {
			attempt(outsider.token, outsider.project, outsider.cycle, outsider.status, outsider.code)
			read(outsider.token, outsider.project, outsider.cycle, outsider.status, outsider.code)
		}
	}
	refuse()
	s.requireCycles(t, s.owner, p, "January 2027-01-01..2027-01-31 ACTIVE", "February 2027-02-01..2027-02-28 PLANNED")
	managerID, manager := s.member(t, "closure-rights-manager")
	s.assign(t, p, managerID, s.role(t, "Manager", all("folder.view", "cycle.manage")...))
	s.closeCycle(t, manager, p, january, into(february), 200, "")
	// Also what would change nothing needs the right.
	refuse()
	read(member, p, january, 200, "")
}

// testHiddenResults keeps estimates, assignees and cycles from readers who may not view them
// now, whoever closed the cycle.
func testHiddenResults(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-hidden", "HIDE")
	p := s.project.ID
	points := s.scales(t)[0]
	s.chooseScale(t, p, points.ID)
	reading := all("folder.view", "work_item.view")
	viewing := func(fields ...string) []roleGrant {
		grants := slices.Clone(reading)
		for _, f := range fields {
			grants = append(grants, grant("view_field", "ALL", f))
		}
		return grants
	}
	ownID, own := s.member(t, "hidden-own", s.role(t, "Own", append(viewing("cycles"), grant("view_field", "ASSIGNED_TO_ME", "estimate"), grant("view_field", "ASSIGNED_TO_ME", "assignees"))...))
	_, sums := s.member(t, "hidden-sums", s.role(t, "Sums", viewing("cycles", "estimate")...))
	_, people := s.member(t, "hidden-people", s.role(t, "People", viewing("cycles", "assignees")...))
	_, blind := s.member(t, "hidden-blind", s.role(t, "Blind", viewing("estimate", "assignees")...))
	mine := s.newItem(t, s.list.ID, "Mine", estimate(points.value(t, "3"))+","+assignment(ownID, ownID))
	theirs := s.newItem(t, s.list.ID, "Theirs", estimate(points.value(t, "5"))+","+assignment(s.w.OwnerID, s.w.OwnerID))
	left := s.newItem(t, s.list.ID, "Left", estimate(points.value(t, "8")))
	c := s.active(t, p, theirs, left)
	s.commit(t, s.owner, p, c, itemIDs(mine), 200, "")
	s.withdraw(t, s.owner, p, c, left.ID, 204, "")
	require := func() {
		t.Helper()
		s.requireTally(t, own, p, c, "2 0 0 0, 0 of 3 POINTS, 0 without")
		s.requireWorkload(t, own, p, c, "hidden-own: 1 0 0 0, 0 of 3 POINTS, 0 without", "nobody: 0 0 0 0")
		s.requireScope(t, own, p, c, "2 (0); 1 (3): Mine; 1 (0): Left")
		s.requireTally(t, sums, p, c, "2 0 0 0, 0 of 8 POINTS, 0 without")
		s.requireWorkload(t, sums, p, c)
		s.requireScope(t, sums, p, c, "2 (13); 1 (3): Mine; 1 (8): Left")
		s.requireTally(t, people, p, c, "2 0 0 0")
		s.requireWorkload(t, people, p, c, "closure-hidden: 1 0 0 0", "hidden-own: 1 0 0 0", "nobody: 0 0 0 0")
		s.requireScope(t, people, p, c, "2; 1: Mine; 1: Left")
		if got := s.cycleReport(t, people, p, c).ScaleName; got != nil {
			t.Errorf("the scale is %q, want none for somebody who sees no estimate", *got)
		}
		s.requireTally(t, blind, p, c, "0 0 0 0")
		s.requireWorkload(t, blind, p, c)
		s.requireScope(t, blind, p, c, "0; 0; 0")
	}
	require()
	s.closeCycle(t, s.owner, p, c, "", 200, "")
	require()
	s.requireResults(t, own, p, c, "Theirs Pending/Unstarted/not_started", `Mine Pending/Unstarted/not_started "3" [hidden-own] added`)
	s.requireResults(t, sums, p, c, `Theirs Pending/Unstarted/not_started "5"`, `Mine Pending/Unstarted/not_started "3" added`)
	s.requireResults(t, blind, p, c)
	// The rights of now decide, not those of the closure.
	s.editItem(t, s.owner, s.readItem(t, s.owner, theirs.ID), assignment(ownID, ownID), 200, "")
	s.requireResults(t, own, p, c, `Theirs Pending/Unstarted/not_started "5" [closure-hidden]`, `Mine Pending/Unstarted/not_started "3" [hidden-own] added`)
}

func testResultsOfAGuest(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-guests", "PART")
	p := s.project.ID
	mobile := s.folder(t, s.project, "Mobile", "")
	screens := s.team.list(t, s.project, "Screens", mobile.ID)
	screen, button, removed, endpoint := s.newItem(t, screens.ID, "Screen", ""), s.newItem(t, screens.ID, "Button", ""), s.newItem(t, screens.ID, "Removed", ""), s.newItem(t, s.list.ID, "Endpoint", "")
	guestID, guest := s.member(t, "closure-guest")
	s.assign(t, mobile.ID, guestID, s.roles(t)["Guest"])
	s.deliver(t, screen, "Done")
	january := s.active(t, p, screen, endpoint)
	february := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	requireClosure(t, first(s.closeCycle(t, s.owner, p, january, into(february), 200, "")), "CLOSED to February: 1 transferred, 0 hidden, 0 skipped")
	b, _ := apiHTTP(t, a.base, "GET", s.cyclePath(p, "/"+january.ID), "", guest, 200, "")
	if strings.Contains(string(b), "February") || strings.Contains(string(b), "description") || !strings.Contains(string(b), `"isLimited":true`) {
		t.Errorf("the guest reads %s, want nothing about the description and the hidden February", b)
	}
	s.requireTally(t, guest, p, january, "0 0 1 0")
	s.requireScope(t, guest, p, january, "1; 0; 0")
	s.requireResults(t, guest, p, january, "Screen Done/Completed/completed []")
	// The cycle stays findable by what it had, also from the Trash, as long as they reach something.
	s.discard(t, s.owner, "work_item", screen.ID)
	s.requireCycles(t, guest, p, "January 2027-01-01..2027-01-31 CLOSED limited")
	s.requireResults(t, guest, p, january, "Screen Done/Completed/completed [] trashed")
	s.requireCommitted(t, s.owner, p, february, "Endpoint")

	// What left before the closure leads nobody to the cycle.
	s.startCycle(t, s.owner, p, february.ID, 200, "")
	s.commit(t, s.owner, p, february, itemIDs(button, removed), 200, "")
	s.withdraw(t, s.owner, p, february, removed.ID, 204, "")
	s.withdraw(t, s.owner, p, february, button.ID, 204, "")
	s.closeCycle(t, s.owner, p, february, "", 200, "")
	s.requireCycles(t, guest, p, "January 2027-01-01..2027-01-31 CLOSED limited")
	for _, rest := range []string{"", "/report", "/results", "/items"} {
		apiHTTP(t, a.base, "GET", s.cyclePath(p, "/"+february.ID+rest), "", guest, 404, "NOT_FOUND")
	}
}

// testResultsOutOfReach moves work of a closed cycle to another project. Whoever finds it only
// there learns nothing about the project that it left.
func testResultsOutOfReach(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-reach", "FROM")
	p := s.project.ID
	to := s.itemsIn(t, "INTO", s.flow)
	open := s.folder(t, s.project, "Open", "")
	moving, staying := s.newItem(t, s.list.ID, "Moving", ""), s.newItem(t, s.list.ID, "Staying", "")
	next := s.newItem(t, to.list.ID, "Next", "")
	january, february := s.active(t, p, moving, staying), s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	billing := s.newModule(t, p, "Billing")
	s.group(t, s.owner, p, billing, itemIDs(moving), 200, "")
	s.closeCycle(t, s.owner, p, january, into(february), 200, "")
	s.relocate(t, s.owner, to.list.ID, acceptingLoss, 200, "", s.readItem(t, s.owner, moving.ID))
	roles := s.roles(t)
	outsiderID, outsider := s.member(t, "closure-outsider")
	s.assign(t, to.project.ID, outsiderID, roles["Guest"])
	partID, part := s.member(t, "closure-part")
	s.assign(t, to.project.ID, partID, roles["Guest"])
	s.assign(t, open.ID, partID, roles["Guest"])

	for _, path := range []string{s.modulePath(p, ""), s.modulePath(p, "/"+billing.ID), s.cyclePath(p, ""), s.cyclePath(p, "/"+january.ID), s.cyclePath(p, "/"+january.ID+"/items"),
		s.cyclePath(p, "/"+january.ID+"/report"), s.cyclePath(p, "/"+january.ID+"/results"), s.cyclePath(p, "/"+february.ID)} {
		apiHTTP(t, a.base, "GET", path, "", outsider, 404, "NOT_FOUND")
	}
	// Reaching a part of the project is enough to count the work where it is now.
	s.requireCycles(t, part, p, "January 2027-01-01..2027-01-31 CLOSED limited")
	s.requireTally(t, part, p, january, "1 0 0 0")
	s.requireResults(t, part, p, january, "Moving Pending/Unstarted/not_started [] transferred")
	s.requireCommitted(t, part, p, january, "Moving")

	// The shared query knows the cycles of the present project only, whoever asks.
	names := map[string]string{january.ID: "January", february.ID: "February"}
	for _, token := range []string{outsider, s.owner} {
		s.requireMatches(t, token, `"filter":`+inAny("cycles", january.ID)+`,"projectId":"`+to.project.ID+`"`)
	}
	s.requireGroups(t, outsider, "cycles", names, 2, "- 2")
	page := s.query(t, outsider, `"limit":1,"sorts":[`+sortBy("cycles", false)+`]`)
	if got := titles(page.Items); page.NextCursor == nil || !slices.Equal(got, []string{next.Title}) {
		t.Errorf("the first page is %q, want Next and another page", got)
	} else if position, err := base64.RawURLEncoding.DecodeString(*page.NextCursor); err != nil || strings.Contains(string(position), "January") {
		t.Errorf("the cursor holds %s (%v), want no name of a cycle", position, err)
	}

	// The history tells that something changed, and names nothing from the project it left.
	named := func(token string) string {
		t.Helper()
		entries, _ := s.history(t, token, moving.ID, "limit=100")
		var changes []string
		for _, e := range entries {
			for _, c := range e.Changes {
				if c.Field == "cycles" || c.Field == "modules" {
					changes = append(changes, fmt.Sprintf("%s %s to %s", c.Field, jsonOf(c.Before), jsonOf(c.After)))
				}
			}
		}
		return strings.Join(changes, "\n")
	}
	first, second, module := reference(january.ID, "January"), reference(february.ID, "February"), reference(billing.ID, "Billing")
	shown := "cycles [" + second + "] to null\nmodules [" + module + "] to null\ncycles [" + first + "] to [" + second + "]\nmodules null to [" + module + "]\ncycles null to [" + first + "]"
	hidden := `cycles [{"isHidden":true}] to null
modules [{"isHidden":true}] to null
cycles [{"isHidden":true}] to [{"isHidden":true}]
modules null to [{"isHidden":true}]
cycles null to [{"isHidden":true}]`
	for token, want := range map[string]string{s.owner: shown, part: shown, outsider: hidden} {
		if got := named(token); got != want {
			t.Errorf("the history tells\n%s\nwant\n%s", got, want)
		}
	}
	// Nobody can tell to which project a deleted one belonged.
	s.dropCycle(t, s.owner, p, february.ID, 204, "")
	s.dropModule(t, s.owner, p, billing.ID, 204, "")
	for token, want := range map[string]string{s.owner: shown, outsider: hidden} {
		if got := named(token); got != want {
			t.Errorf("after the deletion the history tells\n%s\nwant\n%s", got, want)
		}
	}
}

func testUnmeasuredResults(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-sizes", "SIZE")
	p := s.project.ID
	plain := s.newItem(t, s.list.ID, "Plain", "")
	january := s.active(t, p, plain)
	february := s.newCycle(t, p, "February", "2027-02-01", "2027-02-28")
	s.closeCycle(t, s.owner, p, january, into(february), 200, "")
	sizes := s.scales(t)[2]
	s.chooseScale(t, p, sizes.ID)
	s.editItem(t, s.owner, s.readItem(t, s.owner, plain.ID), estimate(sizes.value(t, "L")), 200, "")
	bare := s.newItem(t, s.list.ID, "Bare", "")
	s.commit(t, s.owner, p, february, itemIDs(bare), 200, "")
	s.startCycle(t, s.owner, p, february.ID, 200, "")
	s.closeCycle(t, s.owner, p, february, "", 200, "")
	s.chooseScale(t, p, "")

	// A project that did not estimate then has no estimates, and sizes have no sum.
	s.requireTally(t, s.owner, p, january, "1 0 0 0")
	s.requireResults(t, s.owner, p, january, "Plain Pending/Unstarted/not_started [] transferred")
	s.requireTally(t, s.owner, p, february, "2 0 0 0, 1 without")
	s.requireScope(t, s.owner, p, february, "2; 0; 0")
	s.requireResults(t, s.owner, p, february, `Bare Pending/Unstarted/not_started "" []`, `Plain Pending/Unstarted/not_started "L" []`)
	if got := s.cycleReport(t, s.owner, p, february).ScaleName; got == nil || *got != "T-shirt sizes" {
		t.Errorf("the scale is %v, want the one of the closure", got)
	}
}

// testClosureRaces lets two changes of one cycle wait for the same workspace.
func testClosureRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "closure-races", "TWICE")
	p := s.project.ID
	s.allowParallel(t, s.owner, p, true, 200, "")
	for _, r := range []struct {
		name          string
		closed        bool
		first, second string
	}{
		{"two closures", false, "/close", "/close"},
		{"a closure and a transfer", false, "/close", "/transfer"},
		{"two transfers", true, "/transfer", "/transfer"},
	} {
		t.Run(r.name, func(t *testing.T) {
			item, done := s.newItem(t, s.list.ID, "Left", ""), s.newItem(t, s.list.ID, "Done", "")
			s.deliver(t, done, "Done")
			c, next, other := s.active(t, p, item, done), s.newCycle(t, p, "Next", "2027-02-01", "2027-02-28"), s.newCycle(t, p, "Other", "2027-03-01", "2027-03-31")
			if r.closed {
				s.closeCycle(t, s.owner, p, c, "", 200, "")
			}
			path := "projects/" + p + "/cycles/" + c.ID
			if got := s.race(t, [2]sent{{method: "POST", path: path + r.first, body: into(next)}, {method: "POST", path: path + r.second, body: into(next)}}); got != [2]int{200, 200} {
				t.Errorf("the changes answer %v, want 200 twice", got)
			}
			if got := a.state.CycleMemberships(t, item.ID); !slices.Equal(got, []string{"January open", "Next open"}) {
				t.Errorf("the memberships are %q, want one in each cycle", got)
			}
			s.requireResults(t, s.owner, p, c, "Done Done/Completed/completed []", "Left Pending/Unstarted/not_started [] transferred")
			// Two destinations are no repetition, so one of them loses.
			later := s.newItem(t, s.list.ID, "Later", "")
			c = s.active(t, p, later)
			path = "projects/" + p + "/cycles/" + c.ID + "/close"
			if got := s.race(t, [2]sent{{method: "POST", path: path, body: into(next)}, {method: "POST", path: path, body: into(other)}}); got != [2]int{200, 409} {
				t.Errorf("the closures answer %v, want one 200 and one 409", got)
			}
			if got := a.state.CycleMemberships(t, later.ID); !slices.Equal(got, []string{"January open", "Next open"}) {
				t.Errorf("the memberships are %q, want only the destination that won", got)
			}
		})
	}
	// An addition that waits behind the closure is too late.
	late := s.newItem(t, s.list.ID, "Too late", "")
	c := s.active(t, p)
	path := "projects/" + p + "/cycles/" + c.ID
	if got := s.race(t, [2]sent{{method: "POST", path: path + "/close"}, {method: "POST", path: path + "/items", body: `{"itemIds":["` + late.ID + `"]}`}}); got != [2]int{200, 409} {
		t.Errorf("the closure and the addition answer %v, want 200 and 409", got)
	}
	s.requireResults(t, s.owner, p, c)
}
