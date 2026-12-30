package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

type intakeDestination struct {
	ID   *string
	Name string
}

// questionConfig is what the type of a question leaves open.
type questionConfig struct {
	Options []struct{ ID, Name, Color string }
}

type intakeQuestion struct {
	ID, Type, Label, Help string
	FieldID               *string
	Config                questionConfig
	IsRequired, IsAsked   bool
	DefaultValue          json.RawMessage
}

// intakeForm is a form as one reader sees it.
type intakeForm struct {
	ID, Name, Description, Attachments string
	Destination                        *intakeDestination
	Questions                          []intakeQuestion
	IsOpen                             bool
	ArchivedAt                         *time.Time
	UpdatedAt                          time.Time
}

// String describes f in one line, as "Name to List".
func (f intakeForm) String() string {
	text := f.Name
	if f.Destination != nil {
		text += " to " + f.Destination.Name
	}
	if !f.IsOpen {
		text += " closed"
	}
	return text
}

// asks describes the questions in order, as "Label type default", with a mark for those that need an
// answer and those that are not asked.
func (f intakeForm) asks() []string {
	lines := []string{}
	for _, q := range f.Questions {
		line := q.Label + " " + q.Type + " " + string(q.DefaultValue)
		if q.IsRequired {
			line += " required"
		}
		if !q.IsAsked {
			line += " not asked"
		}
		lines = append(lines, line)
	}
	return lines
}

// testIntake takes requests through the forms of projects on a server of its own.
func testIntake(t *testing.T) {
	store := startStorage(t)
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "1s")
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("triage statuses", func(t *testing.T) { testTriageStatuses(t, a) })
	t.Run("forms", func(t *testing.T) { testIntakeForms(t, a) })
	t.Run("refused forms", func(t *testing.T) { testRefusedIntakeForms(t, a) })
	t.Run("text that cannot be stored", func(t *testing.T) { testUnstorableIntakeText(t, a) })
	t.Run("many forms", func(t *testing.T) { testManyIntakeForms(t, a) })
	t.Run("custom fields of forms", func(t *testing.T) { testIntakeFormFields(t, a) })
	t.Run("who may use forms", func(t *testing.T) { testIntakeFormAuthority(t, a) })
	t.Run("a bug report", func(t *testing.T) { testBugReport(t, a) })
	t.Run("refused requests", func(t *testing.T) { testRefusedIntakeRequests(t, a) })
	t.Run("who may use requests", func(t *testing.T) { testIntakeRequestAuthority(t, a) })
	t.Run("retries", func(t *testing.T) { testRepeatedIntakeRequests(t, a) })
	t.Run("files", func(t *testing.T) { testIntakeFiles(t, a) })
	t.Run("abandoned requests", func(t *testing.T) { testAbandonedIntakeRequests(t, a, store) })
	t.Run("the destination in the Trash", func(t *testing.T) { testTrashedIntake(t, a) })
	t.Run("the end of an account", func(t *testing.T) { testIntakeOfDeletedAccount(t, a) })
	t.Run("open views", func(t *testing.T) { testIntakeInOpenViews(t, a) })
	t.Run("without object storage", testIntakeWithoutStorage)
}

func (s team) formPath(projectID, rest string) string {
	return s.path("projects/" + projectID + "/intake-forms" + rest)
}

// addForm asks for a new form as the owner of token. members are further JSON members.
func (s team) addForm(t *testing.T, token, projectID, name, listID, members string, status int, code string) (intakeForm, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.formPath(projectID, ""), strings.TrimSuffix(`{"name":"`+name+`","listId":"`+listID+`",`+members, ",")+"}", token, status, code)
	return decoded[intakeForm](t, b), b
}

// newForm has the owner add a form with questions, written as JSON objects.
func (s workplace) newForm(t *testing.T, name string, attachments string, questions ...string) intakeForm {
	t.Helper()
	f, _ := s.addForm(t, s.owner, s.project.ID, name, s.list.ID, `"attachments":"`+attachments+`",`+asking(questions...), 201, "")
	return f
}

func asking(questions ...string) string { return `"questions":[` + strings.Join(questions, ",") + `]` }

// reviseForm asks for changes, written as JSON members, of the form that the owner of token last saw
// in from.
func (s team) reviseForm(t *testing.T, token, projectID string, from intakeForm, changes string, status int, code string) (intakeForm, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.formPath(projectID, "/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[intakeForm](t, b), b
}

// shelveForm asks to archive the form as the owner of token last saw it, or to restore it.
func (s team) shelveForm(t *testing.T, token, projectID string, from intakeForm, archived bool, status int, code string) intakeForm {
	t.Helper()
	operation := "/unarchive"
	if archived {
		operation = "/archive"
	}
	b, _ := apiHTTP(t, s.base, "POST", s.formPath(projectID, "/"+from.ID+operation), `{"updatedAt":"`+written(from.UpdatedAt)+`"}`, token, status, code)
	return decoded[intakeForm](t, b)
}

func (s team) readForm(t *testing.T, token, projectID, id string, status int, code string) intakeForm {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.formPath(projectID, "/"+id), "", token, status, code)
	return decoded[intakeForm](t, b)
}

// requireForms requires the forms that the owner of token finds in order, as String writes them.
// query is empty or asks for the archived ones.
func (s team) requireForms(t *testing.T, token, projectID, query string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.formPath(projectID, query), "", token, 200, "")
	got := []string{}
	for _, f := range decoded[[]intakeForm](t, b) {
		got = append(got, f.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the forms are %q, want %q", got, want)
	}
}

func requireAsks(t *testing.T, f intakeForm, want ...string) {
	t.Helper()
	if got := f.asks(); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("%s asks\n%s\nwant\n%s", f.Name, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func testIntakeForms(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-forms", "FORM")
	p := s.project.ID
	bugs := s.team.list(t, s.project, "Bugs", "")
	seen := a.audited(t)
	s.requireForms(t, s.owner, p, "")

	report, b := s.addForm(t, s.owner, p, " Bug report ", bugs.ID, `"description":"What went wrong","attachments":"required",`+asking(
		`{"type":"long_text","label":" Steps ","help":"One per line","isRequired":true}`,
		`{"type":"select","label":"Severity","config":{"options":[{"name":"High","color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}}`,
		`{"type":"number","label":"Attempts","config":{"decimals":0,"min":"1","max":"10"},"defaultValue":"01"}`,
		`{"type":"date","label":"Since","defaultValue":"2027-01-04"}`,
		`{"type":"text","label":"Browser"}`), 201, "")
	if report.String() != "Bug report to Bugs" || report.Description != "What went wrong" || report.Attachments != "required" || *report.Destination.ID != bugs.ID || report.Questions[0].Help != "One per line" {
		t.Errorf("created %s, want what was asked for", b)
	}
	requireAsks(t, report, "Steps long_text null required", "Severity select null", `Attempts number "1"`, `Since date "2027-01-04"`, "Browser text null")
	ideas, _ := s.addForm(t, s.owner, p, "Ideas", s.list.ID, "", 201, "")
	if ideas.Attachments != "none" || ideas.Description != "" || len(ideas.Questions) != 0 {
		t.Errorf("created %+v, want nothing but the name and the list", ideas)
	}
	s.requireForms(t, s.owner, p, "", "Bug report to Bugs", "Ideas to List")

	// A kept question keeps its ID and those of its options.
	severity := report.Questions[1]
	changed, _ := s.reviseForm(t, s.owner, p, report, asking(
		fmt.Sprintf(`{"id":%q,"type":"select","label":"Impact","config":{"options":[{"id":%q,"name":"Low","color":"#00ff00"},{"name":"None","color":"#0000ff"}]},"defaultValue":%q}`,
			severity.ID, severity.Config.Options[1].ID, severity.Config.Options[1].ID),
		`{"type":"text","label":"Version"}`), 200, "")
	requireAsks(t, changed, `Impact select "`+severity.Config.Options[1].ID+`"`, "Version text null")
	if got := changed.Questions[0]; got.ID != severity.ID || got.Config.Options[0].ID != severity.Config.Options[1].ID || got.Config.Options[0].Name != "Low" || changed.Attachments != "required" {
		t.Errorf("changed to %+v, want the same question and option", changed)
	}
	s.reviseForm(t, s.owner, p, report, `"name":"Late"`, 409, "INTAKE_FORM_CHANGED")
	moved, _ := s.reviseForm(t, s.owner, p, changed, `"name":"Defects","description":"","listId":"`+s.list.ID+`","attachments":"optional"`, 200, "")
	if moved.String() != "Defects to List" || moved.Attachments != "optional" || moved.Description != "" || len(moved.Questions) != 2 {
		t.Errorf("changed to %+v, want the new values and the same questions", moved)
	}

	s.shelveForm(t, s.owner, p, changed, true, 409, "INTAKE_FORM_CHANGED")
	aside := s.shelveForm(t, s.owner, p, moved, true, 200, "")
	if aside.String() != "Defects to List closed" || aside.ArchivedAt == nil {
		t.Errorf("archived %+v, want it closed", aside)
	}
	s.shelveForm(t, s.owner, p, aside, true, 409, "INTAKE_FORM_ARCHIVED")
	s.reviseForm(t, s.owner, p, aside, `"name":"Late"`, 409, "INTAKE_FORM_ARCHIVED")
	s.requireForms(t, s.owner, p, "", "Ideas to List")
	s.requireForms(t, s.owner, p, "?archived=true", "Defects to List closed")
	if got := s.shelveForm(t, s.owner, p, aside, false, 200, ""); got.String() != "Defects to List" || got.ArchivedAt != nil {
		t.Errorf("restored %+v, want it open", got)
	}

	requireAudit(t, a, seen, "intake_form.archive",
		"failure INTAKE_FORM_CHANGED "+s.w.ID+` {"form_id": "`+report.ID+`", "project_id": "`+p+`"}`,
		"success "+s.w.ID+` {"form_id": "`+report.ID+`", "project_id": "`+p+`"}`,
		"failure INTAKE_FORM_ARCHIVED "+s.w.ID+` {"form_id": "`+report.ID+`", "project_id": "`+p+`"}`)

	// Another project does not know it.
	other, _ := s.team.project(t, s.owner, "OTHER", "", 201, "")
	s.requireForms(t, s.owner, other.ID, "")
	s.readForm(t, s.owner, other.ID, ideas.ID, 404, "NOT_FOUND")

	s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	s.addForm(t, s.owner, p, "Late", s.list.ID, "", 409, "PROJECT_ARCHIVED")
	s.reviseForm(t, s.owner, p, ideas, `"name":"Late"`, 409, "PROJECT_ARCHIVED")
	s.requireForms(t, s.owner, p, "", "Defects to List closed", "Ideas to List closed")
}

func testRefusedIntakeForms(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-refused", "NOFORM")
	p := s.project.ID
	other, _ := s.team.project(t, s.owner, "OTHER", "", 201, "")
	foreign, folder := s.team.list(t, other, "Foreign", ""), s.folder(t, s.project, "Folder", "")
	trashed := s.team.list(t, s.project, "Trashed", "")
	s.discard(t, s.owner, "list", trashed.ID)
	kept := s.newForm(t, "Kept", "none", `{"type":"text","label":"One"}`)
	elsewhere := s.newForm(t, "Elsewhere", "none", `{"type":"text","label":"Two"}`)
	for name, listID := range map[string]string{"a list of another project": foreign.ID, "a folder": folder.ID, "a list in the Trash": trashed.ID, "nothing": s.w.ID} {
		t.Run(name, func(t *testing.T) {
			_, b := s.addForm(t, s.owner, p, "Refused", listID, "", 400, "VALIDATION_FAILED")
			requireField(t, b, "listId")
			_, b = s.reviseForm(t, s.owner, p, kept, `"listId":"`+listID+`"`, 400, "VALIDATION_FAILED")
			requireField(t, b, "listId")
		})
	}
	text := `{"type":"text","label":"Fine"}`
	for _, c := range []struct{ name, question, field string }{
		{"neither a type nor a field", `{"label":"What"}`, "questions.1.type"},
		{"another type", `{"type":"users","label":"Who"}`, "questions.1.type"},
		{"no label", `{"type":"text","label":" "}`, "questions.1.label"},
		{"too long a label", `{"type":"text","label":"` + strings.Repeat("a", 201) + `"}`, "questions.1.label"},
		{"too long a help", `{"type":"text","label":"What","help":"` + strings.Repeat("a", 2001) + `"}`, "questions.1.help"},
		{"a select without options", `{"type":"select","label":"Which"}`, "questions.1.config.options"},
		{"options with one name", `{"type":"select","label":"Which","config":{"options":[{"name":"A","color":"#ff0000"},{"name":"A","color":"#ff0000"}]}}`, "questions.1.config.options.1.name"},
		{"a default that is no number", `{"type":"number","label":"How many","defaultValue":"many"}`, "questions.1.defaultValue"},
		{"a default that is no date", `{"type":"date","label":"When","defaultValue":"2027-02-30"}`, "questions.1.defaultValue"},
		{"the question of another form", `{"id":"` + elsewhere.Questions[0].ID + `","type":"text","label":"Two"}`, "questions.1.id"},
		{"an unknown field", `{"fieldId":"` + s.w.ID + `","label":"Two"}`, "questions.1.fieldId"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.addForm(t, s.owner, p, "Refused", s.list.ID, asking(text, c.question), 400, "VALIDATION_FAILED")
			requireField(t, b, c.field)
		})
	}
	same := `{"id":"` + kept.Questions[0].ID + `","type":"text","label":"One"}`
	_, b := s.reviseForm(t, s.owner, p, kept, asking(same, same), 400, "VALIDATION_FAILED")
	requireField(t, b, "questions.1.id")
	s.requireForms(t, s.owner, p, "", "Elsewhere to List", "Kept to List")
}

// testIntakeFormFields asks for custom fields, which the lists of the project have or lack.
func testIntakeFormFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-fields", "FIELD")
	p := s.project.ID
	bare := s.team.list(t, s.project, "Bare", "")
	severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}`)
	reviewer, unused := s.field(t, "reviewer", "Reviewer", "user", ""), s.field(t, "unused", "Unused", "text", "")
	s.enable(t, "lists/"+s.list.ID, activation(severity, true, false, ""), activation(reviewer, true, false, ""))
	high := severity.Config.Options[0].ID
	bound := `{"fieldId":"` + severity.ID + `","label":"How bad","isRequired":true,"defaultValue":"` + high + `"}`

	f := s.newForm(t, "Report", "none", bound)
	requireAsks(t, f, `How bad select "`+high+`" required`)
	if q := f.Questions[0]; q.FieldID == nil || *q.FieldID != severity.ID || len(q.Config.Options) != 2 || q.Config.Options[0].Name != "High" {
		t.Errorf("the question is %+v, want the options of its field", q)
	}
	for name, c := range map[string]struct{ question, field string }{
		"a field that the list lacks":   {`{"fieldId":"` + unused.ID + `","label":"Other"}`, "questions.1.fieldId"},
		"a field about people":          {`{"fieldId":"` + reviewer.ID + `","label":"Who"}`, "questions.1.fieldId"},
		"the same field again":          {bound, "questions.1.fieldId"},
		"a type and a field":            {`{"fieldId":"` + severity.ID + `","type":"text","label":"Both"}`, "questions.1.type"},
		"a default of another question": {`{"type":"date","label":"When","defaultValue":"` + high + `"}`, "questions.1.defaultValue"},
	} {
		_, b := s.addForm(t, s.owner, p, "Refused", s.list.ID, asking(bound, c.question), 400, "VALIDATION_FAILED")
		t.Log(name)
		requireField(t, b, c.field)
	}
	_, b := s.addForm(t, s.owner, p, "Refused", bare.ID, asking(bound), 400, "VALIDATION_FAILED")
	requireField(t, b, "questions.0.fieldId")
	_, b = s.reviseForm(t, s.owner, p, f, `"listId":"`+bare.ID+`"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "questions.0.fieldId")

	// While the list goes without the field, nobody has to answer the question.
	s.enable(t, "lists/"+s.list.ID)
	requireAsks(t, s.readForm(t, s.owner, p, f.ID, 200, ""), `How bad select "`+high+`" required not asked`)
	_, member := s.member(t, "intake-fields-member", s.roles(t)["Member"])
	requireAsks(t, s.readForm(t, member, p, f.ID, 200, ""))
	s.sendRequest(t, member, f, "Unasked", "", 201, "")
	s.undefine(t, s.owner, severity.ID, 409, "CUSTOM_FIELD_IN_USE")
	s.reviseForm(t, s.owner, p, f, asking(), 200, "")
	s.undefine(t, s.owner, severity.ID, 204, "")
}

func testIntakeFormAuthority(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-rights", "RIGHTS")
	p := s.project.ID
	secret := s.folder(t, s.project, "Secret", "")
	inSecret := s.team.list(t, s.project, "Hidden", secret.ID)
	s.restrict(t, s.owner, secret, true, 200, "")
	open := s.newForm(t, "Open", "none", `{"type":"text","label":"What"}`)
	hidden, _ := s.addForm(t, s.owner, p, "Quiet", inSecret.ID, "", 201, "")
	closed := s.shelveForm(t, s.owner, p, s.newForm(t, "Closed", "none"), true, 200, "")
	elsewhere := a.newTeam(t, "intake-rights-elsewhere")

	attempt := func(token string, status int, code string) {
		t.Helper()
		s.addForm(t, token, p, "Refused", s.list.ID, "", status, code)
		s.reviseForm(t, token, p, open, `"name":"Refused"`, status, code)
		s.shelveForm(t, token, p, open, true, status, code)
		s.shelveForm(t, token, p, closed, false, status, code)
	}
	read := func(token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.formPath(p, ""), "", token, status, code)
		s.readForm(t, token, p, open.ID, status, code)
	}
	_, member := s.member(t, "intake-member", s.roles(t)["Member"])
	attempt(member, 403, "AUTH_FORBIDDEN")
	// A submitter finds what is open, and learns of a destination only in a place that they reach.
	s.requireForms(t, member, p, "", "Open to List", "Quiet")
	s.requireForms(t, member, p, "?archived=true")
	if got := s.readForm(t, member, p, hidden.ID, 200, ""); got.String() != "Quiet" {
		t.Errorf("the member reads %s, want no destination", got)
	}
	if got := s.readForm(t, member, p, closed.ID, 200, ""); got.IsOpen {
		t.Error("the archived form is open")
	}
	_, guest := s.member(t, "intake-guest", s.roles(t)["Guest"])
	attempt(guest, 403, "AUTH_FORBIDDEN")
	read(guest, 403, "AUTH_FORBIDDEN")
	for token, c := range map[string]struct {
		status int
		code   string
	}{elsewhere.owner: {404, "NOT_FOUND"}, a.token: {403, "AUTH_FORBIDDEN"}, "": {401, "AUTH_UNAUTHENTICATED"}} {
		attempt(token, c.status, c.code)
		read(token, c.status, c.code)
	}

	// The right to submit alone leads to the forms, in a project that shows nothing else.
	id, requester := s.member(t, "intake-requester")
	read(requester, 404, "NOT_FOUND")
	s.assign(t, p, id, s.role(t, "Requester", all("intake.submit")...))
	s.requireForms(t, requester, p, "", "Open", "Quiet")
	attempt(requester, 404, "NOT_FOUND")

	id, manager := s.member(t, "intake-manager")
	s.assign(t, p, id, s.role(t, "Intake", all("folder.view", "intake.manage")...))
	s.requireForms(t, manager, p, "?archived=true", "Closed to List closed")
	_, b := s.addForm(t, manager, p, "Refused", inSecret.ID, "", 400, "VALIDATION_FAILED")
	requireField(t, b, "listId")
	// They change a form whose destination they do not know, and it stays.
	s.reviseForm(t, manager, p, hidden, `"name":"Quieter"`, 200, "")
	s.requireForms(t, s.owner, p, "", "Open to List", "Quieter to Hidden")
	s.shelveForm(t, manager, p, open, true, 200, "")
	if !slices.Contains(s.readProject(t, p).Permissions, "intake.manage") {
		t.Error("the project does not tell its owner that they may manage forms")
	}
}

// testUnstorableIntakeText sends a NUL, for which PostgreSQL has no place, in every text of the intake that a member writes.
func testUnstorableIntakeText(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-nul", "NUL")
	f := s.newForm(t, "Report", "none", `{"type":"text","label":"What"}`)
	q, _ := s.sendRequest(t, s.owner, f, "Broken", "", 201, "")
	const nul = `"a\u0000b"`
	forms, request := s.formPath(s.project.ID, ""), s.requestPath(q.ID, "")
	stated := `"updatedAt":"` + written(f.UpdatedAt) + `",`
	for _, c := range []struct{ name, method, path, body, field string }{
		{"the name of a form", "POST", forms, `"listId":"` + s.list.ID + `","name":` + nul, "name"},
		{"the description of a form", "POST", forms, `"listId":"` + s.list.ID + `","name":"Form","description":` + nul, "description"},
		{"a label", "POST", forms, `"listId":"` + s.list.ID + `","name":"Form",` + asking(`{"type":"text","label":`+nul+`}`), "questions.0.label"},
		{"a help", "POST", forms, `"listId":"` + s.list.ID + `","name":"Form",` + asking(`{"type":"text","label":"What","help":`+nul+`}`), "questions.0.help"},
		{"a default", "POST", forms, `"listId":"` + s.list.ID + `","name":"Form",` + asking(`{"type":"text","label":"What","defaultValue":`+nul+`}`), "questions.0.defaultValue"},
		{"an option", "POST", forms, `"listId":"` + s.list.ID + `","name":"Form",` + asking(`{"type":"select","label":"What","config":{"options":[{"name":`+nul+`,"color":"#ff0000"}]}}`), "questions.0.config.options.0.name"},
		{"another name of a form", "PATCH", forms + "/" + f.ID, stated + `"name":` + nul, "name"},
		{"another description of a form", "PATCH", forms + "/" + f.ID, stated + `"description":` + nul, "description"},
		{"a title", "POST", forms + "/" + f.ID + "/requests", `"requestKey":"` + unknownID + `","title":` + nul, "title"},
		{"an answer", "POST", forms + "/" + f.ID + "/requests", `"requestKey":"` + unknownID + `","title":"Broken",` + answering(t, f, "What", nul), "answers." + f.Questions[0].ID},
		{"the title of a work item", "POST", request + "/accept", `"updatedAt":"` + written(q.UpdatedAt) + `","title":` + nul, "title"},
		{"the description of a work item", "POST", request + "/accept", `"updatedAt":"` + written(q.UpdatedAt) + `","description":` + nul, "description"},
		{"the name of a triage status", "PATCH", s.path("triage-statuses/" + q.Status.ID), `"updatedAt":"` + written(q.UpdatedAt) + `","name":` + nul, "name"},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, c.method, c.path, "{"+c.body+"}", s.owner, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		})
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+s.project.ID+"/intake-requests?query=a%00b"), "", s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "query")
}

// testManyIntakeForms lists forms for several lists with questions about the same field, and more archived ones than fit.
func testManyIntakeForms(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-many", "MANY")
	severity := s.field(t, "severity", "Severity", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(severity, true, false, ""))
	other, closed := s.team.list(t, s.project, "Other", ""), s.team.list(t, s.project, "Closed", "")
	question := asking(`{"fieldId":"` + severity.ID + `","label":"How bad"}`)
	for name, list := range map[string]string{"A": s.list.ID, "B": other.ID, "C": closed.ID, "D": s.list.ID} {
		s.addForm(t, s.owner, s.project.ID, name, list, question, 201, "")
	}
	s.enable(t, "lists/"+other.ID, activation(severity, false, false, ""))
	s.discard(t, s.owner, "list", closed.ID)
	b, _ := apiHTTP(t, a.base, "GET", s.formPath(s.project.ID, ""), "", s.owner, 200, "")
	var got []string
	for _, f := range decoded[[]intakeForm](t, b) {
		got = append(got, f.String()+": "+strings.Join(f.asks(), ", "))
	}
	if want := []string{"A to List: How bad text null", "B to Other: How bad text null not asked", "C closed: How bad text null not asked", "D to List: How bad text null"}; !slices.Equal(got, want) {
		t.Errorf("the forms are %q, want %q", got, want)
	}

	last := s.newForm(t, "Last", "none")
	s.shelveForm(t, s.owner, s.project.ID, last, true, 200, "")
	a.state.RepeatArchivedForm(t, last.ID, 500)
	b, _ = apiHTTP(t, a.base, "GET", s.formPath(s.project.ID, "?archived=true"), "", s.owner, 200, "")
	archived := decoded[[]intakeForm](t, b)
	if len(archived) != 500 || archived[0].Name != "Copy 0001" || archived[498].Name != "Copy 0499" || archived[499].Name != "Last" {
		t.Errorf("the project lists %d archived forms from %s to %s, want 500 without the oldest", len(archived), archived[0].Name, archived[len(archived)-1].Name)
	}
	// They take no room from a new one.
	s.newForm(t, "New", "none")
}
