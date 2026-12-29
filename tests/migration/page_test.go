package migration_test

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// wikiPage is a page as those who may view it see it.
type wikiPage struct {
	ID, ProjectID, ParentKind, ParentID, Title, Icon, Visibility string
	Owner                                                        *struct{ ID, Name string }
	Permissions                                                  []string
	Ancestors                                                    []nodeAncestor
	CreatedAt, UpdatedAt                                         time.Time
}

// everyPageRight is what the owner of a page may do.
const everyPageRight = "view create comment edit share delete"

// testPages arranges and shares pages on a server of its own.
func testPages(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("nesting", func(t *testing.T) { testNestedPages(t, a) })
	t.Run("edits", func(t *testing.T) { testPageEdits(t, a) })
	t.Run("moves", func(t *testing.T) { testPageMoves(t, a) })
	t.Run("refused moves", func(t *testing.T) { testRefusedPageMoves(t, a) })
	t.Run("rights by role", func(t *testing.T) { testPageRoles(t, a) })
	t.Run("visibility", func(t *testing.T) { testPageVisibility(t, a) })
	t.Run("selected people", func(t *testing.T) { testSelectedPeople(t, a) })
	t.Run("refused sharing", func(t *testing.T) { testRefusedSharing(t, a) })
	t.Run("audience after a move", func(t *testing.T) { testMovedAudience(t, a) })
	t.Run("kept owners", func(t *testing.T) { testKeptPageOwners(t, a) })
	t.Run("restored owners", func(t *testing.T) { testRestoredPageOwners(t, a) })
	t.Run("audience by place", func(t *testing.T) { testPageAudienceByPlace(t, a) })
	t.Run("deletion with pages below", func(t *testing.T) { testPagesBelowDeleted(t, a) })
	t.Run("hidden from a guest", func(t *testing.T) { testHiddenPages(t, a) })
	t.Run("mentionable members", func(t *testing.T) { testMentionableMembers(t, a) })
	t.Run("search and visits", func(t *testing.T) { testFoundPages(t, a) })
	t.Run("trash", func(t *testing.T) { testTrashedPages(t, a) })
	t.Run("trashed parents", func(t *testing.T) { testTrashedPageParents(t, a) })
	t.Run("purging", func(t *testing.T) { testPurgedPages(t, a) })
	t.Run("live", func(t *testing.T) { testLivePages(t, a) })
	t.Run("races", func(t *testing.T) { testPageRaces(t, a) })
}

func inProject(p project) string { return `"parentKind":"project","parentId":"` + p.ID + `"` }
func inFolder(n node) string     { return `"parentKind":"folder","parentId":"` + n.ID + `"` }
func inPage(p wikiPage) string   { return `"parentKind":"page","parentId":"` + p.ID + `"` }

// write creates a page as the owner of token. place are the JSON members that say where, and more.
func (s team) write(t *testing.T, token, title, place string, status int, code string) (wikiPage, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("pages"), `{"title":"`+title+`",`+place+`}`, token, status, code)
	return decoded[wikiPage](t, b), b
}

// newPage is write for something that works.
func (s team) newPage(t *testing.T, token, title, place string) wikiPage {
	t.Helper()
	p, _ := s.write(t, token, title, place, 201, "")
	return p
}

// open reads a page at its permanent address.
func (s team) open(t *testing.T, token string, p wikiPage, status int, code string) wikiPage {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID), "", token, status, code)
	return decoded[wikiPage](t, b)
}

// rewrite changes a page as the caller last saw it in from.
func (s team) rewrite(t *testing.T, token string, from wikiPage, changes string, status int, code string) wikiPage {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("pages/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[wikiPage](t, b)
}

// shift moves a page as the caller last saw it in from. place is that of write, and can name
// beforeId.
func (s team) shift(t *testing.T, token string, from wikiPage, place string, status int, code string) (wikiPage, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("pages/"+from.ID+"/move"), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+place+`}`, token, status, code)
	return decoded[wikiPage](t, b), b
}

func before(p wikiPage) string { return `,"beforeId":"` + p.ID + `"` }

// where writes where p is, from the project down, as breadcrumbs show it.
func (p wikiPage) where() string {
	names := []string{}
	for _, a := range p.Ancestors {
		name := "(" + a.Kind + ")"
		if a.Name != nil {
			name = *a.Name
		}
		names = append(names, name)
	}
	return strings.Join(append(names, p.Title), " / ")
}

// may writes what the caller may do with p.
func (p wikiPage) may() string {
	names := make([]string, len(p.Permissions))
	for i, name := range p.Permissions {
		names[i] = strings.TrimPrefix(name, "page.")
	}
	return strings.Join(names, " ")
}

// pageTree returns the pages that the owner of token finds in the tree, each below its parent.
// A path is only its kind in brackets.
func (s team) pageTree(t *testing.T, token string) []string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("tree"), "", token, 200, "")
	tree := decoded[struct {
		workspaceTree
		Pages []struct {
			ID, ParentID, Title string
			PathOnly            bool
		}
	}](t, b)
	lines, shown := []string{}, 0
	var pages func(parentID, indent string)
	pages = func(parentID, indent string) {
		for _, p := range tree.Pages {
			if p.ParentID != parentID {
				continue
			}
			shown++
			title := p.Title
			if p.PathOnly {
				title = "(page)" + title
			}
			lines = append(lines, indent+title)
			pages(p.ID, indent+"  ")
		}
	}
	for _, p := range tree.Projects {
		pages(p.ID, p.Identifier+": ")
	}
	for _, n := range tree.Nodes {
		pages(n.ID, n.Name+": ")
	}
	if shown != len(tree.Pages) {
		t.Errorf("%d of the %d pages hang below a project: %s", shown, len(tree.Pages), b)
	}
	return lines
}

func (s team) requirePageTree(t *testing.T, token string, want ...string) {
	t.Helper()
	if got := s.pageTree(t, token); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the pages are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// find returns the titles that a search finds, which have to be as many as it counts.
func (s team) find(t *testing.T, token, query string) []string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages?limit=100&query="+query), "", token, 200, "")
	found := decoded[pageOf[wikiPage]](t, b)
	titles := make([]string, len(found.Items))
	for i, p := range found.Items {
		titles[i] = p.Title
	}
	if found.Total != len(titles) {
		t.Errorf("the search counts %d pages and shows %q", found.Total, titles)
	}
	return titles
}

func (s team) requireFound(t *testing.T, token, query string, want ...string) {
	t.Helper()
	if got := s.find(t, token, query); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("a search for %q finds %q, want %q", query, got, want)
	}
}

func (s team) visit(t *testing.T, token string, p wikiPage, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "PUT", s.path("recent-pages/"+p.ID), "", token, status, code)
}

func (s team) requireRecent(t *testing.T, token, query string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("recent-pages"+query), "", token, 200, "")
	titles := []string{}
	for _, r := range decoded[[]struct{ Page wikiPage }](t, b) {
		titles = append(titles, r.Page.Title)
	}
	if !slices.Equal(titles, append([]string{}, want...)) {
		t.Errorf("the recent pages are %q, want %q", titles, want)
	}
}

// pageSharing is who can open a page.
type pageSharing struct {
	Visibility    string
	InheritedFrom *string
	Owner         *struct{ ID, Name string }
	People        []struct {
		ID, Name, Email string
		Permissions     []string
	}
	UpdatedAt time.Time
}

// selecting is one person for share, who may do what permissions name besides viewing.
func selecting(userID string, permissions ...string) string {
	return `{"id":"` + userID + `","permissions":` + jsonList(permissions) + `}`
}

// share chooses the audience of p, whatever its state is.
func (s team) share(t *testing.T, token string, p wikiPage, visibility string, people []string, status int, code string) (pageSharing, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("pages/"+p.ID), "", token, 200, "")
	return s.shareFrom(t, token, decoded[wikiPage](t, b), visibility, people, status, code)
}

// shareFrom is share for somebody who last saw the page in from.
func (s team) shareFrom(t *testing.T, token string, from wikiPage, visibility string, people []string, status int, code string) (pageSharing, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("pages/"+from.ID+"/sharing"),
		`{"updatedAt":"`+written(from.UpdatedAt)+`","visibility":"`+visibility+`","people":[`+strings.Join(people, ",")+`]}`, token, status, code)
	return decoded[pageSharing](t, b), b
}

func testNestedPages(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-nesting")
	p, _ := s.project(t, s.owner, "DOCS", "", 201, "")
	folder := s.folder(t, p, "Specs", "")
	_, member := s.member(t, "page-nesting-member", s.roles(t)["Member"])

	seen := a.audited(t)
	first, b := s.write(t, member, " Requirements ", inFolder(folder)+`,"icon":"book"`, 201, "")
	want := wikiPage{ID: first.ID, ProjectID: p.ID, ParentKind: "folder", ParentID: folder.ID, Title: "Requirements", Icon: "book", Visibility: "inherited",
		Owner: first.Owner, Permissions: first.Permissions, Ancestors: first.Ancestors, CreatedAt: first.CreatedAt, UpdatedAt: first.UpdatedAt}
	if !reflect.DeepEqual(first, want) || first.Owner == nil || first.Owner.Name != "page-nesting-member" || first.UpdatedAt.IsZero() {
		t.Errorf("created %s, want %+v", b, want)
	}
	if first.may() != everyPageRight {
		t.Errorf("the owner may %q, want %q", first.may(), everyPageRight)
	}
	// Other people read the audit trail, so it has no title.
	requireAudit(t, a, seen, "page.create", "success "+s.w.ID+` {"page_id": "`+first.ID+`", "parent_id": "`+folder.ID+`", "project_id": "`+p.ID+`", "visibility": "inherited", "parent_kind": "folder"}`)
	overview := s.newPage(t, s.owner, "Overview", inProject(p))
	deepest := first
	for _, title := range []string{"Payment", "Cards", "Limits", "Daily"} {
		deepest = s.newPage(t, member, title, inPage(deepest))
	}
	s.newPage(t, member, "Login", inPage(first))
	s.newPage(t, member, "Glossary", inFolder(folder))
	tree := []string{"DOCS: Overview", "Specs: Requirements", "Specs:   Payment", "Specs:     Cards", "Specs:       Limits", "Specs:         Daily", "Specs:   Login", "Specs: Glossary"}
	s.requirePageTree(t, s.owner, tree...)
	s.requirePageTree(t, member, tree...)
	if got, want := s.open(t, s.owner, deepest, 200, ""), "DOCS / Specs / Requirements / Payment / Cards / Limits / Daily"; got.where() != want || got.ProjectID != p.ID {
		t.Errorf("the deepest page is at %q, want %q", got.where(), want)
	}
	if got := s.open(t, member, overview, 200, ""); got.where() != "DOCS / Overview" || got.may() != "view create comment edit" {
		t.Errorf("a member reads %q and may %q", got.where(), got.may())
	}

	t.Run("refusals", func(t *testing.T) {
		seen := a.audited(t)
		other := a.newTeam(t, "page-nesting-other")
		away, _ := other.project(t, other.owner, "AWAY", "", 201, "")
		foreign := other.newPage(t, other.owner, "Foreign", inProject(away))
		_, guest := s.member(t, "page-nesting-guest", s.roles(t)["Guest"])
		_, outsider := s.member(t, "page-nesting-outsider")
		for place, token := range map[string]string{inProject(away): s.owner, inPage(foreign): s.owner, inFolder(node{ID: p.ID}): s.owner, inPage(wikiPage{ID: folder.ID}): s.owner,
			inFolder(folder): outsider, inPage(first): outsider} {
			b, _ := apiHTTP(t, a.base, "POST", s.path("pages"), `{"title":"Refused",`+place+`}`, token, 400, "VALIDATION_FAILED")
			requireField(t, b, "parentId")
		}
		s.write(t, guest, "Refused", inFolder(folder), 403, "AUTH_FORBIDDEN")
		s.write(t, guest, "Refused", inPage(first), 403, "AUTH_FORBIDDEN")
		s.write(t, a.token, "Refused", inProject(p), 403, "AUTH_FORBIDDEN")
		_, b := s.write(t, s.owner, " ", inProject(p)+`,"visibility":"restricted"`, 400, "VALIDATION_FAILED")
		requireFields(t, b, "title", "visibility")
		// Nothing can publish a page.
		_, b = s.write(t, s.owner, "Refused", inProject(p)+`,"visibility":"published"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "visibility")
		b, _ = apiHTTP(t, a.base, "POST", s.path("pages"), `{"title":"Refused","parentKind":"list","parentId":"root"}`, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "parentId", "parentKind")
		s.open(t, s.owner, foreign, 404, "NOT_FOUND")
		s.open(t, outsider, first, 404, "NOT_FOUND")
		s.open(t, other.owner, first, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "GET", s.path("pages/nowhere"), "", s.owner, 400, "BAD_REQUEST")
		archived, _ := s.project(t, s.owner, "OLD", "", 201, "")
		s.archive(t, s.owner, archived, true, 200, "")
		s.write(t, s.owner, "Refused", inProject(archived), 409, "PROJECT_ARCHIVED")
		s.requirePageTree(t, s.owner, tree...)
		if len(a.state.AuditEvents(t, time.Time{})) == seen {
			t.Error("the refusals left no audit event")
		}
	})
}

func testPageEdits(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-edits")
	p, _ := s.project(t, s.owner, "EDIT", "", 201, "")
	_, guest := s.member(t, "page-edits-guest", s.roles(t)["Guest"])
	first := s.newPage(t, s.owner, "Draft", inProject(p))
	child := s.newPage(t, s.owner, "Child", inPage(first))
	seen := a.audited(t)
	renamed := s.rewrite(t, s.owner, first, `"title":" Plan ","icon":"star"`, 200, "")
	if renamed.Title != "Plan" || renamed.Icon != "star" || !renamed.UpdatedAt.After(first.UpdatedAt) {
		t.Errorf("renamed to %+v, want Plan with a star and a later update", renamed)
	}
	requireAudit(t, a, seen, "page.update", "success "+s.w.ID+` {"page_id": "`+first.ID+`", "project_id": "`+p.ID+`"}`)
	if got := s.open(t, guest, child, 200, ""); got.where() != "EDIT / Plan / Child" || !got.UpdatedAt.Equal(child.UpdatedAt) {
		t.Errorf("the child is at %q since %v, want EDIT / Plan / Child since %v", got.where(), got.UpdatedAt, child.UpdatedAt)
	}

	s.rewrite(t, s.owner, first, `"title":"Late"`, 409, "PAGE_CHANGED")
	s.rewrite(t, guest, renamed, `"title":"Refused"`, 403, "AUTH_FORBIDDEN")
	b, _ := apiHTTP(t, a.base, "PATCH", s.path("pages/"+first.ID), `{"title":"","icon":"No Icon"}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "icon", "title", "updatedAt")
	s.archive(t, s.owner, p, true, 200, "")
	s.rewrite(t, s.owner, renamed, `"title":"Refused"`, 409, "PROJECT_ARCHIVED")
	s.shareFrom(t, s.owner, renamed, "private", nil, 409, "PROJECT_ARCHIVED")
	s.shift(t, s.owner, renamed, inProject(p), 409, "PROJECT_ARCHIVED")
	if got := s.open(t, s.owner, first, 200, ""); !reflect.DeepEqual(got, renamed) {
		t.Errorf("the refusals left %+v, want %+v", got, renamed)
	}
}

func testPageMoves(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-moves")
	p, _ := s.project(t, s.owner, "HERE", "", 201, "")
	other, _ := s.project(t, s.owner, "THERE", "", 201, "")
	folder, far := s.folder(t, p, "Near", ""), s.folder(t, other, "Far", "")
	_, member := s.member(t, "page-moves-member", s.roles(t)["Member"])
	one := s.newPage(t, s.owner, "One", inProject(p))
	two := s.newPage(t, s.owner, "Two", inProject(p))
	three := s.newPage(t, s.owner, "Three", inProject(p))
	child := s.newPage(t, s.owner, "Child", inPage(one))
	leaf := s.newPage(t, s.owner, "Leaf", inPage(child))
	s.requirePageTree(t, member, "HERE: One", "HERE:   Child", "HERE:     Leaf", "HERE: Two", "HERE: Three")

	// Another order, which touches only the page that moves.
	three, _ = s.shift(t, member, three, inProject(p)+before(one), 200, "")
	s.requirePageTree(t, member, "HERE: Three", "HERE: One", "HERE:   Child", "HERE:     Leaf", "HERE: Two")
	if got := s.open(t, member, two, 200, ""); !got.UpdatedAt.Equal(two.UpdatedAt) {
		t.Errorf("the neighbor was updated at %v, want %v", got.UpdatedAt, two.UpdatedAt)
	}
	s.shift(t, member, three, inProject(p), 200, "")
	s.requirePageTree(t, member, "HERE: One", "HERE:   Child", "HERE:     Leaf", "HERE: Two", "HERE: Three")

	// Below another page, to a folder, and to another project with everything below.
	seen := a.audited(t)
	moved, _ := s.shift(t, member, child, inPage(two), 200, "")
	if moved.ID != child.ID || moved.where() != "HERE / Two / Child" || moved.ParentKind != "page" || moved.ParentID != two.ID || !moved.UpdatedAt.After(child.UpdatedAt) {
		t.Errorf("moved to %+v, want the same page at HERE / Two / Child", moved)
	}
	requireAudit(t, a, seen, "page.move", "success "+s.w.ID+` {"page_id": "`+child.ID+`", "parent_id": "`+two.ID+`", "project_id": "`+p.ID+`", "parent_kind": "page", "former_parent_id": "`+one.ID+`"}`)
	moved, _ = s.shift(t, member, moved, inFolder(folder), 200, "")
	s.requirePageTree(t, member, "HERE: One", "HERE: Two", "HERE: Three", "Near: Child", "Near:   Leaf")
	moved, _ = s.shift(t, member, moved, inFolder(far), 200, "")
	s.requirePageTree(t, member, "HERE: One", "HERE: Two", "HERE: Three", "Far: Child", "Far:   Leaf")
	if got := s.open(t, member, leaf, 200, ""); got.where() != "THERE / Far / Child / Leaf" || got.ProjectID != other.ID || !got.UpdatedAt.Equal(leaf.UpdatedAt) {
		t.Errorf("the former link shows %q in %s, want THERE / Far / Child / Leaf in %s, unchanged itself", got.where(), got.ProjectID, other.ID)
	}
	s.shift(t, member, moved, inPage(one)+`,"beforeId":""`, 400, "VALIDATION_FAILED")
	child = s.open(t, member, child, 200, "")
	s.shift(t, member, child, inPage(one), 200, "")
	s.requirePageTree(t, member, "HERE: One", "HERE:   Child", "HERE:     Leaf", "HERE: Two", "HERE: Three")
}

func testRefusedPageMoves(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-stays")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "STAY", "", 201, "")
	open, shut := s.folder(t, p, "Open", ""), s.folder(t, p, "Shut", "")
	shut, _ = s.restrict(t, s.owner, shut, true, 200, "")
	top := s.newPage(t, s.owner, "Top", inProject(p))
	middle := s.newPage(t, s.owner, "Middle", inPage(top))
	leaf := s.newPage(t, s.owner, "Leaf", inPage(middle))
	secret := s.newPage(t, s.owner, "Secret", inFolder(shut))
	_, member := s.member(t, "page-stays-member", roles["Member"])
	readerID, reader := s.member(t, "page-stays-reader", roles["Member"])
	s.assign(t, open.ID, readerID, roles["Guest"])
	_, guest := s.member(t, "page-stays-guest", roles["Guest"])
	foreign := a.newTeam(t, "page-stays-other")
	away, _ := foreign.project(t, foreign.owner, "AWAY", "", 201, "")
	abroad := foreign.newPage(t, foreign.owner, "Abroad", inProject(away))

	seen := a.audited(t)
	s.shift(t, s.owner, top, inPage(top), 409, "MOVE_INTO_DESCENDANT")
	s.shift(t, s.owner, top, inPage(leaf), 409, "MOVE_INTO_DESCENDANT")
	requireAudit(t, a, seen, "page.move",
		"failure MOVE_INTO_DESCENDANT "+s.w.ID+` {"page_id": "`+top.ID+`", "parent_id": "`+top.ID+`", "project_id": "`+p.ID+`", "parent_kind": "page", "former_parent_id": "`+p.ID+`"}`,
		"failure MOVE_INTO_DESCENDANT "+s.w.ID+` {"page_id": "`+top.ID+`", "parent_id": "`+leaf.ID+`", "project_id": "`+p.ID+`", "parent_kind": "page", "former_parent_id": "`+p.ID+`"}`)
	for _, place := range []string{inPage(abroad), inProject(away), inFolder(shut), inPage(secret), inFolder(node{ID: p.ID}), inPage(wikiPage{ID: p.ID})} {
		_, b := s.shift(t, member, leaf, place, 400, "VALIDATION_FAILED")
		requireField(t, b, "parentId")
	}
	s.shift(t, reader, leaf, inFolder(open), 403, "AUTH_FORBIDDEN")
	s.shift(t, guest, leaf, inPage(top), 403, "AUTH_FORBIDDEN")
	s.shift(t, member, secret, inPage(top), 404, "NOT_FOUND")
	s.shift(t, foreign.owner, leaf, inPage(top), 404, "NOT_FOUND")
	s.shift(t, member, leaf, inPage(top)+before(secret), 409, "PAGE_CHANGED")
	s.shift(t, member, leaf, inPage(top)+before(leaf), 409, "PAGE_CHANGED")
	stale := leaf
	leaf = s.rewrite(t, member, leaf, `"icon":"leaf"`, 200, "")
	s.shift(t, member, stale, inPage(top), 409, "PAGE_CHANGED")
	b, _ := apiHTTP(t, a.base, "POST", s.path("pages/"+leaf.ID+"/move"), `{}`, member, 400, "VALIDATION_FAILED")
	requireFields(t, b, "parentId", "parentKind", "updatedAt")
	resting, _ := s.project(t, s.owner, "REST", "", 201, "")
	s.archive(t, s.owner, resting, true, 200, "")
	s.shift(t, s.owner, leaf, inProject(resting), 409, "PROJECT_ARCHIVED")
	s.requirePageTree(t, s.owner, "STAY: Top", "STAY:   Middle", "STAY:     Leaf", "Shut: Secret")
	if got := s.open(t, member, leaf, 200, ""); !got.UpdatedAt.Equal(leaf.UpdatedAt) || got.where() != "STAY / Top / Middle / Leaf" {
		t.Errorf("the refusals left the page at %q since %v", got.where(), got.UpdatedAt)
	}
}

// testPageRoles gives one right after the other to roles, and requires that each allows its
// operation and no other.
func testPageRoles(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-roles")
	p, _ := s.project(t, s.owner, "ROLE", "", 201, "")
	for name, want := range map[string]string{"Owner": everyPageRight, "Admin": everyPageRight, "Member": "view create comment edit", "Guest": "view comment"} {
		_, token := s.member(t, "page-roles-"+strings.ToLower(name), s.roles(t)[name])
		page := s.newPage(t, s.owner, "For "+name, inProject(p))
		if got := s.open(t, token, page, 200, "").may(); got != want {
			t.Errorf("%s may %q, want %q", name, got, want)
		}
	}
	for _, c := range []struct {
		right                               string
		create, edit, move, sharing, remove int
	}{
		{"", 403, 403, 403, 403, 403},
		{"create", 201, 403, 403, 403, 403},
		{"comment", 403, 403, 403, 403, 403},
		{"edit", 403, 200, 200, 403, 403},
		{"share", 403, 403, 403, 200, 403},
		{"delete", 403, 403, 403, 403, 204},
	} {
		t.Run("only "+c.right, func(t *testing.T) {
			grants := []string{"page.view"}
			if c.right != "" {
				grants = append(grants, "page."+c.right)
			}
			_, token := s.member(t, "page-roles-only-"+c.right+"x", s.role(t, "Only "+c.right, all(grants...)...))
			page := s.newPage(t, s.owner, "Page "+c.right, inProject(p))
			if got, want := s.open(t, token, page, 200, "").may(), strings.TrimSpace("view "+c.right); got != want {
				t.Errorf("may %q, want %q", got, want)
			}
			code := func(status int) string {
				if status == 403 {
					return "AUTH_FORBIDDEN"
				}
				return ""
			}
			s.write(t, token, "Another", inPage(page), c.create, code(c.create))
			s.rewrite(t, token, page, `"title":"Edited"`, c.edit, code(c.edit))
			s.shift(t, token, s.open(t, token, page, 200, ""), inProject(p), c.move, code(c.move))
			apiHTTP(t, a.base, "GET", s.path("pages/"+page.ID+"/sharing"), "", token, c.sharing, code(c.sharing))
			s.share(t, token, page, "restricted", nil, c.sharing, code(c.sharing))
			apiHTTP(t, a.base, "DELETE", s.path("pages/"+page.ID), "", token, c.remove, code(c.remove))
		})
	}
	// Whoever may not view pages finds none, whatever else they hold.
	_, blind := s.member(t, "page-roles-blind", s.role(t, "Blind", all("folder.view", "page.create", "page.edit", "page.delete")...))
	page := s.newPage(t, s.owner, "Unseen", inProject(p))
	s.requirePageTree(t, blind)
	s.requireFound(t, blind, "")
	s.open(t, blind, page, 404, "NOT_FOUND")
	s.rewrite(t, blind, page, `"title":"Refused"`, 404, "NOT_FOUND")
	s.write(t, blind, "Refused", inProject(p), 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "DELETE", s.path("pages/"+page.ID), "", blind, 404, "NOT_FOUND")
}

func testPageVisibility(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-privacy")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "OWN", "", 201, "")
	_, ada := s.member(t, "page-privacy-ada", roles["Member"])
	bobID, bob := s.member(t, "page-privacy-bob", roles["Member"])
	_, admin := s.member(t, "page-privacy-admin", roles["Admin"])
	top := s.newPage(t, ada, "Top", inProject(p))
	child := s.newPage(t, ada, "Child", inPage(top))
	leaf := s.newPage(t, bob, "Leaf", inPage(child))
	born := s.newPage(t, ada, "Born private", inProject(p)+`,"visibility":"private"`)
	if born.Visibility != "private" {
		t.Errorf("created %+v, want it private", born)
	}
	everything := []string{"OWN: Top", "OWN:   Child", "OWN:     Leaf"}
	for _, token := range []string{s.owner, admin, bob} {
		s.requirePageTree(t, token, everything...)
	}

	// Private is for the owner alone, and everything that inherits below is as well, whoever wrote it.
	seen := a.audited(t)
	sharing, _ := s.share(t, ada, child, "private", nil, 200, "")
	if sharing.Visibility != "private" || len(sharing.People) != 0 || sharing.Owner == nil || sharing.Owner.Name != "page-privacy-ada" || !sharing.UpdatedAt.After(child.UpdatedAt) {
		t.Errorf("shared as %+v, want it private for its owner", sharing)
	}
	requireAudit(t, a, seen, "page.share", "success "+s.w.ID+` {"people": [], "page_id": "`+child.ID+`", "project_id": "`+p.ID+`", "visibility": "private"}`)
	for name, token := range map[string]string{"the owner of the workspace": s.owner, "an administrator": admin, "the author below": bob} {
		t.Run(name, func(t *testing.T) {
			s.requirePageTree(t, token, "OWN: Top")
			for _, hidden := range []wikiPage{child, leaf, born} {
				s.open(t, token, hidden, 404, "NOT_FOUND")
			}
			s.requireFound(t, token, "", "Top")
		})
	}
	s.requirePageTree(t, ada, "OWN: Top", "OWN:   Child", "OWN:     Leaf", "OWN: Born private")
	b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+leaf.ID+"/sharing"), "", ada, 200, "")
	if below := decoded[pageSharing](t, b); below.Visibility != "inherited" || below.InheritedFrom == nil || *below.InheritedFrom != child.ID {
		t.Errorf("the page below shows %s, want that it follows %s", b, child.ID)
	}

	// A page below can choose an audience of its own. Its reader learns nothing about what is above.
	s.share(t, ada, leaf, "restricted", []string{selecting(bobID)}, 200, "")
	s.requirePageTree(t, bob, "OWN: Top", "OWN:   (page)", "OWN:     Leaf")
	if got := s.open(t, bob, leaf, 200, ""); got.where() != "OWN / Top / (page) / Leaf" || !got.Ancestors[2].PathOnly || got.may() != everyPageRight {
		t.Errorf("the author sees %q and may %q", got.where(), got.may())
	}
	s.open(t, bob, child, 404, "NOT_FOUND")
	s.share(t, bob, leaf, "inherited", nil, 403, "AUTH_FORBIDDEN")

	// Open again, for everybody who was there before.
	s.share(t, ada, child, "inherited", nil, 200, "")
	s.requirePageTree(t, admin, "OWN: Top", "OWN:   Child")
	s.share(t, bob, leaf, "inherited", nil, 200, "")
	s.requirePageTree(t, admin, everything...)
}

func testSelectedPeople(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-people")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "PICK", "", 201, "")
	folder := s.folder(t, p, "Team", "")
	folder, _ = s.restrict(t, s.owner, folder, true, 200, "")
	page := s.newPage(t, s.owner, "Plan", inFolder(folder))
	s.newPage(t, s.owner, "Below", inPage(page))
	s.newPage(t, s.owner, "Other", inFolder(folder))
	adaID, ada := s.member(t, "page-people-ada", roles["Admin"])
	bobID, bob := s.member(t, "page-people-bob")

	// Bob holds no role at all, and Ada one that ends at the folder.
	sharing, _ := s.share(t, s.owner, page, "restricted", []string{selecting(bobID, "page.comment"), selecting(adaID, "page.edit", "page.view")}, 200, "")
	got := []string{}
	for _, person := range sharing.People {
		got = append(got, person.Name+": "+strings.Join(person.Permissions, " "))
	}
	if want := []string{"page-people-ada: page.view page.edit", "page-people-bob: page.view page.comment"}; !slices.Equal(got, want) || sharing.People[0].ID != adaID || sharing.People[0].Email == "" {
		t.Errorf("selected %q, want %q", got, want)
	}
	s.requirePageTree(t, bob, ": Plan", ":   Below")
	s.requireTree(t, bob, "(project)", "  (folder)")
	if got := s.open(t, bob, page, 200, ""); got.where() != "(project) / (folder) / Plan" || got.may() != "view comment" {
		t.Errorf("bob sees %q and may %q, want no name of what holds it, and only a view and comments", got.where(), got.may())
	}
	s.rewrite(t, bob, page, `"title":"Refused"`, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("pages/"+page.ID+"/sharing"), "", bob, 403, "AUTH_FORBIDDEN")
	if got := s.open(t, ada, page, 200, "").may(); got != "view create edit" {
		t.Errorf("ada may %q, want view create edit", got)
	}
	edited := s.rewrite(t, ada, s.open(t, ada, page, 200, ""), `"title":"Plans"`, 200, "")
	s.newPage(t, ada, "By Ada", inPage(page))
	apiHTTP(t, a.base, "DELETE", s.path("pages/"+page.ID), "", ada, 403, "AUTH_FORBIDDEN")

	// The same audience again changes nothing.
	again, _ := s.share(t, s.owner, page, "restricted", []string{selecting(adaID, "page.edit"), selecting(bobID, "page.comment"), selecting(s.w.OwnerID)}, 200, "")
	if !again.UpdatedAt.Equal(edited.UpdatedAt) {
		t.Errorf("the same audience changed the page at %v, want it as of %v", again.UpdatedAt, edited.UpdatedAt)
	}

	// Another right, and then none any more.
	s.share(t, s.owner, page, "restricted", []string{selecting(bobID, "page.delete")}, 200, "")
	if got := s.open(t, bob, page, 200, "").may(); got != "view delete" {
		t.Errorf("bob may %q, want view delete", got)
	}
	s.open(t, ada, page, 404, "NOT_FOUND")
	s.requirePageTree(t, ada)
	apiHTTP(t, a.base, "PATCH", s.path("pages/"+page.ID), `{"updatedAt":"`+written(edited.UpdatedAt)+`","title":"Refused"}`, ada, 404, "NOT_FOUND")

	// Whoever leaves the workspace is out, also after they return.
	apiHTTP(t, a.base, "DELETE", s.path("members/"+bobID), "", s.owner, 204, "")
	s.open(t, bob, page, 404, "NOT_FOUND")
	a.state.AddMember(t, s.w.ID, bobID)
	s.open(t, bob, page, 404, "NOT_FOUND")
	b, _ := apiHTTP(t, a.base, "GET", s.path("pages/"+page.ID+"/sharing"), "", s.owner, 200, "")
	if left := decoded[pageSharing](t, b); len(left.People) != 0 {
		t.Errorf("shared with %+v, want nobody", left.People)
	}
}

func testRefusedSharing(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-sharers")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "GIVE", "", 201, "")
	page := s.newPage(t, s.owner, "Plan", inProject(p))
	bobID, bob := s.member(t, "page-sharers-bob", roles["Guest"])
	carolID, _ := s.member(t, "page-sharers-carol")
	sharerID, sharer := s.member(t, "page-sharers-sharer", s.role(t, "Sharer", all("page.view", "page.comment", "page.share")...))
	stranger := a.create(t, "page-sharers-stranger")
	idle := a.create(t, "page-sharers-idle")
	a.state.AddMember(t, s.w.ID, idle.ID)
	a.state.SetIdentityEnabled(t, idle.ID, "staff", false)

	refuse := func(token, visibility, field string, people ...string) {
		t.Helper()
		_, b := s.share(t, token, page, visibility, people, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	refuse(s.owner, "restricted", "people", selecting(stranger.ID))
	refuse(s.owner, "restricted", "people", selecting(idle.ID))
	refuse(s.owner, "restricted", "people", selecting(bobID), selecting(strings.ToUpper(bobID)))
	refuse(s.owner, "private", "people", selecting(bobID))
	refuse(s.owner, "restricted", "people.0.permissions", selecting(bobID, "page.publish"))
	refuse(s.owner, "published", "visibility")
	s.shareFrom(t, s.owner, wikiPage{ID: page.ID, UpdatedAt: page.UpdatedAt.Add(-time.Second)}, "private", nil, 409, "PAGE_CHANGED")
	s.share(t, bob, page, "restricted", nil, 403, "AUTH_FORBIDDEN")
	// Nobody hands out what they lack, or takes the page away from its owner.
	s.share(t, sharer, page, "restricted", []string{selecting(carolID, "page.edit")}, 403, "DELEGATION_EXCEEDED")
	s.share(t, sharer, page, "private", nil, 403, "AUTH_FORBIDDEN")
	if got := s.open(t, bob, page, 200, ""); got.Visibility != "inherited" || !got.UpdatedAt.Equal(page.UpdatedAt) {
		t.Errorf("the refusals left %+v, want it unchanged", got)
	}

	// A sharer who does not select themselves keeps what they hold.
	sharing, _ := s.share(t, sharer, page, "restricted", []string{selecting(carolID, "page.comment")}, 200, "")
	if len(sharing.People) != 2 || sharing.People[1].ID != sharerID || strings.Join(sharing.People[1].Permissions, " ") != "page.view page.comment page.share" {
		t.Errorf("shared with %+v, want the sharer among them", sharing.People)
	}
	if got := s.open(t, s.owner, page, 200, "").may(); got != everyPageRight {
		t.Errorf("the owner may %q, want %q", got, everyPageRight)
	}
	// Opening it would give the members of the project more than the sharer holds.
	s.member(t, "page-sharers-editor", roles["Member"])
	s.share(t, sharer, page, "inherited", nil, 403, "DELEGATION_EXCEEDED")
	s.open(t, bob, page, 404, "NOT_FOUND")
	s.share(t, s.owner, page, "inherited", nil, 200, "")
	s.open(t, bob, page, 200, "")
}

func testMovedAudience(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-audience")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "SHOW", "", 201, "")
	other, _ := s.project(t, s.owner, "ELSE", "", 201, "")
	adaID, ada := s.member(t, "page-audience-ada", roles["Member"])
	bobID, bob := s.member(t, "page-audience-bob", roles["Member"])
	private := s.newPage(t, s.owner, "Private", inProject(p)+`,"visibility":"private"`)
	follower := s.newPage(t, s.owner, "Follower", inPage(private))
	below := s.newPage(t, s.owner, "Below", inPage(follower))
	chosen := s.newPage(t, s.owner, "Chosen", inPage(private))
	s.share(t, s.owner, chosen, "restricted", []string{selecting(adaID, "page.edit")}, 200, "")
	s.requirePageTree(t, ada, "SHOW: (page)", "SHOW:   Chosen")
	s.requirePageTree(t, bob)

	// What inherits is open where it goes. What chose an audience keeps it.
	follower, _ = s.shift(t, s.owner, follower, inProject(other), 200, "")
	chosen = s.open(t, s.owner, chosen, 200, "")
	chosen, _ = s.shift(t, s.owner, chosen, inProject(other), 200, "")
	if chosen.Visibility != "restricted" {
		t.Errorf("moved to %+v, want it restricted", chosen)
	}
	s.requirePageTree(t, bob, "ELSE: Follower", "ELSE:   Below")
	s.requirePageTree(t, ada, "ELSE: Follower", "ELSE:   Below", "ELSE: Chosen")
	if got := s.open(t, ada, chosen, 200, "").may(); got != "view create edit" {
		t.Errorf("ada may %q, want view create edit as before", got)
	}

	// Ada may edit and add pages on both sides, but not share.
	follower = s.open(t, ada, follower, 200, "")
	s.shift(t, ada, follower, inPage(chosen), 403, "AUTH_FORBIDDEN")
	s.requirePageTree(t, bob, "ELSE: Follower", "ELSE:   Below")
	inside := s.newPage(t, s.owner, "Inside", inPage(chosen))
	s.shift(t, ada, inside, inProject(other), 403, "AUTH_FORBIDDEN")
	s.open(t, bob, inside, 404, "NOT_FOUND")
	// With the right to share they still cannot open it to people who then may do more than they.
	s.share(t, s.owner, chosen, "restricted", []string{selecting(adaID, "page.share", "page.edit")}, 200, "")
	s.shift(t, ada, inside, inProject(other), 403, "DELEGATION_EXCEEDED")
	s.share(t, s.owner, chosen, "restricted", []string{selecting(adaID, "page.share", "page.edit", "page.comment", "page.delete"), selecting(bobID)}, 200, "")
	s.shift(t, ada, inside, inProject(other), 200, "")
	s.requirePageTree(t, bob, "ELSE: Follower", "ELSE:   Below", "ELSE: Chosen", "ELSE: Inside")

	// Below a private page it is hidden again, with everything that inherits from it.
	follower = s.open(t, s.owner, follower, 200, "")
	s.shift(t, s.owner, follower, inPage(private), 200, "")
	s.open(t, bob, below, 404, "NOT_FOUND")
	s.requirePageTree(t, bob, "ELSE: Chosen", "ELSE: Inside")
}

// testHiddenPages looks for a private page in everything that can name one.
func testHiddenPages(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-hidden")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "HIDE", "", 201, "")
	docs, internal := s.folder(t, p, "Docs", ""), s.folder(t, p, "Internal", "")
	guestID, guest := s.member(t, "page-hidden-guest")
	s.assign(t, docs.ID, guestID, roles["Guest"])
	shown := s.newPage(t, s.owner, "Shown", inFolder(docs))
	secret := s.newPage(t, s.owner, "Secret", inPage(shown))
	under := s.newPage(t, s.owner, "Secret below", inPage(secret))
	s.newPage(t, s.owner, "Secret elsewhere", inFolder(internal))
	s.requirePageTree(t, guest, "Docs: Shown", "Docs:   Secret", "Docs:     Secret below")
	for _, page := range []wikiPage{shown, secret, under} {
		s.visit(t, guest, page, 204, "")
	}
	a.arrange(t, guest, s.w.ID, `{"favorites":[{"type":"page","id":"`+secret.ID+`"},{"type":"page","id":"`+shown.ID+`"}]}`,
		with(t, defaultNavigation, `{"favorites":[{"type":"page","id":"`+secret.ID+`"},{"type":"page","id":"`+shown.ID+`"}]}`))

	secret = s.open(t, s.owner, secret, 200, "")
	s.share(t, s.owner, secret, "private", nil, 200, "")
	s.requirePageTree(t, guest, "Docs: Shown")
	s.requireFound(t, guest, "", "Shown")
	s.requireFound(t, guest, "secret")
	s.requireRecent(t, guest, "", "Shown")
	a.requireNavigation(t, guest, s.w.ID, with(t, defaultNavigation, `{"favorites":[{"type":"page","id":"`+shown.ID+`"}]}`))
	a.refuse(t, guest, s.w.ID, `{"favorites":[{"type":"page","id":"`+secret.ID+`"}]}`)
	// Each operation answers as for a page that does not exist.
	unknown := wikiPage{ID: "0198c0de-0000-7000-8000-000000000000", UpdatedAt: secret.UpdatedAt}
	for _, page := range []wikiPage{secret, under, unknown} {
		s.open(t, guest, page, 404, "NOT_FOUND")
		s.rewrite(t, guest, page, `"title":"Refused"`, 404, "NOT_FOUND")
		s.shift(t, guest, page, inPage(shown), 404, "NOT_FOUND")
		s.shareFrom(t, guest, page, "inherited", nil, 404, "NOT_FOUND")
		s.visit(t, guest, page, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "GET", s.path("pages/"+page.ID+"/sharing"), "", guest, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "DELETE", s.path("pages/"+page.ID), "", guest, 404, "NOT_FOUND")
		_, b := s.write(t, guest, "Refused", inPage(page), 400, "VALIDATION_FAILED")
		requireField(t, b, "parentId")
	}
	// Nor is it in the Trash of somebody who may delete and purge pages there.
	s.replace(t, s.owner, docs.ID, guestID, []workspaceRole{roles["Admin"]}, []workspaceRole{roles["Guest"]}, 200, "")
	deletion := s.discard(t, s.owner, "page", secret.ID)
	s.requireTrash(t, s.owner, "page Secret in HIDE restore purge")
	s.requireTrash(t, guest)
	s.restore(t, guest, deletion, "", 404, "NOT_FOUND")
	s.purge(t, guest, deletion, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requirePageTree(t, s.owner, "Docs: Shown", "Docs:   Secret", "Docs:     Secret below", "Internal: Secret elsewhere")
	s.requirePageTree(t, guest, "Docs: Shown")
}

func testFoundPages(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-search")
	p, _ := s.project(t, s.owner, "SEEK", "", 201, "")
	folder := s.folder(t, p, "Docs", "")
	memberID, member := s.member(t, "page-search-member", s.roles(t)["Member"])
	plan := s.newPage(t, s.owner, "Plan 100%", inFolder(folder))
	beta := s.newPage(t, s.owner, "beta plan", inPage(plan))
	s.newPage(t, s.owner, "Alpha", inProject(p))
	s.newPage(t, member, "My plan", inProject(p)+`,"visibility":"private"`)
	s.requireFound(t, member, "PLAN", "beta plan", "My plan", "Plan 100%")
	s.requireFound(t, s.owner, "plan", "beta plan", "Plan 100%")
	s.requireFound(t, s.owner, "0%25", "Plan 100%")
	s.requireFound(t, s.owner, "", "Alpha", "beta plan", "Plan 100%")
	s.requireFound(t, s.owner, "nothing")
	b, _ := apiHTTP(t, a.base, "GET", s.path("pages?query=plan&limit=1&page=2"), "", member, 200, "")
	second := decoded[pageOf[wikiPage]](t, b)
	if second.Total != 3 || second.Page != 2 || second.Limit != 1 || len(second.Items) != 1 || second.Items[0].Title != "My plan" {
		t.Errorf("the second page of the search is %s, want My plan of 3", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("pages?query=beta"), "", member, 200, "")
	if found := decoded[pageOf[wikiPage]](t, b); len(found.Items) != 1 || found.Items[0].where() != "SEEK / Docs / Plan 100% / beta plan" || found.Items[0].may() != "view create comment edit" {
		t.Errorf("the search shows %s, want the place and what the caller may do", b)
	}
	apiHTTP(t, a.base, "GET", s.path("pages?limit=101"), "", member, 400, "VALIDATION_FAILED")

	s.requireRecent(t, member, "")
	s.visit(t, member, plan, 204, "")
	s.visit(t, member, beta, 204, "")
	s.requireRecent(t, member, "", "beta plan", "Plan 100%")
	s.visit(t, member, plan, 204, "")
	s.requireRecent(t, member, "", "Plan 100%", "beta plan")
	s.requireRecent(t, member, "?limit=1", "Plan 100%")
	s.requireRecent(t, s.owner, "")
	// A role that ends takes them away, and one that returns brings them back.
	s.replace(t, s.owner, s.w.ID, memberID, nil, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	s.requireRecent(t, member, "")
	s.requireFound(t, member, "", "My plan")
	s.assign(t, s.w.ID, memberID, s.roles(t)["Guest"])
	s.requireRecent(t, member, "", "Plan 100%", "beta plan")

	foreign := a.newTeam(t, "page-search-other")
	for _, path := range []string{"pages", "recent-pages"} {
		apiHTTP(t, a.base, "GET", s.path(path), "", foreign.owner, 404, "NOT_FOUND")
	}
}

func testTrashedPages(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-trash")
	p, _ := s.project(t, s.owner, "BIN", "", 201, "")
	memberID, member := s.member(t, "page-trash-member", s.roles(t)["Member"])
	first := s.newPage(t, s.owner, "First", inProject(p))
	plan := s.newPage(t, s.owner, "Plan", inProject(p))
	s.newPage(t, s.owner, "Last", inProject(p))
	child := s.newPage(t, s.owner, "Child", inPage(plan))
	note := s.newPage(t, member, "Private note", inPage(child)+`,"visibility":"private"`)
	early := s.newPage(t, s.owner, "Early", inPage(plan))
	whole := []string{"BIN: First", "BIN: Plan", "BIN:   Child", "BIN:     Private note", "BIN: Last"}
	earlier := s.discard(t, s.owner, "page", early.ID)
	// The owner of the workspace may take the note along only once its author lets them.
	apiHTTP(t, a.base, "DELETE", s.path("pages/"+plan.ID), "", s.owner, 409, "PAGE_HIDDEN_SUB_PAGES")
	s.share(t, member, note, "restricted", []string{selecting(plan.Owner.ID, "page.delete")}, 200, "")
	s.requirePageTree(t, s.owner, whole...)

	apiHTTP(t, a.base, "DELETE", s.path("pages/"+plan.ID), "", member, 403, "AUTH_FORBIDDEN")
	seen := a.audited(t)
	deletion := s.discard(t, s.owner, "page", plan.ID)
	requireAudit(t, a, seen, "page.delete", "success "+s.w.ID+` {"page_id": "`+plan.ID+`", "project_id": "`+p.ID+`", "deletion_id": "`+deletion+`"}`)
	apiHTTP(t, a.base, "DELETE", s.path("pages/"+plan.ID), "", s.owner, 404, "NOT_FOUND")
	s.requirePageTree(t, s.owner, "BIN: First", "BIN: Last")
	s.requirePageTree(t, member, "BIN: First", "BIN: Last")
	s.requireFound(t, member, "", "First", "Last")
	s.open(t, s.owner, child, 404, "NOT_FOUND")
	s.requireTrash(t, s.owner, "page Plan in BIN restore purge", "page Early in BIN restore purge")
	// Whoever may neither delete nor purge does not find it.
	s.requireTrash(t, member)
	s.restore(t, member, deletion, "", 403, "AUTH_FORBIDDEN")
	s.purge(t, member, deletion, 403, "AUTH_FORBIDDEN")

	// A new page and another order do not move the place that it returns to.
	s.newPage(t, s.owner, "Newer", inProject(p))
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requirePageTree(t, member, "BIN: First", "BIN: Plan", "BIN:   Child", "BIN:     Private note", "BIN: Last", "BIN: Newer")
	s.requireTrash(t, s.owner, "page Early in BIN restore purge")
	s.restore(t, s.owner, earlier, "", 204, "")
	s.requirePageTree(t, s.owner, "BIN: First", "BIN: Plan", "BIN:   Child", "BIN:     Private note", "BIN:   Early", "BIN: Last", "BIN: Newer")

	// To another parent, of the same project.
	deletion = s.discard(t, s.owner, "page", child.ID)
	elsewhere, _ := s.project(t, s.owner, "ELSE", "", 201, "")
	folder, abroad := s.folder(t, p, "Folder", ""), s.folder(t, elsewhere, "Abroad", "")
	for _, parentID := range []string{abroad.ID, s.newPage(t, s.owner, "Foreign", inProject(elsewhere)).ID, "0198c0de-0000-7000-8000-000000000000", child.ID} {
		requireField(t, s.restore(t, s.owner, deletion, below(parentID), 400, "VALIDATION_FAILED"), "parentId")
	}
	s.restore(t, s.owner, deletion, below(first.ID), 204, "")
	if got := s.open(t, s.owner, child, 200, ""); got.where() != "BIN / First / Child" {
		t.Errorf("restored to %q, want BIN / First / Child", got.where())
	}
	s.restore(t, s.owner, s.discard(t, s.owner, "page", child.ID), below(folder.ID), 204, "")
	s.restore(t, s.owner, s.discard(t, s.owner, "page", early.ID), below(""), 204, "")
	s.requirePageTree(t, member, "BIN: First", "BIN: Plan", "BIN: Last", "BIN: Newer", "BIN: Early", "ELSE: Foreign", "Folder: Child", "Folder:   Private note")

	// The owner of a page can delete it without a role that does, but not purge it.
	own := s.newPage(t, member, "Own", inProject(p))
	deletion = s.discard(t, member, "page", own.ID)
	s.requireTrash(t, member, "page Own in BIN restore")
	s.purge(t, member, deletion, 403, "AUTH_FORBIDDEN")
	s.replace(t, s.owner, s.w.ID, memberID, []workspaceRole{s.roles(t)["Guest"]}, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	s.requireTrash(t, member, "page Own in BIN")
	s.restore(t, member, deletion, "", 403, "AUTH_FORBIDDEN")
	s.archive(t, s.owner, p, true, 200, "")
	s.restore(t, s.owner, deletion, "", 409, "PROJECT_ARCHIVED")
}

func testTrashedPageParents(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-orphans")
	p, _ := s.project(t, s.owner, "GONE", "", 201, "")
	folder := s.folder(t, p, "Docs", "")
	kept := s.newPage(t, s.owner, "Kept", inProject(p))
	parent := s.newPage(t, s.owner, "Parent", inFolder(folder))
	child := s.newPage(t, s.owner, "Child", inPage(parent))
	s.newPage(t, s.owner, "Grandchild", inPage(child))
	private := s.newPage(t, s.owner, "Private", inFolder(folder)+`,"visibility":"private"`)

	childGone := s.discard(t, s.owner, "page", child.ID)
	parentGone := s.discard(t, s.owner, "page", parent.ID)
	s.restore(t, s.owner, childGone, "", 409, "RESTORE_PARENT_UNAVAILABLE")
	folderGone := s.discard(t, s.owner, "folder", folder.ID)
	s.restore(t, s.owner, parentGone, "", 409, "RESTORE_PARENT_UNAVAILABLE")
	s.restore(t, s.owner, parentGone, below(folder.ID), 409, "RESTORE_PARENT_UNAVAILABLE")
	s.open(t, s.owner, private, 404, "NOT_FOUND")
	s.requirePageTree(t, s.owner, "GONE: Kept")
	// The folder brings back what went with it, and nothing else.
	s.restore(t, s.owner, folderGone, "", 204, "")
	s.requirePageTree(t, s.owner, "GONE: Kept", "Docs: Private")
	s.discard(t, s.owner, "folder", folder.ID)
	// A child of a page in the Trash returns elsewhere, with all below.
	s.restore(t, s.owner, childGone, below(kept.ID), 204, "")
	s.requirePageTree(t, s.owner, "GONE: Kept", "GONE:   Child", "GONE:     Grandchild")

	projectGone := s.discard(t, s.owner, "project", p.ID)
	s.requirePageTree(t, s.owner)
	s.requireFound(t, s.owner, "")
	s.restore(t, s.owner, parentGone, "", 409, "RESTORE_PARENT_UNAVAILABLE")
	s.restore(t, s.owner, projectGone, "", 204, "")
	s.requirePageTree(t, s.owner, "GONE: Kept", "GONE:   Child", "GONE:     Grandchild")
}

func testPurgedPages(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-purge")
	p, _ := s.project(t, s.owner, "ASH", "", 201, "")
	other, _ := s.project(t, s.owner, "FAR", "", 201, "")
	folder := s.folder(t, p, "Docs", "")
	memberID, member := s.member(t, "page-purge-member", s.roles(t)["Member"])
	parent := s.newPage(t, s.owner, "Parent", inProject(p))
	child := s.newPage(t, s.owner, "Child", inPage(parent))
	s.share(t, s.owner, child, "restricted", []string{selecting(memberID)}, 200, "")
	s.visit(t, member, child, 204, "")
	s.newPage(t, s.owner, "Stays", inProject(p))
	childGone := s.discard(t, s.owner, "page", child.ID)
	parentGone := s.discard(t, s.owner, "page", parent.ID)
	s.requireTrash(t, s.owner, "page Parent in ASH restore purge", "page Child in ASH restore purge")
	s.purge(t, s.owner, parentGone, 204, "")
	s.requireTrash(t, s.owner)
	s.restore(t, s.owner, childGone, "", 404, "NOT_FOUND")
	s.requirePageTree(t, s.owner, "ASH: Stays")

	// A folder takes the pages in it, also those that were deleted before.
	inside := s.newPage(t, s.owner, "Inside", inFolder(folder))
	s.discard(t, s.owner, "page", s.newPage(t, s.owner, "Before", inPage(inside)).ID)
	folderGone := s.discard(t, s.owner, "folder", folder.ID)
	s.requireTrash(t, s.owner, "folder Docs in ASH restore purge", "page Before in ASH restore purge")
	s.purge(t, s.owner, folderGone, 204, "")
	s.requireTrash(t, s.owner)

	// What went to the Trash from below follows its parent to another project, and is purged there.
	moving := s.newPage(t, s.owner, "Moving", inProject(p))
	lost := s.newPage(t, s.owner, "Lost", inPage(moving))
	s.discard(t, s.owner, "page", lost.ID)
	s.shift(t, s.owner, moving, inProject(other), 200, "")
	s.requireTrash(t, s.owner, "page Lost in FAR restore purge")
	projectGone := s.discard(t, s.owner, "project", p.ID)
	s.purge(t, s.owner, projectGone, 204, "")
	s.requirePageTree(t, s.owner, "FAR: Moving")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", other.ID), 204, "")
	s.requireTrash(t, s.owner)

	// The cleanup purges what is old enough.
	last, _ := s.project(t, s.owner, "OLD", "", 201, "")
	expired := s.discard(t, s.owner, "page", s.newPage(t, s.owner, "Expired", inProject(last)).ID)
	young := s.discard(t, s.owner, "page", s.newPage(t, s.owner, "Young", inProject(last)).ID)
	a.state.BackdateDeletion(t, expired, 31*24*time.Hour)
	startServer(t, append([]string{"TRASH_CLEANUP_INTERVAL=1s"}, generousLimits...)...)
	support.Poll(t, 30*time.Second, "the purge of the older page", func() bool { return len(s.trash(t, s.owner)) == 1 })
	s.requireTrash(t, s.owner, "page Young in OLD restore purge")
	s.restore(t, s.owner, young, "", 204, "")
	s.requirePageTree(t, s.owner, "OLD: Young")
}

// expectPages requires that the next message names these pages, in any order.
func (w watcher) expectPages(t *testing.T, s team, changed, removed []wikiPage) {
	t.Helper()
	ids := func(pages []wikiPage) []string {
		ids := make([]string, len(pages))
		for i, p := range pages {
			ids[i] = p.ID
		}
		slices.Sort(ids)
		return ids
	}
	message := w.next(t)
	got := decoded[liveEvent](t, []byte(message))
	slices.Sort(got.Changed)
	slices.Sort(got.Removed)
	if got.Type != "pages" || got.WorkspaceID != s.w.ID || !slices.Equal(got.Changed, ids(changed)) || !slices.Equal(got.Removed, ids(removed)) {
		t.Fatalf("received %s, want %q changed and %q removed", message, ids(changed), ids(removed))
	}
}

func testLivePages(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-live")
	p, _ := s.project(t, s.owner, "LIVE", "", 201, "")
	docs, internal := s.folder(t, p, "Docs", ""), s.folder(t, p, "Internal", "")
	guestID, guestToken := s.member(t, "page-live-guest")
	s.assign(t, docs.ID, guestID, s.roles(t)["Guest"])
	owner, guest := watch(t, a.base, s.owner, s.w.ID), watch(t, a.base, guestToken, s.w.ID)
	some := func(pages ...wikiPage) []wikiPage { return pages }

	// Each step tells the guest about nothing but what comes next in their messages.
	shown := s.newPage(t, s.owner, "Shown", inFolder(docs))
	guest.expectPages(t, s, some(shown), nil)
	owner.expectPages(t, s, some(shown), nil)
	hidden := s.newPage(t, s.owner, "Hidden", inFolder(internal))
	owner.expectPages(t, s, some(hidden), nil)
	private := s.newPage(t, s.owner, "Private", inPage(shown)+`,"visibility":"private"`)
	owner.expectPages(t, s, some(private), nil)
	private = s.rewrite(t, s.owner, private, `"title":"Still private"`, 200, "")
	owner.expectPages(t, s, some(private), nil)
	below := s.newPage(t, s.owner, "Below", inPage(private))
	owner.expectPages(t, s, some(below), nil)

	// A grant tells the person concerned, also about what inherits it.
	s.share(t, s.owner, private, "restricted", []string{selecting(guestID, "page.edit")}, 200, "")
	guest.expectPages(t, s, some(private, below), nil)
	owner.expectPages(t, s, some(private, below), nil)
	s.share(t, s.owner, private, "restricted", []string{selecting(guestID)}, 200, "")
	guest.expectPages(t, s, some(private, below), nil)
	s.share(t, s.owner, private, "restricted", nil, 200, "")
	guest.expectPages(t, s, nil, some(private, below))
	private = s.open(t, s.owner, private, 200, "")
	s.rewrite(t, s.owner, private, `"title":"Private again"`, 200, "")

	// Moves out of reach and back.
	shown = s.open(t, s.owner, shown, 200, "")
	shown, _ = s.shift(t, s.owner, shown, inFolder(internal), 200, "")
	guest.expectPages(t, s, nil, some(shown))
	shown = s.rewrite(t, s.owner, shown, `"title":"Unseen"`, 200, "")
	s.shift(t, s.owner, shown, inFolder(docs), 200, "")
	guest.expectPages(t, s, some(shown), nil)

	// The Trash and what returns from it. A private page there is no news.
	s.discard(t, s.owner, "page", below.ID)
	deletion := s.discard(t, s.owner, "page", shown.ID)
	guest.expectPages(t, s, nil, some(shown))
	s.restore(t, s.owner, deletion, "", 204, "")
	guest.expectPages(t, s, some(shown), nil)
	s.visit(t, s.owner, shown, 204, "")
	s.purge(t, s.owner, s.discard(t, s.owner, "page", shown.ID), 204, "")
	guest.expectPages(t, s, nil, some(shown))

	// More pages at once than a message names.
	top := s.newPage(t, s.owner, "Top", inFolder(docs))
	for i := range 101 {
		s.newPage(t, s.owner, "Page "+strconv.Itoa(i), inPage(top))
	}
	many := watch(t, a.base, guestToken, s.w.ID)
	s.share(t, s.owner, top, "private", nil, 200, "")
	for message := many.next(t); ; message = many.next(t) {
		if message == `{"type":"refresh","workspaceId":"`+s.w.ID+`"}` {
			break
		}
		if !strings.HasPrefix(message, `{"type":"pages",`) {
			t.Fatalf("received %s, want a refresh", message)
		}
	}
}

func testPageRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "page-races")
	p, _ := s.project(t, s.owner, "RACE", "", 201, "")
	one, two := s.newPage(t, s.owner, "One", inProject(p)), s.newPage(t, s.owner, "Two", inProject(p))
	// Two moves that together would make a circle.
	move := func(from, below wikiPage, want int) call {
		return call{method: "POST", path: s.path("pages/" + from.ID + "/move"), body: `{"updatedAt":"` + written(from.UpdatedAt) + `",` + inPage(below) + `}`, token: s.owner, want: want}
	}
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), move(one, two, 200), move(two, one, 409))
	if got := s.pageTree(t, s.owner); len(got) != 2 {
		t.Errorf("the pages are %q, want both", got)
	}

	// An edit that waits for the end of its right.
	bobID, bob := s.member(t, "page-races-bob")
	shared := s.newPage(t, s.owner, "Shared", inProject(p))
	s.share(t, s.owner, shared, "restricted", []string{selecting(bobID, "page.edit")}, 200, "")
	shared = s.open(t, s.owner, shared, 200, "")
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID),
		call{method: "PUT", path: s.path("pages/" + shared.ID + "/sharing"), body: `{"updatedAt":"` + written(shared.UpdatedAt) + `","visibility":"restricted"}`, token: s.owner, want: 200},
		call{method: "PATCH", path: s.path("pages/" + shared.ID), body: `{"updatedAt":"` + written(shared.UpdatedAt) + `","title":"Too late"}`, token: bob, want: 404})
	if got := s.open(t, s.owner, shared, 200, ""); got.Title != "Shared" {
		t.Errorf("the title is %q, want Shared", got.Title)
	}
}
