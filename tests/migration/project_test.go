package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"grindstone/tests/support"
)

// project is a project as those who reach it see it.
type project struct {
	ID, Name, Identifier, Description, Icon, Visibility, LeadID, DefaultAssigneeID, TimeZone string
	Features                                                                                 []projectFeature
	Permissions                                                                              []string
	ArchivedAt                                                                               *time.Time
	// WorkflowID is empty without a default.
	WorkflowID           string
	TimeTracking         bool
	CreatedAt, UpdatedAt time.Time
}

type projectFeature struct {
	Key                string
	Enabled, Available bool
}

// newFeatures are those of a new project.
var newFeatures = []projectFeature{
	{"work_items", true, true}, {"cycles", true, true}, {"modules", true, true},
	{"intake", true, true}, {"views", true, false}, {"analytics", true, false},
}

// testProjects creates, finds and changes projects on a server of its own.
func testProjects(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("creation", func(t *testing.T) { testProjectCreation(t, a) })
	t.Run("refused creations", func(t *testing.T) { testRefusedProjects(t, a) })
	t.Run("identifiers", func(t *testing.T) { testProjectIdentifiers(t, a) })
	t.Run("lead and default assignee", func(t *testing.T) { testProjectPeople(t, a) })
	t.Run("settings", func(t *testing.T) { testProjectSettings(t, a) })
	t.Run("features", func(t *testing.T) { testProjectFeatures(t, a) })
	t.Run("lists", func(t *testing.T) { testProjectLists(t, a) })
	t.Run("private", func(t *testing.T) { testPrivateProjects(t, a) })
	t.Run("becoming private", func(t *testing.T) { testProjectRestriction(t, a) })
	t.Run("opening", func(t *testing.T) { testProjectOpening(t, a) })
	t.Run("grants without a meaning in a project", func(t *testing.T) { testProjectReopening(t, a) })
	t.Run("other workspaces", func(t *testing.T) { testProjectIsolation(t, a) })
	t.Run("races", func(t *testing.T) { testProjectRaces(t, a) })
}

// project asks for a project as the owner of token. members are JSON members
// besides the name, which is that of the identifier.
func (s team) project(t *testing.T, token, identifier, members string, status int, code string) (project, []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"name":"`+identifier+`","identifier":"`+identifier+`",`+members, ",") + "}"
	b, _ := apiHTTP(t, s.base, "POST", s.path("projects"), body, token, status, code)
	return decoded[project](t, b), b
}

func testProjectCreation(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-projects")
	seen := a.audited(t)
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":" Atlas ","identifier":"ATL"}`, s.owner, 201, "")
	atlas := decoded[project](t, b)
	want := project{ID: atlas.ID, Name: "Atlas", Identifier: "ATL", Visibility: "workspace", LeadID: s.w.OwnerID, TimeZone: "UTC",
		Features: newFeatures, Permissions: atlas.Permissions, CreatedAt: atlas.CreatedAt, UpdatedAt: atlas.UpdatedAt}
	if !reflect.DeepEqual(atlas, want) || atlas.CreatedAt.IsZero() || atlas.UpdatedAt.IsZero() {
		t.Errorf("created %s, want %+v", b, want)
	}
	if strings.Contains(string(b), "archivedAt") {
		t.Errorf("created %s, want no archivedAt", b)
	}
	if !slices.Contains(atlas.Permissions, "project.update") || slices.Contains(atlas.Permissions, "project.create") {
		t.Errorf("permissions = %v, want those that apply to a project", atlas.Permissions)
	}
	if parsed, err := uuid.Parse(atlas.ID); err != nil || parsed.Version() != 7 {
		t.Errorf("project ID %q is not a UUIDv7", atlas.ID)
	}
	if got := a.state.ProjectNodes(t, atlas.ID); !slices.Equal(got, []string{"list root General"}) {
		t.Errorf("nodes = %q, want the list General at the root alone", got)
	}
	requireAudit(t, a, seen, "project.create", "success "+s.w.ID+` {"name": "Atlas", "identifier": "ATL", "project_id": "`+atlas.ID+`", "visibility": "workspace"}`)
}

// patch asks for changes, written as JSON members, of the project as the owner of
// token last saw it in from.
func (s team) patch(t *testing.T, token string, from project, changes string, status int, code string) (project, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + from.UpdatedAt.Format(time.RFC3339Nano) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("projects/"+from.ID), body, token, status, code)
	return decoded[project](t, b), b
}

// requireProject requires that the owner of token reads the project as want.
func (s team) requireProject(t *testing.T, token string, want project) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+want.ID), "", token, 200, "")
	if got := decoded[project](t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("the project is %+v, want %+v", got, want)
	}
}

// projects returns the identifiers of the projects that the owner of token sees.
// Their number has to be the total.
func (s team) projects(t *testing.T, token string) []string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects"), "", token, 200, "")
	page := decoded[pageOf[project]](t, b)
	identifiers := []string{}
	for _, p := range page.Items {
		identifiers = append(identifiers, p.Identifier)
	}
	if page.Total != len(identifiers) {
		t.Errorf("the list counts %d projects, want its %d", page.Total, len(identifiers))
	}
	return identifiers
}

// requireHidden requires that nothing tells the owner of token about the project:
// neither the list nor its total, and every address answers as an unknown one.
func (s team) requireHidden(t *testing.T, token string, p project) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+unknownID), "", token, 404, "NOT_FOUND")
	unknown := string(b)
	for _, path := range []string{"projects/" + p.ID, "project-addresses/" + p.Identifier} {
		if b, _ := apiHTTP(t, s.base, "GET", s.path(path), "", token, 404, "NOT_FOUND"); string(b) != unknown {
			t.Errorf("%s answers %s, want %s", path, b, unknown)
		}
	}
	if _, b := s.patch(t, token, p, `"name":"Found"`, 404, "NOT_FOUND"); string(b) != unknown {
		t.Errorf("a change answers %s, want %s", b, unknown)
	}
	if got := s.projects(t, token); slices.Contains(got, p.Identifier) {
		t.Errorf("the list shows %v, want it without %s", got, p.Identifier)
	}
}

func testRefusedProjects(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "project-refusing-projects"), a.newTeam(t, "project-refusing-elsewhere")
	atlas, _ := s.project(t, s.owner, "ATL", "", 201, "")
	s.patch(t, s.owner, atlas, `"identifier":"ATLAS"`, 200, "")
	before := a.state.ProjectRows(t)

	t.Run("a taken identifier", func(t *testing.T) {
		// Also the former one, which still leads to its project.
		for _, identifier := range []string{"ATLAS", "ATL"} {
			s.project(t, s.owner, identifier, "", 409, "PROJECT_IDENTIFIER_TAKEN")
		}
	})
	t.Run("malformed", func(t *testing.T) {
		for _, c := range []struct{ body, field string }{
			{`{"name":" ","identifier":"NEW"}`, "name"},
			{`{"name":"` + strings.Repeat("n", 201) + `","identifier":"NEW"}`, "name"},
			{`{"name":"New"}`, "identifier"},
			{`{"name":"New","identifier":"new"}`, "identifier"},
			{`{"name":"New","identifier":"N"}`, "identifier"},
			{`{"name":"New","identifier":"1NEW"}`, "identifier"},
			{`{"name":"New","identifier":"ABCDEFGHIJK"}`, "identifier"},
			{`{"name":"New","identifier":"N-W"}`, "identifier"},
			{`{"name":"New","identifier":"NEW","description":"` + strings.Repeat("d", 2001) + `"}`, "description"},
			{`{"name":"New","identifier":"NEW","icon":"Rocket!"}`, "icon"},
			{`{"name":"New","identifier":"NEW","visibility":"public"}`, "visibility"},
			{`{"name":"New","identifier":"NEW","timeZone":"Asia/Atlantis"}`, "timeZone"},
			{`{"name":"New","identifier":"NEW","timeZone":"Local"}`, "timeZone"},
			{`{"name":"New","identifier":"NEW","timeZone":""}`, "timeZone"},
			{`{"name":"New","identifier":"NEW","listName":" "}`, "listName"},
			{`{"name":"New","identifier":"NEW","leadId":"someone"}`, "leadId"},
			{`{"name":"New","identifier":"NEW","workspace":"x"}`, "workspace"},
		} {
			b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), c.body, s.owner, 400, "VALIDATION_FAILED")
			requireField(t, b, c.field)
		}
	})
	t.Run("without the permission", func(t *testing.T) {
		_, member := s.member(t, "project-refused-member", s.roles(t)["Member"])
		s.project(t, member, "NEW", "", 403, "AUTH_FORBIDDEN")
		s.project(t, other.owner, "NEW", "", 404, "NOT_FOUND")
		s.project(t, a.token, "NEW", "", 403, "AUTH_FORBIDDEN")
		s.project(t, "", "NEW", "", 401, "AUTH_UNAUTHENTICATED")
	})
	t.Run("a failure at the last step", func(t *testing.T) {
		repair := a.state.FailRows(t, "INSERT", "project_nodes")
		defer repair()
		s.project(t, s.owner, "NEW", "", 500, "INTERNAL_ERROR")
	})
	if got := a.state.ProjectRows(t); got != before {
		t.Errorf("refused creations changed the records from %+v to %+v", before, got)
	}
	if got := s.projects(t, s.owner); !slices.Equal(got, []string{"ATLAS"}) {
		t.Errorf("projects = %v, want ATLAS alone", got)
	}

	// The refusals left the identifier free, and another workspace has its own.
	s.project(t, s.owner, "NEW", "", 201, "")
	theirs, _ := other.project(t, other.owner, "ATL", "", 201, "")
	if theirs.ID == atlas.ID {
		t.Errorf("both workspaces have the project %s", theirs.ID)
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("project-addresses/ATL"), "", s.owner, 200, "")
	if got := decoded[project](t, b); got.ID != atlas.ID {
		t.Errorf("ATL leads to %s, want %s of the same workspace", got.ID, atlas.ID)
	}
}

func testProjectIdentifiers(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-identifying")
	created, _ := s.project(t, s.owner, "OLD", "", 201, "")
	s.project(t, s.owner, "RIVAL", "", 201, "")
	seen := a.audited(t)
	renamed, _ := s.patch(t, s.owner, created, `"identifier":"NEW"`, 200, "")
	want := created
	want.Identifier, want.UpdatedAt = "NEW", renamed.UpdatedAt
	if !reflect.DeepEqual(renamed, want) || !renamed.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("renamed to %+v, want only NEW and a later update of %+v", renamed, created)
	}
	requireAudit(t, a, seen, "project.update", "success "+s.w.ID+` {"identifier": "NEW", "project_id": "`+created.ID+`"}`)
	for _, address := range []string{"OLD", "old", "NEW", "New"} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("project-addresses/"+address), "", s.owner, 200, "")
		if got := decoded[project](t, b); !reflect.DeepEqual(got, renamed) {
			t.Errorf("%s leads to %+v, want %+v", address, got, renamed)
		}
	}
	s.patch(t, s.owner, renamed, `"name":"Lost","identifier":"RIVAL"`, 409, "PROJECT_IDENTIFIER_TAKEN")
	s.requireProject(t, s.owner, renamed)
	if back, _ := s.patch(t, s.owner, renamed, `"identifier":"OLD"`, 200, ""); back.ID != created.ID || back.Identifier != "OLD" {
		t.Errorf("returned to %+v, want %s at OLD", back, created.ID)
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("project-addresses/a-b"), "", s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "identifier")
	apiHTTP(t, a.base, "GET", s.path("project-addresses/NOWHERE"), "", s.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("projects/here"), "", s.owner, 400, "BAD_REQUEST")
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects/"+strings.ToUpper(created.ID)), "", s.owner, 200, "")
	if got := decoded[project](t, b); got.ID != created.ID {
		t.Errorf("the ID in capitals leads to %s, want %s", got.ID, created.ID)
	}
}

func testProjectPeople(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-leading")
	guest := s.roles(t)["Guest"]
	colleague, colleagueToken := s.member(t, "project-leading-colleague", guest)
	blind, _ := s.member(t, "project-leading-blind")
	disabled, _ := s.member(t, "project-leading-disabled", guest)
	a.state.SetIdentityEnabled(t, disabled, "staff", false)
	outsider := a.create(t, "project-leading-outsider").ID
	p, _ := s.project(t, s.owner, "LED", `"leadId":"`+strings.ToUpper(colleague)+`","defaultAssigneeId":"`+colleague+`"`, 201, "")
	if p.LeadID != colleague || p.DefaultAssigneeID != colleague {
		t.Errorf("created with %s and %s, want the colleague %s as both", p.LeadID, p.DefaultAssigneeID, colleague)
	}
	if none, _ := s.project(t, s.owner, "NONE", `"leadId":""`, 201, ""); none.LeadID != "" || none.DefaultAssigneeID != "" {
		t.Errorf("created with %q and %q, want nobody", none.LeadID, none.DefaultAssigneeID)
	}

	before := a.state.ProjectRows(t)
	for name, id := range map[string]string{"unknown": unknownID, "outside": outsider, "without access": blind, "disabled": disabled} {
		for _, field := range []string{"leadId", "defaultAssigneeId"} {
			t.Run(name+" as "+field, func(t *testing.T) {
				_, b := s.project(t, s.owner, "BAD", `"`+field+`":"`+id+`"`, 400, "VALIDATION_FAILED")
				requireField(t, b, field)
				_, b = s.patch(t, s.owner, p, `"name":"Lost","`+field+`":"`+id+`"`, 400, "VALIDATION_FAILED")
				requireField(t, b, field)
			})
		}
	}
	if got := a.state.ProjectRows(t); got != before {
		t.Errorf("refused people changed the records from %+v to %+v", before, got)
	}
	s.requireProject(t, s.owner, p)
	// Neither place gives any authority.
	s.patch(t, colleagueToken, p, `"name":"Mine"`, 403, "AUTH_FORBIDDEN")

	t.Run("somebody who loses access stays", func(t *testing.T) {
		s.replace(t, s.owner, s.w.ID, colleague, nil, []workspaceRole{guest}, 200, "")
		p, _ = s.patch(t, s.owner, p, `"name":"Kept","leadId":"`+colleague+`"`, 200, "")
		if p.Name != "Kept" || p.LeadID != colleague || p.DefaultAssigneeID != colleague {
			t.Errorf("changed to %+v, want Kept with the same people", p)
		}
		p, _ = s.patch(t, s.owner, p, `"leadId":""`, 200, "")
		_, b := s.patch(t, s.owner, p, `"leadId":"`+colleague+`"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "leadId")
	})
	t.Run("somebody who leaves is cleared", func(t *testing.T) {
		apiHTTP(t, a.base, "POST", s.path("leave"), "", colleagueToken, 204, "")
		want := p
		want.DefaultAssigneeID = ""
		s.requireProject(t, s.owner, want)
	})
}

func testProjectSettings(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-setting")
	created, _ := s.project(t, s.owner, "SET", `"description":" Plans ","icon":"rocket","timeZone":"Asia/Jakarta","listName":" Backlog "`, 201, "")
	if created.Description != "Plans" || created.Icon != "rocket" || created.TimeZone != "Asia/Jakarta" {
		t.Errorf("created %+v, want Plans with the rocket in Asia/Jakarta", created)
	}
	if got := a.state.ProjectNodes(t, created.ID); !slices.Equal(got, []string{"list root Backlog"}) {
		t.Errorf("nodes = %q, want the list Backlog", got)
	}
	changed, _ := s.patch(t, s.owner, created, `"name":" Settings ","description":"","icon":"","timeZone":"Europe/Paris"`, 200, "")
	want := created
	want.Name, want.Description, want.Icon, want.TimeZone, want.UpdatedAt = "Settings", "", "", "Europe/Paris", changed.UpdatedAt
	if !reflect.DeepEqual(changed, want) {
		t.Errorf("changed to %+v, want %+v", changed, want)
	}
	s.requireProject(t, s.owner, want)

	t.Run("malformed", func(t *testing.T) {
		for changes, field := range map[string]string{
			`"name":" "`: "name", `"identifier":"set"`: "identifier", `"visibility":""`: "visibility", `"icon":"a b"`: "icon",
			`"timeZone":"Asia/Atlantis"`: "timeZone", `"timeZone":""`: "timeZone", `"leadId":"me"`: "leadId", `"archivedAt":null`: "archivedAt",
		} {
			_, b := s.patch(t, s.owner, changed, changes, 400, "VALIDATION_FAILED")
			requireField(t, b, field)
		}
		b, _ := apiHTTP(t, a.base, "PATCH", s.path("projects/"+created.ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "updatedAt")
	})
	t.Run("a stale edit", func(t *testing.T) {
		seen := a.audited(t)
		// Also with values that would be refused for themselves.
		for _, changes := range []string{`"name":"Late"`, `"timeZone":"Asia/Atlantis"`, `"visibility":"private"`} {
			s.patch(t, s.owner, created, changes, 409, "PROJECT_CHANGED")
		}
		requireAudit(t, a, seen, "project.update",
			"failure PROJECT_CHANGED "+s.w.ID+` {"name": "Late", "project_id": "`+created.ID+`"}`,
			"failure PROJECT_CHANGED "+s.w.ID+` {"time_zone": "Asia/Atlantis", "project_id": "`+created.ID+`"}`,
			"failure PROJECT_CHANGED "+s.w.ID+` {"project_id": "`+created.ID+`", "visibility": "private"}`)
		// Only who may change the project learns that there was another change.
		_, member := s.member(t, "project-setting-member", s.roles(t)["Member"])
		s.patch(t, member, created, `"name":"Late"`, 403, "AUTH_FORBIDDEN")
	})
	s.requireProject(t, s.owner, want)
}

func testProjectFeatures(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-featuring")
	p, _ := s.project(t, s.owner, "FEAT", "", 201, "")
	const reordered = `"features":[{"key":"views","enabled":true},{"key":"work_items","enabled":true},{"key":"analytics","enabled":false},` +
		`{"key":"intake","enabled":false},{"key":"cycles","enabled":true},{"key":"modules","enabled":true}]`
	changed, _ := s.patch(t, s.owner, p, reordered, 200, "")
	want := []projectFeature{{"views", true, false}, {"work_items", true, true}, {"analytics", false, false},
		{"intake", false, true}, {"cycles", true, true}, {"modules", true, true}}
	if !slices.Equal(changed.Features, want) {
		t.Errorf("features = %+v, want %+v", changed.Features, want)
	}
	for name, features := range map[string]string{
		"none":    `[]`,
		"missing": `[{"key":"work_items","enabled":true}]`,
		"unknown": strings.TrimPrefix(strings.Replace(reordered, "modules", "pages", 1), `"features":`),
		"twice":   strings.TrimPrefix(strings.Replace(reordered, "modules", "views", 1), `"features":`),
		"more":    strings.TrimPrefix(strings.Replace(reordered, "[", `[{"key":"views","enabled":false},`, 1), `"features":`),
	} {
		t.Run(name, func(t *testing.T) {
			_, b := s.patch(t, s.owner, changed, `"features":`+features, 400, "VALIDATION_FAILED")
			requireField(t, b, "features")
		})
	}
	// Another change leaves them alone.
	named, _ := s.patch(t, s.owner, changed, `"name":"Named"`, 200, "")
	if !slices.Equal(named.Features, want) {
		t.Errorf("features = %+v, want %+v", named.Features, want)
	}
	s.requireProject(t, s.owner, named)
}

func testProjectLists(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-listing")
	if got := s.projects(t, s.owner); len(got) != 0 {
		t.Errorf("projects = %v, want none", got)
	}
	create := func(name, identifier string) project {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"`+name+`","identifier":"`+identifier+`"}`, s.owner, 201, "")
		return decoded[project](t, b)
	}
	create("0002 same", "LATER")
	create("0002 same", "TWIN")
	create("0001 first", "FIRST")
	archived := create("0000 archived", "GONE")
	s.archive(t, s.owner, archived, true, 200, "")
	if got := s.projects(t, s.owner); !slices.Equal(got, []string{"FIRST", "LATER", "TWIN"}) {
		t.Errorf("projects = %v, want 0001, then both 0002 in order of creation", got)
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects?limit=1&page=2&archived=false"), "", s.owner, 200, "")
	if page := decoded[pageOf[project]](t, b); page.Total != 3 || page.Page != 2 || page.Limit != 1 || len(page.Items) != 1 || page.Items[0].Identifier != "LATER" {
		t.Errorf("second page = %s, want LATER alone of 3", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects?archived=true"), "", s.owner, 200, "")
	if page := decoded[pageOf[project]](t, b); page.Total != 1 || len(page.Items) != 1 || page.Items[0].Identifier != "GONE" || page.Items[0].ArchivedAt == nil {
		t.Errorf("archived projects = %s, want GONE with its date", b)
	}
	for query, field := range map[string]string{"limit=101": "limit", "archived=yes": "archived"} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("projects?"+query), "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	_, blind := s.member(t, "project-listing-blind")
	if got := s.projects(t, blind); len(got) != 0 {
		t.Errorf("a member without roles sees %v, want nothing", got)
	}
	a.create(t, "project-listing-stranger")
	stranger := a.signIn(t, "project-listing-stranger").AccessToken
	apiHTTP(t, a.base, "GET", s.path("projects"), "", stranger, 404, "NOT_FOUND")
}

func testPrivateProjects(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-hiding")
	roles := s.roles(t)
	_, member := s.member(t, "project-hiding-member", roles["Member"])
	id, admin := s.member(t, "project-hiding-admin", roles["Admin"])
	open, _ := s.project(t, s.owner, "OPEN", "", 201, "")
	seen := a.audited(t)
	hidden, _ := s.project(t, admin, "HIDE", `"visibility":"private"`, 201, "")
	if hidden.Visibility != "private" || hidden.LeadID != id || !slices.Contains(hidden.Permissions, "project.update") {
		t.Errorf("created %+v, want it private and led by its creator, who can manage it", hidden)
	}
	requireAudit(t, a, seen, "project.create", "success "+s.w.ID+` {"name": "HIDE", "identifier": "HIDE", "project_id": "`+hidden.ID+
		`", "visibility": "private", "copied_role_ids": ["`+roles["Admin"].ID+`"]}`)
	s.requireHeld(t, "project-hiding "+s.w.ID+" Owner", "project-hiding-member "+s.w.ID+" Member", "project-hiding-admin "+s.w.ID+" Admin", "project-hiding-admin "+hidden.ID+" Admin")

	s.requireProject(t, admin, hidden)
	if got := s.projects(t, admin); !slices.Equal(got, []string{"HIDE", "OPEN"}) {
		t.Errorf("the creator sees %v, want both", got)
	}
	// The owner has no way around it either.
	for _, token := range []string{member, s.owner} {
		s.requireHidden(t, token, hidden)
		if got := s.projects(t, token); !slices.Equal(got, []string{"OPEN"}) {
			t.Errorf("others see %v, want OPEN alone", got)
		}
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+open.ID), "", member, 200, "")
	if got := decoded[project](t, b).Permissions; !slices.Equal(got, []string{"folder.view", "folder.create", "folder.update", "list.create", "list.update", "intake.submit",
		"page.view", "page.create", "page.comment", "page.edit", "comment.create", "time_entry.create", "attachment.create", "approval.request", "work_item.view", "work_item.view_field", "work_item.edit_field", "work_item.create",
		"work_item.edit_relationships", "work_item.edit_sub_items", "work_item.archive"}) {
		t.Errorf("a Member may %v, want what the preset grants", got)
	}
	// A private project needs a lead who has access already.
	_, b = s.project(t, admin, "LEAD", `"visibility":"private","leadId":"`+s.w.OwnerID+`"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "leadId")

	t.Run("the creator may not assign roles", func(t *testing.T) {
		_, founder := s.member(t, "project-hiding-founder", s.role(t, "Founder", all("project.create", "folder.view")...))
		before, seen := a.state.ProjectRows(t), a.audited(t)
		s.project(t, founder, "FOUND", `"visibility":"private"`, 403, "AUTH_FORBIDDEN")
		if got := a.state.ProjectRows(t); got != before {
			t.Errorf("the refusal changed the records from %+v to %+v", before, got)
		}
		requireAudit(t, a, seen, "project.create", "failure AUTH_FORBIDDEN "+s.w.ID+` {"name": "FOUND", "identifier": "FOUND", "visibility": "private"}`)
		s.requireHeld(t, "project-hiding "+s.w.ID+" Owner", "project-hiding-member "+s.w.ID+" Member", "project-hiding-admin "+s.w.ID+" Admin",
			"project-hiding-admin "+hidden.ID+" Admin", "project-hiding-founder "+s.w.ID+" Founder")
		s.project(t, founder, "FOUND", "", 201, "")
	})
	t.Run("a role in the project opens it", func(t *testing.T) {
		guest, token := s.member(t, "project-hiding-guest")
		s.requireHidden(t, token, hidden)
		s.replace(t, admin, hidden.ID, guest, []workspaceRole{roles["Guest"]}, nil, 200, "")
		if got := s.projects(t, token); !slices.Equal(got, []string{"HIDE"}) {
			t.Errorf("the guest sees %v, want HIDE alone", got)
		}
		s.patch(t, token, hidden, `"name":"Mine"`, 403, "AUTH_FORBIDDEN")
		s.replace(t, admin, hidden.ID, guest, nil, []workspaceRole{roles["Guest"]}, 200, "")
		s.requireHidden(t, token, hidden)
	})
}

func testProjectRestriction(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-closing")
	roles := s.roles(t)
	memberID, member := s.member(t, "project-closing-member", roles["Member"])
	_, admin := s.member(t, "project-closing-admin", roles["Admin"])
	p, _ := s.project(t, s.owner, "CLOSE", "", 201, "")

	t.Run("needs the right to assign roles", func(t *testing.T) {
		id, editor := s.member(t, "project-closing-editor")
		s.assign(t, p.ID, id, s.role(t, "Editor", all("project.update", "folder.view")...))
		s.patch(t, editor, p, `"visibility":"private"`, 403, "AUTH_FORBIDDEN")
		// Naming what it is already changes nothing.
		p, _ = s.patch(t, editor, p, `"name":"Edited","visibility":"workspace"`, 200, "")
	})
	t.Run("the lead has to keep access", func(t *testing.T) {
		led, _ := s.patch(t, admin, p, `"leadId":"`+memberID+`"`, 200, "")
		_, b := s.patch(t, admin, led, `"visibility":"private"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "leadId")
		apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID), "", member, 200, "")
		s.requireHeld(t, "project-closing "+s.w.ID+" Owner", "project-closing-member "+s.w.ID+" Member", "project-closing-admin "+s.w.ID+" Admin", "project-closing-editor "+p.ID+" Editor")
		p, _ = s.patch(t, admin, led, `"leadId":""`, 200, "")
	})
	p, _ = s.patch(t, admin, p, `"visibility":"private"`, 200, "")
	if p.Visibility != "private" || !slices.Contains(p.Permissions, "membership.assign_roles") {
		t.Errorf("changed to %+v, want it private and still managed by the actor", p)
	}
	s.requireHeld(t, "project-closing "+s.w.ID+" Owner", "project-closing-member "+s.w.ID+" Member", "project-closing-admin "+s.w.ID+" Admin",
		"project-closing-admin "+p.ID+" Admin", "project-closing-editor "+p.ID+" Editor")
	s.requireHidden(t, member, p)
	s.requireHidden(t, s.owner, p)
}

func testProjectOpening(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-opening")
	_, member := s.member(t, "project-opening-member", s.roles(t)["Member"])
	p, _ := s.project(t, s.owner, "OPEN", `"visibility":"private"`, 201, "")
	id, keeper := s.member(t, "project-opening-keeper")
	s.assign(t, p.ID, id, s.role(t, "Keeper", all("project.update", "membership.assign_roles", "folder.view")...))
	held := []string{"project-opening " + s.w.ID + " Owner", "project-opening-member " + s.w.ID + " Member", "project-opening " + p.ID + " Owner", "project-opening-keeper " + p.ID + " Keeper"}

	// The member would receive folder.create, among others.
	seen := a.audited(t)
	s.patch(t, keeper, p, `"name":"Open","visibility":"workspace"`, 403, "DELEGATION_EXCEEDED")
	requireAudit(t, a, seen, "project.update", "failure DELEGATION_EXCEEDED "+s.w.ID+` {"name": "Open", "project_id": "`+p.ID+`", "visibility": "workspace"}`)
	s.requireProject(t, s.owner, p)
	s.requireHidden(t, member, p)
	s.requireHeld(t, held...)

	opened, _ := s.patch(t, s.owner, p, `"visibility":"workspace"`, 200, "")
	if opened.Visibility != "workspace" {
		t.Errorf("opened to %+v, want the visibility workspace", opened)
	}
	apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID), "", member, 200, "")
	s.requireHeld(t, held...)
}

// testProjectReopening opens private projects where somebody would inherit a
// grant that the actor does not hold. It only counts where it means something.
func testProjectReopening(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-reopening")
	roles := s.roles(t)
	_, admin := s.member(t, "project-reopening-admin", roles["Admin"])
	p, _ := s.project(t, admin, "AGAIN", `"visibility":"private"`, 201, "")
	s.requireHidden(t, s.owner, p)
	// The owner may manage roles, and an Admin may not. Neither can in a project.
	p, _ = s.patch(t, admin, p, `"visibility":"workspace"`, 200, "")
	s.requireProject(t, s.owner, p)
	// An assignment of the same grant is still refused there.
	guestID, _ := s.member(t, "project-reopening-guest")
	s.replace(t, admin, p.ID, guestID, []workspaceRole{roles["Owner"]}, nil, 403, "DELEGATION_EXCEEDED")

	// project.delete means nothing in the folders of the project, but does in the
	// project itself.
	for _, name := range []string{"One", "Two", "Three", "Four"} {
		s.folder(t, p, name, "")
	}
	id, keeper := s.member(t, "project-reopening-keeper")
	s.assign(t, p.ID, id, s.role(t, "Keeper", all("project.update", "membership.assign_roles", "folder.view", "folder.create", "folder.update", "folder.delete",
		"list.create", "list.update", "list.delete", "trash.purge", "cycle.manage", "module.manage", "intake.view", "intake.submit", "intake.manage", "intake.triage", "automation.view", "automation.manage", "comment.moderate", "time_entry.create", "time_entry.view_others", "time_entry.edit_others", "recurring_work_item.manage")...))
	for _, permission := range []string{"page.view", "page.create", "page.comment", "page.edit", "page.share", "page.delete", "page.publish", "view.publish", "intake.publish", "comment.create", "attachment.create", "approval.request", "work_item.view", "work_item.view_field", "work_item.edit_field",
		"work_item.create", "work_item.edit_relationships", "work_item.edit_sub_items", "work_item.archive", "work_item.delete"} {
		a.state.AddGrant(t, s.roles(t)["Keeper"].ID, permission, "ALL", "")
	}
	p, _ = s.patch(t, admin, p, `"visibility":"private"`, 200, "")
	s.patch(t, keeper, p, `"visibility":"workspace"`, 403, "DELEGATION_EXCEEDED")
	s.requireHidden(t, s.owner, p)
	a.state.AddGrant(t, s.roles(t)["Keeper"].ID, "project.delete", "ALL", "")
	p, _ = s.patch(t, keeper, p, `"visibility":"workspace"`, 200, "")
	s.requireProject(t, s.owner, p)
	s.requireHeld(t, "project-reopening "+s.w.ID+" Owner", "project-reopening-admin "+s.w.ID+" Admin", "project-reopening-admin "+p.ID+" Admin", "project-reopening-keeper "+p.ID+" Keeper")
}

// testProjectIsolation gives one person everything in a project and in a whole
// workspace. Nothing of it reaches a second workspace they are a member of.
func testProjectIsolation(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "project-isolating"), a.newTeam(t, "project-isolating-elsewhere")
	own, _ := s.project(t, s.owner, "OWN", "", 201, "")
	sibling, _ := s.project(t, s.owner, "SIB", "", 201, "")
	foreign, _ := other.project(t, other.owner, "OWN", "", 201, "")
	id, token := s.member(t, "project-isolated")
	a.state.AddMember(t, other.w.ID, id)
	manager := s.role(t, "Manager", all("project.create", "project.update", "membership.assign_roles", "folder.view")...)

	s.assign(t, own.ID, id, manager)
	if got := s.projects(t, token); !slices.Equal(got, []string{"OWN"}) {
		t.Errorf("the project role shows %v, want OWN alone", got)
	}
	s.requireHidden(t, token, sibling)
	// Creating projects counts in the whole workspace only.
	s.project(t, token, "MORE", "", 403, "AUTH_FORBIDDEN")
	own, _ = s.patch(t, token, own, `"name":"Managed"`, 200, "")

	s.assign(t, s.w.ID, id, manager)
	s.patch(t, token, sibling, `"name":"Managed"`, 200, "")
	for _, p := range []project{own, foreign} {
		b, _ := apiHTTP(t, a.base, "GET", other.path("projects/"+p.ID), "", token, 404, "NOT_FOUND")
		if strings.Contains(string(b), "OWN") {
			t.Errorf("the refusal %s names the project", b)
		}
	}
	other.requireHidden(t, token, foreign)
	other.project(t, token, "MORE", "", 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("projects/"+foreign.ID), "", token, 404, "NOT_FOUND")
	s.patch(t, token, foreign, `"name":"Taken"`, 404, "NOT_FOUND")
	other.requireProject(t, other.owner, foreign)

	t.Run("a right without a view", func(t *testing.T) {
		id, token := s.member(t, "project-isolated-blind")
		s.assign(t, own.ID, id, s.role(t, "Blind", all("project.update")...))
		s.requireHidden(t, token, own)
	})
}

func testProjectRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "project-racing-projects")
	// both runs two requests that meet at the locked workspace.
	both := func(t *testing.T, method, path string, bodies [2]string) []int {
		t.Helper()
		release := a.state.HoldRow(t, "workspaces", s.w.ID)
		statuses := make([]int, 2)
		var wg sync.WaitGroup
		for i := range statuses {
			wg.Go(func() {
				var err error
				if statuses[i], _, err = sendHTTP(t.Context(), a.base, method, s.path(path), bodies[i], s.owner); err != nil {
					t.Error(err)
				}
			})
		}
		a.state.AwaitBlocked(t, 2)
		release()
		wg.Wait()
		slices.Sort(statuses)
		return statuses
	}
	for round := range 3 {
		before := a.state.ProjectRows(t)
		body := fmt.Sprintf(`{"name":"Contested","identifier":"RACE%d"}`, round)
		if got := both(t, "POST", "projects", [2]string{body, body}); !slices.Equal(got, []int{201, 409}) {
			t.Fatalf("round %d: creations = %v, want one 201 and one 409", round, got)
		}
		want := support.ProjectRows{Projects: before.Projects + 1, Identifiers: before.Identifiers + 1, Nodes: before.Nodes + 1, Scopes: before.Scopes + 1}
		if got := a.state.ProjectRows(t); got != want {
			t.Errorf("round %d: records = %+v, want %+v", round, got, want)
		}
	}
	p, _ := s.project(t, s.owner, "EDIT", "", 201, "")
	edit := `{"updatedAt":"` + p.UpdatedAt.Format(time.RFC3339Nano) + `","name":"Edited"}`
	if got := both(t, "PATCH", "projects/"+p.ID, [2]string{edit, edit}); !slices.Equal(got, []int{200, 409}) {
		t.Errorf("edits from one state = %v, want one 200 and one 409", got)
	}
}
