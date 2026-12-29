package migration_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Deln0r/ygo"

	"grindstone/tests/support"
)

// pageSource returns the page that the work item names as its origin.
func (s team) pageSource(t *testing.T, token, itemID string) *sourcePage {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", token, 200, "")
	return decoded[struct{ SourcePage *sourcePage }](t, b).SourcePage
}

func testPageFollowUps(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-charge", "WCH")
	on, member := onPage(s.page), s.roles(t)["Member"]
	ada, adaToken := s.member(t, "wiki-charge-ada", member)
	bob, bobToken := s.member(t, "wiki-charge-bob")
	s.assign(t, s.project.ID, bob, member)
	editor := s.openEditor(t, a.base, s.owner, s.page)
	editor.save(t, paragraph("Check the numbers"))
	root, _ := s.remark(t, s.owner, editor.selection(t, spot{0, 10}, spot{0, 17}), "**Which** [@Ada](mention:"+ada+")", 201, "")
	s.settle(t)

	s.charge(t, s.owner, on, root.ID, bob, 200, "")
	s.requireFollowUp(t, s.owner, on, root.ID, "wiki-charge-bob +assign +complete +convert")
	s.complete(t, bobToken, "PUT", on, root.ID, 200, "")
	s.requireFollowUp(t, bobToken, on, root.ID, "wiki-charge-bob done +assign +complete +convert")
	s.complete(t, bobToken, "DELETE", on, root.ID, 200, "")
	s.charge(t, s.owner, on, root.ID, "", 200, "")
	s.complete(t, bobToken, "PUT", on, root.ID, 404, "NOT_FOUND")
	s.charge(t, s.owner, on, root.ID, bob, 200, "")
	s.settle(t)
	s.requireInbox(t, bobToken, "assigned_comments", `assigned_comment by wiki-charge on the page Plan: comment_assigned "Which @wiki-charge-ada" | assigned_comment by wiki-charge on the page Plan: comment_assigned "Which @wiki-charge-ada"`)

	// Two requests with one key meet, and make one work item.
	request := sent{"POST", on + "/comments/" + root.ID + "/work-items", conversion(firstKey, s.list.ID, "")}
	if got := s.race(t, [2]sent{request, request}); got != [2]int{201, 201} {
		t.Errorf("the conversions answer %v, want both the work item", got)
	}
	s.requireFollowUp(t, bobToken, on, root.ID, "wiki-charge-bob WCH-1 Planned +assign +complete +convert")
	planned, _ := s.convert(t, bobToken, on, root.ID, firstKey, s.list.ID, `"description":"Other"`, 201, "")
	if planned.Key != "WCH-1" || *planned.Description != "**Which** [@Ada](mention:"+ada+")" {
		t.Errorf("the retry answers %+v, want the first work item with the text of the comment", planned)
	}
	if got := s.foundItems(t, s.owner, ""); len(got) != 1 {
		t.Errorf("there are %d work items, want 1", len(got))
	}
	source := s.pageSource(t, adaToken, planned.ID)
	if source == nil || source.ID != s.page.ID || source.Title != "Plan" || source.Comment == nil || source.Comment.ID != root.ID || source.Comment.ThreadID != root.ID || source.Passage != nil {
		t.Errorf("the source is %+v, want the comment on the page", source)
	}
	if got := s.source(t, adaToken, planned.ID); got != nil {
		t.Errorf("the work item also names the source %+v, want only the page", got)
	}

	// After a revocation nothing about the page is left, and no conversion, not even a former one.
	s.replace(t, s.owner, s.project.ID, bob, nil, []workspaceRole{member}, 200, "")
	s.requireInbox(t, bobToken, "assigned_comments")
	s.requireCounts(t, bobToken, inboxCounts{})
	s.convert(t, bobToken, on, root.ID, secondKey, s.list.ID, "", 404, "NOT_FOUND")
	s.convert(t, bobToken, on, root.ID, firstKey, s.list.ID, "", 404, "NOT_FOUND")
	s.complete(t, bobToken, "PUT", on, root.ID, 404, "NOT_FOUND")
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	if got := s.pageSource(t, adaToken, planned.ID); got != nil {
		t.Errorf("without access to the page the source is %+v, want none", got)
	}
	seen := a.audited(t)
	s.share(t, s.owner, s.page, "restricted", []string{selecting(ada)}, 200, "")
	s.convert(t, adaToken, on, root.ID, secondKey, s.list.ID, "", 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "comment.convert", "failure AUTH_FORBIDDEN "+s.w.ID+` {"list_id": "`+s.list.ID+`", "page_id": "`+s.page.ID+`", "comment_id": "`+root.ID+`"}`)
	// Who is assigned may follow up without the right to comment.
	s.charge(t, s.owner, on, root.ID, ada, 200, "")
	if made, _ := s.convert(t, adaToken, on, root.ID, secondKey, s.list.ID, "", 201, ""); made.Key != "WCH-2" {
		t.Errorf("the assignee made %s, want WCH-2", made.Key)
	}
}

func testWorkFromSelection(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-select", "WSE")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	place := s.team.list(t, next, "Place", "")
	_, reader := s.member(t, "wiki-select-reader", s.role(t, "Planner", all("page.view", "work_item.view", "work_item.create")...))
	outsiderID, outsider := s.member(t, "wiki-select-outsider")
	s.assign(t, next.ID, outsiderID, s.roles(t)["Member"])
	editor := s.openEditor(t, a.base, s.owner, s.page)
	editor.save(t, paragraph("Order the *new* parts today"))
	selection := editor.selection(t, spot{0, 6}, spot{0, 21})
	path := s.path(onPage(s.page) + "/work-items")
	body := func(key, listID string) string {
		return `{"conversionKey":"` + key + `","listId":"` + listID + `","title":"Order parts","passage":` + selection + `}`
	}

	// A view of the page and the right to create work are enough. The page stays as it is.
	b, _ := apiHTTP(t, s.base, "POST", path, body(firstKey, place.ID), reader, 201, "")
	made := decoded[workItem](t, b)
	b, _ = apiHTTP(t, s.base, "POST", path, body(firstKey, s.list.ID), reader, 201, "")
	if again := decoded[workItem](t, b); made.Key != "INTO-1" || made.Title != "Order parts" || again.ID != made.ID {
		t.Errorf("created %+v and then %+v, want INTO-1 twice", made, again)
	}
	s.requireContent(t, s.page, 1, "Order the *new* parts today")
	source := s.pageSource(t, reader, made.ID)
	if source == nil || source.ID != s.page.ID || source.Title != "Plan" || source.Comment != nil || source.Passage == nil || source.Passage.Quote != "the *new* parts" {
		t.Fatalf("the source is %+v, want the selected text", source)
	}
	where := s.commentPath(onPage(s.page), "/passages/"+source.Passage.ID)
	editor.save(t, typed(0, 0, "Now "))
	b, _ = apiHTTP(t, s.base, "GET", where, "", reader, 200, "")
	if got := decoded[*passage](t, b); got.String() != `"the *new* parts" at 11-26 "the *new* parts"` {
		t.Errorf("the source is at %s", got)
	}
	// Whoever sees only the work item learns nothing of the page.
	if got := s.pageSource(t, outsider, made.ID); got != nil {
		t.Errorf("without access to the page the source is %+v, want none", got)
	}
	apiHTTP(t, s.base, "GET", where, "", outsider, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "POST", path, body(secondKey, place.ID), outsider, 404, "NOT_FOUND")
	_, guest := s.member(t, "wiki-select-guest", s.roles(t)["Guest"])
	apiHTTP(t, s.base, "POST", path, body(secondKey, place.ID), guest, 403, "AUTH_FORBIDDEN")
	b, _ = apiHTTP(t, s.base, "POST", path, strings.Replace(body(secondKey, place.ID), selection, `{"start":"AAAA","end":"AAAA"}`, 1), reader, 400, "VALIDATION_FAILED")
	requireFields(t, b, "passage")
	if got := s.foundItems(t, s.owner, ""); len(got) != 1 {
		t.Errorf("there are %d work items, want only the first", len(got))
	}
	// Whoever loses the page sees the work item without its source, and repeats nothing with the key.
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	if got := s.pageSource(t, reader, made.ID); got != nil {
		t.Errorf("once the page is private the source is %+v, want none", got)
	}
	apiHTTP(t, s.base, "GET", where, "", reader, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "POST", path, body(firstKey, place.ID), reader, 404, "NOT_FOUND")
	if got := s.pageSource(t, s.owner, made.ID); got == nil || got.Passage == nil || got.Passage.Quote != "the *new* parts" {
		t.Errorf("the owner of the page sees the source %+v, want the selected text", got)
	}
	s.share(t, s.owner, s.page, "inherited", nil, 200, "")
	b, _ = apiHTTP(t, s.base, "POST", path, body(firstKey, place.ID), reader, 201, "")
	if again := decoded[workItem](t, b); again.ID != made.ID {
		t.Errorf("with the page back, the key leads to %+v, want the first work item", again)
	}
	// A purged work item leaves its key used.
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", made.ID), 204, "")
	apiHTTP(t, s.base, "POST", path, body(firstKey, place.ID), reader, 404, "NOT_FOUND")

	// The request can fill in the new work item.
	b, _ = apiHTTP(t, s.base, "POST", path, strings.Replace(body(secondKey, place.ID), "{", `{"description":"Soon","reviewLink":"https://acme.internal/parts","dueDate":"2030-01-02",`, 1), s.owner, 201, "")
	if full := decoded[workItem](t, b); *full.Description != "Soon" || *full.DueDate != "2030-01-02" || *full.ReviewLink != "https://acme.internal/parts" {
		t.Errorf("created %+v, want the description, the link and the date of the request", full)
	}
}

// followsPage reads whether the owner of token follows the page.
func (s discussedPage) followsPage(t *testing.T, token string) bool {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.commentPath(onPage(s.page), "/subscription"), "", token, 200, "")
	return decoded[struct{ IsFollowing bool }](t, b).IsFollowing
}

func testPageInbox(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-inbox", "WIN")
	on, member := onPage(s.page), s.roles(t)["Member"]
	ada, adaToken := s.member(t, "wiki-inbox-ada", member)
	bob, bobToken := s.member(t, "wiki-inbox-bob")
	s.assign(t, s.project.ID, bob, member)
	_, cleoToken := s.member(t, "wiki-inbox-cleo", member)
	if !s.followsPage(t, s.owner) || s.followsPage(t, cleoToken) {
		t.Error("want only the creator to follow a new page")
	}
	s.follow(t, cleoToken, "PUT", on, 200, "")

	root := s.said(t, adaToken, on, "", "Ready?")
	s.settle(t)
	reply := s.said(t, s.owner, on, root.ID, "Ask [@Bob](mention:"+bob+")")
	s.settle(t)
	if !s.followsPage(t, adaToken) || !s.followsPage(t, bobToken) {
		t.Error("want whoever comments and whoever is mentioned to follow the page")
	}
	const asked = `by wiki-inbox on the page Plan: commented "Ask @wiki-inbox-bob"`
	s.requireInbox(t, adaToken, "replies", "reply "+asked)
	s.requireInbox(t, bobToken, "mentions", "mention "+asked)
	s.requireInbox(t, cleoToken, "all", "subscribed "+asked+` | subscribed by wiki-inbox-ada on the page Plan: commented "Ready?"`)
	s.requireInbox(t, s.owner, "all", `subscribed by wiki-inbox-ada on the page Plan: commented "Ready?"`)
	entry := s.inbox(t, bobToken, "").Items[0]
	if n := entry.Notifications[0]; entry.GroupKey != "thread:"+root.ID || n.Page.ID != s.page.ID || n.Item != nil || n.Comment == nil || n.Comment.ID != reply.ID || n.Comment.ThreadID != root.ID {
		t.Errorf("the entry is %+v, want links to the reply on the page", entry)
	}
	s.sort(t, bobToken, `{"groupKeys":["thread:`+root.ID+`"],"isRead":true}`, inboxCounts{All: 0})

	// Whoever stopped hears only what is about them.
	s.follow(t, cleoToken, "DELETE", on, 200, "")
	done := s.mark(t, adaToken, "PUT", "resolution", on, root.ID, 200, "")
	s.settle(t)
	s.requireInbox(t, bobToken, "all", `subscribed by wiki-inbox-ada on the page Plan: thread_resolved "Ready?" | mention `+asked)
	if got := s.inbox(t, cleoToken, "").Items[0].Count; got != 2 || done.ResolvedAt == nil {
		t.Errorf("Cleo has %d notifications, want the 2 from before", got)
	}

	// The choices for a project count for its pages, also after a move into it.
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	apiHTTP(t, s.base, "PUT", s.path("notification-settings/projects/"+next.ID), `{"events":[`+chosen("replies", "false", "off", "off")+`]}`, adaToken, 200, "")
	s.said(t, s.owner, on, root.ID, "One")
	s.settle(t)
	s.shift(t, s.owner, s.open(t, s.owner, s.page, 200, ""), inProject(next), 200, "")
	s.said(t, s.owner, on, root.ID, "Two")
	s.settle(t)
	// Bob cannot open the page there, so his name is gone from the text.
	s.requireInbox(t, adaToken, "replies", `reply by wiki-inbox on the page Plan: commented "One" | reply by wiki-inbox on the page Plan: commented "Ask @…"`)

	// For him nothing tells even its title, until he can open it again.
	s.requireInbox(t, bobToken, "all")
	s.requireCounts(t, bobToken, inboxCounts{})
	s.assign(t, next.ID, bob, member)
	s.requireCounts(t, bobToken, inboxCounts{All: 2, Unread: 2})
	s.share(t, s.owner, s.page, "restricted", []string{selecting(ada)}, 200, "")
	s.requireInbox(t, bobToken, "all")
	s.requireCounts(t, bobToken, inboxCounts{})
	s.requireInbox(t, cleoToken, "all")
	s.said(t, s.owner, on, root.ID, "Three")
	s.settle(t)
	s.share(t, s.owner, s.page, "inherited", nil, 200, "")
	s.requireCounts(t, bobToken, inboxCounts{All: 2, Unread: 2})

	// A deleted comment takes its notifications along.
	s.unsay(t, s.owner, on, reply.ID, 204, "")
	s.requireInbox(t, bobToken, "mentions")
}

// mentioning is a paragraph that mentions the user.
func mentioning(userID string) string { return inLine(refer("mention", userID)) }

func testPageTextMentions(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-mention", "WME")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "wiki-mention-ada", member)
	_, bobToken := s.member(t, "wiki-mention-bob", member)
	hiddenID, hidden := s.member(t, "wiki-mention-hidden")
	settled := func(query string) {
		t.Helper()
		support.Poll(t, liveLimit, "the upkeep", func() bool { return slices.Equal(s.find(t, s.owner, query), []string{"Plan"}) })
		s.settle(t)
	}
	owner, bob := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, bobToken, s.page)
	owner.save(t, paragraph("Hello"))
	owner.save(t, nodes(t, mentioning(ada)))
	owner.save(t, nodes(t, mentioning(hiddenID)))
	owner.save(t, nodes(t, mentioning(s.w.OwnerID)))
	// Every letter is saved, and the page is read again and again.
	end := uint64(len("Hello"))
	for _, word := range []string{" one", " two", " three"} {
		for _, letter := range word {
			owner.save(t, typed(0, end, string(letter)))
			end++
		}
		settled(strings.TrimSpace(word))
	}
	settled("one%20two%20three")
	const first = `mention by wiki-mention on the page Plan "Hello one two three @… @… @…"`
	s.requireInbox(t, adaToken, "all", first)
	s.requireInbox(t, s.owner, "all")
	entry := s.inbox(t, adaToken, "").Items[0]
	if n := entry.Notifications[0]; entry.GroupKey != "page:"+s.page.ID || n.Page.ID != s.page.ID || n.Comment != nil || !s.followsPage(t, adaToken) {
		t.Errorf("the entry is %+v, want the page, which Ada follows", entry)
	}
	// Whoever cannot open the page hears nothing, also not later.
	s.requireInbox(t, hidden, "all")

	// A block that is written anew brings no news, and another mention does, by whoever wrote it.
	owner.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		f.Delete(txn, 1, 1)
		nodes(t, mentioning(ada)+","+words("moved"))(txn, f)
	})
	settled("moved")
	s.requireInbox(t, adaToken, "all", strings.Replace(first, `"Hello one two three @… @… @…"`, `"Hello one two three @… @… @… moved"`, 1))
	bob.await(t, "the mention", func() bool { return root(bob.doc).Length() == 5 })
	bob.save(t, nodes(t, mentioning(ada)+","+words("again")))
	settled("again")
	const all = `"Hello one two three @… @… @… moved @… again"`
	s.requireInbox(t, adaToken, "all", "mention by wiki-mention-bob on the page Plan "+all+" | mention by wiki-mention on the page Plan "+all)

	s.share(t, s.owner, s.page, "private", nil, 200, "")
	s.requireInbox(t, adaToken, "all")
	s.requireCounts(t, adaToken, inboxCounts{})
}

func testPagePush(t *testing.T, a identityAdmin, service *pushService) {
	s := a.newDiscussedPage(t, "wiki-push", "WPU")
	on := onPage(s.page)
	ada, token := s.member(t, "wiki-push-ada", s.roles(t)["Member"])
	s.settings(t, token, `{"events":[`+chosen("mentions", "true", "off", "immediate")+`]}`)
	apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/wiki"), token, 204, "")
	c := s.said(t, s.owner, on, "", "private words [@Ada](mention:"+ada+")")
	s.settle(t)
	stored, came := s.inbox(t, token, "?view=mentions").Items[0].Notifications[0], service.take()
	// Neither the title of the page nor its text shows on a locked screen.
	want := `{"title":"Page","body":"wiki-push mentioned you","language":"en","url":"https://work.acme.internal/wiki-push/pages/` + s.page.ID + `?comment=` + c.ID + `","tag":"` + stored.ID + `"}`
	if len(came) != 1 || !sameJSON(t, []byte(came[0].Content), want) {
		t.Errorf("the browser got %+v, want %s", came, want)
	}
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, mentioning(ada)))
	support.Poll(t, liveLimit, "the mention in the text", func() bool { came = service.take(); return len(came) == 1 })
	if !strings.Contains(came[0].Content, `"url":"https://work.acme.internal/wiki-push/pages/`+s.page.ID+`"`) {
		t.Errorf("the message is %s, want a link to the page", came[0].Content)
	}
	// A revocation before the message leaves keeps it here.
	a.state.DelayEvents(t, "notification.push")
	s.said(t, s.owner, on, "", "[@Ada](mention:"+ada+")")
	s.settle(t)
	event := a.state.LatestEventOf(t, "notification.push")
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	s.requirePushExpired(t, service, event)
}

func testPageReminders(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-remind", "WRE")
	on := onPage(s.page)
	_, token := s.member(t, "wiki-remind-ada", s.roles(t)["Member"])
	root := s.said(t, s.owner, on, "", "**When** is it?")
	source := func(members string) string { return `"source":{"pageId":"` + s.page.ID + `"` + members + `}` }
	page, _ := s.remind(t, token, at("2031-05-01T00:00", "UTC")+`,"note":"Read",`+source(""), 201, "")
	said, _ := s.remind(t, token, at("2031-05-02T00:00", "UTC")+","+source(`,"commentId":"`+root.ID+`"`), 201, "")
	const reading, answering = `"Read" at 2031-05-01T00:00 UTC about a page Plan`, `"" at 2031-05-02T00:00 UTC about a comment Plan "When is it?"`
	s.requireReminders(t, token, reading, answering)
	s.requireReminders(t, s.owner)

	item, secret := s.newItem(t, s.list.ID, "Ship", ""), s.newPage(t, s.owner, "Secret", inProject(s.project)+`,"visibility":"private"`)
	for _, c := range []string{`"source":{"pageId":"` + secret.ID + `"}`, `"source":{"pageId":"` + unknownID + `"}`, source(`,"commentId":"` + unknownID + `"`),
		`"source":{"itemId":"` + item.ID + `","commentId":"` + root.ID + `"}`} {
		_, b := s.remind(t, token, at("2031-05-01T00:00", "UTC")+","+c, 400, "VALIDATION_FAILED")
		requireFields(t, b, "source")
	}
	s.remind(t, token, at("2031-05-01T00:00", "UTC")+","+source(`,"itemId":"`+item.ID+`"`), 400, "VALIDATION_FAILED")

	s.arrive(t, token, 1, page.ID)
	s.requireInbox(t, token, "reminders", "reminder "+reading)
	// A revocation leaves the note and the kind, before and after the delivery.
	s.share(t, s.owner, s.page, "private", nil, 200, "")
	s.requireReminders(t, token, `"" at 2031-05-02T00:00 UTC about a comment out of reach`)
	s.arrive(t, token, 2, said.ID)
	s.requireInbox(t, token, "reminders", `reminder "" at 2031-05-02T00:00 UTC about a comment out of reach`, `reminder "Read" at 2031-05-01T00:00 UTC about a page out of reach`)
	s.share(t, s.owner, s.page, "inherited", nil, 200, "")
	s.requireInbox(t, token, "reminders", "reminder "+answering, "reminder "+reading)
}

func testPlacedPageDiscussions(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-placed", "WPL")
	below := s.newPage(t, s.owner, "Below", inPage(s.page))
	on := onPage(below)
	ada, token := s.member(t, "wiki-placed-ada", s.roles(t)["Member"])
	editor := s.openEditor(t, a.base, s.owner, below)
	editor.save(t, paragraph("Some words"))
	inner := discussedPage{s.workplace, below}
	root, _ := inner.remark(t, s.owner, editor.selection(t, spot{0, 5}, spot{0, 10}), "Look [@Ada](mention:"+ada+")", 201, "")
	s.said(t, token, on, root.ID, "Yes")
	s.charge(t, s.owner, on, root.ID, ada, 200, "")
	planned, _ := s.convert(t, token, on, root.ID, firstKey, s.list.ID, "", 201, "")
	s.remind(t, token, at("2031-05-01T00:00", "UTC")+`,"note":"Read","source":{"pageId":"`+below.ID+`","commentId":"`+root.ID+`"}`, 201, "")
	s.settle(t)
	before := inboxCounts{All: 2, Unread: 2, Mentions: 1, AssignedComments: 1}
	s.requireCounts(t, token, before)

	// A move takes everything along.
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	s.shift(t, s.owner, below, inProject(next), 200, "")
	s.requireThreads(t, token, on, "Look [@Ada](mention:"+ada+") [Yes]")
	inner.requirePassage(t, root.ID, `"words" at 6-11 "words"`)
	s.requireCounts(t, token, before)
	s.shift(t, s.owner, s.open(t, s.owner, below, 200, ""), inPage(s.page), 200, "")

	// In the Trash nothing tells of it, with the page above as with the page itself, and it all comes back.
	deletion := s.discard(t, s.owner, "page", s.page.ID)
	apiHTTP(t, s.base, "GET", s.commentPath(on, "/comment-threads"), "", s.owner, 404, "NOT_FOUND")
	s.say(t, s.owner, on, "", "late", 404, "NOT_FOUND")
	s.requireCounts(t, token, inboxCounts{})
	s.requireReminders(t, token, `"Read" at 2031-05-01T00:00 UTC about a comment out of reach`)
	if got := s.pageSource(t, token, planned.ID); got != nil {
		t.Errorf("the source in the Trash is %+v, want none", got)
	}
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireThreads(t, token, on, "Look [@Ada](mention:"+ada+") [Yes]")
	s.requireCounts(t, token, before)
	s.requireReminders(t, token, `"Read" at 2031-05-01T00:00 UTC about a comment Below "Look @wiki-placed-ada"`)
	if got := s.pageSource(t, token, planned.ID); got == nil || got.Title != "Below" {
		t.Errorf("the restored source is %+v, want the page", got)
	}

	// The purge leaves the work item and the note of the reminder.
	s.purge(t, s.owner, s.discard(t, s.owner, "page", s.page.ID), 204, "")
	s.requireCounts(t, token, inboxCounts{})
	s.requireReminders(t, token, `"Read" at 2031-05-01T00:00 UTC about a comment out of reach`)
	if got := s.readItem(t, token, planned.ID); got.Key != "WPL-1" || s.pageSource(t, token, planned.ID) != nil {
		t.Errorf("the work item is %+v, want it without a source", got)
	}
	// An account that took part everywhere can go.
	after := s.newPage(t, s.owner, "After", inProject(s.project))
	left := s.said(t, token, onPage(after), "", "bye")
	s.charge(t, token, onPage(after), left.ID, ada, 200, "")
	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	if got := s.threads(t, s.owner, onPage(after), "").Items[0]; got.Comment.Author != nil || got.Comment.Body != "bye" {
		t.Errorf("left is %+v, want the text without Ada", got)
	}
}

func testLivePageDiscussions(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-live", "WLI")
	on, secret := onPage(s.page), s.newPage(t, s.owner, "Secret", inProject(s.project)+`,"visibility":"private"`)
	_, guest := s.member(t, "wiki-live-guest", s.roles(t)["Guest"])
	w := watch(t, a.base, guest, s.w.ID)
	event := `{"type":"page_comments","workspaceId":"` + s.w.ID + `","changed":["` + s.page.ID + `"]}`
	s.said(t, s.owner, onPage(secret), "", "psst")
	root := s.said(t, s.owner, on, "", "root")
	w.expect(t, event)
	s.react(t, s.owner, "PUT", on, root.ID, "heart", 200, "")
	w.expect(t, event)
	s.mark(t, s.owner, "PUT", "resolution", on, root.ID, 200, "")
	w.expect(t, event)
	// Only whoever begins to follow learns of that.
	s.follow(t, s.owner, "DELETE", on, 200, "")
	s.follow(t, guest, "PUT", on, 200, "")
	w.expectPages(t, s.team, []wikiPage{s.page}, nil)
	s.unsay(t, s.owner, on, root.ID, 204, "")
	w.expect(t, event)
}
