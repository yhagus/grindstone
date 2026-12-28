package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type moduleLink struct{ Title, URL string }

// module is a deliverable of a project as one reader sees it.
type module struct {
	ID, Name             string
	Description          *string
	Lead                 *person
	Members              []person
	Status               string
	StartDate, DueDate   string
	Links                []moduleLink
	ArchivedAt           *time.Time
	IsLimited            bool
	Progress             json.RawMessage
	CreatedAt, UpdatedAt time.Time
}

// String describes m in one line, as "Name STATUS".
func (m module) String() string {
	text := m.Name + " " + m.Status
	if m.ArchivedAt != nil {
		text += " archived"
	}
	if m.IsLimited {
		text += " limited"
	}
	return text
}

// testModules groups work by deliverable on a server of its own.
func testModules(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("description", func(t *testing.T) { testDescribedModules(t, a) })
	t.Run("refused modules", func(t *testing.T) { testRefusedModules(t, a) })
	t.Run("lead and members", func(t *testing.T) { testModulePeople(t, a) })
	t.Run("archived modules", func(t *testing.T) { testArchivedModules(t, a) })
	t.Run("who may manage modules", func(t *testing.T) { testModuleAuthority(t, a) })
	t.Run("work items", func(t *testing.T) { testModuleItems(t, a) })
	t.Run("work items of an archived module", func(t *testing.T) { testArchivedModuleItems(t, a) })
	t.Run("refused work items", func(t *testing.T) { testRefusedModuleItems(t, a) })
	t.Run("who may choose work items", func(t *testing.T) { testModuleItemAuthority(t, a) })
	t.Run("a guest of one folder", func(t *testing.T) { testModulesOfAGuest(t, a) })
	t.Run("moves", func(t *testing.T) { testMovedModuleItems(t, a) })
	t.Run("the Trash", func(t *testing.T) { testTrashedModuleItems(t, a) })
}

func (s team) modulePath(projectID, rest string) string {
	return s.path("projects/" + projectID + "/modules" + rest)
}

// module asks for a new module as the owner of token. members are further JSON members.
func (s team) module(t *testing.T, token, projectID, name, members string, status int, code string) (module, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.modulePath(projectID, ""), strings.TrimSuffix(`{"name":"`+name+`",`+members, ",")+"}", token, status, code)
	return decoded[module](t, b), b
}

// newModule has the owner add a module.
func (s team) newModule(t *testing.T, projectID, name string) module {
	t.Helper()
	m, _ := s.module(t, s.owner, projectID, name, "", 201, "")
	return m
}

// reviseModule asks for changes, written as JSON members, of the module that the owner of token
// last saw in from.
func (s team) reviseModule(t *testing.T, token, projectID string, from module, changes string, status int, code string) (module, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.modulePath(projectID, "/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[module](t, b), b
}

// shelveModule asks to archive the module as the owner of token last saw it, or to restore it.
func (s team) shelveModule(t *testing.T, token, projectID string, from module, archived bool, status int, code string) module {
	t.Helper()
	operation := "/unarchive"
	if archived {
		operation = "/archive"
	}
	b, _ := apiHTTP(t, s.base, "POST", s.modulePath(projectID, "/"+from.ID+operation), `{"updatedAt":"`+written(from.UpdatedAt)+`"}`, token, status, code)
	return decoded[module](t, b)
}

func (s team) dropModule(t *testing.T, token, projectID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.modulePath(projectID, "/"+id), "", token, status, code)
}

func (s team) readModule(t *testing.T, token, projectID, id string, status int, code string) module {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.modulePath(projectID, "/"+id), "", token, status, code)
	return decoded[module](t, b)
}

// requireModules requires the modules that the owner of token finds in order, as String writes
// them. query is empty or asks for the archived ones.
func (s team) requireModules(t *testing.T, token, projectID, query string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.modulePath(projectID, query), "", token, 200, "")
	got := []string{}
	for _, m := range decoded[[]module](t, b) {
		got = append(got, m.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the modules are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func testDescribedModules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-planning", "PLAN")
	p := s.project.ID
	ada, _ := s.member(t, "module-ada", s.roles(t)["Member"])
	bob, _ := s.member(t, "module-bob", s.roles(t)["Member"])
	seen := a.audited(t)
	s.requireModules(t, s.owner, p, "")
	payments, b := s.module(t, s.owner, p, " Payments ", `"description":" Cards and refunds ","leadId":"`+strings.ToUpper(ada)+`","memberIds":["`+bob+`","`+ada+`","`+bob+`"],
		"status":"IN_PROGRESS","startDate":"2027-01-04","dueDate":"2027-01-04","links":[{"title":" Brief ","url":"https://example.test/brief?a=1#top"},{"title":"Board","url":"http://board.example.test"}]`, 201, "")
	if payments.String() != "Payments IN_PROGRESS" || *payments.Description != "Cards and refunds" || payments.Lead == nil || *payments.Lead != (person{ada, "module-ada"}) ||
		!slices.Equal(payments.Members, []person{{ada, "module-ada"}, {bob, "module-bob"}}) || payments.StartDate != "2027-01-04" || payments.DueDate != "2027-01-04" ||
		!slices.Equal(payments.Links, []moduleLink{{"Brief", "https://example.test/brief?a=1#top"}, {"Board", "http://board.example.test"}}) {
		t.Errorf("created %s, want what was asked for", b)
	}
	if parsed, err := uuid.Parse(payments.ID); err != nil || parsed.Version() != 7 || payments.CreatedAt.IsZero() || payments.UpdatedAt.IsZero() {
		t.Errorf("created %s, want a UUIDv7 and its dates", b)
	}
	if !sameJSON(t, payments.Progress, `{"total":0,"notStarted":0,"inProgress":0,"completed":0,"cancelled":0}`) {
		t.Errorf("the progress is %s, want nothing", payments.Progress)
	}
	// The creator leads it unless somebody else is named, and everything else can wait.
	accounts := s.newModule(t, p, "Accounts")
	if accounts.String() != "Accounts BACKLOG" || accounts.Lead == nil || accounts.Lead.ID != s.w.OwnerID || *accounts.Description != "" ||
		accounts.Members == nil || len(accounts.Members) != 0 || accounts.Links == nil || len(accounts.Links) != 0 || accounts.StartDate+accounts.DueDate != "" {
		t.Errorf("created %+v, want its creator as the lead and nothing else", accounts)
	}
	s.requireModules(t, s.owner, p, "", "Accounts BACKLOG", "Payments IN_PROGRESS")

	// People set the status, in any order.
	for _, status := range []string{"BACKLOG", "PLANNED", "IN_PROGRESS", "PAUSED", "COMPLETED", "CANCELLED", "PLANNED"} {
		if accounts, _ = s.reviseModule(t, s.owner, p, accounts, `"status":"`+status+`"`, 200, ""); accounts.Status != status {
			t.Errorf("the status is %s, want %s", accounts.Status, status)
		}
	}
	renamed, _ := s.reviseModule(t, s.owner, p, payments, `"name":"Billing"`, 200, "")
	if renamed.Name != "Billing" || renamed.Lead == nil || len(renamed.Members) != 2 || !slices.Equal(renamed.Links, payments.Links) || renamed.DueDate != "2027-01-04" || !renamed.UpdatedAt.After(payments.UpdatedAt) {
		t.Errorf("renamed to %+v, want everything else as before", renamed)
	}
	changed, _ := s.reviseModule(t, s.owner, p, renamed, `"description":"","leadId":"","memberIds":["`+bob+`"],"status":"PAUSED","startDate":"","dueDate":"2027-02-01","links":[{"title":"Board","url":"https://board.example.test"}]`, 200, "")
	if changed.String() != "Billing PAUSED" || *changed.Description != "" || changed.Lead != nil || !slices.Equal(changed.Members, []person{{bob, "module-bob"}}) ||
		changed.StartDate != "" || changed.DueDate != "2027-02-01" || !slices.Equal(changed.Links, []moduleLink{{"Board", "https://board.example.test"}}) {
		t.Errorf("changed to %+v, want every new value", changed)
	}
	s.reviseModule(t, s.owner, p, payments, `"name":"Late"`, 409, "MODULE_CHANGED")
	if got := s.readModule(t, s.owner, p, strings.ToUpper(payments.ID), 200, ""); got.String() != changed.String() || !got.UpdatedAt.Equal(changed.UpdatedAt) || len(got.Members) != 1 {
		t.Errorf("reads %+v, want %+v", got, changed)
	}
	s.dropModule(t, s.owner, p, accounts.ID, 204, "")
	s.dropModule(t, s.owner, p, accounts.ID, 404, "NOT_FOUND")
	s.readModule(t, s.owner, p, accounts.ID, 404, "NOT_FOUND")
	s.requireModules(t, s.owner, p, "", "Billing PAUSED")

	// Another project does not know it.
	other, _ := s.team.project(t, s.owner, "OTHER", "", 201, "")
	s.requireModules(t, s.owner, other.ID, "")
	s.readModule(t, s.owner, other.ID, payments.ID, 404, "NOT_FOUND")
	s.reviseModule(t, s.owner, other.ID, changed, `"name":"Elsewhere"`, 404, "NOT_FOUND")
	s.dropModule(t, s.owner, other.ID, payments.ID, 404, "NOT_FOUND")

	requireAudit(t, a, seen, "module.create",
		"success "+s.w.ID+` {"name": "Payments", "status": "IN_PROGRESS", "lead_id": "`+ada+`", "due_date": "2027-01-04", "module_id": "`+payments.ID+`", "member_ids": ["`+min(ada, bob)+`", "`+max(ada, bob)+`"], "project_id": "`+p+`", "start_date": "2027-01-04"}`,
		"success "+s.w.ID+` {"name": "Accounts", "status": "BACKLOG", "lead_id": "`+s.w.OwnerID+`", "due_date": "", "module_id": "`+accounts.ID+`", "member_ids": [], "project_id": "`+p+`", "start_date": ""}`)
	requireAudit(t, a, seen, "module.delete",
		"success "+s.w.ID+` {"name": "Accounts", "module_id": "`+accounts.ID+`", "project_id": "`+p+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"module_id": "`+accounts.ID+`", "project_id": "`+p+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"module_id": "`+payments.ID+`", "project_id": "`+other.ID+`"}`)

	aside := s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	s.module(t, s.owner, p, "Late", "", 409, "PROJECT_ARCHIVED")
	s.reviseModule(t, s.owner, p, changed, `"name":"Late"`, 409, "PROJECT_ARCHIVED")
	s.shelveModule(t, s.owner, p, changed, true, 409, "PROJECT_ARCHIVED")
	s.dropModule(t, s.owner, p, changed.ID, 409, "PROJECT_ARCHIVED")
	s.requireModules(t, s.owner, p, "", "Billing PAUSED")
	s.discard(t, s.owner, "project", aside.ID)
	apiHTTP(t, a.base, "GET", s.modulePath(p, ""), "", s.owner, 404, "NOT_FOUND")
}

func testRefusedModules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-refusals", "NOPE")
	p := s.project.ID
	planned, _ := s.module(t, s.owner, p, "Planned", `"startDate":"2027-03-01","dueDate":"2027-03-31"`, 201, "")
	links := func(n int) string {
		return `"links":[` + strings.TrimSuffix(strings.Repeat(`{"title":"Link","url":"https://example.test"},`, n), ",") + `]`
	}
	for _, r := range []struct{ members, field string }{
		{`"startDate":"2027-02-30"`, "startDate"},
		{`"dueDate":"next week"`, "dueDate"},
		{`"startDate":"2027-01-02","dueDate":"2027-01-01"`, "dueDate"},
		{`"status":"DONE"`, "status"},
		{`"status":""`, "status"},
		{`"description":"` + strings.Repeat("d", 50001) + `"`, "description"},
		{`"memberIds":["ada"]`, "memberIds"},
		{`"links":[{"title":"Good","url":"https://example.test"},{"title":"Bad","url":"javascript:alert(1)"}]`, "links.1.url"},
		{`"links":[{"title":"Bad","url":"ftp://example.test/file"}]`, "links.0.url"},
		{`"links":[{"title":"Bad","url":"//example.test"}]`, "links.0.url"},
		{`"links":[{"title":"Bad","url":"https://"}]`, "links.0.url"},
		{`"links":[{"title":" ","url":"https://example.test"}]`, "links"},
		{links(51), "links"},
		{`"archivedAt":"2027-01-01T00:00:00Z"`, "archivedAt"},
	} {
		_, b := s.module(t, s.owner, p, "New", r.members, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
		_, b = s.reviseModule(t, s.owner, p, planned, r.members, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	for _, name := range []string{" ", strings.Repeat("n", 101)} {
		_, b := s.module(t, s.owner, p, name, "", 400, "VALIDATION_FAILED")
		requireField(t, b, "name")
		_, b = s.reviseModule(t, s.owner, p, planned, `"name":"`+name+`"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "name")
	}
	// A change is judged with the date that stays.
	_, b := s.reviseModule(t, s.owner, p, planned, `"startDate":"2027-04-01"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "dueDate")
	_, b = s.reviseModule(t, s.owner, p, planned, `"dueDate":"2027-02-28"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "dueDate")
	for method, rest := range map[string]string{"PATCH": "", "POST": "/archive"} {
		b, _ = apiHTTP(t, a.base, method, s.modulePath(p, "/"+planned.ID+rest), `{}`, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "updatedAt")
	}
	apiHTTP(t, a.base, "GET", s.modulePath(p, "/first"), "", s.owner, 400, "BAD_REQUEST")
	s.requireModules(t, s.owner, p, "", "Planned BACKLOG")
	if got := s.readModule(t, s.owner, p, planned.ID, 200, ""); !got.UpdatedAt.Equal(planned.UpdatedAt) || got.StartDate != "2027-03-01" || got.DueDate != "2027-03-31" {
		t.Errorf("after the refusals the module is %+v, want it as before", got)
	}
	if got, _ := s.reviseModule(t, s.owner, p, planned, links(50), 200, ""); len(got.Links) != 50 {
		t.Errorf("the module has %d links, want 50", len(got.Links))
	}
}

func testModulePeople(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "module-people")
	p, _ := s.project(t, s.owner, "SHUT", `"visibility":"private"`, 201, "")
	admin := s.roles(t)["Admin"]
	leaderID, leader := s.member(t, "module-leader")
	s.assign(t, p.ID, leaderID, admin)
	stayingID, _ := s.member(t, "module-staying")
	s.assign(t, p.ID, stayingID, admin)
	outsideID, _ := s.member(t, "module-outside", s.roles(t)["Member"])
	stranger := a.create(t, "module-stranger").ID
	disabledID, _ := s.member(t, "module-disabled")
	s.assign(t, p.ID, disabledID, admin)
	a.state.SetIdentityEnabled(t, disabledID, "staff", false)
	m, _ := s.module(t, leader, p.ID, "Led", `"memberIds":["`+leaderID+`","`+stayingID+`"]`, 201, "")
	if m.Lead == nil || m.Lead.ID != leaderID {
		t.Errorf("the lead is %+v, want the creator", m.Lead)
	}
	for _, id := range []string{outsideID, stranger, disabledID, unknownID} {
		for member, field := range map[string]string{`"leadId":"` + id + `"`: "leadId", `"memberIds":["` + stayingID + `","` + id + `"]`: "memberIds"} {
			_, b := s.module(t, s.owner, p.ID, "New", member, 400, "VALIDATION_FAILED")
			requireField(t, b, field)
			_, b = s.reviseModule(t, s.owner, p.ID, m, member, 400, "VALIDATION_FAILED")
			requireField(t, b, field)
		}
	}
	// To lead a module or to be its member gives no authority.
	plainID, plain := s.member(t, "module-plain")
	s.assign(t, p.ID, plainID, s.roles(t)["Guest"])
	m, _ = s.reviseModule(t, s.owner, p.ID, m, `"leadId":"`+plainID+`","memberIds":["`+plainID+`","`+leaderID+`","`+stayingID+`"]`, 200, "")
	s.reviseModule(t, plain, p.ID, m, `"name":"Mine"`, 403, "AUTH_FORBIDDEN")

	// Whoever no longer sees the project stays until somebody changes that.
	s.replace(t, s.owner, p.ID, plainID, nil, []workspaceRole{s.roles(t)["Guest"]}, 200, "")
	s.readModule(t, plain, p.ID, m.ID, 404, "NOT_FOUND")
	m, _ = s.reviseModule(t, s.owner, p.ID, m, `"name":"Kept","leadId":"`+plainID+`","memberIds":["`+plainID+`","`+leaderID+`","`+stayingID+`"]`, 200, "")
	if m.Lead == nil || m.Lead.ID != plainID || len(m.Members) != 3 {
		t.Errorf("the module is %+v, want its people as before", m)
	}
	// The end of a membership or of an account ends both.
	apiHTTP(t, a.base, "POST", s.path("leave"), "", leader, 204, "")
	apiHTTP(t, a.base, "DELETE", "users/"+plainID, "", a.token, 204, "")
	if got := s.readModule(t, s.owner, p.ID, m.ID, 200, ""); got.Lead != nil || !slices.Equal(got.Members, []person{{stayingID, "module-staying"}}) || got.Name != "Kept" {
		t.Errorf("after they left the module is %+v, want it with the one who stayed", got)
	}
}

func testArchivedModules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "module-archive", "SHELF")
	p := s.project.ID
	old, current := s.newModule(t, p, "Old"), s.newModule(t, p, "Current")
	seen := a.audited(t)
	archived := s.shelveModule(t, s.owner, p, old, true, 200, "")
	if archived.String() != "Old BACKLOG archived" || !archived.UpdatedAt.After(old.UpdatedAt) {
		t.Errorf("archived to %+v, want it set aside with a later update", archived)
	}
	s.requireModules(t, s.owner, p, "", "Current BACKLOG")
	s.requireModules(t, s.owner, p, "?archived=false", "Current BACKLOG")
	s.requireModules(t, s.owner, p, "?archived=true", "Old BACKLOG archived")
	s.shelveModule(t, s.owner, p, archived, true, 409, "MODULE_ARCHIVED")
	s.reviseModule(t, s.owner, p, archived, `"name":"Rewritten"`, 409, "MODULE_ARCHIVED")
	s.shelveModule(t, s.owner, p, old, false, 409, "MODULE_CHANGED")
	restored := s.shelveModule(t, s.owner, p, archived, false, 200, "")
	if restored.String() != "Old BACKLOG" || !restored.UpdatedAt.After(archived.UpdatedAt) {
		t.Errorf("restored to %+v, want it active with a later update", restored)
	}
	// One that is not archived stays as it is.
	if got := s.shelveModule(t, s.owner, p, restored, false, 200, ""); !got.UpdatedAt.Equal(restored.UpdatedAt) {
		t.Errorf("the module is %+v, want no change", got)
	}
	s.shelveModule(t, s.owner, p, archived, true, 409, "MODULE_CHANGED")
	s.reviseModule(t, s.owner, p, restored, `"name":"Again"`, 200, "")
	s.requireModules(t, s.owner, p, "", "Again BACKLOG", "Current BACKLOG")
	of := func(m module) string { return s.w.ID + ` {"module_id": "` + m.ID + `", "project_id": "` + p + `"}` }
	requireAudit(t, a, seen, "module.archive", "success "+of(old), "failure MODULE_ARCHIVED "+of(old), "failure MODULE_CHANGED "+of(old))
	requireAudit(t, a, seen, "module.unarchive", "failure MODULE_CHANGED "+of(old), "success "+of(old), "success "+of(old))

	// An archived one can be deleted too.
	s.shelveModule(t, s.owner, p, current, true, 200, "")
	s.dropModule(t, s.owner, p, current.ID, 204, "")
	s.requireModules(t, s.owner, p, "?archived=true")
}

func testModuleAuthority(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "module-rights", "RIGHT"), a.newTeam(t, "module-rights-elsewhere")
	p := s.project.ID
	hidden, _ := s.team.project(t, s.owner, "HIDDEN", `"visibility":"private"`, 201, "")
	m, secret := s.newModule(t, p, "Module"), s.newModule(t, hidden.ID, "Secret")
	attempt := func(token, projectID string, m module, status int, code string) {
		t.Helper()
		s.module(t, token, projectID, "Refused", "", status, code)
		s.reviseModule(t, token, projectID, m, `"name":"Refused"`, status, code)
		s.shelveModule(t, token, projectID, m, true, status, code)
		s.shelveModule(t, token, projectID, m, false, status, code)
		s.dropModule(t, token, projectID, m.ID, status, code)
	}
	read := func(token, projectID, id string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.modulePath(projectID, ""), "", token, status, code)
		s.readModule(t, token, projectID, id, status, code)
	}
	_, member := s.member(t, "module-rights-member", s.roles(t)["Member"])
	attempt(member, p, m, 403, "AUTH_FORBIDDEN")
	read(member, p, m.ID, 200, "")
	for _, outsider := range []struct {
		token, project string
		module         module
		status         int
		code           string
	}{{member, hidden.ID, secret, 404, "NOT_FOUND"}, {elsewhere.owner, p, m, 404, "NOT_FOUND"}, {a.token, p, m, 403, "AUTH_FORBIDDEN"}, {"", p, m, 401, "AUTH_UNAUTHENTICATED"}} {
		attempt(outsider.token, outsider.project, outsider.module, outsider.status, outsider.code)
		read(outsider.token, outsider.project, outsider.module.ID, outsider.status, outsider.code)
	}
	s.requireModules(t, s.owner, p, "", "Module BACKLOG")

	// The right for cycles is another one, and one in a project is enough.
	for name, c := range map[string]struct {
		permission string
		status     int
		code       string
	}{"cycles": {"cycle.manage", 403, "AUTH_FORBIDDEN"}, "modules": {"module.manage", 201, ""}} {
		id, token := s.member(t, "module-rights-"+name)
		s.assign(t, p, id, s.role(t, "For "+name, all("folder.view", c.permission)...))
		added, _ := s.module(t, token, p, "Added", "", c.status, c.code)
		if c.status == 201 {
			added, _ = s.reviseModule(t, token, p, added, `"name":"Changed"`, 200, "")
			added = s.shelveModule(t, token, p, added, true, 200, "")
			s.shelveModule(t, token, p, added, false, 200, "")
			s.dropModule(t, token, p, added.ID, 204, "")
			s.cycle(t, token, p, "Cycle", "2027-01-01", "2027-01-31", "", 403, "AUTH_FORBIDDEN")
		}
	}
	if !slices.Contains(s.readProject(t, p).Permissions, "module.manage") {
		t.Error("the project does not tell its owner that they may manage modules")
	}

	// There is room for 200 that are not archived.
	for n := range 199 {
		s.newModule(t, p, fmt.Sprintf("Module %d", n))
	}
	_, b := s.module(t, s.owner, p, "One too many", "", 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	s.shelveModule(t, s.owner, p, m, true, 200, "")
	s.newModule(t, p, "Room")
}
