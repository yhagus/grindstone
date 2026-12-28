package migration_test

import (
	"slices"
	"strings"
	"testing"
)

// itemLink is a directional link between two work items, read from neither.
type itemLink struct {
	ID, KindID, FromID, ToID string
	CanDelete                bool
}

// linksBetween returns the links of the work items with ids that the owner of token finds.
func (s team) linksBetween(t *testing.T, token string, ids ...string) ([]itemLink, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-link-query"), `{"itemIds":`+jsonList(ids)+`}`, token, 200, "")
	return decoded[[]itemLink](t, b), b
}

// testLinksBetween reads the links of several work items at once, for viewers with different
// rights.
func testLinksBetween(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "links-between", "NET")
	near, _ := s.team.project(t, s.owner, "NEAR", selects(s.flow.ID), 201, "")
	folder := s.folder(t, s.project, "Closed", "")
	closed := s.team.list(t, s.project, "Closed", folder.ID)
	viewer, token := s.member(t, "links-between-viewer", s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("edit_relationships", "ASSIGNED_TO_ME", ""))...))
	s.assign(t, folder.ID, viewer, s.role(t, "Nothing"))
	assigned, assignee := s.member(t, "links-between-assignee", s.role(t, "Own", grant("view", "ASSIGNED_TO_ME", "")))
	both := `"assignees":["` + viewer + `","` + assigned + `"]`
	plan, build := s.newItem(t, s.list.ID, "Plan", both), s.newItem(t, s.list.ID, "Build", both)
	ship, away := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.team.list(t, near, "Near", "").ID, "Away", "")
	hidden, gone := s.newItem(t, closed.ID, "Hidden", ""), s.newItem(t, s.list.ID, "Gone", "")
	lonely := s.newItem(t, s.list.ID, "Lonely", "")
	blocks, depends, relates := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Depends on"), s.kindNamed(t, "Relates to")
	tests, _ := s.kind(t, s.owner, `{"name":"Tests","inverseName":"Tested by","isDirectional":true}`, 201, "")
	s.link(t, s.owner, plan.ID, blocks, "outward", build.ID, 201, "")
	s.link(t, s.owner, build.ID, depends, "inward", ship.ID, 201, "")
	s.link(t, s.owner, plan.ID, relates, "outward", ship.ID, 201, "")
	s.link(t, s.owner, away.ID, tests, "outward", plan.ID, 201, "")
	secret, _ := s.link(t, s.owner, plan.ID, blocks, "outward", hidden.ID, 201, "")
	s.link(t, s.owner, gone.ID, blocks, "outward", plan.ID, 201, "")
	s.link(t, s.owner, hidden.ID, blocks, "outward", gone.ID, 201, "")
	deletion := s.discard(t, s.owner, "work_item", gone.ID)

	names := map[string]string{plan.ID: "Plan", build.ID: "Build", ship.ID: "Ship", away.ID: "Away", hidden.ID: "Hidden", gone.ID: "Gone", blocks.ID: "blocks", depends.ID: "depends on", tests.ID: "tests"}
	require := func(t *testing.T, token string, asked []string, want ...string) {
		t.Helper()
		links, _ := s.linksBetween(t, token, asked...)
		got := []string{}
		for _, l := range links {
			line := names[l.FromID] + " " + names[l.KindID] + " " + names[l.ToID]
			if l.CanDelete {
				line += ", deletable"
			}
			got = append(got, line)
		}
		if !slices.Equal(got, append([]string{}, want...)) {
			t.Errorf("the links are %q, want %q", got, want)
		}
	}
	everything := []string{lonely.ID, gone.ID, hidden.ID, away.ID, ship.ID, build.ID, plan.ID}
	// The oldest first, whatever the order of the request is, and each once.
	require(t, s.owner, everything, "Plan blocks Build, deletable", "Ship depends on Build, deletable", "Away tests Plan, deletable", "Plan blocks Hidden, deletable")
	require(t, s.owner, []string{plan.ID, strings.ToUpper(plan.ID)}, "Plan blocks Build, deletable", "Away tests Plan, deletable", "Plan blocks Hidden, deletable")
	require(t, s.owner, []string{away.ID}, "Away tests Plan, deletable")
	require(t, s.owner, []string{gone.ID, lonely.ID, unknownID})

	// Who views only one end learns nothing, whichever end they name.
	require(t, token, everything, "Plan blocks Build, deletable", "Ship depends on Build", "Away tests Plan")
	require(t, token, []string{hidden.ID, gone.ID})
	require(t, assignee, everything, "Plan blocks Build")
	require(t, assignee, []string{ship.ID, away.ID})
	_, seen := s.linksBetween(t, token, everything...)
	for _, leak := range []string{hidden.ID, gone.ID, secret.ID, "ount"} {
		if strings.Contains(string(seen), leak) {
			t.Errorf("the answer discloses %s: %s", leak, seen)
		}
	}
	if _, nothing := s.linksBetween(t, token, hidden.ID); strings.TrimSpace(string(nothing)) != "[]" {
		t.Errorf("a hidden work item answers %s, want what an unknown one does", nothing)
	}

	s.restore(t, s.owner, deletion, "", 204, "")
	require(t, token, []string{plan.ID}, "Plan blocks Build, deletable", "Away tests Plan", "Gone blocks Plan")
	require(t, s.owner, []string{hidden.ID}, "Plan blocks Hidden, deletable", "Hidden blocks Gone, deletable")

	other := a.newWorkplace(t, "links-between-other", "FAR")
	first, second := other.newItem(t, other.list.ID, "First", ""), other.newItem(t, other.list.ID, "Second", "")
	other.link(t, other.owner, first.ID, other.kindNamed(t, "Blocks"), "outward", second.ID, 201, "")
	require(t, s.owner, []string{first.ID, second.ID})
	for _, c := range []struct{ body, field string }{
		{`{}`, "itemIds"},
		{`{"itemIds":[]}`, "itemIds"},
		{`{"itemIds":["` + plan.ID + `","here"]}`, "itemIds"},
		{`{"itemIds":` + jsonList(slices.Repeat([]string{plan.ID}, 501)) + `}`, "itemIds"},
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("work-item-link-query"), c.body, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, c.field)
	}
	require(t, s.owner, slices.Repeat([]string{away.ID}, 500), "Away tests Plan, deletable")
	asking := `{"itemIds":["` + plan.ID + `"]}`
	apiHTTP(t, a.base, "POST", s.path("work-item-link-query"), asking, other.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", s.path("work-item-link-query"), asking, a.token, 403, "AUTH_FORBIDDEN")
}
