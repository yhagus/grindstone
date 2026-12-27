package migration_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// fixtureItem is an item as the caller sees it. A field that they may not view is
// missing from the answer and nil here.
type fixtureItem struct {
	ID, ScopeID, Title, Status *string
	Estimate                   *int
	RelatedIDs, SubItemIDs     []string
}

// itemList is a page of items with the groups of the whole result.
type itemList struct {
	pageOf[fixtureItem]
	Groups []struct {
		Value *string
		Count int
	}
}

func (l itemList) ids() []string {
	ids := []string{}
	for _, i := range l.Items {
		ids = append(ids, *i.ID)
	}
	return ids
}

// groups writes each group as "<value> <count>", with "-" where the value is
// missing.
func (l itemList) groups() string {
	var groups []string
	for _, g := range l.Groups {
		value := "-"
		if g.Value != nil {
			value = *g.Value
		}
		groups = append(groups, fmt.Sprintf("%s %d", value, g.Count))
	}
	return strings.Join(groups, ", ")
}

// describe writes what the answer holds of the fields, with "-" where one is
// missing.
func (i fixtureItem) describe() string {
	title, estimate, status := "-", "-", "-"
	if i.Title != nil {
		title = *i.Title
	}
	if i.Estimate != nil {
		estimate = fmt.Sprint(*i.Estimate)
	}
	if i.Status != nil {
		status = *i.Status
	}
	return title + " " + estimate + " " + status
}

func (s team) items(t *testing.T, token, query string) itemList {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", "fixture/workspaces/"+s.w.ID+"/items?"+query, "", token, 200, "")
	return decoded[itemList](t, b)
}

func (s team) item(t *testing.T, token, id string) fixtureItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.itemPath(id), "", token, 200, "")
	return decoded[fixtureItem](t, b)
}

// filled stores an item with content in the scope.
func (s team) filled(t *testing.T, scopeID, creatorID, title string, estimate int, status string, assigneeIDs ...string) string {
	t.Helper()
	id := s.state.InsertFixtureItem(t, s.w.ID, scopeID, creatorID, assigneeIDs...)
	s.state.FillFixtureItem(t, id, title, estimate, status)
	return id
}

// requireItems requires that the query finds exactly these items in this order,
// on one page and counted.
func (s team) requireItems(t *testing.T, token, query string, want ...string) {
	t.Helper()
	list := s.items(t, token, query)
	if got := list.ids(); !slices.Equal(got, append([]string{}, want...)) || list.Total != len(want) {
		t.Errorf("%q finds %v of %d, want %v", query, got, list.Total, want)
	}
}

func testItemCollection(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "collecting")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, project, "folder", true)
	elsewhere := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	id, token := s.member(t, "collector")
	s.assign(t, project, id, s.role(t, "Viewer", grant("view", "ALL", ""), grant("view_field", "ALL", "")))

	owner := s.w.OwnerID
	ada := s.filled(t, project, owner, "Ada", 5, "pending")
	bob := s.filled(t, folder, owner, "Bob", 3, "ready")
	hidden := []string{
		s.filled(t, restricted, owner, "Aaron", 4, "pending"),
		s.filled(t, elsewhere, id, "Cyd", 9, "blocked", id),
		s.filled(t, s.w.ID, owner, "Zoe", 0, "ready"),
	}
	cal := s.filled(t, folder, owner, "Cal", 8, "pending")
	dee := s.filled(t, project, owner, "Dee", 1, "ready")
	eve := s.filled(t, project, owner, "Eve", 2, "pending")
	fay := s.filled(t, folder, owner, "Fay", 7, "ready")
	gus := s.filled(t, folder, owner, "Gus", 6, "pending")

	t.Run("seven of ten", func(t *testing.T) {
		s.requireItems(t, token, "", ada, bob, cal, dee, eve, fay, gus)
		// The other three are there for somebody who may view them.
		a.state.AssignRole(t, s.w.ID, restricted, owner, s.roles(t)["Owner"].ID)
		if got := s.items(t, s.owner, "").Total; got != 10 {
			t.Errorf("the owner counts %d items, want 10", got)
		}
	})
	t.Run("pages", func(t *testing.T) {
		for page, want := range map[int][]string{1: {dee, eve, bob}, 2: {ada, gus, fay}, 3: {cal}, 4: {}} {
			list := s.items(t, token, fmt.Sprintf("sort=estimate&limit=3&page=%d", page))
			if got := list.ids(); !slices.Equal(got, want) || list.Total != 7 || list.Page != page || list.Limit != 3 {
				t.Errorf("page %d holds %v of %d (page %d, limit %d), want %v of 7", page, got, list.Total, list.Page, list.Limit, want)
			}
		}
	})
	t.Run("sorting", func(t *testing.T) {
		s.requireItems(t, token, "sort=-title", gus, fay, eve, dee, cal, bob, ada)
		s.requireItems(t, token, "sort=status", ada, cal, eve, gus, bob, dee, fay)
	})
	t.Run("groups", func(t *testing.T) {
		list := s.items(t, token, "group=status&sort=-estimate&limit=5")
		if got := list.groups(); got != "pending 4, ready 3" {
			t.Errorf("groups = %q, want pending 4, ready 3", got)
		}
		if got := list.ids(); !slices.Equal(got, []string{cal, gus, ada, eve, fay}) || list.Total != 7 {
			t.Errorf("the first page holds %v of %d, want the pending items first", got, list.Total)
		}
	})
	t.Run("filters", func(t *testing.T) {
		s.requireItems(t, token, "status=ready", bob, dee, fay)
		s.requireItems(t, token, "status=pending&estimate=8", cal)
		s.requireItems(t, token, "title=Aaron")
		s.requireItems(t, token, "status=blocked")
		if got := s.items(t, token, "status=ready&group=status").groups(); got != "ready 3" {
			t.Errorf("groups of the ready items = %q, want ready 3", got)
		}
	})
	t.Run("single reads", func(t *testing.T) {
		if got := s.item(t, token, cal).describe(); got != "Cal 8 pending" {
			t.Errorf("the item reads %q, want Cal 8 pending", got)
		}
		for _, id := range append(hidden, unknownID) {
			apiHTTP(t, a.base, "GET", s.itemPath(id), "", token, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "PATCH", s.itemPath(id), `{"title":"Changed"}`, token, 404, "NOT_FOUND")
		}
		apiHTTP(t, a.base, "PATCH", s.itemPath(ada), `{"title":"Changed"}`, token, 403, "AUTH_FORBIDDEN")
	})
	t.Run("related and sub-items", func(t *testing.T) {
		for _, other := range []string{bob, hidden[0], hidden[1], hidden[2], unknownID} {
			a.state.LinkFixtureItems(t, ada, "relationship", other)
		}
		a.state.LinkFixtureItems(t, ada, "sub_item", hidden[2])
		a.state.LinkFixtureItems(t, ada, "sub_item", cal)
		for how, item := range map[string]fixtureItem{"read alone": s.item(t, token, ada), "listed": s.items(t, token, "title=Ada").Items[0]} {
			if !slices.Equal(item.RelatedIDs, []string{bob}) || !slices.Equal(item.SubItemIDs, []string{cal}) {
				t.Errorf("%s, the item links to %v and %v, want only Bob and Cal", how, item.RelatedIDs, item.SubItemIDs)
			}
		}
	})
	t.Run("refused queries", func(t *testing.T) {
		for _, query := range []string{"sort=creator_id", "group=creator_id", "sort=title%20desc", "limit=101", "page=0"} {
			apiHTTP(t, a.base, "GET", "fixture/workspaces/"+s.w.ID+"/items?"+query, "", token, 400, "VALIDATION_FAILED")
		}
	})
	t.Run("a stranger and a member without roles", func(t *testing.T) {
		a.create(t, "collecting-stranger")
		apiHTTP(t, a.base, "GET", "fixture/workspaces/"+s.w.ID+"/items", "", a.signIn(t, "collecting-stranger").AccessToken, 404, "NOT_FOUND")
		_, nobody := s.member(t, "collecting-nobody")
		s.requireItems(t, nobody, "")
		if got := s.items(t, nobody, "group=status").groups(); got != "" {
			t.Errorf("groups without any item = %q, want none", got)
		}
	})
}

func testHiddenFields(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "hiding-fields")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	open := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	id, token := s.member(t, "field-viewer")
	other := s.w.OwnerID
	// Estimates fall while IDs rise, so that an order by hidden ones would show.
	first := s.filled(t, project, other, "First", 9, "pending")
	mine := s.filled(t, project, id, "Mine", 7, "pending")
	third := s.filled(t, project, other, "Third", 5, "ready")
	ours := s.filled(t, project, other, "Ours", 3, "ready", id)
	inside := s.filled(t, open, other, "Inside", 1, "done")

	t.Run("on every record", func(t *testing.T) {
		s.assign(t, project, id, s.role(t, "Titles", grant("view", "ALL", ""), grant("view_field", "ALL", "title")))
		for item, want := range map[string]string{first: "First - -", inside: "Inside - -"} {
			if got := s.item(t, token, item).describe(); got != want {
				t.Errorf("the item reads %q, want %q", got, want)
			}
		}
		all := []string{first, mine, third, ours, inside}
		for _, query := range []string{"", "sort=estimate", "sort=-estimate", "sort=status", "sort=-status", "group=estimate"} {
			s.requireItems(t, token, query, all...)
		}
		if got := s.items(t, token, "group=status").groups(); got != "- 5" {
			t.Errorf("groups by a hidden field = %q, want one without a value", got)
		}
		// A right guess answers like a wrong one.
		s.requireItems(t, token, "estimate=9")
		s.requireItems(t, token, "estimate=10")
		s.requireItems(t, token, "title=First&status=pending")
		s.requireItems(t, token, "title=First&status=done")
	})
	t.Run("on some records", func(t *testing.T) {
		partly := s.role(t, "Partly", grant("view", "ALL", ""), grant("view_field", "ALL", "title"),
			grant("view_field", "CREATED_BY_ME", "estimate"), grant("view_field", "ASSIGNED_TO_ME", ""))
		titles := s.rolesOf(t, s.owner, s.w.ID)["Titles"]
		s.replace(t, s.owner, project, id, []workspaceRole{partly}, []workspaceRole{titles}, 200, "")
		s.assign(t, open, id, s.roles(t)["Guest"])
		for item, want := range map[string]string{first: "First - -", mine: "Mine 7 -", ours: "Ours 3 ready", inside: "Inside 1 done"} {
			if got := s.item(t, token, item).describe(); got != want {
				t.Errorf("the item reads %q, want %q", got, want)
			}
		}
		// Records without a visible value come last in both directions, by ID.
		s.requireItems(t, token, "sort=estimate", inside, ours, mine, first, third)
		s.requireItems(t, token, "sort=-estimate", mine, ours, inside, first, third)
		s.requireItems(t, token, "estimate=9")
		s.requireItems(t, token, "estimate=7", mine)
		s.requireItems(t, token, "status=ready", ours)
		if got := s.items(t, token, "group=status").groups(); got != "done 1, ready 1, - 3" {
			t.Errorf("groups = %q, want done 1, ready 1 and 3 without a value", got)
		}
	})
	t.Run("on no record", func(t *testing.T) {
		_, blind := s.member(t, "field-blind", s.role(t, "Blind", grant("view", "ALL", "")))
		if got := s.item(t, blind, first).describe(); got != "- - -" {
			t.Errorf("the item reads %q, want no field", got)
		}
		s.requireItems(t, blind, "title=First")
		s.requireItems(t, blind, "sort=-title", first, mine, third, ours, inside)
	})
}

// testCollectionAgrees compares what the database selects with what the evaluator
// decides, which the preview shows, over scopes, conditions and fields.
func testCollectionAgrees(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "comparing-items")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	below := a.state.InsertScope(t, s.w.ID, folder, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, folder, "folder", true)
	inside := a.state.InsertScope(t, s.w.ID, restricted, "folder", false)
	elsewhere := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	// The owner has to reach every item to preview it.
	a.state.AssignRole(t, s.w.ID, restricted, s.w.OwnerID, s.roles(t)["Owner"].ID)

	everything := s.role(t, "Everything", grant("view", "ALL", ""), grant("view_field", "ALL", ""))
	created := s.role(t, "Created", grant("view", "CREATED_BY_ME", ""), grant("view_field", "ALL", "title"))
	assigned := s.role(t, "Assigned", grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "CREATED_BY_ME", "title"))
	fields := s.role(t, "Fields only", grant("view_field", "ALL", ""), grant("edit_field", "ALL", ""))
	nothing := s.role(t, "Nothing")

	users := []struct {
		name  string
		roles map[string][]workspaceRole
		// want is how many items the user finds, and titles how many of them show
		// their title. Every scope holds four, one for each combination of creator
		// and assignee.
		want, titles int
	}{
		// Five of seven scopes inherit from the workspace.
		{"the whole workspace", map[string][]workspaceRole{s.w.ID: {everything}}, 20, 20},
		{"two conditions together", map[string][]workspaceRole{s.w.ID: {created, assigned}}, 15, 15},
		{"creator", map[string][]workspaceRole{project: {created}}, 6, 6},
		{"assignee", map[string][]workspaceRole{project: {assigned}}, 6, 3},
		{"narrowed nearer", map[string][]workspaceRole{s.w.ID: {everything}, folder: {nothing}}, 12, 12},
		{"widened nearer", map[string][]workspaceRole{s.w.ID: {created}, below: {everything}}, 12, 12},
		{"inside the restriction", map[string][]workspaceRole{project: {nothing}, restricted: {assigned, fields}}, 4, 4},
		{"below the restriction", map[string][]workspaceRole{inside: {everything}}, 4, 4},
		{"fields without the item", map[string][]workspaceRole{s.w.ID: {fields}}, 0, 0},
	}
	for n, u := range users {
		t.Run(u.name, func(t *testing.T) {
			id, token := s.member(t, fmt.Sprintf("comparing-items-%d", n))
			for scope, roles := range u.roles {
				for _, r := range roles {
					a.state.AssignRole(t, s.w.ID, scope, id, r.ID)
				}
			}
			var items []string
			for _, scope := range []string{s.w.ID, project, folder, below, restricted, inside, elsewhere} {
				items = append(items, a.state.InsertFixtureItem(t, s.w.ID, scope, s.w.OwnerID), a.state.InsertFixtureItem(t, s.w.ID, scope, id),
					a.state.InsertFixtureItem(t, s.w.ID, scope, s.w.OwnerID, id), a.state.InsertFixtureItem(t, s.w.ID, scope, id, id, s.w.OwnerID))
			}
			found := map[string]fixtureItem{}
			for _, item := range s.items(t, token, "limit=100").Items {
				if slices.Contains(items, *item.ID) {
					found[*item.ID] = item
				}
			}
			titles := 0
			for _, itemID := range items {
				p := s.preview(t, s.owner, id, "work_item", itemID)
				item, listed := found[itemID]
				if want := p.permits(probe{permission: "work_item.view"}); listed != want {
					t.Errorf("%s is listed = %t, but the preview permits it = %t", itemID, listed, want)
				}
				if !listed {
					continue
				}
				for field, shown := range map[string]bool{"title": item.Title != nil, "estimate": item.Estimate != nil, "status": item.Status != nil} {
					if want := p.permits(probe{permission: "work_item.view_field", target: field}); shown != want {
						t.Errorf("%s shows its %s = %t, but the preview permits it = %t", itemID, field, shown, want)
					}
				}
				if item.Title != nil {
					titles++
				}
			}
			if len(found) != u.want || titles != u.titles {
				t.Errorf("finds %d items and %d titles, want %d and %d", len(found), titles, u.want, u.titles)
			}
		})
	}
}

// testCollectionMoment takes rights away while a list is being read. Its parts
// have to come from one moment.
func testCollectionMoment(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "one-moment")
	left := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	right := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	viewer := s.roles(t)["Guest"]
	id, token := s.member(t, "one-moment-viewer", viewer)
	item, other := a.state.InsertFixtureItem(t, s.w.ID, left, id), a.state.InsertFixtureItem(t, s.w.ID, right, id)
	a.state.LinkFixtureItems(t, item, "relationship", other)

	req, err := http.NewRequestWithContext(t.Context(), "GET", a.base+"/api/v1/fixture/workspaces/"+s.w.ID+"/items", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	release := a.state.HoldFixtureLinks(t)
	var list itemList
	answered := make(chan error, 1)
	go func() {
		res, err := http.DefaultClient.Do(req)
		if err == nil {
			err = json.NewDecoder(res.Body).Decode(&list)
			res.Body.Close()
		}
		answered <- err
	}()
	a.state.AwaitBlocked(t, 1)
	s.assign(t, right, id, s.role(t, "Nothing"))
	release()
	if err := <-answered; err != nil {
		t.Fatal(err)
	}
	if got := list.ids(); !slices.Equal(got, []string{item, other}) || list.Total != 2 {
		t.Fatalf("the list holds %v of %d, want both items", got, list.Total)
	}
	if got := list.Items[0].RelatedIDs; !slices.Equal(got, []string{other}) {
		t.Errorf("the item is related to %v, want the item that the same list holds", got)
	}
	s.requireItems(t, token, "", item)
	if got := s.item(t, token, item).RelatedIDs; len(got) != 0 {
		t.Errorf("afterwards the item is related to %v, want nothing", got)
	}
}

// changedEvent is the kind of the event that every change of an item records.
const changedEvent = "fixture_item_changed"

func testChangeEvents(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "recording-changes")
	id, token := s.member(t, "recording-member", s.role(t, "Titles", grant("view", "ALL", ""), grant("edit_field", "ALL", "title")))
	item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, id)
	change := func(body string, status int, code string, events int, content string) {
		t.Helper()
		before := a.state.CountEvents(t, changedEvent)
		apiHTTP(t, a.base, "PATCH", s.itemPath(item), body, token, status, code)
		if got := a.state.CountEvents(t, changedEvent) - before; got != events {
			t.Errorf("%s recorded %d events, want %d", body, got, events)
		}
		if got := a.state.FixtureItem(t, item); got != content {
			t.Errorf("after %s the item is %q, want %q", body, got, content)
		}
	}
	change(`{"title":"Changed","estimate":8}`, 403, "AUTH_FORBIDDEN", 0, "Untouched 1 pending")
	repair := a.state.FailRows(t, "INSERT", "outbox_events")
	change(`{"title":"Changed"}`, 500, "INTERNAL_ERROR", 0, "Untouched 1 pending")
	repair()
	change(`{"title":"Changed"}`, 200, "", 1, "Changed 1 pending")
}

// testReductions uses the access of a member first and then takes it away in
// every way there is. The next request has to notice.
func testReductions(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "reducing")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	item := a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID)
	collection, navigation := "fixture/workspaces/"+s.w.ID+"/items", "fixture/workspaces/"+s.w.ID+"/navigation"
	warm := func(t *testing.T, token string) {
		t.Helper()
		for range 2 {
			s.requireItems(t, token, "", item)
			apiHTTP(t, a.base, "GET", s.itemPath(item), "", token, 200, "")
			apiHTTP(t, a.base, "GET", navigation, "", token, 200, "")
			apiHTTP(t, a.base, "PATCH", s.itemPath(item), `{"title":"Untouched"}`, token, 200, "")
		}
	}
	// refused requires the same answer to everything.
	refused := func(t *testing.T, token string, status int, code string) {
		t.Helper()
		for _, path := range []string{collection, s.itemPath(item), navigation} {
			apiHTTP(t, a.base, "GET", path, "", token, status, code)
		}
		apiHTTP(t, a.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, token, status, code)
		s.requireUntouched(t, item)
	}
	// hidden requires a member who finds nothing.
	hidden := func(t *testing.T, token string) {
		t.Helper()
		s.requireItems(t, token, "")
		apiHTTP(t, a.base, "GET", s.itemPath(item), "", token, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, token, 404, "NOT_FOUND")
		if b, _ := apiHTTP(t, a.base, "GET", navigation, "", token, 200, ""); string(b) != "[]" {
			t.Errorf("navigation = %s, want nothing", b)
		}
		s.requireUntouched(t, item)
	}
	editor := func(t *testing.T, name string) workspaceRole {
		t.Helper()
		return s.role(t, name, grant("view", "ALL", ""), grant("edit_field", "ALL", "title"))
	}

	t.Run("an edited role", func(t *testing.T) {
		role := editor(t, "Edited")
		_, token := s.member(t, "reduced-by-edit", role)
		warm(t, token)
		role = s.edit(t, s.owner, role, `"grants":`+jsonOf([]roleGrant{grant("view", "ALL", "")}), 200, "")
		s.requireItems(t, token, "", item)
		apiHTTP(t, a.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, token, 403, "AUTH_FORBIDDEN")
		s.requireUntouched(t, item)
		s.edit(t, s.owner, role, `"grants":[]`, 200, "")
		hidden(t, token)
	})
	t.Run("a replaced assignment", func(t *testing.T) {
		role := editor(t, "Replaced")
		id, token := s.member(t, "reduced-by-assignment", role)
		warm(t, token)
		s.replace(t, s.owner, s.w.ID, id, nil, []workspaceRole{role}, 200, "")
		hidden(t, token)
	})
	t.Run("a nearer assignment", func(t *testing.T) {
		id, token := s.member(t, "reduced-by-scope", editor(t, "Overruled"))
		warm(t, token)
		s.assign(t, project, id, s.role(t, "Empty"))
		s.requireItems(t, token, "")
		apiHTTP(t, a.base, "GET", s.itemPath(item), "", token, 404, "NOT_FOUND")
	})
	t.Run("the end of the membership", func(t *testing.T) {
		id, token := s.member(t, "reduced-by-removal", editor(t, "Removed"))
		warm(t, token)
		apiHTTP(t, a.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "")
		refused(t, token, 404, "NOT_FOUND")
	})
	t.Run("a disabled Staff identity", func(t *testing.T) {
		u := a.dual(t, "reduced-by-identity")
		a.state.AddMember(t, s.w.ID, u.ID)
		s.assign(t, s.w.ID, u.ID, editor(t, "Disabled"))
		token := selected(t, a.base, a.signIn(t, "reduced-by-identity").AccessToken, "staff").AccessToken
		warm(t, token)
		a.set(t, u, "staff", false, "administrator[admin] staff[] disabled")
		refused(t, token, 401, "AUTH_UNAUTHENTICATED")
	})
	t.Run("another active identity", func(t *testing.T) {
		u := a.dual(t, "reduced-by-choice")
		a.state.AddMember(t, s.w.ID, u.ID)
		s.assign(t, s.w.ID, u.ID, editor(t, "Switched"))
		staff := selected(t, a.base, a.signIn(t, "reduced-by-choice").AccessToken, "staff").AccessToken
		warm(t, staff)
		administrator := selected(t, a.base, staff, "administrator").AccessToken
		refused(t, administrator, 403, "AUTH_FORBIDDEN")
	})
}

// requireUntouched requires the content that InsertFixtureItem gave the item.
func (s team) requireUntouched(t *testing.T, item string) {
	t.Helper()
	if got := s.state.FixtureItem(t, item); got != "Untouched 1 pending" {
		t.Errorf("the item is %q, want it untouched", got)
	}
}

func testRevocationRaces(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "racing-changes")
	role := s.role(t, "Titles", grant("view", "ALL", ""), grant("edit_field", "ALL", "title"))
	// race makes both requests wait for the row, first in front, and returns their
	// statuses.
	race := func(t *testing.T, table, id string, first, second func() int) [2]int {
		t.Helper()
		release := a.state.HoldRow(t, table, id)
		var results [2]chan int
		for i, call := range []func() int{first, second} {
			results[i] = make(chan int, 1)
			go func() { results[i] <- call() }()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		return [2]int{<-results[0], <-results[1]}
	}
	call := func(t *testing.T, method, path, body, token string) func() int {
		return func() int {
			status, _, err := tryHTTP(t.Context(), a.base, method, path, body, token)
			if err != nil {
				t.Error(err)
			}
			return status
		}
	}
	for _, c := range []struct {
		name, account string
		changeFirst   bool
		byIdentity    bool
		want          [2]int
		content       string
		events        int
	}{
		{"the change, then the end of the assignment", "racing-1", true, false, [2]int{200, 200}, "Changed 1 pending", 1},
		{"the end of the assignment, then the change", "racing-2", false, false, [2]int{200, 404}, "Untouched 1 pending", 0},
		{"the change, then the end of the identity", "racing-3", true, true, [2]int{200, 200}, "Changed 1 pending", 1},
		{"the end of the identity, then the change", "racing-4", false, true, [2]int{200, 403}, "Untouched 1 pending", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			id, token := s.member(t, c.account, role)
			item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, s.w.OwnerID)
			before := a.state.CountEvents(t, changedEvent)
			change := call(t, "PATCH", s.itemPath(item), `{"title":"Changed"}`, token)
			table, row := "workspaces", s.w.ID
			revoke := call(t, "PUT", s.path("scopes/"+s.w.ID+"/assignments/"+id), assignmentBody(nil, []workspaceRole{role}), s.owner)
			if c.byIdentity {
				table, row = "users", id
				revoke = call(t, "PUT", "users/"+id+"/identities/staff", enabledBody(false), a.token)
			}
			var got [2]int
			if c.changeFirst {
				got = race(t, table, row, change, revoke)
			} else {
				got = race(t, table, row, revoke, change)
			}
			if got != c.want {
				t.Errorf("answers = %v, want %v", got, c.want)
			}
			if stored := a.state.FixtureItem(t, item); stored != c.content {
				t.Errorf("the item is %q, want %q", stored, c.content)
			}
			if n := a.state.CountEvents(t, changedEvent) - before; n != c.events {
				t.Errorf("%d events were recorded, want %d", n, c.events)
			}
		})
	}
}

// testBackgroundChange lets a worker change items for a user. Their rights count
// when it runs, not when they asked for it.
func testBackgroundChange(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "working-later")
	a.state.DelayEvents(t, "fixture_item_change")
	editor := s.role(t, "Titles", grant("view", "ALL", ""), grant("edit_field", "ALL", "title"))
	const body = `{"title":"Changed"}`
	enqueue := func(t *testing.T, item, body, token string) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", s.itemPath(item)+"/changes", body, token, 200, "")
		return decoded[struct{ EventID string }](t, b).EventID
	}
	run := func(t *testing.T, event, item, state, content string, events int) {
		t.Helper()
		before := a.state.CountEvents(t, changedEvent)
		a.state.MakeOutboxDue(t, event)
		support.Poll(t, 30*time.Second, "the end of the job", func() bool {
			e, _ := a.state.OutboxEvent(t, event)
			return e.State == "delivered" || e.State == "failed"
		})
		if e, _ := a.state.OutboxEvent(t, event); e.State != state || e.Attempts != 1 {
			t.Errorf("the job ended as %s after %d attempts, want %s after 1", e.State, e.Attempts, state)
		}
		if got := a.state.FixtureItem(t, item); got != content {
			t.Errorf("the item is %q, want %q", got, content)
		}
		if got := a.state.CountEvents(t, changedEvent) - before; got != events {
			t.Errorf("the job recorded %d events, want %d", got, events)
		}
	}
	for name, c := range map[string]struct {
		account string
		reduce  func(t *testing.T, id string)
	}{
		"an ended assignment": {"working-assignment", func(t *testing.T, id string) {
			s.replace(t, s.owner, s.w.ID, id, nil, []workspaceRole{editor}, 200, "")
		}},
		"an ended membership": {"working-membership", func(t *testing.T, id string) {
			apiHTTP(t, a.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "")
		}},
		"a disabled identity": {"working-identity", func(t *testing.T, id string) {
			apiHTTP(t, a.base, "PUT", "users/"+id+"/identities/staff", enabledBody(false), a.token, 200, "")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			id, token := s.member(t, c.account, editor)
			item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, id)
			event := enqueue(t, item, body, token)
			c.reduce(t, id)
			run(t, event, item, "failed", "Untouched 1 pending", 0)
		})
	}
	t.Run("rights that stay", func(t *testing.T) {
		id, token := s.member(t, "working-editor", editor)
		item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, id)
		run(t, enqueue(t, item, body, token), item, "delivered", "Changed 1 pending", 1)
		// A part that they may not change stops all of it.
		a.state.ResetFixtureItem(t, item, "pending")
		run(t, enqueue(t, item, `{"title":"Changed","estimate":8}`, token), item, "failed", "Untouched 1 pending", 0)
	})
	t.Run("rights that came later", func(t *testing.T) {
		id, token := s.member(t, "working-newcomer")
		item := a.state.InsertFixtureItem(t, s.w.ID, s.w.ID, s.w.OwnerID)
		event := enqueue(t, item, body, token)
		s.assign(t, s.w.ID, id, editor)
		run(t, event, item, "delivered", "Changed 1 pending", 1)
	})
}

// testTrashedItems deletes the folder of an item. Everybody loses the item, also
// those whose role is in the folder itself or who created it.
func testTrashedItems(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "trashing-items")
	p, _ := s.project(t, s.owner, "ITEMS", "", 201, "")
	outer := s.folder(t, p, "Outer", "")
	inner := s.folder(t, p, "Inner", outer.ID)
	viewer, own := s.role(t, "Viewer", grant("view", "ALL", "")), s.role(t, "Own", grant("view", "CREATED_BY_ME", ""))
	_, whole := s.member(t, "trashing-items-whole", viewer)
	nearID, near := s.member(t, "trashing-items-near")
	s.assign(t, inner.ID, nearID, viewer)
	authorID, author := s.member(t, "trashing-items-author", own)
	stays := s.state.InsertFixtureItem(t, s.w.ID, p.ID, authorID)
	below := s.state.InsertFixtureItem(t, s.w.ID, inner.ID, authorID)
	s.requireItems(t, near, "", below)

	deletion := s.discard(t, s.owner, "folder", outer.ID)
	for name, viewing := range map[string]struct {
		token string
		want  []string
	}{"in the workspace": {whole, []string{stays}}, "in the folder": {near, nil}, "as the creator": {author, []string{stays}}} {
		t.Run(name, func(t *testing.T) {
			s.requireItems(t, viewing.token, "", viewing.want...)
			apiHTTP(t, s.base, "GET", s.itemPath(below), "", viewing.token, 404, "NOT_FOUND")
		})
	}
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireItems(t, whole, "", stays, below)
	s.requireItems(t, near, "", below)
	s.requireItems(t, author, "", stays, below)
}
