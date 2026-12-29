package migration_test

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"grindstone/tests/support"
)

// occurrence is what became of a date of a schedule, as one reader sees it.
type occurrence struct {
	ID, State string
	Scheduled plannedDate
	Item      *struct{ ID, Key, Title string }
	Failure   *struct {
		Reason string
		Fields []struct {
			Key, Name string
			IsMissing bool
		}
		HasHiddenFields bool
	}
	AttemptedAt time.Time
}

// String describes the occurrence as its local time, its state, its work item and its failure,
// such as "2026-03-01T09:00+00:00 failed VALUES_REFUSED labels severity(Severity) missing". A name
// in parentheses is that of a custom field.
func (o occurrence) String() string {
	text := o.Scheduled.LocalTime + o.Scheduled.UtcOffset + " " + o.State
	if o.Item != nil {
		text += " " + o.Item.Key + " " + o.Item.Title
	}
	if o.Failure == nil {
		return text
	}
	text += " " + o.Failure.Reason
	for _, f := range o.Failure.Fields {
		text += " " + f.Key
		if f.Name != "" {
			text += "(" + f.Name + ")"
		}
		if f.IsMissing {
			text += " missing"
		}
	}
	if o.Failure.HasHiddenFields {
		text += " and hidden ones"
	}
	return text
}

// dueDate is the date that testOccurrences lets pass, long before the first one of everyDay. An
// occurrence of it is written as onDue and its state.
const dueDate, onDue = "2026-03-01T09:00:00Z", "2026-03-01T09:00+00:00 "

// testOccurrences lets the dates of schedules pass. Its API looks for due ones only at its start,
// so each scenario decides when a worker finds them.
func testOccurrences(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"RECURRENCE_DISPATCH_INTERVAL=1h"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("restarts", func(t *testing.T) { testOccurrenceRestarts(t, a) })
	t.Run("a broken database", func(t *testing.T) { testBrokenOccurrences(t, a) })
	startServer(t, generousLimits...)
	t.Run("independent work items", func(t *testing.T) { testIndependentOccurrences(t, a) })
	t.Run("missed dates", func(t *testing.T) { testMissedOccurrences(t, a) })
	t.Run("schedules that stop", func(t *testing.T) { testStoppedOccurrences(t, a) })
	t.Run("failures", func(t *testing.T) { testFailedOccurrences(t, a) })
	t.Run("a project in the Trash", func(t *testing.T) { testTrashedOccurrences(t, a) })
	t.Run("retries", func(t *testing.T) { testOccurrenceRetries(t, a) })
	t.Run("who may see", func(t *testing.T) { testOccurrenceAccess(t, a) })
	t.Run("purges", func(t *testing.T) { testPurgedOccurrences(t, a) })
	t.Run("pages", func(t *testing.T) { testOccurrencePages(t, a) })
	t.Run("automation rules", func(t *testing.T) { testOccurrenceRules(t, a) })
}

// testOccurrenceRules lets a schedule create a work item where a rule waits for new ones.
func testOccurrenceRules(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "occurring-ruled", "RULED")
	h.newRule(t, "Greet", `"enabled":true`, acting(onCreation, "", remarkingOn("created")), handingOff())
	schedule, _ := h.recur(t, h.owner, h.list.ID, "Daily", everyDay+`,"values":{"title":"Daily"}`, 201, "")
	h.state.MakeOccurrenceDueAt(t, schedule.ID, dueDate)
	h.awaitOccurrences(t, schedule.ID, 1)
	item := h.requireOccurrences(t, h.owner, schedule.ID, onDue+"created RULED-1 Daily")[0].Item
	h.settle(t)
	h.requireThreads(t, h.owner, item.ID, "created")
}

// occurrences returns a page of what became of the dates of a schedule, and the cursor of the next
// one. query holds parameters, such as "limit=2".
func (s team) occurrences(t *testing.T, token, scheduleID, query string, status int, code string) ([]occurrence, string, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("recurring-work-items/"+scheduleID+"/occurrences?"+query), "", token, status, code)
	page := decoded[struct {
		Items      []occurrence
		NextCursor string
	}](t, b)
	return page.Items, page.NextCursor, b
}

// requireOccurrences requires what became of the dates of a schedule, the latest first, as
// occurrence writes them, and returns it.
func (s team) requireOccurrences(t *testing.T, token, scheduleID string, want ...string) []occurrence {
	t.Helper()
	found, _, _ := s.occurrences(t, token, scheduleID, "limit=100", 200, "")
	got := []string{}
	for _, o := range found {
		got = append(got, o.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Fatalf("the occurrences are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	return found
}

// awaitOccurrences waits until a worker went through n dates of a schedule.
func (s team) awaitOccurrences(t *testing.T, scheduleID string, n int) {
	t.Helper()
	support.Poll(t, 30*time.Second, strconv.Itoa(n)+" occurrences", func() bool {
		found, _, _ := s.occurrences(t, s.owner, scheduleID, "limit=100", 200, "")
		return len(found) >= n
	})
}

// awaitWorker waits until a worker went on with everything that is due now: it takes the dates in
// their order, and that of the new schedule is the latest.
func (s workplace) awaitWorker(t *testing.T, name string) {
	t.Helper()
	list := s.team.list(t, s.project, name, "")
	mark := s.repeat(t, list.ID, name)
	s.state.MakeOccurrenceDue(t, mark.ID)
	s.awaitOccurrences(t, mark.ID, 1)
}

// pass lets dueDate of the schedule pass and waits for what becomes of it.
func (s team) pass(t *testing.T, scheduleID string) {
	t.Helper()
	before, _, _ := s.occurrences(t, s.owner, scheduleID, "limit=100", 200, "")
	s.state.MakeOccurrenceDueAt(t, scheduleID, dueDate)
	s.awaitOccurrences(t, scheduleID, len(before)+1)
}

// retry tries a failed occurrence again as the owner of token.
func (s team) retry(t *testing.T, token, scheduleID, id string, status int, code string) (occurrence, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("recurring-work-items/"+scheduleID+"/occurrences/"+id+"/retry"), "", token, status, code)
	return decoded[occurrence](t, b), b
}

// sourceSchedule is where a work item came from.
type sourceSchedule struct{ ID, Name, LocalTime, UtcOffset string }

func (s team) sourceSchedule(t *testing.T, token, itemID string) *sourceSchedule {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", token, 200, "")
	return decoded[struct{ SourceSchedule *sourceSchedule }](t, b).SourceSchedule
}

func (s team) requireSourceSchedule(t *testing.T, token, itemID string, want sourceSchedule) {
	t.Helper()
	if got := s.sourceSchedule(t, token, itemID); got == nil || *got != want {
		t.Errorf("the work item came from %+v, want %+v", got, want)
	}
}

// testOccurrenceRestarts ends a server before and after it creates a work item, lets two others
// compete for the date, and repeats its delivery.
func testOccurrenceRestarts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-restarts", "RST")
	daily := s.repeat(t, s.list.ID, "Daily")
	s.state.MakeOccurrenceDueAt(t, daily.ID, dueDate)
	release := s.state.HoldRow(t, "workspaces", s.w.ID)
	_, _, process, stop := startProcess(t, "", generousLimits...)
	s.state.AwaitBlocked(t, 1)
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	stop()
	release()
	s.requireOccurrences(t, s.owner, daily.ID)
	if left := s.foundItems(t, s.owner, ""); len(left) != 0 {
		t.Errorf("the interrupted attempt left %+v, want nothing", left)
	}

	release = s.state.HoldRow(t, "workspaces", s.w.ID)
	_, _, first, stopFirst := startProcess(t, "", generousLimits...)
	_, _, stopSecond := startServer(t, generousLimits...)
	s.state.AwaitBlocked(t, 2)
	release()
	s.awaitOccurrences(t, daily.ID, 1)
	if err := first.Kill(); err != nil {
		t.Fatal(err)
	}
	stopFirst()
	requireOnce := func(when string) {
		t.Helper()
		found := s.requireOccurrences(t, s.owner, daily.ID, onDue+"created RST-1 Daily")
		if items := s.foundItems(t, s.owner, ""); len(items) != 1 || items[0].ID != found[0].Item.ID {
			t.Errorf("%s there are the work items %+v, want that of the occurrence alone", when, items)
		}
		s.requireHistoryKinds(t, found[0].Item.ID, "created_by_schedule")
		requireNext(t, s.readRecurring(t, s.owner, daily.ID, 200, ""), "2040-01-01T09:00+00:00 2040-01-01T09:00Z")
	}
	requireOnce("after the race")

	s.state.MakeOccurrenceDueAt(t, daily.ID, dueDate)
	_, _, stopThird := startServer(t, generousLimits...)
	support.Poll(t, 30*time.Second, "the date after the repeated one", func() bool {
		return s.readRecurring(t, s.owner, daily.ID, 200, "").Next.LocalTime == "2040-01-01T09:00"
	})
	stopSecond()
	stopThird()
	requireOnce("after the repeated delivery")
	if next := s.newItem(t, s.list.ID, "Next", ""); next.Key != "RST-2" {
		t.Errorf("the next key is %s, want RST-2", next.Key)
	}
}

// testBrokenOccurrences has the database refuse the last record of a creation. That is no
// failure of the schedule: nothing is left, and the date stays due.
func testBrokenOccurrences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-broken", "BRK")
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"Old","color":"#0091ff"}`, 201, "")
	daily := s.repeat(t, s.list.ID, "Daily")
	refused, _ := s.recur(t, s.owner, s.list.ID, "Refused", everyDay+`,"values":{"title":"Refused","labelIds":["`+label.ID+`"]}`, 201, "")
	s.unlabel(t, s.owner, s.project.ID, label.ID, 204, "")
	repair := s.state.FailRows(t, "INSERT", "work_item_schedules")
	s.state.MakeOccurrenceDueAt(t, daily.ID, dueDate)
	s.state.MakeOccurrenceDue(t, refused.ID)
	_, _, stop := startServer(t, generousLimits...)
	// It comes after the other one, which does not hold it up.
	s.awaitOccurrences(t, refused.ID, 1)
	s.requireOccurrences(t, s.owner, daily.ID)
	requireNext(t, s.readRecurring(t, s.owner, daily.ID, 200, ""), "2026-03-01T09:00+00:00 2026-03-01T09:00Z")
	if left := s.foundItems(t, s.owner, ""); len(left) != 0 {
		t.Errorf("the broken attempt left %+v, want nothing", left)
	}
	repair()
	s.awaitOccurrences(t, daily.ID, 1)
	stop()
	s.requireOccurrences(t, s.owner, daily.ID, onDue+"created BRK-1 Daily")
}

// testIndependentOccurrences finishes the work item of a date and changes the schedule. Neither
// has a part in what the next date brings.
func testIndependentOccurrences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-alone", "IND")
	w, edge := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, w, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
	ada, adaToken := s.member(t, "occurring-ada", s.roles(t)["Admin"])
	bug := s.choices(t, typeCatalog)[1]
	made, _ := s.recur(t, adaToken, s.list.ID, "Servers", calendar(`"pattern":"daily"`, "2040-01-01", "09:00", "Asia/Jakarta")+
		`,"values":{"title":"Check","typeId":"`+bug.ID+`","description":"Steps",`+assignment(s.w.OwnerID, s.w.OwnerID)+`}`, 201, "")
	s.state.MakeOccurrenceDueAt(t, made.ID, dueDate)
	s.awaitOccurrences(t, made.ID, 1)
	const first = "2026-03-01T16:00+07:00 created IND-1 Check"
	item := s.readItem(t, s.owner, s.requireOccurrences(t, s.owner, made.ID, first)[0].Item.ID)
	if item.Title != "Check" || *item.TypeID != bug.ID || *item.Description != "Steps" || item.people() != "occurring-alone*" || item.StatusID != w.status(t, "Pending") ||
		item.ListID != s.list.ID || *item.CreatedBy != (person{ada, "occurring-ada"}) {
		t.Errorf("created %+v, want the values of the schedule in Pending, by its responsible person", item)
	}
	s.requireSourceSchedule(t, s.owner, item.ID, sourceSchedule{made.ID, "Servers", "2026-03-01T16:00", "+07:00"})
	if got := s.readRecurring(t, s.owner, made.ID, 200, ""); !got.UpdatedAt.Equal(made.UpdatedAt) {
		t.Errorf("the schedule changed at %v, want %v as before", got.UpdatedAt, made.UpdatedAt)
	}
	// Whoever is assigned hears of it as of any new work item.
	s.settle(t)
	s.requireInbox(t, s.owner, "all", "assigned_item by occurring-ada on IND-1: created_by_schedule assignees")

	item, _ = s.submit(t, s.owner, item, edge, "", 200, "")
	history, _ := s.history(t, s.owner, item.ID, "limit=100")
	s.replanRecurring(t, s.owner, made, `"name":"Machines","timeZone":"UTC","values":{"title":"Look"}`, 200, "")
	s.state.MakeOccurrenceDueAt(t, made.ID, "2026-03-02T09:00:00Z")
	s.awaitOccurrences(t, made.ID, 2)
	next := s.requireOccurrences(t, s.owner, made.ID, "2026-03-02T09:00+00:00 created IND-2 Look", first)[0].Item
	if got := s.readItem(t, s.owner, next.ID); got.StatusID != w.status(t, "Pending") || *got.CreatedBy != (person{s.w.OwnerID, "occurring-alone"}) {
		t.Errorf("the next one is %+v, want it in Pending by who changed the schedule", got)
	}
	s.requireHistoryKinds(t, next.ID, "created_by_schedule")
	if got := s.readItem(t, s.owner, item.ID); !reflect.DeepEqual(got, item) {
		t.Errorf("the finished one became %+v, want %+v", got, item)
	}
	if got, _ := s.history(t, s.owner, item.ID, "limit=100"); !reflect.DeepEqual(got, history) || len(got) != 2 {
		t.Errorf("the history of the finished one became %+v, want %+v", got, history)
	}
	s.requireSourceSchedule(t, s.owner, item.ID, sourceSchedule{made.ID, "Servers", "2026-03-01T16:00", "+07:00"})
	// Who does not manage it reads the name alone, and so does everybody once it is deleted.
	_, guest := s.member(t, "occurring-guest", s.roles(t)["Guest"])
	s.requireSourceSchedule(t, guest, item.ID, sourceSchedule{"", "Servers", "2026-03-01T16:00", "+07:00"})
	s.dropRecurring(t, s.owner, made.ID, 204, "")
	s.requireSourceSchedule(t, s.owner, item.ID, sourceSchedule{"", "Servers", "2026-03-01T16:00", "+07:00"})
	if plain := s.newItem(t, s.list.ID, "Plain", ""); s.sourceSchedule(t, s.owner, plain.ID) != nil {
		t.Error("an ordinary work item came from a schedule")
	}
}

// testMissedOccurrences starts a worker after several dates have passed.
func testMissedOccurrences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-late", "LATE")
	yearly, _ := s.recur(t, s.owner, s.list.ID, "Yearly", calendar(`"pattern":"custom","interval":12,"unit":"month","day":1`, "2020-01-01", "09:00", "Europe/Berlin")+`,"values":{"title":"Report"}`, 201, "")
	s.state.MakeOccurrenceDueAt(t, yearly.ID, "2023-01-01T08:00:00Z")
	support.Poll(t, 30*time.Second, "the next date", func() bool {
		return s.readRecurring(t, s.owner, yearly.ID, 200, "").Next.At.After(time.Now())
	})
	found, _, _ := s.occurrences(t, s.owner, yearly.ID, "limit=100", 200, "")
	// Each later year of the test adds one before these.
	if len(found) < 4 {
		t.Fatalf("found %v, want one for each year since 2023", found)
	}
	got := []string{}
	for _, o := range found[len(found)-4:] {
		got = append(got, o.String())
	}
	want := []string{"2026-01-01T09:00+01:00 created LATE-4 Report", "2025-01-01T09:00+01:00 created LATE-3 Report", "2024-01-01T09:00+01:00 created LATE-2 Report", "2023-01-01T09:00+01:00 created LATE-1 Report"}
	if !slices.Equal(got, want) {
		t.Errorf("the first occurrences are %q, want %q", got, want)
	}
}

// testStoppedOccurrences pauses, deletes and ends schedules.
func testStoppedOccurrences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-stopped", "STOP")
	late := s.repeat(t, s.list.ID, "Late")
	paused, _ := s.halt(t, s.owner, "pause", s.repeat(t, s.list.ID, "Paused"), 200, "")
	s.state.MakeOccurrenceDueAt(t, paused.ID, dueDate)
	// A change that waits in front of the worker counts, and the date is left out.
	for _, change := range []sent{
		{"POST", "recurring-work-items/" + late.ID + "/pause", `{"updatedAt":"` + written(late.UpdatedAt) + `"}`},
		{"DELETE", "recurring-work-items/" + s.repeat(t, s.list.ID, "Gone").ID, ""},
	} {
		id := strings.Split(change.path, "/")[1]
		release := s.state.HoldRow(t, "workspaces", s.w.ID)
		var changing sync.WaitGroup
		changing.Go(func() {
			if _, _, err := sendHTTP(t.Context(), s.base, change.method, s.path(change.path), change.body, s.owner); err != nil {
				t.Error(err)
			}
		})
		s.state.AwaitBlocked(t, 1)
		s.state.MakeOccurrenceDueAt(t, id, dueDate)
		s.state.AwaitBlocked(t, 2)
		release()
		changing.Wait()
		// The worker looks once more, and would be in the way of the next change.
		s.awaitWorker(t, "Mark after "+change.method)
	}
	s.requireOccurrences(t, s.owner, late.ID)
	s.requireOccurrences(t, s.owner, paused.ID)
	if items := s.foundItems(t, s.owner, ""); len(items) != 2 || !strings.HasPrefix(items[0].Title, "Mark") || !strings.HasPrefix(items[1].Title, "Mark") {
		t.Errorf("there are the work items %+v, want the two marks alone", items)
	}

	// After its last date a schedule has no other.
	ending, _ := s.recur(t, s.owner, s.list.ID, "Ending", everyDay+`,"endDate":"2040-01-01","values":{"title":"Ending"}`, 201, "")
	s.state.MakeOccurrenceDueAt(t, ending.ID, dueDate)
	s.awaitOccurrences(t, ending.ID, 1)
	s.state.MakeOccurrenceLast(t, ending.ID, "2026-03-02T09:00:00Z")
	s.awaitOccurrences(t, ending.ID, 2)
	s.awaitWorker(t, "End")
	s.requireOccurrences(t, s.owner, ending.ID, "2026-03-02T09:00+00:00 created STOP-4 Ending", onDue+"created STOP-3 Ending")
	if got := s.readRecurring(t, s.owner, ending.ID, 200, ""); got.Next != nil || got.IsPaused {
		t.Errorf("the ended schedule is %+v, want no next date and no pause", got)
	}
}

// testFailedOccurrences breaks what a schedule needs, reads why it failed, repairs it and tries
// again. Neither the failure nor the repair takes a key.
func testFailedOccurrences(t *testing.T, a identityAdmin) {
	// broken is a schedule of planner, whose values breaking needs.
	type broken struct {
		workplace
		plannerID, planner string
		schedule           recurringItem
		deletion           string
	}
	plan := func(t *testing.T, b *broken, values string) {
		t.Helper()
		b.schedule, _ = b.recur(t, b.planner, b.list.ID, "Routine", everyDay+`,"values":{"title":"Routine"`+values+`}`, 201, "")
	}
	resave := func(t *testing.T, b *broken) {
		t.Helper()
		now := b.readRecurring(t, b.owner, b.schedule.ID, 200, "")
		b.replanRecurring(t, b.owner, now, `"values":{"title":"Routine"}`, 200, "")
	}
	tests := map[string]struct {
		// breaks plans the schedule and takes away what it needs.
		breaks func(t *testing.T, b *broken)
		want   string
		repair func(t *testing.T, b *broken)
	}{
		"a deleted account": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			apiHTTP(t, b.base, "DELETE", "users/"+b.plannerID, "", b.token, 204, "")
		}, "RESPONSIBLE_DELETED", resave},
		"a lost membership": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			apiHTTP(t, b.base, "DELETE", b.path("members/"+b.plannerID), "", b.owner, 204, "")
		}, "RESPONSIBLE_NOT_MEMBER", resave},
		"a lost identity": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			b.state.SetIdentityEnabled(t, b.plannerID, "staff", false)
		}, "RESPONSIBLE_NOT_MEMBER", func(t *testing.T, b *broken) { b.state.SetIdentityEnabled(t, b.plannerID, "staff", true) }},
		"a lost right to plan": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			roles := b.roles(t)
			b.replace(t, b.owner, b.w.ID, b.plannerID, []workspaceRole{roles["Member"]}, []workspaceRole{roles["Admin"]}, 200, "")
		}, "PERMISSION_LOST", func(t *testing.T, b *broken) {
			roles := b.roles(t)
			b.replace(t, b.owner, b.w.ID, b.plannerID, []workspaceRole{roles["Admin"]}, []workspaceRole{roles["Member"]}, 200, "")
		}},
		"a lost right to create": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			manager := b.role(t, "Manager", all("folder.view", "work_item.view", "recurring_work_item.manage")...)
			b.replace(t, b.owner, b.w.ID, b.plannerID, []workspaceRole{manager}, []workspaceRole{b.roles(t)["Admin"]}, 200, "")
		}, "PERMISSION_LOST", resave},
		"a lost right to a value": {func(t *testing.T, b *broken) {
			plan(t, b, `,"description":"Steps"`)
			narrow := b.role(t, "Narrow", append(all("folder.view", "work_item.view", "work_item.create", "recurring_work_item.manage"), grant("view_field", "ALL", ""))...)
			b.replace(t, b.owner, b.w.ID, b.plannerID, []workspaceRole{narrow}, []workspaceRole{b.roles(t)["Admin"]}, 200, "")
		}, "PERMISSION_LOST", resave},
		"a list in the Trash": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			b.deletion = b.discard(t, b.owner, "list", b.list.ID)
		}, "LIST_UNAVAILABLE", func(t *testing.T, b *broken) {
			b.restore(t, b.owner, b.deletion, "", 204, "")
		}},
		"an archived project": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			b.archive(t, b.owner, b.refreshed(t, b.project), true, 200, "")
		}, "PROJECT_ARCHIVED", func(t *testing.T, b *broken) {
			b.archive(t, b.owner, b.refreshed(t, b.project), false, 200, "")
		}},
		"a removed workflow": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			b.patch(t, b.owner, b.refreshed(t, b.project), selects(""), 200, "")
		}, "LIST_WITHOUT_WORKFLOW", func(t *testing.T, b *broken) {
			b.patch(t, b.owner, b.refreshed(t, b.project), selects(b.flow.ID), 200, "")
		}},
		"a changed workflow": {func(t *testing.T, b *broken) {
			plan(t, b, `,"statusId":"`+b.flow.status(t, "Pending")+`"`)
			b.patch(t, b.owner, b.refreshed(t, b.project), selects(b.delivery(t, "Later").ID), 200, "")
		}, "VALUES_REFUSED status", resave},
		"a type that is gone": {func(t *testing.T, b *broken) {
			types := b.choices(t, typeCatalog)
			plan(t, b, `,"typeId":"`+types[1].ID+`"`)
			b.restrictTypes(t, b.owner, b.project.ID, b.refreshed(t, b.project).UpdatedAt, []string{types[0].ID}, 200, "")
		}, "VALUES_REFUSED type", resave},
		"a label and a person who are gone": {func(t *testing.T, b *broken) {
			old, _ := b.label(t, b.owner, b.project.ID, `{"name":"Old","color":"#0091ff"}`, 201, "")
			bob, _ := b.member(t, b.w.Name+"-bob", b.roles(t)["Member"])
			plan(t, b, `,"labelIds":["`+old.ID+`"],"assignees":["`+bob+`"]`)
			b.unlabel(t, b.owner, b.project.ID, old.ID, 204, "")
			apiHTTP(t, b.base, "DELETE", b.path("members/"+bob), "", b.owner, 204, "")
		}, "VALUES_REFUSED labels assignees", resave},
		"an option that is gone": {func(t *testing.T, b *broken) {
			size := b.field(t, "size", "Size", "select", `{"options":[{"name":"Small","color":"#0091ff"},{"name":"Large","color":"#e5484d"}]}`)
			b.enable(t, "projects/"+b.project.ID, activation(size, true, false, ""))
			plan(t, b, `,"customFields":{"size":"`+size.option(t, "Large")+`"}`)
			b.redefine(t, b.owner, size, `"config":{"options":[{"id":"`+size.option(t, "Small")+`","name":"Small","color":"#0091ff"}]}`, 200, "")
		}, "VALUES_REFUSED size(Size)", resave},
		"a field that is gone": {func(t *testing.T, b *broken) {
			gone := b.field(t, "gone", "Gone", "text", "")
			b.enable(t, "projects/"+b.project.ID, activation(gone, true, false, ""))
			plan(t, b, `,"customFields":{"gone":"Text"}`)
			b.enable(t, "projects/"+b.project.ID)
			b.undefine(t, b.owner, gone.ID, 204, "")
		}, "VALUES_REFUSED gone", resave},
		"a new required field": {func(t *testing.T, b *broken) {
			plan(t, b, "")
			b.enable(t, "projects/"+b.project.ID, activation(b.field(t, "severity", "Severity", "text", ""), true, true, ""))
		}, "VALUES_REFUSED severity(Severity) missing", func(t *testing.T, b *broken) {
			now := b.readRecurring(t, b.owner, b.schedule.ID, 200, "")
			b.replanRecurring(t, b.owner, now, `"values":{"title":"Routine","customFields":{"severity":"High"}}`, 200, "")
		}},
	}
	n := 0
	for name, tt := range tests {
		n++
		slug := "occurring-failed-" + strconv.Itoa(n)
		t.Run(name, func(t *testing.T) {
			b := &broken{workplace: a.newWorkplace(t, slug, "FAIL")}
			b.plannerID, b.planner = b.member(t, slug+"-planner", b.roles(t)["Admin"])
			tt.breaks(t, b)
			b.pass(t, b.schedule.ID)
			failed := b.requireOccurrences(t, b.owner, b.schedule.ID, onDue+"failed "+tt.want)[0]
			requireNext(t, b.readRecurring(t, b.owner, b.schedule.ID, 200, ""), "2040-01-01T09:00+00:00 2040-01-01T09:00Z")
			if again, _ := b.retry(t, b.owner, b.schedule.ID, failed.ID, 200, ""); again.String() != failed.String() || again.ID != failed.ID || !again.AttemptedAt.After(failed.AttemptedAt) {
				t.Errorf("before the repair a retry answers %+v, want the same failure later", again)
			}
			tt.repair(t, b)
			if items := b.foundItems(t, b.owner, ""); len(items) != 0 {
				t.Errorf("the failure left %+v, want nothing", items)
			}
			before := b.readRecurring(t, b.owner, b.schedule.ID, 200, "")
			made, _ := b.retry(t, b.owner, b.schedule.ID, failed.ID, 200, "")
			if made.String() != onDue+"created FAIL-1 Routine" || made.ID != failed.ID {
				t.Fatalf("after the repair a retry answers %s, want FAIL-1", made)
			}
			b.requireOccurrences(t, b.owner, b.schedule.ID, onDue+"created FAIL-1 Routine")
			b.requireHistoryKinds(t, made.Item.ID, "created_by_schedule")
			if creator := b.readItem(t, b.owner, made.Item.ID).CreatedBy; !reflect.DeepEqual(creator, before.Responsible) {
				t.Errorf("created by %+v, want the responsible %+v", creator, before.Responsible)
			}
			// Only the failure is gone from the schedule.
			want := before
			want.FailedOccurrences = 0
			if after := b.readRecurring(t, b.owner, b.schedule.ID, 200, ""); before.FailedOccurrences != 1 || !reflect.DeepEqual(after, want) {
				t.Errorf("the retry changed the schedule from %+v to %+v, want %+v", before, after, want)
			}
		})
	}
}

// testTrashedOccurrences lets a date pass while the project is in the Trash with its schedules.
func testTrashedOccurrences(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "occurring-trashed", "BIN"), a.newWorkplace(t, "occurring-kept", "KEPT")
	i := s.repeat(t, s.list.ID, "Daily")
	deletion := s.discard(t, s.owner, "project", s.project.ID)
	s.state.MakeOccurrenceDueAt(t, i.ID, dueDate)
	other.awaitWorker(t, "Mark")
	s.occurrences(t, s.owner, i.ID, "", 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	failed := s.requireOccurrences(t, s.owner, i.ID, onDue+"failed LIST_UNAVAILABLE")[0]
	if made, _ := s.retry(t, s.owner, i.ID, failed.ID, 200, ""); made.String() != onDue+"created BIN-1 Daily" {
		t.Errorf("after the restoration a retry answers %s, want BIN-1", made)
	}
}

// failing returns a schedule with a failed occurrence in the list, which lost its label.
func (s workplace) failing(t *testing.T, name string) (recurringItem, occurrence) {
	t.Helper()
	old, _ := s.label(t, s.owner, s.project.ID, `{"name":"Old","color":"#0091ff"}`, 201, "")
	i, _ := s.recur(t, s.owner, s.list.ID, name, everyDay+`,"values":{"title":"`+name+`","labelIds":["`+old.ID+`"]}`, 201, "")
	s.unlabel(t, s.owner, s.project.ID, old.ID, 204, "")
	s.pass(t, i.ID)
	return i, s.requireOccurrences(t, s.owner, i.ID, onDue+"failed VALUES_REFUSED labels")[0]
}

// testOccurrenceRetries has two people retry at once, and somebody retry what needs none.
func testOccurrenceRetries(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-again", "AGAIN")
	i, failed := s.failing(t, "Backups")
	if got := s.readRecurring(t, s.owner, i.ID, 200, "").FailedOccurrences; got != 1 {
		t.Errorf("the schedule counts %d failed dates, want 1", got)
	}
	seen := a.audited(t)
	paused, _ := s.halt(t, s.owner, "pause", i, 200, "")
	s.retry(t, s.owner, i.ID, failed.ID, 409, "RECURRING_WORK_ITEM_PAUSED")
	s.replanRecurring(t, s.owner, paused, `"values":{"title":"Backups"}`, 200, "")
	i, _ = s.halt(t, s.owner, "resume", s.readRecurring(t, s.owner, i.ID, 200, ""), 200, "")

	// The second one finds the work item of the first.
	for range 2 {
		if made, _ := s.retry(t, s.owner, strings.ToUpper(i.ID), strings.ToUpper(failed.ID), 200, ""); made.String() != onDue+"created AGAIN-1 Backups" {
			t.Errorf("a retry answers %s, want AGAIN-1", made)
		}
	}
	if got := s.readRecurring(t, s.owner, i.ID, 200, "").FailedOccurrences; got != 0 {
		t.Errorf("the schedule counts %d failed dates after the retry, want 0", got)
	}
	event := func(result, outcome string) string {
		return result + " " + s.w.ID + " {" + outcome + `"schedule_id": "` + i.ID + `", "occurrence_id": "` + failed.ID + `"}`
	}
	requireAudit(t, a, seen, "recurring_work_item.retry", event("failure RECURRING_WORK_ITEM_PAUSED", ""), event("success", `"outcome": "created", `), event("success", ""))
	s.retry(t, s.owner, i.ID, unknownID, 404, "NOT_FOUND")
	s.retry(t, s.owner, unknownID, failed.ID, 404, "NOT_FOUND")
	s.retry(t, s.owner, s.repeat(t, s.list.ID, "Other").ID, failed.ID, 404, "NOT_FOUND")

	other, second := s.failing(t, "Twice")
	s.replanRecurring(t, s.owner, other, `"values":{"title":"Twice"}`, 200, "")
	path := "recurring-work-items/" + other.ID + "/occurrences/" + second.ID + "/retry"
	if got := s.race(t, [2]sent{{"POST", path, ""}, {"POST", path, ""}}); got != [2]int{200, 200} {
		t.Errorf("two retries at once answer %v, want 200 twice", got)
	}
	found := s.requireOccurrences(t, s.owner, other.ID, onDue+"created AGAIN-2 Twice")
	s.requireHistoryKinds(t, found[0].Item.ID, "created_by_schedule")
	if items := s.foundItems(t, s.owner, ""); len(items) != 2 {
		t.Errorf("there are %d work items, want 2", len(items))
	}
}

// testOccurrenceAccess shows outcomes to people who may see less than the owner.
func testOccurrenceAccess(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "occurring-access", "SEEN"), a.newTeam(t, "occurring-elsewhere")
	salary := s.field(t, "salary", "Salary", "number", "")
	gone := s.field(t, "bonus", "Bonus", "text", "")
	place := "projects/" + s.project.ID
	s.enable(t, place, activation(salary, true, false, ""), activation(gone, true, false, ""))
	made, _ := s.recur(t, s.owner, s.list.ID, "Hiring", everyDay+`,"values":{"title":"Hire quietly","description":"Quiet","customFields":{"salary":"9"}}`, 201, "")
	s.state.MakeOccurrenceDueAt(t, made.ID, dueDate)
	s.awaitOccurrences(t, made.ID, 1)
	// The next work item cannot have either value, and one field is not even there.
	s.replanRecurring(t, s.owner, made, `"values":{"title":"Hire quietly","customFields":{"salary":"9","bonus":"Much"}}`, 200, "")
	s.enable(t, place)
	s.undefine(t, s.owner, gone.ID, 204, "")
	s.state.MakeOccurrenceDueAt(t, made.ID, "2026-03-02T09:00:00Z")
	s.awaitOccurrences(t, made.ID, 2)
	const created, failed = onDue + "created", "2026-03-02T09:00+00:00 failed VALUES_REFUSED"
	found := s.requireOccurrences(t, s.owner, made.ID, failed+" bonus salary(Salary)", created+" SEEN-1 Hire quietly")

	manage := all("folder.view", "recurring_work_item.manage")
	_, viewer := s.member(t, "occurring-viewer", s.role(t, "Viewer", append(slices.Clone(manage), grant("view", "ALL", ""), grant("view_field", "ALL", "salary"))...))
	s.requireOccurrences(t, viewer, made.ID, failed+" salary(Salary) and hidden ones", created+" SEEN-1 Hire quietly")
	_, blind := s.member(t, "occurring-blind", s.role(t, "Blind", manage...))
	s.requireOccurrences(t, blind, made.ID, failed+" and hidden ones", created)
	_, answer := s.retry(t, blind, made.ID, found[0].ID, 200, "")
	_, _, page := s.occurrences(t, blind, made.ID, "", 200, "")
	for _, hidden := range []string{"salary", "Salary", "bonus", "SEEN-", "quietly", found[1].Item.ID} {
		if strings.Contains(string(answer)+string(page), hidden) {
			t.Errorf("a planner without a view reads %s and %s, want no trace of %q", answer, page, hidden)
		}
	}

	_, member := s.member(t, "occurring-member", s.roles(t)["Member"])
	_, outsider := s.member(t, "occurring-outsider")
	for token, refused := range map[string]struct {
		status int
		code   string
	}{member: {403, "AUTH_FORBIDDEN"}, outsider: {404, "NOT_FOUND"}, other.owner: {404, "NOT_FOUND"}} {
		s.occurrences(t, token, made.ID, "", refused.status, refused.code)
		s.retry(t, token, made.ID, found[0].ID, refused.status, refused.code)
	}
	if again := s.requireOccurrences(t, s.owner, made.ID, failed+" bonus salary(Salary)", created+" SEEN-1 Hire quietly"); !again[0].AttemptedAt.After(found[0].AttemptedAt) {
		t.Error("the retry of the planner without a view was no attempt")
	}
}

// testPurgedOccurrences deletes the work item of an occurrence, and then the list with the
// schedule.
func testPurgedOccurrences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-purged", "GONE")
	i := s.repeat(t, s.list.ID, "Daily")
	s.pass(t, i.ID)
	made := s.requireOccurrences(t, s.owner, i.ID, onDue+"created GONE-1 Daily")[0]
	deletion := s.discard(t, s.owner, "work_item", made.Item.ID)
	s.requireOccurrences(t, s.owner, i.ID, onDue+"created")
	s.purge(t, s.owner, deletion, 204, "")
	s.requireOccurrences(t, s.owner, i.ID, onDue+"created")
	// There was a work item, so nobody gets another one.
	if again, _ := s.retry(t, s.owner, i.ID, made.ID, 200, ""); again.String() != onDue+"created" {
		t.Errorf("a retry answers %s, want the occurrence as it was", again)
	}
	s.state.MakeOccurrenceDueAt(t, i.ID, "2026-03-02T09:00:00Z")
	s.awaitOccurrences(t, i.ID, 2)
	s.purge(t, s.owner, s.discard(t, s.owner, "list", s.list.ID), 204, "")
	s.occurrences(t, s.owner, i.ID, "", 404, "NOT_FOUND")
}

func testOccurrencePages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "occurring-paged", "PAGE")
	i, other := s.repeat(t, s.list.ID, "Daily"), s.repeat(t, s.list.ID, "Other")
	for n, at := range []string{"2026-03-01T09:00:00Z", "2026-03-02T09:00:00Z", "2026-03-03T09:00:00Z"} {
		s.state.MakeOccurrenceDueAt(t, i.ID, at)
		s.awaitOccurrences(t, i.ID, n+1)
	}
	first, cursor, _ := s.occurrences(t, s.owner, i.ID, "limit=2", 200, "")
	rest, end, _ := s.occurrences(t, s.owner, i.ID, "limit=2&cursor="+cursor, 200, "")
	got := []string{}
	for _, o := range append(first, rest...) {
		got = append(got, o.Item.Key)
	}
	if len(first) != 2 || end != "" || !slices.Equal(got, []string{"PAGE-3", "PAGE-2", "PAGE-1"}) {
		t.Errorf("the pages hold %q, the first %d of them, want PAGE-3 and PAGE-2, then PAGE-1", got, len(first))
	}
	_, _, b := s.occurrences(t, s.owner, other.ID, "cursor="+cursor, 400, "VALIDATION_FAILED")
	requireField(t, b, "cursor")
}
