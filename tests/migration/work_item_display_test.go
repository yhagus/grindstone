package migration_test

import (
	"fmt"
	"testing"
)

// defaultDisplay is what a member has who never chose how to see work items.
const defaultDisplay = `{"presentation":"panel","propertyOrder":[],"collapsedSections":[]}`

func displayPath(workspaceID string) string {
	return "workspaces/" + workspaceID + "/work-item-display"
}

func (a identityAdmin) requireDisplay(t *testing.T, token, workspaceID, want string) {
	t.Helper()
	if b, _ := apiHTTP(t, a.base, "GET", displayPath(workspaceID), "", token, 200, ""); !sameJSON(t, b, want) {
		t.Errorf("the display is %s, want %s", b, want)
	}
}

// display replaces how the owner of token sees work items, and requires want as the answer
// and as the next read shows it.
func (a identityAdmin) display(t *testing.T, token, workspaceID, body, want string) {
	t.Helper()
	if b, _ := apiHTTP(t, a.base, "PUT", displayPath(workspaceID), body, token, 200, ""); !sameJSON(t, b, want) {
		t.Errorf("after %s the answer is %s, want %s", body, b, want)
	}
	a.requireDisplay(t, token, workspaceID, want)
}

func testSavedDisplay(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "display-saving"), a.newTeam(t, "display-saving-elsewhere")
	_, member := s.member(t, "display-member")
	effort := s.field(t, "effort", "Effort", "number", "")
	seen := a.audited(t)
	a.requireDisplay(t, member, s.w.ID, defaultDisplay)
	const page = `{"presentation":"page","propertyOrder":["effort","due_date","status.effect","status","created_at"],"collapsedSections":["activity","sub-items"]}`
	a.display(t, member, s.w.ID, page, page)
	const modal = `{"presentation":"modal","propertyOrder":[],"collapsedSections":["activity"]}`
	a.display(t, s.owner, s.w.ID, modal, modal)
	// Everybody has their own, in each workspace.
	a.requireDisplay(t, member, s.w.ID, page)
	a.requireDisplay(t, other.owner, other.w.ID, defaultDisplay)
	// What is no property, or no longer, is left out.
	a.display(t, s.owner, s.w.ID, `{"presentation":"panel","propertyOrder":["nothing","type","status.nothing","effort"],"collapsedSections":["later"]}`,
		`{"presentation":"panel","propertyOrder":["type","effort"],"collapsedSections":["later"]}`)
	s.undefine(t, s.owner, effort.ID, 204, "")
	a.requireDisplay(t, member, s.w.ID, `{"presentation":"page","propertyOrder":["due_date","status.effect","status","created_at"],"collapsedSections":["activity","sub-items"]}`)
	if after := a.audited(t); after != seen+1 {
		t.Errorf("personal settings left %d audit events, want none besides the deleted field", after-seen-1)
	}
	// It ends with the membership.
	id := s.idOf(t, "display-member")
	apiHTTP(t, a.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "")
	apiHTTP(t, a.base, "GET", displayPath(s.w.ID), "", member, 404, "NOT_FOUND")
	a.state.AddMember(t, s.w.ID, id)
	a.requireDisplay(t, member, s.w.ID, defaultDisplay)
}

func testRefusedDisplay(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "display-refusing"), a.newTeam(t, "display-refusing-elsewhere")
	kept := `{"presentation":"modal","propertyOrder":["title"],"collapsedSections":` + jsonNames(50, 64) + `}`
	a.display(t, s.owner, s.w.ID, kept, kept)
	keys := func(n int) string {
		names := make([]string, n)
		for i := range names {
			names[i] = fmt.Sprintf("key_%d", i)
		}
		return jsonList(names)
	}
	a.display(t, s.owner, s.w.ID, `{"presentation":"modal","propertyOrder":`+keys(250)+`,"collapsedSections":[]}`, `{"presentation":"modal","propertyOrder":[],"collapsedSections":[]}`)
	a.display(t, s.owner, s.w.ID, kept, kept)
	for _, c := range []struct{ changes, field string }{
		{`{"presentation":"drawer"}`, "presentation"}, {`{"propertyOrder":` + keys(251) + `}`, "propertyOrder"}, {`{"propertyOrder":["title","title"]}`, "propertyOrder"},
		{`{"propertyOrder":["Due date"]}`, "propertyOrder"}, {`{"propertyOrder":["status."]}`, "propertyOrder"}, {`{"propertyOrder":["status.effect.more"]}`, "propertyOrder"},
		{`{"collapsedSections":` + jsonNames(51, 3) + `}`, "collapsedSections"},
		{`{"collapsedSections":` + jsonNames(1, 65) + `}`, "collapsedSections"}, {`{"collapsedSections":["one","one"]}`, "collapsedSections"},
	} {
		b, _ := apiHTTP(t, a.base, "PUT", displayPath(s.w.ID), with(t, defaultDisplay, c.changes), s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, c.field)
	}
	b, _ := apiHTTP(t, a.base, "PUT", displayPath(s.w.ID), "{}", s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "collapsedSections", "presentation", "propertyOrder")
	for _, c := range []struct {
		token, workspaceID string
		status             int
		code               string
	}{{other.owner, s.w.ID, 404, "NOT_FOUND"}, {s.owner, unknownID, 404, "NOT_FOUND"}, {s.owner, "mine", 400, "BAD_REQUEST"}, {"", s.w.ID, 401, "AUTH_UNAUTHENTICATED"}, {a.token, s.w.ID, 403, "AUTH_FORBIDDEN"}} {
		apiHTTP(t, a.base, "GET", displayPath(c.workspaceID), "", c.token, c.status, c.code)
		apiHTTP(t, a.base, "PUT", displayPath(c.workspaceID), defaultDisplay, c.token, c.status, c.code)
	}
	a.requireDisplay(t, s.owner, s.w.ID, kept)
}
