package migration_test

import (
	"slices"
	"testing"
	"time"
)

type convertedItem struct{ ID, Key, Title string }

type commentAssignment struct {
	Assignee    person
	AssignedBy  *person
	AssignedAt  time.Time
	CompletedAt *time.Time
}

// followUp is what a comment tells about its assignment and the work items created from it.
type followUp struct {
	ID, ThreadID                       string
	Assignment                         *commentAssignment
	ConvertedItems                     []convertedItem
	CanAssign, CanComplete, CanConvert bool
}

// String describes the follow-up as its assignee, its state, the keys of the work items and
// what the reader may do.
func (f followUp) String() string {
	text := "nobody"
	if f.Assignment != nil {
		text = f.Assignment.Assignee.Name
		if f.Assignment.CompletedAt != nil {
			text += " done"
		}
	}
	for _, i := range f.ConvertedItems {
		text += " " + i.Key + " " + i.Title
	}
	for _, right := range []struct {
		held bool
		name string
	}{{f.CanAssign, "assign"}, {f.CanComplete, "complete"}, {f.CanConvert, "convert"}} {
		if right.held {
			text += " +" + right.name
		}
	}
	return text
}

type sourceComment struct{ ID, ThreadID, ItemID, ItemKey, ItemTitle string }

// testCommentAssignments assigns and converts comments on a server of its own.
func testCommentAssignments(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a follow-up", func(t *testing.T) { testAssignedComment(t, a) })
	t.Run("who can be assigned", func(t *testing.T) { testCommentAssignees(t, a) })
	t.Run("who may assign", func(t *testing.T) { testCommentAssigners(t, a) })
	t.Run("the end of a comment, a membership and an account", func(t *testing.T) { testLastingAssignments(t, a) })
	t.Run("a conversion", func(t *testing.T) { testConvertedComment(t, a) })
	t.Run("one conversion at a time", func(t *testing.T) { testConversionRace(t, a) })
	t.Run("refused conversions", func(t *testing.T) { testRefusedConversions(t, a) })
	t.Run("text of a conversion", func(t *testing.T) { testConvertedText(t, a) })
	t.Run("links across projects", func(t *testing.T) { testConversionLinks(t, a) })
	t.Run("live", func(t *testing.T) { testLiveAssignments(t, a) })
}

// charge assigns the comment to the user, or ends the assignment for an empty ID.
func (s team) charge(t *testing.T, token, itemID, commentID, userID string, status int, code string) (followUp, []byte) {
	t.Helper()
	method, body := "DELETE", ""
	if userID != "" {
		method, body = "PUT", `{"userId":"`+userID+`"}`
	}
	b, _ := apiHTTP(t, s.base, method, s.commentPath(itemID, "/comments/"+commentID+"/assignment"), body, token, status, code)
	return decoded[followUp](t, b), b
}

// complete marks the assignment of the comment as done with PUT, and as open with DELETE.
func (s team) complete(t *testing.T, token, method, itemID, commentID string, status int, code string) followUp {
	t.Helper()
	b, _ := apiHTTP(t, s.base, method, s.commentPath(itemID, "/comments/"+commentID+"/assignment/completion"), "", token, status, code)
	return decoded[followUp](t, b)
}

// convert asks for a work item from the comment. members are JSON members besides the key, the
// list and the title.
func (s team) convert(t *testing.T, token, itemID, commentID, key, listID, members string, status int, code string) (workItem, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.commentPath(itemID, "/comments/"+commentID+"/work-items"), conversion(key, listID, members), token, status, code)
	return decoded[workItem](t, b), b
}

func conversion(key, listID, members string) string {
	if members != "" {
		members = "," + members
	}
	return `{"conversionKey":"` + key + `","listId":"` + listID + `","title":"Planned"` + members + `}`
}

func (s team) requireFollowUp(t *testing.T, token, itemID, commentID, want string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.commentPath(itemID, "/comments/"+commentID+"/thread"), "", token, 200, "")
	thread := decoded[struct {
		Comment followUp
		Replies struct{ Items []followUp }
	}](t, b)
	for _, c := range append(thread.Replies.Items, thread.Comment) {
		if c.ID == commentID {
			if c.String() != want {
				t.Errorf("the follow-up is %q, want %q", c, want)
			}
			return
		}
	}
	t.Errorf("the thread is %s, want the comment %s in it", b, commentID)
}

// source returns the comment that the work item names as its origin.
func (s team) source(t *testing.T, token, itemID string) *sourceComment {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", token, 200, "")
	return decoded[struct{ SourceComment *sourceComment }](t, b).SourceComment
}

// Keys of conversions, as clients make them.
const (
	firstKey  = "0193F0A1-0000-7000-8000-000000000001"
	secondKey = "0193f0a1-0000-7000-8000-000000000002"
)

func testAssignedComment(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "charge", "CHG")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "charge-ada", member)
	bob, bobToken := s.member(t, "charge-bob", member)
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, bobToken, item.ID, "", "Please check")
	s.settle(t)
	s.requireFollowUp(t, bobToken, item.ID, root.ID, "nobody +assign +convert")

	given, _ := s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
	if got := given.String(); got != "charge-ada +assign +complete +convert" || *given.Assignment.AssignedBy != (person{s.w.OwnerID, "charge"}) || given.Assignment.Assignee.ID != ada || given.Assignment.AssignedAt.IsZero() {
		t.Errorf("assigned as %+v, want Ada by the owner", given)
	}
	if again, _ := s.charge(t, s.owner, item.ID, root.ID, ada, 200, ""); !again.Assignment.AssignedAt.Equal(given.Assignment.AssignedAt) {
		t.Error("the same assignment got another date")
	}
	s.settle(t)
	s.requireInbox(t, adaToken, "assigned_comments", `assigned_comment by charge on CHG-1: comment_assigned "Please check"`)
	s.requireCounts(t, adaToken, inboxCounts{All: 1, Unread: 1, AssignedComments: 1})
	s.requireFollowing(t, adaToken, item.ID, true)
	n := s.inbox(t, adaToken, "").Items[0].Notifications[0]
	if n.Comment == nil || n.Comment.ID != root.ID || n.Comment.ThreadID != root.ID {
		t.Errorf("the notification is %+v, want a link to the comment", n)
	}
	// Bob follows the work item, but the assignment is not about him.
	s.requireInbox(t, bobToken, "all")

	// What becomes of the notification, the thread and the assignment is independent.
	s.sort(t, adaToken, `{"notificationIds":["`+n.ID+`"],"isArchived":true}`, inboxCounts{Archived: 1})
	s.requireFollowUp(t, adaToken, item.ID, root.ID, "charge-ada +assign +complete +convert")
	if done := s.complete(t, adaToken, "PUT", item.ID, root.ID, 200, ""); done.String() != "charge-ada done +assign +complete +convert" {
		t.Errorf("completed as %q, want it done", done)
	}
	s.complete(t, adaToken, "PUT", item.ID, root.ID, 200, "")
	s.requireThreads(t, adaToken, item.ID, "Please check")
	s.requireCounts(t, adaToken, inboxCounts{Archived: 1})
	s.mark(t, bobToken, "PUT", "resolution", item.ID, root.ID, 200, "")
	s.complete(t, s.owner, "DELETE", item.ID, root.ID, 200, "")
	s.requireThreads(t, adaToken, item.ID, "Please check resolved")
	s.requireFollowUp(t, adaToken, item.ID, root.ID, "charge-ada +assign +complete +convert")

	// Another assignee starts anew, and nobody hears of what they did themselves.
	s.complete(t, adaToken, "PUT", item.ID, root.ID, 200, "")
	s.charge(t, bobToken, item.ID, root.ID, bob, 200, "")
	s.requireFollowUp(t, bobToken, item.ID, root.ID, "charge-bob +assign +complete +convert")
	s.settle(t)
	s.requireInbox(t, bobToken, "assigned_comments")
	s.charge(t, bobToken, item.ID, root.ID, "", 200, "")
	s.charge(t, bobToken, item.ID, root.ID, "", 200, "")
	s.requireFollowUp(t, bobToken, item.ID, root.ID, "nobody +assign +convert")
	s.complete(t, bobToken, "PUT", item.ID, root.ID, 404, "NOT_FOUND")
	s.requireItemHistory(t, adaToken, item.ID, "comment_unassigned by charge-bob", "comment_assigned by charge-bob", "comment_assignment_completed by charge-ada",
		"comment_assignment_reopened by charge", "thread_resolved by charge-bob", "comment_assignment_completed by charge-ada", "comment_assigned by charge", "commented by charge-bob", s.createdLine(t, item.ID))
	if got := s.readItem(t, s.owner, item.ID); !got.UpdatedAt.Equal(item.UpdatedAt) {
		t.Error("the assignment gave the work item another date")
	}

	// An assignment that ended before the delivery tells nobody.
	a.state.DelayEvents(t, "comment.assigned")
	s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
	event := a.state.LatestEventOf(t, "comment.assigned")
	s.charge(t, s.owner, item.ID, root.ID, "", 200, "")
	a.state.MakeOutboxDue(t, event)
	s.settle(t)
	s.requireInbox(t, adaToken, "assigned_comments")
}

func testCommentAssignees(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "eligible", "ELI")
	blind, _ := s.member(t, "eligible-blind")
	stranger := a.newTeam(t, "eligible-stranger").w.OwnerID
	disabled, _ := s.member(t, "eligible-disabled", s.roles(t)["Member"])
	apiHTTP(t, a.base, "PUT", "users/"+disabled+"/identities/staff", `{"enabled":false}`, a.token, 200, "")
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Other", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	var refusals []string
	for _, id := range []string{blind, stranger, disabled, unknownID} {
		_, b := s.charge(t, s.owner, item.ID, root.ID, id, 400, "VALIDATION_FAILED")
		requireField(t, b, "userId")
		refusals = append(refusals, string(b))
	}
	if slices.ContainsFunc(refusals, func(r string) bool { return r != refusals[0] }) {
		t.Errorf("the refusals differ: %q", refusals)
	}
	s.requireFollowUp(t, s.owner, item.ID, root.ID, "nobody +assign +convert")
	s.charge(t, s.owner, other.ID, root.ID, s.w.OwnerID, 404, "NOT_FOUND")
	s.charge(t, s.owner, item.ID, unknownID, s.w.OwnerID, 404, "NOT_FOUND")
	s.shelve(t, s.owner, item, true, 200, "")
	s.charge(t, s.owner, item.ID, root.ID, s.w.OwnerID, 409, "WORK_ITEM_ARCHIVED")
	s.requireFollowUp(t, s.owner, item.ID, root.ID, "nobody")
}

func testCommentAssigners(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "assigner", "ASR")
	reader := s.role(t, "Reader", all("folder.view", "work_item.view")...)
	ada, adaToken := s.member(t, "assigner-ada", reader)
	_, bobToken := s.member(t, "assigner-bob", reader)
	_, blind := s.member(t, "assigner-blind")
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	seen := a.audited(t)
	s.charge(t, adaToken, item.ID, root.ID, ada, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "comment.assign", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+item.ID+`", "comment_id": "`+root.ID+`"}`)
	s.charge(t, blind, item.ID, root.ID, ada, 404, "NOT_FOUND")
	s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")

	// The assignee follows it up without a right to comment, and other readers do not.
	s.requireFollowUp(t, bobToken, item.ID, root.ID, "assigner-ada")
	s.complete(t, bobToken, "PUT", item.ID, root.ID, 403, "AUTH_FORBIDDEN")
	s.requireFollowUp(t, adaToken, item.ID, root.ID, "assigner-ada +complete +convert")
	s.complete(t, adaToken, "PUT", item.ID, root.ID, 200, "")
	s.charge(t, adaToken, item.ID, root.ID, "", 403, "AUTH_FORBIDDEN")
	// A view of the source is not enough for a new work item.
	s.convert(t, adaToken, item.ID, root.ID, firstKey, s.list.ID, "", 403, "AUTH_FORBIDDEN")
}

func testLastingAssignments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "charge-lasting", "CHL")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "charge-lasting-ada", member)
	bob, bobToken := s.member(t, "charge-lasting-bob", member)
	item := s.newItem(t, s.list.ID, "Ship", "")
	kept, emptied, gone := s.said(t, s.owner, item.ID, "", "kept"), s.said(t, s.owner, item.ID, "", "emptied"), s.said(t, s.owner, item.ID, "", "gone")
	s.said(t, s.owner, item.ID, emptied.ID, "reply")
	s.settle(t) // An assignee follows the work item, and hears of what comes later.
	for _, c := range []comment{kept, emptied, gone} {
		s.charge(t, bobToken, item.ID, c.ID, ada, 200, "")
	}
	s.settle(t)
	s.requireCounts(t, adaToken, inboxCounts{All: 3, Unread: 3, AssignedComments: 3})
	planned, _ := s.convert(t, s.owner, item.ID, emptied.ID, firstKey, s.list.ID, "", 201, "")
	s.unsay(t, s.owner, item.ID, emptied.ID, 204, "")
	s.unsay(t, s.owner, item.ID, gone.ID, 204, "")
	s.requireCounts(t, adaToken, inboxCounts{All: 1, Unread: 1, AssignedComments: 1})
	s.requireFollowUp(t, s.owner, item.ID, emptied.ID, "nobody CHL-2 Planned")
	// The work item still leads to the thread, until that is gone as well.
	if got := s.source(t, s.owner, planned.ID); got == nil || *got != (sourceComment{emptied.ID, emptied.ID, item.ID, "CHL-1", "Ship"}) {
		t.Errorf("the source is %+v, want the place of the comment", got)
	}
	s.convert(t, s.owner, item.ID, emptied.ID, secondKey, s.list.ID, "", 404, "NOT_FOUND")
	s.unsay(t, s.owner, item.ID, s.repliesOf(t, s.owner, item.ID, emptied.ID, "").Items[0].ID, 204, "")
	if got := s.source(t, s.owner, planned.ID); got != nil {
		t.Errorf("the source is %+v, want none after the end of the thread", got)
	}

	apiHTTP(t, a.base, "DELETE", "users/"+bob, "", a.token, 204, "")
	b, _ := apiHTTP(t, s.base, "GET", s.commentPath(item.ID, "/comments/"+kept.ID+"/thread"), "", s.owner, 200, "")
	if got := decoded[struct{ Comment followUp }](t, b).Comment.Assignment; got == nil || got.Assignee.ID != ada || got.AssignedBy != nil {
		t.Errorf("the assignment is %+v, want Ada by nobody who is known", got)
	}
	apiHTTP(t, s.base, "DELETE", s.path("members/"+ada), "", s.owner, 204, "")
	s.requireFollowUp(t, s.owner, item.ID, kept.ID, "nobody +assign +convert")
}

func testConvertedComment(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "convert", "CON")
	ada, adaToken := s.member(t, "convert-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	reply := s.said(t, s.owner, item.ID, root.ID, "**Check** the [@Ada](mention:"+ada+") part")
	s.settle(t)
	s.charge(t, s.owner, item.ID, reply.ID, ada, 200, "")
	s.settle(t)
	one := inboxCounts{All: 2, Unread: 2, Mentions: 1, AssignedComments: 1}
	s.requireCounts(t, adaToken, one)

	planned, b := s.convert(t, adaToken, item.ID, reply.ID, firstKey, s.list.ID, assignment("", ada), 201, "")
	if planned.Key != "CON-2" || planned.Title != "Planned" || *planned.Description != "**Check** the [@Ada](mention:"+ada+") part" || planned.CreatedBy.ID != ada || planned.people() != "convert-ada" || planned.Status.Name != "Pending" {
		t.Errorf("converted to %s, want the values of a new work item with the text", b)
	}
	want := sourceComment{reply.ID, root.ID, item.ID, "CON-1", "Ship"}
	if got := decoded[struct{ SourceComment *sourceComment }](t, b).SourceComment; got == nil || *got != want {
		t.Errorf("the reply names the source %+v, want %+v", got, want)
	}
	if got := s.source(t, s.owner, planned.ID); got == nil || *got != want {
		t.Errorf("the source is %+v, want %+v", got, want)
	}
	if got := s.source(t, s.owner, item.ID); got != nil {
		t.Errorf("another work item has the source %+v, want none", got)
	}
	s.requireFollowUp(t, adaToken, item.ID, reply.ID, "convert-ada CON-2 Planned +assign +complete +convert")
	s.requireThreads(t, adaToken, item.ID, "root [**Check** the [@Ada](mention:"+ada+") part]")
	s.settle(t)
	s.requireCounts(t, adaToken, one)
	s.requireItemHistory(t, adaToken, item.ID, "comment_converted by convert-ada", "comment_assigned by convert", "commented by convert", "commented by convert", s.createdLine(t, item.ID))

	// The key belongs to the conversion, whatever else the request says.
	again, _ := s.convert(t, adaToken, item.ID, reply.ID, firstKey, s.list.ID, `"description":"Other"`, 201, "")
	if again.ID != planned.ID || *again.Description != *planned.Description {
		t.Errorf("the retry answers %+v, want the first work item", again)
	}
	other, _ := s.convert(t, adaToken, item.ID, reply.ID, secondKey, s.list.ID, `"description":""`, 201, "")
	if other.Key != "CON-3" || *other.Description != "" {
		t.Errorf("another conversion made %+v, want CON-3 without a description", other)
	}
	s.requireFollowUp(t, adaToken, item.ID, reply.ID, "convert-ada CON-2 Planned CON-3 Planned +assign +complete +convert")

	// A purged work item leaves its key used.
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", planned.ID), 204, "")
	s.convert(t, adaToken, item.ID, reply.ID, firstKey, s.list.ID, "", 404, "NOT_FOUND")
	s.requireFollowUp(t, adaToken, item.ID, reply.ID, "convert-ada CON-3 Planned +assign +complete +convert")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
	if got := s.source(t, s.owner, other.ID); got != nil {
		t.Errorf("the source is %+v, want none after its purge", got)
	}
}

func testConversionRace(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "convert-racing", "RACE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	request := sent{"POST", "work-items/" + item.ID + "/comments/" + root.ID + "/work-items", conversion(firstKey, s.list.ID, "")}
	if got := s.race(t, [2]sent{request, request}); got != [2]int{201, 201} {
		t.Errorf("the conversions answer %v, want both the work item", got)
	}
	s.requireFollowUp(t, s.owner, item.ID, root.ID, "nobody RACE-2 Planned +assign +convert")
	if got := s.foundItems(t, s.owner, ""); len(got) != 2 {
		t.Errorf("the project has %d work items, want the source and one more", len(got))
	}
}

func testRefusedConversions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "convert-refused", "REF")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	closed := s.team.list(t, next, "Closed", "")
	guest, member := s.roles(t)["Guest"], s.roles(t)["Member"]
	ada, adaToken := s.member(t, "convert-refused-ada")
	s.assign(t, s.project.ID, ada, member)
	s.assign(t, next.ID, ada, guest)
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	s.settle(t)
	s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
	s.settle(t)
	requireIntact := func(when string) {
		t.Helper()
		s.requireFollowUp(t, adaToken, item.ID, root.ID, "convert-refused-ada +assign +complete +convert")
		s.requireThreads(t, adaToken, item.ID, "root")
		s.requireCounts(t, adaToken, inboxCounts{All: 1, Unread: 1, AssignedComments: 1})
		if got := s.foundItems(t, s.owner, ""); len(got) != 1 {
			t.Errorf("after %s there are %d work items, want only the source", when, len(got))
		}
	}

	seen := a.audited(t)
	s.convert(t, adaToken, item.ID, root.ID, firstKey, closed.ID, "", 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "comment.convert", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+item.ID+`", "list_id": "`+closed.ID+`", "comment_id": "`+root.ID+`"}`)
	requireIntact("a forbidden destination")
	s.convert(t, adaToken, item.ID, root.ID, firstKey, unknownID, "", 404, "NOT_FOUND")
	field := s.field(t, "environment", "Environment", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(field, true, true, ""))
	_, b := s.convert(t, adaToken, item.ID, root.ID, firstKey, s.list.ID, "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.environment")
	requireIntact("a missing required field")
	_, b = s.convert(t, adaToken, item.ID, root.ID, firstKey, s.list.ID, `"customFields":{"environment":"Test"},"statusId":"`+s.flow.status(t, "Done")+`"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "statusId")
	requireIntact("a status in which no work starts")

	// The key of a refused conversion is free.
	planned, _ := s.convert(t, adaToken, item.ID, root.ID, firstKey, s.list.ID, `"customFields":{"environment":"Test"}`, 201, "")

	// Without the source there is no conversion, not even a former one.
	s.replace(t, s.owner, s.project.ID, ada, nil, []workspaceRole{member}, 200, "")
	s.convert(t, adaToken, item.ID, root.ID, firstKey, s.list.ID, "", 404, "NOT_FOUND")
	s.convert(t, adaToken, item.ID, root.ID, secondKey, closed.ID, "", 404, "NOT_FOUND")
	s.complete(t, adaToken, "PUT", item.ID, root.ID, 404, "NOT_FOUND")
	s.requireCounts(t, adaToken, inboxCounts{})
	s.requireInbox(t, adaToken, "assigned_comments")

	s.shelve(t, s.owner, item, true, 200, "")
	s.convert(t, s.owner, item.ID, root.ID, secondKey, closed.ID, "", 409, "WORK_ITEM_ARCHIVED")
	if again, _ := s.convert(t, s.owner, item.ID, root.ID, firstKey, s.list.ID, "", 201, ""); again.ID != planned.ID {
		t.Errorf("the retry answers %+v, want the first work item", again)
	}
}

func testConvertedText(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "convert-text", "TXT")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	place := s.team.list(t, next, "Place", "")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "convert-text-ada", member)
	bob, _ := s.member(t, "convert-text-bob")
	s.assign(t, s.project.ID, bob, member)
	item := s.newItem(t, s.list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	aMention, bMention, link := "[@Ada](mention:"+ada+")", "[@Bob](mention:"+bob+")", "(attachment:"+file.ID+")"
	for name, c := range map[string]struct{ body, want string }{
		"people and files": {"Hi " + aMention + " and " + bMention + ", see [the **notes**]" + link + "!", "Hi " + aMention + " and @Bob, see the **notes**!"},
		"a picture":        {"![plan]" + link, "plan"},
		"a title":          {`[plan](attachment:` + file.ID + ` "Read \) it") [site](https://example.test)`, "plan [site](https://example.test)"},
		"code":             {"`" + bMention + "` " + bMention, "`" + bMention + "` @Bob"},
		"lines":            {"> - [two\n>   lines]" + link + "\n> - " + bMention + "\n\nend", "> - two\n>   lines\n> - @Bob\n\nend"},
		"an address":       {"<mention:" + bob + ">.", "mention:" + bob + "."},
		"escaped brackets": {`[a \] b]` + link + "\n" + bMention, `a \] b` + "\n@Bob"},
	} {
		t.Run(name, func(t *testing.T) {
			said := s.said(t, s.owner, item.ID, "", c.body)
			got, _ := s.convert(t, s.owner, item.ID, said.ID, firstKey, place.ID, "", 201, "")
			if *got.Description != c.want {
				t.Errorf("the description is %q, want %q", *got.Description, c.want)
			}
		})
	}
	// An edited text gets the same treatment, and an assignee may view the new work item.
	said := s.said(t, s.owner, item.ID, "", "root")
	got, _ := s.convert(t, s.owner, item.ID, said.ID, firstKey, place.ID, `"description":`+jsonOf("Ask "+bMention+" or "+aMention), 201, "")
	if want := "Ask @Bob or " + aMention; *got.Description != want {
		t.Errorf("the description is %q, want %q", *got.Description, want)
	}
}

func testConversionLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "convert-links", "FROM")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	place := s.team.list(t, next, "Place", "")
	guest := s.roles(t)["Guest"]
	hereID, here := s.member(t, "convert-links-here")
	s.assign(t, s.project.ID, hereID, guest)
	thereID, there := s.member(t, "convert-links-there")
	s.assign(t, next.ID, thereID, guest)
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	planned, _ := s.convert(t, s.owner, item.ID, root.ID, firstKey, place.ID, "", 201, "")

	s.requireFollowUp(t, s.owner, item.ID, root.ID, "nobody INTO-1 Planned +assign +convert")
	s.requireFollowUp(t, here, item.ID, root.ID, "nobody +assign +convert")
	if got := s.source(t, there, planned.ID); got != nil {
		t.Errorf("a guest of the destination sees the source %+v, want nothing", got)
	}
	apiHTTP(t, s.base, "GET", s.commentPath(item.ID, "/comments/"+root.ID+"/thread"), "", there, 404, "NOT_FOUND")
	deletion := s.discard(t, s.owner, "work_item", planned.ID)
	s.requireFollowUp(t, s.owner, item.ID, root.ID, "nobody +assign +convert")
	s.convert(t, s.owner, item.ID, root.ID, firstKey, place.ID, "", 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	deletion = s.discard(t, s.owner, "work_item", item.ID)
	if got := s.source(t, s.owner, planned.ID); got != nil {
		t.Errorf("the source is %+v, want none in the Trash", got)
	}
	s.restore(t, s.owner, deletion, "", 204, "")
	if got := s.source(t, s.owner, planned.ID); got == nil || got.ItemKey != "FROM-1" {
		t.Errorf("the source is %+v, want FROM-1 again", got)
	}
}

func testLiveAssignments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "charge-live", "LIVE")
	ada, adaToken := s.member(t, "charge-live-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	s.settle(t)
	w := watch(t, a.base, adaToken, s.w.ID)
	event := `{"type":"comments","workspaceId":"` + s.w.ID + `","changed":["` + item.ID + `"]}`
	s.charge(t, s.owner, item.ID, root.ID, ada, 200, "")
	// Ada follows the work item from now on.
	w.expectChanged(t, s.team, item)
	w.expect(t, event)
	for _, change := range []func(){
		func() { s.complete(t, s.owner, "PUT", item.ID, root.ID, 200, "") },
		func() { s.charge(t, s.owner, item.ID, root.ID, "", 200, "") },
	} {
		change()
		w.expect(t, event)
	}
}
