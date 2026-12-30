package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"grindstone/tests/support"
)

// intakeRequest is a request as one reader sees it.
type intakeRequest struct {
	ID, ProjectID, Title, Attachments string
	Form                              struct{ ID, Name string }
	Destination                       *intakeDestination
	SubmittedBy                       *person
	IsAnonymous                       bool
	SubmittedAt                       *time.Time
	Status                            struct{ ID, Kind, Name, Color string }
	UpdatedAt                         time.Time
	SnoozedUntil                      *time.Time
	DuplicateOf                       *struct {
		Request *struct{ ID, ProjectID, Title string }
		Item    *struct{ ID, Key, Title string }
	}
	WorkItem     *struct{ ID, Key, Title string }
	NextStatuses []string
	CanReply     bool
	Answers      []struct {
		QuestionID, Type, Label string
		FieldID                 *string
		Config                  questionConfig
		Value                   json.RawMessage
		// Nil for whoever does not decide about the request.
		CanViewField, CanEditField *bool
	}
}

// String describes q in one line, as "Title through Form to List by Person".
func (q intakeRequest) String() string {
	text := q.Title + " through " + q.Form.Name
	if q.Destination != nil {
		text += " to " + q.Destination.Name
	}
	if q.SubmittedBy != nil {
		text += " by " + q.SubmittedBy.Name
	}
	if q.SubmittedAt == nil {
		text += " unsubmitted"
	}
	return text
}

// answered describes the answers in order, as "Label value".
func (q intakeRequest) answered() []string {
	lines := []string{}
	for _, answer := range q.Answers {
		lines = append(lines, answer.Label+" "+string(answer.Value))
	}
	return lines
}

// sendKeyedRequest asks for a request through the form with a key. members are further JSON members.
func (s workplace) sendKeyedRequest(t *testing.T, token string, f intakeForm, key, title, members string, status int, code string) (intakeRequest, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.formPath(s.project.ID, "/"+f.ID+"/requests"), strings.TrimSuffix(`{"requestKey":"`+key+`","title":"`+title+`",`+members, ",")+"}", token, status, code)
	return decoded[intakeRequest](t, b), b
}

// sendRequest is sendKeyedRequest with a key of its own.
func (s workplace) sendRequest(t *testing.T, token string, f intakeForm, title, members string, status int, code string) (intakeRequest, []byte) {
	t.Helper()
	return s.sendKeyedRequest(t, token, f, uuid.NewString(), title, members, status, code)
}

// answering writes the answers to questions of f as a JSON member, in pairs of a label and a value.
func answering(t *testing.T, f intakeForm, pairs ...string) string {
	t.Helper()
	var entries []string
	for i := 0; i < len(pairs); i += 2 {
		at := slices.IndexFunc(f.Questions, func(q intakeQuestion) bool { return q.Label == pairs[i] })
		if at < 0 {
			t.Fatalf("%s does not ask %s", f.Name, pairs[i])
		}
		entries = append(entries, `"`+f.Questions[at].ID+`":`+pairs[i+1])
	}
	return `"answers":{` + strings.Join(entries, ",") + `}`
}

func (s team) requestPath(id, rest string) string { return s.path("intake-requests/" + id + rest) }

// readRequest reads a request as the owner of token.
func (s team) readRequest(t *testing.T, token, id string, status int, code string) intakeRequest {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.requestPath(id, ""), "", token, status, code)
	return decoded[intakeRequest](t, b)
}

// handOver submits a request that waited for its files.
func (s team) handOver(t *testing.T, token, id string, status int, code string) intakeRequest {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.requestPath(id, "/submit"), "", token, status, code)
	return decoded[intakeRequest](t, b)
}

// requireQueue requires the requests that the owner of token finds in the project, the newest first
// and as String writes them, and how many there are.
func (s workplace) requireQueue(t *testing.T, token, query string, total int, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+s.project.ID+"/intake-requests"+query), "", token, 200, "")
	page := decoded[struct {
		Items []intakeRequest
		Total int
	}](t, b)
	got := []string{}
	for _, q := range page.Items {
		got = append(got, q.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) || page.Total != total {
		t.Errorf("the queue has %d requests with\n%s\nwant %d with\n%s", page.Total, strings.Join(got, "\n"), total, strings.Join(want, "\n"))
	}
}

// sendIntakeFile has the owner of token add a text file to a request.
func (s team) sendIntakeFile(t *testing.T, token, requestID, name, body string) attachment {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.requestPath(requestID, "/attachments"), attachmentBody(name, "text/plain", len(body)), token, 201, "")
	u := decoded[upload](t, b)
	u.send(t, body)
	b, _ = apiHTTP(t, s.base, "POST", s.requestPath(requestID, "/attachments/"+u.ID+"/confirmation"), "", token, 200, "")
	return decoded[attachment](t, b)
}

func (s team) intakeFiles(t *testing.T, token, requestID string) attachments {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.requestPath(requestID, "/attachments"), "", token, 200, "")
	return decoded[attachments](t, b)
}

// testBugReport takes one report through two forms with different destinations and edits everything
// around it afterwards.
func testBugReport(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-bugs", "BUG")
	p := s.project.ID
	bugs := s.team.list(t, s.project, "Bugs", "")
	severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}`)
	s.enable(t, "lists/"+bugs.ID, activation(severity, true, false, ""))
	high, low := severity.Config.Options[0].ID, severity.Config.Options[1].ID
	report, _ := s.addForm(t, s.owner, p, "Bug report", bugs.ID, `"attachments":"optional",`+asking(
		`{"type":"long_text","label":"Steps","isRequired":true}`,
		`{"fieldId":"`+severity.ID+`","label":"Severity","defaultValue":"`+low+`"}`,
		`{"type":"number","label":"Attempts","defaultValue":"1"}`,
		`{"type":"date","label":"Since"}`,
		`{"type":"text","label":"Browser","defaultValue":"Firefox"}`), 201, "")
	ideas := s.newForm(t, "Ideas", "none")
	ada, member := s.member(t, "intake-ada", s.roles(t)["Member"])
	seen := a.audited(t)

	first, b := s.sendRequest(t, member, report, " Broken sign-in ", answering(t, report, "Steps", `"Open the page"`, "Severity", `"`+high+`"`, "Attempts", `"2.50"`, "Browser", "null"), 201, "")
	want := []string{`Steps "Open the page"`, `Severity "` + high + `"`, `Attempts "2.5"`, "Since null", "Browser null"}
	if first.String() != "Broken sign-in through Bug report to Bugs by intake-ada" || first.SubmittedBy.ID != ada || *first.Destination.ID != bugs.ID || first.ProjectID != p || !slices.Equal(first.answered(), want) {
		t.Errorf("submitted %s, want what the member answered: %q", b, want)
	}
	second, _ := s.sendRequest(t, member, report, "Slow", answering(t, report, "Steps", `"Wait"`), 201, "")
	if got, want := second.answered(), []string{`Steps "Wait"`, `Severity "` + low + `"`, `Attempts "1"`, "Since null", `Browser "Firefox"`}; !slices.Equal(got, want) {
		t.Errorf("the answers are %q, want the defaults %q", got, want)
	}
	s.sendRequest(t, s.owner, ideas, "Dark mode", "", 201, "")
	s.requireQueue(t, s.owner, "", 3, "Dark mode through Ideas to List by intake-bugs", "Slow through Bug report to Bugs by intake-ada", "Broken sign-in through Bug report to Bugs by intake-ada")
	s.requireQueue(t, s.owner, "?formId="+strings.ToUpper(report.ID)+"&limit=1&page=2", 2, "Broken sign-in through Bug report to Bugs by intake-ada")
	s.requireQueue(t, member, "?mine=true", 2, "Slow through Bug report to Bugs by intake-ada", "Broken sign-in through Bug report to Bugs by intake-ada")
	s.requireQueue(t, s.owner, "?mine=true&formId="+report.ID, 0)
	// Nothing of it is work yet.
	if got := s.foundItems(t, s.owner, ""); len(got) != 0 {
		t.Errorf("the workspace has the work items %+v, want none", got)
	}
	requireAudit(t, a, seen, "intake_request.create",
		"success "+s.w.ID+` {"form_id": "`+report.ID+`", "project_id": "`+p+`", "request_id": "`+first.ID+`", "with_attachments": false}`,
		"success "+s.w.ID+` {"form_id": "`+report.ID+`", "project_id": "`+p+`", "request_id": "`+second.ID+`", "with_attachments": false}`,
		"success "+s.w.ID+` {"form_id": "`+ideas.ID+`", "project_id": "`+p+`", "request_id": "`+s.queued(t, "Dark mode").ID+`", "with_attachments": false}`)

	// The original stays whatever happens to the form, its questions, its field and its list.
	s.redefine(t, s.owner, severity, `"config":{"options":[{"id":"`+high+`","name":"Critical","color":"#ff0000"}]}`, 200, "")
	report, _ = s.reviseForm(t, s.owner, p, report, `"name":"Defects","listId":"`+s.list.ID+`",`+asking(`{"type":"text","label":"Anything"}`), 200, "")
	s.shelveForm(t, s.owner, p, report, true, 200, "")
	got := s.readRequest(t, s.owner, first.ID, 200, "")
	if got.String() != "Broken sign-in through Bug report to Bugs by intake-ada" || !slices.Equal(got.answered(), want) || got.Answers[1].Config.Options[0].Name != "High" || len(got.Answers[1].Config.Options) != 2 {
		t.Errorf("the request is %+v, want the original", got)
	}
}

// queued returns the request with the title from the queue.
func (s workplace) queued(t *testing.T, title string) intakeRequest {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+s.project.ID+"/intake-requests?limit=100"), "", s.owner, 200, "")
	for _, q := range decoded[struct{ Items []intakeRequest }](t, b).Items {
		if q.Title == title {
			return q
		}
	}
	t.Fatalf("the queue lacks %s", title)
	return intakeRequest{}
}

func testRefusedIntakeRequests(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-answers", "ANSWER")
	f := s.newForm(t, "Report", "none", `{"type":"text","label":"What","isRequired":true}`, `{"type":"number","label":"Count","isRequired":true,"defaultValue":"1"}`,
		`{"type":"select","label":"Which","config":{"options":[{"name":"One","color":"#ff0000"}]}}`)
	other := s.newForm(t, "Other", "none", `{"type":"text","label":"Else"}`)
	what, count, which := "answers."+f.Questions[0].ID, "answers."+f.Questions[1].ID, "answers."+f.Questions[2].ID
	unknown := "answers." + other.Questions[0].ID
	for _, c := range []struct {
		name, members string
		fields        []string
	}{
		{"no answers", "", []string{what}},
		{"a blank answer", answering(t, f, "What", `"  "`), []string{what}},
		{"no answer instead of a default", answering(t, f, "What", `"Yes"`, "Count", "null"), []string{count}},
		{"answers of another type", answering(t, f, "What", "true", "Count", `"many"`, "Which", `"One"`), []string{what, count, which}},
		{"the question of another form", `"answers":{"` + f.Questions[0].ID + `":"Yes","` + other.Questions[0].ID + `":"Yes"}`, []string{unknown}},
		{"files for a form without", answering(t, f, "What", `"Yes"`) + `,"withAttachments":true`, []string{"withAttachments"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.sendRequest(t, s.owner, f, "Refused", c.members, 400, "VALIDATION_FAILED")
			slices.Sort(c.fields)
			requireFields(t, b, c.fields...)
		})
	}
	_, b := s.sendRequest(t, s.owner, f, " ", answering(t, f, "What", `"Yes"`), 400, "VALIDATION_FAILED")
	requireField(t, b, "title")
	closed := s.shelveForm(t, s.owner, s.project.ID, f, true, 200, "")
	s.sendRequest(t, s.owner, closed, "Refused", answering(t, f, "What", `"Yes"`), 409, "INTAKE_FORM_ARCHIVED")
	s.requireQueue(t, s.owner, "", 0)
	s.sendRequest(t, s.owner, other, "Taken", "", 201, "")
	s.archive(t, s.owner, s.readProject(t, s.project.ID), true, 200, "")
	s.sendRequest(t, s.owner, other, "Refused", "", 409, "PROJECT_ARCHIVED")
	s.requireQueue(t, s.owner, "", 1, "Taken through Other to List by intake-answers")
}

func testIntakeRequestAuthority(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-reading", "READ")
	secret := s.folder(t, s.project, "Secret", "")
	inSecret := s.team.list(t, s.project, "Hidden", secret.ID)
	s.restrict(t, s.owner, secret, true, 200, "")
	f, _ := s.addForm(t, s.owner, s.project.ID, "Quiet", inSecret.ID, "", 201, "")
	elsewhere := a.newTeam(t, "intake-reading-elsewhere")
	queue := s.path("projects/" + s.project.ID + "/intake-requests")

	ada, member := s.member(t, "reading-ada", s.roles(t)["Member"])
	_, other := s.member(t, "reading-bob", s.roles(t)["Member"])
	_, guest := s.member(t, "reading-guest", s.roles(t)["Guest"])
	viewerID, viewer := s.member(t, "reading-viewer")
	s.assign(t, s.project.ID, viewerID, s.role(t, "Reviewer", all("folder.view", "intake.view")...))
	q, _ := s.sendRequest(t, member, f, "Private", "", 201, "")
	if q.Destination != nil {
		t.Errorf("the author reads the destination %+v, which they do not reach", q.Destination)
	}
	for _, c := range []struct {
		name, token  string
		send, review int
		one          int
	}{{"another submitter", other, 201, 403, 404}, {"a guest", guest, 403, 403, 404}, {"a reviewer", viewer, 403, 200, 200}, {"another workspace", elsewhere.owner, 404, 404, 404},
		{"an administrator", a.token, 403, 403, 403}, {"nobody", "", 401, 401, 401}} {
		t.Run(c.name, func(t *testing.T) {
			s.sendRequest(t, c.token, f, "Extra", "", c.send, "")
			apiHTTP(t, a.base, "GET", queue, "", c.token, c.review, "")
			s.readRequest(t, c.token, q.ID, c.one, "")
			apiHTTP(t, a.base, "GET", s.requestPath(q.ID, "/attachments"), "", c.token, c.one, "")
			if c.token != "" && c.one != 403 {
				s.handOver(t, c.token, q.ID, 404, "NOT_FOUND")
			}
		})
	}
	s.requireQueue(t, viewer, "", 2, "Extra through Quiet by reading-bob", "Private through Quiet by reading-ada")
	s.requireQueue(t, s.owner, "", 2, "Extra through Quiet to Hidden by reading-bob", "Private through Quiet to Hidden by reading-ada")
	s.requireQueue(t, guest, "?mine=true", 0)

	// The author reads their request also after they lost every right in the project.
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	s.sendRequest(t, member, f, "Refused", "", 404, "NOT_FOUND")
	s.requireQueue(t, member, "?mine=true", 1, "Private through Quiet by reading-ada")
	s.readRequest(t, member, q.ID, 200, "")
}

// testRepeatedIntakeRequests sends one request several times.
func testRepeatedIntakeRequests(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-retries", "RETRY")
	f := s.newForm(t, "Report", "none", `{"type":"text","label":"What","isRequired":true}`)
	key, body := uuid.NewString(), answering(t, f, "What", `"Yes"`)
	ids := make([]string, 4)
	var sending sync.WaitGroup
	for i := range ids {
		sending.Go(func() {
			status, b, err := sendHTTP(t.Context(), a.base, "POST", s.formPath(s.project.ID, "/"+f.ID+"/requests"), fmt.Sprintf(`{"requestKey":%q,"title":"Once",%s}`, key, body), s.owner)
			var q intakeRequest
			if err != nil || status != 201 || json.Unmarshal(b, &q) != nil {
				t.Errorf("a copy = %d %s %v, want 201", status, b, err)
			}
			ids[i] = q.ID
		})
	}
	sending.Wait()
	if slices.Sort(ids); ids[0] == "" || ids[0] != ids[3] {
		t.Errorf("the copies made %q, want one request", ids)
	}
	// It does not matter what the retry says, and whether the form still takes requests.
	s.shelveForm(t, s.owner, s.project.ID, f, true, 200, "")
	if got, _ := s.sendKeyedRequest(t, s.owner, f, strings.ToUpper(key), "Twice", "", 201, ""); got.ID != ids[0] || got.Title != "Once" {
		t.Errorf("the retry answers %+v, want the first request", got)
	}
	s.requireQueue(t, s.owner, "", 1, "Once through Report to List by intake-retries")
	// The key is that of one person.
	s.shelveForm(t, s.owner, s.project.ID, s.readForm(t, s.owner, s.project.ID, f.ID, 200, ""), false, 200, "")
	_, member := s.member(t, "intake-retrying", s.roles(t)["Member"])
	if got, _ := s.sendKeyedRequest(t, member, f, key, "Another", body, 201, ""); got.ID == ids[0] {
		t.Error("somebody else received the request")
	}
}

// testIntakeFiles submits requests with files.
func testIntakeFiles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-files", "FILES")
	f := s.newForm(t, "Report", "required")
	_, member := s.member(t, "files-ada", s.roles(t)["Member"])
	_, other := s.member(t, "files-bob", s.roles(t)["Admin"])
	seen := a.audited(t)
	s.sendRequest(t, member, f, "Refused", "", 409, "INTAKE_ATTACHMENT_REQUIRED")
	q, _ := s.sendRequest(t, member, f, "Crash", `"withAttachments":true`, 201, "")
	if q.SubmittedAt != nil {
		t.Errorf("the request is submitted at %s, want it to wait for its files", q.SubmittedAt)
	}
	// Until then only its author knows it.
	s.requireQueue(t, s.owner, "", 0)
	s.requireQueue(t, member, "?mine=true", 0)
	s.readRequest(t, other, q.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments"), attachmentBody("other.txt", "text/plain", 5), other, 404, "NOT_FOUND")
	s.handOver(t, other, q.ID, 404, "NOT_FOUND")
	s.handOver(t, member, q.ID, 409, "INTAKE_ATTACHMENT_REQUIRED")
	// An upload without a confirmation is no file yet.
	b, _ := apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments"), attachmentBody("pending.txt", "text/plain", 5), member, 201, "")
	pending := decoded[upload](t, b)
	s.handOver(t, member, q.ID, 409, "INTAKE_ATTACHMENT_REQUIRED")
	apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments/"+pending.ID+"/upload-link"), "", member, 200, "")
	pending.send(t, "later")
	file := s.sendIntakeFile(t, member, q.ID, "crash.log", "trace")
	if !s.intakeFiles(t, member, q.ID).CanAdd {
		t.Error("the author cannot add another file")
	}
	if got := s.handOver(t, member, q.ID, 200, ""); got.SubmittedAt == nil || got.ID != q.ID {
		t.Errorf("handed over %+v, want it submitted", got)
	}
	at := *s.handOver(t, member, q.ID, 200, "").SubmittedAt
	if again := *s.handOver(t, member, q.ID, 200, "").SubmittedAt; !again.Equal(at) {
		t.Errorf("a retry moves the submission from %s to %s", at, again)
	}

	// Now the files are as final as the answers.
	s.requireQueue(t, s.owner, "", 1, "Crash through Report to List by files-ada")
	apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments"), attachmentBody("late.txt", "text/plain", 5), member, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments/"+pending.ID+"/confirmation"), "", member, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "DELETE", s.requestPath(q.ID, "/attachments/"+file.ID), "", member, 409, "ATTACHMENT_COMPLETE")
	apiHTTP(t, a.base, "DELETE", s.requestPath(q.ID, "/attachments/"+pending.ID), "", member, 204, "")
	for _, token := range []string{member, s.owner} {
		got := s.intakeFiles(t, token, q.ID)
		if len(got.Items) != 1 || got.Items[0].Name != "crash.log" || got.Items[0].CreatedBy.Name != "files-ada" || got.CanAdd {
			t.Errorf("the files are %+v, want the one of the author and no more", got)
		}
		b, _ := apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments/"+file.ID+"/download-link"), "", token, 200, "")
		if res, body := decoded[download](t, b).get(t); res.StatusCode != 200 || body != "trace" {
			t.Errorf("the download = %d %q, want the file", res.StatusCode, body)
		}
	}
	_, bob := s.member(t, "files-stranger", s.roles(t)["Member"])
	apiHTTP(t, a.base, "POST", s.requestPath(q.ID, "/attachments/"+file.ID+"/download-link"), "", bob, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("work-items/"+q.ID+"/attachments/"+file.ID+"/download-link"), "", s.owner, 404, "NOT_FOUND")
	requireAudit(t, a, seen, "intake_request.submit",
		"failure NOT_FOUND "+s.w.ID+` {"request_id": "`+q.ID+`"}`,
		"failure INTAKE_ATTACHMENT_REQUIRED "+s.w.ID+` {"form_id": "`+f.ID+`", "project_id": "`+s.project.ID+`", "request_id": "`+q.ID+`"}`,
		"failure INTAKE_ATTACHMENT_REQUIRED "+s.w.ID+` {"form_id": "`+f.ID+`", "project_id": "`+s.project.ID+`", "request_id": "`+q.ID+`"}`,
		"success "+s.w.ID+` {"form_id": "`+f.ID+`", "project_id": "`+s.project.ID+`", "request_id": "`+q.ID+`"}`)

	// What the form asked at the start counts, but it has to be open at the end.
	waiting, _ := s.sendRequest(t, member, f, "Waiting", `"withAttachments":true`, 201, "")
	s.shelveForm(t, s.owner, s.project.ID, f, true, 200, "")
	s.sendIntakeFile(t, member, waiting.ID, "one.txt", "one")
	s.handOver(t, member, waiting.ID, 409, "INTAKE_FORM_ARCHIVED")
	s.requireQueue(t, s.owner, "", 1, "Crash through Report to List by files-ada")
}

// testAbandonedIntakeRequests leaves a request without its submission for a day.
func testAbandonedIntakeRequests(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "intake-abandoned", "LEFT")
	f := s.newForm(t, "Report", "optional")
	kept, _ := s.sendRequest(t, s.owner, f, "Kept", `"withAttachments":true`, 201, "")
	s.sendIntakeFile(t, s.owner, kept.ID, "kept.txt", "kept")
	s.handOver(t, s.owner, kept.ID, 200, "")
	recent, _ := s.sendRequest(t, s.owner, f, "Recent", `"withAttachments":true`, 201, "")
	left, _ := s.sendRequest(t, s.owner, f, "Left", `"withAttachments":true`, 201, "")
	s.sendIntakeFile(t, s.owner, left.ID, "left.txt", "left behind")
	a.state.BackdateIntakeRequest(t, kept.ID, 48*time.Hour)
	a.state.BackdateIntakeRequest(t, recent.ID, 23*time.Hour)
	a.state.BackdateIntakeRequest(t, left.ID, 24*time.Hour+time.Minute)
	support.Poll(t, reclaimLimit, "the removal of the file", func() bool { return slices.Equal(a.state.StoredFiles(t, s.w.ID), []string{"4 complete"}) })
	support.Poll(t, reclaimLimit, "the removal of the bytes", func() bool { return len(storedKeys(t, store, s.w.ID)) == 1 })
	s.readRequest(t, s.owner, left.ID, 404, "NOT_FOUND")
	s.readRequest(t, s.owner, recent.ID, 200, "")
	s.readRequest(t, s.owner, kept.ID, 200, "")
}

// testTrashedIntake deletes the destination of a form, and then the project.
func testTrashedIntake(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-trash", "TRASH")
	p := s.project.ID
	folder := s.folder(t, s.project, "Folder", "")
	inFolder := s.team.list(t, s.project, "Nested", folder.ID)
	f, _ := s.addForm(t, s.owner, p, "Report", s.list.ID, `"attachments":"optional"`, 201, "")
	nested, _ := s.addForm(t, s.owner, p, "Nested", inFolder.ID, "", 201, "")
	q, _ := s.sendRequest(t, s.owner, f, "Early", "", 201, "")
	waiting, _ := s.sendRequest(t, s.owner, f, "Waiting", `"withAttachments":true`, 201, "")
	file := s.sendIntakeFile(t, s.owner, waiting.ID, "one.txt", "one")
	s.sendRequest(t, s.owner, nested, "Deep", "", 201, "")

	deletion := s.discard(t, s.owner, "list", s.list.ID)
	s.requireForms(t, s.owner, p, "", "Nested to Nested", "Report closed")
	_, member := s.member(t, "intake-trash-member", s.roles(t)["Member"])
	s.requireForms(t, member, p, "", "Nested to Nested")
	s.sendRequest(t, s.owner, f, "Refused", "", 409, "INTAKE_DESTINATION_UNAVAILABLE")
	s.handOver(t, s.owner, waiting.ID, 409, "INTAKE_DESTINATION_UNAVAILABLE")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.handOver(t, s.owner, waiting.ID, 200, "")
	s.purge(t, s.owner, s.discard(t, s.owner, "list", s.list.ID), 204, "")
	s.purge(t, s.owner, s.discard(t, s.owner, "folder", folder.ID), 204, "")
	// The requests outlive the lists, and whoever reached the project itself still knows the name.
	s.requireForms(t, s.owner, p, "", "Nested closed", "Report closed")
	s.requireQueue(t, s.owner, "", 3, "Waiting through Report to List by intake-trash", "Deep through Nested by intake-trash", "Early through Report to List by intake-trash")
	if got := s.readRequest(t, s.owner, q.ID, 200, ""); got.Destination == nil || got.Destination.ID != nil {
		t.Errorf("the destination is %+v, want its name alone", got.Destination)
	}
	bugs := s.team.list(t, s.project, "Bugs", "")
	s.reviseForm(t, s.owner, p, s.readForm(t, s.owner, p, f.ID, 200, ""), `"listId":"`+bugs.ID+`"`, 200, "")
	s.requireForms(t, member, p, "", "Report to Bugs")

	gone := s.discard(t, s.owner, "project", p)
	s.readForm(t, s.owner, p, f.ID, 404, "NOT_FOUND")
	s.readRequest(t, s.owner, q.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("projects/"+p+"/intake-requests"), "", s.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.requestPath(waiting.ID, "/attachments/"+file.ID+"/download-link"), "", s.owner, 404, "NOT_FOUND")
	s.restore(t, s.owner, gone, "", 204, "")
	s.readRequest(t, s.owner, q.ID, 200, "")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", p), 204, "")
	s.readRequest(t, s.owner, q.ID, 404, "NOT_FOUND")
	support.Poll(t, reclaimLimit, "the removal of the file", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 0 })
}

func testIntakeOfDeletedAccount(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-leaving", "LEAVE")
	f := s.newForm(t, "Report", "optional")
	id, member := s.member(t, "intake-leaver", s.roles(t)["Member"])
	q, _ := s.sendRequest(t, member, f, "Last words", `"withAttachments":true`, 201, "")
	s.sendIntakeFile(t, member, q.ID, "will.txt", "all of it")
	s.handOver(t, member, q.ID, 200, "")
	apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "")
	s.requireQueue(t, s.owner, "", 1, "Last words through Report to List")
	if got := s.intakeFiles(t, s.owner, q.ID); len(got.Items) != 1 || got.Items[0].CreatedBy != nil {
		t.Errorf("the files are %+v, want one without its creator", got)
	}
}

// testIntakeInOpenViews follows a workspace while somebody makes a request with a file. Only the
// submission is news to others.
func testIntakeInOpenViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "intake-watching", "WATCH")
	item := s.newItem(t, s.list.ID, "Ship", "")
	f := s.newForm(t, "Report", "optional")
	w := watch(t, a.base, s.owner, s.w.ID)
	q, _ := s.sendRequest(t, s.owner, f, "Files", `"withAttachments":true`, 201, "")
	s.sendIntakeFile(t, s.owner, q.ID, "one.txt", "one")
	w.expectNoneBefore(t, s, item)
	s.handOver(t, s.owner, q.ID, 200, "")
	w.expectRefresh(t, s.team)
	s.sendRequest(t, s.owner, f, "None", "", 201, "")
	w.expectRefresh(t, s.team)
}

func testIntakeWithoutStorage(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"STORAGE_ACCESS_KEY=", "STORAGE_SECRET_KEY="}, generousLimits...)...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "intake-storeless", "STORE")
	f := s.newForm(t, "Report", "optional")
	s.sendRequest(t, s.owner, f, "Files", `"withAttachments":true`, 503, "SERVICE_UNAVAILABLE")
	s.sendRequest(t, s.owner, f, "Words", "", 201, "")
	s.requireQueue(t, s.owner, "", 1, "Words through Report to List by intake-storeless")
}
