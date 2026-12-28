package migration_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// itemTab is a saved view as one reader finds it.
type itemTab struct {
	ID, Name, Visibility        string
	Owner                       *person
	ProjectID, FolderID, ListID string
	InMyWork                    bool
	Layout                      string
	// Definition is the JSON of the answer.
	Definition json.RawMessage
	Problems   []string
	CanEdit    bool
	UpdatedAt  time.Time
}

// testSavedViews keeps tabs over work items on a server of its own.
func testSavedViews(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("every place", func(t *testing.T) { testViewPlaces(t, a) })
	t.Run("independent tabs", func(t *testing.T) { testIndependentTabs(t, a) })
	t.Run("the order of each member", func(t *testing.T) { testTabOrders(t, a) })
	t.Run("a viewer with narrower access", func(t *testing.T) { testNarrowViewers(t, a) })
	t.Run("who may change them", func(t *testing.T) { testViewAuthority(t, a) })
	t.Run("a removed field", func(t *testing.T) { testBrokenViews(t, a) })
	t.Run("a hidden field", func(t *testing.T) { testHiddenViewFields(t, a) })
	t.Run("planning", func(t *testing.T) { testPlanningViews(t, a) })
	t.Run("the options of layouts", func(t *testing.T) { testViewOptions(t, a) })
	t.Run("options that name what is gone", func(t *testing.T) { testBrokenViewOptions(t, a) })
	t.Run("a hidden column", func(t *testing.T) { testHiddenColumns(t, a) })
	t.Run("a folder that moves", func(t *testing.T) { testMovedViews(t, a) })
	t.Run("a place that ends", func(t *testing.T) { testViewsOfEndedPlaces(t, a) })
	t.Run("an owner who leaves", func(t *testing.T) { testViewsWithoutOwner(t, a) })
	t.Run("refusals", func(t *testing.T) { testRefusedViews(t, a) })
	t.Run("the most views", func(t *testing.T) { testViewLimit(t, a) })
	t.Run("the audit trail", func(t *testing.T) { testAuditedViews(t, a) })
}

// tab asks for a new list view as the owner of token. members are JSON members besides the
// name and the layout.
func (s team) tab(t *testing.T, token, name, members string, status int, code string) (itemTab, []byte) {
	t.Helper()
	body := strings.TrimSuffix(fmt.Sprintf(`{"name":%q,"layout":"list",%s`, name, members), ",") + "}"
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-views"), body, token, status, code)
	return decoded[itemTab](t, b), b
}

// newTab is tab for a view that is there afterwards.
func (s team) newTab(t *testing.T, token, name, members string) itemTab {
	t.Helper()
	v, _ := s.tab(t, token, name, members, 201, "")
	return v
}

func (s team) readTab(t *testing.T, token, id string, status int, code string) itemTab {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-views/"+id), "", token, status, code)
	return decoded[itemTab](t, b)
}

func (s team) editTab(t *testing.T, token string, from itemTab, changes string, status int, code string) (itemTab, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("work-item-views/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[itemTab](t, b), b
}

func (s team) copyTab(t *testing.T, token, id, body string, status int, code string) itemTab {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-views/"+id+"/duplicate"), body, token, status, code)
	return decoded[itemTab](t, b)
}

func (s team) dropTab(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("work-item-views/"+id), "", token, status, code)
}

// tabsAt returns the views of a place, which is empty for the workspace or a parameter such as
// "listId=…".
func (s team) tabsAt(t *testing.T, token, place string) []itemTab {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-views?"+place), "", token, 200, "")
	return decoded[[]itemTab](t, b)
}

func tabNames(tabs []itemTab) []string {
	names := []string{}
	for _, v := range tabs {
		names = append(names, v.Name)
	}
	return names
}

func (s team) requireTabs(t *testing.T, token, place string, want ...string) {
	t.Helper()
	if got := tabNames(s.tabsAt(t, token, place)); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the tabs at %q are %q, want %q", place, got, want)
	}
}

// refuseTabs requires that the place does not exist for the owner of token, to read and to
// write.
func (s team) refuseTabs(t *testing.T, token, kind, id string) {
	t.Helper()
	apiHTTP(t, s.base, "GET", s.path("work-item-views?"+kind+"="+id), "", token, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "PUT", s.path("work-item-views/order"), `{"`+kind+`":"`+id+`"}`, token, 404, "NOT_FOUND")
	s.tab(t, token, "Refused", `"`+kind+`":"`+id+`"`, 404, "NOT_FOUND")
}

// arrangeTabs saves an order and returns the names in the answer. place holds the JSON member
// of the place with a comma, or nothing.
func (s team) arrangeTabs(t *testing.T, token, place string, views ...itemTab) []string {
	t.Helper()
	ids := []string{}
	for _, v := range views {
		ids = append(ids, v.ID)
	}
	b, _ := apiHTTP(t, s.base, "PUT", s.path("work-item-views/order"), `{`+place+`"ids":`+jsonList(ids)+`}`, token, 200, "")
	return tabNames(decoded[[]itemTab](t, b))
}

// requireShown runs the view as a client does and requires these titles in this order.
func (s team) requireShown(t *testing.T, token string, v itemTab, want ...string) {
	t.Helper()
	s.requireMatches(t, token, queryOf(t, v), want...)
}

// queryOf returns the query of the view as JSON members.
func queryOf(t *testing.T, v itemTab) string {
	t.Helper()
	definition := decoded[map[string]json.RawMessage](t, v.Definition)
	members := []string{}
	for _, key := range []string{"query", "archived", "filter", "sorts", "groupBy", "myWork"} {
		if value, found := definition[key]; found {
			members = append(members, `"`+key+`":`+string(value))
		}
	}
	for kind, id := range map[string]string{"projectId": v.ProjectID, "folderId": v.FolderID, "listId": v.ListID} {
		if id != "" {
			members = append(members, `"`+kind+`":"`+id+`"`)
		}
	}
	return strings.Join(members, ",")
}

func requireDefinition(t *testing.T, v itemTab, want string) {
	t.Helper()
	if !sameJSON(t, v.Definition, want) {
		t.Errorf("the view %s is defined as %s, want %s", v.Name, v.Definition, want)
	}
}

func requireProblems(t *testing.T, v itemTab, want ...string) {
	t.Helper()
	if !slices.Equal(v.Problems, append([]string{}, want...)) {
		t.Errorf("the view %s has the problems %q, want %q", v.Name, v.Problems, want)
	}
}

// bareDefinition is what a view without a choice holds.
const bareDefinition = `{"query":"","archived":false,"sorts":[],"groupBy":""}`

const shared = `"visibility":"shared",`

func testViewPlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-places", "PLACE")
	folder := s.folder(t, s.project, "Folder", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	memberID, member := s.member(t, "view-places-member", s.roles(t)["Member"])
	s.newItem(t, s.list.ID, "Outside", "")
	s.newItem(t, inside.ID, "Inside", "")
	other, _ := s.team.project(t, s.owner, "OTHER", selects(s.flow.ID), 201, "")
	s.newItem(t, s.team.list(t, other, "Other", "").ID, "Elsewhere", "")
	places := []struct {
		kind, id string
		shown    []string
	}{{"", "", []string{"Elsewhere", "Inside", "Outside"}}, {"projectId", s.project.ID, []string{"Inside", "Outside"}}, {"folderId", folder.ID, []string{"Inside"}}, {"listId", s.list.ID, []string{"Outside"}}}
	for n, p := range places {
		member := member
		in, at := "", ""
		if p.id != "" {
			in, at = `"`+p.kind+`":"`+strings.ToUpper(p.id)+`",`, p.kind+"="+strings.ToUpper(p.id)
		}
		own := s.newTab(t, member, fmt.Sprintf(" Own %d ", n), in)
		want := itemTab{ID: own.ID, Name: fmt.Sprintf("Own %d", n), Visibility: "personal", Owner: &person{memberID, "view-places-member"}, Layout: "list", Definition: own.Definition,
			Problems: []string{}, CanEdit: true, UpdatedAt: own.UpdatedAt}
		switch p.kind {
		case "projectId":
			want.ProjectID = p.id
		case "folderId":
			want.FolderID = p.id
		case "listId":
			want.ListID = p.id
		}
		if !reflect.DeepEqual(own, want) || own.UpdatedAt.IsZero() {
			t.Errorf("created %+v, want %+v", own, want)
		}
		requireDefinition(t, own, bareDefinition)
		s.newTab(t, member, fmt.Sprintf("Shared %d", n), in+shared)
		if got := s.readTab(t, member, strings.ToUpper(own.ID), 200, ""); !reflect.DeepEqual(got, own) {
			t.Errorf("read %+v, want %+v", got, own)
		}
		s.requireTabs(t, member, at, fmt.Sprintf("Own %d", n), fmt.Sprintf("Shared %d", n))
		s.requireTabs(t, s.owner, at, fmt.Sprintf("Shared %d", n))
		s.requireShown(t, member, own, p.shown...)
		// Nobody else learns about it, whatever they hold.
		s.readTab(t, s.owner, own.ID, 404, "NOT_FOUND")
		s.editTab(t, s.owner, own, `"name":"Taken"`, 404, "NOT_FOUND")
		s.copyTab(t, s.owner, own.ID, "", 404, "NOT_FOUND")
		s.dropTab(t, s.owner, own.ID, 404, "NOT_FOUND")
	}

	definition := `{"query":"side","archived":true,"filter":` + allOf(condition("assignees", "is_any_of", me), anyOf(condition("due_date", "between", relative("week", -1), word("2026-03-04")), condition("priority", "is_empty"))) + `,
		"sorts":[{"field":"priority","descending":true},{"field":"title","descending":false}],"groupBy":"status","properties":["due_date","status.effect","status","title"]}`
	full, _ := s.tab(t, member, "Full", `"listId":"`+s.list.ID+`","definition":`+definition, 201, "")
	// An is_empty has no operands, and the answer says so.
	stored := strings.ReplaceAll(definition, `"operator":"is_empty"`, `"operator":"is_empty","operands":[]`)
	stored = strings.ReplaceAll(stored, `"operands":[],"operands":[]`, `"operands":[]`)
	requireDefinition(t, s.readTab(t, member, full.ID, 200, ""), stored)
	for _, layout := range []string{"list", "board", "calendar", "spreadsheet", "gantt", "timeline"} {
		if full, _ = s.editTab(t, member, full, `"layout":"`+layout+`","definition":{"properties":[]}`, 200, ""); full.Layout != layout {
			t.Errorf("the layout is %q, want %q", full.Layout, layout)
		}
	}
	requireDefinition(t, full, `{"query":"","archived":false,"sorts":[],"groupBy":"","properties":[]}`)
	s.dropTab(t, member, full.ID, 204, "")
	s.readTab(t, member, full.ID, 404, "NOT_FOUND")

	two := `"projectId":"` + s.project.ID + `","listId":"` + s.list.ID + `"`
	_, b := s.tab(t, member, "Two places", two, 400, "VALIDATION_FAILED")
	requireFields(t, b, "folderId", "listId", "projectId")
	b, _ = apiHTTP(t, a.base, "GET", s.path("work-item-views?projectId="+s.project.ID+"&listId="+s.list.ID), "", member, 400, "VALIDATION_FAILED")
	requireFields(t, b, "folderId", "listId", "projectId")
	b, _ = apiHTTP(t, a.base, "PUT", s.path("work-item-views/order"), "{"+two+"}", member, 400, "VALIDATION_FAILED")
	requireFields(t, b, "folderId", "listId", "projectId")
	for _, kind := range []string{"projectId", "folderId", "listId"} {
		s.refuseTabs(t, member, kind, unknownID)
	}
	// A folder is no list.
	s.refuseTabs(t, member, "listId", folder.ID)
}

func testIndependentTabs(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-tabs", "TABS")
	priorities := s.choices(t, priorityCatalog)
	s.newItem(t, s.list.ID, "Alpha", `"priorityId":"`+priorities[0].ID+`"`)
	s.newItem(t, s.list.ID, "Beta", `"priorityId":"`+priorities[1].ID+`"`)
	s.newItem(t, s.list.ID, "Gamma", `"priorityId":"`+priorities[0].ID+`"`)
	place := `"listId":"` + s.list.ID + `",`
	urgent := `{"filter":` + condition("priority", "is_any_of", word(priorities[0].ID)) + `,"sorts":[{"field":"title"}],"groupBy":"priority","properties":["priority"]}`
	first := s.newTab(t, s.owner, "Urgent", place+shared+`"definition":`+urgent)
	second := s.newTab(t, s.owner, "By name", place+`"definition":{"sorts":[{"field":"title","descending":true}],"groupBy":"status"}`)
	s.requireShown(t, s.owner, first, "Alpha", "Gamma")
	s.requireShown(t, s.owner, second, "Gamma", "Beta", "Alpha")

	copied := s.copyTab(t, s.owner, first.ID, "", 201, "")
	named := s.copyTab(t, s.owner, second.ID, `{"name":" Mine "}`, 201, "")
	if copied.ID == first.ID || copied.Name != "Urgent" || copied.Visibility != "personal" || copied.ListID != s.list.ID || named.Name != "Mine" {
		t.Errorf("copied %+v and %+v, want personal views of the list called Urgent and Mine", copied, named)
	}
	requireDefinition(t, copied, string(first.Definition))
	changed, _ := s.editTab(t, s.owner, copied, `"name":"Rest","definition":{"filter":`+condition("priority", "is_none_of", word(priorities[0].ID))+`}`, 200, "")
	s.requireShown(t, s.owner, changed, "Beta")
	if got := s.readTab(t, s.owner, first.ID, 200, ""); !reflect.DeepEqual(got, first) {
		t.Errorf("the first view became %+v, want %+v", got, first)
	}
	renamed, _ := s.editTab(t, s.owner, first, `"name":"First"`, 200, "")
	requireDefinition(t, renamed, string(first.Definition))
	s.dropTab(t, s.owner, first.ID, 204, "")
	for _, kept := range []itemTab{changed, second, named} {
		if got := s.readTab(t, s.owner, kept.ID, 200, ""); !reflect.DeepEqual(got, kept) {
			t.Errorf("the view %s became %+v, want %+v", kept.Name, got, kept)
		}
	}
	// One change does not overwrite another that it did not see.
	s.editTab(t, s.owner, copied, `"name":"Late"`, 409, "SAVED_VIEW_CHANGED")
	s.requireTabs(t, s.owner, "listId="+s.list.ID, "By name", "Rest", "Mine")
	// A view holds no work items.
	s.newItem(t, s.list.ID, "Delta", `"priorityId":"`+priorities[2].ID+`"`)
	s.requireShown(t, s.owner, changed, "Delta", "Beta")
}

func testTabOrders(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-order", "ORDER")
	adaID, ada := s.member(t, "view-order-ada", s.roles(t)["Member"])
	in, at := `"listId":"`+s.list.ID+`",`, "listId="+s.list.ID
	one := s.newTab(t, s.owner, "One", in+shared)
	two := s.newTab(t, s.owner, "Two", in+shared)
	three := s.newTab(t, s.owner, "Three", in+shared)
	private := s.newTab(t, ada, "Private", in)
	s.requireTabs(t, ada, at, "One", "Two", "Three", "Private")

	if got := s.arrangeTabs(t, ada, in, private, three, one, two); !slices.Equal(got, []string{"Private", "Three", "One", "Two"}) {
		t.Errorf("Ada arranged %q", got)
	}
	// The owner names a view that they do not find, and learns nothing.
	if got := s.arrangeTabs(t, s.owner, in, private, two); !slices.Equal(got, []string{"Two", "One", "Three"}) {
		t.Errorf("the owner arranged %q", got)
	}
	s.requireTabs(t, ada, at, "Private", "Three", "One", "Two")
	s.newTab(t, s.owner, "New", in+shared)
	s.requireTabs(t, ada, at, "Private", "Three", "One", "Two", "New")
	s.requireTabs(t, s.owner, at, "Two", "One", "Three", "New")
	if got := s.readTab(t, s.owner, three.ID, 200, ""); !reflect.DeepEqual(got, three) {
		t.Errorf("the order changed the view to %+v, want %+v", got, three)
	}
	s.dropTab(t, s.owner, three.ID, 204, "")
	s.requireTabs(t, ada, at, "Private", "One", "Two", "New")

	// Each place has an order of its own.
	first, last := s.newTab(t, ada, "First", ""), s.newTab(t, ada, "Last", "")
	if got := s.arrangeTabs(t, ada, "", last, first); !slices.Equal(got, []string{"Last", "First"}) {
		t.Errorf("Ada arranged the workspace as %q", got)
	}
	s.requireTabs(t, ada, at, "Private", "One", "Two", "New")
	b, _ := apiHTTP(t, a.base, "PUT", s.path("work-item-views/order"), `{`+in+`"ids":["`+one.ID+`","`+one.ID+`"]}`, ada, 400, "VALIDATION_FAILED")
	requireFields(t, b, "ids")
	// The order goes with the membership, and an empty one is none.
	if got := s.arrangeTabs(t, s.owner, in); !slices.Equal(got, []string{"One", "Two", "New"}) {
		t.Errorf("without an order the tabs are %q", got)
	}
	apiHTTP(t, a.base, "POST", s.path("leave"), "", ada, 204, "")
	a.state.AddMember(t, s.w.ID, adaID)
	s.assign(t, s.w.ID, adaID, s.roles(t)["Member"])
	s.requireTabs(t, ada, at, "One", "Two", "New")
	s.requireTabs(t, ada, "")
}

// testNarrowViewers shares views with somebody who may view less than their author.
func testNarrowViewers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-narrow", "NARROW")
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	bobID, bob := s.member(t, "view-narrow-bob", s.role(t, "Reader", all("folder.view", "work_item.view", "work_item.view_field")...))
	s.assign(t, folder.ID, bobID, s.role(t, "Nothing"))
	adaID, ada := s.member(t, "view-narrow-ada", s.role(t, "Assigned", grant("view", "ASSIGNED_TO_ME", "")))
	s.newItem(t, s.list.ID, "Open", `"assignees":["`+bobID+`"]`)
	s.newItem(t, s.list.ID, "Of Ada", `"assignees":["`+adaID+`"]`)
	s.newItem(t, closed.ID, "Closed", `"assignees":["`+s.w.OwnerID+`"]`)
	s.newItem(t, closed.ID, "Closed of Ada", `"assignees":["`+adaID+`"]`)
	pending := s.flow.status(t, "Pending")
	project := s.newTab(t, s.owner, "Project", shared+`"projectId":"`+s.project.ID+`","definition":{"groupBy":"status"}`)
	everything := s.newTab(t, s.owner, "Everything", shared+`"definition":{"groupBy":"status"}`)
	mine := s.newTab(t, s.owner, "Mine", shared+`"definition":{"filter":`+condition("assignees", "is_any_of", me)+`}`)
	of := s.newTab(t, s.owner, "Folder", shared+`"folderId":"`+folder.ID+`"`)
	inside := s.newTab(t, s.owner, "List", shared+`"listId":"`+closed.ID+`"`)

	counted := func(token string, v itemTab, want string, titles ...string) {
		t.Helper()
		s.requireShown(t, token, v, titles...)
		if got := s.query(t, token, queryOf(t, v)).groups(map[string]string{pending: "Pending"}); got != want {
			t.Errorf("the groups of %s are %q, want %q", v.Name, got, want)
		}
	}
	for _, v := range []itemTab{project, everything} {
		counted(s.owner, v, "Pending 4", "Closed of Ada", "Closed", "Of Ada", "Open")
		counted(bob, s.readTab(t, bob, v.ID, 200, ""), "Pending 2", "Of Ada", "Open")
	}
	s.requireShown(t, s.owner, mine, "Closed")
	s.requireShown(t, bob, s.readTab(t, bob, mine.ID, 200, ""), "Open")
	if got := s.readTab(t, bob, project.ID, 200, ""); got.CanEdit || got.Owner == nil || got.Owner.ID != s.w.OwnerID {
		t.Errorf("Bob finds %+v, want a view of the owner that he may not change", got)
	}
	// The closed folder does not exist for Bob, and neither do its views.
	for _, v := range []itemTab{of, inside} {
		s.readTab(t, bob, v.ID, 404, "NOT_FOUND")
		s.copyTab(t, bob, v.ID, "", 404, "NOT_FOUND")
		s.editTab(t, bob, v, `"name":"Taken"`, 404, "NOT_FOUND")
		s.dropTab(t, bob, v.ID, 404, "NOT_FOUND")
	}
	s.refuseTabs(t, bob, "folderId", folder.ID)
	s.refuseTabs(t, bob, "listId", closed.ID)

	// Ada reaches no place but the workspace, whose views show her own work alone.
	s.requireTabs(t, ada, "", "Everything", "Mine")
	counted(ada, s.readTab(t, ada, everything.ID, 200, ""), "Pending 2", "Closed of Ada", "Of Ada")
	s.readTab(t, ada, project.ID, 404, "NOT_FOUND")
	s.refuseTabs(t, ada, "projectId", s.project.ID)
	s.refuseTabs(t, ada, "listId", closed.ID)

	copied := s.copyTab(t, bob, project.ID, "", 201, "")
	if !copied.CanEdit || copied.Visibility != "personal" || copied.Owner.ID != bobID {
		t.Errorf("Bob copied %+v, want a personal view of his own", copied)
	}
	counted(bob, copied, "Pending 2", "Of Ada", "Open")
	s.requireTabs(t, s.owner, "projectId="+s.project.ID, "Project")
}

func testViewAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "view-authority", "AUTHV"), a.newTeam(t, "view-authority-elsewhere")
	folder := s.folder(t, s.project, "Folder", "")
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view")...)
	authorID, author := s.member(t, "view-author", viewer)
	_, reader := s.member(t, "view-reader", viewer)
	for _, c := range []struct{ permission, kind, id string }{
		{"workspace.update", "", ""}, {"project.update", "projectId", s.project.ID}, {"folder.update", "folderId", folder.ID}, {"list.update", "listId", s.list.ID},
	} {
		t.Run(c.permission, func(t *testing.T) {
			name := strings.ReplaceAll(c.permission, ".", "-")
			_, manager := s.member(t, "view-"+name, s.role(t, name, all("folder.view", c.permission)...))
			// Every other permission of the four is not enough.
			others := slices.DeleteFunc([]string{"folder.view", "workspace.update", "project.update", "folder.update", "list.update"}, func(p string) bool { return p == c.permission })
			_, close := s.member(t, "view-not-"+name, s.role(t, "not "+name, all(others...)...))
			in, at := "", ""
			if c.id != "" {
				in, at = `"`+c.kind+`":"`+c.id+`",`, c.kind+"="+c.id
			}
			v := s.newTab(t, author, "Team", in+shared)
			for _, token := range []string{reader, close} {
				if got := s.readTab(t, token, v.ID, 200, ""); got.CanEdit {
					t.Errorf("found %+v, want a view that they may not change", got)
				}
				for _, changes := range []string{`"name":"Taken"`, `"visibility":"personal"`, `"layout":"board"`, `"definition":{}`} {
					s.editTab(t, token, v, changes, 403, "AUTH_FORBIDDEN")
				}
				s.dropTab(t, token, v.ID, 403, "AUTH_FORBIDDEN")
			}
			if got := s.readTab(t, manager, v.ID, 200, ""); !got.CanEdit {
				t.Errorf("found %+v, want a view that they may change", got)
			}
			v, _ = s.editTab(t, manager, v, `"name":"Ours"`, 200, "")
			if v.Owner.ID != authorID {
				t.Errorf("the change gave the view to %+v, want the author", v.Owner)
			}
			// It stays the author's, who alone finds it then and can share it again.
			unshared, _ := s.editTab(t, manager, v, `"visibility":"personal"`, 200, "")
			if unshared.CanEdit || unshared.Visibility != "personal" || unshared.Owner.ID != authorID {
				t.Errorf("unshared %+v, want a personal view of the author", unshared)
			}
			s.readTab(t, manager, v.ID, 404, "NOT_FOUND")
			s.editTab(t, manager, unshared, `"visibility":"shared"`, 404, "NOT_FOUND")
			s.requireTabs(t, manager, at)
			s.requireTabs(t, author, at, "Ours")
			again, _ := s.editTab(t, author, unshared, `"visibility":"shared"`, 200, "")
			s.requireTabs(t, reader, at, "Ours")
			s.dropTab(t, manager, again.ID, 204, "")
			s.requireTabs(t, author, at)
		})
	}
	v := s.newTab(t, author, "Team", shared)
	for _, c := range []struct {
		token  string
		status int
		code   string
	}{{other.owner, 404, "NOT_FOUND"}, {"", 401, "AUTH_UNAUTHENTICATED"}, {a.token, 403, "AUTH_FORBIDDEN"}} {
		s.tab(t, c.token, "Refused", "", c.status, c.code)
		s.editTab(t, c.token, v, `"name":"Refused"`, c.status, c.code)
		s.copyTab(t, c.token, v.ID, "", c.status, c.code)
		s.dropTab(t, c.token, v.ID, c.status, c.code)
		apiHTTP(t, a.base, "GET", s.path("work-item-views"), "", c.token, c.status, c.code)
		apiHTTP(t, a.base, "GET", s.path("work-item-views/"+v.ID), "", c.token, c.status, c.code)
		apiHTTP(t, a.base, "PUT", s.path("work-item-views/order"), "{}", c.token, c.status, c.code)
	}
	// The view of one workspace is not in another.
	apiHTTP(t, a.base, "GET", other.path("work-item-views/"+v.ID), "", other.owner, 404, "NOT_FOUND")
	if got := s.readTab(t, author, v.ID, 200, ""); !reflect.DeepEqual(got, v) {
		t.Errorf("the refusals left %+v, want %+v", got, v)
	}
}

// testBrokenViews repairs a view one part at a time after what it names is gone.
func testBrokenViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-broken", "BROKEN")
	stage := s.field(t, "stage", "Stage", "select", `{"options":[{"name":"One","color":"#111111"},{"name":"Two","color":"#222222"},{"name":"Three","color":"#333333"}]}`)
	team, score := s.field(t, "team", "Team", "checkbox", ""), s.field(t, "score", "Score", "number", "")
	s.enable(t, "projects/"+s.project.ID, activation(stage, true, false, ""))
	one, two, three := stage.option(t, "One"), stage.option(t, "Two"), stage.option(t, "Three")
	s.newItem(t, s.list.ID, "Bug one", setting("stage", `"`+one+`"`))
	s.newItem(t, s.list.ID, "Bug two", setting("stage", `"`+two+`"`))
	s.newItem(t, s.list.ID, "Other", setting("stage", `"`+one+`"`))
	bug, inTeam, highScore := condition("title", "contains", word("Bug")), condition("team", "equals", `{"boolean":true}`), condition("score", "greater_than", word("5"))
	rest := `,"sorts":[{"field":"score","descending":true},{"field":"title","descending":false}],"groupBy":"team","properties":["title","team","stage"]`
	v := s.newTab(t, s.owner, "Aging", shared+`"listId":"`+s.list.ID+`","definition":{"filter":`+allOf(bug, inTeam, anyOf(condition("stage", "is_any_of", word(one), word(two), word(three)), highScore))+rest+`}`)
	requireProblems(t, v)
	before := string(v.Definition)
	s.undefine(t, s.owner, team.ID, 204, "")
	s.undefine(t, s.owner, score.ID, 204, "")
	s.enable(t, "projects/"+s.project.ID)
	items := s.foundItems(t, s.owner, "")
	for _, i := range items {
		s.editItem(t, s.owner, i, setting("stage", "null"), 200, "")
	}
	stage = s.customFields(t, s.owner)[0]
	s.redefine(t, s.owner, stage, `"config":{"options":[{"id":"`+one+`","name":"One","color":"#111111"}]}`, 200, "")

	// Everything is still there, and says what is wrong with it.
	v = s.readTab(t, s.owner, v.ID, 200, "")
	requireDefinition(t, v, before)
	broken := []string{"definition.filter.all.1.condition.field", "definition.filter.all.2.any.0.condition.operands.1", "definition.filter.all.2.any.0.condition.operands.2",
		"definition.filter.all.2.any.1.condition.field", "definition.sorts.0.field", "definition.groupBy", "definition.properties.1"}
	requireProblems(t, v, broken...)
	if got := s.tabsAt(t, s.owner, "listId="+s.list.ID); !reflect.DeepEqual(got, []itemTab{v}) {
		t.Errorf("the list shows %+v, want %+v", got, v)
	}
	s.refuseQuery(t, s.owner, queryOf(t, v), "filter.all.1.condition.field", "filter.all.2.any.0.condition.operands.1", "filter.all.2.any.0.condition.operands.2",
		"filter.all.2.any.1.condition.field", "groupBy", "sorts.0.field")

	v, _ = s.editTab(t, s.owner, v, `"name":"Renamed","layout":"board"`, 200, "")
	requireDefinition(t, v, before)
	requireProblems(t, v, broken...)
	v, _ = s.editTab(t, s.owner, v, `"definition":`+before, 200, "")
	requireDefinition(t, v, before)

	// One of the broken conditions goes, and the others move up and stay.
	repaired := allOf(bug, anyOf(condition("stage", "is_any_of", word(one), word(three)), highScore))
	v, _ = s.editTab(t, s.owner, v, `"definition":{"filter":`+repaired+rest+`}`, 200, "")
	requireDefinition(t, v, `{"query":"","archived":false,"filter":`+repaired+rest+`}`)
	requireProblems(t, v, "definition.filter.all.1.any.0.condition.operands.1", "definition.filter.all.1.any.1.condition.field", "definition.sorts.0.field", "definition.groupBy", "definition.properties.1")

	// What an edit adds or changes has to be possible, also in a broken part and once more.
	for _, c := range []struct {
		name, filter, rest string
		refused            []string
	}{
		{"another value of a removed field", allOf(bug, condition("score", "greater_than", word("6"))), rest, []string{"definition.filter.all.1.condition.field"}},
		{"a removed condition that comes back", allOf(bug, inTeam), rest, []string{"definition.filter.all.1.condition.field"}},
		{"the same broken condition twice", allOf(highScore, highScore), rest, []string{"definition.filter.all.1.condition.field"}},
		{"a removed option with another operator", condition("stage", "is_none_of", word(three)), rest, []string{"definition.filter.condition.operands.0"}},
		{"another direction of a broken sort", bug, `,"sorts":[{"field":"score"}]`, []string{"definition.sorts.0.field"}},
		{"another group", bug, `,"groupBy":"score"`, []string{"definition.groupBy"}},
		{"another property", bug, `,"properties":["team","score"]`, []string{"definition.properties.1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.editTab(t, s.owner, v, `"definition":{"filter":`+c.filter+c.rest+`}`, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.refused...)
		})
	}
	copied := s.copyTab(t, s.owner, v.ID, "", 201, "")
	requireDefinition(t, copied, string(v.Definition))
	requireProblems(t, copied, v.Problems...)

	v, _ = s.editTab(t, s.owner, v, `"definition":{"filter":`+bug+`,"sorts":[{"field":"title"}],"properties":["title","stage"]}`, 200, "")
	requireProblems(t, v)
	s.requireShown(t, s.owner, v, "Bug one", "Bug two")
}

// testHiddenViewFields shares a view with somebody for whom one of its fields does not exist.
func testHiddenViewFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-hidden", "SECRET")
	salary := s.field(t, "salary", "Salary", "number", "")
	s.enable(t, "projects/"+s.project.ID, activation(salary, true, false, ""))
	s.newItem(t, s.list.ID, "Rich", setting("salary", `"10"`))
	s.newItem(t, s.list.ID, "Poor", setting("salary", `"1"`))
	sees := append(all("folder.view", "work_item.view", "list.update"), grant("view_field", "ALL", "priority"))
	_, manager := s.member(t, "view-hidden-manager", s.role(t, "Manager", sees...))
	rich, open := condition("salary", "greater_than", word("5")), condition("title", "contains", word("Rich"))
	v := s.newTab(t, s.owner, "Rich", shared+`"listId":"`+s.list.ID+`","definition":{"filter":`+allOf(rich, open)+`,"properties":["salary"]}`)
	s.requireShown(t, s.owner, v, "Rich")
	found := s.readTab(t, manager, v.ID, 200, "")
	requireDefinition(t, found, string(v.Definition))
	requireProblems(t, found, "definition.filter.all.0.condition.field", "definition.properties.0")
	s.refuseQuery(t, manager, queryOf(t, found), "filter.all.0.condition.field")
	// They can keep the condition, but not use it to find out about the values.
	edited, _ := s.editTab(t, manager, found, `"definition":{"filter":`+allOf(open, rich)+`,"sorts":[{"field":"priority"}],"properties":["priority","salary"]}`, 200, "")
	requireProblems(t, edited, "definition.filter.all.1.condition.field", "definition.properties.1")
	for _, key := range []string{"salary", "missing"} {
		_, b := s.editTab(t, manager, edited, `"definition":{"filter":`+condition(key, "greater_than", word("9"))+`}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, "definition.filter.condition.field")
		_, b = s.tab(t, manager, "Own", `"definition":{"groupBy":"`+key+`"}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, "definition.groupBy")
	}
	requireProblems(t, s.readTab(t, s.owner, v.ID, 200, ""))
	s.requireShown(t, s.owner, edited, "Rich")
}

// testPlanningViews shares views by estimate, cycle and module with people who may view these on some of the work
// only, or nowhere.
func testPlanningViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-planning", "PLAN")
	p := s.project.ID
	points := s.scales(t)[0]
	s.chooseScale(t, p, points.ID)
	folder := s.folder(t, s.project, "Open", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	five, eight := points.value(t, "5"), points.value(t, "8")
	hidden, shown := s.newItem(t, s.list.ID, "Hidden", estimate(eight)), s.newItem(t, inside.ID, "Shown", estimate(five))
	secret, known := s.newCycle(t, p, "Secret", "2027-01-01", "2027-01-31"), s.newCycle(t, p, "Known", "2027-02-01", "2027-02-28")
	s.commit(t, s.owner, p, secret, itemIDs(hidden), 200, "")
	s.commit(t, s.owner, p, known, itemIDs(hidden, shown), 200, "")
	private, public := s.newModule(t, p, "Private"), s.newModule(t, p, "Public")
	s.group(t, s.owner, p, private, itemIDs(hidden), 200, "")
	s.group(t, s.owner, p, public, itemIDs(hidden, shown), 200, "")
	names := map[string]string{five: "5", eight: "8", secret.ID: "Secret", known.ID: "Known", private.ID: "Private", public.ID: "Public"}
	guestID, guest := s.member(t, "view-planning-guest")
	s.assign(t, folder.ID, guestID, s.roles(t)["Guest"])
	_, unable := s.member(t, "view-planning-unable", s.role(t, "Bare view", all("folder.view", "work_item.view")...))

	for _, c := range []struct{ field, value, all, some string }{
		{"estimate", eight, "5 1, 8 1", "5 1"},
		{"cycles", secret.ID, "Known 2, Secret 1", "Known 1"},
		{"modules", private.ID, "Private 1, Public 2", "Public 1"},
	} {
		t.Run(c.field, func(t *testing.T) {
			grouped := s.newTab(t, s.owner, "Grouped", shared+`"definition":{"sorts":[`+sortBy(c.field, false)+`],"groupBy":"`+c.field+`","properties":["`+c.field+`"],"options":{"spreadsheet":{"columnWidths":{"`+c.field+`":200}}}}`)
			chosen := s.newTab(t, s.owner, "Chosen", shared+`"definition":{"filter":`+condition(c.field, "is_any_of", word(c.value))+`}`)
			requireProblems(t, grouped)
			s.requireShown(t, s.owner, chosen, "Hidden")
			for _, viewer := range []struct{ token, groups string }{{s.owner, c.all}, {guest, c.some}} {
				found := s.readTab(t, viewer.token, grouped.ID, 200, "")
				requireProblems(t, found)
				if got := s.query(t, viewer.token, queryOf(t, found)+`,"groupLimit":10`).groups(names); got != viewer.groups {
					t.Errorf("the groups are %s, want %s", got, viewer.groups)
				}
			}
			// The view names the ID, which finds nothing for whoever may not view the work item with it.
			requireProblems(t, s.readTab(t, guest, chosen.ID, 200, ""))
			s.requireShown(t, guest, chosen)

			requireProblems(t, s.readTab(t, unable, grouped.ID, 200, ""), "definition.sorts.0.field", "definition.groupBy", "definition.properties.0", "definition.options.spreadsheet.columnWidths."+c.field)
			s.refuseQuery(t, unable, queryOf(t, grouped), "groupBy", "sorts.0.field")
		})
	}

	// What is deleted has no work items any more, and breaks no view.
	gone := s.newTab(t, s.owner, "Gone", `"definition":{"filter":`+anyOf(condition("cycles", "is_any_of", word(secret.ID)), condition("modules", "is_any_of", word(private.ID)))+`}`)
	s.requireShown(t, s.owner, gone, "Hidden")
	s.dropCycle(t, s.owner, p, secret.ID, 204, "")
	s.dropModule(t, s.owner, p, private.ID, 204, "")
	requireProblems(t, s.readTab(t, s.owner, gone.ID, 200, ""))
	s.requireShown(t, s.owner, gone)
}

// testMovedViews moves a folder with its views to where one viewer has no access and another
// one gains it.
func testMovedViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-moving", "MOVING")
	open, closed := s.folder(t, s.project, "Open", ""), s.folder(t, s.project, "Closed", "")
	moving := s.folder(t, s.project, "Moving", open.ID)
	list := s.team.list(t, s.project, "List", moving.ID)
	s.newItem(t, list.ID, "Item", "")
	reader, nothing := s.role(t, "Reader", all("folder.view", "work_item.view")...), s.role(t, "Nothing")
	losingID, losing := s.member(t, "view-losing", reader)
	s.assign(t, closed.ID, losingID, nothing)
	gainingID, gaining := s.member(t, "view-gaining")
	s.assign(t, closed.ID, gainingID, reader)

	tabs := []itemTab{s.newTab(t, s.owner, "Of the folder", shared+`"folderId":"`+moving.ID+`"`), s.newTab(t, s.owner, "Of the list", shared+`"listId":"`+list.ID+`"`)}
	own := s.newTab(t, losing, "Own", `"folderId":"`+moving.ID+`"`)
	s.arrangeTabs(t, losing, `"folderId":"`+moving.ID+`",`, own)
	requireReached := func(token string, reached bool) {
		t.Helper()
		for _, v := range tabs {
			if !reached {
				s.readTab(t, token, v.ID, 404, "NOT_FOUND")
				s.requireShown(t, token, v)
				continue
			}
			got := s.readTab(t, token, v.ID, 200, "")
			if got.UpdatedAt != v.UpdatedAt || got.FolderID != v.FolderID || got.ListID != v.ListID {
				t.Errorf("the move changed the view to %+v, want %+v", got, v)
			}
			s.requireShown(t, token, got, "Item")
		}
		if !reached {
			s.refuseTabs(t, token, "folderId", moving.ID)
			s.refuseTabs(t, token, "listId", list.ID)
		}
	}
	requireReached(losing, true)
	requireReached(gaining, false)
	moved, _ := s.move(t, s.owner, moving, closed.ID, "", 200, "")
	requireReached(losing, false)
	requireReached(gaining, true)
	s.requireTabs(t, gaining, "folderId="+moving.ID, "Of the folder")
	// Not even their own view there exists for them.
	s.readTab(t, losing, own.ID, 404, "NOT_FOUND")
	s.dropTab(t, losing, own.ID, 404, "NOT_FOUND")
	s.move(t, s.owner, moved, open.ID, "", 200, "")
	requireReached(losing, true)
	requireReached(gaining, false)
	s.requireTabs(t, losing, "folderId="+moving.ID, "Own", "Of the folder")
}

func testViewsOfEndedPlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-ending", "ENDINGV")
	folder := s.folder(t, s.project, "Folder", "")
	list := s.team.list(t, s.project, "Inside", folder.ID)
	_, member := s.member(t, "view-ending-member", s.roles(t)["Member"])
	in := map[string]string{"projectId": s.project.ID, "folderId": folder.ID, "listId": list.ID}
	tabs := map[string]itemTab{}
	for kind, id := range in {
		tabs[kind] = s.newTab(t, s.owner, "Shared", shared+`"`+kind+`":"`+id+`"`)
		s.arrangeTabs(t, member, `"`+kind+`":"`+id+`",`, s.newTab(t, member, "Own", `"`+kind+`":"`+id+`"`))
	}
	archived := s.archive(t, s.owner, s.project, true, 200, "")
	for kind, id := range in {
		v := tabs[kind]
		s.requireTabs(t, member, kind+"="+id, "Own", "Shared")
		s.tab(t, s.owner, "Refused", `"`+kind+`":"`+id+`"`, 409, "PROJECT_ARCHIVED")
		s.editTab(t, s.owner, v, `"name":"Refused"`, 409, "PROJECT_ARCHIVED")
		s.copyTab(t, s.owner, v.ID, "", 409, "PROJECT_ARCHIVED")
		s.dropTab(t, s.owner, v.ID, 409, "PROJECT_ARCHIVED")
		// An order is no change of the project.
		s.arrangeTabs(t, s.owner, `"`+kind+`":"`+id+`",`, v)
	}
	s.archive(t, s.owner, archived, false, 200, "")

	gone := func(kinds ...string) {
		t.Helper()
		for _, kind := range kinds {
			s.refuseTabs(t, s.owner, kind, in[kind])
			s.readTab(t, s.owner, tabs[kind].ID, 404, "NOT_FOUND")
			s.editTab(t, s.owner, tabs[kind], `"name":"Refused"`, 404, "NOT_FOUND")
			s.dropTab(t, s.owner, tabs[kind].ID, 404, "NOT_FOUND")
		}
	}
	back := func(kinds ...string) {
		t.Helper()
		for _, kind := range kinds {
			s.requireTabs(t, member, kind+"="+in[kind], "Own", "Shared")
			if got := s.readTab(t, s.owner, tabs[kind].ID, 200, ""); !reflect.DeepEqual(got, tabs[kind]) {
				t.Errorf("came back as %+v, want %+v", got, tabs[kind])
			}
		}
	}
	deletion := s.discard(t, s.owner, "folder", folder.ID)
	gone("folderId", "listId")
	back("projectId")
	s.restore(t, s.owner, deletion, "", 204, "")
	back("projectId", "folderId", "listId")
	deletion = s.discard(t, s.owner, "project", s.project.ID)
	gone("projectId", "folderId", "listId")
	s.restore(t, s.owner, deletion, "", 204, "")
	back("projectId", "folderId", "listId")
	s.purge(t, s.owner, s.discard(t, s.owner, "list", list.ID), 204, "")
	gone("listId")
	back("projectId", "folderId")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	gone("projectId", "folderId")
	if n := a.state.CountSavedViews(t, s.w.ID); n != 0 {
		t.Errorf("the purge left %d views and orders, want none", n)
	}
}

// testViewsWithoutOwner ends the membership of an owner and then their account.
func testViewsWithoutOwner(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-leaving", "LEAVING")
	member := s.roles(t)["Member"]
	leaverID, leaver := s.member(t, "view-leaver", member)
	in, at := `"listId":"`+s.list.ID+`",`, "listId="+s.list.ID
	kept := s.newTab(t, leaver, "Kept", in+shared)
	own := s.newTab(t, leaver, "Own", in)
	apiHTTP(t, a.base, "POST", s.path("leave"), "", leaver, 204, "")
	s.readTab(t, leaver, kept.ID, 404, "NOT_FOUND")
	if got := s.readTab(t, s.owner, kept.ID, 200, ""); got.Owner == nil || got.Owner.ID != leaverID || got.Owner.Name != "view-leaver" {
		t.Errorf("the owner is %+v, want the former member", got.Owner)
	}
	refuseUnsharing := func(from itemTab) {
		t.Helper()
		_, b := s.editTab(t, s.owner, from, `"visibility":"personal"`, 400, "VALIDATION_FAILED")
		requireFields(t, b, "visibility")
	}
	refuseUnsharing(kept)
	a.state.AddMember(t, s.w.ID, leaverID)
	s.assign(t, s.w.ID, leaverID, member)
	s.requireTabs(t, leaver, at, "Kept")
	s.readTab(t, leaver, own.ID, 404, "NOT_FOUND")
	kept, _ = s.editTab(t, leaver, kept, `"name":"Mine again"`, 200, "")

	private := s.newTab(t, leaver, "Private", in)
	apiHTTP(t, a.base, "DELETE", "users/"+leaverID, "", a.token, 204, "")
	s.readTab(t, s.owner, private.ID, 404, "NOT_FOUND")
	orphan := s.readTab(t, s.owner, kept.ID, 200, "")
	if orphan.Owner != nil || orphan.Visibility != "shared" || !orphan.CanEdit {
		t.Errorf("found %+v, want a shared view without an owner", orphan)
	}
	refuseUnsharing(orphan)
	orphan, _ = s.editTab(t, s.owner, orphan, `"name":"Ours","visibility":"shared"`, 200, "")
	copied := s.copyTab(t, s.owner, orphan.ID, "", 201, "")
	if copied.Owner == nil || copied.Owner.ID != s.w.OwnerID {
		t.Errorf("the copy belongs to %+v, want the one who made it", copied.Owner)
	}
	s.dropTab(t, s.owner, orphan.ID, 204, "")
	if n := a.state.CountSavedViews(t, s.w.ID); n != 1 {
		t.Errorf("%d views and orders are left, want the copy", n)
	}
}

func testRefusedViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-refusing", "REFUSE")
	v := s.newTab(t, s.owner, "Kept", "")
	for _, c := range []struct {
		name, definition string
		refused          []string
	}{
		{"unknown fields everywhere", `{"filter":` + allOf(condition("nowhere", "is_empty"), condition("title", "contains", word("a"))) + `,"sorts":[{"field":"title"},{"field":"nowhere"}],"groupBy":"nowhere","properties":["title","nowhere"]}`,
			[]string{"definition.filter.all.0.condition.field", "definition.groupBy", "definition.properties.1", "definition.sorts.1.field"}},
		{"an unknown operator", `{"filter":` + condition("title", "before", word("a")) + `}`, []string{"definition.filter.condition.operator"}},
		{"too few operands", `{"filter":` + condition("due_date", "between", word("2026-03-04")) + `}`, []string{"definition.filter.condition.operands"}},
		{"a wrong operand", `{"filter":` + condition("due_date", "equals", word("soon")) + `}`, []string{"definition.filter.condition.operands.0"}},
		{"an empty group", `{"filter":{"all":[]}}`, []string{"definition.filter"}},
		{"a field without an order", `{"sorts":[{"field":"description"}]}`, []string{"definition.sorts.0.field"}},
		{"a field without groups", `{"groupBy":"title"}`, []string{"definition.groupBy"}},
		{"four sorts", `{"sorts":[{"field":"title"},{"field":"status"},{"field":"type"},{"field":"priority"}]}`, []string{"definition.sorts"}},
		{"a long query", `{"query":"` + strings.Repeat("q", 201) + `"}`, []string{"definition.query"}},
		{"a NUL character", `{"query":"a\u0000b"}`, []string{"definition"}},
		{"too much", `{"filter":` + anyOf(slices.Repeat([]string{condition("title", "contains", word(strings.Repeat("x", 1000)))}, 66)...) + `}`, []string{"definition"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.tab(t, s.owner, "Refused", `"definition":`+c.definition, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.refused...)
			_, b = s.editTab(t, s.owner, v, `"definition":`+c.definition, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.refused...)
		})
	}
	// Almost as much is fine.
	s.dropTab(t, s.owner, s.newTab(t, s.owner, "Long", `"definition":{"filter":`+anyOf(slices.Repeat([]string{condition("title", "contains", word(strings.Repeat("x", 1000)))}, 60)...)+`}`).ID, 204, "")
	for _, c := range []struct{ name, members, field string }{
		{" ", "", "name"}, {strings.Repeat("n", 101), "", "name"}, {"Visible", `"visibility":"public"`, "visibility"}, {"Placed", `"listId":"here"`, "listId"}, {"Laid out", `"layout":"poster"`, "layout"},
	} {
		_, b := s.tab(t, s.owner, c.name, c.members, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.field)
	}
	apiHTTP(t, a.base, "POST", s.path("work-item-views"), `{"name":"a\u0000b","layout":"list"}`, s.owner, 400, "VALIDATION_FAILED")
	apiHTTP(t, a.base, "PATCH", s.path("work-item-views/"+v.ID), `{"name":"Undated"}`, s.owner, 400, "VALIDATION_FAILED")
	if got := s.tabsAt(t, s.owner, ""); !reflect.DeepEqual(got, []itemTab{v}) {
		t.Errorf("the refusals left %+v, want %+v", got, v)
	}
}

func testViewLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-many", "MANY")
	_, member := s.member(t, "view-many-member", s.roles(t)["Member"])
	var last, own itemTab
	for n := range 100 {
		if n%2 == 0 {
			last = s.newTab(t, s.owner, fmt.Sprintf("Shared %d", n), shared)
		} else {
			own = s.newTab(t, s.owner, fmt.Sprintf("Own %d", n), "")
		}
	}
	_, b := s.tab(t, s.owner, "One more", "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "name")
	s.copyTab(t, s.owner, last.ID, "", 400, "VALIDATION_FAILED")
	// The member finds only the 50 shared ones, and each place has room of its own.
	for n := range 50 {
		s.newTab(t, member, fmt.Sprintf("More %d", n), shared)
	}
	s.tab(t, member, "One more", "", 400, "VALIDATION_FAILED")
	s.newTab(t, s.owner, "Of the project", `"projectId":"`+s.project.ID+`"`)
	_, b = s.editTab(t, s.owner, own, `"visibility":"shared"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "name")
	s.dropTab(t, s.owner, last.ID, 204, "")
	s.editTab(t, s.owner, own, `"visibility":"shared"`, 200, "")
	if got := len(s.tabsAt(t, member, "")); got != 100 {
		t.Errorf("the member finds %d views, want 100", got)
	}
}

// testAuditedViews records what happens to shared views, and nothing about personal ones.
func testAuditedViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "view-audited", "AUDITV")
	_, member := s.member(t, "view-audited-member", s.roles(t)["Guest"])
	seen := a.audited(t)
	v := s.newTab(t, s.owner, "Private", `"listId":"`+s.list.ID+`"`)
	v, _ = s.editTab(t, s.owner, v, `"name":"Private too"`, 200, "")
	s.readTab(t, member, v.ID, 404, "NOT_FOUND")
	s.dropTab(t, member, v.ID, 404, "NOT_FOUND")
	s.dropTab(t, s.owner, s.copyTab(t, s.owner, v.ID, "", 201, "").ID, 204, "")
	if after := a.audited(t); after != seen {
		t.Errorf("a personal view left %d audit events, want none", after-seen)
	}
	made := s.newTab(t, s.owner, "Team", shared+`"listId":"`+s.list.ID+`"`)
	v, _ = s.editTab(t, s.owner, v, `"visibility":"shared"`, 200, "")
	s.editTab(t, member, v, `"name":"Taken","layout":"board","definition":{}`, 403, "AUTH_FORBIDDEN")
	v, _ = s.editTab(t, s.owner, v, `"visibility":"personal"`, 200, "")
	s.dropTab(t, member, made.ID, 403, "AUTH_FORBIDDEN")
	s.dropTab(t, s.owner, made.ID, 204, "")
	target := " " + s.w.ID + " "
	requireAudit(t, a, seen, "saved_view.create", "success"+target+`{"name": "Team", "list_id": "`+s.list.ID+`", "view_id": "`+made.ID+`"}`)
	requireAudit(t, a, seen, "saved_view.update", "success"+target+`{"shared": true, "view_id": "`+v.ID+`"}`,
		"failure AUTH_FORBIDDEN"+target+`{"name": "Taken", "layout": "board", "view_id": "`+v.ID+`", "definition_changed": true}`,
		"success"+target+`{"shared": false, "view_id": "`+v.ID+`"}`)
	requireAudit(t, a, seen, "saved_view.delete", "failure AUTH_FORBIDDEN"+target+`{"view_id": "`+made.ID+`"}`, "success"+target+`{"name": "Team", "view_id": "`+made.ID+`"}`)
}
