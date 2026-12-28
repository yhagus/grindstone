package migration_test

import (
	"fmt"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// workItemChoice is a work item type or priority as every member of its workspace
// sees it. A priority has no description.
type workItemChoice struct {
	ID, Name, Icon, Color, Description string
	CreatedAt, UpdatedAt               time.Time
}

// choiceCatalog is what the types and the priorities of a workspace do not share.
type choiceCatalog struct {
	// path is where they are, code starts their error codes, and event the names of
	// their audit events, whose details have the ID under key.
	path, code, event, key string
	// seeded are those of a new workspace, without their IDs and dates.
	seeded []workItemChoice
	limit  int
}

var (
	seededTypes = []workItemChoice{
		{Name: "Task", Icon: "list-checks", Color: "#3451b2"},
		{Name: "Bug", Icon: "bug", Color: "#c62a2f"},
		{Name: "Feature", Icon: "star", Color: "#299764"},
		{Name: "Epic", Icon: "layers", Color: "#5a43d6"},
		{Name: "Improvement", Icon: "wrench", Color: "#0880ea"},
		{Name: "Research", Icon: "lightbulb", Color: "#ffc53d"},
	}
	seededPriorities = []workItemChoice{
		{Name: "Urgent", Icon: "octagon-alert", Color: "#c62a2f"},
		{Name: "High", Icon: "signal-high", Color: "#ed5f00"},
		{Name: "Medium", Icon: "signal-medium", Color: "#ffc53d"},
		{Name: "Low", Icon: "signal-low", Color: "#3451b2"},
		{Name: "None", Icon: "minus", Color: "#646464"},
	}
	typeCatalog     = choiceCatalog{"work-item-types", "WORK_ITEM_TYPE", "work_item_type", "type_id", seededTypes, 100}
	priorityCatalog = choiceCatalog{"work-item-priorities", "WORK_ITEM_PRIORITY", "work_item_priority", "priority_id", seededPriorities, 50}
)

// testWorkItemCatalogs customizes the types and priorities of workspaces on a server
// of its own.
func testWorkItemCatalogs(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	for _, c := range []choiceCatalog{typeCatalog, priorityCatalog} {
		t.Run(c.path, func(t *testing.T) {
			t.Run("creation", func(t *testing.T) { testChoiceCreation(t, a, c) })
			t.Run("changes", func(t *testing.T) { testChoiceChanges(t, a, c) })
			t.Run("order", func(t *testing.T) { testChoiceOrder(t, a, c) })
			t.Run("deletion", func(t *testing.T) { testChoiceDeletion(t, a, c) })
			t.Run("a second seed", func(t *testing.T) { testCustomizedChoices(t, a, c) })
			t.Run("refused requests", func(t *testing.T) { testRefusedCatalogChoices(t, a, c) })
			t.Run("the most", func(t *testing.T) { testChoiceLimit(t, a, c) })
			t.Run("who may use the operations", func(t *testing.T) { testChoiceAuthority(t, a, c) })
			t.Run("races", func(t *testing.T) { testChoiceRaces(t, a, c) })
		})
	}
	t.Run("descriptions", func(t *testing.T) { testTypeDescriptions(t, a) })
	t.Run("their settings as a favorite", func(t *testing.T) { testFavoriteWorkItemSettings(t, a) })
}

// choices returns those of the workspace, in their order.
func (s team) choices(t *testing.T, c choiceCatalog) []workItemChoice {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(c.path), "", s.owner, 200, "")
	return decoded[[]workItemChoice](t, b)
}

// requireChoices requires exactly these in this order.
func (s team) requireChoices(t *testing.T, c choiceCatalog, want ...workItemChoice) {
	t.Helper()
	if got := s.choices(t, c); !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %+v, want %+v", c.path, got, want)
	}
}

// choice asks for a new one as the owner of token. body is the whole request.
func (s team) choice(t *testing.T, c choiceCatalog, token, body string, status int, code string) (workItemChoice, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path(c.path), body, token, status, code)
	return decoded[workItemChoice](t, b), b
}

// rechoose asks for changes, written as JSON members, of the one that the owner of
// token last saw in from.
func (s team) rechoose(t *testing.T, c choiceCatalog, token string, from workItemChoice, changes string, status int, code string) (workItemChoice, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + written(from.UpdatedAt) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path(c.path+"/"+from.ID), body, token, status, code)
	return decoded[workItemChoice](t, b), b
}

// rank asks for the order ids as the owner of token, who last saw expected.
func (s team) rank(t *testing.T, c choiceCatalog, token string, ids, expected []string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path(c.path+"/order"), orderBody(ids, expected), token, status, code)
	return b
}

func (s team) dropChoice(t *testing.T, c choiceCatalog, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path(c.path+"/"+id), "", token, status, code)
}

func choiceIDs(choices []workItemChoice) []string {
	ids := []string{}
	for _, c := range choices {
		ids = append(ids, c.ID)
	}
	return ids
}

// unidentified returns the choices as the seeded ones are described.
func unidentified(choices []workItemChoice) []workItemChoice {
	described := slices.Clone(choices)
	for i := range described {
		described[i].ID, described[i].CreatedAt, described[i].UpdatedAt = "", time.Time{}, time.Time{}
	}
	return described
}

func testChoiceCreation(t *testing.T, a identityAdmin, c choiceCatalog) {
	s := a.newTeam(t, "creating-"+c.path)
	seeded, seen := s.choices(t, c), a.audited(t)
	if !reflect.DeepEqual(unidentified(seeded), c.seeded) {
		t.Fatalf("a new workspace has %+v, want %+v", seeded, c.seeded)
	}
	for _, choice := range seeded {
		if parsed, err := uuid.Parse(choice.ID); err != nil || parsed.Version() != 7 || choice.CreatedAt.IsZero() || choice.UpdatedAt.IsZero() {
			t.Errorf("%+v, want a UUIDv7 and its dates", choice)
		}
	}
	blocker, b := s.choice(t, c, s.owner, `{"name":" Blocker ","icon":"flag","color":"#0091ff"}`, 201, "")
	want := workItemChoice{ID: blocker.ID, Name: "Blocker", Icon: "flag", Color: "#0091ff", CreatedAt: blocker.CreatedAt, UpdatedAt: blocker.UpdatedAt}
	if blocker != want || blocker.ID == "" {
		t.Errorf("created %s, want %+v", b, want)
	}
	plain, _ := s.choice(t, c, s.owner, `{"name":"Plain","color":"#000000"}`, 201, "")
	if plain.Icon != "" {
		t.Errorf("created with the icon %q, want the default one", plain.Icon)
	}
	s.choice(t, c, s.owner, `{"name":"Blocker","color":"#000000"}`, 409, c.code+"_NAME_TAKEN")
	s.requireChoices(t, c, append(slices.Clone(seeded), blocker, plain)...)
	requireAudit(t, a, seen, c.event+".create",
		"success "+s.w.ID+` {"icon": "flag", "name": "Blocker", "color": "#0091ff", "`+c.key+`": "`+blocker.ID+`"}`,
		"success "+s.w.ID+` {"icon": "", "name": "Plain", "color": "#000000", "`+c.key+`": "`+plain.ID+`"}`,
		"failure "+c.code+"_NAME_TAKEN "+s.w.ID+` {"icon": "", "name": "Blocker", "color": "#000000"}`)
}

func testChoiceChanges(t *testing.T, a identityAdmin, c choiceCatalog) {
	s := a.newTeam(t, "changing-"+c.path)
	seeded, seen := s.choices(t, c), a.audited(t)
	first := seeded[0]
	renamed, _ := s.rechoose(t, c, s.owner, first, `"name":" Utama ","icon":"rocket","color":"#ffffff"`, 200, "")
	want := first
	want.Name, want.Icon, want.Color, want.UpdatedAt = "Utama", "rocket", "#ffffff", renamed.UpdatedAt
	if renamed != want || !renamed.UpdatedAt.After(first.UpdatedAt) {
		t.Errorf("changed to %+v, want %+v with a later update", renamed, want)
	}
	current := append([]workItemChoice{renamed}, seeded[1:]...)
	s.requireChoices(t, c, current...)

	// Also with a name that would be refused for itself.
	taken := seeded[1].Name
	s.rechoose(t, c, s.owner, first, `"name":"`+taken+`"`, 409, c.code+"_CHANGED")
	s.rechoose(t, c, s.owner, renamed, `"name":"`+taken+`","color":"#000000"`, 409, c.code+"_NAME_TAKEN")
	s.requireChoices(t, c, current...)
	requireAudit(t, a, seen, c.event+".update",
		"success "+s.w.ID+` {"icon": "rocket", "name": "Utama", "color": "#ffffff", "`+c.key+`": "`+first.ID+`"}`,
		"failure "+c.code+"_CHANGED "+s.w.ID+` {"name": "`+taken+`", "`+c.key+`": "`+first.ID+`"}`,
		"failure "+c.code+"_NAME_TAKEN "+s.w.ID+` {"name": "`+taken+`", "color": "#000000", "`+c.key+`": "`+first.ID+`"}`)
	// A client can write the ID in capitals, and an empty icon is the default one.
	renamed.ID = strings.ToUpper(renamed.ID)
	if again, _ := s.rechoose(t, c, s.owner, renamed, `"icon":""`, 200, ""); again.ID != first.ID || again.Icon != "" || again.Name != "Utama" {
		t.Errorf("changed to %+v, want Utama without an icon", again)
	}
}

func testChoiceOrder(t *testing.T, a identityAdmin, c choiceCatalog) {
	s, other := a.newTeam(t, "ordering-"+c.path), a.newTeam(t, "ordering-elsewhere-"+c.path)
	seeded := s.choices(t, c)
	blocker, _ := s.choice(t, c, s.owner, `{"name":"Blocker","color":"#0091ff"}`, 201, "")
	seen := a.audited(t)
	ids := append(choiceIDs(seeded), blocker.ID)
	ranked := append([]string{blocker.ID}, choiceIDs(seeded)...)
	b := s.rank(t, c, s.owner, append([]string{strings.ToUpper(blocker.ID)}, choiceIDs(seeded)...), ids, 200, "")
	// An order changes nothing else, so an edit that started before still applies.
	want := append([]workItemChoice{blocker}, seeded...)
	if got := decoded[[]workItemChoice](t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("arranged as %s, want %+v", b, want)
	}
	s.requireChoices(t, c, want...)

	s.rank(t, c, s.owner, ids, ids, 409, c.code+"_CHANGED")
	foreign := other.choices(t, c)[0].ID
	for _, incomplete := range [][]string{{}, ranked[1:], append(slices.Clone(ranked), unknownID), append(slices.Clone(ranked[1:]), foreign),
		append(slices.Clone(ranked[1:]), strings.ToUpper(ranked[1])), {"first"}} {
		requireFieldOrItem(t, s.rank(t, c, s.owner, incomplete, ranked, 400, "VALIDATION_FAILED"), "ids")
	}
	s.requireChoices(t, c, want...)
	key := c.key + "s"
	requireAudit(t, a, seen, c.event+".reorder",
		"success "+s.w.ID+` {"`+key+`": `+spaced(ranked)+`}`,
		"failure "+c.code+"_CHANGED "+s.w.ID+` {"`+key+`": `+spaced(ids)+`}`,
		"failure INCOMPLETE_CHOICE_ORDER "+s.w.ID+` {"`+key+`": []}`,
		"failure INCOMPLETE_CHOICE_ORDER "+s.w.ID+` {"`+key+`": `+spaced(ranked[1:])+`}`,
		"failure INCOMPLETE_CHOICE_ORDER "+s.w.ID+` {"`+key+`": `+spaced(append(slices.Clone(ranked), unknownID))+`}`,
		"failure INCOMPLETE_CHOICE_ORDER "+s.w.ID+` {"`+key+`": `+spaced(append(slices.Clone(ranked[1:]), foreign))+`}`,
		"failure INCOMPLETE_CHOICE_ORDER "+s.w.ID+` {"`+key+`": `+spaced(append(slices.Clone(ranked[1:]), ranked[1]))+`}`)
}

func testChoiceDeletion(t *testing.T, a identityAdmin, c choiceCatalog) {
	s, other := a.newTeam(t, "deleting-"+c.path), a.newTeam(t, "deleting-elsewhere-"+c.path)
	seeded, theirs, seen := s.choices(t, c), other.choices(t, c), a.audited(t)
	gone := seeded[1]
	s.dropChoice(t, c, s.owner, gone.ID, 204, "")
	s.dropChoice(t, c, s.owner, gone.ID, 404, "NOT_FOUND")
	s.rechoose(t, c, s.owner, gone, `"name":"Gone"`, 404, "NOT_FOUND")
	left := append([]workItemChoice{seeded[0]}, seeded[2:]...)
	s.requireChoices(t, c, left...)
	other.requireChoices(t, c, theirs...)
	requireAudit(t, a, seen, c.event+".delete",
		"success "+s.w.ID+` {"name": "`+gone.Name+`", "`+c.key+`": "`+gone.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"`+c.key+`": "`+gone.ID+`"}`)
	// The name is free again.
	again, _ := s.choice(t, c, s.owner, `{"name":"`+gone.Name+`","color":"#3e63dd"}`, 201, "")
	s.requireChoices(t, c, append(left, again)...)
}

// testCustomizedChoices seeds again after every kind of change.
func testCustomizedChoices(t *testing.T, a identityAdmin, c choiceCatalog) {
	s, emptied := a.newTeam(t, "customizing-"+c.path), a.newTeam(t, "emptying-"+c.path)
	seeded := s.choices(t, c)
	s.rechoose(t, c, s.owner, seeded[0], `"name":"Mine","icon":"heart","color":"#111111"`, 200, "")
	s.dropChoice(t, c, s.owner, seeded[1].ID, 204, "")
	s.choice(t, c, s.owner, `{"name":"Blocker","color":"#0091ff"}`, 201, "")
	ids := choiceIDs(s.choices(t, c))
	last := len(ids) - 1
	s.rank(t, c, s.owner, append([]string{ids[last]}, ids[:last]...), ids, 200, "")
	for _, choice := range emptied.choices(t, c) {
		emptied.dropChoice(t, c, emptied.owner, choice.ID, 204, "")
	}

	customized := s.choices(t, c)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	s.requireChoices(t, c, customized...)
	want := append([]workItemChoice{{Name: "Blocker", Color: "#0091ff"}, {Name: "Mine", Icon: "heart", Color: "#111111"}}, c.seeded[2:]...)
	if got := unidentified(customized); !reflect.DeepEqual(got, want) {
		t.Errorf("customized to %+v, want %+v", got, want)
	}
	if got := emptied.choices(t, c); len(got) != 0 {
		t.Errorf("%s = %+v, want none after the seed", c.path, got)
	}
}

func testRefusedCatalogChoices(t *testing.T, a identityAdmin, c choiceCatalog) {
	s := a.newTeam(t, "refusing-"+c.path)
	seeded := s.choices(t, c)
	for _, r := range []struct{ body, field string }{
		{`{"color":"#0091ff"}`, "name"},
		{`{"name":" ","color":"#0091ff"}`, "name"},
		{`{"name":"` + strings.Repeat("n", 101) + `","color":"#0091ff"}`, "name"},
		{`{"name":"New"}`, "color"},
		{`{"name":"New","color":"#0091FF"}`, "color"},
		{`{"name":"New","color":"#0091ff","icon":"Rocket!"}`, "icon"},
		{`{"name":"New","color":"#0091ff","icon":"` + strings.Repeat("i", 65) + `"}`, "icon"},
		{`{"name":"New","color":"#0091ff","position":0}`, "position"},
	} {
		_, b := s.choice(t, c, s.owner, r.body, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	for changes, field := range map[string]string{`"name":""`: "name", `"color":""`: "color", `"icon":"No"`: "icon"} {
		_, b := s.rechoose(t, c, s.owner, seeded[0], changes, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	b, _ := apiHTTP(t, a.base, "PATCH", s.path(c.path+"/"+seeded[0].ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "updatedAt")
	b, _ = apiHTTP(t, a.base, "PUT", s.path(c.path+"/order"), `{}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "expectedIds", "ids")
	apiHTTP(t, a.base, "DELETE", s.path(c.path+"/first"), "", s.owner, 400, "BAD_REQUEST")
	apiHTTP(t, a.base, "PATCH", s.path(c.path+"/first"), `{}`, s.owner, 400, "BAD_REQUEST")
	s.requireChoices(t, c, seeded...)
}

func testChoiceLimit(t *testing.T, a identityAdmin, c choiceCatalog) {
	s := a.newTeam(t, "limiting-"+c.path)
	for i := range c.limit - len(c.seeded) {
		s.choice(t, c, s.owner, fmt.Sprintf(`{"name":"Choice %d","color":"#0091ff"}`, i), 201, "")
	}
	_, b := s.choice(t, c, s.owner, `{"name":"One more","color":"#0091ff"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	// All of them still fit into one order.
	ids := choiceIDs(s.choices(t, c))
	if len(ids) != c.limit {
		t.Errorf("%d %s, want %d", len(ids), c.path, c.limit)
	}
	s.rank(t, c, s.owner, ids, ids, 200, "")
}

func testChoiceAuthority(t *testing.T, a identityAdmin, c choiceCatalog) {
	s, other := a.newTeam(t, "permitting-"+c.path), a.newTeam(t, "permit-other-"+c.path)
	seeded, theirs := s.choices(t, c), other.choices(t, c)
	ids := choiceIDs(seeded)
	attempt := func(t *testing.T, token string, status int, code string) {
		t.Helper()
		s.choice(t, c, token, `{"name":"Refused","color":"#0091ff"}`, status, code)
		s.rechoose(t, c, token, seeded[0], `"name":"Refused"`, status, code)
		s.rank(t, c, token, ids, ids, status, code)
		s.dropChoice(t, c, token, seeded[0].ID, status, code)
	}
	reader := func(t *testing.T, token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path(c.path), "", token, status, code)
	}

	t.Run("a member without the permission", func(t *testing.T) {
		_, blank := s.member(t, "permitting-blank-"+c.path)
		// The neighbouring rights do not include it.
		_, designer := s.member(t, "permitting-designer-"+c.path, s.role(t, "Designer", all("workflow.manage", "workspace.update", "project.update")...))
		for _, token := range []string{blank, designer} {
			attempt(t, token, 403, "AUTH_FORBIDDEN")
			reader(t, token, 200, "")
		}
	})
	t.Run("the permission in a project alone", func(t *testing.T) {
		p, _ := s.project(t, s.owner, "ALONE", "", 201, "")
		id, token := s.member(t, "permitting-project-"+c.path)
		s.assign(t, p.ID, id, s.role(t, "Project configurer", all("work_item.configure")...))
		attempt(t, token, 403, "AUTH_FORBIDDEN")
	})
	t.Run("another workspace", func(t *testing.T) {
		attempt(t, other.owner, 404, "NOT_FOUND")
		reader(t, other.owner, 404, "NOT_FOUND")
		// One of theirs is unknown here, also to somebody who manages both.
		s.rechoose(t, c, s.owner, theirs[0], `"name":"Taken"`, 404, "NOT_FOUND")
		s.dropChoice(t, c, s.owner, theirs[0].ID, 404, "NOT_FOUND")
	})
	t.Run("not as Staff", func(t *testing.T) {
		attempt(t, a.token, 403, "AUTH_FORBIDDEN")
		reader(t, a.token, 403, "AUTH_FORBIDDEN")
		attempt(t, "", 401, "AUTH_UNAUTHENTICATED")
		reader(t, "", 401, "AUTH_UNAUTHENTICATED")
	})
	s.requireChoices(t, c, seeded...)
	other.requireChoices(t, c, theirs...)

	t.Run("the permission alone", func(t *testing.T) {
		_, token := s.member(t, "permitting-configurer-"+c.path, s.role(t, "Configurer", all("work_item.configure")...))
		s.rank(t, c, token, ids, ids, 200, "")
		s.rechoose(t, c, token, seeded[0], `"name":"Permitted"`, 200, "")
		s.dropChoice(t, c, token, seeded[0].ID, 204, "")
		s.choice(t, c, token, `{"name":"New","color":"#0091ff"}`, 201, "")
	})
}

func testChoiceRaces(t *testing.T, a identityAdmin, c choiceCatalog) {
	s := a.newTeam(t, "racing-"+c.path)
	seeded := s.choices(t, c)
	create := sent{"POST", c.path, `{"name":"Contested","color":"#0091ff"}`}
	if got := s.race(t, [2]sent{create, create}); got != [2]int{201, 409} {
		t.Errorf("creations = %v, want 201 and 409", got)
	}
	path, edit := c.path+"/"+seeded[0].ID, `{"updatedAt":"`+written(seeded[0].UpdatedAt)+`",`
	if got := s.race(t, [2]sent{{"PATCH", path, edit + `"name":"First"}`}, {"PATCH", path, edit + `"name":"Second"}`}}); got != [2]int{200, 409} {
		t.Errorf("edits from one state = %v, want 200 and 409", got)
	}
	ids := choiceIDs(s.choices(t, c))
	turned := slices.Clone(ids)
	slices.Reverse(turned)
	order := sent{"PUT", c.path + "/order", orderBody(turned, ids)}
	if got := s.race(t, [2]sent{order, order}); got != [2]int{200, 409} {
		t.Errorf("orders from one state = %v, want 200 and 409", got)
	}
}

// testTypeDescriptions covers what priorities do not have.
func testTypeDescriptions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "describing-types")
	seen := a.audited(t)
	long := strings.Repeat("é", 2000)
	incident, _ := s.choice(t, typeCatalog, s.owner, `{"name":"Incident","color":"#0091ff","description":"`+long+`"}`, 201, "")
	if incident.Description != long {
		t.Errorf("created with the description %q, want all of it", incident.Description)
	}
	described, _ := s.rechoose(t, typeCatalog, s.owner, incident, `"description":"Something broke"`, 200, "")
	if described.Description != "Something broke" || described.Name != "Incident" {
		t.Errorf("changed to %+v, want only another description", described)
	}
	requireAudit(t, a, seen, "work_item_type.update",
		"success "+s.w.ID+` {"type_id": "`+incident.ID+`", "description_changed": true}`)
	_, b := s.rechoose(t, typeCatalog, s.owner, described, `"description":"`+long+`é"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "description")
	_, b = s.choice(t, priorityCatalog, s.owner, `{"name":"New","color":"#0091ff","description":"None"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "description")
}

// testFavoriteWorkItemSettings keeps the page of the catalogs among the favorites of
// those who may change them, and of nobody else.
func testFavoriteWorkItemSettings(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "favorite-settings")
	pins := pinAll(pin("destination", "work-item-settings"))
	id, token := s.member(t, "favorite-settings-member")
	a.refuse(t, token, s.w.ID, pins)
	s.assign(t, s.w.ID, id, s.role(t, "Only settings", all("work_item.configure")...))
	apiHTTP(t, a.base, "PATCH", navigationPath(s.w.ID), pins, token, 200, "")
}
