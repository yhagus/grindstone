package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// itemDraft is an unfinished work item as its user sees it. Values are JSON.
type itemDraft struct {
	ID, ListID, TemplateID string
	Values                 map[string]any
	UpdatedAt              time.Time
}

// testWorkItemDrafts saves, resumes and submits drafts on a server of its own.
func testWorkItemDrafts(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("saving", func(t *testing.T) { testDraftEdits(t, a) })
	t.Run("invalid values", func(t *testing.T) { testInvalidDrafts(t, a) })
	t.Run("refused values", func(t *testing.T) { testRefusedDrafts(t, a) })
	t.Run("the most drafts", func(t *testing.T) { testDraftLimit(t, a) })
	t.Run("privacy", func(t *testing.T) { testDraftPrivacy(t, a) })
	t.Run("submission", func(t *testing.T) { testDraftSubmission(t, a) })
	t.Run("refused submissions", func(t *testing.T) { testRefusedSubmissions(t, a) })
	t.Run("two submissions at once", func(t *testing.T) { testDraftRaces(t, a) })
	t.Run("lists out of reach", func(t *testing.T) { testDraftDestinations(t, a) })
	t.Run("resuming", func(t *testing.T) { testResumedDraft(t, a) })
	t.Run("resuming with fewer rights", func(t *testing.T) { testResumedRights(t, a) })
	t.Run("the end of a membership", func(t *testing.T) { testDraftsOfFormerMembers(t, a) })
}

// draft asks for a new draft with these JSON members as the owner of token.
func (s team) draft(t *testing.T, token, members string, status int, code string) (itemDraft, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-drafts"), "{"+members+"}", token, status, code)
	return decoded[itemDraft](t, b), b
}

// newDraft has the owner of token save a draft for the list. values are JSON members.
func (s team) newDraft(t *testing.T, token, listID, values string) itemDraft {
	t.Helper()
	d, _ := s.draft(t, token, `"listId":"`+listID+`","values":{`+values+`}`, 201, "")
	return d
}

func (s team) redraft(t *testing.T, token string, from itemDraft, changes string, status int, code string) (itemDraft, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("work-item-drafts/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[itemDraft](t, b), b
}

func (s team) readDraft(t *testing.T, token, id string, status int, code string) itemDraft {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-drafts/"+id), "", token, status, code)
	return decoded[itemDraft](t, b)
}

func (s team) dropDraft(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("work-item-drafts/"+id), "", token, status, code)
}

// requireDrafts requires the IDs of the drafts that the owner of token has, the last
// changed first.
func (s team) requireDrafts(t *testing.T, token string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-drafts"), "", token, 200, "")
	got := []string{}
	for _, d := range decoded[[]itemDraft](t, b) {
		got = append(got, d.ID)
	}
	if !slices.Equal(got, want) && len(got)+len(want) > 0 {
		t.Errorf("the drafts are %v, want %v", got, want)
	}
}

func requireDraftValues(t *testing.T, d itemDraft, want string) {
	t.Helper()
	if got := []byte(jsonOf(d.Values)); !sameJSON(t, got, want) {
		t.Errorf("the draft holds %s, want %s", got, want)
	}
}

// startedForm is what a form offers that starts from a draft or a template.
type startedForm struct {
	Values  map[string]any
	Dropped []struct{ Key, Name string }
	// HasHiddenDropped tells of more, which the caller may not know.
	HasHiddenDropped bool
	People           []struct{ ID, Name string }
	Items            []struct{ ID, Key, Title string }
}

// lost writes what the form leaves out as "key name", and "hidden" for more.
func (f startedForm) lost() []string {
	lost := []string{}
	for _, d := range f.Dropped {
		lost = append(lost, strings.TrimSpace(d.Key+" "+d.Name))
	}
	if f.HasHiddenDropped {
		lost = append(lost, "hidden")
	}
	return lost
}

// start reads the form of a list that starts from query, such as "draftId=…".
func (s team) start(t *testing.T, token, listID, query string, status int, code string) (startedForm, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("lists/"+listID+"/work-item-form?"+query), "", token, status, code)
	return decoded[startedForm](t, b), b
}

// requireStart requires the values and the losses of a form.
func (s team) requireStart(t *testing.T, token, listID, query, values string, lost ...string) startedForm {
	t.Helper()
	f, b := s.start(t, token, listID, query, 200, "")
	if !sameJSON(t, []byte(jsonOf(f.Values)), values) {
		t.Errorf("the form starts with %s, want %s", jsonOf(f.Values), values)
	}
	if got := f.lost(); !slices.Equal(got, append([]string{}, lost...)) {
		t.Errorf("the form lost %q, want %q: %s", got, lost, b)
	}
	return f
}

func testDraftEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-saving", "SAVE")
	seen, changes := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	s.requireDrafts(t, s.owner)
	empty, _ := s.draft(t, s.owner, "", 201, "")
	if empty.ListID != "" || empty.TemplateID != "" {
		t.Errorf("an empty draft names the list %q and the template %q", empty.ListID, empty.TemplateID)
	}
	requireDraftValues(t, empty, `{"customFields":{}}`)
	bug := s.choices(t, typeCatalog)[1].ID
	full := `"title":"Sign in","typeId":"` + bug + `","priorityId":"","description":"Since Monday","labelIds":[],"assignees":["` + s.w.OwnerID + `"],"primaryAssigneeId":"` + s.w.OwnerID +
		`","startDate":"2026-03-01","dueDate":"","reviewLink":"https://example.test","statusId":"` + s.flow.status(t, "Pending") + `","parentId":"` + unknownID + `","customFields":{"effort":"1.5","team":null,"tags":["a"]}`
	d := s.newDraft(t, s.owner, strings.ToUpper(s.list.ID), full)
	if d.ListID != s.list.ID {
		t.Errorf("the draft is for the list %s, want %s", d.ListID, s.list.ID)
	}
	requireDraftValues(t, d, "{"+full+"}")
	if got := s.readDraft(t, s.owner, strings.ToUpper(d.ID), 200, ""); !reflect.DeepEqual(got, d) {
		t.Errorf("reads %+v, want %+v", got, d)
	}
	s.requireDrafts(t, s.owner, d.ID, empty.ID)
	// A list of drafts goes without what can be long.
	b, _ := apiHTTP(t, a.base, "GET", s.path("work-item-drafts"), "", s.owner, 200, "")
	if listed := decoded[[]itemDraft](t, b)[0]; listed.Values["title"] != "Sign in" || jsonOf(listed.Values["assignees"]) != `["`+s.w.OwnerID+`"]` || listed.Values["description"] != nil || !sameJSON(t, []byte(jsonOf(listed.Values["customFields"])), "{}") {
		t.Errorf("lists %+v, want the title without the description and the custom fields", listed)
	}
	// values replace all former ones, and the list stays.
	next, _ := s.redraft(t, s.owner, empty, `"listId":"`+s.list.ID+`"`, 200, "")
	next, _ = s.redraft(t, s.owner, next, `"values":{"title":"Other","dueDate":"soon"}`, 200, "")
	requireDraftValues(t, next, `{"title":"Other","dueDate":"soon","customFields":{}}`)
	if next.ListID != s.list.ID {
		t.Errorf("the draft lost its list, it has %q", next.ListID)
	}
	s.requireDrafts(t, s.owner, next.ID, d.ID)
	s.redraft(t, s.owner, empty, `"values":{"title":"Late"}`, 409, "WORK_ITEM_DRAFT_CHANGED")
	requireDraftValues(t, s.readDraft(t, s.owner, next.ID, 200, ""), `{"title":"Other","dueDate":"soon","customFields":{}}`)
	next, _ = s.redraft(t, s.owner, next, `"listId":""`, 200, "")
	if next.ListID != "" {
		t.Errorf("the draft is still for %q", next.ListID)
	}
	s.dropDraft(t, s.owner, next.ID, 204, "")
	s.dropDraft(t, s.owner, next.ID, 404, "NOT_FOUND")
	s.readDraft(t, s.owner, next.ID, 404, "NOT_FOUND")
	s.redraft(t, s.owner, next, `"listId":""`, 404, "NOT_FOUND")
	s.requireDrafts(t, s.owner, d.ID)
	if after := a.audited(t); after != seen {
		t.Errorf("personal drafts left %d audit events", after-seen)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != changes {
		t.Errorf("drafts left %d events", n-changes)
	}
}

// testInvalidDrafts keeps what no work item could have now.
func testInvalidDrafts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-invalid", "WRONG")
	for _, values := range []string{
		`"title":"","typeId":"` + unknownID + `","statusId":"` + s.flow.status(t, "Done") + `","customFields":{}`,
		`"startDate":"2026-03-02","dueDate":"2026-03-01","reviewLink":"not yet","customFields":{}`,
		`"primaryAssigneeId":"` + unknownID + `","labelIds":["` + unknownID + `"],"customFields":{"missing":{"deep":[1,true]},"other":12.5}`,
	} {
		requireDraftValues(t, s.newDraft(t, s.owner, unknownID, values), "{"+values+"}")
	}
}

func testRefusedDrafts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-refusing", "BOUND")
	kept := s.newDraft(t, s.owner, s.list.ID, `"title":"Kept"`)
	many := make([]string, 51)
	for i := range many {
		many[i] = fmt.Sprintf("01930000-0000-7000-8000-%012d", i)
	}
	for _, c := range []struct{ name, members, field string }{
		{"no list ID", `"listId":"here"`, "listId"},
		{"no template ID", `"templateId":"here"`, "templateId"},
		{"a long title", `"values":{"title":"` + strings.Repeat("t", 501) + `"}`, "values.title"},
		{"a long description", `"values":{"description":"` + strings.Repeat("d", 50001) + `"}`, "values.description"},
		{"no type ID", `"values":{"typeId":"bug"}`, "values.typeId"},
		{"many labels", `"values":{"labelIds":` + jsonList(many) + `}`, "values.labelIds"},
		{"a long date", `"values":{"startDate":"2026-03-01T10"}`, "values.startDate"},
		{"a wrong key", `"values":{"customFields":{"Not a key":1}}`, "values.customFields"},
		{"a member of its own", `"values":{"owner":"me"}`, "values.owner"},
		{"too much", `"values":{"customFields":{"one":"` + strings.Repeat("x", 300000) + `"}}`, "values"},
		{"a NUL character", `"values":{"title":"a\u0000b"}`, "values"},
		{"a NUL character inside", `"values":{"customFields":{"one":["a\u0000b"]}}`, "values"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.draft(t, s.owner, c.members, 400, "VALIDATION_FAILED")
			requireField(t, b, c.field)
			_, b = s.redraft(t, s.owner, kept, c.members, 400, "VALIDATION_FAILED")
			requireField(t, b, c.field)
		})
	}
	// The text that looks like one is none.
	s.dropDraft(t, s.owner, s.newDraft(t, s.owner, s.list.ID, `"title":"\\u0000"`).ID, 204, "")
	apiHTTP(t, a.base, "PATCH", s.path("work-item-drafts/"+kept.ID), "{}", s.owner, 400, "VALIDATION_FAILED")
	s.readDraft(t, s.owner, "mine", 400, "BAD_REQUEST")
	s.requireDrafts(t, s.owner, kept.ID)
	requireDraftValues(t, s.readDraft(t, s.owner, kept.ID, 200, ""), `{"title":"Kept","customFields":{}}`)
}

func testDraftLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-many", "MANY")
	_, other := s.member(t, "draft-many-other")
	var last itemDraft
	for range 100 {
		last = s.newDraft(t, s.owner, s.list.ID, "")
	}
	_, b := s.draft(t, s.owner, "", 400, "VALIDATION_FAILED")
	requireField(t, b, "values")
	// Everybody has room of their own.
	s.draft(t, other, "", 201, "")
	s.dropDraft(t, s.owner, last.ID, 204, "")
	s.draft(t, s.owner, "", 201, "")
}

// testDraftPrivacy keeps a draft from everybody else, whatever they hold.
func testDraftPrivacy(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "draft-private", "MINE"), a.newWorkplace(t, "draft-private-elsewhere", "ELSE")
	_, author := s.member(t, "draft-author", s.roles(t)["Member"])
	d := s.newDraft(t, author, s.list.ID, `"title":"Secret plan"`)
	s.requireDrafts(t, s.owner)
	s.readDraft(t, s.owner, d.ID, 404, "NOT_FOUND")
	s.redraft(t, s.owner, d, `"values":{}`, 404, "NOT_FOUND")
	s.dropDraft(t, s.owner, d.ID, 404, "NOT_FOUND")
	_, b := s.start(t, s.owner, s.list.ID, "draftId="+d.ID, 400, "VALIDATION_FAILED")
	requireField(t, b, "draftId")
	s.addItem(t, s.owner, s.list.ID, "Taken", `"draftId":"`+d.ID+`"`, 409, "WORK_ITEM_DRAFT_USED")
	// A workspace is a place of its own, also for the same user.
	a.state.AddMember(t, other.w.ID, s.idOf(t, "draft-author"))
	other.requireDrafts(t, author)
	other.readDraft(t, author, d.ID, 404, "NOT_FOUND")
	for _, c := range []struct {
		token, code string
		status      int
	}{{other.owner, "NOT_FOUND", 404}, {"", "AUTH_UNAUTHENTICATED", 401}, {a.token, "AUTH_FORBIDDEN", 403}} {
		apiHTTP(t, a.base, "GET", s.path("work-item-drafts"), "", c.token, c.status, c.code)
		s.draft(t, c.token, "", c.status, c.code)
		s.readDraft(t, c.token, d.ID, c.status, c.code)
		s.redraft(t, c.token, d, `"values":{}`, c.status, c.code)
		s.dropDraft(t, c.token, d.ID, c.status, c.code)
	}
	if got := s.readDraft(t, author, d.ID, 200, ""); !reflect.DeepEqual(got, d) {
		t.Errorf("the draft became %+v, want %+v", got, d)
	}
}

func testDraftSubmission(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-submitting", "SUBMIT")
	d, other := s.newDraft(t, s.owner, s.list.ID, `"title":"Sign in"`), s.newDraft(t, s.owner, s.list.ID, `"title":"Other"`)
	// The request decides what the work item has.
	first, _ := s.addItem(t, s.owner, s.list.ID, "Sign in fails", `"draftId":"`+strings.ToUpper(d.ID)+`"`, 201, "")
	if first.Key != "SUBMIT-1" || first.Title != "Sign in fails" {
		t.Errorf("created %s %q, want SUBMIT-1 with the title of the request", first.Key, first.Title)
	}
	s.readDraft(t, s.owner, d.ID, 404, "NOT_FOUND")
	s.requireDrafts(t, s.owner, other.ID)
	s.addItem(t, s.owner, s.list.ID, "Sign in fails", `"draftId":"`+d.ID+`"`, 409, "WORK_ITEM_DRAFT_USED")
	s.addItem(t, s.owner, s.list.ID, "Unknown", `"draftId":"`+unknownID+`"`, 409, "WORK_ITEM_DRAFT_USED")
	if next := s.newItem(t, s.list.ID, "Next", ""); next.Key != "SUBMIT-2" {
		t.Errorf("the next key is %s, want SUBMIT-2", next.Key)
	}
	if n := len(s.foundItems(t, s.owner, "listId="+s.list.ID)); n != 2 {
		t.Errorf("the list holds %d work items, want 2", n)
	}
}

// testRefusedSubmissions leaves everything as it was after a creation that fails.
func testRefusedSubmissions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-refused", "KEEP")
	authorID, author := s.member(t, "draft-refused-author", s.roles(t)["Member"])
	d := s.newDraft(t, author, s.list.ID, `"title":"Kept"`)
	submitted := `"draftId":"` + d.ID + `"`
	events := a.state.CountEvents(t, "work_item.changed")
	_, b := s.addItem(t, author, s.list.ID, "Kept", submitted+`,"dueDate":"soon"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "dueDate")
	s.addItem(t, author, unknownID, "Kept", submitted, 404, "NOT_FOUND")
	repair := a.state.FailRows(t, "INSERT", "work_item_activities")
	s.addItem(t, author, s.list.ID, "Kept", submitted, 500, "INTERNAL_ERROR")
	repair()
	// The draft confers nothing once the right is gone.
	s.replace(t, s.owner, s.w.ID, authorID, []workspaceRole{s.roles(t)["Guest"]}, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	s.addItem(t, author, s.list.ID, "Kept", submitted, 403, "AUTH_FORBIDDEN")
	s.start(t, author, s.list.ID, "draftId="+d.ID, 403, "AUTH_FORBIDDEN")
	if got := s.readDraft(t, author, d.ID, 200, ""); !reflect.DeepEqual(got, d) {
		t.Errorf("the draft became %+v, want %+v", got, d)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events || len(s.foundItems(t, s.owner, "listId="+s.list.ID)) != 0 {
		t.Errorf("the refusals left %d events, want nothing", n-events)
	}
	if first := s.newItem(t, s.list.ID, "First", ""); first.Key != "KEEP-1" {
		t.Errorf("the key is %s, want KEEP-1", first.Key)
	}
}

func testDraftRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-racing", "RACE")
	d := s.newDraft(t, s.owner, s.list.ID, `"title":"Once"`)
	submission := call{method: "POST", path: s.path("work-items"), body: `{"listId":"` + s.list.ID + `","title":"Once","draftId":"` + d.ID + `"}`, token: s.owner, want: 201}
	again := submission
	again.want = 409
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), submission, again)
	if items := s.foundItems(t, s.owner, "listId="+s.list.ID); len(items) != 1 || items[0].Key != "RACE-1" {
		t.Errorf("found %+v, want RACE-1 alone", items)
	}
	// An edit of the draft in another window does not bring it back.
	d = s.newDraft(t, s.owner, s.list.ID, `"title":"Twice"`)
	submission.body = `{"listId":"` + s.list.ID + `","title":"Twice","draftId":"` + d.ID + `"}`
	editing := call{method: "PATCH", path: s.path("work-item-drafts/" + d.ID), body: `{"updatedAt":"` + written(d.UpdatedAt) + `","values":{}}`, token: s.owner, want: 404}
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), submission, editing)
	s.requireDrafts(t, s.owner)
}

// testDraftDestinations keeps a draft whose list is gone, and lets it get another one.
func testDraftDestinations(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-moving", "FROM")
	folder := s.folder(t, s.project, "Folder", "")
	hidden, trashed := s.team.list(t, s.project, "Hidden", folder.ID), s.team.list(t, s.project, "Trashed", "")
	shut, _ := s.team.project(t, s.owner, "SHUT", selects(s.flow.ID), 201, "")
	archived := s.team.list(t, shut, "Archived", "")
	_, author := s.member(t, "draft-moving-author", s.roles(t)["Member"])
	drafts := map[string]itemDraft{}
	for _, l := range []node{hidden, trashed, archived} {
		drafts[l.ID] = s.newDraft(t, author, l.ID, `"title":"`+l.Name+`"`)
	}
	apiHTTP(t, a.base, "PUT", s.path("folders/"+folder.ID+"/restriction"), restrictionBody(folder, true), s.owner, 200, "")
	deletion := s.discard(t, s.owner, "list", trashed.ID)
	s.archive(t, s.owner, shut, true, 200, "")
	for _, c := range []struct {
		list   node
		status int
		code   string
	}{{hidden, 404, "NOT_FOUND"}, {trashed, 404, "NOT_FOUND"}, {archived, 409, "PROJECT_ARCHIVED"}} {
		d := drafts[c.list.ID]
		s.start(t, author, c.list.ID, "draftId="+d.ID, c.status, c.code)
		s.addItem(t, author, c.list.ID, "Refused", `"draftId":"`+d.ID+`"`, c.status, c.code)
		if got := s.readDraft(t, author, d.ID, 200, ""); !reflect.DeepEqual(got, d) {
			t.Errorf("the draft became %+v, want %+v", got, d)
		}
	}
	s.purge(t, s.owner, deletion, 204, "")
	d := s.readDraft(t, author, drafts[trashed.ID].ID, 200, "")
	d, _ = s.redraft(t, author, d, `"listId":"`+s.list.ID+`"`, 200, "")
	s.requireStart(t, author, s.list.ID, "draftId="+d.ID, `{"title":"Trashed","customFields":{}}`)
	if made, _ := s.addItem(t, author, s.list.ID, "Trashed", `"draftId":"`+d.ID+`"`, 201, ""); made.ListID != s.list.ID {
		t.Errorf("the work item is in %s, want the other list", made.ListID)
	}
	s.requireDrafts(t, author, drafts[archived.ID].ID, drafts[hidden.ID].ID)
}

// testResumedDraft offers what can still be set, and names the rest.
func testResumedDraft(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-resuming", "RESUME")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "resuming-ada", member)
	bob, _ := s.member(t, "resuming-bob", member)
	const options = `{"options":[{"name":"One","color":"#111111"},{"name":"Two","color":"#222222"}]}`
	effort, off, tags := s.field(t, "effort", "Effort", "number", `{"max":"10"}`), s.field(t, "off", "Off", "text", ""), s.field(t, "tags", "Tags", "multi_select", options)
	qa, needs := s.field(t, "qa", "QA engineers", "users", ""), s.field(t, "needs", "Needs", "work_items", "")
	stage := s.field(t, "stage", "Stage", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(effort, true, false, ""), activation(tags, true, false, ""), activation(qa, true, false, ""),
		activation(needs, true, false, ""), activation(stage, true, false, `"Core"`))
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	old, _ := s.label(t, s.owner, s.project.ID, `{"name":"Old","color":"#0091ff"}`, 201, "")
	types, high := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)[1].ID
	parent, trashed := s.newItem(t, s.list.ID, "Parent", ""), s.newItem(t, s.team.list(t, s.project, "Trashed", "").ID, "Needed", "")
	pending, one, two := s.flow.status(t, "Pending"), tags.option(t, "One"), tags.option(t, "Two")
	values := `"title":"Sign in","description":"Long","typeId":"` + types[1].ID + `","priorityId":"` + high + `","statusId":"` + pending + `","labelIds":["` + api.ID + `","` + old.ID + `"],` + assignment(bob, ada, bob) +
		`,"startDate":"2026-03-02","dueDate":"2026-03-04","reviewLink":"https://example.test","parentId":"` + parent.ID + `"`
	custom := func(rest string) string {
		return `,"customFields":{"effort":"5","stage":null,` + rest + `}`
	}
	d := s.newDraft(t, s.owner, s.list.ID, values+custom(`"tags":["`+one+`","`+two+`"],"qa":["`+ada+`","`+bob+`"],"needs":["`+parent.ID+`","`+trashed.ID+`"]`))
	resumed := s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID, `{`+values+custom(`"tags":`+jsonList(slices.Sorted(slices.Values([]string{one, two})))+`,"qa":["`+ada+`","`+bob+`"],"needs":["`+parent.ID+`","`+trashed.ID+`"]`)+`}`)
	if got := fmt.Sprint(resumed.People); got != fmt.Sprintf("[{%s resuming-ada} {%s resuming-bob}]", ada, bob) {
		t.Errorf("the form names the people %s", got)
	}
	if got := fmt.Sprint(resumed.Items); got != fmt.Sprintf("[{%s RESUME-2 Needed} {%s RESUME-1 Parent}]", trashed.ID, parent.ID) {
		t.Errorf("the form names the work items %s", got)
	}

	// Everything of which a part is gone keeps the other part.
	s.restrictTypes(t, s.owner, s.project.ID, s.offers(t, s.project.ID).UpdatedAt, []string{types[0].ID}, 200, "")
	s.dropChoice(t, priorityCatalog, s.owner, high, 204, "")
	s.unlabel(t, s.owner, s.project.ID, old.ID, 204, "")
	s.replace(t, s.owner, s.w.ID, bob, nil, []workspaceRole{member}, 200, "")
	s.redefine(t, s.owner, tags, `"config":{"options":[{"id":"`+one+`","name":"One","color":"#111111"}]}`, 200, "")
	s.redefine(t, s.owner, effort, `"config":{"max":"4"}`, 200, "")
	s.discard(t, s.owner, "list", trashed.ListID)
	s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID, `{"title":"Sign in","description":"Long","statusId":"`+pending+`","labelIds":["`+api.ID+`"],"assignees":["`+ada+`"],
		"startDate":"2026-03-02","dueDate":"2026-03-04","reviewLink":"https://example.test","parentId":"`+parent.ID+`","customFields":{"stage":null,"tags":["`+one+`"],"qa":["`+ada+`"],"needs":["`+parent.ID+`"]}}`,
		"type Bug", "priority", "labels", "assignees resuming-bob", "effort Effort", "qa QA engineers", "tags Tags", "hidden")
	// The draft itself keeps what was typed.
	if got := s.readDraft(t, s.owner, d.ID, 200, ""); !reflect.DeepEqual(got, d) {
		t.Errorf("the draft became %+v, want %+v", got, d)
	}

	d = s.newDraft(t, s.owner, s.list.ID, `"statusId":"`+s.flow.status(t, "Done")+`","startDate":"2026-03-02","dueDate":"2026-03-01","reviewLink":"example","parentId":"`+unknownID+
		`","labelIds":["`+unknownID+`"],"assignees":[],"customFields":{"off":"Text","missing":"Text","tags":"Text","effort":null}`)
	s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID, `{"startDate":"2026-03-02","customFields":{}}`,
		"status Done", "labels", "due_date", "review_link", "off "+off.Name, "tags Tags", "hidden")

	// In another project the same parent and label mean nothing.
	elsewhere, _ := s.team.project(t, s.owner, "OTHER", selects(s.flow.ID), 201, "")
	d = s.newDraft(t, s.owner, s.list.ID, `"labelIds":["`+api.ID+`"],"parentId":"`+parent.ID+`"`)
	s.requireStart(t, s.owner, s.team.list(t, elsewhere, "Other", "").ID, "draftId="+d.ID, `{"customFields":{}}`, "labels", "parent Parent")
	// A form without a start says nothing about one.
	_, b := s.start(t, s.owner, s.list.ID, "", 200, "")
	if strings.Contains(string(b), `"values"`) {
		t.Errorf("the plain form holds values: %s", b)
	}
	for query, field := range map[string]string{"draftId=" + unknownID: "draftId", "draftId=mine": "draftId", "templateId=mine": "templateId"} {
		_, b := s.start(t, s.owner, s.list.ID, query, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
}

// testResumedRights offers only what the user may set now, and names no hidden field.
func testResumedRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-limited", "LIMIT")
	secret, open := s.field(t, "secret", "Secret", "text", ""), s.field(t, "open", "Open", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(secret, true, false, ""), activation(open, true, false, ""))
	member := s.roles(t)["Member"]
	authorID, author := s.member(t, "draft-limited-author", member)
	urgent := s.choices(t, priorityCatalog)[0].ID
	parent := s.newItem(t, s.list.ID, "Parent", "")
	values := `"title":"Mine","description":"Typed","priorityId":"` + urgent + `","dueDate":"2026-03-04","assignees":["` + authorID + `"],"parentId":"` + parent.ID + `","customFields":{"secret":"Hush","open":"Text"}`
	d := s.newDraft(t, author, s.list.ID, values)
	s.requireStart(t, author, s.list.ID, "draftId="+d.ID, "{"+values+"}")
	narrow := s.role(t, "Narrow", append(all("folder.view", "work_item.view", "work_item.create"), grant("view_field", "ALL", "open"),
		grant("edit_field", "CREATED_BY_ME", "due_date"), grant("edit_field", "ALL", "secret"), grant("edit_field", "ALL", "description"))...)
	s.replace(t, s.owner, s.w.ID, authorID, []workspaceRole{narrow}, []workspaceRole{member}, 200, "")
	f := s.requireStart(t, author, s.list.ID, "draftId="+d.ID, `{"title":"Mine","description":"Typed","dueDate":"2026-03-04","customFields":{}}`,
		"priority", "assignees", "open Open", "parent Parent", "hidden")
	if len(f.People) != 0 || len(f.Items) != 0 {
		t.Errorf("the form names %v and %v, which it left out", f.People, f.Items)
	}
	// What the form offers can be submitted.
	s.addItem(t, author, s.list.ID, "Mine", `"description":"Typed","dueDate":"2026-03-04","draftId":"`+d.ID+`"`, 201, "")
}

func testDraftsOfFormerMembers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "draft-leaving", "LEAVE")
	id, author := s.member(t, "draft-leaver", s.roles(t)["Member"])
	d := s.newDraft(t, author, s.list.ID, `"title":"Left"`)
	apiHTTP(t, a.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "")
	s.readDraft(t, author, d.ID, 404, "NOT_FOUND")
	a.state.AddMember(t, s.w.ID, id)
	s.requireDrafts(t, author)
	s.readDraft(t, author, d.ID, 404, "NOT_FOUND")
	// The end of an account meets a save, a submission and somebody who is named.
	for _, deletionFirst := range []bool{false, true} {
		name := fmt.Sprintf("draft-ending-%t", deletionFirst)
		id, author := s.member(t, name, s.roles(t)["Member"])
		d := s.newDraft(t, author, s.list.ID, `"assignees":["`+id+`"]`)
		named := s.newDraft(t, s.owner, s.list.ID, `"assignees":["`+id+`"]`)
		end := call{method: "DELETE", path: "users/" + id, token: a.token, want: 204}
		save := call{method: "PATCH", path: s.path("work-item-drafts/" + d.ID), body: `{"updatedAt":"` + written(d.UpdatedAt) + `","values":{}}`, token: author, want: 200}
		submit := call{method: "POST", path: s.path("work-items"), body: `{"listId":"` + s.list.ID + `","title":"Named","assignees":["` + id + `"],"draftId":"` + named.ID + `"}`, token: s.owner, want: 201}
		calls := []call{save, submit, end}
		if deletionFirst {
			save.want, submit.want = 403, 400
			calls = []call{end, save, submit}
		}
		a.together(t, a.state.HoldRow(t, "users", id), calls...)
	}
}
