package migration_test

import (
	"fmt"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// statusCategory is a category as every member of its workspace sees it.
type statusCategory struct {
	ID, Name, Color                     string
	IsStarted, IsCompleted, IsCancelled bool
	Effect                              string
	CreatedAt, UpdatedAt                time.Time
}

// seededCategories are those of a new workspace, without their IDs and dates.
var seededCategories = []statusCategory{
	{Name: "Backlog", Color: "#8b8d98", Effect: "not_started"},
	{Name: "Unstarted", Color: "#3e63dd", Effect: "not_started"},
	{Name: "Started", Color: "#f5a524", IsStarted: true, Effect: "in_progress"},
	{Name: "Completed", Color: "#30a46c", IsCompleted: true, Effect: "completed"},
	{Name: "Cancelled", Color: "#e5484d", IsCancelled: true, Effect: "cancelled"},
}

// testStatusCategories customizes the categories of workspaces on a server of its
// own.
func testStatusCategories(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a new workspace", func(t *testing.T) { testSeededCategories(t, a) })
	t.Run("creation", func(t *testing.T) { testCategoryCreation(t, a) })
	t.Run("two flags", func(t *testing.T) { testAmbiguousCategories(t, a) })
	t.Run("changes", func(t *testing.T) { testCategoryChanges(t, a) })
	t.Run("order", func(t *testing.T) { testCategoryOrder(t, a) })
	t.Run("deletion", func(t *testing.T) { testCategoryDeletion(t, a) })
	t.Run("a second seed", func(t *testing.T) { testCustomizedCategories(t, a) })
	t.Run("refused requests", func(t *testing.T) { testRefusedCategories(t, a) })
	t.Run("the most categories", func(t *testing.T) { testCategoryLimit(t, a) })
	t.Run("who may use the operations", func(t *testing.T) { testCategoryAuthority(t, a) })
	t.Run("races", func(t *testing.T) { testCategoryRaces(t, a) })
}

// categories returns those of the workspace, in their order.
func (s team) categories(t *testing.T) []statusCategory {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("status-categories"), "", s.owner, 200, "")
	return decoded[struct{ Items []statusCategory }](t, b).Items
}

// requireCategories requires exactly these categories in this order.
func (s team) requireCategories(t *testing.T, want ...statusCategory) {
	t.Helper()
	if got := s.categories(t); !reflect.DeepEqual(got, want) {
		t.Errorf("categories = %+v, want %+v", got, want)
	}
}

// category asks for a new category as the owner of token. body is the whole request.
func (s team) category(t *testing.T, token, body string, status int, code string) (statusCategory, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("status-categories"), body, token, status, code)
	return decoded[statusCategory](t, b), b
}

// recategorize asks for changes, written as JSON members, of the category as the
// owner of token last saw it in from.
func (s team) recategorize(t *testing.T, token string, from statusCategory, changes string, status int, code string) (statusCategory, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + from.UpdatedAt.Format(time.RFC3339Nano) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("status-categories/"+from.ID), body, token, status, code)
	return decoded[statusCategory](t, b), b
}

// arrange asks for the order ids of the categories as the owner of token, who
// last saw them in the order of expected.
func (s team) arrange(t *testing.T, token string, ids, expected []string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("status-categories/order"), orderBody(ids, expected), token, status, code)
	return b
}

func orderBody(ids, expected []string) string {
	return `{"ids":` + jsonList(ids) + `,"expectedIds":` + jsonList(expected) + `}`
}

func categoryIDs(categories []statusCategory) []string {
	ids := []string{}
	for _, c := range categories {
		ids = append(ids, c.ID)
	}
	return ids
}

// withoutIdentity returns the categories as seededCategories describes them.
func withoutIdentity(categories []statusCategory) []statusCategory {
	described := slices.Clone(categories)
	for i := range described {
		described[i].ID, described[i].CreatedAt, described[i].UpdatedAt = "", time.Time{}, time.Time{}
	}
	return described
}

// requireFields requires a validation failure that names exactly these fields.
func requireFields(t *testing.T, body []byte, want ...string) {
	t.Helper()
	got := []string{}
	for _, detail := range decoded[struct{ Details []struct{ Field string } }](t, body).Details {
		got = append(got, detail.Field)
	}
	if !slices.Equal(got, want) {
		t.Errorf("failure %s, want the fields %v", body, want)
	}
}

func testSeededCategories(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-seeding")
	got := s.categories(t)
	if !reflect.DeepEqual(withoutIdentity(got), seededCategories) {
		t.Errorf("categories = %+v, want %+v", got, seededCategories)
	}
	for _, c := range got {
		if parsed, err := uuid.Parse(c.ID); err != nil || parsed.Version() != 7 || c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
			t.Errorf("category = %+v, want a UUIDv7 and its dates", c)
		}
	}
}

func testCategoryCreation(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-creating")
	seeded, seen := s.categories(t), a.audited(t)
	verification, b := s.category(t, s.owner, `{"name":" Verification ","color":"#0091ff","isStarted":true}`, 201, "")
	want := statusCategory{ID: verification.ID, Name: "Verification", Color: "#0091ff", IsStarted: true, Effect: "in_progress",
		CreatedAt: verification.CreatedAt, UpdatedAt: verification.UpdatedAt}
	if verification != want || verification.ID == "" {
		t.Errorf("created %s, want %+v", b, want)
	}
	// The name says nothing about the effect.
	ideas, _ := s.category(t, s.owner, `{"name":"Completed ideas","color":"#123abc","isStarted":false,"isCompleted":false,"isCancelled":false}`, 201, "")
	if ideas.IsStarted || ideas.IsCompleted || ideas.IsCancelled || ideas.Effect != "not_started" {
		t.Errorf("created %+v, want no flag and not_started", ideas)
	}
	s.requireCategories(t, append(slices.Clone(seeded), verification, ideas)...)
	s.category(t, s.owner, `{"name":"Verification","color":"#000000"}`, 409, "STATUS_CATEGORY_NAME_TAKEN")
	s.requireCategories(t, append(slices.Clone(seeded), verification, ideas)...)
	requireAudit(t, a, seen, "status_category.create",
		"success "+s.w.ID+` {"name": "Verification", "color": "#0091ff", "effect": "in_progress", "category_id": "`+verification.ID+`"}`,
		"success "+s.w.ID+` {"name": "Completed ideas", "color": "#123abc", "effect": "not_started", "category_id": "`+ideas.ID+`"}`,
		"failure STATUS_CATEGORY_NAME_TAKEN "+s.w.ID+` {"name": "Verification", "color": "#000000", "effect": "not_started"}`)
}

func testAmbiguousCategories(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-ambiguous")
	seeded := s.categories(t)
	for _, flags := range []string{`"isStarted":true,"isCompleted":true`, `"isStarted":true,"isCancelled":true`,
		`"isCompleted":true,"isCancelled":true`, `"isStarted":true,"isCompleted":true,"isCancelled":true`} {
		_, b := s.category(t, s.owner, `{"name":"Both","color":"#0091ff",`+flags+`}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, "isCancelled", "isCompleted", "isStarted")
	}
	started := seeded[2]
	// One flag is enough to make the result ambiguous.
	for _, flags := range []string{`"isCompleted":true`, `"isCancelled":true`, `"isStarted":false,"isCompleted":true,"isCancelled":true`} {
		_, b := s.recategorize(t, s.owner, started, `"name":"Both","color":"#000000",`+flags, 400, "VALIDATION_FAILED")
		requireFields(t, b, "isCancelled", "isCompleted", "isStarted")
	}
	s.requireCategories(t, seeded...)

	// The flags of one request are judged together, after those it leaves out.
	changed, _ := s.recategorize(t, s.owner, started, `"isStarted":false,"isCompleted":true`, 200, "")
	if changed.IsStarted || !changed.IsCompleted || changed.IsCancelled || changed.Effect != "completed" || changed.Name != "Started" {
		t.Errorf("changed to %+v, want Started to count as completed", changed)
	}
	cleared, _ := s.recategorize(t, s.owner, changed, `"isCompleted":false`, 200, "")
	if cleared.IsStarted || cleared.IsCompleted || cleared.IsCancelled || cleared.Effect != "not_started" {
		t.Errorf("changed to %+v, want no flag and not_started", cleared)
	}
}

func testCategoryChanges(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-changing")
	seeded, seen := s.categories(t), a.audited(t)
	started := seeded[2]
	renamed, _ := s.recategorize(t, s.owner, started, `"name":" Sedang jalan ","color":"#ffffff"`, 200, "")
	want := started
	want.Name, want.Color, want.UpdatedAt = "Sedang jalan", "#ffffff", renamed.UpdatedAt
	if renamed != want || !renamed.UpdatedAt.After(started.UpdatedAt) {
		t.Errorf("changed to %+v, want %+v with a later update", renamed, want)
	}
	current := slices.Clone(seeded)
	current[2] = renamed
	s.requireCategories(t, current...)

	// Also with values that would be refused for themselves.
	for _, changes := range []string{`"name":"Late"`, `"name":"Backlog"`, `"isCompleted":true`} {
		s.recategorize(t, s.owner, started, changes, 409, "STATUS_CATEGORY_CHANGED")
	}
	s.recategorize(t, s.owner, renamed, `"name":"Backlog","color":"#000000"`, 409, "STATUS_CATEGORY_NAME_TAKEN")
	s.requireCategories(t, current...)
	requireAudit(t, a, seen, "status_category.update",
		"success "+s.w.ID+` {"name": "Sedang jalan", "color": "#ffffff", "category_id": "`+started.ID+`"}`,
		"failure STATUS_CATEGORY_CHANGED "+s.w.ID+` {"name": "Late", "category_id": "`+started.ID+`"}`,
		"failure STATUS_CATEGORY_CHANGED "+s.w.ID+` {"name": "Backlog", "category_id": "`+started.ID+`"}`,
		"failure STATUS_CATEGORY_CHANGED "+s.w.ID+` {"category_id": "`+started.ID+`", "is_completed": true}`,
		"failure STATUS_CATEGORY_NAME_TAKEN "+s.w.ID+` {"name": "Backlog", "color": "#000000", "category_id": "`+started.ID+`"}`)
	// A client can write the ID in capitals, and names differ by case.
	renamed.ID = strings.ToUpper(renamed.ID)
	if again, _ := s.recategorize(t, s.owner, renamed, `"name":"BACKLOG"`, 200, ""); again.ID != started.ID || again.Name != "BACKLOG" {
		t.Errorf("changed to %+v, want %s to be BACKLOG", again, started.ID)
	}
}

func testCategoryOrder(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "category-ordering"), a.newTeam(t, "category-ordering-elsewhere")
	seeded, seen := s.categories(t), a.audited(t)
	ids := categoryIDs(seeded)
	turned := []string{ids[4], ids[0], ids[3], ids[1], ids[2]}
	b := s.arrange(t, s.owner, []string{strings.ToUpper(ids[4]), ids[0], ids[3], ids[1], ids[2]}, ids, 200, "")
	// An order changes no category, so an edit that started before still applies.
	want := []statusCategory{seeded[4], seeded[0], seeded[3], seeded[1], seeded[2]}
	if got := decoded[struct{ Items []statusCategory }](t, b).Items; !reflect.DeepEqual(got, want) {
		t.Errorf("arranged as %s, want %+v", b, want)
	}
	s.requireCategories(t, want...)

	s.arrange(t, s.owner, ids, ids, 409, "STATUS_CATEGORY_CHANGED")
	s.arrange(t, s.owner, ids, turned[:4], 409, "STATUS_CATEGORY_CHANGED")
	foreign := other.categories(t)[0].ID
	for _, incomplete := range [][]string{{}, turned[1:], append(slices.Clone(turned), unknownID),
		append(slices.Clone(turned[1:]), foreign), append(slices.Clone(turned[1:]), turned[1]), {"first"}} {
		requireFieldOrItem(t, s.arrange(t, s.owner, incomplete, turned, 400, "VALIDATION_FAILED"), "ids")
	}
	// Two spellings of one ID are still one category.
	requireFieldOrItem(t, s.arrange(t, s.owner, append(slices.Clone(turned[1:]), strings.ToUpper(turned[1])), turned, 400, "VALIDATION_FAILED"), "ids")
	b, _ = apiHTTP(t, a.base, "PUT", s.path("status-categories/order"), `{}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "expectedIds", "ids")
	s.requireCategories(t, want...)
	requireAudit(t, a, seen, "status_category.reorder",
		"success "+s.w.ID+` {"category_ids": `+spaced(turned)+`}`,
		"failure STATUS_CATEGORY_CHANGED "+s.w.ID+` {"category_ids": `+spaced(ids)+`}`,
		"failure STATUS_CATEGORY_CHANGED "+s.w.ID+` {"category_ids": `+spaced(ids)+`}`,
		"failure INCOMPLETE_CATEGORY_ORDER "+s.w.ID+` {"category_ids": []}`,
		"failure INCOMPLETE_CATEGORY_ORDER "+s.w.ID+` {"category_ids": `+spaced(turned[1:])+`}`,
		"failure INCOMPLETE_CATEGORY_ORDER "+s.w.ID+` {"category_ids": `+spaced(append(slices.Clone(turned), unknownID))+`}`,
		"failure INCOMPLETE_CATEGORY_ORDER "+s.w.ID+` {"category_ids": `+spaced(append(slices.Clone(turned[1:]), foreign))+`}`,
		"failure INCOMPLETE_CATEGORY_ORDER "+s.w.ID+` {"category_ids": `+spaced(append(slices.Clone(turned[1:]), turned[1]))+`}`)

	// What is new comes last, wherever the others went.
	added, _ := s.category(t, s.owner, `{"name":"Verification","color":"#0091ff"}`, 201, "")
	s.requireCategories(t, append(want, added)...)
}

// spaced writes the list as PostgreSQL returns it.
func spaced(values []string) string {
	return strings.ReplaceAll(jsonList(values), `","`, `", "`)
}

// requireFieldOrItem requires a validation failure of that list alone, or of
// something in it.
func requireFieldOrItem(t *testing.T, body []byte, field string) {
	t.Helper()
	details := decoded[struct{ Details []struct{ Field string } }](t, body).Details
	if len(details) != 1 || details[0].Field != field && !strings.HasPrefix(details[0].Field, field+".") {
		t.Errorf("failure %s, want only field %s", body, field)
	}
}

func testCategoryDeletion(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "category-deleting"), a.newTeam(t, "category-deleting-elsewhere")
	seeded, theirs, seen := s.categories(t), other.categories(t), a.audited(t)
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+seeded[1].ID), "", s.owner, 204, "")
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+seeded[1].ID), "", s.owner, 404, "NOT_FOUND")
	s.recategorize(t, s.owner, seeded[1], `"name":"Gone"`, 404, "NOT_FOUND")
	left := []statusCategory{seeded[0], seeded[2], seeded[3], seeded[4]}
	s.requireCategories(t, left...)
	other.requireCategories(t, theirs...)
	requireAudit(t, a, seen, "status_category.delete",
		"success "+s.w.ID+` {"name": "Unstarted", "category_id": "`+seeded[1].ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"category_id": "`+seeded[1].ID+`"}`)
	// The name is free again.
	again, _ := s.category(t, s.owner, `{"name":"Unstarted","color":"#3e63dd"}`, 201, "")
	s.requireCategories(t, append(left, again)...)
}

// testCustomizedCategories seeds again after every kind of change.
func testCustomizedCategories(t *testing.T, a identityAdmin) {
	s, emptied := a.newTeam(t, "category-customizing"), a.newTeam(t, "category-emptying")
	seeded := s.categories(t)
	s.recategorize(t, s.owner, seeded[0], `"name":"Ideas","color":"#111111"`, 200, "")
	s.recategorize(t, s.owner, seeded[2], `"isStarted":false`, 200, "")
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+seeded[4].ID), "", s.owner, 204, "")
	s.category(t, s.owner, `{"name":"Verification","color":"#0091ff","isStarted":true}`, 201, "")
	ids := categoryIDs(s.categories(t))
	turned := slices.Clone(ids)
	slices.Reverse(turned)
	s.arrange(t, s.owner, turned, ids, 200, "")
	for _, c := range emptied.categories(t) {
		apiHTTP(t, a.base, "DELETE", emptied.path("status-categories/"+c.ID), "", emptied.owner, 204, "")
	}

	customized := s.categories(t)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	s.requireCategories(t, customized...)
	if got := withoutIdentity(customized); !reflect.DeepEqual(got, []statusCategory{
		{Name: "Verification", Color: "#0091ff", IsStarted: true, Effect: "in_progress"},
		{Name: "Completed", Color: "#30a46c", IsCompleted: true, Effect: "completed"},
		{Name: "Started", Color: "#f5a524", Effect: "not_started"},
		{Name: "Unstarted", Color: "#3e63dd", Effect: "not_started"},
		{Name: "Ideas", Color: "#111111", Effect: "not_started"},
	}) {
		t.Errorf("customized to %+v, want the changes in reverse order", got)
	}
	if got := emptied.categories(t); len(got) != 0 {
		t.Errorf("categories = %+v, want none after the seed", got)
	}
}

func testRefusedCategories(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-refusing")
	seeded := s.categories(t)
	for _, c := range []struct{ body, field string }{
		{`{"color":"#0091ff"}`, "name"},
		{`{"name":" ","color":"#0091ff"}`, "name"},
		{`{"name":"` + strings.Repeat("n", 101) + `","color":"#0091ff"}`, "name"},
		{`{"name":"New"}`, "color"},
		{`{"name":"New","color":"#0091FF"}`, "color"},
		{`{"name":"New","color":"#09f"}`, "color"},
		{`{"name":"New","color":"blue"}`, "color"},
		{`{"name":"New","color":"#0091ff\n"}`, "color"},
		{`{"name":"New","color":"#0091ff","effect":"completed"}`, "effect"},
	} {
		_, b := s.category(t, s.owner, c.body, 400, "VALIDATION_FAILED")
		requireField(t, b, c.field)
	}
	for changes, field := range map[string]string{`"name":""`: "name", `"color":""`: "color", `"position":1`: "position"} {
		_, b := s.recategorize(t, s.owner, seeded[0], changes, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	b, _ := apiHTTP(t, a.base, "PATCH", s.path("status-categories/"+seeded[0].ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "updatedAt")
	apiHTTP(t, a.base, "DELETE", s.path("status-categories/backlog"), "", s.owner, 400, "BAD_REQUEST")
	apiHTTP(t, a.base, "PATCH", s.path("status-categories/backlog"), `{}`, s.owner, 400, "BAD_REQUEST")
	s.requireCategories(t, seeded...)
	s.category(t, s.owner, `{"name":"`+strings.Repeat("é", 100)+`","color":"#0091ff"}`, 201, "")
}

func testCategoryLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-limiting")
	for i := range 95 {
		s.category(t, s.owner, fmt.Sprintf(`{"name":"Category %d","color":"#0091ff"}`, i), 201, "")
	}
	_, b := s.category(t, s.owner, `{"name":"One more","color":"#0091ff"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	full := s.categories(t)
	if len(full) != 100 || full[99].Name != "Category 94" {
		t.Errorf("%d categories, want 100 up to Category 94", len(full))
	}
	// All of them still fit into one order.
	ids := categoryIDs(full)
	s.arrange(t, s.owner, ids, ids, 200, "")
}

func testCategoryAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "category-permitting"), a.newTeam(t, "category-permitting-elsewhere")
	seeded, theirs := s.categories(t), other.categories(t)
	ids := categoryIDs(seeded)
	// attempt asks for every change of the first category.
	attempt := func(t *testing.T, s team, token string, first statusCategory, status int, code string) {
		t.Helper()
		s.category(t, token, `{"name":"Refused","color":"#0091ff"}`, status, code)
		s.recategorize(t, token, first, `"name":"Refused"`, status, code)
		s.arrange(t, token, ids, ids, status, code)
		apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+first.ID), "", token, status, code)
	}
	reader := func(t *testing.T, s team, token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("status-categories"), "", token, status, code)
	}

	t.Run("a member without the permission", func(t *testing.T) {
		_, blank := s.member(t, "category-permitting-blank")
		_, member := s.member(t, "category-permitting-member", s.roles(t)["Member"])
		for _, token := range []string{blank, member} {
			attempt(t, s, token, seeded[0], 403, "AUTH_FORBIDDEN")
			reader(t, s, token, 200, "")
		}
	})
	t.Run("the permission in a project alone", func(t *testing.T) {
		p, _ := s.project(t, s.owner, "ALONE", "", 201, "")
		id, token := s.member(t, "category-permitting-project")
		s.assign(t, p.ID, id, s.role(t, "Project designer", all("workflow.manage")...))
		attempt(t, s, token, seeded[0], 403, "AUTH_FORBIDDEN")
	})
	t.Run("another workspace", func(t *testing.T) {
		attempt(t, s, other.owner, seeded[0], 404, "NOT_FOUND")
		reader(t, s, other.owner, 404, "NOT_FOUND")
		// A category of theirs is unknown here, also to somebody who manages both.
		s.recategorize(t, s.owner, theirs[0], `"name":"Taken"`, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+theirs[0].ID), "", s.owner, 404, "NOT_FOUND")
	})
	t.Run("not as Staff", func(t *testing.T) {
		attempt(t, s, a.token, seeded[0], 403, "AUTH_FORBIDDEN")
		reader(t, s, a.token, 403, "AUTH_FORBIDDEN")
		attempt(t, s, "", seeded[0], 401, "AUTH_UNAUTHENTICATED")
		reader(t, s, "", 401, "AUTH_UNAUTHENTICATED")
	})
	s.requireCategories(t, seeded...)
	other.requireCategories(t, theirs...)

	t.Run("the permission alone", func(t *testing.T) {
		_, token := s.member(t, "category-permitting-designer", s.role(t, "Designer", all("workflow.manage")...))
		attemptAll := func(first statusCategory) {
			s.arrange(t, token, ids, ids, 200, "")
			s.recategorize(t, token, first, `"name":"Permitted"`, 200, "")
			apiHTTP(t, a.base, "DELETE", s.path("status-categories/"+first.ID), "", token, 204, "")
		}
		attemptAll(seeded[0])
		s.category(t, token, `{"name":"Permitted","color":"#0091ff"}`, 201, "")
		// It gives no other right.
		apiHTTP(t, a.base, "PATCH", "workspaces/"+s.w.ID, changeBody(s.w, `"name":"Mine"`), token, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "GET", s.path("roles"), "", token, 403, "AUTH_FORBIDDEN")
	})
}

func testCategoryRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "category-racing")
	seeded := s.categories(t)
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
	create := `{"name":"Contested","color":"#0091ff"}`
	if got := both(t, "POST", "status-categories", [2]string{create, create}); !slices.Equal(got, []int{201, 409}) {
		t.Errorf("creations = %v, want one 201 and one 409", got)
	}
	edit := `{"updatedAt":"` + seeded[2].UpdatedAt.Format(time.RFC3339Nano) + `",`
	flags := [2]string{edit + `"isStarted":false,"isCompleted":true}`, edit + `"isStarted":false,"isCancelled":true}`}
	if got := both(t, "PATCH", "status-categories/"+seeded[2].ID, flags); !slices.Equal(got, []int{200, 409}) {
		t.Errorf("edits from one state = %v, want one 200 and one 409", got)
	}
	ids := categoryIDs(s.categories(t))
	turned := slices.Clone(ids)
	slices.Reverse(turned)
	order := orderBody(turned, ids)
	if got := both(t, "PUT", "status-categories/order", [2]string{order, order}); !slices.Equal(got, []int{200, 409}) {
		t.Errorf("orders from one state = %v, want one 200 and one 409", got)
	}
}
