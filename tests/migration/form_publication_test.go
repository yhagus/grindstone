package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"grindstone/tests/support"
)

// publicForm is a form as somebody without an account sees it.
type publicForm struct {
	Name, Description, Attachments string
	Questions                      []struct {
		ID, Type, Label, Help string
		IsRequired            bool
		Options               []struct{ ID, Name, Color string }
	}
	FileLimits *struct {
		MaxFiles, MaxFileBytes int
		AllowedTypes           []string
	}
}

// receipt is all that they learn about their request.
type receipt struct {
	IsSubmitted bool
	DraftToken  string
}

const publicRefusal = `{"statusCode":404,"errorCode":"NOT_FOUND","message":"Not found"}`

// callPublicForm asks for one of the operations on a published form. members are those of the body besides the token.
func callPublicForm(t *testing.T, base, operation, link, members string, status int, code string) []byte {
	t.Helper()
	res, b := askPublic(t, base, "intake-forms/"+operation, strings.TrimSuffix(`{"token":"`+link+`",`+members, ",")+"}")
	expect(t, res, b, status, code)
	if status == 404 && !sameJSON(t, b, publicRefusal) {
		t.Errorf("%s answers %s, want the refusal that tells nothing", operation, b)
	}
	return b
}

func readPublicForm(t *testing.T, base, link string) (publicForm, []byte) {
	t.Helper()
	b := callPublicForm(t, base, "read", link, "", 200, "")
	return decoded[publicForm](t, b), b
}

// sendPublicForm sends a request with a key. members are further JSON members.
func sendPublicForm(t *testing.T, base, link, key, title, members string, status int, code string) receipt {
	t.Helper()
	return decoded[receipt](t, callPublicForm(t, base, "submit", link, strings.TrimSuffix(`"requestKey":"`+key+`","title":"`+title+`",`+members, ","), status, code))
}

// requireNoForm requires that every operation on the link answers like one with a token that nobody issued.
func requireNoForm(t *testing.T, base, link string) {
	t.Helper()
	callPublicForm(t, base, "read", link, "", 404, "NOT_FOUND")
	sendPublicForm(t, base, link, uuid.NewString(), "Too late", "", 404, "NOT_FOUND")
	callPublicForm(t, base, "create-upload", link, `"draftToken":"x",`+strings.Trim(attachmentBody("a.txt", "text/plain", 1), "{}"), 404, "NOT_FOUND")
	callPublicForm(t, base, "confirm-upload", link, `"draftToken":"x","id":"`+unknownID+`"`, 404, "NOT_FOUND")
	callPublicForm(t, base, "finish", link, `"draftToken":"x","requestKey":"`+uuid.NewString()+`"`, 404, "NOT_FOUND")
}

// publishForm publishes a form as the owner of token and returns the token of the link.
func (s workplace) publishForm(t *testing.T, token string, f intakeForm, status int, code string) string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.formPath(s.project.ID, "/"+f.ID+"/publish"), "", token, status, code)
	return decoded[struct{ Publication publication }](t, b).Publication.Token
}

func (s workplace) withdrawForm(t *testing.T, token string, f intakeForm, status int, code string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.formPath(s.project.ID, "/"+f.ID+"/withdraw"), "", token, status, code)
	if got := decoded[struct{ Publication publication }](t, b).Publication; got.IsPublished || got.IsOpen || got.Token != "" {
		t.Errorf("a withdrawn form is %q", got)
	}
}

// requireFormPublication compares what the owner of token learns about the audience of a form.
func (s workplace) requireFormPublication(t *testing.T, token string, f intakeForm, want string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.formPath(s.project.ID, "/"+f.ID), "", token, 200, "")
	if got := decoded[struct{ Publication publication }](t, b).Publication.String(); got != want {
		t.Errorf("the publication of %s is %q, want %q", f.Name, got, want)
	}
}

// requireFormPublications is requirePublicationHistory for a form.
func (s workplace) requireFormPublications(t *testing.T, token string, f intakeForm, want ...string) {
	t.Helper()
	s.requirePublicationHistory(t, token, "projects/"+s.project.ID+"/intake-forms/"+f.ID, want...)
}

// testFormPublications opens intake forms to people without an account, on a server of its own, and leaves public sharing off.
func testFormPublications(t *testing.T) {
	store := startStorage(t)
	addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug", "STORAGE_CLEANUP_INTERVAL=1s", "STORAGE_WORKSPACE_QUOTA_MB=1"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	var secrets, links []string
	t.Run("both gates", func(t *testing.T) { secrets = testFormGates(t, a) })
	t.Run("what a form shows", func(t *testing.T) { testPublicFormContent(t, a) })
	t.Run("answers", func(t *testing.T) { testAnonymousAnswers(t, a) })
	t.Run("retries", func(t *testing.T) { testRepeatedAnonymousRequests(t, a) })
	t.Run("files", func(t *testing.T) {
		tokens, link := testAnonymousFiles(t, a)
		secrets, links = append(secrets, tokens...), append(links, link)
	})
	t.Run("room for files", func(t *testing.T) { testAnonymousStorage(t, a) })
	t.Run("abandoned requests", func(t *testing.T) { testAbandonedAnonymousRequests(t, a, store) })
	t.Run("rights", func(t *testing.T) { testFormPublishingRights(t, a) })
	t.Run("edits", func(t *testing.T) { testPublishedFormEdits(t, a) })
	t.Run("fields behind questions", func(t *testing.T) { testPublishedFormFields(t, a) })
	t.Run("lifecycle", func(t *testing.T) { testPublishedFormLifecycle(t, a) })
	t.Run("review", func(t *testing.T) { testAnonymousReview(t, a) })
	t.Run("found titles", func(t *testing.T) { testFoundRequests(t, a) })
	t.Run("open views", func(t *testing.T) { testPublishedFormInOpenViews(t, a) })
	a.allowPublic(t, false, 0)

	logs := stop()
	requireNoLinks(t, logs, store, links)
	for _, secret := range secrets {
		if secret == "" || strings.Contains(logs, secret) {
			t.Error("the log has a token of somebody without an account")
		}
	}
	t.Run("limits", testPublicFormLimits)
	t.Run("without object storage", testPublicFormsWithoutStorage)
}

// testFormGates returns the tokens that it got.
func testFormGates(t *testing.T, a identityAdmin) []string {
	s := a.newWorkplace(t, "form-gates", "GATES")
	f, other := s.newForm(t, "Bug report", "none"), s.newForm(t, "Ideas", "none")
	s.requireFormPublication(t, s.owner, f, "may-publish")
	s.publishForm(t, s.owner, f, 409, "PUBLIC_SHARING_DISABLED")

	// The switch alone publishes nothing.
	a.allowPublic(t, true, 0)
	s.requireFormPublication(t, s.owner, f, "sharing may-publish")
	s.requireFormPublications(t, s.owner, f)
	for _, link := range []string{"", "a", f.ID, strings.Repeat("A", 43), `\u0000`} {
		requireNoForm(t, a.base, link)
	}

	seen := a.audited(t)
	link := s.publishForm(t, s.owner, f, 200, "")
	if again := s.publishForm(t, s.owner, f, 200, ""); again != link {
		t.Error("publishing a form twice changes its link")
	}
	s.requireFormPublication(t, s.owner, f, "sharing published open may-publish may-withdraw token dated by form-gates")
	s.requireFormPublication(t, s.owner, other, "sharing may-publish")
	a.allowPublic(t, true, 1)
	sent := func(key, title string, status int, code string) {
		t.Helper()
		if got := sendPublicForm(t, a.base, link, key, title, "", status, code); got.IsSubmitted != (status == 200) || got.DraftToken != "" {
			t.Errorf("%s gets the receipt %+v", title, got)
		}
	}
	key := uuid.NewString()
	sent(key, "Broken", 200, "")
	sent(key, "Broken", 200, "")
	s.requireQueue(t, s.owner, "", 1, "Broken through Bug report to List")

	// A page that was read while the link worked is stale once either gate is shut.
	readPublicForm(t, a.base, link)
	a.allowPublic(t, false, 1)
	requireNoForm(t, a.base, link)
	// Not even a repetition says that something was there.
	sent(key, "Broken", 404, "NOT_FOUND")
	s.requireFormPublication(t, s.owner, f, "published may-publish may-withdraw token dated by form-gates")
	// Members go on without public sharing.
	_, member := s.member(t, "gates-member", s.roles(t)["Member"])
	s.sendRequest(t, member, f, "Signed in", "", 201, "")
	a.allowPublic(t, true, 1)
	sent(uuid.NewString(), "Open again", 200, "")

	readPublicForm(t, a.base, link)
	s.withdrawForm(t, s.owner, f, 200, "")
	s.withdrawForm(t, s.owner, f, 200, "")
	requireNoForm(t, a.base, link)
	sent(key, "Broken", 404, "NOT_FOUND")
	second := s.publishForm(t, s.owner, f, 200, "")
	if second == link {
		t.Error("a new publication has the former link")
	}
	requireNoForm(t, a.base, link)
	if got, _ := readPublicForm(t, a.base, second); got.Name != "Bug report" {
		t.Errorf("the new link leads to %q, want Bug report", got.Name)
	}
	s.requireQueue(t, s.owner, "", 3, "Open again through Bug report to List", "Signed in through Bug report to List by gates-member", "Broken through Bug report to List")
	s.requireFormPublications(t, member, f, "published by form-gates", "withdrawn by form-gates", "published by form-gates")
	details := func(id string) string { return `{"form_id": "` + id + `", "project_id": "` + s.project.ID + `"}` }
	requireAudit(t, a, seen, "intake_form.publish", "success "+s.w.ID+" "+details(f.ID), "success "+s.w.ID+" "+details(f.ID), "success "+s.w.ID+" "+details(f.ID))
	requireAudit(t, a, seen, "intake_form.withdraw", "success "+s.w.ID+" "+details(f.ID), "success "+s.w.ID+" "+details(f.ID))
	anonymous := 0
	for _, e := range a.state.AuditEvents(t, time.Time{})[seen:] {
		if e.Action == "intake_request.create" && strings.Contains(e.Details, `"anonymous": true`) && e.Actor == "" {
			anonymous++
		}
	}
	if anonymous != 2 {
		t.Errorf("the trail has %d anonymous requests, want 2", anonymous)
	}

	// Nothing of the queue has a public address, whatever the link and the account say.
	for _, operation := range []string{"requests", "attachments", "download-link", "list"} {
		callPublicForm(t, a.base, operation, second, "", 404, "NOT_FOUND")
	}
	for _, path := range []string{s.path("projects/" + s.project.ID + "/intake-requests"), s.formPath(s.project.ID, ""), s.formPath(s.project.ID, "/"+f.ID), s.formPath(s.project.ID, "/"+f.ID+"/publications")} {
		apiHTTP(t, a.base, "GET", path, "", "", 401, "AUTH_UNAUTHENTICATED")
	}
	apiHTTP(t, a.base, "POST", s.formPath(s.project.ID, "/"+f.ID+"/requests"), `{"requestKey":"`+uuid.NewString()+`","title":"No"}`, "", 401, "AUTH_UNAUTHENTICATED")
	s.withdrawForm(t, s.owner, f, 200, "")
	return []string{link, second}
}

// testPublicFormContent reads a form with everything around it that must not show.
func testPublicFormContent(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-content", "CONTENT")
	secret := s.folder(t, s.project, "Secret folder", "")
	hidden := s.team.list(t, s.project, "Hidden list", secret.ID)
	s.restrict(t, s.owner, secret, true, 200, "")
	severity := s.field(t, "internal_severity", "Internal severity", "select", `{"options":[{"name":"High","color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}`)
	budget := s.field(t, "internal_budget", "Internal budget", "currency", `{"currency":"IDR","decimals":0,"min":"1","max":"1000"}`)
	unused := s.field(t, "internal_unused", "Internal unused", "text", "")
	s.enable(t, "lists/"+hidden.ID, activation(severity, true, false, ""), activation(budget, true, false, ""), activation(unused, true, false, ""))
	low := severity.Config.Options[1].ID
	f, _ := s.addForm(t, s.owner, s.project.ID, "Bug report", hidden.ID, `"description":"Tell us","attachments":"optional",`+asking(
		`{"type":"long_text","label":"Steps","help":"One by one","isRequired":true}`,
		`{"fieldId":"`+severity.ID+`","label":"How bad","defaultValue":"`+low+`"}`,
		`{"fieldId":"`+budget.ID+`","label":"Worth"}`,
		`{"fieldId":"`+unused.ID+`","label":"Gone"}`), 201, "")
	s.newForm(t, "Other form", "none")
	// The list goes without the field now, so nobody is asked.
	s.enable(t, "lists/"+hidden.ID, activation(severity, true, false, ""), activation(budget, true, false, ""), activation(unused, false, false, ""))
	s.sendRequest(t, s.owner, f, "Earlier request", answering(t, f, "Steps", `"Private steps"`), 201, "")

	_, b := readPublicForm(t, a.base, s.publishForm(t, s.owner, f, 200, ""))
	want := `{"name":"Bug report","description":"Tell us","attachments":"optional","questions":[
		{"id":"` + f.Questions[0].ID + `","type":"long_text","label":"Steps","help":"One by one","isRequired":true,"options":[],"defaultValue":null},
		{"id":"` + f.Questions[1].ID + `","type":"select","label":"How bad","help":"","isRequired":false,"options":[
			{"id":"` + severity.Config.Options[0].ID + `","name":"High","color":"#ff0000"},{"id":"` + low + `","name":"Low","color":"#00ff00"}],"defaultValue":"` + low + `"},
		{"id":"` + f.Questions[2].ID + `","type":"currency","label":"Worth","help":"","isRequired":false,"options":[],"currency":"IDR","decimals":0,"min":"1","max":"1000","defaultValue":null}],
		"fileLimits":{"maxFiles":10,"maxFileBytes":104857600,"allowedTypes":["image/png","image/jpeg","image/gif","image/webp","image/avif","application/pdf","text/plain","text/csv","text/markdown","application/json","application/zip",
			"application/msword","application/vnd.ms-excel","application/vnd.ms-powerpoint","application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet","application/vnd.openxmlformats-officedocument.presentationml.presentation",
			"application/vnd.oasis.opendocument.text","application/vnd.oasis.opendocument.spreadsheet","application/vnd.oasis.opendocument.presentation","video/mp4","video/webm"]}}`
	if !sameJSON(t, b, want) {
		t.Errorf("the public form is %s, want %s", b, want)
	}
	for _, private := range []string{"nternal", "Hidden list", "Secret folder", "Other form", "Earlier request", "Private steps", "Gone", "form-content", "CONTENT", severity.ID, budget.ID, f.ID, hidden.ID, s.project.ID, s.w.ID} {
		if strings.Contains(string(b), private) {
			t.Errorf("the public form tells %q", private)
		}
	}
	s.withdrawForm(t, s.owner, f, 200, "")
}

func testAnonymousAnswers(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-answers", "REPLIES")
	severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"}]}`)
	s.enable(t, "lists/"+s.list.ID, activation(severity, true, false, ""))
	f := s.newForm(t, "Report", "none", `{"type":"text","label":"What","isRequired":true}`, `{"type":"number","label":"Count","defaultValue":"1"}`, `{"fieldId":"`+severity.ID+`","label":"How bad"}`)
	other := s.newForm(t, "Other", "none", `{"type":"text","label":"Else"}`)
	link := s.publishForm(t, s.owner, f, 200, "")
	what, high := "answers."+f.Questions[0].ID, severity.Config.Options[0].ID
	for _, c := range []struct {
		name, title, members string
		fields               []string
	}{
		{"no answers", "Refused", "", []string{what}},
		{"answers of another type", "Refused", answering(t, f, "What", "true", "How bad", `"High"`), []string{what, "answers." + f.Questions[2].ID}},
		{"the question of another form", "Refused", `"answers":{"` + f.Questions[0].ID + `":"Yes","` + other.Questions[0].ID + `":"Yes"}`, []string{"answers." + other.Questions[0].ID}},
		{"files for a form without", "Refused", answering(t, f, "What", `"Yes"`) + `,"withAttachments":true`, []string{"withAttachments"}},
		{"no title", " ", answering(t, f, "What", `"Yes"`), []string{"title"}},
		{"a title that cannot be stored", `a\u0000b`, answering(t, f, "What", `"Yes"`), []string{"title"}},
		{"an answer that cannot be stored", "Refused", answering(t, f, "What", `"a\u0000b"`), []string{what}},
		{"a long title", strings.Repeat("a", 501), answering(t, f, "What", `"Yes"`), []string{"title"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := callPublicForm(t, a.base, "submit", link, `"requestKey":"`+uuid.NewString()+`","title":"`+c.title+`",`+c.members, 400, "VALIDATION_FAILED")
			slices.Sort(c.fields)
			requireFields(t, b, c.fields...)
		})
	}
	// More than a request can hold does not get as far as the form.
	res, b := askPublic(t, a.base, "intake-forms/submit", `{"token":"`+link+`","requestKey":"`+uuid.NewString()+`","title":"`+strings.Repeat("a", 1<<20)+`"}`)
	expect(t, res, b, 400, "BAD_REQUEST")
	s.requireQueue(t, s.owner, "", 0)

	if got := sendPublicForm(t, a.base, link, uuid.NewString(), " Broken ", answering(t, f, "What", `"All of it"`, "How bad", `"`+high+`"`), 200, ""); !got.IsSubmitted {
		t.Errorf("the receipt is %+v, want it submitted", got)
	}
	q := s.readRequest(t, s.owner, s.queued(t, "Broken").ID, 200, "")
	if want := []string{`What "All of it"`, `Count "1"`, `How bad "` + high + `"`}; !slices.Equal(q.answered(), want) || !q.IsAnonymous || q.SubmittedBy != nil || q.SubmittedAt == nil || q.Status.Kind != "submitted" {
		t.Errorf("the request is %+v, want an anonymous one with the answers %q", q, want)
	}
	if got := s.foundItems(t, s.owner, ""); len(got) != 0 {
		t.Errorf("the workspace has the work items %+v, want none", got)
	}
	s.withdrawForm(t, s.owner, f, 200, "")
}

func testRepeatedAnonymousRequests(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-retries", "AGAIN")
	f, other := s.newForm(t, "Report", "none"), s.newForm(t, "Other", "none")
	link, otherLink := s.publishForm(t, s.owner, f, 200, ""), s.publishForm(t, s.owner, other, 200, "")
	key := uuid.NewString()
	var sending sync.WaitGroup
	for range 4 {
		sending.Go(func() {
			status, b, err := sendHTTP(t.Context(), a.base, "POST", "public/intake-forms/submit", fmt.Sprintf(`{"token":%q,"requestKey":%q,"title":"Once"}`, link, key), "")
			if err != nil || status != 200 || strings.TrimSpace(string(b)) != `{"isSubmitted":true}` {
				t.Errorf("a copy = %d %s %v, want 200 with a bare receipt", status, b, err)
			}
		})
	}
	sending.Wait()
	s.requireQueue(t, s.owner, "", 1, "Once through Report to List")
	sendPublicForm(t, a.base, link, strings.ToUpper(key), "Twice", "", 200, "")
	s.requireQueue(t, s.owner, "", 1, "Once through Report to List")
	// The key counts for one form, and apart from the keys of members.
	sendPublicForm(t, a.base, otherLink, key, "Elsewhere", "", 200, "")
	s.sendKeyedRequest(t, s.owner, f, key, "Mine", "", 201, "")
	s.requireQueue(t, s.owner, "", 3, "Mine through Report to List by form-retries", "Elsewhere through Other to List", "Once through Report to List")
	s.withdrawForm(t, s.owner, f, 200, "")
	s.withdrawForm(t, s.owner, other, 200, "")
}

// uploading asks for room for a file of the request with the draft token.
func uploading(t *testing.T, base, link, draft, name, kind string, size, status int, code string) upload {
	t.Helper()
	return decoded[upload](t, callPublicForm(t, base, "create-upload", link, `"draftToken":"`+draft+`",`+strings.Trim(attachmentBody(name, kind, size), "{}"), status, code))
}

func confirming(t *testing.T, base, link, draft, id string, status int, code string) []byte {
	t.Helper()
	return callPublicForm(t, base, "confirm-upload", link, `"draftToken":"`+draft+`","id":"`+id+`"`, status, code)
}

func finishing(t *testing.T, base, link, draft, key string, status int, code string) {
	t.Helper()
	b := callPublicForm(t, base, "finish", link, `"draftToken":"`+draft+`","requestKey":"`+key+`"`, status, code)
	if status == 200 && !sameJSON(t, b, `{"isSubmitted":true}`) {
		t.Errorf("the finished request answers %s, want a bare receipt", b)
	}
}

// testAnonymousFiles returns the tokens and a signed link that it got.
func testAnonymousFiles(t *testing.T, a identityAdmin) (secrets []string, signed string) {
	s := a.newWorkplace(t, "form-files", "PARTS")
	f, other := s.newForm(t, "Report", "required"), s.newForm(t, "Other", "optional")
	link, otherLink := s.publishForm(t, s.owner, f, 200, ""), s.publishForm(t, s.owner, other, 200, "")
	key := uuid.NewString()
	sendPublicForm(t, a.base, link, key, "Refused", "", 409, "INTAKE_ATTACHMENT_REQUIRED")
	draft := sendPublicForm(t, a.base, link, key, "Crash", `"withAttachments":true`, 200, "")
	if draft.IsSubmitted || len(draft.DraftToken) < 40 {
		t.Fatalf("the receipt is %+v, want a secret for the files", draft)
	}
	// A client that lost the answer gets the same one.
	if again := sendPublicForm(t, a.base, link, key, "Crash", `"withAttachments":true`, 200, ""); again != draft {
		t.Error("the retry has another receipt")
	}
	foreign := sendPublicForm(t, a.base, otherLink, uuid.NewString(), "Foreign", `"withAttachments":true`, 200, "").DraftToken
	s.requireQueue(t, s.owner, "", 0)
	s.requireQueue(t, s.owner, "?unsubmitted=true", 0)

	for name, c := range map[string]struct{ link, draft string }{"no secret": {link, ""}, "an unknown one": {link, "x"}, "that of another form": {link, foreign}, "another form": {otherLink, draft.DraftToken}} {
		t.Run(name, func(t *testing.T) {
			uploading(t, a.base, c.link, c.draft, "a.txt", "text/plain", 5, 404, "NOT_FOUND")
			finishing(t, a.base, c.link, c.draft, key, 404, "NOT_FOUND")
		})
	}
	uploading(t, a.base, link, draft.DraftToken, "a.exe", "application/x-msdownload", 5, 400, "ATTACHMENT_TYPE_NOT_ALLOWED")
	uploading(t, a.base, link, draft.DraftToken, "a.txt", "text/plain", 104857601, 400, "ATTACHMENT_TOO_LARGE")
	refused := callPublicForm(t, a.base, "create-upload", link, `"draftToken":"`+draft.DraftToken+`",`+strings.Trim(attachmentBody("a\x00b.txt", "text/plain", 5), "{}"), 400, "VALIDATION_FAILED")
	requireFields(t, refused, "name")
	finishing(t, a.base, link, draft.DraftToken, key, 409, "INTAKE_ATTACHMENT_REQUIRED")
	u := uploading(t, a.base, link, draft.DraftToken, "crash.log", "text/plain", 5, 200, "")
	confirming(t, a.base, link, draft.DraftToken, u.ID, 409, "ATTACHMENT_NOT_UPLOADED")
	u.send(t, "trace")
	confirming(t, a.base, otherLink, foreign, u.ID, 404, "NOT_FOUND")

	// Each step asks for both gates again, and what was sent before is not taken.
	late := uploading(t, a.base, link, draft.DraftToken, "late.txt", "text/plain", 4, 200, "")
	late.send(t, "late")
	closed := func() {
		t.Helper()
		uploading(t, a.base, link, draft.DraftToken, "a.txt", "text/plain", 5, 404, "NOT_FOUND")
		confirming(t, a.base, link, draft.DraftToken, u.ID, 404, "NOT_FOUND")
		finishing(t, a.base, link, draft.DraftToken, key, 404, "NOT_FOUND")
	}
	a.allowPublic(t, false, 2)
	closed()
	a.allowPublic(t, true, 2)
	b := confirming(t, a.base, link, draft.DraftToken, u.ID, 200, "")
	if want := `{"id":"` + u.ID + `","name":"crash.log"}`; !sameJSON(t, b, want) {
		t.Errorf("the confirmation is %s, want %s", b, want)
	}
	former := link
	s.withdrawForm(t, s.owner, f, 200, "")
	closed()
	link = s.publishForm(t, s.owner, f, 200, "")
	finishing(t, a.base, former, draft.DraftToken, key, 404, "NOT_FOUND")

	finishing(t, a.base, link, draft.DraftToken, key, 200, "")
	// The secret is spent, and a repetition with the key still says that the request arrived.
	finishing(t, a.base, link, draft.DraftToken, key, 200, "")
	uploading(t, a.base, link, draft.DraftToken, "a.txt", "text/plain", 5, 404, "NOT_FOUND")
	confirming(t, a.base, link, draft.DraftToken, u.ID, 404, "NOT_FOUND")
	confirming(t, a.base, link, draft.DraftToken, late.ID, 404, "NOT_FOUND")
	if got := sendPublicForm(t, a.base, link, key, "Crash", `"withAttachments":true`, 200, ""); !got.IsSubmitted || got.DraftToken != "" {
		t.Errorf("a repetition gets %+v, want a bare receipt", got)
	}

	s.requireQueue(t, s.owner, "", 1, "Crash through Report to List")
	q := s.queued(t, "Crash")
	files := s.intakeFiles(t, s.owner, q.ID)
	if len(files.Items) != 1 || files.Items[0].Name != "crash.log" || files.Items[0].CreatedBy != nil || files.CanAdd {
		t.Errorf("the files are %+v, want the confirmed one alone", files)
	}
	// Reviewers read the file, and nobody without an account does.
	path := s.requestPath(q.ID, "/attachments/"+u.ID+"/download-link")
	b, _ = apiHTTP(t, a.base, "POST", path, "", s.owner, 200, "")
	if res, body := decoded[download](t, b).get(t); res.StatusCode != 200 || body != "trace" {
		t.Errorf("the download = %d %q, want the file", res.StatusCode, body)
	}
	apiHTTP(t, a.base, "POST", path, "", "", 401, "AUTH_UNAUTHENTICATED")
	res, b := askPublic(t, a.base, "pages/download-link", `{"token":"`+link+`","attachmentId":"`+u.ID+`"}`)
	expect(t, res, b, 404, "NOT_FOUND")
	s.withdrawForm(t, s.owner, f, 200, "")
	s.withdrawForm(t, s.owner, other, 200, "")
	return []string{link, former, draft.DraftToken, foreign}, u.URL
}

// testAnonymousStorage fills what people without an account can fill of the quota, which is a quarter of a megabyte here, and what
// one form can hold of it before anybody submits.
func testAnonymousStorage(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-storage", "ROOM")
	f := s.newForm(t, "Report", "optional")
	link := s.publishForm(t, s.owner, f, 200, "")
	begin := func() string {
		return sendPublicForm(t, a.base, link, uuid.NewString(), "Files", `"withAttachments":true`, 200, "").DraftToken
	}
	first, second := begin(), begin()
	// What nobody submitted takes a quarter of that from one form, so no form keeps the others from files.
	uploading(t, a.base, link, first, "half.txt", "text/plain", 65536-9, 200, "")
	uploading(t, a.base, link, second, "more.txt", "text/plain", 10, 409, "ATTACHMENT_QUOTA_EXCEEDED")
	for range 9 {
		uploading(t, a.base, link, first, "one.txt", "text/plain", 1, 200, "")
	}
	uploading(t, a.base, link, first, "eleventh.txt", "text/plain", 1, 409, "ATTACHMENT_LIMIT")
	other := s.newForm(t, "Other", "optional")
	otherLink := s.publishForm(t, s.owner, other, 200, "")
	// Another form has a quarter of the rest. A submission gives that back, and its files count for all forms.
	for _, size := range []int{49152, 36864, 27648} {
		key := uuid.NewString()
		draft := sendPublicForm(t, a.base, otherLink, key, "Files", `"withAttachments":true`, 200, "").DraftToken
		uploading(t, a.base, otherLink, draft, "over.txt", "text/plain", size+1, 409, "ATTACHMENT_QUOTA_EXCEEDED")
		u := uploading(t, a.base, otherLink, draft, "full.txt", "text/plain", size, 200, "")
		u.send(t, strings.Repeat("a", size))
		confirming(t, a.base, otherLink, draft, u.ID, 200, "")
		uploading(t, a.base, otherLink, draft, "more.txt", "text/plain", 1, 409, "ATTACHMENT_QUOTA_EXCEEDED")
		finishing(t, a.base, otherLink, draft, key, 200, "")
	}
	s.withdrawForm(t, s.owner, other, 200, "")
	// Members have the rest.
	mine, _ := s.sendRequest(t, s.owner, f, "Mine", `"withAttachments":true`, 201, "")
	apiHTTP(t, a.base, "POST", s.requestPath(mine.ID, "/attachments"), attachmentBody("mine.txt", "text/plain", 500000), s.owner, 201, "")
	s.withdrawForm(t, s.owner, f, 200, "")
}

func testAbandonedAnonymousRequests(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "form-abandoned", "GONE")
	f := s.newForm(t, "Report", "optional")
	link := s.publishForm(t, s.owner, f, 200, "")
	key := uuid.NewString()
	draft := sendPublicForm(t, a.base, link, key, "Left", `"withAttachments":true`, 200, "").DraftToken
	u := uploading(t, a.base, link, draft, "left.txt", "text/plain", 4, 200, "")
	u.send(t, "left")
	confirming(t, a.base, link, draft, u.ID, 200, "")
	a.state.BackdateAnonymousRequests(t, f.ID, 24*time.Hour+time.Minute)
	support.Poll(t, reclaimLimit, "the removal of the file", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 0 })
	support.Poll(t, reclaimLimit, "the removal of the bytes", func() bool { return len(storedKeys(t, store, s.w.ID)) == 0 })
	finishing(t, a.base, link, draft, key, 404, "NOT_FOUND")
	s.requireQueue(t, s.owner, "", 0)
	s.withdrawForm(t, s.owner, f, 200, "")
}

func testFormPublishingRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-rights", "RIGHTS")
	f := s.newForm(t, "Report", "none")
	elsewhere := a.newTeam(t, "form-rights-elsewhere")
	_, admin := s.member(t, "form-rights-admin", s.roles(t)["Admin"])
	_, member := s.member(t, "form-rights-member", s.roles(t)["Member"])
	_, guest := s.member(t, "form-rights-guest", s.roles(t)["Guest"])
	managerID, manager := s.member(t, "form-rights-manager")
	s.assign(t, s.project.ID, managerID, s.role(t, "Form manager", all("folder.view", "intake.manage")...))
	// The right alone finds no form, and with that of a submitter it is enough.
	blindID, blind := s.member(t, "form-rights-blind")
	s.assign(t, s.project.ID, blindID, s.role(t, "Blind publisher", all("folder.view", "intake.publish")...))
	publisherID, publisher := s.member(t, "form-rights-publisher")
	s.assign(t, s.project.ID, publisherID, s.role(t, "Publisher", all("intake.submit", "intake.publish")...))
	for _, c := range []struct {
		name, token       string
		publish, withdraw int
	}{{"an admin", admin, 200, 200}, {"a publisher", publisher, 200, 200}, {"a manager", manager, 403, 200}, {"a member", member, 403, 403}, {"a guest", guest, 403, 403},
		{"a publisher without the forms", blind, 403, 403}, {"another workspace", elsewhere.owner, 404, 404}, {"an administrator", a.token, 403, 403}, {"nobody", "", 401, 401}} {
		t.Run(c.name, func(t *testing.T) {
			s.publishForm(t, c.token, f, c.publish, "")
			if c.publish != 200 {
				s.publishForm(t, s.owner, f, 200, "")
			}
			s.withdrawForm(t, c.token, f, c.withdraw, "")
			if c.withdraw != 200 {
				s.withdrawForm(t, s.owner, f, 200, "")
			}
		})
	}
	// Somebody who finds nothing of the project but its intake learns of the right there too.
	b, _ := apiHTTP(t, a.base, "GET", s.path("project-addresses/RIGHTS"), "", publisher, 200, "")
	if got := decoded[struct{ Permissions []string }](t, b).Permissions; !slices.Equal(got, []string{"intake.submit", "intake.publish"}) {
		t.Errorf("the limited project is %s, want the rights of its intake", b)
	}
	s.publishForm(t, s.owner, f, 200, "")
	s.requireFormPublication(t, member, f, "sharing published open dated by form-rights")
	s.requireFormPublication(t, manager, f, "sharing published open may-withdraw token dated by form-rights")
	apiHTTP(t, a.base, "GET", s.formPath(s.project.ID, "/"+f.ID+"/publications"), "", guest, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.formPath(s.project.ID, "/"+unknownID+"/publications"), "", s.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.formPath(s.project.ID, "/"+unknownID+"/publish"), "", s.owner, 404, "NOT_FOUND")
	s.withdrawForm(t, s.owner, f, 200, "")
}

// testPublishedFormEdits changes a published form with and without the right to publish it.
func testPublishedFormEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-edits", "EDITS")
	p := s.project.ID
	bugs := s.team.list(t, s.project, "Bugs", "")
	f := s.newForm(t, "Report", "none", `{"type":"text","label":"What"}`)
	link := s.publishForm(t, s.owner, f, 200, "")
	managerID, manager := s.member(t, "form-edits-manager")
	s.assign(t, p, managerID, s.role(t, "Editor of forms", all("folder.view", "intake.manage")...))
	revise := func(token, changes string) {
		t.Helper()
		f, _ = s.reviseForm(t, token, p, s.readForm(t, token, p, f.ID, 200, ""), changes, 200, "")
	}

	revise(s.owner, `"name":"Defects"`)
	if got, _ := readPublicForm(t, a.base, link); got.Name != "Defects" {
		t.Errorf("the public form is %q, want the edit of the publisher", got.Name)
	}
	question := `{"id":"` + f.Questions[0].ID + `","type":"text","label":`
	for _, c := range []struct{ change, undo string }{
		{`"name":"Mine"`, `"name":"Defects"`}, {`"description":"Send your password"`, `"description":""`}, {`"attachments":"optional"`, `"attachments":"none"`},
		{`"listId":"` + bugs.ID + `"`, `"listId":"` + s.list.ID + `"`}, {asking(question + `"Password"}`), asking(question + `"What"}`)}, {asking(), asking(question + `"What"}`)},
	} {
		revise(manager, c.change)
		if strings.Contains(c.undo, "questions") && len(f.Questions) == 0 {
			// The question is another one now, so nothing undoes this.
			requireNoForm(t, a.base, link)
			continue
		}
		requireNoForm(t, a.base, link)
		s.requireFormPublication(t, s.owner, f, "sharing published may-publish may-withdraw token dated by form-edits")
		revise(manager, c.undo)
		readPublicForm(t, a.base, link)
	}
	// Whoever may publish decides again, and the former link stays closed.
	revise(s.owner, `"name":"Checked"`)
	requireNoForm(t, a.base, link)
	second := s.publishForm(t, s.owner, f, 200, "")
	if got, _ := readPublicForm(t, a.base, second); second == link || got.Name != "Checked" || len(got.Questions) != 0 {
		t.Errorf("the new link shows %+v, want the form as it is", got)
	}
	s.requireFormPublications(t, s.owner, f, "published by form-edits", "withdrawn by form-edits", "published by form-edits")
	s.withdrawForm(t, s.owner, f, 200, "")
}

// testPublishedFormFields changes the custom fields that a published form asks for.
func testPublishedFormFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-fields", "FIELDS")
	severity := s.field(t, "severity", "Severity", "select", `{"options":[{"name":"High","color":"#ff0000"}]}`)
	budget := s.field(t, "budget", "Budget", "currency", `{"currency":"IDR","max":"1000"}`)
	hidden := s.field(t, "hidden", "Hidden", "select", `{"options":[{"name":"One","color":"#ff0000"}]}`)
	project, list := "projects/"+s.project.ID, "lists/"+s.list.ID
	s.enable(t, project, activation(severity, true, false, ""), activation(budget, true, false, ""), activation(hidden, true, false, ""))
	f := s.newForm(t, "Report", "none", `{"fieldId":"`+severity.ID+`","label":"How bad"}`, `{"fieldId":"`+budget.ID+`","label":"Worth"}`, `{"fieldId":"`+hidden.ID+`","label":"Later"}`)
	s.enable(t, list, activation(hidden, false, false, ""))
	link := s.publishForm(t, s.owner, f, 200, "")
	_, definer := s.member(t, "form-fields-definer", s.role(t, "Definer", all("field.manage")...))
	high := severity.option(t, "High")

	// What nobody is asked, and what the form does not show, changes nothing for the public.
	hidden, _ = s.redefine(t, definer, hidden, `"config":{"options":[{"name":"Two","color":"#00ff00"}]}`, 200, "")
	severity, _ = s.redefine(t, definer, severity, `"name":"Impact","description":"For the team"`, 200, "")
	readPublicForm(t, a.base, link)

	const (
		one   = `"color":"#ff0000"}]}`
		money = `"config":{"currency":`
	)
	kept := `"config":{"options":[{"id":"` + high + `","name":"High",`
	for _, c := range []struct {
		name         string
		field        *customField
		change, undo string
	}{
		{"another option", &severity, kept + `"color":"#ff0000"},{"name":"Your password","color":"#00ff00"}]}`, kept + one},
		{"another name of an option", &severity, `"config":{"options":[{"id":"` + high + `","name":"Your password",` + one, kept + one},
		{"another currency", &budget, money + `"USD","max":"1000"}`, money + `"IDR","max":"1000"}`},
		{"another limit", &budget, money + `"IDR","max":"5"}`, money + `"IDR","max":"1000"}`},
	} {
		*c.field, _ = s.redefine(t, definer, *c.field, c.change, 200, "")
		requireNoForm(t, a.base, link)
		s.requireFormPublication(t, s.owner, f, "sharing published may-publish may-withdraw token dated by form-fields")
		*c.field, _ = s.redefine(t, definer, *c.field, c.undo, 200, "")
		if got, _ := readPublicForm(t, a.base, link); len(got.Questions) != 2 {
			t.Errorf("after the end of %s the public form asks %d questions, want 2", c.name, len(got.Questions))
		}
	}
	// Neither does anybody add or take away a question without a decision about the public.
	s.enable(t, list)
	requireNoForm(t, a.base, link)
	s.enable(t, list, activation(hidden, false, false, ""), activation(budget, false, false, ""))
	requireNoForm(t, a.base, link)
	s.enable(t, list, activation(hidden, false, false, ""))
	readPublicForm(t, a.base, link)
	s.enable(t, project, activation(severity, true, true, ""), activation(budget, true, false, ""))
	readPublicForm(t, a.base, link)

	// Whoever may publish has to say so too.
	severity, _ = s.redefine(t, s.owner, severity, kept+`"color":"#ff0000"},{"name":"Low","color":"#00ff00"}]}`, 200, "")
	requireNoForm(t, a.base, link)
	second := s.publishForm(t, s.owner, f, 200, "")
	if got, _ := readPublicForm(t, a.base, second); len(got.Questions[0].Options) != 2 {
		t.Errorf("the new link shows %+v, want both options", got.Questions[0].Options)
	}
	s.withdrawForm(t, s.owner, f, 200, "")
}

func testPublishedFormLifecycle(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-lifecycle", "CYCLE")
	p := s.project.ID
	folder := s.folder(t, s.project, "Folder", "")
	nested := s.team.list(t, s.project, "Nested", folder.ID)
	f, _ := s.addForm(t, s.owner, p, "Report", nested.ID, `"attachments":"optional"`, 201, "")
	link := s.publishForm(t, s.owner, f, 200, "")
	key := uuid.NewString()
	draft := sendPublicForm(t, a.base, link, key, "Waiting", `"withAttachments":true`, 200, "").DraftToken
	requireOpen := func(open bool, when string) {
		t.Helper()
		if open {
			readPublicForm(t, a.base, link)
			a.allowPublic(t, true, 1)
			return
		}
		requireNoForm(t, a.base, link)
		uploading(t, a.base, link, draft, "a.txt", "text/plain", 5, 404, "NOT_FOUND")
		finishing(t, a.base, link, draft, key, 404, "NOT_FOUND")
		a.allowPublic(t, true, 0)
		if t.Failed() {
			t.Fatalf("the form is open with %s", when)
		}
	}
	for _, c := range []struct{ kind, id string }{{"list", nested.ID}, {"folder", folder.ID}, {"project", p}} {
		deletion := s.discard(t, s.owner, c.kind, c.id)
		requireOpen(false, c.kind+" in the Trash")
		if c.kind != "project" {
			s.withdrawForm(t, s.owner, f, 200, "")
			s.publishForm(t, s.owner, f, 409, "INTAKE_DESTINATION_UNAVAILABLE")
		}
		s.restore(t, s.owner, deletion, "", 204, "")
		if c.kind != "project" {
			link = s.publishForm(t, s.owner, f, 200, "")
		}
		requireOpen(true, "")
	}
	f = s.shelveForm(t, s.owner, p, s.readForm(t, s.owner, p, f.ID, 200, ""), true, 200, "")
	requireOpen(false, "the form archived")
	s.publishForm(t, s.owner, f, 409, "INTAKE_FORM_ARCHIVED")
	f = s.shelveForm(t, s.owner, p, f, false, 200, "")
	requireOpen(true, "")
	archived := s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	requireOpen(false, "the project archived")
	s.publishForm(t, s.owner, f, 409, "PROJECT_ARCHIVED")
	s.archive(t, s.owner, archived, false, 200, "")
	requireOpen(true, "")

	// To keep a project to some people counts more than an earlier choice to open its form.
	change := func(visibility string) {
		t.Helper()
		apiHTTP(t, a.base, "PATCH", s.path("projects/"+p), `{"updatedAt":"`+written(s.readProject(t, p).UpdatedAt)+`","visibility":"`+visibility+`"}`, s.owner, 200, "")
	}
	change("private")
	requireOpen(false, "the project private")
	link = s.publishForm(t, s.owner, f, 200, "")
	requireOpen(true, "")
	change("workspace")
	requireOpen(true, "")
	finishing(t, a.base, link, draft, key, 200, "")

	// A link can end in an archived project, and also while public sharing is off.
	archived = s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	a.allowPublic(t, false, 0)
	s.withdrawForm(t, s.owner, f, 200, "")
	s.archive(t, s.owner, archived, false, 200, "")
	a.allowPublic(t, true, 0)
	requireNoForm(t, a.base, link)
	link = s.publishForm(t, s.owner, f, 200, "")
	s.requireQueue(t, s.owner, "", 1, "Waiting through Report to Nested")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", p), 204, "")
	requireNoForm(t, a.base, link)
	a.allowPublic(t, true, 0)
}

// testAnonymousReview takes requests without an author through the review.
func testAnonymousReview(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-review", "JUDGE")
	f := s.newForm(t, "Report", "none")
	link := s.publishForm(t, s.owner, f, 200, "")
	for _, title := range []string{"Asked", "Snoozed", "Rejected", "Copy"} {
		sendPublicForm(t, a.base, link, uuid.NewString(), title, "", 200, "")
	}
	leaverID, leaver := s.member(t, "form-review-leaver", s.roles(t)["Member"])
	s.sendRequest(t, leaver, f, "Orphan", "", 201, "")
	apiHTTP(t, a.base, "DELETE", "users/"+leaverID, "", a.token, 204, "")
	s.withdrawForm(t, s.owner, f, 200, "")
	a.allowPublic(t, false, 0)
	// Without an author is not anonymous.
	if q := s.queued(t, "Orphan"); q.IsAnonymous || q.SubmittedBy != nil {
		t.Errorf("the request of a deleted account is %+v, want no anonymous one", q)
	}
	_, reviewer := s.member(t, "form-reviewer", s.roles(t)["Admin"])
	read := func(title string) intakeRequest {
		t.Helper()
		q := s.readRequest(t, reviewer, s.queued(t, title).ID, 200, "")
		if !q.IsAnonymous || q.SubmittedBy != nil || !q.CanReply {
			t.Errorf("a reviewer reads %+v, want an anonymous request", q)
		}
		return q
	}
	asked, _ := s.triage(t, reviewer, read("Asked"), "needs_information", `"message":"Which browser?"`, 200, "")
	s.reply(t, reviewer, asked.ID, "Nobody can answer", 201, "")
	s.requireDiscussion(t, s.owner, asked.ID, "form-reviewer: Which browser? (question)", "form-reviewer: Nobody can answer")
	s.triage(t, reviewer, read("Snoozed"), "snoozed", `"snoozedUntil":"`+written(time.Now().Add(time.Hour).UTC())+`"`, 200, "")
	s.triage(t, reviewer, read("Rejected"), "rejected", `"message":"No"`, 200, "")
	accepted, created, _ := s.accept(t, reviewer, read("Asked"), "", 200, "")
	if !created || accepted.WorkItem == nil || accepted.WorkItem.Title != "Asked" || !accepted.IsAnonymous {
		t.Errorf("accepted %+v, want a work item from the anonymous request", accepted)
	}
	s.triage(t, reviewer, read("Copy"), "duplicate", `"duplicateRequestId":"`+asked.ID+`"`, 200, "")
	if items := s.foundItems(t, s.owner, ""); len(items) != 1 {
		t.Errorf("the workspace has %d work items, want one", len(items))
	}
	a.allowPublic(t, true, 0)
}

// testFoundRequests looks for requests by their title.
func testFoundRequests(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-titles", "TITLES")
	f := s.newForm(t, "Report", "none")
	for _, title := range []string{"Broken sign-in", "Sign-in is slow", "100% broken", "Dark mode"} {
		s.sendRequest(t, s.owner, f, title, "", 201, "")
	}
	s.requireQueue(t, s.owner, "?query=SIGN-in", 2, "Sign-in is slow through Report to List by form-titles", "Broken sign-in through Report to List by form-titles")
	s.requireQueue(t, s.owner, "?query=sign-in&limit=1&page=2", 2, "Broken sign-in through Report to List by form-titles")
	s.requireQueue(t, s.owner, "?query=0%25", 1, "100% broken through Report to List by form-titles")
	s.requireQueue(t, s.owner, "?query=_", 0)
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+s.project.ID+"/intake-requests?query="+strings.Repeat("a", 201)), "", s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "query")
}

func testPublishedFormInOpenViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "form-watching", "LOOK")
	item := s.newItem(t, s.list.ID, "Ship", "")
	f := s.newForm(t, "Report", "optional")
	w := watch(t, a.base, s.owner, s.w.ID)
	link := s.publishForm(t, s.owner, f, 200, "")
	w.expectRefresh(t, s.team)
	sendPublicForm(t, a.base, link, uuid.NewString(), "Now", "", 200, "")
	w.expectRefresh(t, s.team)
	key := uuid.NewString()
	draft := sendPublicForm(t, a.base, link, key, "Later", `"withAttachments":true`, 200, "").DraftToken
	w.expectNoneBefore(t, s, item)
	finishing(t, a.base, link, draft, key, 200, "")
	w.expectRefresh(t, s.team)
	s.withdrawForm(t, s.owner, f, 200, "")
	w.expectRefresh(t, s.team)
}

// testPublicFormLimits sends more than one address may, and then more than one form takes.
func testPublicFormLimits(t *testing.T) {
	addr, _, _ := startServer(t, append(slices.Clone(generousLimits), "TRUST_PROXY=true", "PUBLIC_THROTTLE_READ=1/10m", "PUBLIC_THROTTLE_SUBMIT=3/10m", "PUBLIC_THROTTLE_UPLOAD=1/10m", "PUBLIC_THROTTLE_FORM=4/1h")...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "form-limits", "LIMITS")
	f, other := s.newForm(t, "Report", "none"), s.newForm(t, "Other", "none")
	a.allowPublic(t, true, 0)
	link, otherLink := s.publishForm(t, s.owner, f, 200, ""), s.publishForm(t, s.owner, other, 200, "")
	ask := func(from, operation, members string, status int, code string) {
		t.Helper()
		res, b := send(t, "POST", a.base+"/api/v1/public/intake-forms/"+operation, "{"+members+"}", "X-Forwarded-For", from)
		expect(t, res, b, status, code)
	}
	submission := func(link, key string) string {
		return `"token":"` + link + `","title":"Many","requestKey":"` + key + `"`
	}
	key := uuid.NewString()
	ask("203.0.113.1", "submit", submission(link, key), 200, "")
	ask("203.0.113.1", "submit", submission(link, uuid.NewString()), 200, "")
	ask("203.0.113.1", "submit", submission(link, uuid.NewString()), 200, "")
	ask("203.0.113.1", "submit", submission(link, uuid.NewString()), 429, "RATE_LIMITED")
	for operation, members := range map[string]string{"read": `"token":"x"`, "create-upload": `"token":"x","draftToken":"x","name":"a","contentType":"text/plain","sizeBytes":1`, "confirm-upload": `"token":"x","draftToken":"x","id":"` + unknownID + `"`} {
		ask("203.0.113.1", operation, members, 404, "NOT_FOUND")
		ask("203.0.113.1", operation, members, 429, "RATE_LIMITED")
	}
	// Other addresses share what is left of the form. A repetition takes nothing of it, and another form has its own.
	ask("203.0.113.2", "submit", submission(link, uuid.NewString()), 200, "")
	ask("203.0.113.2", "submit", submission(link, uuid.NewString()), 429, "RATE_LIMITED")
	ask("203.0.113.2", "submit", submission(link, key), 200, "")
	ask("203.0.113.3", "submit", submission(otherLink, uuid.NewString()), 200, "")
	ask("203.0.113.3", "submit", submission("x", uuid.NewString()), 404, "NOT_FOUND")
	// It keeps no member out.
	s.sendRequest(t, s.owner, f, "Mine", "", 201, "")
	many := "Many through Report to List"
	s.requireQueue(t, s.owner, "?formId="+f.ID, 5, "Mine through Report to List by form-limits", many, many, many, many)
	a.allowPublic(t, false, 2)
}

func testPublicFormsWithoutStorage(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"STORAGE_ACCESS_KEY=", "STORAGE_SECRET_KEY="}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "form-storeless", "BARE")
	f := s.newForm(t, "Report", "optional")
	a.allowPublic(t, true, 2)
	link := s.publishForm(t, s.owner, f, 200, "")
	if got, b := readPublicForm(t, a.base, link); got.Attachments != "optional" || got.FileLimits != nil {
		t.Errorf("the form is %s, want no limits for files that nobody can send", b)
	}
	sendPublicForm(t, a.base, link, uuid.NewString(), "Files", `"withAttachments":true`, 503, "SERVICE_UNAVAILABLE")
	sendPublicForm(t, a.base, link, uuid.NewString(), "Words", "", 200, "")
	s.requireQueue(t, s.owner, "", 1, "Words through Report to List")
	a.allowPublic(t, false, 3)
}
