package migration_test

import (
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Deln0r/ygo"

	"grindstone/tests/support"
)

// testPageDiscussions discusses pages, and what leads from them to work and to the inbox, on servers of
// its own.
func testPageDiscussions(t *testing.T) {
	startStorage(t)
	service := startPushService(t)
	settings := append([]string{"PAGE_COMPACT_AFTER=5", "PAGE_UPKEEP_INTERVAL=1s", "WEB_APP_URL=https://work.acme.internal", "VAPID_PRIVATE_KEY=" + vapidKey,
		"VAPID_SUBJECT=mailto:operator@acme.internal", "PUSH_ALLOWED_NETWORKS=127.0.0.0/8", service.trust(t)}, generousLimits...)
	addr, _, _ := startServer(t, settings...)
	a := newRoleAdmin(t, addr)
	t.Run("threads", func(t *testing.T) { testDiscussedPage(t, a) })
	t.Run("rights", func(t *testing.T) { testPageCommentRights(t, a) })
	t.Run("files", func(t *testing.T) { testPageCommentFiles(t, a) })
	t.Run("anchors", func(t *testing.T) { testPageAnchors(t, a) })
	t.Run("refused anchors", func(t *testing.T) { testRefusedPageAnchors(t, a) })
	t.Run("lasting anchors", func(t *testing.T) { testLastingPageAnchors(t, a) })
	t.Run("follow-ups", func(t *testing.T) { testPageFollowUps(t, a) })
	t.Run("work from a selection", func(t *testing.T) { testWorkFromSelection(t, a) })
	t.Run("inbox", func(t *testing.T) { testPageInbox(t, a) })
	t.Run("mentions in the text", func(t *testing.T) { testPageTextMentions(t, a) })
	t.Run("push", func(t *testing.T) { testPagePush(t, a, service) })
	t.Run("reminders", func(t *testing.T) { testPageReminders(t, a) })
	t.Run("trash and moves", func(t *testing.T) { testPlacedPageDiscussions(t, a) })
	t.Run("live", func(t *testing.T) { testLivePageDiscussions(t, a) })
}

// passage is the text of a page to which something refers.
type passage struct {
	ID, Quote string
	Place     *struct {
		Revision, From, To int
		Start, End, Text   string
	}
}

// String describes the passage as its quote and its place.
func (p *passage) String() string {
	switch {
	case p == nil:
		return "the whole page"
	case p.Place == nil:
		return fmt.Sprintf("%q gone", p.Quote)
	default:
		return fmt.Sprintf("%q at %d-%d %q", p.Quote, p.Place.From, p.Place.To, p.Place.Text)
	}
}

// sourcePage is what a work item tells about the page from which it was created.
type sourcePage struct {
	ID, Title string
	Comment   *struct{ ID, ThreadID string }
	Passage   *struct{ ID, Quote string }
}

// discussedPage is a workplace with a page of the owner.
type discussedPage struct {
	workplace
	page wikiPage
}

func (a identityAdmin) newDiscussedPage(t *testing.T, slug, identifier string) discussedPage {
	t.Helper()
	s := a.newWorkplace(t, slug, identifier)
	return discussedPage{s, s.newPage(t, s.owner, "Plan", inProject(s.project))}
}

// spot is a character of the text in a block at the top of a page.
type spot struct{ block, at uint64 }

// selection writes the text from one spot up to another as an editor does: the bytes of
// Y.encodeRelativePosition in Base64, both sticking to what follows.
func (e *editor) selection(t *testing.T, from, to spot) string {
	t.Helper()
	encoded := func(s spot) string {
		text := root(e.doc).Get(s.block).(*ygo.XmlElement).Get(0).(*ygo.XmlText)
		position, err := ygo.CreateRelativePositionFromTypeIndex(text, s.at, 0)
		if err != nil {
			t.Fatal(err)
		}
		b, err := ygo.EncodeRelativePosition(position)
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(b)
	}
	return `{"start":"` + encoded(from) + `","end":"` + encoded(to) + `"}`
}

// remark asks for a thread about a selected text.
func (s discussedPage) remark(t *testing.T, token, selection, body string, status int, code string) (comment, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.commentPath(onPage(s.page), "/comments"), `{"body":`+jsonOf(body)+`,"passage":`+selection+`}`, token, status, code)
	return decoded[comment](t, b), b
}

// requirePassage compares the passage of the thread, as String writes it.
func (s discussedPage) requirePassage(t *testing.T, threadID, want string) {
	t.Helper()
	got := s.threadAround(t, s.owner, onPage(s.page), threadID, 200, "").Passage
	if got.String() != want {
		t.Errorf("the thread is about %s, want %s", got, want)
	}
	if got != nil {
		b, _ := apiHTTP(t, s.base, "GET", s.commentPath(onPage(s.page), "/passages/"+threadID), "", s.owner, 200, "")
		if alone := decoded[*passage](t, b); alone.String() != want || alone.ID != threadID {
			t.Errorf("the passage alone is %s, want %s", alone, want)
		}
	}
}

func testDiscussedPage(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-talk", "WTK")
	ada, adaToken := s.member(t, "wiki-talk-ada", s.roles(t)["Member"])
	on := onPage(s.page)
	if empty := s.threads(t, adaToken, on, ""); len(empty.Items) != 0 || !empty.CanComment {
		t.Errorf("a new page has %+v, want nothing and a right to comment", empty)
	}
	root := s.said(t, s.owner, on, "", "**When** do we ship?")
	if root.ThreadID != root.ID || root.Author == nil || root.Author.Name != "wiki-talk" || !root.CanEdit || !root.CanDelete || !root.CanReact {
		t.Errorf("wrote %+v, want a thread of the owner", root)
	}
	reply := s.said(t, adaToken, on, root.ID, "Ask [@Ada](mention:"+ada+")")
	if !slices.Equal(reply.Mentions, []textMention{{ada, "wiki-talk-ada"}}) {
		t.Errorf("the reply mentions %v, want Ada", reply.Mentions)
	}
	if got := s.react(t, adaToken, "PUT", on, root.ID, "heart", 200, ""); !slices.Equal(got.Reactions, []commentReaction{{"heart", 1, true}}) {
		t.Errorf("the reactions are %v, want one heart", got.Reactions)
	}
	if got := s.react(t, adaToken, "DELETE", on, root.ID, "heart", 200, ""); len(got.Reactions) != 0 {
		t.Errorf("the reactions are %v, want none", got.Reactions)
	}
	s.rephrase(t, adaToken, on, reply, "Tuesday", 200, "")
	s.rephrase(t, adaToken, on, reply, "Wednesday", 409, "COMMENT_CHANGED")
	s.said(t, adaToken, on, "", "Another")
	s.mark(t, s.owner, "PUT", "pin", on, root.ID, 200, "")
	s.mark(t, s.owner, "PUT", "resolution", on, root.ID, 200, "")
	s.requireThreads(t, adaToken, on, "**When** do we ship? pinned resolved [Tuesday]", "Another")
	s.mark(t, s.owner, "DELETE", "resolution", on, root.ID, 200, "")
	s.mark(t, s.owner, "DELETE", "pin", on, root.ID, 200, "")
	s.requireThreads(t, adaToken, on, "Another", "**When** do we ship? [Tuesday]")
	if first := s.threads(t, adaToken, on, "?limit=1"); first.Items[0].Comment.Body != "Another" || s.threads(t, adaToken, on, "?limit=1&cursor="+first.NextCursor).Items[0].Comment.ID != root.ID {
		t.Errorf("the pages begin with %s, want each thread once", first.Items[0])
	}
	if got := s.repliesOf(t, adaToken, on, root.ID, ""); got.String() != "[Tuesday]" {
		t.Errorf("the replies are %s, want Tuesday", got)
	}

	// The discussions of a work item and of another page are apart.
	other, item := s.newPage(t, s.owner, "Other", inProject(s.project)), s.newItem(t, s.list.ID, "Ship", "")
	for _, elsewhere := range []string{onPage(other), item.ID} {
		s.requireThreads(t, s.owner, elsewhere)
		s.threadAround(t, s.owner, elsewhere, root.ID, 404, "NOT_FOUND")
		_, b := s.say(t, s.owner, elsewhere, root.ID, "lost", 400, "VALIDATION_FAILED")
		requireFields(t, b, "threadId")
	}

	s.unsay(t, s.owner, on, root.ID, 204, "")
	s.requireThreads(t, s.owner, on, "Another", "deleted [Tuesday]")
	s.unsay(t, adaToken, on, reply.ID, 204, "")
	s.requireThreads(t, s.owner, on, "Another")
	if got := s.open(t, s.owner, s.page, 200, ""); !got.UpdatedAt.Equal(s.page.UpdatedAt) {
		t.Error("the discussion gave the page another date")
	}
	s.archive(t, s.owner, s.project, true, 200, "")
	s.say(t, s.owner, on, "", "late", 409, "PROJECT_ARCHIVED")
	if closed := s.threads(t, s.owner, on, ""); closed.CanComment || closed.Items[0].CanPin || closed.Items[0].Comment.CanReact {
		t.Errorf("in an archived project the owner may do %+v, want nothing", closed)
	}
}

func testPageCommentRights(t *testing.T, a identityAdmin) {
	s, foreign := a.newDiscussedPage(t, "wiki-rights", "WRI"), a.newTeam(t, "wiki-rights-other")
	on := onPage(s.page)
	guestID, guest := s.member(t, "wiki-rights-guest", s.roles(t)["Guest"])
	readerID, reader := s.member(t, "wiki-rights-reader", s.role(t, "Reader", all("page.view", "comment.create")...))
	_, moderator := s.member(t, "wiki-rights-moderator", s.role(t, "Moderator", all("page.view", "page.comment", "comment.moderate")...))
	root := s.said(t, guest, on, "", "root")

	// To comment on work items is not enough on a page.
	if seen := s.threads(t, reader, on, ""); seen.CanComment || seen.Items[0].Comment.CanReact || seen.Items[0].Comment.Body != "root" {
		t.Errorf("a reader sees %+v, want the comment without a right to answer", seen)
	}
	seen := a.audited(t)
	s.say(t, reader, on, "", "no", 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "comment.create", "failure AUTH_FORBIDDEN "+s.w.ID+` {"page_id": "`+s.page.ID+`"}`)
	s.say(t, reader, on, root.ID, "no", 403, "AUTH_FORBIDDEN")
	s.react(t, reader, "PUT", on, root.ID, "heart", 403, "AUTH_FORBIDDEN")
	s.charge(t, reader, on, root.ID, guestID, 403, "AUTH_FORBIDDEN")
	for _, c := range []struct {
		token, code string
		status      int
	}{{foreign.owner, "NOT_FOUND", 404}, {a.token, "AUTH_FORBIDDEN", 403}, {"", "AUTH_UNAUTHENTICATED", 401}} {
		apiHTTP(t, s.base, "GET", s.commentPath(on, "/comment-threads"), "", c.token, c.status, c.code)
		s.say(t, c.token, on, "", "no", c.status, c.code)
		apiHTTP(t, s.base, "PUT", s.commentPath(on, "/subscription"), "", c.token, c.status, c.code)
	}

	// Others need comment.moderate for what somebody else wrote, but the owner of the page does not.
	mine := s.said(t, moderator, on, "", "mine")
	s.rephrase(t, guest, on, mine, "no", 403, "AUTH_FORBIDDEN")
	s.unsay(t, guest, on, mine.ID, 403, "AUTH_FORBIDDEN")
	s.mark(t, guest, "PUT", "pin", on, root.ID, 403, "AUTH_FORBIDDEN")
	s.mark(t, guest, "PUT", "resolution", on, mine.ID, 403, "AUTH_FORBIDDEN")
	s.mark(t, guest, "PUT", "resolution", on, root.ID, 200, "")
	s.mark(t, moderator, "DELETE", "resolution", on, root.ID, 200, "")
	seen = a.audited(t)
	s.rephrase(t, moderator, on, root, "moderated", 200, "")
	requireAudit(t, a, seen, "comment.update", "success "+s.w.ID+` {"page_id": "`+s.page.ID+`", "comment_id": "`+root.ID+`"}`)

	// The people selected for a restricted page need no role. There page.delete is what moderates.
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID, "page.comment")}, 200, "")
	answer := s.said(t, guest, on, "", "still here")
	s.mark(t, guest, "PUT", "pin", on, root.ID, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", s.commentPath(on, "/comment-threads"), "", moderator, 404, "NOT_FOUND")
	s.unsay(t, moderator, on, answer.ID, 404, "NOT_FOUND")
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID, "page.delete")}, 200, "")
	s.mark(t, guest, "PUT", "pin", on, root.ID, 200, "")
	s.say(t, guest, on, "", "no", 403, "AUTH_FORBIDDEN")
	s.requireThreads(t, s.owner, on, "moderated pinned", "still here", "mine")
	// Whoever cannot open the page cannot be mentioned or asked to follow up.
	_, b := s.say(t, s.owner, on, "", "[@You](mention:"+readerID+")", 400, "VALIDATION_FAILED")
	requireFields(t, b, "body")
	_, b = s.charge(t, s.owner, on, root.ID, readerID, 400, "VALIDATION_FAILED")
	requireFields(t, b, "userId")
}

func testPageCommentFiles(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-files", "WFI")
	on := onPage(s.page)
	guestID, guest := s.member(t, "wiki-files-guest")
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID, "page.comment")}, 200, "")
	// Whoever may comment can add a file for the discussion, without a right to edit the page.
	file := s.attachToPage(t, guest, s.page, "notes.txt", "hello")
	link := func(id string) string { return "[it](attachment:" + id + ")" }
	said := s.said(t, guest, on, "", "See "+link(file.ID))
	if !slices.Equal(said.Attachments, []textAttachment{{file.ID, "notes.txt"}}) {
		t.Errorf("the comment refers to %v, want the file", said.Attachments)
	}
	elsewhere := s.attachToPage(t, s.owner, s.newPage(t, s.owner, "Other", inProject(s.project)), "other.txt", "hello")
	ofItem := s.attach(t, s.owner, s.newItem(t, s.list.ID, "Ship", "").ID, "item.txt", "hello")
	for _, id := range []string{elsewhere.ID, ofItem.ID, unknownID} {
		_, b := s.say(t, s.owner, on, "", link(id), 400, "VALIDATION_FAILED")
		requireFields(t, b, "body")
	}
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID)}, 200, "")
	s.onFile(t, guest, "POST", s.page, "", attachmentBody("no.txt", "text/plain", 5), 403, "AUTH_FORBIDDEN")
}

func testPageAnchors(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-anchors", "WAN")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, paragraph("Ship on Monday 🚀 or later"))
	ada.save(t, paragraph("Then rest"))
	ada.save(t, paragraph("Then go on"))
	// The first character of a page is between the positions 1 and 2, and the rocket has 2 UTF-16 units.
	about, _ := s.remark(t, s.owner, ada.selection(t, spot{0, 8}, spot{0, 17}), "Why then?", 201, "")
	// The ends can come in either order, and in several blocks.
	across, _ := s.remark(t, s.owner, ada.selection(t, spot{2, 4}, spot{1, 5}), "Both?", 201, "")
	whole := s.said(t, s.owner, onPage(s.page), "", "Fine")
	s.requirePassage(t, about.ID, `"Monday 🚀" at 9-18 "Monday 🚀"`)
	s.requirePassage(t, across.ID, `"rest\nThen" at 34-44 "rest\nThen"`)
	s.requirePassage(t, whole.ID, "the whole page")
	apiHTTP(t, s.base, "GET", s.commentPath(onPage(s.page), "/passages/"+whole.ID), "", s.owner, 404, "NOT_FOUND")

	// The passage follows its text through edits before, beside, inside and after it.
	for _, c := range []struct {
		change func(*ygo.TransactionMut, *ygo.XmlFragment)
		want   string
	}{
		{typed(0, 0, "We "), `"Monday 🚀" at 12-21 "Monday 🚀"`},
		{typed(0, 11, "a "), `"Monday 🚀" at 14-23 "Monday 🚀"`},
		{typed(0, 22, "!"), `"Monday 🚀" at 14-23 "Monday 🚀"`},
		{typed(0, 16, "MM"), `"Monday 🚀" at 14-25 "MonMMday 🚀"`},
		{erased(0, 13, 5), `"Monday 🚀" at 14-20 "day 🚀"`},
		{typed(0, 23, " than that"), `"Monday 🚀" at 14-20 "day 🚀"`},
	} {
		ada.save(t, c.change)
		s.requirePassage(t, about.ID, c.want)
	}
	place := s.threadAround(t, s.owner, onPage(s.page), about.ID, 200, "").Passage.Place
	if place.Revision != 9 {
		t.Errorf("the place is that of the revision %d, want 9", place.Revision)
	}
	// An editor that stays open finds it by the relative positions of the answer.
	for encoded, want := range map[string]uint64{place.Start: 13, place.End: 19} {
		b, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		position, err := ygo.DecodeRelativePosition(b)
		if err != nil {
			t.Fatal(err)
		}
		if at, found := ygo.CreateAbsolutePositionFromRelativePosition(ada.doc, position); !found || at.Index != want {
			t.Errorf("the editor finds an end at %d, %t, want %d", at.Index, found, want)
		}
	}

	// The Enter key in front of the passage writes its text anew in another paragraph.
	support.Poll(t, liveLimit, "the upkeep", func() bool { return slices.Equal(s.find(t, s.owner, "than%20that"), []string{"Plan"}) })
	ada.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		erased(0, 13, 26)(txn, f)
		if err := f.InsertXmlElement(txn, 1, "paragraph").InsertXmlText(txn, 0).Insert(txn, 0, "day 🚀! or than that later"); err != nil {
			panic(err)
		}
	})
	s.requirePassage(t, about.ID, `"Monday 🚀" at 16-22 "day 🚀"`)

	// Without its first block the rest of a passage is left, and without its text the quote.
	ada.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) { f.Delete(txn, 1, 2) })
	s.requirePassage(t, across.ID, `"rest\nThen" at 16-20 "Then"`)
	s.requirePassage(t, about.ID, `"Monday 🚀" gone`)
	s.requireThreads(t, s.owner, onPage(s.page), "Fine", "Both?", "Why then?")
	s.said(t, s.owner, onPage(s.page), about.ID, "It was a holiday")
}

func testRefusedPageAnchors(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-astray", "WAS")
	other := s.newPage(t, s.owner, "Other", inProject(s.project))
	ada, away := s.openEditor(t, a.base, s.owner, s.page), s.openEditor(t, a.base, s.owner, other)
	ada.save(t, paragraph("Ship  on Monday"))
	away.save(t, paragraph("Elsewhere"))
	stored := ada.selection(t, spot{0, 6}, spot{0, 8})
	refuse := func(selection string, fields ...string) {
		t.Helper()
		_, b := s.remark(t, s.owner, selection, "lost", 400, "VALIDATION_FAILED")
		requireFields(t, b, fields...)
	}
	refuse(ada.selection(t, spot{0, 3}, spot{0, 3}), "passage")
	refuse(ada.selection(t, spot{0, 4}, spot{0, 6}), "passage")
	refuse(away.selection(t, spot{0, 0}, spot{0, 4}), "passage")
	// What the server has not stored yet, and what is no position.
	changed(t, ada.doc, typed(0, 0, "Do "))
	refuse(ada.selection(t, spot{0, 0}, spot{0, 2}), "passage")
	refuse(`{"start":"AAAA","end":"/////w=="}`, "passage")
	// The name of another root, which the application must not add to the page.
	refuse(`{"start":"AQVvdGhlcgA=","end":"AQVvdGhlcgA="}`, "passage")
	refuse(`{"start":"","end":"AAAA"}`, "passage.start")
	s.requireThreads(t, s.owner, onPage(s.page))
	s.requireContent(t, s.page, 1, "Ship  on Monday")

	root := s.said(t, s.owner, onPage(s.page), "", "root")
	apiHTTP(t, s.base, "POST", s.commentPath(onPage(s.page), "/comments"), `{"body":"no","threadId":"`+root.ID+`","passage":`+stored+`}`, s.owner, 400, "VALIDATION_FAILED")
}

// testLastingPageAnchors keeps passages through the upkeep of their page, a restart and new contents.
func testLastingPageAnchors(t *testing.T, a identityAdmin) {
	s := a.newDiscussedPage(t, "wiki-lasting", "WLA")
	addr, _, stop := startTaggedServer(t, "resourcefixture", append([]string{"PAGE_COMPACT_AFTER=5", "PAGE_UPKEEP_INTERVAL=1s"}, generousLimits...)...)
	base := "http://" + addr
	write := func(blocks ...string) {
		t.Helper()
		apiHTTP(t, base, "PUT", "fixture/"+s.path("pages/"+s.page.ID+"/content"), `{"content":{"type":"doc","content":[`+strings.Join(blocks, ",")+`]}}`, s.owner, 200, "")
	}
	upkeep := func(query string) {
		t.Helper()
		support.Poll(t, liveLimit, "the upkeep", func() bool { return slices.Equal(s.find(t, s.owner, query), []string{"Plan"}) })
	}
	write(words("Intro"), words("Ship on Monday morning"), words("End"))
	ada := s.openEditor(t, a.base, s.owner, s.page)
	about, _ := s.remark(t, s.owner, ada.selection(t, spot{1, 8}, spot{1, 14}), "Why then?", 201, "")
	s.requirePassage(t, about.ID, `"Monday" at 16-22 "Monday"`)

	// The snapshot drops deleted text, also the character at the end of the passage.
	ada.save(t, erased(1, 13, 1))
	for _, letter := range "abcde" {
		ada.save(t, typed(0, 0, string(letter)))
	}
	support.Poll(t, liveLimit, "a compaction", func() bool { return a.state.PageUpdates(t, s.page.ID) == 0 })
	s.requirePassage(t, about.ID, `"Monday" at 21-26 "Monda"`)
	ada.save(t, typed(1, 0, "We "))
	s.requirePassage(t, about.ID, `"Monday" at 24-29 "Monda"`)

	// An earlier version writes the block anew, and its text says where the passage is.
	upkeep("We%20Ship")
	write(words("Intro"), words("Before"), words("Now ship on Monda morning"), words("End"))
	s.requirePassage(t, about.ID, `"Monday" at 28-33 "Monda"`)
	stop()
	addr, _, _ = startServer(t, append([]string{"PAGE_UPKEEP_INTERVAL=1s"}, generousLimits...)...)
	s.base = "http://" + addr
	s.requirePassage(t, about.ID, `"Monday" at 28-33 "Monda"`)
	// It follows its new block from then on.
	upkeep("Now%20ship")
	bo := s.openEditor(t, s.base, s.owner, s.page)
	bo.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) {
		typed(2, 17, "!!")(txn, f)
		typed(2, 12, "??")(txn, f)
	})
	s.requirePassage(t, about.ID, `"Monday" at 30-35 "Monda"`)

	// The same words elsewhere are not the passage, whose surroundings they lack.
	bo.save(t, func(txn *ygo.TransactionMut, f *ygo.XmlFragment) { f.Delete(txn, 2, 1) })
	bo.save(t, paragraph("On Monda or Monda"))
	s.requirePassage(t, about.ID, `"Monday" gone`)
}
