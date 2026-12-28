package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// itemTemplate is a template as one reader sees it. Values are JSON.
type itemTemplate struct {
	ID, ProjectID, Name, Description string
	Values                           map[string]any
	UpdatedAt                        time.Time
}

// testWorkItemTemplates manages templates and starts work items from them on a server of its
// own.
func testWorkItemTemplates(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("editing", func(t *testing.T) { testTemplateEdits(t, a) })
	t.Run("refused values", func(t *testing.T) { testRefusedTemplates(t, a) })
	t.Run("the most templates", func(t *testing.T) { testTemplateLimit(t, a) })
	t.Run("where they are offered", func(t *testing.T) { testOfferedTemplates(t, a) })
	t.Run("who may use them", func(t *testing.T) { testTemplateAuthority(t, a) })
	t.Run("hidden values", func(t *testing.T) { testHiddenTemplateValues(t, a) })
	t.Run("starting", func(t *testing.T) { testStartedTemplate(t, a) })
	t.Run("values that are gone", func(t *testing.T) { testOutdatedTemplate(t, a) })
	t.Run("a project that ends", func(t *testing.T) { testTemplatesOfEndedProjects(t, a) })
}

// template asks for a new template as the owner of token. members are JSON members besides
// the name.
func (s team) template(t *testing.T, token, name, members string, status int, code string) (itemTemplate, []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"name":"`+name+`",`+members, ",") + "}"
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-templates"), body, token, status, code)
	return decoded[itemTemplate](t, b), b
}

func (s team) retemplate(t *testing.T, token string, from itemTemplate, changes string, status int, code string) (itemTemplate, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("work-item-templates/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[itemTemplate](t, b), b
}

func (s team) dropTemplate(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("work-item-templates/"+id), "", token, status, code)
}

// templates returns those for a list, or without one those that the owner of token manages.
func (s team) templates(t *testing.T, token, listID string) []itemTemplate {
	t.Helper()
	query := ""
	if listID != "" {
		query = "?listId=" + listID
	}
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-templates"+query), "", token, 200, "")
	return decoded[[]itemTemplate](t, b)
}

func (s team) requireTemplates(t *testing.T, token, listID string, want ...string) {
	t.Helper()
	got := []string{}
	for _, found := range s.templates(t, token, listID) {
		got = append(got, found.Name)
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the templates for the list %q are %q, want %q", listID, got, want)
	}
}

func requireTemplateValues(t *testing.T, got itemTemplate, want string) {
	t.Helper()
	if values := []byte(jsonOf(got.Values)); !sameJSON(t, values, want) {
		t.Errorf("the template %s holds %s, want %s", got.Name, values, want)
	}
}

func testTemplateEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-editing", "TPL")
	seen := a.audited(t)
	bug := s.choices(t, typeCatalog)[1].ID
	effort := s.field(t, "effort", "Effort", "number", "")
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	general, _ := s.template(t, s.owner, " Bug report ", `"description":" Steps first ","values":{"title":"Bug: ","typeId":"`+strings.ToUpper(bug)+`","description":"Steps"}`, 201, "")
	want := itemTemplate{ID: general.ID, Name: "Bug report", Description: "Steps first", Values: general.Values, UpdatedAt: general.UpdatedAt}
	if !reflect.DeepEqual(general, want) || general.UpdatedAt.IsZero() {
		t.Errorf("created %+v, want %+v", general, want)
	}
	requireTemplateValues(t, general, `{"title":"Bug:","typeId":"`+bug+`","description":"Steps","customFields":{}}`)
	values := `{"statusId":"` + s.flow.status(t, "Pending") + `","labelIds":["` + api.ID + `"],` + assignment(s.w.OwnerID, s.w.OwnerID) + `,"startDate":"2026-01-01","dueDate":"2026-01-02",
		"reviewLink":"https://example.test","priorityId":"","customFields":{"effort":"1.5"}}`
	own, _ := s.template(t, s.owner, "Audit", `"projectId":"`+strings.ToUpper(s.project.ID)+`","values":`+values, 201, "")
	requireTemplateValues(t, own, values)
	if own.ProjectID != s.project.ID {
		t.Errorf("the template belongs to %q, want the project", own.ProjectID)
	}
	bare, _ := s.template(t, s.owner, "Bare", "", 201, "")
	requireTemplateValues(t, bare, `{"customFields":{}}`)
	if got := s.templates(t, s.owner, ""); !reflect.DeepEqual(got, []itemTemplate{own, bare, general}) {
		t.Errorf("found %+v, want the three by name", got)
	}

	renamed, _ := s.retemplate(t, s.owner, general, `"name":"Defect"`, 200, "")
	requireTemplateValues(t, renamed, `{"title":"Bug:","typeId":"`+bug+`","description":"Steps","customFields":{}}`)
	s.retemplate(t, s.owner, general, `"name":"Late"`, 409, "WORK_ITEM_TEMPLATE_CHANGED")
	renamed, _ = s.retemplate(t, s.owner, renamed, `"description":"","values":{"title":"Defect"}`, 200, "")
	requireTemplateValues(t, renamed, `{"title":"Defect","customFields":{}}`)
	if renamed.Name != "Defect" || renamed.Description != "" {
		t.Errorf("changed to %+v, want Defect without a description", renamed)
	}
	s.dropTemplate(t, s.owner, bare.ID, 204, "")
	s.dropTemplate(t, s.owner, bare.ID, 404, "NOT_FOUND")
	s.retemplate(t, s.owner, bare, `"name":"Gone"`, 404, "NOT_FOUND")
	s.requireTemplates(t, s.owner, "", "Audit", "Defect")

	target := " " + s.w.ID + " "
	requireAudit(t, a, seen, "work_item_template.create", "success"+target+`{"name": "Bug report", "template_id": "`+general.ID+`"}`,
		"success"+target+`{"name": "Audit", "project_id": "`+s.project.ID+`", "template_id": "`+own.ID+`"}`, "success"+target+`{"name": "Bare", "template_id": "`+bare.ID+`"}`)
	requireAudit(t, a, seen, "work_item_template.update", "success"+target+`{"name": "Defect", "template_id": "`+general.ID+`"}`,
		"failure WORK_ITEM_TEMPLATE_CHANGED"+target+`{"name": "Late", "template_id": "`+general.ID+`"}`,
		"success"+target+`{"template_id": "`+general.ID+`", "values_changed": true, "description_changed": true}`,
		"failure NOT_FOUND"+target+`{"name": "Gone", "template_id": "`+bare.ID+`"}`)
	requireAudit(t, a, seen, "work_item_template.delete", "success"+target+`{"name": "Bare", "template_id": "`+bare.ID+`"}`,
		"failure NOT_FOUND"+target+`{"template_id": "`+bare.ID+`"}`)
	// A template is no use of the field.
	s.undefine(t, s.owner, effort.ID, 204, "")
}

// testRefusedTemplates validates a template when it is saved.
func testRefusedTemplates(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "template-refusing", "STRICT"), a.newWorkplace(t, "template-refusing-elsewhere", "AWAY")
	types := s.choices(t, typeCatalog)
	s.restrictTypes(t, s.owner, s.project.ID, s.project.UpdatedAt, []string{types[0].ID}, 200, "")
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	neighbor, _ := s.team.project(t, s.owner, "NEXT", "", 201, "")
	foreign, _ := s.label(t, s.owner, neighbor.ID, `{"name":"Foreign","color":"#0091ff"}`, 201, "")
	blank, _ := s.member(t, "template-refusing-blank")
	s.field(t, "effort", "Effort", "number", `{"max":"10"}`)
	s.field(t, "qa", "QA", "user", "")
	s.field(t, "needs", "Needs", "work_items", "")
	item := s.newItem(t, s.list.ID, "Item", "")
	general, _ := s.template(t, s.owner, "General", "", 201, "")
	own, _ := s.template(t, s.owner, "Own", `"projectId":"`+s.project.ID+`"`, 201, "")
	both := []itemTemplate{general, own}
	for _, c := range []struct {
		name, values, field string
		in                  []itemTemplate
	}{
		{"a type that the project does not offer", `"typeId":"` + types[1].ID + `"`, "values.typeId", both[1:]},
		{"an unknown type", `"typeId":"` + unknownID + `"`, "values.typeId", both},
		{"a priority of another workspace", `"priorityId":"` + other.choices(t, priorityCatalog)[0].ID + `"`, "values.priorityId", both},
		{"a label in the workspace", `"labelIds":["` + label.ID + `"]`, "values.labelIds", both[:1]},
		{"a label of another project", `"labelIds":["` + foreign.ID + `"]`, "values.labelIds", both},
		{"a status in which no work starts", `"statusId":"` + s.flow.status(t, "Done") + `"`, "values.statusId", both},
		{"a status of another workspace", `"statusId":"` + other.flow.status(t, "Pending") + `"`, "values.statusId", both},
		{"somebody who could not be assigned", `"assignees":["` + blank + `"]`, "values.assignees", both},
		{"a primary assignee alone", `"primaryAssigneeId":"` + s.w.OwnerID + `"`, "values.assignees", both},
		{"a wrong date", `"startDate":"soon"`, "values.startDate", both},
		{"dates in the wrong order", `"startDate":"2026-03-02","dueDate":"2026-03-01"`, "values.dueDate", both},
		{"a wrong link", `"reviewLink":"example"`, "values.reviewLink", both},
		{"a parent", `"parentId":"` + item.ID + `"`, "values.parentId", both},
		{"an unknown field", `"customFields":{"missing":"1"}`, "values.customFields.missing", both},
		{"a number above the limit", `"customFields":{"effort":"11"}`, "values.customFields.effort", both},
		{"a user who could not be assigned", `"customFields":{"qa":"` + blank + `"}`, "values.customFields.qa", both},
		{"a work item", `"customFields":{"needs":["` + item.ID + `"]}`, "values.customFields.needs", both},
		{"a long title", `"title":"` + strings.Repeat("t", 501) + `"`, "values.title", both},
		{"too much", `"customFields":{"effort":"` + strings.Repeat("1", 300000) + `"}`, "values", both},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, from := range c.in {
				project := ""
				if from.ProjectID != "" {
					project = `"projectId":"` + from.ProjectID + `",`
				}
				_, b := s.template(t, s.owner, "Refused", project+`"values":{`+c.values+`}`, 400, "VALIDATION_FAILED")
				requireField(t, b, c.field)
				_, b = s.retemplate(t, s.owner, from, `"values":{`+c.values+`}`, 400, "VALIDATION_FAILED")
				requireField(t, b, c.field)
			}
		})
	}
	for _, c := range []struct{ name, members, field string }{
		{" ", "", "name"}, {strings.Repeat("n", 101), "", "name"}, {"Long", `"description":"` + strings.Repeat("d", 2001) + `"`, "description"},
		{"Nowhere", `"projectId":"here"`, "projectId"},
	} {
		_, b := s.template(t, s.owner, c.name, c.members, 400, "VALIDATION_FAILED")
		requireField(t, b, c.field)
	}
	s.template(t, s.owner, "Unknown", `"projectId":"`+unknownID+`"`, 404, "NOT_FOUND")
	s.template(t, s.owner, "Elsewhere", `"projectId":"`+other.project.ID+`"`, 404, "NOT_FOUND")
	if got := s.templates(t, s.owner, ""); !reflect.DeepEqual(got, both) {
		t.Errorf("found %+v, want %+v", got, both)
	}
}

func testTemplateLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-many", "CROWD")
	for i := range 100 {
		s.template(t, s.owner, fmt.Sprintf("Template %d", i), "", 201, "")
	}
	_, b := s.template(t, s.owner, "One more", "", 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	// Each project has room of its own.
	s.template(t, s.owner, "Of the project", `"projectId":"`+s.project.ID+`"`, 201, "")
}

func testOfferedTemplates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-offering", "HERE")
	neighbor, _ := s.team.project(t, s.owner, "THERE", selects(s.flow.ID), 201, "")
	there := s.team.list(t, neighbor, "There", "")
	s.template(t, s.owner, "Everywhere", "", 201, "")
	s.template(t, s.owner, "Here", `"projectId":"`+s.project.ID+`"`, 201, "")
	foreign, _ := s.template(t, s.owner, "There", `"projectId":"`+neighbor.ID+`"`, 201, "")
	s.requireTemplates(t, s.owner, s.list.ID, "Everywhere", "Here")
	s.requireTemplates(t, s.owner, strings.ToUpper(there.ID), "Everywhere", "There")
	s.requireTemplates(t, s.owner, "", "Everywhere", "Here", "There")
	for _, id := range []string{foreign.ID, unknownID} {
		_, b := s.start(t, s.owner, s.list.ID, "templateId="+id, 400, "VALIDATION_FAILED")
		requireField(t, b, "templateId")
	}
	s.requireStart(t, s.owner, there.ID, "templateId="+strings.ToUpper(foreign.ID), `{"customFields":{}}`)
}

func testTemplateAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "template-authority", "AUTH"), a.newTeam(t, "template-authority-elsewhere")
	secluded, _ := s.team.project(t, s.owner, "SECLUDED", `"visibility":"private",`+selects(s.flow.ID), 201, "")
	general, _ := s.template(t, s.owner, "General", "", 201, "")
	own, _ := s.template(t, s.owner, "Own", `"projectId":"`+s.project.ID+`"`, 201, "")
	hidden, _ := s.template(t, s.owner, "Hidden", `"projectId":"`+secluded.ID+`"`, 201, "")
	hiddenList := s.team.list(t, secluded, "Hidden", "")

	_, creator := s.member(t, "template-creator", s.roles(t)["Member"])
	_, guest := s.member(t, "template-guest", s.roles(t)["Guest"])
	_, configurer := s.member(t, "template-configurer", s.role(t, "Configurer", all("folder.view", "work_item.configure")...))
	leaderID, leader := s.member(t, "template-leader", s.roles(t)["Guest"])
	s.assign(t, s.project.ID, leaderID, s.role(t, "Leader", all("folder.view", "project.update")...))
	_, blank := s.member(t, "template-blank")

	s.requireTemplates(t, creator, s.list.ID, "General", "Own")
	s.requireTemplates(t, creator, "")
	s.requireTemplates(t, configurer, s.list.ID, "General")
	s.requireTemplates(t, configurer, "", "General")
	s.requireTemplates(t, leader, s.list.ID, "Own")
	s.requireTemplates(t, leader, "", "Own")
	s.requireTemplates(t, guest, "")
	refused := func(token, listID string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("work-item-templates?listId="+listID), "", token, status, code)
	}
	refused(guest, s.list.ID, 403, "AUTH_FORBIDDEN")
	refused(blank, s.list.ID, 404, "NOT_FOUND")
	refused(creator, hiddenList.ID, 404, "NOT_FOUND")
	refused(s.owner, unknownID, 404, "NOT_FOUND")
	refused(s.owner, "list", 400, "VALIDATION_FAILED")

	seen := a.audited(t)
	for _, c := range []struct {
		token, projectID string
		of               itemTemplate
		status           int
		code             string
	}{
		{creator, "", general, 403, "AUTH_FORBIDDEN"}, {creator, s.project.ID, own, 403, "AUTH_FORBIDDEN"}, {creator, secluded.ID, hidden, 404, "NOT_FOUND"},
		{configurer, s.project.ID, own, 403, "AUTH_FORBIDDEN"}, {leader, "", general, 403, "AUTH_FORBIDDEN"}, {leader, secluded.ID, hidden, 404, "NOT_FOUND"},
		{other.owner, "", general, 404, "NOT_FOUND"}, {"", "", general, 401, "AUTH_UNAUTHENTICATED"}, {a.token, "", general, 403, "AUTH_FORBIDDEN"},
	} {
		members := ""
		if c.projectID != "" {
			members = `"projectId":"` + c.projectID + `"`
		}
		s.template(t, c.token, "Refused", members, c.status, c.code)
		s.retemplate(t, c.token, c.of, `"name":"Refused"`, c.status, c.code)
		s.dropTemplate(t, c.token, c.of.ID, c.status, c.code)
	}
	if after := a.audited(t); after < seen+15 {
		t.Errorf("the refusals left %d audit events, want one for each change", after-seen)
	}
	s.dropTemplate(t, leader, own.ID, 204, "")
	s.dropTemplate(t, configurer, general.ID, 204, "")
	s.template(t, configurer, "New", "", 201, "")
	s.template(t, leader, "New", `"projectId":"`+s.project.ID+`"`, 201, "")
	s.requireTemplates(t, s.owner, "", "Hidden", "New", "New")
}

// testHiddenTemplateValues keeps what a reader may not view from them, also from whoever
// manages the template.
func testHiddenTemplateValues(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-hiding", "HUSH")
	salary, open := s.field(t, "salary", "Salary", "text", ""), s.field(t, "open", "Open", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(salary, true, false, ""), activation(open, true, false, ""))
	made, _ := s.template(t, s.owner, "Hiring", `"projectId":"`+s.project.ID+`","values":{"title":"Hire","description":"Quiet","customFields":{"salary":"Lots","open":"Text"}}`, 201, "")
	sees := grant("view_field", "ALL", "open")
	_, creator := s.member(t, "template-hidden-creator", s.role(t, "Creator", append(all("folder.view", "work_item.create"), sees, grant("edit_field", "ALL", "open"), grant("edit_field", "ALL", "salary"))...))
	leaderID, leader := s.member(t, "template-hidden-leader", s.roles(t)["Guest"])
	s.assign(t, s.project.ID, leaderID, s.role(t, "Leader", append(all("folder.view", "project.update"), sees)...))

	for _, c := range []struct{ token, listID string }{{creator, s.list.ID}, {leader, ""}, {leader, s.list.ID}} {
		requireTemplateValues(t, s.templates(t, c.token, c.listID)[0], `{"title":"Hire","customFields":{"open":"Text"}}`)
	}
	s.requireStart(t, creator, s.list.ID, "templateId="+made.ID, `{"title":"Hire","customFields":{"open":"Text"}}`, "hidden")
	// What they do not see survives their change, and they cannot find out what is there.
	seen, _ := s.retemplate(t, leader, made, `"values":{"title":"Recruit"}`, 200, "")
	requireTemplateValues(t, seen, `{"title":"Recruit","customFields":{}}`)
	for _, key := range []string{"salary", "missing"} {
		_, b := s.retemplate(t, leader, seen, `"values":{"customFields":{"`+key+`":"Lots"}}`, 400, "VALIDATION_FAILED")
		requireField(t, b, "values.customFields."+key)
	}
	requireTemplateValues(t, s.templates(t, s.owner, "")[0], `{"title":"Recruit","description":"Quiet","customFields":{"salary":"Lots"}}`)

	// Nor does the limit for all values together tell how long the hidden ones are.
	long, hidden := strings.Repeat("x", 50000), make([]string, 5)
	for n := range hidden {
		key := fmt.Sprintf("long_%d", n)
		s.field(t, key, "Long", "long_text", "")
		hidden[n] = `"` + key + `":"` + long + `"`
	}
	full, _ := s.template(t, s.owner, "Full", `"projectId":"`+s.project.ID+`","values":{"customFields":{`+strings.Join(hidden, ",")+`}}`, 201, "")
	writerID, writer := s.member(t, "template-hidden-writer", s.roles(t)["Guest"])
	s.assign(t, s.project.ID, writerID, s.role(t, "Writer", append(all("folder.view", "project.update"), grant("view_field", "ALL", "description"))...))
	filled, _ := s.retemplate(t, writer, full, `"values":{"description":"`+long+`"}`, 200, "")
	requireTemplateValues(t, filled, `{"description":"`+long+`","customFields":{}}`)
}

// testStartedTemplate creates work items from a template, as often as somebody likes.
func testStartedTemplate(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-starting", "START")
	ada, _ := s.member(t, "starting-ada", s.roles(t)["Member"])
	_, narrow := s.member(t, "starting-narrow", s.role(t, "Narrow", all("folder.view", "work_item.view", "work_item.view_field", "work_item.create")...))
	bug, high := s.choices(t, typeCatalog)[1].ID, s.choices(t, priorityCatalog)[1].ID
	values := `{"title":"Bug","typeId":"` + bug + `","priorityId":"` + high + `","assignees":["` + ada + `"],"customFields":{}}`
	made, _ := s.template(t, s.owner, "Bug", `"values":`+values, 201, "")
	for range 2 {
		f := s.requireStart(t, s.owner, s.list.ID, "templateId="+made.ID, values)
		if got := fmt.Sprint(f.People); got != "[{"+ada+" starting-ada}]" {
			t.Errorf("the form names %s, want Ada", got)
		}
		if i := s.newItem(t, s.list.ID, "Bug", `"typeId":"`+bug+`","priorityId":"`+high+`","assignees":["`+ada+`"]`); *i.TypeID != bug || i.people() != "starting-ada" {
			t.Errorf("created %+v, want a bug of Ada", i)
		}
	}
	// A template confers no right.
	s.requireStart(t, narrow, s.list.ID, "templateId="+made.ID, `{"title":"Bug","typeId":"`+bug+`","customFields":{}}`, "priority", "assignees")
	s.addItem(t, narrow, s.list.ID, "Bug", `"typeId":"`+bug+`"`, 201, "")
	// A draft can come from a template and holds everything itself.
	d, _ := s.draft(t, s.owner, `"listId":"`+s.list.ID+`","templateId":"`+strings.ToUpper(made.ID)+`","values":{"title":"Drafted"}`, 201, "")
	if d.TemplateID != made.ID {
		t.Errorf("the draft names the template %q, want %q", d.TemplateID, made.ID)
	}
	s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID+"&templateId="+made.ID, `{"title":"Drafted","customFields":{}}`)
	s.dropTemplate(t, s.owner, made.ID, 204, "")
	if got := s.readDraft(t, s.owner, d.ID, 200, ""); !reflect.DeepEqual(got, d) {
		t.Errorf("the draft became %+v, want %+v", got, d)
	}
}

// testOutdatedTemplate uses a template after what it names is gone.
func testOutdatedTemplate(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-aging", "AGING")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "aging-ada", member)
	bob := a.create(t, "aging-bob")
	a.state.AddMember(t, s.w.ID, bob.ID)
	s.assign(t, s.w.ID, bob.ID, member)
	stage := s.field(t, "stage", "Stage", "select", `{"options":[{"name":"One","color":"#111111"},{"name":"Two","color":"#222222"}]}`)
	gone := s.field(t, "gone", "Gone", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(stage, true, false, ""))
	kept, _ := s.label(t, s.owner, s.project.ID, `{"name":"Kept","color":"#0091ff"}`, 201, "")
	old, _ := s.label(t, s.owner, s.project.ID, `{"name":"Old","color":"#0091ff"}`, 201, "")
	epic := s.choices(t, typeCatalog)[3].ID
	stale := `"typeId":"` + epic + `","labelIds":` + jsonList(slices.Sorted(slices.Values([]string{kept.ID, old.ID}))) + `,"assignees":` + jsonList(slices.Sorted(slices.Values([]string{ada, bob.ID})))
	made, _ := s.template(t, s.owner, "Aging", `"projectId":"`+s.project.ID+`","values":{"title":"Aging",`+stale+`,"customFields":{"stage":"`+stage.option(t, "Two")+`","gone":"Text"}}`, 201, "")
	s.dropChoice(t, typeCatalog, s.owner, epic, 204, "")
	s.unlabel(t, s.owner, s.project.ID, old.ID, 204, "")
	apiHTTP(t, a.base, "DELETE", "users/"+bob.ID, "", a.token, 204, "")
	s.redefine(t, s.owner, stage, `"config":{"options":[{"id":"`+stage.option(t, "One")+`","name":"One","color":"#111111"}]}`, 200, "")
	s.undefine(t, s.owner, gone.ID, 204, "")
	s.requireStart(t, s.owner, s.list.ID, "templateId="+made.ID, `{"title":"Aging","labelIds":["`+kept.ID+`"],"assignees":["`+ada+`"],"customFields":{}}`,
		"type", "labels", "assignees", "stage Stage", "hidden")
	// Whoever edits it can send back what they received, but nothing else that is gone.
	made = s.templates(t, s.owner, "")[0]
	same, _ := s.retemplate(t, s.owner, made, `"values":{"title":"Older",`+stale+`,"customFields":{"stage":"`+stage.option(t, "Two")+`"}}`, 200, "")
	requireTemplateValues(t, same, `{"title":"Older",`+stale+`,"customFields":{"stage":"`+stage.option(t, "Two")+`"}}`)
	_, b := s.retemplate(t, s.owner, same, `"values":{"labelIds":["`+old.ID+`"]}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.labelIds")
}

func testTemplatesOfEndedProjects(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "template-ending", "ENDING")
	own, _ := s.template(t, s.owner, "Own", `"projectId":"`+s.project.ID+`"`, 201, "")
	archived := s.archive(t, s.owner, s.project, true, 200, "")
	s.template(t, s.owner, "Refused", `"projectId":"`+s.project.ID+`"`, 409, "PROJECT_ARCHIVED")
	s.retemplate(t, s.owner, own, `"name":"Refused"`, 409, "PROJECT_ARCHIVED")
	s.dropTemplate(t, s.owner, own.ID, 409, "PROJECT_ARCHIVED")
	s.requireTemplates(t, s.owner, s.list.ID, "Own")
	s.archive(t, s.owner, archived, false, 200, "")
	deletion := s.discard(t, s.owner, "project", s.project.ID)
	s.requireTemplates(t, s.owner, "")
	s.dropTemplate(t, s.owner, own.ID, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireTemplates(t, s.owner, "", "Own")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	s.requireTemplates(t, s.owner, "")
}
