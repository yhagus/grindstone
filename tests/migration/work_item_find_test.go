package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// testFoundWorkItems finds work items by key and in lists, and shows what a new one can
// be, on a server of its own.
func testFoundWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("keys", func(t *testing.T) { testItemKeys(t, a) })
	t.Run("folder cursor", func(t *testing.T) { testFolderCursor(t, a) })
	t.Run("the list", func(t *testing.T) { testItemList(t, a) })
	t.Run("what a reader finds", func(t *testing.T) { testVisibleItems(t, a) })
	t.Run("the Trash", func(t *testing.T) { testTrashedWorkItems(t, a) })
	t.Run("reserved keys", func(t *testing.T) { testReservedKeys(t, a) })
	t.Run("the form", func(t *testing.T) { testItemForm(t, a) })
	t.Run("who can be assigned", func(t *testing.T) { testAssignableMembers(t, a) })
	t.Run("their page as a favorite", func(t *testing.T) { testFavoriteWorkItems(t, a) })
	t.Run("choices in use", func(t *testing.T) { testUsedChoices(t, a) })
}

// itemAt asks for the work item with a key as the owner of token.
func (s team) itemAt(t *testing.T, token, key string, status int, code string) workItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-addresses/"+key), "", token, status, code)
	return decoded[workItem](t, b)
}

func testItemKeys(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-keys", "ATL")
	first, second := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", "")
	p, _ := s.patch(t, s.owner, s.project, `"identifier":"NEW"`, 200, "")
	third := s.newItem(t, s.list.ID, "Third", "")
	if third.Key != "NEW-3" {
		t.Errorf("the key is %s, want NEW-3 after the rename", third.Key)
	}
	for key, want := range map[string]workItem{"ATL-1": first, "atl-2": second, "NEW-1": first, "new-2": second, "NEW-3": third, "ATL-3": third} {
		if got := s.itemAt(t, s.owner, key, 200, ""); got.ID != want.ID || !strings.HasPrefix(got.Key, "NEW-") {
			t.Errorf("%s leads to %s %s, want %s under its current key", key, got.Key, got.Title, want.Title)
		}
	}
	for _, key := range []string{"ATL-4", "ATL-0", "ATL", "ATL-", "-1", "ATL-1x", "ATL-01", "ATL--1", "ATL-99999999999999999999", "ELSE-1", first.ID, strings.Repeat("9", 300)} {
		s.itemAt(t, s.owner, key, 404, "NOT_FOUND")
	}
	s.itemAt(t, a.newTeam(t, "item-keys-stranger").owner, "ATL-1", 404, "NOT_FOUND")
	s.patch(t, s.owner, p, `"identifier":"ATL"`, 200, "")
	if got := s.itemAt(t, s.owner, "new-1", 200, ""); got.Key != "ATL-1" {
		t.Errorf("the key is %s, want ATL-1 again", got.Key)
	}
}

func testFolderCursor(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-folder-cursor", "ATL")
	parent := s.folder(t, s.project, "Parent", "")
	folder := s.folder(t, s.project, "Moved", parent.ID)
	destination := s.folder(t, s.project, "Destination", "")
	list := s.team.list(t, s.project, "Tasks", folder.ID)
	first := s.newItem(t, list.ID, "Review design", "")
	s.newItem(t, list.ID, "Review changes", "")
	s.newItem(t, list.ID, "Deploy", "")
	s.newItem(t, s.list.ID, "Review outside", "")
	path := s.path("work-items?limit=1&query=review&folderId=" + folder.ID)
	b, _ := apiHTTP(t, a.base, "GET", path, "", s.owner, 200, "")
	page := decoded[itemMatches](t, b)
	if !slices.Equal(titles(page.Items), []string{"Review changes"}) || page.Total != 2 || page.NextCursor == nil {
		t.Fatalf("first page is %s, want Review changes of two and a cursor", b)
	}
	cursor := "&cursor=" + *page.NextCursor
	s.move(t, s.owner, folder, destination.ID, "", 200, "")
	if got := s.readItem(t, s.owner, first.ID); got.Title != "Review design" || got.Key != "ATL-1" {
		t.Errorf("the original address returns %s %s, want ATL-1 Review design", got.Key, got.Title)
	}
	s.newItem(t, list.ID, "Review again", "")
	b, _ = apiHTTP(t, a.base, "GET", path+cursor, "", s.owner, 200, "")
	last := decoded[itemMatches](t, b)
	if !slices.Equal(titles(last.Items), []string{"Review design"}) || last.Total != 3 || last.NextCursor != nil {
		t.Errorf("last page is %s, want Review design of three and no cursor", b)
	}
	for _, query := range []string{path + cursor + "&page=2", path + "&cursor=bad", s.path("work-items?limit=1" + cursor)} {
		b, _ := apiHTTP(t, a.base, "GET", query, "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "cursor")
	}
}

func testItemList(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-listing", "LIST")
	near, _ := s.team.project(t, s.owner, "NEAR", selects(s.flow.ID), 201, "")
	nearby := s.team.list(t, near, "Nearby", "")
	other := s.team.list(t, s.project, "Other", "")
	for _, i := range []struct{ list, title string }{{s.list.ID, "Sign in"}, {other.ID, "Sign out"}, {nearby.ID, "100% design"}, {s.list.ID, "1000 designs"}} {
		s.newItem(t, i.list, i.title, `"description":"Hidden here"`)
	}
	for _, c := range []struct {
		query string
		want  []string
	}{
		{"", []string{"1000 designs", "100% design", "Sign out", "Sign in"}},
		{"projectId=" + s.project.ID, []string{"1000 designs", "Sign out", "Sign in"}},
		{"listId=" + strings.ToUpper(other.ID), []string{"Sign out"}},
		{"projectId=" + near.ID + "&listId=" + other.ID, []string{}},
		{"projectId=" + unknownID, []string{}},
		{"query=SIGN%20O", []string{"Sign out"}},
		// What people type is no pattern.
		{"query=100%25", []string{"100% design"}},
		{"query=_", []string{}},
		{"query=list-1", []string{"Sign in"}},
		{"query=NEAR-1&projectId=" + near.ID, []string{"100% design"}},
		{"query=%20Sign%20in%20", []string{"Sign in"}},
	} {
		if got := titles(s.foundItems(t, s.owner, c.query)); !slices.Equal(got, c.want) {
			t.Errorf("%q finds %q, want %q", c.query, got, c.want)
		}
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("work-items?limit=3&page=2"), "", s.owner, 200, "")
	page := decoded[pageOf[workItem]](t, b)
	if !slices.Equal(titles(page.Items), []string{"Sign in"}) || page.Total != 4 || page.Page != 2 || page.Limit != 3 {
		t.Errorf("the second page is %s, want Sign in of 4", b)
	}
	if strings.Contains(string(b), `"description":`) {
		t.Errorf("the list holds a description: %s", b)
	}
	for query, field := range map[string]string{"projectId=near": "projectId", "listId=near": "listId", "page=0": "page", "limit=101": "limit", "query=" + strings.Repeat("q", 201): "query"} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("work-items?"+query), "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	apiHTTP(t, a.base, "GET", s.path("work-items"), "", a.newTeam(t, "item-listing-stranger").owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("work-items"), "", a.token, 403, "AUTH_FORBIDDEN")
}

// itemCount returns how many work items the project shows the owner of token.
func (s team) itemCount(t *testing.T, token, path string) int {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(path), "", token, 200, "")
	count := decoded[struct{ WorkItemCount *int }](t, b).WorkItemCount
	if count == nil {
		t.Fatalf("%s counts no work items: %s", path, b)
	}
	return *count
}

func testVisibleItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-visible", "SEE")
	folder := s.folder(t, s.project, "Folder", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	own, token := s.member(t, "item-visible-assigned", s.role(t, "Assigned", append(all("folder.view"), grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "ALL", ""))...))
	insider, insiderToken := s.member(t, "item-visible-insider")
	s.assign(t, folder.ID, insider, s.roles(t)["Guest"])
	s.newItem(t, s.list.ID, "Outside", "")
	s.newItem(t, inside.ID, "Within", "")
	s.newItem(t, s.list.ID, "Assigned", `"assignees":["`+own+`"]`)
	for _, c := range []struct {
		name, token string
		want        []string
	}{{"the owner", s.owner, []string{"Assigned", "Within", "Outside"}}, {"an assignee", token, []string{"Assigned"}}, {"an insider", insiderToken, []string{"Within"}}} {
		if got := titles(s.foundItems(t, c.token, "projectId="+s.project.ID)); !slices.Equal(got, c.want) {
			t.Errorf("%s finds %q, want %q", c.name, got, c.want)
		}
	}
	for _, path := range []string{"projects/" + s.project.ID, "project-addresses/see"} {
		if all, some := s.itemCount(t, s.owner, path), s.itemCount(t, token, path); all != 3 || some != 1 {
			t.Errorf("%s counts %d for the owner and %d for an assignee, want 3 and 1", path, all, some)
		}
	}
	for _, key := range []string{"SEE-1", "SEE-2"} {
		s.itemAt(t, token, key, 404, "NOT_FOUND")
	}
	s.itemAt(t, token, "SEE-3", 200, "")
}

// testTrashedWorkItems takes work items into the Trash with their list and back.
func testTrashedWorkItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-trash", "BIN")
	folder := s.folder(t, s.project, "Folder", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	stays, goes := s.newItem(t, s.list.ID, "Stays", ""), s.newItem(t, inside.ID, "Goes", "")
	first := s.discard(t, s.owner, "list", inside.ID)
	requireGone := func(items ...workItem) {
		t.Helper()
		for _, i := range items {
			s.itemAt(t, s.owner, i.Key, 404, "NOT_FOUND")
			s.editItem(t, s.owner, i, `"title":"Changed"`, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "GET", s.path("work-items/"+i.ID+"/activities"), "", s.owner, 404, "NOT_FOUND")
		}
	}
	requireGone(goes)
	if got := titles(s.foundItems(t, s.owner, "")); !slices.Equal(got, []string{"Stays"}) || s.itemCount(t, s.owner, "projects/"+s.project.ID) != 1 {
		t.Errorf("finds %q, want what stays alone", got)
	}
	second := s.discard(t, s.owner, "project", s.project.ID)
	requireGone(stays, goes)
	// Each deletion brings back what went with it.
	s.restore(t, s.owner, second, "", 204, "")
	if got := titles(s.foundItems(t, s.owner, "")); !slices.Equal(got, []string{"Stays"}) {
		t.Errorf("finds %q after the restore of the project, want what stays alone", got)
	}
	s.restore(t, s.owner, first, "", 204, "")
	if got := s.itemAt(t, s.owner, goes.Key, 200, ""); got.Title != "Goes" || !got.UpdatedAt.Equal(goes.UpdatedAt) {
		t.Errorf("reads %+v after the restore, want it as before", got)
	}
}

// testReservedKeys requires that nothing gets a key again, whatever is purged.
func testReservedKeys(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-reserving", "ONCE")
	gone := s.newItem(t, s.list.ID, "Gone", "")
	s.purge(t, s.owner, s.discard(t, s.owner, "list", s.list.ID), 204, "")
	s.itemAt(t, s.owner, gone.Key, 404, "NOT_FOUND")
	list := s.team.list(t, s.project, "Again", "")
	if next := s.newItem(t, list.ID, "Next", ""); next.Key != "ONCE-2" {
		t.Errorf("the key is %s, want ONCE-2", next.Key)
	}
	p, _ := s.patch(t, s.owner, s.project, `"identifier":"TWICE"`, 200, "")
	empty, _ := s.team.project(t, s.owner, "EMPTY", "", 201, "")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", p.ID), 204, "")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", empty.ID), 204, "")
	for _, key := range []string{"ONCE-1", "ONCE-2", "TWICE-2"} {
		s.itemAt(t, s.owner, key, 404, "NOT_FOUND")
	}
	// Both names of a project that issued keys stay taken, unlike that of one without.
	for _, identifier := range []string{"ONCE", "TWICE"} {
		s.team.project(t, s.owner, identifier, "", 409, "PROJECT_IDENTIFIER_TAKEN")
	}
	again, _ := s.team.project(t, s.owner, "EMPTY", "", 201, "")
	s.patch(t, s.owner, again, `"identifier":"TWICE"`, 409, "PROJECT_IDENTIFIER_TAKEN")
}

// itemForm is what a creator can choose in a list.
type itemForm struct {
	Statuses, Types, Priorities  []struct{ ID, Name string }
	StatusID, TypeID, PriorityID string
	Labels                       []label
	Fields                       []struct {
		Field                 customField
		IsEnabled, IsRequired bool
		DefaultValue          any
	}
	EditableFields  []string
	EstimationScale *estimationScale
}

func (s team) form(t *testing.T, token, listID string, status int, code string) itemForm {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("lists/"+listID+"/work-item-form"), "", token, status, code)
	return decoded[itemForm](t, b)
}

func testItemForm(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-form", "FORM")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	s.restrictTypes(t, s.owner, s.project.ID, s.project.UpdatedAt, []string{types[1].ID, types[2].ID}, 200, "")
	s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	flow, _ := s.alter(t, s.owner, "POST", "/statuses", s.flow, strings.Trim(newStatus("Ideas", "#8b8d98", s.categories(t)[0].ID), "{}"), 200, "")
	shown, secret, off := s.field(t, "shown", "Shown", "text", ""), s.field(t, "secret", "Secret", "text", ""), s.field(t, "off", "Off", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(shown, true, true, `"Core"`), activation(secret, true, false, `"Hush"`), activation(off, false, false, ""))
	_, partial := s.member(t, "item-form-partial", s.role(t, "Partial", append(all("folder.view", "work_item.create"),
		grant("view_field", "ALL", "shown"), grant("edit_field", "CREATED_BY_ME", "due_date"), grant("edit_field", "ASSIGNED_TO_ME", "priority"))...))
	names := func(choices []struct{ ID, Name string }) string {
		found := []string{}
		for _, c := range choices {
			found = append(found, c.Name)
		}
		return strings.Join(found, ", ")
	}
	got := s.form(t, partial, s.list.ID, 200, "")
	if names(got.Statuses) != "Pending, Ideas" || got.StatusID != flow.status(t, "Pending") {
		t.Errorf("offers the statuses %+v and starts at %s, want those that are not started and Pending", got.Statuses, got.StatusID)
	}
	if names(got.Types) != "Bug, Feature" || got.TypeID != types[1].ID || names(got.Priorities) != "Urgent, High, Medium, Low, None" || got.PriorityID != priorities[4].ID {
		t.Errorf("offers %+v, want two types from Bug and five priorities from None", got)
	}
	if len(got.Labels) != 1 || got.Labels[0].Name != "API" || !slices.Equal(got.EditableFields, []string{"title", "type", "due_date"}) {
		t.Errorf("offers the labels %+v and the fields %v, want API and the title, type and due date", got.Labels, got.EditableFields)
	}
	if len(got.Fields) != 1 || got.Fields[0].Field.Key != "shown" || !got.Fields[0].IsRequired || got.Fields[0].DefaultValue != "Core" {
		t.Errorf("shows the custom fields %+v, want the one that the caller may view", got.Fields)
	}
	if all := s.form(t, s.owner, s.list.ID, 200, ""); len(all.Fields) != 2 || !slices.Equal(all.EditableFields, append(slices.Clone(everyFormField), "shown", "secret")) {
		t.Errorf("shows the owner %+v, want both enabled fields and every right", all)
	}
	_, viewer := s.member(t, "item-form-viewer", s.role(t, "Viewer", all("folder.view", "work_item.view")...))
	_, blank := s.member(t, "item-form-blank")
	bare, _ := s.team.project(t, s.owner, "BARE", "", 201, "")
	s.form(t, viewer, s.list.ID, 403, "AUTH_FORBIDDEN")
	s.form(t, blank, s.list.ID, 404, "NOT_FOUND")
	s.form(t, s.owner, unknownID, 404, "NOT_FOUND")
	s.form(t, s.owner, s.team.list(t, bare, "Bare", "").ID, 409, "LIST_WITHOUT_WORKFLOW")
	s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.form(t, s.owner, s.list.ID, 409, "PROJECT_ARCHIVED")
}

func testAssignableMembers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "assignable", "PICK")
	guest := s.roles(t)["Guest"]
	inside, insideToken := s.member(t, "assignable-inside")
	folder := s.folder(t, s.project, "Folder", "")
	list := s.team.list(t, s.project, "Inside", folder.ID)
	s.assign(t, folder.ID, inside, guest)
	s.member(t, "assignable-narrow", s.role(t, "Narrow", grant("view", "ASSIGNED_TO_ME", "")))
	s.member(t, "assignable-creator", s.role(t, "Creator", grant("view", "CREATED_BY_ME", ""), grant("create", "ALL", "")))
	s.member(t, "assignable-reader", s.role(t, "Reader", all("folder.view")...))
	disabled, _ := s.member(t, "assignable-disabled", guest)
	a.state.SetIdentityEnabled(t, disabled, "staff", false)
	page := func(listID, query string) (pageOf[person], string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", s.path("lists/"+listID+"/assignable-members?"+query), "", s.owner, 200, "")
		found := decoded[pageOf[person]](t, b)
		names := []string{}
		for _, p := range found.Items {
			names = append(names, p.Name)
		}
		return found, fmt.Sprintf("%s of %d", strings.Join(names, " "), found.Total)
	}
	for _, c := range []struct{ list, query, want string }{
		{s.list.ID, "", "assignable assignable-narrow of 2"},
		{list.ID, "", "assignable assignable-inside assignable-narrow of 3"},
		{list.ID, "query=SIDE", "assignable-inside of 1"},
		{list.ID, "query=%25", " of 0"},
		{list.ID, "limit=2&page=2", "assignable-narrow of 3"},
	} {
		if _, got := page(c.list, c.query); got != c.want {
			t.Errorf("%q offers %s, want %s", c.query, got, c.want)
		}
	}
	// Each of them can be assigned.
	found, _ := page(list.ID, "")
	ids := []string{}
	for _, p := range found.Items {
		ids = append(ids, p.ID)
	}
	s.newItem(t, list.ID, "Everybody", `"assignees":`+jsonList(ids))
	apiHTTP(t, a.base, "GET", s.path("lists/"+list.ID+"/assignable-members"), "", insideToken, 200, "")
	apiHTTP(t, a.base, "GET", s.path("lists/"+s.list.ID+"/assignable-members"), "", insideToken, 404, "NOT_FOUND")
}

// testFavoriteWorkItems pins the page of all work items, which every member can open.
func testFavoriteWorkItems(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "item-favorite")
	_, token := s.member(t, "item-favorite-member")
	b, _ := apiHTTP(t, a.base, "PATCH", navigationPath(s.w.ID), pinAll(pin("destination", "work-items")), token, 200, "")
	type favorite struct{ Type, ID string }
	if got := decoded[struct{ Favorites []favorite }](t, b).Favorites; !slices.Equal(got, []favorite{{"destination", "work-items"}}) {
		t.Errorf("the favorites are %+v, want the page of all work items", got)
	}
}

// testUsedChoices keeps types and priorities that a work item has, in the Trash too.
func testUsedChoices(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "item-choices", "USED")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	s.newItem(t, s.list.ID, "Uses both", `"typeId":"`+types[1].ID+`","priorityId":"`+priorities[0].ID+`"`)
	refuse := func() {
		t.Helper()
		s.dropChoice(t, typeCatalog, s.owner, types[1].ID, 409, "WORK_ITEM_TYPE_IN_USE")
		s.dropChoice(t, priorityCatalog, s.owner, priorities[0].ID, 409, "WORK_ITEM_PRIORITY_IN_USE")
	}
	refuse()
	deletion := s.discard(t, s.owner, "list", s.list.ID)
	refuse()
	s.dropChoice(t, typeCatalog, s.owner, types[2].ID, 204, "")
	s.dropChoice(t, priorityCatalog, s.owner, priorities[1].ID, 204, "")
	s.purge(t, s.owner, deletion, 204, "")
	s.dropChoice(t, typeCatalog, s.owner, types[1].ID, 204, "")
	s.dropChoice(t, priorityCatalog, s.owner, priorities[0].ID, 204, "")
}
