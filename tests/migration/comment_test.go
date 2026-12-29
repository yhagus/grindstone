package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

type textMention struct{ UserID, Name string }

type textAttachment struct{ AttachmentID, Name string }

type commentReaction struct {
	Reaction string
	Count    int
	IsMine   bool
}

// comment is a part of a discussion as one reader sees it.
type comment struct {
	ID, ThreadID                                      string
	Author                                            *person
	Automation                                        *automationSource
	Body                                              string
	Mentions                                          []textMention
	Attachments                                       []textAttachment
	Reactions                                         []commentReaction
	IsEdited, IsDeleted, CanEdit, CanDelete, CanReact bool
	CreatedAt, UpdatedAt                              time.Time
}

type commentReplies struct {
	Items                      []comment
	PreviousCursor, NextCursor string
}

type commentThread struct {
	Comment                      comment
	Replies                      commentReplies
	ReplyCount                   int
	IsPinned, CanPin, CanResolve bool
	ResolvedAt                   *time.Time
	ResolvedBy                   *person
	Passage                      *passage
}

type commentThreads struct {
	Items      []commentThread
	NextCursor string
	CanComment bool
}

// String describes the thread as its text, its state and its replies in brackets.
func (d commentThread) String() string {
	text := d.Comment.Body
	if d.Comment.IsDeleted {
		text = "deleted"
	}
	if d.IsPinned {
		text += " pinned"
	}
	if d.ResolvedAt != nil {
		text += " resolved"
	}
	if d.ReplyCount > 0 {
		text += " " + d.Replies.String()
	}
	return text
}

func (r commentReplies) String() string {
	bodies := make([]string, len(r.Items))
	for n, c := range r.Items {
		bodies[n] = c.Body
	}
	return "[" + strings.Join(bodies, " ") + "]"
}

// testComments discusses work items on a server of its own.
func testComments(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a thread", func(t *testing.T) { testDiscussedItem(t, a) })
	t.Run("pages", func(t *testing.T) { testCommentPages(t, a) })
	t.Run("deletion", func(t *testing.T) { testDeletedComments(t, a) })
	t.Run("reactions", func(t *testing.T) { testCommentReactions(t, a) })
	t.Run("moderation", func(t *testing.T) { testModeratedComments(t, a) })
	t.Run("refused comments", func(t *testing.T) { testRefusedComments(t, a) })
	t.Run("references of comments", func(t *testing.T) { testCommentReferences(t, a) })
	t.Run("references of descriptions", func(t *testing.T) { testDescriptionReferences(t, a) })
	t.Run("a guest of one project", func(t *testing.T) { testCommentingGuest(t, a) })
	t.Run("work that is set aside", func(t *testing.T) { testCommentsSetAside(t, a) })
	t.Run("the end of an account", func(t *testing.T) { testLastingComments(t, a) })
	t.Run("live", func(t *testing.T) { testLiveComments(t, a) })
}

// onPage names a page for the helpers of discussions, which otherwise take the ID of a work item.
func onPage(p wikiPage) string { return "pages/" + p.ID }

// commentPath returns a path below the work item with the ID, or below the page that onPage names.
func (s team) commentPath(subject, rest string) string {
	if !strings.HasPrefix(subject, "pages/") {
		subject = "work-items/" + subject
	}
	return s.path(subject + rest)
}

// say asks for a comment of the owner of token, in the thread with threadID unless that is empty.
func (s team) say(t *testing.T, token, itemID, threadID, body string, status int, code string) (comment, []byte) {
	t.Helper()
	request := `{"body":` + jsonOf(body)
	if threadID != "" {
		request += `,"threadId":"` + threadID + `"`
	}
	b, _ := apiHTTP(t, s.base, "POST", s.commentPath(itemID, "/comments"), request+"}", token, status, code)
	return decoded[comment](t, b), b
}

// said is say for a comment that has to work.
func (s team) said(t *testing.T, token, itemID, threadID, body string) comment {
	t.Helper()
	c, _ := s.say(t, token, itemID, threadID, body, 201, "")
	return c
}

// rephrase asks for another body of the comment that the owner of token last saw in from.
func (s team) rephrase(t *testing.T, token, itemID string, from comment, body string, status int, code string) (comment, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.commentPath(itemID, "/comments/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`","body":`+jsonOf(body)+`}`, token, status, code)
	return decoded[comment](t, b), b
}

func (s team) unsay(t *testing.T, token, itemID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.commentPath(itemID, "/comments/"+id), "", token, status, code)
}

// react gives a reaction with PUT, or takes it away with DELETE.
func (s team) react(t *testing.T, token, method, itemID, id, reaction string, status int, code string) comment {
	t.Helper()
	b, _ := apiHTTP(t, s.base, method, s.commentPath(itemID, "/comments/"+id+"/reactions/"+reaction), "", token, status, code)
	return decoded[comment](t, b)
}

// mark changes the state of a thread, pin or resolution, with PUT or DELETE.
func (s team) mark(t *testing.T, token, method, state, itemID, id string, status int, code string) commentThread {
	t.Helper()
	b, _ := apiHTTP(t, s.base, method, s.commentPath(itemID, "/comments/"+id+"/"+state), "", token, status, code)
	return decoded[commentThread](t, b)
}

func (s team) threads(t *testing.T, token, itemID, query string) commentThreads {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.commentPath(itemID, "/comment-threads"+query), "", token, 200, "")
	return decoded[commentThreads](t, b)
}

func (s team) threadAround(t *testing.T, token, itemID, id string, status int, code string) commentThread {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.commentPath(itemID, "/comments/"+id+"/thread"), "", token, status, code)
	return decoded[commentThread](t, b)
}

func (s team) repliesOf(t *testing.T, token, itemID, id, query string) commentReplies {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.commentPath(itemID, "/comments/"+id+"/replies"+query), "", token, 200, "")
	return decoded[commentReplies](t, b)
}

// requireThreads requires the discussion that the owner of token sees, as String writes it.
func (s team) requireThreads(t *testing.T, token, itemID string, want ...string) {
	t.Helper()
	got := []string{}
	for _, d := range s.threads(t, token, itemID, "").Items {
		got = append(got, d.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the threads are %q, want %q", got, want)
	}
}

func testDiscussedItem(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk", "TALK")
	ada, adaToken := s.member(t, "talk-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	if empty := s.threads(t, adaToken, item.ID, ""); len(empty.Items) != 0 || !empty.CanComment {
		t.Errorf("a new work item has %+v, want nothing and a right to comment", empty)
	}
	events := a.state.CountEvents(t, "comment.created")
	root := s.said(t, s.owner, item.ID, "", " **When** do we ship? ")
	if root.ThreadID != root.ID || root.Body != "**When** do we ship?" || root.Author == nil || *root.Author != (person{s.w.OwnerID, "talk"}) ||
		root.IsEdited || root.IsDeleted || !root.CanEdit || !root.CanDelete || !root.CanReact || root.CreatedAt.IsZero() || !root.CreatedAt.Equal(root.UpdatedAt) {
		t.Errorf("wrote %+v, want a thread of the owner", root)
	}
	reply := s.said(t, adaToken, item.ID, root.ID, "Monday")
	if reply.ThreadID != root.ID || reply.ID == root.ID || *reply.Author != (person{ada, "talk-ada"}) {
		t.Errorf("replied %+v, want a reply of Ada in the thread", reply)
	}
	s.requireThreads(t, s.owner, item.ID, "**When** do we ship? [Monday]")
	if got := a.state.CountEvents(t, "comment.created"); got != events+2 {
		t.Errorf("the comments left %d events, want 2", got-events)
	}

	edited, _ := s.rephrase(t, adaToken, item.ID, reply, "Tuesday", 200, "")
	if edited.Body != "Tuesday" || !edited.IsEdited || !edited.UpdatedAt.After(reply.UpdatedAt) || !edited.CreatedAt.Equal(reply.CreatedAt) {
		t.Errorf("edited to %+v, want the other text", edited)
	}
	s.rephrase(t, adaToken, item.ID, reply, "Wednesday", 409, "COMMENT_CHANGED")
	if same, _ := s.rephrase(t, adaToken, item.ID, edited, "Tuesday", 200, ""); !same.UpdatedAt.Equal(edited.UpdatedAt) {
		t.Error("an edit without a change gave the comment another date")
	}
	if got := a.state.CountEvents(t, "comment.edited"); got != 1 {
		t.Errorf("the edits left %d events, want 1", got)
	}

	resolved := s.mark(t, s.owner, "PUT", "resolution", item.ID, root.ID, 200, "")
	if resolved.ResolvedAt == nil || resolved.ResolvedBy == nil || *resolved.ResolvedBy != (person{s.w.OwnerID, "talk"}) || resolved.ReplyCount != 1 {
		t.Errorf("resolved as %+v, want it done by the owner", resolved)
	}
	if again := s.mark(t, s.owner, "PUT", "resolution", item.ID, root.ID, 200, ""); !again.ResolvedAt.Equal(*resolved.ResolvedAt) {
		t.Error("resolving twice changed the date")
	}
	s.requireThreads(t, adaToken, item.ID, "**When** do we ship? resolved [Tuesday]")
	if open := s.mark(t, s.owner, "DELETE", "resolution", item.ID, root.ID, 200, ""); open.ResolvedAt != nil || open.ResolvedBy != nil {
		t.Errorf("reopened as %+v, want it open", open)
	}
	s.unsay(t, adaToken, item.ID, reply.ID, 204, "")
	s.requireItemHistory(t, adaToken, item.ID, "comment_deleted by talk-ada", "thread_reopened by talk", "thread_resolved by talk", "commented by talk-ada", "commented by talk", s.createdLine(t, item.ID))
	if got := s.readItem(t, s.owner, item.ID); !got.UpdatedAt.Equal(item.UpdatedAt) {
		t.Error("the discussion gave the work item another date")
	}
	event := a.state.LatestOutboxEvent(t)
	support.Poll(t, 30*time.Second, "the delivery of the last event", func() bool {
		e, _ := a.state.OutboxEvent(t, event)
		return e.State == "delivered"
	})
}

// createdLine returns the oldest entry of the history.
func (s team) createdLine(t *testing.T, itemID string) string {
	t.Helper()
	entries, _ := s.history(t, s.owner, itemID, "limit=100")
	return entries[len(entries)-1].describe()
}

func testCommentPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-pages", "PAGE")
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Other", "")
	var roots, replies []comment
	for n := range 5 {
		roots = append(roots, s.said(t, s.owner, item.ID, "", fmt.Sprintf("t%d", n+1)))
	}
	for n := range 25 {
		replies = append(replies, s.said(t, s.owner, item.ID, roots[1].ID, fmt.Sprintf("r%d", n+1)))
	}
	s.mark(t, s.owner, "PUT", "pin", item.ID, roots[0].ID, 200, "")
	if pinned := s.mark(t, s.owner, "PUT", "pin", item.ID, roots[2].ID, 200, ""); !pinned.IsPinned {
		t.Errorf("pinned as %+v, want it pinned", pinned)
	}
	first := s.threads(t, s.owner, item.ID, "?limit=2")
	s.unsay(t, s.owner, item.ID, roots[0].ID, 204, "") // The cursor is about this one.
	second := s.threads(t, s.owner, item.ID, "?limit=2&cursor="+first.NextCursor)
	third := s.threads(t, s.owner, item.ID, "?limit=2&cursor="+second.NextCursor)
	got := fmt.Sprint(first.Items, second.Items, third.Items, third.NextCursor == "")
	if want := "[t3 pinned t1 pinned] [t5 t4] [t2 [r21 r22 r23 r24 r25]] true"; got != want {
		t.Errorf("the pages are %s, want %s", got, want)
	}

	busy := third.Items[0]
	if busy.ReplyCount != 25 || busy.Replies.NextCursor != "" {
		t.Errorf("the thread is %+v, want 25 replies and none after the latest", busy)
	}
	earlier := s.repliesOf(t, s.owner, item.ID, roots[1].ID, "?limit=15&cursor="+busy.Replies.PreviousCursor)
	oldest := s.repliesOf(t, s.owner, item.ID, roots[1].ID, "?limit=15&cursor="+earlier.PreviousCursor)
	if earlier.Items[0].Body != "r6" || earlier.Items[14].Body != "r20" || earlier.NextCursor != "" || oldest.String() != "[r1 r2 r3 r4 r5]" || oldest.PreviousCursor != "" {
		t.Errorf("before the latest are %s and %s, want r6 to r20 and r1 to r5", earlier, oldest)
	}
	begun := s.repliesOf(t, s.owner, item.ID, roots[1].ID, "?limit=2")
	if next := s.repliesOf(t, s.owner, item.ID, roots[1].ID, "?limit=2&cursor="+begun.NextCursor); begun.String() != "[r1 r2]" || next.String() != "[r3 r4]" || next.PreviousCursor != "" {
		t.Errorf("the replies begin with %s and %s, want r1 to r4", begun, next)
	}

	// A link to one reply shows it with its neighbors.
	around := s.threadAround(t, s.owner, item.ID, strings.ToUpper(replies[12].ID), 200, "")
	if items := around.Replies.Items; around.Comment.ID != roots[1].ID || len(items) != 21 || items[0].Body != "r3" || items[10].ID != replies[12].ID || items[20].Body != "r23" {
		t.Errorf("around r13 is %s, want r3 to r23", around)
	}
	if last := s.repliesOf(t, s.owner, item.ID, roots[1].ID, "?cursor="+around.Replies.NextCursor); last.String() != "[r24 r25]" || last.NextCursor != "" {
		t.Errorf("after them come %s, want r24 and r25", last)
	}
	if before := s.repliesOf(t, s.owner, item.ID, roots[1].ID, "?cursor="+around.Replies.PreviousCursor); before.String() != "[r1 r2]" {
		t.Errorf("before them come %s, want r1 and r2", before)
	}
	if latest := s.threadAround(t, s.owner, item.ID, roots[1].ID, 200, ""); latest.String() != "t2 [r21 r22 r23 r24 r25]" {
		t.Errorf("the thread itself is %s, want its latest replies", latest)
	}

	s.threadAround(t, s.owner, other.ID, roots[1].ID, 404, "NOT_FOUND")
	s.threadAround(t, s.owner, item.ID, unknownID, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "GET", s.commentPath(item.ID, "/comments/"+replies[0].ID+"/replies"), "", s.owner, 404, "NOT_FOUND")
	for path, cursor := range map[string]string{"/comment-threads": busy.Replies.PreviousCursor, "/comments/" + roots[3].ID + "/replies": busy.Replies.PreviousCursor, "/comments/" + roots[1].ID + "/replies": "nonsense"} {
		b, _ := apiHTTP(t, s.base, "GET", s.commentPath(item.ID, path+"?cursor="+cursor), "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "cursor")
	}
}

func testDeletedComments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-deleting", "GONE")
	_, ada := s.member(t, "talk-deleting-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	alone, root := s.said(t, s.owner, item.ID, "", "alone"), s.said(t, ada, item.ID, "", "secret [@Owner](mention:"+s.w.OwnerID+")")
	first, second := s.said(t, s.owner, item.ID, root.ID, "first"), s.said(t, ada, item.ID, root.ID, "second")
	s.react(t, s.owner, "PUT", item.ID, root.ID, "heart", 200, "")
	s.mark(t, s.owner, "PUT", "pin", item.ID, root.ID, 200, "")
	s.unsay(t, s.owner, item.ID, alone.ID, 204, "")
	s.unsay(t, s.owner, item.ID, alone.ID, 404, "NOT_FOUND")
	s.unsay(t, ada, item.ID, root.ID, 204, "")

	s.requireThreads(t, s.owner, item.ID, "deleted [first second]")
	left := s.threads(t, s.owner, item.ID, "").Items[0]
	if c := left.Comment; c.ID != root.ID || c.Body != "" || c.Author != nil || len(c.Mentions)+len(c.Reactions) != 0 || c.IsEdited || c.CanEdit || c.CanDelete || c.CanReact || left.CanPin || !left.CanResolve {
		t.Errorf("left is %+v, want only the place of the comment", left)
	}
	s.unsay(t, s.owner, item.ID, root.ID, 404, "NOT_FOUND")
	s.rephrase(t, ada, item.ID, root, "back", 404, "NOT_FOUND")
	s.react(t, ada, "PUT", item.ID, root.ID, "heart", 404, "NOT_FOUND")
	s.mark(t, s.owner, "PUT", "pin", item.ID, root.ID, 404, "NOT_FOUND")
	// The thread goes on, but nobody is its author any more.
	s.mark(t, ada, "PUT", "resolution", item.ID, root.ID, 403, "AUTH_FORBIDDEN")
	third := s.said(t, ada, item.ID, root.ID, "third")
	s.unsay(t, s.owner, item.ID, first.ID, 204, "")
	s.unsay(t, ada, item.ID, third.ID, 204, "")
	s.requireThreads(t, ada, item.ID, "deleted [second]")
	s.unsay(t, ada, item.ID, second.ID, 204, "")
	s.requireThreads(t, ada, item.ID)
	s.threadAround(t, ada, item.ID, root.ID, 404, "NOT_FOUND")
}

func testCommentReactions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-reacting", "LIKE")
	_, ada := s.member(t, "talk-reacting-ada", s.roles(t)["Guest"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	c := s.said(t, s.owner, item.ID, "", "Done")
	require := func(got comment, want ...commentReaction) {
		t.Helper()
		if !slices.Equal(got.Reactions, want) {
			t.Errorf("the reactions are %+v, want %+v", got.Reactions, want)
		}
	}
	s.react(t, s.owner, "PUT", item.ID, c.ID, "rocket", 200, "")
	s.react(t, ada, "PUT", item.ID, c.ID, "thumbs_up", 200, "")
	require(s.react(t, ada, "PUT", item.ID, c.ID, "thumbs_up", 200, ""), commentReaction{"thumbs_up", 1, true}, commentReaction{"rocket", 1, false})
	require(s.react(t, s.owner, "PUT", item.ID, c.ID, "thumbs_up", 200, ""), commentReaction{"thumbs_up", 2, true}, commentReaction{"rocket", 1, true})
	s.react(t, ada, "DELETE", item.ID, c.ID, "thumbs_up", 200, "")
	require(s.react(t, ada, "DELETE", item.ID, c.ID, "thumbs_up", 200, ""), commentReaction{"thumbs_up", 1, false}, commentReaction{"rocket", 1, false})
	s.react(t, ada, "PUT", item.ID, c.ID, "poop", 400, "VALIDATION_FAILED")
	if got := s.threads(t, ada, item.ID, "").Items[0].Comment; got.IsEdited || !got.UpdatedAt.Equal(c.UpdatedAt) {
		t.Errorf("the reactions edited the comment: %+v", got)
	}
}

func testModeratedComments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-moderating", "MOD")
	roles := s.roles(t)
	_, ada := s.member(t, "talk-moderating-ada", roles["Member"])
	_, bob := s.member(t, "talk-moderating-bob", roles["Member"])
	_, admin := s.member(t, "talk-moderating-admin", roles["Admin"])
	_, reader := s.member(t, "talk-moderating-reader", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	_, warden := s.member(t, "talk-moderating-warden", s.role(t, "Warden", all("folder.view", "work_item.view", "comment.moderate")...))
	item := s.newItem(t, s.list.ID, "Ship", "")
	seen := a.audited(t)
	mine := s.said(t, ada, item.ID, "", "mine")

	theirs := s.threads(t, bob, item.ID, "").Items[0]
	if theirs.CanPin || theirs.CanResolve || theirs.Comment.CanEdit || theirs.Comment.CanDelete || !theirs.Comment.CanReact {
		t.Errorf("Bob may do %+v with the thread of Ada, want only a reaction", theirs)
	}
	s.rephrase(t, bob, item.ID, mine, "his", 403, "AUTH_FORBIDDEN")
	s.unsay(t, bob, item.ID, mine.ID, 403, "AUTH_FORBIDDEN")
	s.mark(t, bob, "PUT", "resolution", item.ID, mine.ID, 403, "AUTH_FORBIDDEN")
	s.mark(t, ada, "PUT", "pin", item.ID, mine.ID, 403, "AUTH_FORBIDDEN")
	s.mark(t, ada, "PUT", "resolution", item.ID, mine.ID, 200, "")
	s.mark(t, admin, "DELETE", "resolution", item.ID, mine.ID, 200, "")

	if got := s.threads(t, reader, item.ID, ""); got.CanComment || got.Items[0].Comment.CanReact || got.Items[0].CanResolve {
		t.Errorf("a reader may do %+v, want nothing", got)
	}
	s.say(t, reader, item.ID, "", "me too", 403, "AUTH_FORBIDDEN")
	s.react(t, reader, "PUT", item.ID, mine.ID, "heart", 403, "AUTH_FORBIDDEN")

	// A moderator without the right to comment keeps order and takes no part.
	s.say(t, warden, item.ID, "", "order", 403, "AUTH_FORBIDDEN")
	s.react(t, warden, "PUT", item.ID, mine.ID, "heart", 403, "AUTH_FORBIDDEN")
	s.mark(t, warden, "PUT", "pin", item.ID, mine.ID, 200, "")
	s.mark(t, warden, "PUT", "resolution", item.ID, mine.ID, 200, "")
	kept, _ := s.rephrase(t, warden, item.ID, mine, "kept", 200, "")
	if kept.Author == nil || kept.Author.Name != "talk-moderating-ada" || kept.Body != "kept" || !kept.IsEdited {
		t.Errorf("moderated to %+v, want the text of the moderator and Ada as the author", kept)
	}
	s.requireThreads(t, bob, item.ID, "kept pinned resolved")
	if got := s.mark(t, warden, "DELETE", "pin", item.ID, mine.ID, 200, ""); got.IsPinned {
		t.Error("the thread is still pinned")
	}
	s.unsay(t, warden, item.ID, mine.ID, 204, "")
	s.requireThreads(t, bob, item.ID)

	about := " " + s.w.ID + " "
	details := `{"item_id": "` + item.ID + `", "comment_id": "` + mine.ID + `"}`
	requireAudit(t, a, seen, "comment.update", "failure AUTH_FORBIDDEN"+about+details, "success"+about+details)
	requireAudit(t, a, seen, "comment.delete", "failure AUTH_FORBIDDEN"+about+details, "success"+about+details)
	requireAudit(t, a, seen, "comment.resolve", "failure AUTH_FORBIDDEN"+about+details)
	requireAudit(t, a, seen, "comment.pin", "failure AUTH_FORBIDDEN"+about+details)
}

func testRefusedComments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-refusing", "NOPE")
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Other", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	reply := s.said(t, s.owner, item.ID, root.ID, "reply")
	for name, body := range map[string]string{"nothing": "", "blanks": " \n ", "too much": strings.Repeat("a", 20001), "a NUL": "a\x00b"} {
		_, b := s.say(t, s.owner, item.ID, "", body, 400, "VALIDATION_FAILED")
		if !strings.Contains(string(b), `"field":"body"`) {
			t.Errorf("%s is refused with %s, want a failure on body", name, b)
		}
	}
	s.said(t, s.owner, other.ID, "", strings.Repeat("a", 20000))
	for name, threadID := range map[string]string{"a reply": reply.ID, "an unknown comment": unknownID} {
		_, b := s.say(t, s.owner, item.ID, threadID, name, 400, "VALIDATION_FAILED")
		requireField(t, b, "threadId")
	}
	_, b := s.say(t, s.owner, other.ID, root.ID, "elsewhere", 400, "VALIDATION_FAILED")
	requireField(t, b, "threadId")
	s.mark(t, s.owner, "PUT", "pin", item.ID, reply.ID, 404, "NOT_FOUND")
	s.mark(t, s.owner, "PUT", "resolution", item.ID, reply.ID, 404, "NOT_FOUND")
	s.unsay(t, s.owner, other.ID, root.ID, 404, "NOT_FOUND")
	s.say(t, s.owner, unknownID, "", "nowhere", 404, "NOT_FOUND")
	s.requireThreads(t, s.owner, item.ID, "root [reply]")
}

func testCommentReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-naming", "REF")
	member := s.roles(t)["Member"]
	adaID, _ := s.member(t, "talk-naming-ada", member)
	blindID, _ := s.member(t, "talk-naming-blind")
	disabledID, _ := s.member(t, "talk-naming-disabled", member)
	a.state.SetIdentityEnabled(t, disabledID, "staff", false)
	strangerID := a.create(t, "talk-naming-stranger").ID
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Other", "")
	file, foreign := s.attach(t, s.owner, item.ID, "notes.txt", "hello"), s.attach(t, s.owner, other.ID, "plans.txt", "hello")
	pending := s.reserve(t, s.owner, item.ID, "pending.txt", 5, 201, "")
	mention := func(id string) string { return "[@Somebody](mention:" + id + ")" }

	named := s.said(t, s.owner, item.ID, "", mention(strings.ToUpper(adaID))+" twice "+mention(adaID)+" see [it](attachment:"+file.ID+")")
	if !slices.Equal(named.Mentions, []textMention{{adaID, "talk-naming-ada"}}) || !slices.Equal(named.Attachments, []textAttachment{{file.ID, "notes.txt"}}) {
		t.Errorf("named %+v and %+v, want Ada and the file once", named.Mentions, named.Attachments)
	}
	refusals := map[string]bool{}
	for name, body := range map[string]string{
		"somebody who sees nothing": mention(blindID), "a disabled member": mention(disabledID), "a stranger": mention(strangerID), "nobody": mention(unknownID), "no ID": mention("ada"),
		"an indented line": "text\n\n    " + mention(blindID), "HTML": "<div>\n" + mention(blindID) + "\n</div>", "a bare address": "<mention:" + blindID + ">",
		"a file of another work item": "[x](attachment:" + foreign.ID + ")", "a pending file": "[x](attachment:" + pending.ID + ")", "no file": "![x](attachment:" + unknownID + ")",
	} {
		_, b := s.say(t, s.owner, item.ID, "", body, 400, "VALIDATION_FAILED")
		requireField(t, b, "body")
		refusals[string(b)] = true
		if s.rephrase(t, s.owner, item.ID, named, named.Body+" "+body, 400, "VALIDATION_FAILED"); t.Failed() {
			t.Fatalf("%s is not refused", name)
		}
	}
	if len(refusals) != 2 {
		t.Errorf("the refusals are %v, want one for people and one for files", refusals)
	}
	if code := s.said(t, s.owner, item.ID, "", "`"+mention(blindID)+"`\n\n```\n"+mention(blindID)+"\n```\n\n[Ada][1]\n\n[1]: mention:"+blindID); len(code.Mentions) != 0 {
		t.Errorf("code and a definition mention %+v, want nobody", code.Mentions)
	}

	if indented := s.said(t, s.owner, item.ID, "", "First\n\n    "+mention(adaID)); !slices.Equal(indented.Mentions, []textMention{{adaID, "talk-naming-ada"}}) {
		t.Errorf("an indented line mentions %+v, want Ada", indented.Mentions)
	}

	// What leads nowhere any more keeps its place in the text and does not stop an edit.
	s.replace(t, s.owner, s.w.ID, adaID, nil, []workspaceRole{member}, 200, "")
	later, _ := s.rephrase(t, s.owner, item.ID, named, named.Body+" soon", 200, "")
	if len(later.Mentions) != 0 || len(later.Attachments) != 1 || !strings.HasSuffix(later.Body, " soon") {
		t.Errorf("the edited comment is %+v, want the file and no longer Ada", later)
	}
	s.say(t, s.owner, item.ID, "", mention(adaID), 400, "VALIDATION_FAILED")
}

// describedItem is what a description refers to.
type describedItem struct {
	Description            *string
	DescriptionMentions    *[]textMention
	DescriptionAttachments *[]textAttachment
}

func testDescriptionReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "text-naming", "TEXT")
	member := s.roles(t)["Member"]
	adaID, _ := s.member(t, "text-naming-ada", member)
	blindID, _ := s.member(t, "text-naming-blind")
	narrowID, _ := s.member(t, "text-naming-narrow", s.role(t, "Narrow", grant("view", "ASSIGNED_TO_ME", "")))
	_, partial := s.member(t, "text-naming-partial", s.role(t, "Partial", append(all("folder.view", "work_item.view"), grant("edit_field", "ALL", "description"))...))
	described := func(id string) string { return `"description":"See [@x](mention:` + id + `)"` }
	read := func(token, id string) describedItem {
		t.Helper()
		b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+id), "", token, 200, "")
		return decoded[describedItem](t, b)
	}

	_, b := s.addItem(t, s.owner, s.list.ID, "Refused", described(blindID), 400, "VALIDATION_FAILED")
	requireField(t, b, "description")
	_, b = s.addItem(t, s.owner, s.list.ID, "Refused", `"description":"[x](attachment:`+unknownID+`)"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "description")
	item, b := s.addItem(t, s.owner, s.list.ID, "Ship", described(adaID), 201, "")
	if got := decoded[describedItem](t, b); got.DescriptionMentions == nil || !slices.Equal(*got.DescriptionMentions, []textMention{{adaID, "text-naming-ada"}}) || got.DescriptionAttachments == nil || len(*got.DescriptionAttachments) != 0 {
		t.Errorf("created %s, want Ada and no file", b)
	}
	if got := read(partial, item.ID); got.Description != nil || got.DescriptionMentions != nil || got.DescriptionAttachments != nil {
		t.Errorf("somebody who may not view the description gets %+v", got)
	}

	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	item, b = s.editItem(t, s.owner, item, `"description":"[x](attachment:`+file.ID+`) [@x](mention:`+adaID+`)"`, 200, "")
	if got := decoded[describedItem](t, b); len(*got.DescriptionAttachments) != 1 || (*got.DescriptionAttachments)[0] != (textAttachment{file.ID, "notes.txt"}) {
		t.Errorf("edited to %s, want the file", b)
	}
	_, b = s.editItem(t, s.owner, item, described(blindID), 400, "VALIDATION_FAILED")
	requireField(t, b, "description")
	// Whoever is assigned in the same change can view the work item afterwards.
	s.editItem(t, s.owner, item, described(narrowID), 400, "VALIDATION_FAILED")
	item, _ = s.editItem(t, s.owner, item, described(narrowID)+`,"assignees":["`+narrowID+`"]`, 200, "")

	// What is there already stays, but an answer does not tell it to somebody who may not view it.
	item, _ = s.editItem(t, s.owner, item, `"assignees":[]`, 200, "")
	item, _ = s.editItem(t, s.owner, item, `"description":"Still [@x](mention:`+narrowID+`)"`, 200, "")
	if got := read(s.owner, item.ID); len(*got.DescriptionMentions) != 0 {
		t.Errorf("the description mentions %+v, want nobody who cannot view the work item", *got.DescriptionMentions)
	}
	s.editItem(t, partial, item, described(narrowID), 400, "VALIDATION_FAILED")

	// Several work items: the file belongs to one of them.
	second := s.newItem(t, s.list.ID, "Second", "")
	s.refuseItems(t, s.owner, `"description":"[x](attachment:`+file.ID+`)"`, []workItem{item, second}, "items.1.description VALIDATION_FAILED: Refer to completed files of the work item")
	s.editItems(t, s.owner, described(adaID), item, second)
	if got := read(s.owner, second.ID); len(*got.DescriptionMentions) != 1 {
		t.Errorf("the second one mentions %+v, want Ada", *got.DescriptionMentions)
	}

	// A draft keeps any text. The creation from it does not.
	apiHTTP(t, s.base, "POST", s.path("work-item-drafts"), `{"listId":"`+s.list.ID+`","values":{"title":"Draft",`+described(blindID)+`}}`, s.owner, 201, "")
}

func testCommentingGuest(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-guest", "FROM")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	place := s.team.list(t, next, "Place", "")
	guest := s.roles(t)["Guest"]
	formerID, former := s.member(t, "talk-guest-former")
	s.assign(t, s.project.ID, formerID, guest)
	latterID, latter := s.member(t, "talk-guest-latter")
	s.assign(t, next.ID, latterID, guest)
	item := s.newItem(t, s.list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")

	root := s.said(t, former, item.ID, "", "[@Me](mention:"+formerID+") [it](attachment:"+file.ID+")")
	for _, path := range []string{"/comment-threads", "/comments/" + root.ID + "/thread", "/comments/" + root.ID + "/replies"} {
		apiHTTP(t, s.base, "GET", s.commentPath(item.ID, path), "", latter, 404, "NOT_FOUND")
	}
	s.say(t, latter, item.ID, "", "hello", 404, "NOT_FOUND")
	s.say(t, latter, item.ID, root.ID, "hello", 404, "NOT_FOUND")
	s.react(t, latter, "PUT", item.ID, root.ID, "heart", 404, "NOT_FOUND")
	s.unsay(t, latter, item.ID, root.ID, 404, "NOT_FOUND")
	s.say(t, former, item.ID, "", "[@You](mention:"+latterID+")", 400, "VALIDATION_FAILED")

	// The discussion follows the work item, and so do the rights.
	s.moveOne(t, place.ID, item)
	apiHTTP(t, s.base, "GET", s.commentPath(item.ID, "/comment-threads"), "", former, 404, "NOT_FOUND")
	s.unsay(t, former, item.ID, root.ID, 404, "NOT_FOUND")
	s.said(t, latter, item.ID, root.ID, "[@Me](mention:"+latterID+")")
	moved := s.threads(t, latter, item.ID, "").Items[0]
	if len(moved.Comment.Mentions) != 0 || !slices.Equal(moved.Comment.Attachments, []textAttachment{{file.ID, "notes.txt"}}) || !slices.Equal(moved.Replies.Items[0].Mentions, []textMention{{latterID, "talk-guest-latter"}}) {
		t.Errorf("after the move the thread is %+v, want the file and only who can view it", moved)
	}
}

func testCommentsSetAside(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-aside", "SIDE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, s.owner, item.ID, "", "root")
	requireClosed := func(code string) {
		t.Helper()
		read := s.threads(t, s.owner, item.ID, "")
		if d := read.Items[0]; read.CanComment || d.CanPin || d.CanResolve || d.Comment.CanEdit || d.Comment.CanDelete || d.Comment.CanReact {
			t.Errorf("with %s the owner may do %+v, want nothing", code, read)
		}
		s.say(t, s.owner, item.ID, "", "late", 409, code)
		s.rephrase(t, s.owner, item.ID, root, "late", 409, code)
		s.react(t, s.owner, "PUT", item.ID, root.ID, "heart", 409, code)
		s.mark(t, s.owner, "PUT", "pin", item.ID, root.ID, 409, code)
		s.mark(t, s.owner, "PUT", "resolution", item.ID, root.ID, 409, code)
		s.unsay(t, s.owner, item.ID, root.ID, 409, code)
	}
	item, _ = s.shelve(t, s.owner, item, true, 200, "")
	requireClosed("WORK_ITEM_ARCHIVED")
	item, _ = s.shelve(t, s.owner, item, false, 200, "")
	p := s.archive(t, s.owner, s.project, true, 200, "")
	requireClosed("PROJECT_ARCHIVED")
	s.archive(t, s.owner, p, false, 200, "")

	s.said(t, s.owner, item.ID, root.ID, "reply")
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	apiHTTP(t, s.base, "GET", s.commentPath(item.ID, "/comment-threads"), "", s.owner, 404, "NOT_FOUND")
	s.say(t, s.owner, item.ID, "", "late", 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireThreads(t, s.owner, item.ID, "root [reply]")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
	apiHTTP(t, s.base, "GET", s.commentPath(item.ID, "/comments/"+root.ID+"/thread"), "", s.owner, 404, "NOT_FOUND")
}

func testLastingComments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-lasting", "LAST")
	ada, token := s.member(t, "talk-lasting-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	root := s.said(t, token, item.ID, "", "root")
	reply := s.said(t, s.owner, item.ID, root.ID, "[@Ada](mention:"+ada+")")
	s.react(t, token, "PUT", item.ID, reply.ID, "eyes", 200, "")
	s.mark(t, token, "PUT", "resolution", item.ID, root.ID, 200, "")
	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	left := s.threads(t, s.owner, item.ID, "").Items[0]
	if left.Comment.Body != "root" || left.Comment.Author != nil || left.ResolvedAt == nil || left.ResolvedBy != nil || len(left.Replies.Items[0].Mentions)+len(left.Replies.Items[0].Reactions) != 0 {
		t.Errorf("left is %+v, want the texts without Ada", left)
	}
}

func testLiveComments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "talk-live", "LIVE")
	hidden, _ := s.team.project(t, s.owner, "HIDE", selects(s.flow.ID), 201, "")
	guestID, guest := s.member(t, "talk-live-guest")
	s.assign(t, s.project.ID, guestID, s.roles(t)["Guest"])
	item, secret := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.team.list(t, hidden, "Hidden", "").ID, "Secret", "")
	w := watch(t, a.base, guest, s.w.ID)
	event := `{"type":"comments","workspaceId":"` + s.w.ID + `","changed":["` + item.ID + `"]}`

	s.said(t, s.owner, secret.ID, "", "psst")
	root := s.said(t, s.owner, item.ID, "", "root")
	w.expect(t, event)
	reply := s.said(t, s.owner, item.ID, root.ID, "reply")
	w.expect(t, event)
	for _, change := range []func(){
		func() { s.rephrase(t, s.owner, item.ID, reply, "again", 200, "") },
		func() { s.react(t, s.owner, "PUT", item.ID, root.ID, "heart", 200, "") },
		func() { s.mark(t, s.owner, "PUT", "pin", item.ID, root.ID, 200, "") },
		func() { s.mark(t, s.owner, "PUT", "resolution", item.ID, root.ID, 200, "") },
		func() { s.unsay(t, s.owner, item.ID, root.ID, 204, "") },
		func() { s.unsay(t, s.owner, item.ID, reply.ID, 204, "") },
	} {
		change()
		w.expect(t, event)
	}
	apiHTTP(t, s.base, "PATCH", s.commentPath(item.ID, ""), `{"updatedAt":"`+written(item.UpdatedAt)+`","title":"Shipped"}`, s.owner, 200, "")
	w.expectChanged(t, s.team, item)
}
