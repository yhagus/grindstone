package migration_test

import (
	"fmt"
	"strings"
	"testing"
)

// testMentionableMembers lists who can be told about a page, on the server of testPages.
func testMentionableMembers(t *testing.T, a identityAdmin) {
	t.Run("audience", func(t *testing.T) { testMentionableAudience(t, a) })
	t.Run("lost access", func(t *testing.T) { testMentionableLosses(t, a) })
	t.Run("query and paging", func(t *testing.T) { testMentionableSearch(t, a) })
	t.Run("rights", func(t *testing.T) { testMentionableRights(t, a) })
}

// mentionable asks who can be mentioned on p.
func (s team) mentionable(t *testing.T, token string, p wikiPage, query string, status int, code string) (pageOf[person], []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID+"/mentionable-members"+query), "", token, status, code)
	return decoded[pageOf[person]](t, b), b
}

// requireMentionable compares the names of the listed members, and how many there are in all.
func (s team) requireMentionable(t *testing.T, token string, p wikiPage, query, want string) {
	t.Helper()
	found, _ := s.mentionable(t, token, p, query, 200, "")
	names := make([]string, len(found.Items))
	for i, member := range found.Items {
		names[i] = member.Name
	}
	if got := fmt.Sprintf("%s of %d", strings.Join(names, " "), found.Total); got != want {
		t.Errorf("%s%s offers %s, want %s", p.Title, query, got, want)
	}
}

// mentionOf is the text that mentions the user with the ID.
func mentionOf(id string) string { return "[@Somebody](mention:" + id + ")" }

func testMentionableAudience(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "cited")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "CITE", "", 201, "")
	docs, shut := s.folder(t, p, "Docs", ""), s.folder(t, p, "Shut", "")
	s.restrict(t, s.owner, shut, true, 200, "")
	adaID, ada := s.member(t, "cited-ada", roles["Member"])
	bareID, _ := s.member(t, "cited-bare")
	guestID, _ := s.member(t, "cited-guest")
	s.assign(t, docs.ID, guestID, roles["Guest"])
	idleID, _ := s.member(t, "cited-idle", roles["Member"])
	a.state.SetIdentityEnabled(t, idleID, "staff", false)
	strangerID := a.create(t, "cited-stranger").ID

	open := s.newPage(t, s.owner, "Open", inProject(p))
	inDocs := s.newPage(t, s.owner, "In docs", inFolder(docs))
	belowDocs := s.newPage(t, s.owner, "Below docs", inPage(inDocs))
	inShut := s.newPage(t, s.owner, "In shut", inFolder(shut))
	private := s.newPage(t, ada, "Private", inPage(inDocs)+`,"visibility":"private"`)
	belowPrivate := s.newPage(t, ada, "Below private", inPage(private))
	restricted := s.newPage(t, s.owner, "Restricted", inFolder(shut))
	s.share(t, s.owner, restricted, "restricted", []string{selecting(bareID), selecting(adaID, "page.comment")}, 200, "")
	belowRestricted := s.newPage(t, s.owner, "Below restricted", inPage(restricted))

	people := map[string]string{"cited": s.w.OwnerID, "cited-ada": adaID, "cited-bare": bareID, "cited-guest": guestID, "cited-idle": idleID, "cited-stranger": strangerID}
	for _, c := range []struct {
		page    wikiPage
		token   string
		offered []string
	}{
		{open, s.owner, []string{"cited", "cited-ada"}},
		{inDocs, s.owner, []string{"cited", "cited-ada", "cited-guest"}},
		{belowDocs, ada, []string{"cited", "cited-ada", "cited-guest"}},
		{inShut, s.owner, []string{"cited"}},
		{private, ada, []string{"cited-ada"}},
		{belowPrivate, ada, []string{"cited-ada"}},
		{restricted, ada, []string{"cited", "cited-ada", "cited-bare"}},
		{belowRestricted, ada, []string{"cited", "cited-ada", "cited-bare"}},
	} {
		t.Run(c.page.Title, func(t *testing.T) {
			s.requireMentionable(t, c.token, c.page, "", fmt.Sprintf("%s of %d", strings.Join(c.offered, " "), len(c.offered)))
			// A comment accepts each of them and nobody else.
			accepted := map[string]bool{}
			for _, name := range c.offered {
				accepted[name] = true
			}
			for name, id := range people {
				if accepted[name] {
					s.say(t, c.token, onPage(c.page), "", mentionOf(id), 201, "")
					continue
				}
				s.say(t, c.token, onPage(c.page), "", mentionOf(id), 400, "VALIDATION_FAILED")
			}
		})
	}
	// Whoever is selected is offered with an address, as where work is assigned.
	_, b := s.mentionable(t, s.owner, restricted, "?query=bare", 200, "")
	if want := `{"items":[{"id":"` + bareID + `","name":"cited-bare","email":"cited-bare@people.test"}],"total":1,"page":1,"limit":20}`; !sameJSON(t, b, want) {
		t.Errorf("answers %s, want %s", b, want)
	}
}

func testMentionableLosses(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "parted")
	member := s.roles(t)["Member"]
	p, _ := s.project(t, s.owner, "PART", "", 201, "")
	adaID, _ := s.member(t, "parted-ada", member)
	bobID, _ := s.member(t, "parted-bob", member)
	open := s.newPage(t, s.owner, "Open", inProject(p))
	chosen := s.newPage(t, s.owner, "Chosen", inProject(p))
	s.share(t, s.owner, chosen, "restricted", []string{selecting(adaID), selecting(bobID)}, 200, "")
	s.requireMentionable(t, s.owner, open, "", "parted parted-ada parted-bob of 3")
	s.requireMentionable(t, s.owner, chosen, "", "parted parted-ada parted-bob of 3")

	// Without the role only the selection is left.
	s.replace(t, s.owner, s.w.ID, adaID, nil, []workspaceRole{member}, 200, "")
	s.requireMentionable(t, s.owner, open, "", "parted parted-bob of 2")
	s.requireMentionable(t, s.owner, chosen, "", "parted parted-ada parted-bob of 3")
	s.share(t, s.owner, chosen, "restricted", []string{selecting(bobID)}, 200, "")
	s.requireMentionable(t, s.owner, chosen, "", "parted parted-bob of 2")

	// Whoever leaves the workspace is out everywhere.
	apiHTTP(t, a.base, "DELETE", s.path("members/"+bobID), "", s.owner, 204, "")
	s.requireMentionable(t, s.owner, open, "", "parted of 1")
	s.requireMentionable(t, s.owner, chosen, "", "parted of 1")
}

func testMentionableSearch(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "sought")
	guest := s.roles(t)["Guest"]
	p, _ := s.project(t, s.owner, "SEEK", "", 201, "")
	page := s.newPage(t, s.owner, "Plan", inProject(p))
	s.member(t, "sought-one", guest)
	s.member(t, "sought-hidden")
	s.member(t, "sought-three", guest)
	s.member(t, "sought-two", guest)
	for query, want := range map[string]string{
		"?query=ONE":                     "sought-one of 1",
		"?query=sought-t&limit=1&page=2": "sought-two of 2",
		"?query=two%40people":            "sought-two of 1",
		"?query=hidden":                  " of 0",
		"?query=%25":                     " of 0",
		"?limit=2":                       "sought sought-one of 4",
		"?limit=2&page=2":                "sought-three sought-two of 4",
		"?limit=2&page=3":                " of 4",
	} {
		s.requireMentionable(t, s.owner, page, query, want)
	}
	for query, field := range map[string]string{"?limit=101": "limit", "?limit=0": "limit", "?page=0": "page", "?query=" + strings.Repeat("a", 201): "query"} {
		_, b := s.mentionable(t, s.owner, page, query, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
}

func testMentionableRights(t *testing.T, a identityAdmin) {
	s, foreign := a.newTeam(t, "asking"), a.newTeam(t, "asking-elsewhere")
	p, _ := s.project(t, s.owner, "ASK", "", 201, "")
	page := s.newPage(t, s.owner, "Plan", inProject(p))
	_, reader := s.member(t, "asking-reader", s.role(t, "Reader", all("page.view", "page.create", "page.share", "comment.create")...))
	_, commenter := s.member(t, "asking-to-comment", s.role(t, "Commenter", all("page.view", "page.comment")...))
	_, editor := s.member(t, "asking-to-edit", s.role(t, "Editor", all("page.view", "page.edit")...))
	_, bare := s.member(t, "asking-with-nothing")
	const everybody = "asking asking-reader asking-to-comment asking-to-edit of 4"
	for _, token := range []string{s.owner, commenter, editor} {
		s.requireMentionable(t, token, page, "", everybody)
	}
	s.mentionable(t, reader, page, "", 403, "AUTH_FORBIDDEN")
	s.mentionable(t, bare, page, "", 404, "NOT_FOUND")
	s.mentionable(t, foreign.owner, page, "", 404, "NOT_FOUND")
	s.mentionable(t, a.token, page, "", 403, "AUTH_FORBIDDEN")
	s.mentionable(t, "", page, "", 401, "AUTH_UNAUTHENTICATED")
	s.mentionable(t, s.owner, wikiPage{ID: unknownID}, "", 404, "NOT_FOUND")

	s.share(t, s.owner, page, "private", nil, 200, "")
	s.mentionable(t, editor, page, "", 404, "NOT_FOUND")
	s.discard(t, s.owner, "page", page.ID)
	s.mentionable(t, s.owner, page, "", 404, "NOT_FOUND")
}
