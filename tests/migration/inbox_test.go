package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

func testInbox(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("following", func(t *testing.T) { testFollowing(t, a) })
	t.Run("who learns what", func(t *testing.T) { testNotifiedPeople(t, a) })
	t.Run("excerpts", func(t *testing.T) { testInboxExcerpts(t, a) })
	t.Run("files in excerpts", func(t *testing.T) { testFilesInExcerpts(t, a) })
	t.Run("views", func(t *testing.T) { testInboxViews(t, a) })
	t.Run("pages", func(t *testing.T) { testInboxPages(t, a) })
	t.Run("access", func(t *testing.T) { testInboxAccess(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenInboxFields(t, a) })
	t.Run("live", func(t *testing.T) { testLiveInbox(t, a) })
}

// follow has the owner of token follow the work item with PUT, or stop with DELETE.
func (s team) follow(t *testing.T, token, method, itemID string, status int, code string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, method, s.commentPath(itemID, "/subscription"), "", token, status, code)
	if want := method == "PUT"; status == 200 && decoded[struct{ IsFollowing bool }](t, b).IsFollowing != want {
		t.Errorf("%s of the subscription answers %s, want isFollowing = %t", method, b, want)
	}
}

func (s team) requireFollowing(t *testing.T, token, itemID string, want bool) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", token, 200, "")
	if got := decoded[struct{ IsFollowing *bool }](t, b).IsFollowing; got == nil || *got != want {
		t.Errorf("the work item is %s, want isFollowing = %t", b, want)
	}
}

func testFollowing(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "follow", "FOL")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "follow-ada", member)
	_, bobToken := s.member(t, "follow-bob", member)
	item := s.newItem(t, s.list.ID, "Ship", assignment("", ada))
	s.requireFollowing(t, s.owner, item.ID, true)
	s.requireFollowing(t, adaToken, item.ID, true)
	s.requireFollowing(t, bobToken, item.ID, false)

	s.follow(t, bobToken, "PUT", item.ID, 200, "")
	s.follow(t, bobToken, "PUT", item.ID, 200, "")
	s.requireFollowing(t, bobToken, item.ID, true)
	s.follow(t, bobToken, "DELETE", item.ID, 200, "")
	s.requireFollowing(t, bobToken, item.ID, false)
	// Whoever stopped does not start again by taking part.
	s.said(t, bobToken, item.ID, "", "a remark")
	s.requireFollowing(t, bobToken, item.ID, false)
	s.requireFollowing(t, s.owner, item.ID, true)

	other := s.newItem(t, s.list.ID, "Other", "")
	s.said(t, bobToken, other.ID, "", "a remark")
	s.requireFollowing(t, bobToken, other.ID, true)
	s.follow(t, adaToken, "DELETE", item.ID, 200, "")
	item = s.readItem(t, s.owner, item.ID)
	item, _ = s.editItem(t, s.owner, item, assignment(""), 200, "")
	s.editItem(t, s.owner, item, assignment("", ada), 200, "")
	s.requireFollowing(t, adaToken, item.ID, false)

	s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), true, 200, "")
	s.follow(t, adaToken, "PUT", item.ID, 200, "")
	_, stranger := s.member(t, "follow-stranger")
	s.follow(t, stranger, "PUT", item.ID, 404, "NOT_FOUND")
	s.follow(t, s.owner, "PUT", unknownID, 404, "NOT_FOUND")
	s.follow(t, a.token, "PUT", item.ID, 403, "AUTH_FORBIDDEN")
}

// notification is what its recipient sees of one event.
type notification struct {
	ID, Kind string
	Actor    *person
	// Automation is nil for what no rule did.
	Automation *automationSource
	Item       *struct{ ID, Key, Title string }
	Page       *struct{ ID, Title string }
	Comment    *struct{ ID, ThreadID string }
	Change     *struct {
		Kind                      string
		Fields                    []struct{ Key, Name string }
		StatusBefore, StatusAfter string
	}
	Excerpt, DueDate   string
	IsRead, IsArchived bool
	SnoozedUntil       *time.Time
	CreatedAt          time.Time
	Reminder           *reminder
	IntakeRequest      *struct{ ID, ProjectID, Title, StatusKind, StatusName string }
	Approval           *struct {
		RequestID, State     string
		Submission           int
		Step                 *int
		FromStatus, ToStatus string
		CanDecide            bool
	}
}

// String describes the notification as its kind, its actor, its work item and what changed.
func (n notification) String() string {
	text := n.Kind
	if n.Actor != nil {
		text += " by " + n.Actor.Name
	}
	if n.Automation != nil {
		text += " by rule " + n.Automation.RuleName + n.Automation.initiated()
	}
	if n.Item != nil {
		text += " on " + n.Item.Key
	}
	if n.Page != nil {
		text += " on the page " + n.Page.Title
	}
	if n.Change != nil {
		text += ": " + n.Change.Kind
		for _, f := range n.Change.Fields {
			text += " " + strings.TrimSpace(f.Key+" "+f.Name)
		}
		if n.Change.StatusAfter != "" {
			text += " " + n.Change.StatusBefore + " to " + n.Change.StatusAfter
		}
	}
	if n.IntakeRequest != nil {
		text += " on the request " + n.IntakeRequest.Title + ": " + n.IntakeRequest.StatusKind + " " + n.IntakeRequest.StatusName
	}
	if n.Reminder != nil {
		text += " " + n.Reminder.String()
	}
	if n.Approval != nil {
		text += fmt.Sprintf(" of %s to %s, submission %d", n.Approval.FromStatus, n.Approval.ToStatus, n.Approval.Submission)
		if n.Approval.Step != nil {
			text += fmt.Sprintf(" step %d", *n.Approval.Step)
		}
		text += " " + n.Approval.State
		if n.Approval.CanDecide {
			text += ", to decide"
		}
	}
	if n.Excerpt != "" {
		text += ` "` + n.Excerpt + `"`
	}
	return text
}

type inboxEntry struct {
	GroupKey           string
	Count, UnreadCount int
	Notifications      []notification
}

type inboxPage struct {
	Items      []inboxEntry
	NextCursor string
	AsOf       string
}

type inboxCounts struct {
	All, Unread, Mentions, Replies, AssignedComments, AssignedWorkItems, Reminders, Snoozed, Archived int
}

// settle waits until every event so far reached the inboxes.
func (s team) settle(t *testing.T) {
	t.Helper()
	support.Poll(t, 30*time.Second, "the delivery of all events", func() bool { return s.state.UnfinishedEvents(t) == 0 })
}

// inbox returns a page of the inbox of the owner of token. query is such as "?view=unread".
func (s team) inbox(t *testing.T, token, query string) inboxPage {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("inbox"+query), "", token, 200, "")
	return decoded[inboxPage](t, b)
}

// requireInbox requires the notifications in a view, one line for each entry with the newest
// first, as notification.String writes them.
func (s team) requireInbox(t *testing.T, token, view string, want ...string) {
	t.Helper()
	got := []string{}
	for _, e := range s.inbox(t, token, "?view="+view).Items {
		line := []string{}
		for _, n := range e.Notifications {
			line = append(line, n.String())
		}
		got = append(got, strings.Join(line, " | "))
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the view %s has\n%s\nwant\n%s", view, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func (s team) requireCounts(t *testing.T, token string, want inboxCounts) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("inbox/counts"), "", token, 200, "")
	if got := decoded[inboxCounts](t, b); got != want {
		t.Errorf("the counts are %+v, want %+v", got, want)
	}
}

// sort changes the state of notifications and requires the answer to have these counts.
func (s team) sort(t *testing.T, token, body string, want inboxCounts) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("inbox"), body, token, 200, "")
	if got := decoded[inboxCounts](t, b); got != want {
		t.Errorf("%s leaves the counts %+v, want %+v", body, got, want)
	}
	s.requireCounts(t, token, want)
}

func testNotifiedPeople(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "inform", "INF")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "inform-ada", member)
	bob, bobToken := s.member(t, "inform-bob", member)
	_, cleoToken := s.member(t, "inform-cleo", member)
	item := s.newItem(t, s.list.ID, "Ship", assignment("", ada, s.w.OwnerID)+`,"description":"**Ask** [@Whoever](mention:`+bob+`) and [@Ada](mention:`+ada+`)"`)
	s.settle(t)
	s.requireInbox(t, adaToken, "all", "assigned_item by inform on INF-1: created assignees")
	s.requireInbox(t, bobToken, "all", `mention by inform on INF-1: created description "Ask @inform-bob and @inform-ada"`)
	s.requireFollowing(t, bobToken, item.ID, true)
	s.requireInbox(t, s.owner, "all")
	s.requireInbox(t, cleoToken, "all")

	root := s.said(t, bobToken, item.ID, "", "# When?\n\nA `code` ~~gone~~ [notes](https://example.test) & \\*star\\*")
	s.said(t, adaToken, item.ID, root.ID, "[@Bob](mention:"+bob+") Monday")
	s.settle(t)
	const asked = `"When? A code gone notes & *star*"`
	s.requireInbox(t, bobToken, "all", `mention by inform-ada on INF-1: commented "@inform-bob Monday"`, `mention by inform on INF-1: created description "Ask @inform-bob and @inform-ada"`)
	s.requireInbox(t, s.owner, "all", `subscribed by inform-ada on INF-1: commented "@inform-bob Monday" | subscribed by inform-bob on INF-1: commented `+asked)
	reply := s.said(t, s.owner, item.ID, root.ID, "Tuesday")
	s.settle(t)
	s.requireInbox(t, bobToken, "replies", `reply by inform on INF-1: commented "Tuesday"`)
	s.requireInbox(t, adaToken, "replies", `reply by inform on INF-1: commented "Tuesday"`)
	// An edit tells only those whom it mentions anew.
	s.rephrase(t, s.owner, item.ID, reply, "Tuesday [@Ada](mention:"+ada+")", 200, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "mentions", `mention by inform on INF-1: commented "Tuesday @inform-ada"`)
	s.requireInbox(t, bobToken, "replies", `reply by inform on INF-1: commented "Tuesday @inform-ada"`)

	// Whoever stopped following gets no replies and updates, but what is about them.
	s.follow(t, bobToken, "DELETE", item.ID, 200, "")
	s.follow(t, cleoToken, "PUT", item.ID, 200, "")
	done := s.said(t, adaToken, item.ID, "", "Done?")
	s.settle(t)
	s.mark(t, adaToken, "PUT", "resolution", item.ID, done.ID, 200, "")
	s.settle(t)
	// Reopening the thread is no news, neither of the thread nor of the work item.
	s.mark(t, adaToken, "DELETE", "resolution", item.ID, done.ID, 200, "")
	s.settle(t)
	s.said(t, s.owner, item.ID, root.ID, "Wednesday")
	s.settle(t)
	edited, _ := s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), `"title":"Shipping","dueDate":"2027-01-08"`, 200, "")
	s.settle(t)
	s.editItem(t, s.owner, edited, assignment("", bob), 200, "")
	s.settle(t)
	s.requireInbox(t, cleoToken, "all", "subscribed by inform on INF-1: updated assignees | subscribed by inform on INF-1: updated title due_date",
		`subscribed by inform on INF-1: commented "Wednesday"`, `subscribed by inform-ada on INF-1: thread_resolved "Done?" | subscribed by inform-ada on INF-1: commented "Done?"`)
	s.requireInbox(t, bobToken, "assigned_work_items", "assigned_item by inform on INF-1: updated assignees")
	s.requireInbox(t, bobToken, "replies", `reply by inform on INF-1: commented "Tuesday @inform-ada"`)

	_, edge := s.draw(t, s.flow, "Pending", "Done")
	s.permit(t, s.owner, s.flow, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), moving(edge), 200, "")
	s.settle(t)
	s.requireInbox(t, cleoToken, "unread", "status by inform on INF-1: transitioned Pending to Done | subscribed by inform on INF-1: updated assignees | subscribed by inform on INF-1: updated title due_date",
		`subscribed by inform on INF-1: commented "Wednesday"`, `subscribed by inform-ada on INF-1: thread_resolved "Done?" | subscribed by inform-ada on INF-1: commented "Done?"`)

	links := s.inbox(t, adaToken, "?view=mentions").Items[0].Notifications[0]
	if links.Item.ID != item.ID || links.Item.Title != "Shipping" || links.Comment == nil || links.Comment.ID != reply.ID || links.Comment.ThreadID != root.ID || links.Actor.ID != s.w.OwnerID {
		t.Errorf("the notification is %+v, want links to the reply in its thread", links)
	}
	s.unsay(t, s.owner, item.ID, reply.ID, 204, "")
	s.requireInbox(t, adaToken, "mentions")
}

func testInboxViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "views", "VIEW")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "views-ada", member)
	bob, bobToken := s.member(t, "views-bob", member)
	first := s.newItem(t, s.list.ID, "First", assignment("", ada, bob))
	s.settle(t)
	root := s.said(t, adaToken, first.ID, "", "Question")
	s.settle(t)
	s.said(t, s.owner, first.ID, root.ID, "Answer")
	s.settle(t)
	mention := s.said(t, s.owner, first.ID, "", "[@Ada](mention:"+ada+")")
	s.settle(t)
	const assigned, replied, mentioned = "assigned_item by views on VIEW-1: created assignees", `reply by views on VIEW-1: commented "Answer"`, `mention by views on VIEW-1: commented "@views-ada"`
	all := inboxCounts{All: 3, Unread: 3, Mentions: 1, Replies: 1, AssignedWorkItems: 1}
	s.requireCounts(t, adaToken, all)
	// Bob got the question, the answer and the mention of somebody else as a follower.
	others := inboxCounts{All: 4, Unread: 4, AssignedWorkItems: 1}
	s.requireCounts(t, bobToken, others)
	for view, want := range map[string][]string{"all": {mentioned, replied, assigned}, "unread": {mentioned, replied, assigned}, "mentions": {mentioned}, "replies": {replied},
		"assigned_work_items": {assigned}, "assigned_comments": nil, "reminders": nil, "snoozed": nil, "archived": nil} {
		s.requireInbox(t, adaToken, view, want...)
	}

	page := s.inbox(t, adaToken, "")
	thread, item := page.Items[1], page.Items[2]
	ids := func(notifications ...notification) string {
		list := []string{}
		for _, n := range notifications {
			list = append(list, n.ID)
		}
		return `"notificationIds":` + jsonList(list)
	}
	s.sort(t, adaToken, `{`+ids(page.Items[0].Notifications[0])+`,"isRead":true}`, inboxCounts{All: 2, Unread: 2, Replies: 1, AssignedWorkItems: 1})
	s.requireInbox(t, adaToken, "unread", replied, assigned)
	s.requireInbox(t, adaToken, "all", mentioned, replied, assigned)
	if got := s.inbox(t, adaToken, "").Items[0]; got.Count != 1 || got.UnreadCount != 0 || !got.Notifications[0].IsRead {
		t.Errorf("the entry is %+v, want one read notification", got)
	}
	s.sort(t, adaToken, `{`+ids(page.Items[0].Notifications[0])+`,"isRead":false}`, all)

	// Of a snooze only the time ends it, and archiving leaves the read state alone.
	until := written(time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond))
	s.sort(t, adaToken, `{"groupKeys":["`+thread.GroupKey+`"],"snooze":{"until":"`+until+`"}}`, inboxCounts{All: 2, Unread: 2, Mentions: 1, AssignedWorkItems: 1, Snoozed: 1})
	s.requireInbox(t, adaToken, "snoozed", replied)
	s.requireInbox(t, adaToken, "replies")
	if got := s.inbox(t, adaToken, "?view=snoozed").Items[0].Notifications[0].SnoozedUntil; got == nil || written(got.UTC()) != until {
		t.Errorf("the notification is set aside until %v, want %s", got, until)
	}
	a.state.WakeNotifications(t, ada)
	s.requireCounts(t, adaToken, all)
	// It comes back as the newest one.
	s.requireInbox(t, adaToken, "all", replied, mentioned, assigned)
	if got := s.inbox(t, adaToken, "").Items[0].Notifications[0]; got.SnoozedUntil != nil {
		t.Errorf("the notification is still set aside until %v", got.SnoozedUntil)
	}
	s.sort(t, adaToken, `{`+ids(thread.Notifications...)+`,"snooze":{"until":"`+until+`"}}`, inboxCounts{All: 2, Unread: 2, Mentions: 1, AssignedWorkItems: 1, Snoozed: 1})
	s.sort(t, adaToken, `{"groupKeys":["`+thread.GroupKey+`"],"view":"snoozed","snooze":{}}`, all)
	s.requireInbox(t, adaToken, "all", mentioned, replied, assigned)

	seen := s.readItem(t, s.owner, first.ID)
	s.sort(t, adaToken, `{"groupKeys":["item:`+unknownID+`"],"isArchived":true}`, all)
	archived := inboxCounts{All: 1, Unread: 1, Mentions: 1, Archived: 2}
	s.sort(t, adaToken, `{"groupKeys":["`+item.GroupKey+`","`+thread.GroupKey+`"],"isArchived":true}`, archived)
	s.requireInbox(t, adaToken, "all", mentioned)
	s.requireInbox(t, adaToken, "archived", replied, assigned)
	// The work goes on, and so does everybody else's inbox.
	if got := s.readItem(t, s.owner, first.ID); !got.UpdatedAt.Equal(seen.UpdatedAt) || got.ArchivedAt != nil || len(got.Assignees) != 2 {
		t.Errorf("the work item became %+v, want it as it was", got)
	}
	s.requireThreads(t, s.owner, first.ID, "[@Ada](mention:"+ada+")", "Question [Answer]")
	s.requireCounts(t, bobToken, others)
	// A later reply brings only itself.
	s.said(t, s.owner, first.ID, root.ID, "More")
	s.settle(t)
	s.requireInbox(t, adaToken, "replies", `reply by views on VIEW-1: commented "More"`)
	s.sort(t, adaToken, `{"groupKeys":["`+thread.GroupKey+`"],"view":"archived","isArchived":false}`, inboxCounts{All: 3, Unread: 3, Mentions: 1, Replies: 2, Archived: 1})
	s.requireInbox(t, adaToken, "replies", `reply by views on VIEW-1: commented "More" | `+replied)

	// Nobody changes what belongs to others, and learns nothing from the attempt.
	theirs := inboxCounts{All: 5, Unread: 5, AssignedWorkItems: 1}
	s.sort(t, bobToken, `{`+ids(page.Items[0].Notifications[0])+`,"isRead":true}`, theirs)
	s.requireCounts(t, adaToken, inboxCounts{All: 3, Unread: 3, Mentions: 1, Replies: 2, Archived: 1})
	s.unsay(t, s.owner, first.ID, mention.ID, 204, "")
	s.requireCounts(t, adaToken, inboxCounts{All: 2, Unread: 2, Replies: 2, Archived: 1})

	for body, field := range map[string]string{`{"isRead":true}`: "", `{"groupKeys":["` + item.GroupKey + `"]}`: "", `{"notificationIds":["x"],"isRead":true}`: "notificationIds",
		`{"groupKeys":["` + item.GroupKey + `"],"snooze":{"until":"2020-01-01T00:00:00Z"}}`: "snooze.until", `{"groupKeys":["` + item.GroupKey + `"],"isRead":true,"view":"mine"}`: "view"} {
		b, _ := apiHTTP(t, s.base, "PATCH", s.path("inbox"), body, adaToken, 400, "VALIDATION_FAILED")
		requireFields(t, b, field)
	}
	apiHTTP(t, s.base, "GET", s.path("inbox?view=mine"), "", adaToken, 400, "VALIDATION_FAILED")
}

func testInboxPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "leafing", "LEAF")
	ada, token := s.member(t, "leafing-ada", s.roles(t)["Member"])
	if empty := s.inbox(t, token, ""); len(empty.Items) != 0 || empty.AsOf != "" || empty.NextCursor != "" {
		t.Errorf("a new inbox has %+v, want nothing", empty)
	}
	var items []workItem
	for _, title := range []string{"One", "Two", "Three"} {
		items = append(items, s.newItem(t, s.list.ID, title, assignment("", ada)))
		s.settle(t)
	}
	keys := func(p inboxPage) string {
		list := []string{}
		for _, e := range p.Items {
			list = append(list, e.Notifications[0].Item.Key)
		}
		return strings.Join(list, " ")
	}
	first := s.inbox(t, token, "?limit=1")
	// What comes between the pages moves nobody: One would be the newest entry now.
	s.editItem(t, s.owner, items[0], `"title":"First"`, 200, "")
	s.newItem(t, s.list.ID, "Four", assignment("", ada))
	s.settle(t)
	second := s.inbox(t, token, "?limit=1&cursor="+first.NextCursor)
	third := s.inbox(t, token, "?limit=1&cursor="+second.NextCursor)
	if got := []string{keys(first), keys(second), keys(third)}; !slices.Equal(got, []string{"LEAF-3", "LEAF-2", "LEAF-1"}) || third.NextCursor != "" || third.Items[0].Count != 1 {
		t.Errorf("the pages have %q and end with %+v, want the three work items of the first page", got, third)
	}
	if second.AsOf != first.AsOf || third.AsOf != first.AsOf || first.AsOf == "" {
		t.Errorf("the pages reach to %q, %q and %q, want one moment", first.AsOf, second.AsOf, third.AsOf)
	}
	apiHTTP(t, s.base, "GET", s.path("inbox?view=unread&cursor="+first.NextCursor), "", token, 400, "VALIDATION_FAILED")
	apiHTTP(t, s.base, "GET", s.path("inbox?cursor=other"), "", token, 400, "VALIDATION_FAILED")

	b, _ := apiHTTP(t, s.base, "POST", s.path("inbox/read-all"), `{"view":"replies","until":"`+first.AsOf+`"}`, token, 200, "")
	if got := decoded[inboxCounts](t, b); got != (inboxCounts{All: 5, Unread: 5, AssignedWorkItems: 4}) {
		t.Errorf("reading all replies leaves %+v, want everything else", got)
	}
	b, _ = apiHTTP(t, s.base, "POST", s.path("inbox/read-all"), `{"until":"`+first.AsOf+`"}`, token, 200, "")
	if got := decoded[inboxCounts](t, b); got != (inboxCounts{All: 2, Unread: 2, AssignedWorkItems: 1}) {
		t.Errorf("reading all leaves %+v, want the later two", got)
	}
	unread := []string{}
	for _, e := range s.inbox(t, token, "?view=unread").Items {
		unread = append(unread, e.Notifications[0].String())
	}
	slices.Sort(unread)
	if !slices.Equal(unread, []string{"assigned_item by leafing on LEAF-4: created assignees", "subscribed by leafing on LEAF-1: updated title"}) {
		t.Errorf("unread are %q, want the later two", unread)
	}
	// A group names only what its list showed.
	s.sort(t, token, `{"groupKeys":["`+third.Items[0].GroupKey+`"],"until":"`+first.AsOf+`","isArchived":true}`, inboxCounts{All: 2, Unread: 2, AssignedWorkItems: 1})
	s.requireInbox(t, token, "archived", "assigned_item by leafing on LEAF-1: created assignees")
}

func testInboxAccess(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "barred", "BAR")
	hidden, _ := s.team.project(t, s.owner, "HID", selects(s.flow.ID), 201, "")
	away := s.team.list(t, hidden, "Away", "")
	guest := s.roles(t)["Guest"]
	ada, token := s.member(t, "barred-ada")
	s.assign(t, s.project.ID, ada, guest)
	item := s.newItem(t, s.list.ID, "Secret plan", "")
	s.follow(t, token, "PUT", item.ID, 200, "")
	c := s.said(t, s.owner, item.ID, "", "private words [@Ada](mention:"+ada+")")
	s.settle(t)
	one := inboxCounts{All: 1, Unread: 1, Mentions: 1}
	s.requireCounts(t, token, one)
	requireNothing := func(when string) {
		t.Helper()
		for _, view := range []string{"all", "unread", "mentions", "archived", "snoozed"} {
			if b, _ := apiHTTP(t, s.base, "GET", s.path("inbox?view="+view), "", token, 200, ""); string(b) != `{"items":[]}` && !sameJSON(t, b, `{"items":[]}`) {
				t.Errorf("%s the view %s is %s, want nothing", when, view, b)
			}
		}
		s.requireCounts(t, token, inboxCounts{})
	}
	stored := s.inbox(t, token, "").Items[0].Notifications[0]

	// The source moves away, to the Trash and back.
	moved := s.moveOne(t, away.ID, s.readItem(t, s.owner, item.ID))
	requireNothing("after a move")
	s.sort(t, token, `{"notificationIds":["`+stored.ID+`"],"isArchived":true}`, inboxCounts{})
	s.moveOne(t, s.list.ID, moved)
	s.settle(t)
	s.requireInbox(t, token, "mentions", `mention by barred on BAR-1: commented "private words @barred-ada"`)
	s.requireInbox(t, token, "archived")
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	requireNothing("in the Trash")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireInbox(t, token, "mentions", `mention by barred on BAR-1: commented "private words @barred-ada"`)

	t.Run("a revocation before the delivery", func(t *testing.T) {
		a.state.DelayEvents(t, "comment.created")
		count := func() (n int) {
			t.Helper()
			for _, e := range s.inbox(t, token, "").Items {
				n += e.Count
			}
			return n
		}
		before := count()
		s.said(t, s.owner, item.ID, c.ID, "too late [@Ada](mention:"+ada+")")
		event := a.state.LatestEventOf(t, "comment.created")
		s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{guest}, 200, "")
		a.state.MakeOutboxDue(t, event)
		s.settle(t)
		requireNothing("after the revocation")
		// Not even with the access, because the delivery found none.
		s.assign(t, s.project.ID, ada, guest)
		if after := count(); before == 0 || after != before {
			t.Errorf("the inbox has %d notifications, want the %d from before the revocation", after, before)
		}
	})
	t.Run("the end of a membership", func(t *testing.T) {
		// One event waits for its delivery when the membership ends, and one comes afterwards.
		a.state.DelayEvents(t, "comment.created")
		s.said(t, s.owner, item.ID, c.ID, "queued [@Ada](mention:"+ada+")")
		queued := a.state.LatestEventOf(t, "comment.created")
		s.settle(t)
		connected := watch(t, a.base, token, s.w.ID)
		apiHTTP(t, a.base, "DELETE", s.path("members/"+ada), "", s.owner, 204, "")
		if message := connected.read(t); message != `{"type":"refused","workspaceId":"`+s.w.ID+`"}` {
			t.Errorf("the connection received %s, want the refusal", message)
		}
		a.state.MakeOutboxDue(t, queued)
		s.settle(t)
		apiHTTP(t, a.base, "GET", s.path("inbox"), "", token, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "GET", s.path("inbox/counts"), "", token, 404, "NOT_FOUND")
		s.said(t, s.owner, item.ID, c.ID, "without her")
		a.state.MakeOutboxDue(t, a.state.LatestEventOf(t, "comment.created"))
		s.settle(t)
		// The answer to another request is the next message, so nothing came in between.
		connected.send(t, `{"type":"subscribe","workspaceId":"`+s.w.ID+`"}`)
		if message := connected.read(t); message != `{"type":"refused","workspaceId":"`+s.w.ID+`"}` {
			t.Errorf("the connection received %s, want nothing but the refusal", message)
		}
		a.state.AddMember(t, s.w.ID, ada)
		s.assign(t, s.w.ID, ada, s.roles(t)["Member"])
		requireNothing("after a new membership")
		s.requireFollowing(t, token, item.ID, false)
		again := watch(t, a.base, token, s.w.ID)
		s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
		a.state.MakeOutboxDue(t, a.state.LatestEventOf(t, "comment.created"))
		for message := again.read(t); !isInbox(message); message = again.read(t) {
			if !strings.Contains(message, `"type":"comments"`) && !strings.Contains(message, `"type":"work_items"`) {
				t.Fatalf("the new connection received %s, want the inbox", message)
			}
		}
		s.requireInbox(t, token, "all", `mention by barred on BAR-1: commented "@barred-ada"`)
	})
}

func testHiddenInboxFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "blurred", "BLUR")
	// Ada sees no field but the due date, and Bob each of them.
	narrow := s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "due_date"))...)
	ada, adaToken := s.member(t, "blurred-ada", narrow)
	_, bobToken := s.member(t, "blurred-bob", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Plan", "")
	s.follow(t, adaToken, "PUT", item.ID, 200, "")
	s.follow(t, bobToken, "PUT", item.ID, 200, "")
	item, _ = s.editItem(t, s.owner, item, `"description":"[@Ada](mention:`+ada+`)"`, 200, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "all")
	s.requireInbox(t, bobToken, "all", "subscribed by blurred on BLUR-1: updated description")
	s.editItem(t, s.owner, item, `"description":"Else","dueDate":"2027-01-08"`, 200, "")
	s.settle(t)
	s.requireInbox(t, adaToken, "all", "subscribed by blurred on BLUR-1: updated due_date")
	s.edit(t, s.owner, narrow, `"grants":`+jsonOf(all("folder.view", "work_item.view")), 200, "")
	s.requireInbox(t, adaToken, "all")
	s.requireCounts(t, adaToken, inboxCounts{})

	// Whoever may not view the description learns nothing from a mention there, not even by following.
	cleo, cleoToken := s.member(t, "blurred-cleo", s.role(t, "Titles", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "priority"))...))
	connected := watch(t, a.base, cleoToken, s.w.ID)
	item = s.readItem(t, s.owner, item.ID)
	s.editItem(t, s.owner, item, `"description":"[@Cleo](mention:`+cleo+`)"`, 200, "")
	s.settle(t)
	s.requireInbox(t, cleoToken, "all")
	s.requireFollowing(t, cleoToken, item.ID, false)
	s.requireMatches(t, cleoToken, `"myWork":"subscribed"`)
	connected.expectChanged(t, s.team, item)
	connected.expectChanged(t, s.team, s.newItem(t, s.list.ID, "Marker", ""))
}

func testLiveInbox(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "ringing", "RING")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "ringing-ada", member)
	_, bobToken := s.member(t, "ringing-bob", member)
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.settle(t)
	mine, theirs := watch(t, a.base, adaToken, s.w.ID), watch(t, a.base, bobToken, s.w.ID)
	event := `{"type":"inbox","workspaceId":"` + s.w.ID + `"}`
	expectInbox := func(what string) {
		t.Helper()
		for message := mine.read(t); message != event; message = mine.read(t) {
			if !strings.Contains(message, `"type":"comments"`) {
				t.Fatalf("%s sends %s, want the inbox", what, message)
			}
		}
	}
	c := s.said(t, s.owner, item.ID, "", "[@Ada](mention:"+ada+")")
	expectInbox("a mention")
	s.sort(t, adaToken, `{"groupKeys":["thread:`+c.ID+`"],"isRead":true}`, inboxCounts{})
	expectInbox("a change of the state")
	s.unsay(t, s.owner, item.ID, c.ID, 204, "")
	expectInbox("the end of the comment")
	// Bob learned of the discussion, and nothing about the inbox of somebody else.
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), `"title":"Shipped"`, 200, "")
	for message := theirs.read(t); !strings.Contains(message, `"type":"work_items"`); message = theirs.read(t) {
		if strings.Contains(message, "inbox") {
			t.Fatalf("somebody else received %s", message)
		}
	}
}

// testFilesInExcerpts reads the files of several work items for one page.
func testFilesInExcerpts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "filing", "FILE")
	_, token := s.member(t, "filing-ada", s.roles(t)["Member"])
	first, second := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", "")
	for _, i := range []workItem{first, second} {
		s.follow(t, token, "PUT", i.ID, 200, "")
	}
	one, two := s.attach(t, s.owner, first.ID, "one.txt", "1"), s.attach(t, s.owner, second.ID, "two.txt", "2")
	s.settle(t)
	s.said(t, s.owner, first.ID, "", "[x](attachment:"+one.ID+")")
	s.settle(t)
	s.said(t, s.owner, second.ID, "", "[x](attachment:"+two.ID+")")
	s.settle(t)
	var got []string
	for _, e := range s.inbox(t, token, "?limit=2").Items {
		got = append(got, e.Notifications[0].Excerpt)
	}
	if !slices.Equal(got, []string{"two.txt", "one.txt"}) {
		t.Errorf("the excerpts are %q, want the file of each work item", got)
	}
}

func testInboxExcerpts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "quoting", "QUO")
	member := s.roles(t)["Member"]
	_, token := s.member(t, "quoting-ada", member)
	gone, _ := s.member(t, "quoting-gone", member)
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.follow(t, token, "PUT", item.ID, 200, "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	// Delivered later, the news of the file would be above that of the comment.
	s.settle(t)
	for body, want := range map[string]string{
		"[@Old name](mention:" + gone + ") see [an old name](attachment:" + file.ID + ")": "@… see notes.txt",
		"> - one\n> - two\n\n```\nx := `[@Gone](mention:" + unknownID + ")`\n```\nend":    "one two x := `[@Gone](mention:" + unknownID + ")` end",
		"<b>bold</b> &amp; " + strings.Repeat("ä", 300):                                   "<b>bold</b> & " + strings.Repeat("ä", 185) + "…",
	} {
		c := s.said(t, s.owner, item.ID, "", body)
		s.settle(t)
		if strings.HasPrefix(want, "@") {
			s.replace(t, s.owner, s.w.ID, gone, nil, []workspaceRole{member}, 200, "")
		}
		if got := s.inbox(t, token, "").Items[0].Notifications[0]; got.Comment.ID != c.ID || got.Excerpt != want {
			t.Errorf("the excerpt of %q is %q, want %q", body, got.Excerpt, want)
		}
	}
}
