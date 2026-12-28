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

// relationshipKind is a kind of relationship as every member of its workspace sees it.
type relationshipKind struct {
	ID, Name, InverseName string
	IsDirectional         bool
	OutwardKey, InwardKey string
	CreatedAt, UpdatedAt  time.Time
}

// seededKinds are those of a new workspace, without their IDs and dates.
var seededKinds = []relationshipKind{
	{Name: "Blocks", InverseName: "Blocked by", IsDirectional: true, OutwardKey: "blocks", InwardKey: "blocked_by"},
	{Name: "Relates to", OutwardKey: "relates_to"},
	{Name: "Duplicates", InverseName: "Duplicated by", IsDirectional: true, OutwardKey: "duplicates", InwardKey: "duplicated_by"},
	{Name: "Depends on", InverseName: "Required by", IsDirectional: true, OutwardKey: "depends_on", InwardKey: "required_by"},
}

// testRelationshipKinds customizes the kinds of relationships of workspaces on a server of
// its own.
func testRelationshipKinds(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("creation", func(t *testing.T) { testKindCreation(t, a) })
	t.Run("changes", func(t *testing.T) { testKindChanges(t, a) })
	t.Run("deletion", func(t *testing.T) { testKindDeletion(t, a) })
	t.Run("a second seed", func(t *testing.T) { testCustomizedKinds(t, a) })
	t.Run("refused requests", func(t *testing.T) { testRefusedKinds(t, a) })
	t.Run("the most", func(t *testing.T) { testKindLimit(t, a) })
	t.Run("who may use the operations", func(t *testing.T) { testKindAuthority(t, a) })
	t.Run("requirements", func(t *testing.T) { testRequiredKinds(t, a) })
	t.Run("races", func(t *testing.T) { testKindRaces(t, a) })
}

// kinds returns those of the workspace, the oldest first.
func (s team) kinds(t *testing.T) []relationshipKind {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("relationship-kinds"), "", s.owner, 200, "")
	return decoded[[]relationshipKind](t, b)
}

// kindNamed returns the one that reads like name from where it starts.
func (s team) kindNamed(t *testing.T, name string) relationshipKind {
	t.Helper()
	kinds := s.kinds(t)
	i := slices.IndexFunc(kinds, func(k relationshipKind) bool { return k.Name == name })
	if i < 0 {
		t.Fatalf("the kinds are %+v, want one called %s", kinds, name)
	}
	return kinds[i]
}

func (s team) requireKinds(t *testing.T, want ...relationshipKind) {
	t.Helper()
	if got := s.kinds(t); !reflect.DeepEqual(got, want) {
		t.Errorf("the kinds are %+v, want %+v", got, want)
	}
}

// kind asks for a new one as the owner of token. body is the whole request.
func (s team) kind(t *testing.T, token, body string, status int, code string) (relationshipKind, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("relationship-kinds"), body, token, status, code)
	return decoded[relationshipKind](t, b), b
}

// rename asks for changes, written as JSON members, of the kind that the owner of token
// last saw in from.
func (s team) rename(t *testing.T, token string, from relationshipKind, changes string, status int, code string) (relationshipKind, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + written(from.UpdatedAt) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("relationship-kinds/"+from.ID), body, token, status, code)
	return decoded[relationshipKind](t, b), b
}

func (s team) dropKind(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("relationship-kinds/"+id), "", token, status, code)
}

// unidentifiedKinds returns the kinds as the seeded ones are described.
func unidentifiedKinds(kinds []relationshipKind) []relationshipKind {
	described := slices.Clone(kinds)
	for i := range described {
		described[i].ID, described[i].CreatedAt, described[i].UpdatedAt = "", time.Time{}, time.Time{}
	}
	return described
}

func testKindCreation(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-creating")
	seeded, seen := s.kinds(t), a.audited(t)
	if !reflect.DeepEqual(unidentifiedKinds(seeded), seededKinds) {
		t.Fatalf("a new workspace has %+v, want %+v", seeded, seededKinds)
	}
	for _, k := range seeded {
		if parsed, err := uuid.Parse(k.ID); err != nil || parsed.Version() != 7 || k.CreatedAt.IsZero() || k.UpdatedAt.IsZero() {
			t.Errorf("%+v, want a UUIDv7 and its dates", k)
		}
	}
	tests, b := s.kind(t, s.owner, `{"name":" Tests ","inverseName":" Tested by ","isDirectional":true}`, 201, "")
	want := relationshipKind{ID: tests.ID, Name: "Tests", InverseName: "Tested by", IsDirectional: true, OutwardKey: tests.OutwardKey, InwardKey: tests.InwardKey,
		CreatedAt: tests.CreatedAt, UpdatedAt: tests.UpdatedAt}
	if tests != want || tests.OutwardKey == "" || tests.InwardKey == "" || tests.OutwardKey == tests.InwardKey {
		t.Errorf("created %s, want %+v with two keys", b, want)
	}
	similar, b := s.kind(t, s.owner, `{"name":"Similar to"}`, 201, "")
	if similar.IsDirectional || similar.InverseName != "" || similar.OutwardKey == "" || similar.InwardKey != "" {
		t.Errorf("created %s, want one name and one key", b)
	}
	// Neither end may read like another kind does.
	s.kind(t, s.owner, `{"name":"Blocked by"}`, 409, "RELATIONSHIP_KIND_NAME_TAKEN")
	s.kind(t, s.owner, `{"name":"Stops","inverseName":"Blocks","isDirectional":true}`, 409, "RELATIONSHIP_KIND_NAME_TAKEN")
	s.requireKinds(t, append(slices.Clone(seeded), tests, similar)...)
	requireAudit(t, a, seen, "relationship_kind.create",
		"success "+s.w.ID+` {"name": "Tests", "kind_id": "`+tests.ID+`", "inverse_name": "Tested by"}`,
		"success "+s.w.ID+` {"name": "Similar to", "kind_id": "`+similar.ID+`", "inverse_name": ""}`,
		"failure RELATIONSHIP_KIND_NAME_TAKEN "+s.w.ID+` {"name": "Blocked by", "inverse_name": ""}`,
		"failure RELATIONSHIP_KIND_NAME_TAKEN "+s.w.ID+` {"name": "Stops", "inverse_name": "Blocks"}`)
}

func testKindChanges(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-changing")
	seeded, seen := s.kinds(t), a.audited(t)
	blocks := seeded[0]
	renamed, _ := s.rename(t, s.owner, blocks, `"name":" Menghambat ","inverseName":"Dihambat oleh"`, 200, "")
	want := blocks
	want.Name, want.InverseName, want.UpdatedAt = "Menghambat", "Dihambat oleh", renamed.UpdatedAt
	// The keys stay, because requirements name them.
	if renamed != want || !renamed.UpdatedAt.After(blocks.UpdatedAt) {
		t.Errorf("changed to %+v, want %+v with a later update", renamed, want)
	}
	s.rename(t, s.owner, blocks, `"name":"Relates to"`, 409, "RELATIONSHIP_KIND_CHANGED")
	s.rename(t, s.owner, renamed, `"inverseName":"Relates to"`, 409, "RELATIONSHIP_KIND_NAME_TAKEN")
	s.requireKinds(t, append([]relationshipKind{renamed}, seeded[1:]...)...)
	requireAudit(t, a, seen, "relationship_kind.update",
		"success "+s.w.ID+` {"name": "Menghambat", "kind_id": "`+blocks.ID+`", "inverse_name": "Dihambat oleh"}`,
		"failure RELATIONSHIP_KIND_CHANGED "+s.w.ID+` {"name": "Relates to", "kind_id": "`+blocks.ID+`"}`,
		"failure RELATIONSHIP_KIND_NAME_TAKEN "+s.w.ID+` {"kind_id": "`+blocks.ID+`", "inverse_name": "Relates to"}`)
	// Its own name is no conflict, and a client can write the ID in capitals.
	renamed.ID = strings.ToUpper(renamed.ID)
	s.rename(t, s.owner, renamed, `"name":"Menghambat"`, 200, "")
}

func testKindDeletion(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-deleting")
	seeded, seen := s.kinds(t), a.audited(t)
	gone := seeded[2]
	s.dropKind(t, s.owner, gone.ID, 204, "")
	s.dropKind(t, s.owner, gone.ID, 404, "NOT_FOUND")
	s.rename(t, s.owner, gone, `"name":"Gone"`, 404, "NOT_FOUND")
	s.requireKinds(t, seeded[0], seeded[1], seeded[3])
	requireAudit(t, a, seen, "relationship_kind.delete",
		"success "+s.w.ID+` {"name": "Duplicates", "kind_id": "`+gone.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"kind_id": "`+gone.ID+`"}`)
	// The names are free again, but the key is the server's.
	again, _ := s.kind(t, s.owner, `{"name":"Duplicates","inverseName":"Duplicated by","isDirectional":true}`, 201, "")
	if again.OutwardKey == "duplicates" || again.InwardKey == "duplicated_by" {
		t.Errorf("created %+v, want keys of its own", again)
	}
}

func testCustomizedKinds(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-customizing")
	seeded := s.kinds(t)
	s.rename(t, s.owner, seeded[0], `"name":"Stops"`, 200, "")
	s.dropKind(t, s.owner, seeded[1].ID, 204, "")
	customized := s.kinds(t)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	s.requireKinds(t, customized...)
	if len(customized) != 3 || customized[0].Name != "Stops" {
		t.Errorf("customized to %+v, want three kinds with Stops first", customized)
	}
}

func testRefusedKinds(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-refusing")
	seeded := s.kinds(t)
	for _, r := range []struct{ body, field string }{
		{`{}`, "name"},
		{`{"name":" "}`, "name"},
		{`{"name":"` + strings.Repeat("n", 101) + `"}`, "name"},
		{`{"name":"Tests","isDirectional":true}`, "inverseName"},
		{`{"name":"Tests","inverseName":" ","isDirectional":true}`, "inverseName"},
		{`{"name":"Tests","inverseName":"Tests","isDirectional":true}`, "inverseName"},
		{`{"name":"Tests","inverseName":"` + strings.Repeat("n", 101) + `","isDirectional":true}`, "inverseName"},
		{`{"name":"Tests","inverseName":"Tested by"}`, "inverseName"},
		{`{"name":"Tests","outwardKey":"tests"}`, "outwardKey"},
	} {
		_, b := s.kind(t, s.owner, r.body, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	for _, r := range []struct {
		from           relationshipKind
		changes, field string
	}{
		{seeded[0], `"name":""`, "name"},
		{seeded[0], `"inverseName":""`, "inverseName"},
		{seeded[0], `"inverseName":"Blocks"`, "inverseName"},
		{seeded[1], `"inverseName":"Related by"`, "inverseName"},
		// Links read in both directions or in one, for good.
		{seeded[0], `"isDirectional":false`, "isDirectional"},
	} {
		_, b := s.rename(t, s.owner, r.from, r.changes, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	b, _ := apiHTTP(t, a.base, "PATCH", s.path("relationship-kinds/"+seeded[0].ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "updatedAt")
	apiHTTP(t, a.base, "DELETE", s.path("relationship-kinds/first"), "", s.owner, 400, "BAD_REQUEST")
	s.requireKinds(t, seeded...)
}

func testKindLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-limiting")
	for i := range 46 {
		s.kind(t, s.owner, fmt.Sprintf(`{"name":"Kind %d"}`, i), 201, "")
	}
	_, b := s.kind(t, s.owner, `{"name":"One more"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
}

func testKindAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "kind-permitting"), a.newTeam(t, "kind-permitting-elsewhere")
	seeded, theirs := s.kinds(t), other.kinds(t)
	attempt := func(token string, status int, code string) {
		t.Helper()
		s.kind(t, token, `{"name":"Refused"}`, status, code)
		s.rename(t, token, seeded[0], `"name":"Refused"`, status, code)
		s.dropKind(t, token, seeded[0].ID, status, code)
	}
	reader := func(token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("relationship-kinds"), "", token, status, code)
	}
	_, blank := s.member(t, "kind-permitting-blank")
	_, designer := s.member(t, "kind-permitting-designer", s.role(t, "Designer", all("workflow.manage", "workspace.update", "work_item.edit_relationships")...))
	for _, token := range []string{blank, designer} {
		attempt(token, 403, "AUTH_FORBIDDEN")
		reader(token, 200, "")
	}
	attempt(other.owner, 404, "NOT_FOUND")
	reader(other.owner, 404, "NOT_FOUND")
	s.rename(t, s.owner, theirs[0], `"name":"Taken"`, 404, "NOT_FOUND")
	s.dropKind(t, s.owner, theirs[0].ID, 404, "NOT_FOUND")
	attempt(a.token, 403, "AUTH_FORBIDDEN")
	attempt("", 401, "AUTH_UNAUTHENTICATED")
	s.requireKinds(t, seeded...)
	other.requireKinds(t, theirs...)
	_, configurer := s.member(t, "kind-permitting-configurer", s.role(t, "Configurer", all("work_item.configure")...))
	s.kind(t, configurer, `{"name":"New"}`, 201, "")
}

// testRequiredKinds lets transitions require the kinds of the workspace, and nothing else.
func testRequiredKinds(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "kind-requiring"), a.newTeam(t, "kind-requiring-elsewhere")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	tests, _ := s.kind(t, s.owner, `{"name":"Tests","inverseName":"Tested by","isDirectional":true}`, 201, "")
	foreign, _ := other.kind(t, other.owner, `{"name":"Tests"}`, 201, "")
	needs := func(key string) string { return `{"kind":"relationship","key":"` + key + `"}` }
	w = s.require(t, w, edge, needs(tests.InwardKey), needs("blocks"))
	for _, key := range []string{foreign.OutwardKey, "likes", strings.Repeat("k", 65)} {
		_, b := s.demand(t, s.owner, w, edge, []string{needs("blocks"), needs(key)}, 400, "VALIDATION_FAILED")
		requireFields(t, b, "requirements.1.key")
	}
	s.requireCheck(t, s.owner, w, "Pending", "Ready to Test", "", `{"relationships":["`+tests.InwardKey+`"]}`,
		"refused; no grant; +relationship "+tests.InwardKey+"; -relationship blocks")
	requireFields(t, s.examine(t, s.owner, w, w.status(t, "Pending"), w.status(t, "Ready to Test"), "", `{"relationships":["`+foreign.OutwardKey+`"]}`, 400, "VALIDATION_FAILED"),
		"item.relationships")

	// A requirement needs its kind, whichever end it names.
	s.dropKind(t, s.owner, tests.ID, 409, "RELATIONSHIP_KIND_IN_USE")
	s.dropKind(t, s.owner, s.kindNamed(t, "Blocks").ID, 409, "RELATIONSHIP_KIND_IN_USE")
	s.require(t, w, edge)
	s.dropKind(t, s.owner, tests.ID, 204, "")
	w = s.reread(t, w)
	_, b := s.demand(t, s.owner, w, edge, []string{needs(tests.InwardKey)}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "requirements.0.key")
}

func testKindRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "kind-racing")
	create := sent{"POST", "relationship-kinds", `{"name":"Contested"}`}
	if got := s.race(t, [2]sent{create, create}); got != [2]int{201, 409} {
		t.Errorf("creations = %v, want 201 and 409", got)
	}
	blocks := s.kindNamed(t, "Blocks")
	path, edit := "relationship-kinds/"+blocks.ID, `{"updatedAt":"`+written(blocks.UpdatedAt)+`",`
	if got := s.race(t, [2]sent{{"PATCH", path, edit + `"name":"First"}`}, {"PATCH", path, edit + `"name":"Second"}`}}); got != [2]int{200, 409} {
		t.Errorf("edits from one state = %v, want 200 and 409", got)
	}
	// A requirement keeps the kind there or finds it gone.
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	require := sent{"PUT", "workflows/" + w.ID + "/transitions/" + edge.ID + "/requirements", `{"updatedAt":"` + written(w.UpdatedAt) + `","requirements":[` + needsBlocking + `]}`}
	remove := sent{"DELETE", path, ""}
	if got := s.race(t, [2]sent{require, remove}); got != [2]int{200, 409} {
		t.Errorf("a requirement and the end of its kind = %v, want 200 and 409", got)
	}
	w = s.require(t, s.reread(t, w), edge)
	require.body = `{"updatedAt":"` + written(w.UpdatedAt) + `","requirements":[` + needsBlocking + `]}`
	if got := s.race(t, [2]sent{remove, require}); got != [2]int{204, 400} {
		t.Errorf("the end of a kind and a requirement = %v, want 204 and 400", got)
	}
}
