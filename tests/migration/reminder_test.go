package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// testReminders sets reminders through a server that looks for due ones only at its start, so
// each scenario decides when they arrive.
func testReminders(t *testing.T) {
	addr, _, stop := startServer(t, append([]string{"REMINDER_DISPATCH_INTERVAL=1h", "LOG_LEVEL=debug"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("times", func(t *testing.T) { testReminderTimes(t, a) })
	t.Run("list and change", func(t *testing.T) { testReminderChanges(t, a) })
	t.Run("sources", func(t *testing.T) { testReminderSources(t, a) })
	t.Run("restart", func(t *testing.T) { testReminderRestart(t, a) })
	_, _, stopWorker := startServer(t, append([]string{"LOG_LEVEL=debug"}, generousLimits...)...)
	t.Run("delivery", func(t *testing.T) { testReminderDelivery(t, a) })
	t.Run("races", func(t *testing.T) { testReminderRaces(t, a) })
	t.Run("access", func(t *testing.T) { testReminderAccess(t, a) })
	t.Run("privacy", func(t *testing.T) { testReminderPrivacy(t, a) })
	for _, logs := range []string{stop(), stopWorker()} {
		if strings.Contains(logs, privateNote) {
			t.Error("a server logged the note of a reminder")
		}
	}
}

// privateNote is in every note that no log may have.
const privateNote = "between us"

type reminder struct {
	ID, Note, LocalTime, TimeZone string
	RemindAt, CreatedAt           time.Time
	Source                        *struct {
		Kind        string
		IsAvailable bool
		Item        *struct{ ID, Key, Title string }
		Page        *struct{ ID, Title string }
		Comment     *struct{ ID, ThreadID, Excerpt string }
	}
}

// String describes the reminder as its note, its local time and what it is about.
func (r reminder) String() string {
	text := fmt.Sprintf("%q at %s %s", r.Note, r.LocalTime, r.TimeZone)
	if r.Source == nil {
		return text
	}
	text += " about a " + r.Source.Kind
	if !r.Source.IsAvailable {
		text += " out of reach"
	}
	if r.Source.Item != nil {
		text += " " + r.Source.Item.Key + " " + r.Source.Item.Title
	}
	if r.Source.Page != nil {
		text += " " + r.Source.Page.Title
	}
	if r.Source.Comment != nil {
		text += fmt.Sprintf(" %q", r.Source.Comment.Excerpt)
	}
	return text
}

// remind asks for a reminder of the owner of token with the members of body.
func (s team) remind(t *testing.T, token, body string, status int, code string) (reminder, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("reminders"), "{"+body+"}", token, status, code)
	return decoded[reminder](t, b), b
}

func (s team) reschedule(t *testing.T, token, id, body string, status int, code string) (reminder, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("reminders/"+id), "{"+body+"}", token, status, code)
	return decoded[reminder](t, b), b
}

func (s team) forget(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("reminders/"+id), "", token, status, code)
}

// requireReminders requires the reminders that wait for the owner of token, as reminder.String
// writes them.
func (s team) requireReminders(t *testing.T, token string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("reminders"), "", token, 200, "")
	got := []string{}
	for _, r := range decoded[struct{ Items []reminder }](t, b).Items {
		got = append(got, r.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the reminders are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// at writes a local time as JSON members.
func at(localTime, timeZone string) string {
	return `"localTime":"` + localTime + `","timeZone":"` + timeZone + `"`
}

// about writes the source of a reminder as a JSON member. commentID can be empty.
func about(itemID, commentID string) string {
	if commentID == "" {
		return `"source":{"itemId":"` + itemID + `"}`
	}
	return `"source":{"itemId":"` + itemID + `","commentId":"` + commentID + `"}`
}

// arrive makes the reminders due and waits until n are in the inbox of the owner of token.
func (s team) arrive(t *testing.T, token string, n int, ids ...string) {
	t.Helper()
	for _, id := range ids {
		s.state.MakeReminderDue(t, id)
	}
	support.Poll(t, 30*time.Second, "the reminders", func() bool { return len(s.inbox(t, token, "?view=reminders").Items) >= n })
}

// requireHistoryKinds requires the kinds of all entries in the history, the newest first.
func (s team) requireHistoryKinds(t *testing.T, itemID string, want ...string) {
	t.Helper()
	entries, _ := s.history(t, s.owner, itemID, "limit=100")
	got := []string{}
	for _, e := range entries {
		got = append(got, e.Kind)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the history has %q, want %q", got, want)
	}
}

func testReminderTimes(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "clocks", "CLK")
	for _, c := range []struct{ local, zone, want string }{
		{"2031-03-09T23:59", "Asia/Jakarta", "2031-03-09T16:59:00Z"},
		{"2031-03-10T00:00", "Asia/Jakarta", "2031-03-09T17:00:00Z"},
		{"2031-06-30T23:30", "America/New_York", "2031-07-01T03:30:00Z"},
		// The clock goes from 02:00 to 03:00, so 02:30 becomes 03:30.
		{"2031-03-09T02:30", "America/New_York", "2031-03-09T07:30:00Z"},
		{"2031-03-09T03:30", "America/New_York", "2031-03-09T07:30:00Z"},
		// The clock goes from 02:00 back to 01:00, so 01:30 comes twice.
		{"2031-11-02T01:30", "America/New_York", "2031-11-02T05:30:00Z"},
		{"2031-11-02T02:00", "America/New_York", "2031-11-02T07:00:00Z"},
		// Half an hour, from 02:00 to 02:30.
		{"2031-10-05T02:15", "Australia/Lord_Howe", "2031-10-04T15:45:00Z"},
		// The day begins at 01:00.
		{"2031-04-25T00:30", "Africa/Cairo", "2031-04-24T22:30:00Z"},
	} {
		r, _ := s.remind(t, s.owner, at(c.local, c.zone), 201, "")
		if got := written(r.RemindAt.UTC()); got != c.want || r.LocalTime != c.local || r.TimeZone != c.zone {
			t.Errorf("%s in %s reminds at %s and shows %s %s, want %s", c.local, c.zone, got, r.LocalTime, r.TimeZone, c.want)
		}
		s.forget(t, s.owner, r.ID, 204, "")
	}
	for body, field := range map[string]string{
		at("2020-01-01T09:00", "Asia/Jakarta"): "localTime", at("2031-02-30T09:00", "Asia/Jakarta"): "localTime", at("2031-01-01T24:00", "Asia/Jakarta"): "localTime",
		at("tomorrow", "Asia/Jakarta"): "localTime", at("9999-12-31T23:59", "America/New_York"): "localTime", at("2031-01-01T09:00", "Asia/Atlantis"): "timeZone",
		at("2031-01-01T09:00", "Local"): "timeZone", at("2031-01-01T09:00", "Asia/Jakarta") + `,"note":"` + strings.Repeat("a", 1001) + `"`: "note",
		at("2031-01-01T09:00", "Asia/Jakarta") + `,"note":"a\u0000"`: "note",
	} {
		_, b := s.remind(t, s.owner, body, 400, "VALIDATION_FAILED")
		requireFields(t, b, field)
	}
	s.requireReminders(t, s.owner)
}

func testReminderChanges(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "planning", "PLN")
	later, _ := s.remind(t, s.owner, at("2031-05-02T09:00", "Asia/Jakarta")+`,"note":" <b>Later</b>\n**really** "`, 201, "")
	s.remind(t, s.owner, at("2031-05-01T09:00", "Asia/Jakarta")+`,"note":"Sooner"`, 201, "")
	s.remind(t, s.owner, at("2031-05-01T00:00", "UTC"), 201, "")
	s.requireReminders(t, s.owner, `"" at 2031-05-01T00:00 UTC`, `"Sooner" at 2031-05-01T09:00 Asia/Jakarta`, `"<b>Later</b>\n**really**" at 2031-05-02T09:00 Asia/Jakarta`)

	b, _ := apiHTTP(t, s.base, "GET", s.path("reminders?limit=2"), "", s.owner, 200, "")
	type page struct {
		Items      []reminder
		NextCursor string
	}
	first := decoded[page](t, b)
	b, _ = apiHTTP(t, s.base, "GET", s.path("reminders?limit=2&cursor="+first.NextCursor), "", s.owner, 200, "")
	second := decoded[page](t, b)
	if len(first.Items) != 2 || len(second.Items) != 1 || second.Items[0].ID != later.ID || second.NextCursor != "" {
		t.Errorf("the pages are %v and %v, want two reminders and the last one", first, second)
	}
	apiHTTP(t, s.base, "GET", s.path("reminders?cursor=other"), "", s.owner, 400, "VALIDATION_FAILED")

	// Another preference moves nothing.
	apiHTTP(t, s.base, "PATCH", "auth/me/preferences", `{"timeZone":"America/New_York"}`, s.owner, 200, "")
	b, _ = apiHTTP(t, s.base, "GET", s.path("reminders"), "", s.owner, 200, "")
	if got := decoded[page](t, b).Items[2]; !got.RemindAt.Equal(later.RemindAt) || got.TimeZone != "Asia/Jakarta" {
		t.Errorf("after another preference the reminder is %+v, want %+v", got, later)
	}
	for _, c := range []struct{ body, describes, at string }{
		{`"note":"Call"`, `"Call" at 2031-05-02T09:00 Asia/Jakarta`, "2031-05-02T02:00:00Z"},
		{`"localTime":"2031-05-03T10:00"`, `"Call" at 2031-05-03T10:00 Asia/Jakarta`, "2031-05-03T03:00:00Z"},
		{`"timeZone":"UTC"`, `"Call" at 2031-05-03T10:00 UTC`, "2031-05-03T10:00:00Z"},
		{`"note":""`, `"" at 2031-05-03T10:00 UTC`, "2031-05-03T10:00:00Z"},
	} {
		got, _ := s.reschedule(t, s.owner, later.ID, c.body, 200, "")
		if got.String() != c.describes || written(got.RemindAt.UTC()) != c.at {
			t.Errorf("{%s} makes it %s at %s, want %s at %s", c.body, got, written(got.RemindAt.UTC()), c.describes, c.at)
		}
	}
	_, b = s.reschedule(t, s.owner, later.ID, `"localTime":"2020-05-03T10:00"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "localTime")
	s.forget(t, s.owner, later.ID, 204, "")
	s.forget(t, s.owner, later.ID, 404, "NOT_FOUND")
	s.reschedule(t, s.owner, later.ID, `"note":"Again"`, 404, "NOT_FOUND")
	s.requireReminders(t, s.owner, `"" at 2031-05-01T00:00 UTC`, `"Sooner" at 2031-05-01T09:00 Asia/Jakarta`)
}

func testReminderSources(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "sources", "SRC")
	other := a.newWorkplace(t, "sources-other", "OTH")
	foreign := other.newItem(t, other.list.ID, "Foreign", "")
	_, blind := s.member(t, "sources-blind")
	item, second := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Else", "")
	root := s.said(t, s.owner, item.ID, "", "**When** is it?")
	reply := s.said(t, s.owner, item.ID, root.ID, "Monday")
	gone := s.said(t, s.owner, item.ID, "", "oops")
	s.unsay(t, s.owner, item.ID, gone.ID, 204, "")
	when := at("2031-05-01T09:00", "UTC")

	r, _ := s.remind(t, s.owner, when+","+about(strings.ToUpper(item.ID), reply.ID), 201, "")
	if r.String() != `"" at 2031-05-01T09:00 UTC about a comment SRC-1 Ship "Monday"` || r.Source.Item.ID != item.ID || r.Source.Comment.ID != reply.ID || r.Source.Comment.ThreadID != root.ID {
		t.Errorf("the reminder is %s with %+v, want links to the reply", r, r.Source)
	}
	for body, want := range map[string]string{about(item.ID, ""): " about a work_item SRC-1 Ship", about(item.ID, root.ID): ` about a comment SRC-1 Ship "When is it?"`, `"source":{}`: ""} {
		if got, _ := s.reschedule(t, s.owner, r.ID, body, 200, ""); got.String() != `"" at 2031-05-01T09:00 UTC`+want {
			t.Errorf("{%s} makes it %s, want %q", body, got, want)
		}
	}
	for name, body := range map[string]string{"nothing": about(unknownID, ""), "another workspace": about(foreign.ID, ""), "a deleted comment": about(item.ID, gone.ID),
		"a comment of another work item": about(second.ID, root.ID), "no comment": about(item.ID, unknownID)} {
		_, b := s.remind(t, s.owner, when+","+body, 400, "VALIDATION_FAILED")
		requireFields(t, b, "source")
		_, b = s.reschedule(t, s.owner, r.ID, body, 400, "VALIDATION_FAILED")
		requireFields(t, b, "source")
		if strings.Contains(string(b), "Foreign") {
			t.Errorf("%s answers %s", name, b)
		}
	}
	s.remind(t, blind, when+","+about(item.ID, ""), 400, "VALIDATION_FAILED")
	s.remind(t, s.owner, when+`,"source":{"commentId":"`+root.ID+`"}`, 400, "VALIDATION_FAILED")
	s.remind(t, a.token, when, 403, "AUTH_FORBIDDEN")
	s.remind(t, other.owner, when, 404, "NOT_FOUND")
}

// testReminderRestart ends a server while it delivers, and lets two others take over.
func testReminderRestart(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "restarts", "RST")
	overdue, _ := s.remind(t, s.owner, at("2031-05-01T00:00", "Asia/Jakarta")+`,"note":"Overdue"`, 201, "")
	s.state.MakeReminderDue(t, overdue.ID)
	release := s.state.HoldRow(t, "workspaces", s.w.ID)
	_, _, process, stop := startProcess(t, "", generousLimits...)
	s.state.AwaitBlocked(t, 1)
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	stop()
	release()
	s.requireInbox(t, s.owner, "reminders")
	s.requireReminders(t, s.owner, `"Overdue" at 2031-05-01T00:00 Asia/Jakarta`)

	_, _, stopFirst := startServer(t, generousLimits...)
	_, _, stopSecond := startServer(t, generousLimits...)
	s.arrive(t, s.owner, 1)
	// Whatever would come twice is there before a later one.
	later, _ := s.remind(t, s.owner, at("2031-05-02T00:00", "Asia/Jakarta")+`,"note":"Later"`, 201, "")
	s.arrive(t, s.owner, 2, later.ID)
	stopFirst()
	stopSecond()
	s.requireInbox(t, s.owner, "reminders", `reminder "Later" at 2031-05-02T00:00 Asia/Jakarta`, `reminder "Overdue" at 2031-05-01T00:00 Asia/Jakarta`)
	s.requireCounts(t, s.owner, inboxCounts{All: 2, Unread: 2, Reminders: 2})
}

func testReminderDelivery(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "prompts", "PRM")
	ada, token := s.member(t, "prompts-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", `"dueDate":"2031-01-08"`)
	root := s.said(t, s.owner, item.ID, "", "**When** is it?")
	s.settle(t)
	item = s.readItem(t, s.owner, item.ID)
	alone, _ := s.remind(t, token, at("2031-05-01T00:00", "Asia/Jakarta")+`,"note":"Stretch"`, 201, "")
	linked, _ := s.remind(t, token, at("2031-05-01T23:59", "Asia/Jakarta")+`,"note":"Ask",`+about(item.ID, ""), 201, "")
	commented, _ := s.remind(t, token, at("2031-05-02T00:00", "Asia/Jakarta")+","+about(item.ID, root.ID), 201, "")
	s.arrive(t, token, 1, alone.ID)
	s.arrive(t, token, 2, linked.ID)
	s.requireReminders(t, token, `"" at 2031-05-02T00:00 Asia/Jakarta about a comment PRM-1 Ship "When is it?"`)
	s.arrive(t, token, 3, commented.ID)
	const first, second, third = `reminder "Stretch" at 2031-05-01T00:00 Asia/Jakarta`, `reminder "Ask" at 2031-05-01T23:59 Asia/Jakarta about a work_item PRM-1 Ship`,
		`reminder "" at 2031-05-02T00:00 Asia/Jakarta about a comment PRM-1 Ship "When is it?"`
	s.requireInbox(t, token, "reminders", third, second, first)
	s.requireReminders(t, token)
	s.requireCounts(t, token, inboxCounts{All: 3, Unread: 3, Reminders: 3})
	entry := s.inbox(t, token, "?view=reminders").Items[2]
	if n := entry.Notifications[0]; n.Reminder.ID != alone.ID || n.Actor != nil || n.Item != nil || n.Comment != nil || n.Change != nil {
		t.Errorf("the notification is %+v, want one about the reminder alone", n)
	}
	s.sort(t, token, `{"groupKeys":["`+entry.GroupKey+`"],"isArchived":true}`, inboxCounts{All: 2, Unread: 2, Reminders: 2, Archived: 1})
	s.requireInbox(t, token, "archived", first)

	// What arrived stays as it was.
	s.reschedule(t, token, alone.ID, at("2032-05-01T00:00", "Asia/Jakarta"), 409, "REMINDER_DELIVERED")
	s.forget(t, token, alone.ID, 409, "REMINDER_DELIVERED")
	if got := s.readItem(t, s.owner, item.ID); !got.UpdatedAt.Equal(item.UpdatedAt) || got.DueDate == nil || *got.DueDate != "2031-01-08" {
		t.Errorf("the work item became %+v, want it as it was", got)
	}
	s.requireThreads(t, s.owner, item.ID, "**When** is it?")
	s.requireHistoryKinds(t, item.ID, "commented", "created")
	s.requireFollowing(t, token, item.ID, false)
	s.requireInbox(t, s.owner, "all")

	// Without the Staff identity a reminder waits.
	waiting, _ := s.remind(t, token, at("2031-05-03T00:00", "Asia/Jakarta")+`,"note":"Wait"`, 201, "")
	mark, _ := s.remind(t, s.owner, at("2031-05-03T00:00", "Asia/Jakarta"), 201, "")
	a.state.SetIdentityEnabled(t, ada, "staff", false)
	a.state.MakeReminderDue(t, waiting.ID)
	s.arrive(t, s.owner, 1, mark.ID)
	a.state.SetIdentityEnabled(t, ada, "staff", true)
	s.arrive(t, a.signIn(t, "prompts-ada").AccessToken, 3)
}

// testReminderRaces lets a change and the delivery of the same reminder wait for the workspace, in
// either order.
func testReminderRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "racing", "RAC")
	when, moved := at("2031-05-01T09:00", "UTC"), at("2032-05-01T09:00", "UTC")
	change := func(method, id string) <-chan int {
		done := make(chan int, 1)
		go func() {
			status, _, err := tryHTTP(t.Context(), s.base, method, s.path("reminders/"+id), "{"+moved+"}", s.owner)
			if err != nil {
				t.Error(err)
			}
			done <- status
		}()
		return done
	}
	for method, want := range map[string]int{"PATCH": 200, "DELETE": 204} {
		r, _ := s.remind(t, s.owner, when+`,"note":"Early `+method+`"`, 201, "")
		release := s.state.HoldRow(t, "workspaces", s.w.ID)
		done := change(method, r.ID)
		s.state.AwaitBlocked(t, 1)
		s.state.MakeReminderDue(t, r.ID)
		s.state.AwaitBlocked(t, 2)
		release()
		if got := <-done; got != want {
			t.Errorf("%s before the delivery answers %d, want %d", method, got, want)
		}
	}
	s.requireInbox(t, s.owner, "all")
	s.requireReminders(t, s.owner, `"Early PATCH" at 2032-05-01T09:00 UTC`)
	n := 0
	for _, method := range []string{"PATCH", "DELETE"} {
		r, _ := s.remind(t, s.owner, when+`,"note":"Late"`, 201, "")
		release := s.state.HoldRow(t, "workspaces", s.w.ID)
		s.state.MakeReminderDue(t, r.ID)
		s.state.AwaitBlocked(t, 1)
		done := change(method, r.ID)
		s.state.AwaitBlocked(t, 2)
		release()
		if got := <-done; got != 409 {
			t.Errorf("%s after the delivery answers %d, want 409", method, got)
		}
		n++
		s.arrive(t, s.owner, n)
	}
	s.requireInbox(t, s.owner, "all", `reminder "Late" at 2031-05-01T09:00 UTC`, `reminder "Late" at 2031-05-01T09:00 UTC`)
}

func testReminderAccess(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "withdrawn", "WDR")
	guest := s.roles(t)["Guest"]
	ada, token := s.member(t, "withdrawn-ada")
	s.assign(t, s.project.ID, ada, guest)
	item := s.newItem(t, s.list.ID, "Secret plan", "")
	c := s.said(t, s.owner, item.ID, "", "private words")
	doomed := s.said(t, s.owner, item.ID, "", "deleted words")
	when := at("2031-05-01T09:00", "UTC")
	early, _ := s.remind(t, token, when+`,"note":"Early",`+about(item.ID, c.ID), 201, "")
	s.arrive(t, token, 1, early.ID)
	late, _ := s.remind(t, token, when+`,"note":"Late",`+about(item.ID, ""), 201, "")
	s.remind(t, token, at("2031-06-01T09:00", "UTC")+","+about(item.ID, c.ID), 201, "")
	const waiting = `"" at 2031-06-01T09:00 UTC about a comment`
	const arrived = `reminder "Early" at 2031-05-01T09:00 UTC about a comment`
	requireHidden := func(when string) {
		t.Helper()
		for _, path := range []string{"reminders", "inbox?view=reminders", "inbox"} {
			b, _ := apiHTTP(t, s.base, "GET", s.path(path), "", token, 200, "")
			for _, hidden := range []string{"Secret", "WDR-", "words", item.ID, c.ID} {
				if strings.Contains(string(b), hidden) {
					t.Errorf("%s %s has %s, want no trace of %q", when, path, b, hidden)
				}
			}
		}
	}

	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{guest}, 200, "")
	s.arrive(t, token, 2, late.ID)
	requireHidden("without access")
	// The note is their own, and so is the time.
	s.requireInbox(t, token, "reminders", `reminder "Late" at 2031-05-01T09:00 UTC about a work_item out of reach`, arrived+" out of reach")
	s.requireReminders(t, token, waiting+" out of reach")
	s.requireCounts(t, token, inboxCounts{All: 2, Unread: 2, Reminders: 2})
	s.assign(t, s.project.ID, ada, guest)
	s.requireInbox(t, token, "reminders", `reminder "Late" at 2031-05-01T09:00 UTC about a work_item WDR-1 Secret plan`, arrived+` WDR-1 Secret plan "private words"`)

	lost, _ := s.remind(t, token, at("2031-07-01T09:00", "UTC")+","+about(item.ID, doomed.ID), 201, "")
	s.unsay(t, s.owner, item.ID, doomed.ID, 204, "")
	s.requireReminders(t, token, waiting+` WDR-1 Secret plan "private words"`, `"" at 2031-07-01T09:00 UTC about a comment out of reach`)
	s.forget(t, token, lost.ID, 204, "")

	// In the Trash, and after the purge.
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	requireHidden("in the Trash")
	apiHTTP(t, s.base, "DELETE", s.path("trash/"+deletion), "", s.owner, 204, "")
	requireHidden("after the purge")
	s.requireReminders(t, token, waiting+" out of reach")
	s.requireInbox(t, token, "reminders", `reminder "Late" at 2031-05-01T09:00 UTC about a work_item out of reach`, arrived+" out of reach")

	// They end with the membership.
	apiHTTP(t, s.base, "DELETE", s.path("members/"+ada), "", s.owner, 204, "")
	apiHTTP(t, s.base, "GET", s.path("reminders"), "", token, 404, "NOT_FOUND")
	a.state.AddMember(t, s.w.ID, ada)
	s.requireReminders(t, token)
	s.requireInbox(t, token, "all")
}

func testReminderPrivacy(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "secrets", "SEC")
	_, token := s.member(t, "secrets-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.settle(t)
	since := support.AuditStart()
	mine, theirs := watch(t, a.base, token, s.w.ID), watch(t, a.base, s.owner, s.w.ID)
	event := `{"type":"inbox","workspaceId":"` + s.w.ID + `"}`
	expectInbox := func(what string) {
		t.Helper()
		if message := mine.read(t); message != event {
			t.Fatalf("%s sends %s, want %s", what, message, event)
		}
	}
	r, _ := s.remind(t, token, at("2031-05-01T09:00", "UTC")+`,"note":"`+privateNote+`",`+about(item.ID, ""), 201, "")
	expectInbox("a new reminder")
	s.requireReminders(t, s.owner)
	// The owner of the workspace learns nothing, not even that there is one.
	s.reschedule(t, s.owner, r.ID, `"note":"Mine"`, 404, "NOT_FOUND")
	s.forget(t, s.owner, r.ID, 404, "NOT_FOUND")
	s.reschedule(t, token, r.ID, `"note":"still `+privateNote+`"`, 200, "")
	expectInbox("a change")
	s.arrive(t, token, 1, r.ID)
	expectInbox("the delivery")
	other, _ := s.remind(t, token, at("2031-05-01T09:00", "UTC")+`,"note":"`+privateNote+`"`, 201, "")
	expectInbox("another reminder")
	s.forget(t, token, other.ID, 204, "")
	expectInbox("a cancellation")
	s.requireInbox(t, s.owner, "all")
	s.requireCounts(t, s.owner, inboxCounts{})
	s.sort(t, s.owner, `{"groupKeys":["reminder:`+r.ID+`"],"isArchived":true}`, inboxCounts{})
	s.requireCounts(t, token, inboxCounts{All: 1, Unread: 1, Reminders: 1})
	s.requireHistoryKinds(t, item.ID, "created")
	if events := a.state.AuditEvents(t, since); len(events) != 0 {
		t.Errorf("the audit trail has %+v, want nothing", events)
	}
	s.editItem(t, s.owner, item, `"title":"Shipped"`, 200, "")
	if message := theirs.read(t); !strings.Contains(message, `"type":"work_items"`) {
		t.Errorf("the owner of the workspace received %s, want only the changed work item", message)
	}
}
