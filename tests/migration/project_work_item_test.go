package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// label is a label of a project as those who reach the project see it.
type label struct {
	ID, Name, Color      string
	CreatedAt, UpdatedAt time.Time
}

// projectOffer is what the work items of a project can be.
type projectOffer struct {
	Restricted bool
	Types      []struct {
		workItemChoice
		IsAvailable bool
	}
	Priorities      []workItemChoice
	Labels          []label
	EstimationScale *estimationScale
	UpdatedAt       time.Time
}

// available returns the names of the types that the project offers, in order.
func (s projectOffer) available() []string {
	names := []string{}
	for _, c := range s.Types {
		if c.IsAvailable {
			names = append(names, c.Name)
		}
	}
	return names
}

// testProjectWorkItems selects the types and edits the labels of projects on a server of
// its own.
func testProjectWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a new project", func(t *testing.T) { testNewProjectOffers(t, a) })
	t.Run("type selection", func(t *testing.T) { testTypeSelection(t, a) })
	t.Run("the only type", func(t *testing.T) { testOnlyType(t, a) })
	t.Run("labels", func(t *testing.T) { testLabels(t, a) })
	t.Run("the most labels", func(t *testing.T) { testLabelLimit(t, a) })
	t.Run("who may use the operations", func(t *testing.T) { testProjectWorkItemAuthority(t, a) })
	t.Run("an archived project", func(t *testing.T) { testArchivedWorkItemSettings(t, a) })
	t.Run("races", func(t *testing.T) { testProjectWorkItemRaces(t, a) })
}

// offers returns what the work items of the project can be.
func (s team) offers(t *testing.T, projectID string) projectOffer {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+projectID+"/work-item-settings"), "", s.owner, 200, "")
	return decoded[projectOffer](t, b)
}

// restrictTypes asks for the restriction of the project to these types as the owner of
// token, who last saw the project at from.
func (s team) restrictTypes(t *testing.T, token, projectID string, from time.Time, ids []string, status int, code string) (projectOffer, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + written(from) + `","restricted":true,"typeIds":` + jsonList(ids) + `}`
	b, _ := apiHTTP(t, s.base, "PUT", s.path("projects/"+projectID+"/work-item-types"), body, token, status, code)
	return decoded[projectOffer](t, b), b
}

// label asks for a new label as the owner of token. body is the whole request.
func (s team) label(t *testing.T, token, projectID, body string, status int, code string) (label, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("projects/"+projectID+"/labels"), body, token, status, code)
	return decoded[label](t, b), b
}

// relabel asks for changes, written as JSON members, of the label that the owner of token
// last saw in from.
func (s team) relabel(t *testing.T, token, projectID string, from label, changes string, status int, code string) (label, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + written(from.UpdatedAt) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("projects/"+projectID+"/labels/"+from.ID), body, token, status, code)
	return decoded[label](t, b), b
}

func (s team) unlabel(t *testing.T, token, projectID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("projects/"+projectID+"/labels/"+id), "", token, status, code)
}

func testNewProjectOffers(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "offering")
	p, _ := s.project(t, s.owner, "OPEN", "", 201, "")
	got := s.offers(t, p.ID)
	if got.Restricted || !slices.Equal(got.available(), []string{"Task", "Bug", "Feature", "Epic", "Improvement", "Research"}) {
		t.Errorf("offers %+v, want all six types without a restriction", got)
	}
	if !reflect.DeepEqual(unidentified(got.Priorities), seededPriorities) || len(got.Labels) != 0 || !got.UpdatedAt.Equal(p.UpdatedAt) {
		t.Errorf("offers %+v, want the five priorities, no label and the update of the project", got)
	}
	// Without a restriction it also offers what comes later, and shows another rank.
	s.choice(t, typeCatalog, s.owner, `{"name":"Incident","color":"#0091ff"}`, 201, "")
	blocker, _ := s.choice(t, priorityCatalog, s.owner, `{"name":"Blocker","color":"#0091ff"}`, 201, "")
	ids := choiceIDs(got.Priorities)
	s.rank(t, priorityCatalog, s.owner, append([]string{blocker.ID}, ids...), append(slices.Clone(ids), blocker.ID), 200, "")
	later := s.offers(t, p.ID)
	if !slices.Contains(later.available(), "Incident") {
		t.Errorf("offers %v, want Incident too", later.available())
	}
	if later.Priorities[0].Name != "Blocker" || later.Priorities[1].Name != "Urgent" {
		t.Errorf("priorities = %+v, want Blocker ahead of Urgent", later.Priorities)
	}
}

func testTypeSelection(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "selecting-types"), a.newTeam(t, "selecting-types-elsewhere")
	p, _ := s.project(t, s.owner, "SOME", "", 201, "")
	untouched, _ := s.project(t, s.owner, "ALL", "", 201, "")
	types := s.choices(t, typeCatalog)
	task, bug, epic := types[0].ID, types[1].ID, types[3].ID
	seen := a.audited(t)
	// The order and the case of the IDs say nothing.
	saved, b := s.restrictTypes(t, s.owner, p.ID, p.UpdatedAt, []string{strings.ToUpper(bug), task}, 200, "")
	if !saved.Restricted || !slices.Equal(saved.available(), []string{"Task", "Bug"}) || len(saved.Types) != 6 || !saved.UpdatedAt.After(p.UpdatedAt) {
		t.Errorf("restricted to %s, want Task and Bug of six types and a later update", b)
	}
	if got := s.offers(t, p.ID); !reflect.DeepEqual(got, saved) {
		t.Errorf("offers %+v after a reload, want %+v", got, saved)
	}
	if got := s.offers(t, untouched.ID); got.Restricted || len(got.available()) != 6 {
		t.Errorf("the other project offers %v, want all six", got.available())
	}
	// A restriction leaves out what comes later, and a deleted type.
	s.choice(t, typeCatalog, s.owner, `{"name":"Incident","color":"#0091ff"}`, 201, "")
	s.dropChoice(t, typeCatalog, s.owner, bug, 204, "")
	if got := s.offers(t, p.ID); !slices.Equal(got.available(), []string{"Task"}) {
		t.Errorf("offers %v, want Task alone", got.available())
	}

	s.restrictTypes(t, s.owner, p.ID, p.UpdatedAt, []string{epic}, 409, "PROJECT_CHANGED")
	foreign := other.choices(t, typeCatalog)[0].ID
	for _, ids := range [][]string{{}, {unknownID}, {task, foreign}, {bug}, {"task"}, {task, task}} {
		_, b := s.restrictTypes(t, s.owner, p.ID, saved.UpdatedAt, ids, 400, "VALIDATION_FAILED")
		requireFieldOrItem(t, b, "typeIds")
	}
	open := func(members string, status int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PUT", s.path("projects/"+p.ID+"/work-item-types"), `{"updatedAt":"`+written(saved.UpdatedAt)+`",`+members+`}`, s.owner, status, code)
		return b
	}
	requireField(t, open(`"restricted":false,"typeIds":["`+task+`"]`, 400, "VALIDATION_FAILED"), "typeIds")
	requireField(t, open(`"typeIds":["`+task+`"]`, 400, "VALIDATION_FAILED"), "restricted")
	if got := s.offers(t, p.ID); !slices.Equal(got.available(), []string{"Task"}) || !got.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Errorf("offers %+v after the refusals, want Task as before", got)
	}
	if got := decoded[projectOffer](t, open(`"restricted":false`, 200, "")); got.Restricted || len(got.available()) != 6 {
		t.Errorf("offers %+v, want every type again", got)
	}
	details := func(ids ...string) string {
		return ` {"type_ids": ` + spaced(slices.Sorted(slices.Values(ids))) + `, "project_id": "` + p.ID + `", "restricted": true}`
	}
	refused := "failure INVALID_TYPE_SELECTION " + s.w.ID
	requireAudit(t, a, seen, "project.work_item_types_select",
		"success "+s.w.ID+details(task, bug), "failure PROJECT_CHANGED "+s.w.ID+details(epic),
		refused+details(), refused+details(unknownID), refused+details(task, foreign), refused+details(bug),
		refused+strings.Replace(details(task), "true", "false", 1),
		"success "+s.w.ID+strings.Replace(details(), "true", "false", 1))
}

// testOnlyType keeps a restricted project from losing its last type.
func testOnlyType(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "only-type")
	p, _ := s.project(t, s.owner, "ONE", "", 201, "")
	types := s.choices(t, typeCatalog)
	only := types[0]
	s.restrictTypes(t, s.owner, p.ID, p.UpdatedAt, []string{only.ID}, 200, "")
	seen := a.audited(t)
	s.dropChoice(t, typeCatalog, s.owner, only.ID, 409, "WORK_ITEM_TYPE_IN_USE")
	// The project can come back from the Trash.
	deletion := s.discard(t, s.owner, "project", p.ID)
	s.dropChoice(t, typeCatalog, s.owner, only.ID, 409, "WORK_ITEM_TYPE_IN_USE")
	s.requireChoices(t, typeCatalog, types...)
	refused := "failure WORK_ITEM_TYPE_IN_USE " + s.w.ID + ` {"name": "Task", "type_id": "` + only.ID + `"}`
	requireAudit(t, a, seen, "work_item_type.delete", refused, refused)
	s.purge(t, s.owner, deletion, 204, "")
	s.dropChoice(t, typeCatalog, s.owner, only.ID, 204, "")
}

func testLabels(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "labelling")
	p, _ := s.project(t, s.owner, "ONE", "", 201, "")
	other, _ := s.project(t, s.owner, "TWO", "", 201, "")
	seen := a.audited(t)
	frontend, _ := s.label(t, s.owner, p.ID, `{"name":" Frontend ","color":"#0091ff"}`, 201, "")
	want := label{ID: frontend.ID, Name: "Frontend", Color: "#0091ff", CreatedAt: frontend.CreatedAt, UpdatedAt: frontend.UpdatedAt}
	if frontend != want || frontend.ID == "" || frontend.CreatedAt.IsZero() || frontend.UpdatedAt.IsZero() {
		t.Errorf("created %+v, want %+v with an ID and dates", frontend, want)
	}
	backend, _ := s.label(t, s.owner, p.ID, `{"name":"Backend","color":"#000000"}`, 201, "")
	s.label(t, s.owner, p.ID, `{"name":"Backend","color":"#0091ff"}`, 409, "LABEL_NAME_TAKEN")
	// Another project can use the same name, and its labels stay its own.
	theirs, _ := s.label(t, s.owner, other.ID, `{"name":"Backend","color":"#ffffff"}`, 201, "")
	requireLabels := func(projectID string, want ...label) {
		t.Helper()
		if got := s.offers(t, projectID).Labels; !slices.Equal(got, want) {
			t.Errorf("labels = %+v, want %+v", got, want)
		}
	}
	requireLabels(p.ID, backend, frontend)
	requireLabels(other.ID, theirs)
	s.relabel(t, s.owner, p.ID, theirs, `"name":"Taken"`, 404, "NOT_FOUND")
	s.unlabel(t, s.owner, p.ID, theirs.ID, 404, "NOT_FOUND")

	changed, _ := s.relabel(t, s.owner, p.ID, backend, `"name":"API","color":"#111111"`, 200, "")
	if changed.ID != backend.ID || changed.Name != "API" || changed.Color != "#111111" || !changed.UpdatedAt.After(backend.UpdatedAt) {
		t.Errorf("changed to %+v, want API in #111111 with a later update", changed)
	}
	s.relabel(t, s.owner, p.ID, backend, `"name":"Frontend"`, 409, "LABEL_CHANGED")
	s.relabel(t, s.owner, p.ID, changed, `"name":"Frontend"`, 409, "LABEL_NAME_TAKEN")
	for body, field := range map[string]string{`{"color":"#0091ff"}`: "name", `{"name":"New"}`: "color", `{"name":"New","color":"blue"}`: "color",
		`{"name":"` + strings.Repeat("n", 101) + `","color":"#0091ff"}`: "name"} {
		_, b := s.label(t, s.owner, p.ID, body, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	requireLabels(p.ID, changed, frontend)
	s.unlabel(t, s.owner, p.ID, frontend.ID, 204, "")
	s.unlabel(t, s.owner, p.ID, frontend.ID, 404, "NOT_FOUND")
	requireLabels(p.ID, changed)
	requireLabels(other.ID, theirs)
	// Labels are no part of the project that an edit of it starts from.
	s.requireProject(t, s.owner, p)
	inProject := `, "project_id": "` + p.ID + `"}`
	requireAudit(t, a, seen, "label.delete",
		"failure NOT_FOUND "+s.w.ID+` {"label_id": "`+theirs.ID+`"`+inProject,
		"success "+s.w.ID+` {"name": "Frontend", "label_id": "`+frontend.ID+`"`+inProject,
		"failure NOT_FOUND "+s.w.ID+` {"label_id": "`+frontend.ID+`"`+inProject)
	requireAudit(t, a, seen, "label.update",
		"failure NOT_FOUND "+s.w.ID+` {"name": "Taken", "label_id": "`+theirs.ID+`"`+inProject,
		"success "+s.w.ID+` {"name": "API", "color": "#111111", "label_id": "`+backend.ID+`"`+inProject,
		"failure LABEL_CHANGED "+s.w.ID+` {"name": "Frontend", "label_id": "`+backend.ID+`"`+inProject,
		"failure LABEL_NAME_TAKEN "+s.w.ID+` {"name": "Frontend", "label_id": "`+backend.ID+`"`+inProject)
}

func testLabelLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "label-limiting")
	p, _ := s.project(t, s.owner, "FULL", "", 201, "")
	for i := range 500 {
		s.label(t, s.owner, p.ID, fmt.Sprintf(`{"name":"Label %d","color":"#0091ff"}`, i), 201, "")
	}
	_, b := s.label(t, s.owner, p.ID, `{"name":"One more","color":"#0091ff"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
}

func testProjectWorkItemAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "settings-permitting"), a.newTeam(t, "settings-elsewhere")
	p, _ := s.project(t, s.owner, "OWN", "", 201, "")
	secret, _ := s.project(t, s.owner, "SECRET", `"visibility":"private"`, 201, "")
	existing, _ := s.label(t, s.owner, p.ID, `{"name":"Kept","color":"#0091ff"}`, 201, "")
	types := choiceIDs(s.choices(t, typeCatalog))
	attempt := func(t *testing.T, s team, token, projectID string, status int, code string) {
		t.Helper()
		s.restrictTypes(t, token, projectID, p.UpdatedAt, types[:1], status, code)
		s.label(t, token, projectID, `{"name":"Refused","color":"#0091ff"}`, status, code)
		s.relabel(t, token, projectID, existing, `"name":"Refused"`, status, code)
		s.unlabel(t, token, projectID, existing.ID, status, code)
	}
	read := func(t *testing.T, s team, token, projectID string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("projects/"+projectID+"/work-item-settings"), "", token, status, code)
	}
	before := s.offers(t, p.ID)

	t.Run("a member who only sees the project", func(t *testing.T) {
		// The right to configure the workspace is none in its projects.
		_, token := s.member(t, "settings-configurer", s.role(t, "Configurer", all("folder.view", "work_item.configure")...))
		attempt(t, s, token, p.ID, 403, "AUTH_FORBIDDEN")
		read(t, s, token, p.ID, 200, "")
	})
	t.Run("out of reach", func(t *testing.T) {
		_, blank := s.member(t, "settings-blank")
		_, editor := s.member(t, "settings-editor", s.role(t, "Editor", all("folder.view", "project.update")...))
		for token, projectID := range map[string]string{blank: p.ID, editor: secret.ID, s.owner: unknownID, other.owner: p.ID} {
			attempt(t, s, token, projectID, 404, "NOT_FOUND")
			read(t, s, token, projectID, 404, "NOT_FOUND")
		}
		attempt(t, other, other.owner, p.ID, 404, "NOT_FOUND")
		read(t, other, other.owner, p.ID, 404, "NOT_FOUND")
	})
	t.Run("not as Staff", func(t *testing.T) {
		attempt(t, s, a.token, p.ID, 403, "AUTH_FORBIDDEN")
		read(t, s, a.token, p.ID, 403, "AUTH_FORBIDDEN")
		attempt(t, s, "", p.ID, 401, "AUTH_UNAUTHENTICATED")
	})
	t.Run("malformed addresses", func(t *testing.T) {
		read(t, s, s.owner, "own", 400, "BAD_REQUEST")
		s.unlabel(t, s.owner, p.ID, "kept", 400, "BAD_REQUEST")
	})
	if got := s.offers(t, p.ID); !reflect.DeepEqual(got, before) {
		t.Errorf("offers %+v after the refusals, want %+v", got, before)
	}

	t.Run("a lead of the project alone", func(t *testing.T) {
		id, token := s.member(t, "settings-lead")
		s.assign(t, p.ID, id, s.role(t, "Lead", all("folder.view", "project.update")...))
		s.restrictTypes(t, token, p.ID, p.UpdatedAt, types[:1], 200, "")
		s.label(t, token, p.ID, `{"name":"New","color":"#0091ff"}`, 201, "")
		s.relabel(t, token, p.ID, existing, `"name":"Renamed"`, 200, "")
		s.unlabel(t, token, p.ID, existing.ID, 204, "")
	})
}

func testArchivedWorkItemSettings(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "settings-archived")
	p, _ := s.project(t, s.owner, "OLD", "", 201, "")
	kept, _ := s.label(t, s.owner, p.ID, `{"name":"Kept","color":"#0091ff"}`, 201, "")
	archived := s.archive(t, s.owner, p, true, 200, "")
	s.restrictTypes(t, s.owner, p.ID, archived.UpdatedAt, choiceIDs(s.choices(t, typeCatalog)), 409, "PROJECT_ARCHIVED")
	s.label(t, s.owner, p.ID, `{"name":"New","color":"#0091ff"}`, 409, "PROJECT_ARCHIVED")
	s.relabel(t, s.owner, p.ID, kept, `"name":"New"`, 409, "PROJECT_ARCHIVED")
	s.unlabel(t, s.owner, p.ID, kept.ID, 409, "PROJECT_ARCHIVED")
	if got := s.offers(t, p.ID); got.Restricted || !slices.Equal(got.Labels, []label{kept}) {
		t.Errorf("offers %+v, want the label alone", got)
	}
}

func testProjectWorkItemRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "settings-racing")
	p, _ := s.project(t, s.owner, "RACE", "", 201, "")
	types := s.choices(t, typeCatalog)
	path := "projects/" + p.ID + "/"
	selecting := func(id string) sent {
		return sent{"PUT", path + "work-item-types", `{"updatedAt":"` + written(p.UpdatedAt) + `","restricted":true,"typeIds":["` + id + `"]}`}
	}
	if got := s.race(t, [2]sent{selecting(types[0].ID), selecting(types[1].ID)}); got != [2]int{200, 409} {
		t.Errorf("selections from one state = %v, want 200 and 409", got)
	}
	// Whichever comes second finds what the first one did.
	p.UpdatedAt = s.offers(t, p.ID).UpdatedAt
	if got := s.race(t, [2]sent{selecting(types[2].ID), {"DELETE", "work-item-types/" + types[2].ID, ""}}); got != [2]int{200, 409} {
		t.Errorf("a selection and a deletion of its type = %v, want 200 and 409", got)
	}
	p.UpdatedAt = s.offers(t, p.ID).UpdatedAt
	if got := s.race(t, [2]sent{{"DELETE", "work-item-types/" + types[3].ID, ""}, selecting(types[3].ID)}); got != [2]int{204, 400} {
		t.Errorf("a deletion and a selection of the type = %v, want 204 and 400", got)
	}
	labelling := sent{"POST", path + "labels", `{"name":"Contested","color":"#0091ff"}`}
	if got := s.race(t, [2]sent{labelling, labelling}); got != [2]int{201, 409} {
		t.Errorf("creations of a label = %v, want 201 and 409", got)
	}
}
