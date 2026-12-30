package migration_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// publication is what a member learns about who else can open something.
type publication struct {
	IsSharingEnabled, IsPublished, IsOpen, CanPublish, CanWithdraw bool
	PublishedAt                                                    *time.Time
	PublishedBy                                                    *struct{ ID, Name string }
	Token                                                          string
}

// String writes what holds, without the token.
func (p publication) String() string {
	var words []string
	for _, c := range []struct {
		holds bool
		word  string
	}{{p.IsSharingEnabled, "sharing"}, {p.IsPublished, "published"}, {p.IsOpen, "open"}, {p.CanPublish, "may-publish"}, {p.CanWithdraw, "may-withdraw"},
		{p.Token != "", "token"}, {p.PublishedAt != nil, "dated"}} {
		if c.holds {
			words = append(words, c.word)
		}
	}
	if p.PublishedBy != nil {
		words = append(words, "by "+p.PublishedBy.Name)
	}
	return strings.Join(words, " ")
}

// testPublications publishes pages on a server of its own, and leaves public sharing off.
func testPublications(t *testing.T) {
	store := startStorage(t)
	addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	var secrets []string
	t.Run("switch", func(t *testing.T) { testPublicSharingSwitch(t, a) })
	t.Run("one page", func(t *testing.T) { secrets = testPublishedPage(t, a) })
	t.Run("content", func(t *testing.T) { testPublishedContent(t, a) })
	t.Run("files", func(t *testing.T) { testPublishedFiles(t, a) })
	t.Run("rights", func(t *testing.T) { testPublishingRights(t, a) })
	t.Run("changed audience", func(t *testing.T) { testPublishedAudience(t, a) })
	t.Run("restricted places", func(t *testing.T) { testPublishedPagePlace(t, a) })
	t.Run("lifecycle", func(t *testing.T) { testPublishedLifecycle(t, a) })
	t.Run("accounts that end", func(t *testing.T) { testPublishersGone(t, a) })
	a.allowPublic(t, false, 0)

	logs := stop()
	requireNoLinks(t, logs, store, nil)
	for _, secret := range secrets {
		if secret == "" || strings.Contains(logs, secret) {
			t.Error("the log has the token of a link")
		}
	}
	t.Run("limit", func(t *testing.T) { testPublicLimit(t) })
}

// allowPublic turns public sharing on or off and requires how many publications there are.
func (a identityAdmin) allowPublic(t *testing.T, enabled bool, publications int) {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "PUT", "settings/public-sharing", enabledBody(enabled), a.token, 200, "")
	got := decoded[struct {
		Enabled          bool
		PublicationCount int
	}](t, b)
	if got.Enabled != enabled || got.PublicationCount != publications {
		t.Errorf("public sharing is %+v, want %t with %d publications", got, enabled, publications)
	}
}

// publish publishes a page as the owner of token and returns the token of the link.
func (s team) publish(t *testing.T, token string, p wikiPage, status int, code string) string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("pages/"+p.ID+"/publish"), "", token, status, code)
	return decoded[struct{ Publication publication }](t, b).Publication.Token
}

func (s team) unpublish(t *testing.T, token string, p wikiPage, status int, code string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("pages/"+p.ID+"/withdraw"), "", token, status, code)
	if got := decoded[struct{ Publication publication }](t, b).Publication; got.IsPublished || got.IsOpen || got.Token != "" {
		t.Errorf("a withdrawn page is %q", got)
	}
}

// requirePublication compares what the owner of token learns about the audience of a page.
func (s team) requirePublication(t *testing.T, token string, p wikiPage, want string) publication {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID), "", token, 200, "")
	got := decoded[struct{ Publication publication }](t, b).Publication
	if got.String() != want {
		t.Errorf("the publication of %s is %q, want %q", p.Title, got, want)
	}
	return got
}

// requirePublicationHistory compares who published and withdrew what has the path below the workspace, the latest first.
func (s team) requirePublicationHistory(t *testing.T, token, resource string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(resource+"/publications"), "", token, 200, "")
	got := []string{}
	for _, e := range decoded[[]struct {
		Action string
		At     time.Time
		By     *person
	}](t, b) {
		line := e.Action
		if e.By != nil {
			line += " by " + e.By.Name
		}
		if since := time.Since(e.At); since < 0 || since > time.Minute {
			t.Errorf("%s at %s", line, e.At)
		}
		got = append(got, line)
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

// requirePublications is requirePublicationHistory for a page.
func (s team) requirePublications(t *testing.T, token string, p wikiPage, want ...string) {
	t.Helper()
	s.requirePublicationHistory(t, token, "pages/"+p.ID, want...)
}

type publicPage struct {
	Title       string
	Content     json.RawMessage
	Attachments []struct {
		ID, Name, ContentType string
		SizeBytes             int64
	}
}

// askPublic makes a request without an account and requires headers that keep the answer to the reader.
func askPublic(t *testing.T, base, path, body string) (*http.Response, []byte) {
	t.Helper()
	res, b := send(t, "POST", base+"/api/v1/public/"+path, body)
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("%s has Cache-Control %q, want no-store", path, got)
	}
	if got := res.Header.Get("X-Robots-Tag"); got != "noindex" {
		t.Errorf("%s has X-Robots-Tag %q, want noindex", path, got)
	}
	return res, b
}

// readPublic opens the page behind a link without an account.
func readPublic(t *testing.T, base, link string) (publicPage, string) {
	t.Helper()
	res, b := askPublic(t, base, "pages/read", `{"token":"`+link+`"}`)
	if res.StatusCode != 200 {
		t.Fatalf("the public page = %d %s, want 200", res.StatusCode, b)
	}
	return decoded[publicPage](t, b), string(b)
}

// requireClosed requires that the link and its files answer like one that nobody issued.
func requireClosed(t *testing.T, base, link string) {
	t.Helper()
	res, b := askPublic(t, base, "pages/read", `{"token":"`+link+`"}`)
	const want = `{"statusCode":404,"errorCode":"NOT_FOUND","message":"Not found"}`
	if res.StatusCode != 404 || !sameJSON(t, b, want) {
		t.Errorf("a closed link = %d %s, want 404 %s", res.StatusCode, b, want)
	}
	res, b = askPublic(t, base, "pages/download-link", `{"token":"`+link+`","attachmentId":"`+unknownID+`"}`)
	if res.StatusCode != 404 || !sameJSON(t, b, want) {
		t.Errorf("a file of a closed link = %d %s, want 404 %s", res.StatusCode, b, want)
	}
}

func testPublicSharingSwitch(t *testing.T, a identityAdmin) {
	b, _ := apiHTTP(t, a.base, "GET", "settings/public-sharing", "", a.token, 200, "")
	if want := `{"enabled":false,"publicationCount":0}`; !sameJSON(t, b, want) {
		t.Errorf("a new installation has %s, want %s", b, want)
	}
	s := a.newPageTeam(t, "sharing-switch")
	s.requirePublication(t, s.owner, s.page, "may-publish")
	s.publish(t, s.owner, s.page, 409, "PUBLIC_SHARING_DISABLED")
	s.unpublish(t, s.owner, s.page, 200, "")

	apiHTTP(t, a.base, "PUT", "settings/public-sharing", enabledBody(true), s.owner, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", "settings/public-sharing", "", s.owner, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", "settings/public-sharing", "", "", 401, "AUTH_UNAUTHENTICATED")
	apiHTTP(t, a.base, "PUT", "settings/public-sharing", "{}", a.token, 400, "VALIDATION_FAILED")
	seen := a.audited(t)
	a.allowPublic(t, true, 0)
	requireAudit(t, a, seen, "settings.public_sharing_update", `success public_sharing {"enabled": true}`)
	// The switch alone publishes nothing.
	s.requirePublication(t, s.owner, s.page, "sharing may-publish")
	s.requirePublications(t, s.owner, s.page)
	for _, link := range []string{"", "a", s.page.ID, strings.Repeat("A", 43), strings.Repeat("A", 5000), `\u0000`, "é"} {
		requireClosed(t, a.base, link)
	}
}

// testPublishedPage returns the tokens that it got.
func testPublishedPage(t *testing.T, a identityAdmin) []string {
	s := a.newPageTeam(t, "sharing-page")
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, words("For everybody")))
	watching, seen := watch(t, a.base, s.member, s.w.ID), a.audited(t)
	first := s.publish(t, s.owner, s.page, 200, "")
	watching.expectPages(t, s.team, []wikiPage{s.page}, nil)
	if len(first) != 43 {
		t.Errorf("the token has %d characters, want 43 for 256 bits", len(first))
	}
	requireAudit(t, a, seen, "page.publish", `success `+s.w.ID+` {"page_id": "`+s.page.ID+`", "project_id": "`+s.project.ID+`"}`)
	page, _ := readPublic(t, a.base, first)
	if page.Title != "Plan" || !sameJSON(t, page.Content, `{"type":"doc","content":[`+words("For everybody")+`]}`) || len(page.Attachments) != 0 {
		t.Errorf("a reader gets %+v", page)
	}
	// Whoever may view the page learns who opened it to others, and only who may end the link gets it.
	if got := s.requirePublication(t, s.owner, s.page, "sharing published open may-publish may-withdraw token dated by sharing-page"); got.Token != first {
		t.Error("the publisher does not get the same link later")
	}
	s.requirePublication(t, s.member, s.page, "sharing published open dated by sharing-page")
	s.requirePublications(t, s.member, s.page, "published by sharing-page")
	// Publishing again changes nothing.
	if again := s.publish(t, s.owner, s.page, 200, ""); again != first {
		t.Error("publishing a published page made another link")
	}
	s.requirePublications(t, s.owner, s.page, "published by sharing-page")
	// The page is read as it is now.
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, words("Later")))
	s.rewrite(t, s.owner, s.open(t, s.owner, s.page, 200, ""), `"title":"Renamed"`, 200, "")
	if page, _ := readPublic(t, a.base, first); page.Title != "Renamed" || !strings.Contains(string(page.Content), "Later") {
		t.Errorf("after an edit a reader gets %+v", page)
	}

	// Off for everybody, and back with the same link. Members do not notice.
	a.allowPublic(t, false, 1)
	requireClosed(t, a.base, first)
	s.requirePublication(t, s.owner, s.page, "published may-publish may-withdraw token dated by sharing-page")
	s.requireContent(t, s.page, s.contentOf(t, s.member, s.page).Revision, "For everybody\nLater")
	a.allowPublic(t, true, 1)
	readPublic(t, a.base, first)

	seen = a.audited(t)
	s.unpublish(t, s.owner, s.page, 200, "")
	requireAudit(t, a, seen, "page.withdraw", `success `+s.w.ID+` {"page_id": "`+s.page.ID+`", "project_id": "`+s.project.ID+`"}`)
	requireClosed(t, a.base, first)
	s.unpublish(t, s.owner, s.page, 200, "")
	s.requirePublications(t, s.owner, s.page, "withdrawn by sharing-page", "published by sharing-page")
	second := s.publish(t, s.owner, s.page, 200, "")
	if second == first {
		t.Error("a new publication has the former link")
	}
	requireClosed(t, a.base, first)
	readPublic(t, a.base, second)
	s.requirePublications(t, s.member, s.page, "published by sharing-page", "withdrawn by sharing-page", "published by sharing-page")
	// The end of a link needs no switch.
	a.allowPublic(t, false, 1)
	s.unpublish(t, s.owner, s.page, 200, "")
	a.allowPublic(t, true, 0)
	requireClosed(t, a.base, second)
	// A history ends somewhere.
	a.state.RepeatWithdrawnPublication(t, s.page.ID, 100)
	b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+s.page.ID+"/publications"), "", s.owner, 200, "")
	if got := len(decoded[[]struct{}](t, b)); got != 200 {
		t.Errorf("the history has %d entries, want both of the last 100 publications", got)
	}
	return []string{first, second}
}

func testPublishedContent(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "sharing-content", "SECRETS")
	docs := s.folder(t, s.project, "Hidden folder", "")
	above := s.newPage(t, s.owner, "Hidden parent", inFolder(docs))
	page := s.newPage(t, s.owner, "Shown", inPage(above))
	child := s.newPage(t, s.owner, "Hidden child", inPage(page)+`,"visibility":"private"`)
	other := s.newPage(t, s.owner, "Other public page", inFolder(docs))
	item := s.newItem(t, s.list.ID, "Hidden work", "")
	foreign := s.attachToPage(t, s.owner, child, "hidden.txt", "hidden")
	s.openEditor(t, a.base, s.owner, page).save(t, nodes(t, inLine(`{"type":"text","text":"Ask "}`, `{"type":"mention","attrs":{"id":"`+s.w.OwnerID+`","mentionSuggestionChar":"@"}}`,
		refer("pageReference", child.ID), refer("pageReference", other.ID), refer("workItemReference", item.ID))+","+
		`{"type":"blockquote","content":[`+media("image", foreign.ID)+`]},`+media("file", unknownID)))
	apiHTTP(t, a.base, "POST", s.path("pages/"+page.ID+"/comments"), `{"body":"Hidden remark"}`, s.owner, 201, "")
	s.publish(t, s.owner, other, 200, "")
	got, raw := readPublic(t, a.base, s.publish(t, s.owner, page, 200, ""))
	// Nothing tells one thing that the reader cannot open from another.
	want := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Ask "},{"type":"mention","attrs":{"mentionSuggestionChar":"@"}},
		{"type":"pageReference"},{"type":"pageReference"},{"type":"workItemReference"}]},{"type":"blockquote","content":[{"type":"image"}]},{"type":"file"}]}`
	if got.Title != "Shown" || !sameJSON(t, got.Content, want) || len(got.Attachments) != 0 {
		t.Errorf("a reader gets %s, want the content %s", raw, want)
	}
	for _, hidden := range []string{"idden", "sharing-content", "SECRETS", "Other public page", s.w.ID, s.w.OwnerID, s.project.ID, docs.ID, above.ID, page.ID, child.ID, other.ID, item.ID, foreign.ID, unknownID} {
		if strings.Contains(raw, hidden) {
			t.Errorf("a reader learns %s", hidden)
		}
	}
	a.allowPublic(t, true, 2)
	s.unpublish(t, s.owner, page, 200, "")
	s.unpublish(t, s.owner, other, 200, "")

	// Nobody publishes the page of another workspace, or learns that it is there.
	stranger := a.newTeam(t, "sharing-stranger")
	stranger.publish(t, stranger.owner, page, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("pages/"+page.ID+"/publish"), "", stranger.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("pages/"+page.ID+"/publications"), "", stranger.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("pages/"+page.ID+"/publish"), "", "", 401, "AUTH_UNAUTHENTICATED")
}

func testPublishedFiles(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "sharing-files")
	other := s.newPage(t, s.owner, "Other", inProject(s.project))
	shown, unshared := s.attachToPage(t, s.owner, s.page, "map.txt", "hello"), s.attachToPage(t, s.owner, s.page, "draft.txt", "secret")
	foreign := s.attachToPage(t, s.owner, other, "other.txt", "other")
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, media("file", shown.ID)+","+media("file", foreign.ID)))
	link := s.publish(t, s.owner, s.page, 200, "")
	second := s.publish(t, s.owner, other, 200, "")
	page, raw := readPublic(t, a.base, link)
	if len(page.Attachments) != 1 || page.Attachments[0].ID != shown.ID || page.Attachments[0].Name != "map.txt" || page.Attachments[0].ContentType != "text/plain" || page.Attachments[0].SizeBytes != 5 {
		t.Errorf("the public files are %+v, want map.txt", page.Attachments)
	}
	if !sameJSON(t, page.Content, `{"type":"doc","content":[`+media("file", shown.ID)+`,{"type":"file"}]}`) || strings.Contains(raw, "draft.txt") {
		t.Errorf("a reader gets %s", raw)
	}
	download := func(link, id string) (*http.Response, []byte) {
		t.Helper()
		return askPublic(t, a.base, "pages/download-link", `{"token":"`+link+`","attachmentId":"`+id+`"}`)
	}
	res, b := download(link, shown.ID)
	expect(t, res, b, 200, "")
	issued := decoded[struct {
		URL       string
		ExpiresAt time.Time
	}](t, b)
	if left := time.Until(issued.ExpiresAt); left > time.Minute || left < 30*time.Second {
		t.Errorf("the link lasts %s, want a minute at most", left)
	}
	if got := bytesAt(t, issued.URL); got != "hello" {
		t.Errorf("the file has %q, want hello", got)
	}
	for name, id := range map[string]string{"not in the content": unshared.ID, "of another page": foreign.ID, "unknown": unknownID, "malformed": "x"} {
		res, b := download(link, id)
		if res.StatusCode != 404 {
			t.Errorf("a file %s = %d %s, want 404", name, res.StatusCode, b)
		}
	}
	// The other page has the file, but does not show it.
	res, b = download(second, foreign.ID)
	expect(t, res, b, 404, "NOT_FOUND")

	a.allowPublic(t, false, 2)
	res, b = download(link, shown.ID)
	expect(t, res, b, 404, "NOT_FOUND")
	a.allowPublic(t, true, 2)
	res, b = download(link, shown.ID)
	expect(t, res, b, 200, "")
	s.unpublish(t, s.owner, s.page, 200, "")
	s.unpublish(t, s.owner, other, 200, "")
	res, b = download(link, shown.ID)
	expect(t, res, b, 404, "NOT_FOUND")
	// One that was issued before ends by its own time.
	if got := bytesAt(t, issued.URL); got != "hello" {
		t.Errorf("the file has %q, want hello", got)
	}
}

func testPublishingRights(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "sharing-rights")
	everything := all("folder.view", "page.view", "page.create", "page.comment", "page.edit", "page.share", "page.delete")
	_, editor := s.team.member(t, "rights-editor", s.role(t, "Editor", everything...))
	_, publisher := s.team.member(t, "rights-publisher", s.role(t, "Publisher", all("page.view", "page.publish")...))
	_, blind := s.team.member(t, "rights-blind", s.role(t, "Blind", all("page.publish")...))
	_, admin := s.team.member(t, "rights-admin", s.roles(t)["Admin"])

	// Every other right on a page is not this one, and neither is being its owner.
	seen := a.audited(t)
	s.publish(t, editor, s.page, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "page.publish", `failure AUTH_FORBIDDEN `+s.w.ID+` {"page_id": "`+s.page.ID+`", "project_id": "`+s.project.ID+`"}`)
	theirs := s.newPage(t, editor, "Theirs", inProject(s.project))
	s.publish(t, editor, theirs, 403, "AUTH_FORBIDDEN")
	s.publish(t, blind, s.page, 404, "NOT_FOUND")
	s.requirePublication(t, editor, theirs, "sharing")

	first := s.publish(t, publisher, theirs, 200, "")
	s.requirePublication(t, publisher, theirs, "sharing published open may-publish may-withdraw token dated by rights-publisher")
	// An owner can always take back what others opened.
	s.requirePublication(t, editor, theirs, "sharing published open may-withdraw token dated by rights-publisher")
	apiHTTP(t, a.base, "POST", s.path("pages/"+theirs.ID+"/withdraw"), "", s.member, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "POST", s.path("pages/"+theirs.ID+"/withdraw"), "", blind, 404, "NOT_FOUND")
	readPublic(t, a.base, first)
	s.unpublish(t, editor, theirs, 200, "")
	requireClosed(t, a.base, first)
	s.requirePublications(t, s.member, theirs, "withdrawn by rights-editor", "published by rights-publisher")

	// A page with an audience of its own is opened by its owner alone, who needs the permission too.
	private := s.newPage(t, admin, "Private", inProject(s.project)+`,"visibility":"private"`)
	s.publish(t, s.owner, private, 404, "NOT_FOUND")
	hers := s.newPage(t, editor, "Hers", inProject(s.project)+`,"visibility":"private"`)
	s.publish(t, editor, hers, 403, "AUTH_FORBIDDEN")
	readPublic(t, a.base, s.publish(t, admin, private, 200, ""))
	s.unpublish(t, admin, private, 200, "")
	s.share(t, admin, private, "restricted", []string{selecting(s.w.OwnerID, "page.edit", "page.share", "page.delete")}, 200, "")
	s.requirePublication(t, s.owner, private, "sharing")
	s.publish(t, s.owner, private, 403, "AUTH_FORBIDDEN")
	below := s.newPage(t, s.owner, "Below", inPage(private))
	s.publish(t, s.owner, below, 403, "AUTH_FORBIDDEN")
	link := s.publish(t, admin, below, 200, "")
	readPublic(t, a.base, link)
	// Its own author can end that.
	s.unpublish(t, s.owner, below, 200, "")
	requireClosed(t, a.base, link)
}

// testPublishedAudience changes who may open a page after somebody published it.
func testPublishedAudience(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "sharing-audience")
	const published = "sharing published may-publish may-withdraw token dated by "
	_, admin := s.team.member(t, "audience-admin", s.roles(t)["Admin"])
	mine := s.newPage(t, s.owner, "Mine", inProject(s.project))
	child := s.newPage(t, s.owner, "Child", inPage(mine))
	link, childLink := s.publish(t, admin, mine, 200, ""), s.publish(t, admin, child, 200, "")

	// Somebody published it for the team. Now that it is private, only its owner can say that others read it.
	s.share(t, s.owner, mine, "private", nil, 200, "")
	requireClosed(t, a.base, link)
	requireClosed(t, a.base, childLink)
	s.requirePublication(t, s.owner, mine, published+"audience-admin")
	a.allowPublic(t, true, 0)
	again := s.publish(t, s.owner, mine, 200, "")
	readPublic(t, a.base, again)
	requireClosed(t, a.base, link)
	requireClosed(t, a.base, childLink)
	s.requirePublications(t, s.owner, mine, "published by sharing-audience", "withdrawn by sharing-audience", "published by audience-admin")
	// The owner chose both, so other people there change nothing, and neither does a wider audience.
	s.share(t, s.owner, mine, "restricted", []string{selecting(s.memberID)}, 200, "")
	readPublic(t, a.base, again)
	s.share(t, s.owner, mine, "inherited", nil, 200, "")
	readPublic(t, a.base, again)
	// What was published for the team is open again with it.
	readPublic(t, a.base, childLink)

	// A move changes nothing by itself. Below a private page the publication waits.
	closed := s.newPage(t, s.owner, "Closed", inProject(s.project)+`,"visibility":"private"`)
	elsewhere, _ := s.team.project(t, s.owner, "ELSE", "", 201, "")
	mine, _ = s.shift(t, s.owner, s.open(t, s.owner, mine, 200, ""), inProject(elsewhere), 200, "")
	readPublic(t, a.base, again)
	readPublic(t, a.base, childLink)
	mine, _ = s.shift(t, s.owner, mine, inPage(closed), 200, "")
	requireClosed(t, a.base, again)
	requireClosed(t, a.base, childLink)
	s.shift(t, s.owner, mine, inProject(s.project), 200, "")
	readPublic(t, a.base, again)
	s.unpublish(t, s.owner, mine, 200, "")
	s.unpublish(t, s.owner, child, 200, "")
}

// testPublishedPagePlace restricts places after somebody published the pages in them.
func testPublishedPagePlace(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "sharing-place", "PLACED")
	outer, vault := s.folder(t, s.project, "Outer", ""), s.folder(t, s.project, "Vault", "")
	inner := s.folder(t, s.project, "Inner", outer.ID)
	vault, _ = s.restrict(t, s.owner, vault, true, 200, "")
	top, kept := s.newPage(t, s.owner, "Top", inProject(s.project)), s.newPage(t, s.owner, "Kept", inFolder(vault))
	deep := s.newPage(t, s.owner, "Deep", inFolder(inner))
	pages := map[string]wikiPage{"top": top, "deep": deep, "below": s.newPage(t, s.owner, "Below", inPage(deep)), "kept": kept,
		"private": s.newPage(t, s.owner, "Private", inFolder(inner)+`,"visibility":"private"`)}
	links := map[string]string{}
	for name, p := range pages {
		links[name] = s.publish(t, s.owner, p, 200, "")
	}
	requireOpen := func(names ...string) {
		t.Helper()
		a.allowPublic(t, true, len(names))
		for name, link := range links {
			if slices.Contains(names, name) {
				readPublic(t, a.base, link)
			} else {
				requireClosed(t, a.base, link)
			}
		}
	}
	// Whoever published a page of the restricted folder meant it.
	requireOpen("top", "deep", "below", "kept", "private")
	outer, _ = s.restrict(t, s.owner, outer, true, 200, "")
	requireOpen("top", "kept")
	s.requirePublication(t, s.owner, deep, "sharing published may-publish may-withdraw token dated by sharing-place")
	s.restrict(t, s.owner, outer, false, 200, "")
	requireOpen("top", "deep", "below", "kept", "private")

	// A move below a restricted folder changes the audience in the same way, and nothing else.
	deep, _ = s.shift(t, s.owner, s.open(t, s.owner, deep, 200, ""), inFolder(vault), 200, "")
	requireOpen("top", "kept", "private")
	s.shift(t, s.owner, deep, inFolder(inner), 200, "")
	requireOpen("top", "deep", "below", "kept", "private")

	change := func(visibility string) {
		t.Helper()
		apiHTTP(t, a.base, "PATCH", s.path("projects/"+s.project.ID), `{"updatedAt":"`+written(s.readProject(t, s.project.ID).UpdatedAt)+`","visibility":"`+visibility+`"}`, s.owner, 200, "")
	}
	change("private")
	// The folder that decided about it still does.
	requireOpen("kept")
	links["top"] = s.publish(t, s.owner, top, 200, "")
	requireOpen("kept", "top")
	change("workspace")
	requireOpen("top", "deep", "below", "kept", "private")
	for _, p := range pages {
		s.unpublish(t, s.owner, p, 200, "")
	}
}

func testPublishedLifecycle(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "sharing-lifecycle")
	child := s.newPage(t, s.owner, "Child", inPage(s.page))
	link, childLink := s.publish(t, s.owner, s.page, 200, ""), s.publish(t, s.owner, child, 200, "")
	requireOpen := func(open bool) {
		t.Helper()
		for _, link := range []string{link, childLink} {
			if open {
				readPublic(t, a.base, link)
			} else {
				requireClosed(t, a.base, link)
			}
		}
	}
	for _, c := range []struct{ kind, id string }{{"page", s.page.ID}, {"project", s.project.ID}} {
		deletion := s.discard(t, s.owner, c.kind, c.id)
		requireOpen(false)
		a.allowPublic(t, true, 0)
		s.restore(t, s.owner, deletion, "", 204, "")
		requireOpen(true)
	}

	// An archived project stays readable, so its public pages do too. A link can end there and not begin.
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+s.project.ID), "", s.owner, 200, "")
	apiHTTP(t, a.base, "POST", s.path("projects/"+s.project.ID+"/archive"), `{"updatedAt":"`+written(decoded[project](t, b).UpdatedAt)+`"}`, s.owner, 200, "")
	requireOpen(true)
	s.unpublish(t, s.owner, child, 200, "")
	requireClosed(t, a.base, childLink)
	s.publish(t, s.owner, child, 409, "PROJECT_ARCHIVED")

	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	requireClosed(t, a.base, link)
	a.allowPublic(t, true, 0)
}

func testPublishersGone(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "sharing-gone")
	_, admin := s.team.member(t, "gone-admin", s.roles(t)["Admin"])
	publisherID, publisher := s.team.member(t, "gone-publisher", s.roles(t)["Admin"])
	link := s.publish(t, publisher, s.page, 200, "")
	private := s.newPage(t, publisher, "Private", inProject(s.project)+`,"visibility":"private"`)
	privateLink := s.publish(t, publisher, private, 200, "")
	readPublic(t, a.base, privateLink)

	// What somebody published for the team stays. Nobody could end what only they can open.
	apiHTTP(t, a.base, "DELETE", s.path("members/"+publisherID), "", s.owner, 204, "")
	readPublic(t, a.base, link)
	requireClosed(t, a.base, privateLink)
	a.allowPublic(t, true, 1)
	apiHTTP(t, a.base, "DELETE", "users/"+publisherID, "", a.token, 204, "")
	readPublic(t, a.base, link)
	requireClosed(t, a.base, privateLink)
	s.requirePublication(t, admin, s.page, "sharing published open may-publish may-withdraw token dated")
	s.requirePublications(t, s.member, s.page, "published")
	s.unpublish(t, admin, s.page, 200, "")
}

// testPublicLimit sends more requests than one address may. The global limit does not count.
func testPublicLimit(t *testing.T) {
	addr, _, _ := startServer(t, "TRUST_PROXY=true", "PUBLIC_THROTTLE_READ=2/1m", "THROTTLE_LIMIT=1")
	ask := func(path string, status int, code string) {
		t.Helper()
		res, b := send(t, "POST", "http://"+addr+"/api/v1/public/pages/"+path, `{"token":"x"}`, "X-Forwarded-For", "203.0.113.93")
		expect(t, res, b, status, code)
		if got := res.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s has Cache-Control %q, want no-store", path, got)
		}
	}
	ask("read", 404, "NOT_FOUND")
	ask("read", 404, "NOT_FOUND")
	ask("read", 429, "RATE_LIMITED")
	// Links to files count apart.
	ask("download-link", 404, "NOT_FOUND")
}
