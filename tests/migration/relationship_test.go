package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// relationship is a link as one of its work items reads it.
type relationship struct {
	ID, Key string
	Item    struct {
		ID, Key, Title, ProjectID string
		Status                    struct{ Name, Color, Effect string }
	}
	CanDelete bool
}

// relationships are the links of a work item as one reader sees them.
type relationships struct {
	CanEdit bool
	Groups  []struct {
		Key, KindID, Direction, Name string
		Relationships                []relationship
		HiddenCount                  int
	}
}

// describe writes each group as its key, direction and name with the work items and the
// number of hidden ones, such as "blocks outward Blocks: ATL-2, 1 hidden".
func (r relationships) describe() []string {
	lines := []string{}
	for _, g := range r.Groups {
		var parts []string
		for _, link := range g.Relationships {
			parts = append(parts, link.Item.Key)
		}
		if g.HiddenCount > 0 {
			parts = append(parts, fmt.Sprintf("%d hidden", g.HiddenCount))
		}
		lines = append(lines, g.Key+" "+g.Direction+" "+g.Name+": "+strings.Join(parts, ", "))
	}
	return lines
}

// testRelationships links work items on a server of its own.
func testRelationships(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("the kinds", func(t *testing.T) { testLinkedKinds(t, a) })
	t.Run("the history", func(t *testing.T) { testLinkHistory(t, a) })
	t.Run("across projects", func(t *testing.T) { testLinkedProjects(t, a) })
	t.Run("rights at both ends", func(t *testing.T) { testLinkRights(t, a) })
	t.Run("hidden work items", func(t *testing.T) { testHiddenLinks(t, a) })
	t.Run("a hidden start", func(t *testing.T) { testBlindLinks(t, a) })
	t.Run("of several work items", func(t *testing.T) { testLinksBetween(t, a) })
	t.Run("refused links", func(t *testing.T) { testRefusedLinks(t, a) })
	t.Run("the Trash", func(t *testing.T) { testTrashedLinks(t, a) })
	t.Run("an archived project", func(t *testing.T) { testArchivedLinks(t, a) })
	t.Run("a required relationship", func(t *testing.T) { testRequiredLink(t, a) })
	t.Run("a kind in use", func(t *testing.T) { testLinkedKindInUse(t, a) })
	t.Run("the most", func(t *testing.T) { testLinkLimit(t, a) })
	t.Run("races", func(t *testing.T) { testLinkRaces(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedLinks(t, a) })
}

// linking writes the request for a link.
func linking(kindID, direction, itemID string) string {
	return `{"kindId":"` + kindID + `","direction":"` + direction + `","itemId":"` + itemID + `"}`
}

// link asks for a link from one work item to another as the owner of token.
func (s team) link(t *testing.T, token, itemID string, k relationshipKind, direction, otherID string, status int, code string) (relationship, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/relationships"), linking(k.ID, direction, otherID), token, status, code)
	return decoded[relationship](t, b), b
}

func (s team) unlink(t *testing.T, token, itemID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("work-items/"+itemID+"/relationships/"+id), "", token, status, code)
}

// links returns the relationships of a work item that the owner of token sees.
func (s team) links(t *testing.T, token, itemID string) (relationships, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/relationships"), "", token, 200, "")
	return decoded[relationships](t, b), b
}

// requireLinks requires these groups, as describe writes them.
func (s team) requireLinks(t *testing.T, token, itemID string, want ...string) {
	t.Helper()
	got, _ := s.links(t, token, itemID)
	if !slices.Equal(got.describe(), append([]string{}, want...)) {
		t.Errorf("the relationships are %q, want %q", got.describe(), want)
	}
}

func testLinkedKinds(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-kinds", "ATL")
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Build", "")
	s.requireLinks(t, s.owner, item.ID)
	tests, _ := s.kind(t, s.owner, `{"name":"Tests","inverseName":"Tested by","isDirectional":true}`, 201, "")
	events := a.state.CountEvents(t, "work_item.changed")
	created, b := s.link(t, s.owner, item.ID, s.kindNamed(t, "Blocks"), "outward", strings.ToUpper(other.ID), 201, "")
	want := relationship{ID: created.ID, Key: "blocks", CanDelete: true}
	want.Item.ID, want.Item.Key, want.Item.Title, want.Item.ProjectID = other.ID, "ATL-2", "Build", s.project.ID
	want.Item.Status = other.Status
	if created != want || created.ID == "" || created.Item.Status.Name != "Pending" {
		t.Errorf("linked %s, want %+v", b, want)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+2 {
		t.Errorf("the link left %d events, want one for each work item", n-events)
	}
	for _, i := range []workItem{item, other} {
		if got := s.readItem(t, s.owner, i.ID); !got.UpdatedAt.After(i.UpdatedAt) || got.ListID != i.ListID || got.Title != i.Title {
			t.Errorf("the linked work item is %+v, want only a later update than %+v", got, i)
		}
	}
	s.link(t, s.owner, item.ID, s.kindNamed(t, "Relates to"), "inward", other.ID, 201, "")
	s.link(t, s.owner, item.ID, s.kindNamed(t, "Duplicates"), "inward", other.ID, 201, "")
	s.link(t, s.owner, item.ID, s.kindNamed(t, "Depends on"), "outward", other.ID, 201, "")
	custom, _ := s.link(t, s.owner, item.ID, tests, "outward", other.ID, 201, "")
	s.requireLinks(t, s.owner, item.ID, "blocks outward Blocks: ATL-2", "relates_to outward Relates to: ATL-2", "duplicated_by inward Duplicated by: ATL-2",
		"depends_on outward Depends on: ATL-2", tests.OutwardKey+" outward Tests: ATL-2")
	s.requireLinks(t, s.owner, other.ID, "blocked_by inward Blocked by: ATL-1", "relates_to outward Relates to: ATL-1", "duplicates outward Duplicates: ATL-1",
		"required_by inward Required by: ATL-1", tests.InwardKey+" inward Tested by: ATL-1")

	// The same link again is refused, from whichever end. The opposite one is another link.
	blocks, relates := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Relates to")
	s.link(t, s.owner, item.ID, blocks, "outward", other.ID, 409, "RELATIONSHIP_EXISTS")
	s.link(t, s.owner, other.ID, blocks, "inward", item.ID, 409, "RELATIONSHIP_EXISTS")
	for _, direction := range []string{"outward", "inward"} {
		s.link(t, s.owner, item.ID, relates, direction, other.ID, 409, "RELATIONSHIP_EXISTS")
		s.link(t, s.owner, other.ID, relates, direction, item.ID, 409, "RELATIONSHIP_EXISTS")
	}
	s.link(t, s.owner, other.ID, blocks, "outward", item.ID, 201, "")

	// Either end can remove a link.
	before := s.readItem(t, s.owner, item.ID)
	s.unlink(t, s.owner, other.ID, strings.ToUpper(custom.ID), 204, "")
	s.unlink(t, s.owner, item.ID, custom.ID, 404, "NOT_FOUND")
	if got := s.readItem(t, s.owner, item.ID); !got.UpdatedAt.After(before.UpdatedAt) {
		t.Errorf("the end of the link left the update at %s", got.UpdatedAt)
	}
	s.requireLinks(t, s.owner, item.ID, "blocks outward Blocks: ATL-2", "blocked_by inward Blocked by: ATL-2", "relates_to outward Relates to: ATL-2",
		"duplicated_by inward Duplicated by: ATL-2", "depends_on outward Depends on: ATL-2")
	// Another name counts at once, and the key stays.
	s.rename(t, s.owner, blocks, `"name":"Stops"`, 200, "")
	got, _ := s.links(t, s.owner, item.ID)
	if got.Groups[0].Name != "Stops" || got.Groups[0].Key != "blocks" || got.Groups[0].KindID != blocks.ID {
		t.Errorf("the group is %+v, want blocks under its new name", got.Groups[0])
	}
}

// linkEntry writes the entry of the history about a link that kind and actor describe.
func linkEntry(kind, actor string, k relationshipKind, name, item string) string {
	value := `{"id":"` + k.ID + `","item":` + item + `,"name":"` + name + `"}`
	if kind == "linked" {
		return "linked by " + actor + ": relationship null to " + value
	}
	return "unlinked by " + actor + ": relationship " + value + " to null"
}

// itemReference writes a work item as the history shows it.
func itemReference(i workItem) string {
	return `{"id":"` + i.ID + `","key":"` + i.Key + `","title":"` + i.Title + `"}`
}

func testLinkHistory(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-history", "PAST")
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Build", "")
	depends := s.kindNamed(t, "Depends on")
	made, _ := s.link(t, s.owner, item.ID, depends, "outward", other.ID, 201, "")
	s.unlink(t, s.owner, item.ID, made.ID, 204, "")
	// Entries keep the names of their time, also without the kind.
	s.editItem(t, s.owner, s.readItem(t, s.owner, other.ID), `"title":"Built"`, 200, "")
	s.dropKind(t, s.owner, depends.ID, 204, "")
	entries, _ := s.history(t, s.owner, item.ID, "limit=2")
	if got, want := []string{entries[0].describe(), entries[1].describe()}, []string{linkEntry("unlinked", "link-history", depends, "Depends on", itemReference(other)),
		linkEntry("linked", "link-history", depends, "Depends on", itemReference(other))}; !slices.Equal(got, want) {
		t.Errorf("the history says %q, want %q", got, want)
	}
	entries, _ = s.history(t, s.owner, other.ID, "limit=3")
	if got, want := []string{entries[1].describe(), entries[2].describe()}, []string{linkEntry("unlinked", "link-history", depends, "Required by", itemReference(item)),
		linkEntry("linked", "link-history", depends, "Required by", itemReference(item))}; !slices.Equal(got, want) {
		t.Errorf("the other history says %q, want %q", got, want)
	}
}

func testLinkedProjects(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "link-projects", "HERE"), a.newWorkplace(t, "link-projects-elsewhere", "ELSE")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	item, there := s.newItem(t, s.list.ID, "Here", ""), s.newItem(t, s.team.list(t, next, "Next", "").ID, "There", "")
	relates := s.kindNamed(t, "Relates to")
	made, _ := s.link(t, s.owner, item.ID, relates, "outward", there.ID, 201, "")
	if made.Item.ProjectID != next.ID || made.Item.Key != "NEXT-1" {
		t.Errorf("linked %+v, want the work item of the next project", made)
	}
	if got := s.readItem(t, s.owner, there.ID); got.ProjectID != next.ID || got.ListID != there.ListID || got.Key != there.Key {
		t.Errorf("the linked work item is %+v, want it where it was", got)
	}

	// One person in both workspaces cannot connect them.
	a.state.AddMember(t, foreign.w.ID, s.w.OwnerID)
	foreign.assign(t, foreign.w.ID, s.w.OwnerID, foreign.roles(t)["Admin"])
	outside := foreign.newItem(t, foreign.list.ID, "Outside", "")
	_, b := s.link(t, s.owner, item.ID, relates, "outward", outside.ID, 400, "VALIDATION_FAILED")
	requireFields(t, b, "itemId")
	_, b = s.link(t, s.owner, item.ID, foreign.kindNamed(t, "Relates to"), "outward", there.ID, 400, "VALIDATION_FAILED")
	requireFields(t, b, "kindId")
	apiHTTP(t, a.base, "POST", foreign.path("work-items/"+item.ID+"/relationships"), linking(foreign.kindNamed(t, "Relates to").ID, "outward", outside.ID), s.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "DELETE", foreign.path("work-items/"+outside.ID+"/relationships/"+made.ID), "", s.owner, 404, "NOT_FOUND")
	s.requireLinks(t, s.owner, item.ID, "relates_to outward Relates to: NEXT-1")
	foreign.requireLinks(t, s.owner, outside.ID)
}

func testLinkRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-rights", "RITE")
	id, token := s.member(t, "link-author", s.role(t, "Author", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("edit_relationships", "CREATED_BY_ME", ""), grant("edit_relationships", "ASSIGNED_TO_ME", ""))...))
	own, _ := s.addItem(t, token, s.list.ID, "Own", "", 201, "")
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"]`)
	other := s.newItem(t, s.list.ID, "Other", "")
	blocks := s.kindNamed(t, "Blocks")
	seen, events := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	s.link(t, token, own.ID, blocks, "outward", other.ID, 403, "AUTH_FORBIDDEN")
	s.link(t, token, other.ID, blocks, "outward", own.ID, 403, "AUTH_FORBIDDEN")
	refusal := func(itemID, otherID string) string {
		return "failure AUTH_FORBIDDEN " + s.w.ID + ` {"item_id": "` + itemID + `", "kind_id": "` + blocks.ID + `", "other_item_id": "` + otherID + `"}`
	}
	requireAudit(t, a, seen, "work_item.link", refusal(own.ID, other.ID), refusal(other.ID, own.ID))
	if n := a.state.CountEvents(t, "work_item.changed"); n != events || !s.readItem(t, s.owner, own.ID).UpdatedAt.Equal(own.UpdatedAt) {
		t.Errorf("the refusals left %d events, want none and no update", n-events)
	}
	s.link(t, token, own.ID, blocks, "outward", mine.ID, 201, "")
	made, _ := s.link(t, s.owner, own.ID, blocks, "outward", other.ID, 201, "")

	// The reader sees both and may remove only the one between theirs.
	got, _ := s.links(t, token, own.ID)
	if links := got.Groups[0].Relationships; !got.CanEdit || len(links) != 2 || !links[0].CanDelete || links[1].CanDelete {
		t.Errorf("reads %+v, want one of two to delete", got)
	}
	if got, _ := s.links(t, token, other.ID); got.CanEdit || got.Groups[0].Relationships[0].CanDelete {
		t.Errorf("reads %+v, want nothing to change", got)
	}
	seen = a.audited(t)
	s.unlink(t, token, own.ID, made.ID, 403, "AUTH_FORBIDDEN")
	s.unlink(t, token, other.ID, made.ID, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.unlink", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+own.ID+`", "relationship_id": "`+made.ID+`"}`,
		"failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+other.ID+`", "relationship_id": "`+made.ID+`"}`)
	s.requireLinks(t, s.owner, own.ID, "blocks outward Blocks: RITE-2, RITE-3")
	s.unlink(t, token, mine.ID, got.Groups[0].Relationships[0].ID, 204, "")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+own.ID+"/relationships"), "", a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+own.ID+"/relationships"), "", "", 401, "AUTH_UNAUTHENTICATED")
}

func testHiddenLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-hiding", "HIDE")
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	hidden, item, open := s.newItem(t, inside.ID, "Hidden plan", ""), s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Build", "")
	s.restrict(t, s.owner, secret, true, 200, "")
	_, token := s.member(t, "link-hiding-member", s.roles(t)["Member"])
	blocks, relates := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Relates to")
	made, _ := s.link(t, s.owner, item.ID, blocks, "outward", hidden.ID, 201, "")
	s.link(t, s.owner, item.ID, blocks, "outward", open.ID, 201, "")
	s.link(t, s.owner, item.ID, relates, "outward", hidden.ID, 201, "")

	s.requireLinks(t, token, item.ID, "blocks outward Blocks: HIDE-3, 1 hidden", "relates_to outward Relates to: 1 hidden")
	s.requireLinks(t, s.owner, item.ID, "blocks outward Blocks: HIDE-1, HIDE-3", "relates_to outward Relates to: HIDE-1")
	_, read := s.links(t, token, item.ID)
	history, _ := apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+"/activities"), "", token, 200, "")
	for _, b := range [][]byte{read, history} {
		for _, leak := range []string{hidden.ID, "Hidden plan", "HIDE-1", made.ID} {
			if strings.Contains(string(b), leak) {
				t.Errorf("the answer discloses %s: %s", leak, b)
			}
		}
	}
	// Something was linked, whatever it is.
	entries, _ := s.history(t, token, item.ID, "limit=1")
	if got, want := entries[0].describe(), linkEntry("linked", "link-hiding", relates, "Relates to", `{"isHidden":true}`); got != want {
		t.Errorf("the entry reads %s, want %s", got, want)
	}

	// A hidden work item answers like one that does not exist, also when they are linked.
	seen := a.audited(t)
	_, absent := s.link(t, token, item.ID, blocks, "outward", unknownID, 400, "VALIDATION_FAILED")
	requireFields(t, absent, "itemId")
	for _, k := range []relationshipKind{blocks, s.kindNamed(t, "Duplicates")} {
		if _, b := s.link(t, token, item.ID, k, "outward", hidden.ID, 400, "VALIDATION_FAILED"); string(b) != string(absent) {
			t.Errorf("a hidden work item answers %s, want %s", b, absent)
		}
	}
	s.link(t, token, hidden.ID, blocks, "outward", item.ID, 404, "NOT_FOUND")
	s.unlink(t, token, item.ID, made.ID, 404, "NOT_FOUND")
	s.unlink(t, token, hidden.ID, made.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+hidden.ID+"/relationships"), "", token, 404, "NOT_FOUND")
	requireAudit(t, a, seen, "work_item.link")
	requireAudit(t, a, seen, "work_item.unlink")
	s.requireLinks(t, s.owner, hidden.ID, "blocked_by inward Blocked by: HIDE-2", "relates_to outward Relates to: HIDE-2")

	// The lack of a right at the start comes before anything about the other end.
	_, reader := s.member(t, "link-hiding-reader", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	for _, id := range []string{open.ID, hidden.ID, unknownID} {
		s.link(t, reader, item.ID, blocks, "outward", id, 403, "AUTH_FORBIDDEN")
	}
}

// testBlindLinks edits the relationships of a work item that the actor may not view.
func testBlindLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-blind", "DIM")
	id, token := s.member(t, "link-blind-editor", s.role(t, "Editor", append(all("folder.view", "work_item.edit_relationships"), grant("view", "ASSIGNED_TO_ME", ""))...))
	unseen, seen := s.newItem(t, s.list.ID, "Unseen", ""), s.newItem(t, s.list.ID, "Seen", `"assignees":["`+id+`"]`)
	other := s.newItem(t, s.list.ID, "Other", "")
	blocks := s.kindNamed(t, "Blocks")
	made, b := s.link(t, token, unseen.ID, blocks, "outward", seen.ID, 201, "")
	if made.Item.ID != seen.ID || strings.Contains(string(b), "Unseen") || strings.Contains(string(b), unseen.ID) {
		t.Errorf("the reply is %s, want only the work item that the actor may view", b)
	}
	s.requireLinks(t, s.owner, unseen.ID, "blocks outward Blocks: DIM-2")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+unseen.ID+"/relationships"), "", token, 404, "NOT_FOUND")
	// The other end still has to be visible.
	_, b = s.link(t, token, unseen.ID, blocks, "outward", other.ID, 400, "VALIDATION_FAILED")
	requireFields(t, b, "itemId")
	hidden, _ := s.link(t, s.owner, unseen.ID, blocks, "outward", other.ID, 201, "")
	s.unlink(t, token, unseen.ID, hidden.ID, 404, "NOT_FOUND")
	s.unlink(t, token, unseen.ID, made.ID, 204, "")
	s.requireLinks(t, s.owner, unseen.ID, "blocks outward Blocks: DIM-3")
	_, neither := s.member(t, "link-blind-neither", s.role(t, "Neither", all("folder.view")...))
	s.link(t, neither, unseen.ID, blocks, "outward", seen.ID, 404, "NOT_FOUND")
	s.unlink(t, neither, unseen.ID, hidden.ID, 404, "NOT_FOUND")
}

func testRefusedLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-refusing", "NO")
	item, other := s.newItem(t, s.list.ID, "One", ""), s.newItem(t, s.list.ID, "Two", "")
	blocks := s.kindNamed(t, "Blocks")
	made, _ := s.link(t, s.owner, item.ID, blocks, "outward", other.ID, 201, "")
	third := s.newItem(t, s.list.ID, "Three", "")
	path := s.path("work-items/" + item.ID + "/relationships")
	for body, fields := range map[string][]string{
		`{}`:                                   {"direction", "itemId", "kindId"},
		linking("blocks", "up", "NO-2"):        {"direction", "itemId", "kindId"},
		linking(blocks.ID, "outward", item.ID): {"itemId"},
		linking(blocks.ID, "outward", strings.ToUpper(item.ID)):      {"itemId"},
		linking(unknownID, "outward", other.ID):                      {"kindId"},
		linking(unknownID, "inward", unknownID):                      {"itemId", "kindId"},
		`{"kindId":"` + blocks.ID + `","itemId":"` + other.ID + `"}`: {"direction"},
	} {
		b, _ := apiHTTP(t, a.base, "POST", path, body, s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, fields...)
	}
	s.link(t, s.owner, unknownID, blocks, "outward", other.ID, 404, "NOT_FOUND")
	s.link(t, s.owner, "NO-1", blocks, "outward", other.ID, 400, "BAD_REQUEST")
	// A link belongs to its two work items.
	s.unlink(t, s.owner, third.ID, made.ID, 404, "NOT_FOUND")
	s.unlink(t, s.owner, item.ID, unknownID, 404, "NOT_FOUND")
	s.unlink(t, s.owner, item.ID, "first", 400, "BAD_REQUEST")
	s.requireLinks(t, s.owner, item.ID, "blocks outward Blocks: NO-2")
}

func testTrashedLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-trashing", "BIN")
	bin := s.team.list(t, s.project, "Bin", "")
	item, gone := s.newItem(t, s.list.ID, "Kept", ""), s.newItem(t, bin.ID, "Gone", "")
	blocks := s.kindNamed(t, "Blocks")
	made, _ := s.link(t, s.owner, item.ID, blocks, "outward", gone.ID, 201, "")
	deletion := s.discard(t, s.owner, "list", bin.ID)
	s.requireLinks(t, s.owner, item.ID)
	entries, _ := s.history(t, s.owner, item.ID, "limit=1")
	if got, want := entries[0].describe(), linkEntry("linked", "link-trashing", blocks, "Blocks", `{"isHidden":true}`); got != want {
		t.Errorf("the entry reads %s, want %s", got, want)
	}
	_, b := s.link(t, s.owner, item.ID, blocks, "outward", gone.ID, 400, "VALIDATION_FAILED")
	requireFields(t, b, "itemId")
	s.unlink(t, s.owner, item.ID, made.ID, 404, "NOT_FOUND")
	s.dropKind(t, s.owner, blocks.ID, 409, "RELATIONSHIP_KIND_IN_USE")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireLinks(t, s.owner, item.ID, "blocks outward Blocks: BIN-2")
	s.requireLinks(t, s.owner, gone.ID, "blocked_by inward Blocked by: BIN-1")

	// A purge ends the link, and the history of the one that stays.
	s.purge(t, s.owner, s.discard(t, s.owner, "list", bin.ID), 204, "")
	s.requireLinks(t, s.owner, item.ID)
	s.requireItemHistory(t, s.owner, item.ID, linkEntry("linked", "link-trashing", blocks, "Blocks", `{"isHidden":true}`), s.creation(t, item))
	s.dropKind(t, s.owner, blocks.ID, 204, "")
}

// creation returns the entry about the creation of a work item, as describe writes it.
func (s team) creation(t *testing.T, i workItem) string {
	t.Helper()
	entries, _ := s.history(t, s.owner, i.ID, "limit=100")
	return entries[len(entries)-1].describe()
}

func testArchivedLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-archiving", "LIVE")
	old, _ := s.team.project(t, s.owner, "OLD", selects(s.flow.ID), 201, "")
	item, aside := s.newItem(t, s.list.ID, "Live", ""), s.newItem(t, s.team.list(t, old, "Old", "").ID, "Aside", "")
	blocks, relates := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Relates to")
	made, _ := s.link(t, s.owner, item.ID, blocks, "outward", aside.ID, 201, "")
	s.archive(t, s.owner, s.refreshed(t, old), true, 200, "")
	for _, ends := range [][2]string{{item.ID, aside.ID}, {aside.ID, item.ID}} {
		s.link(t, s.owner, ends[0], relates, "outward", ends[1], 409, "PROJECT_ARCHIVED")
		s.unlink(t, s.owner, ends[0], made.ID, 409, "PROJECT_ARCHIVED")
	}
	s.requireLinks(t, s.owner, item.ID, "blocks outward Blocks: OLD-1")
	s.requireLinks(t, s.owner, aside.ID, "blocked_by inward Blocked by: LIVE-1")
}

// testRequiredLink moves a work item once it has the relationship that the transition needs.
func testRequiredLink(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "link-requiring")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, `{"kind":"relationship","key":"blocked_by"}`)
	l := s.itemsIn(t, "NEED", w)
	secret := s.folder(t, l.project, "Secret", "")
	inside := s.list(t, l.project, "Inside", secret.ID)
	hidden, item, other := s.newItem(t, inside.ID, "Hidden", ""), s.newItem(t, l.list.ID, "Ship", ""), s.newItem(t, l.list.ID, "Other", "")
	s.restrict(t, s.owner, secret, true, 200, "")
	_, token := s.worker(t, "link-requiring-worker", w, edge)
	missing := unmetDetail{"statusId", []string{"Add a relationship of the kind blocked_by"}, w.Transitions[0].Requirements[0]}
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing)
	// The other direction is another relationship.
	blocks := s.kindNamed(t, "Blocks")
	s.link(t, s.owner, item.ID, blocks, "outward", other.ID, 201, "")
	item = s.readItem(t, token, item.ID)
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing)

	// One with a work item that they may not view counts, but not while that is in the Trash.
	s.link(t, s.owner, item.ID, blocks, "inward", hidden.ID, 201, "")
	deletion := s.discard(t, s.owner, "list", inside.ID)
	item = s.readItem(t, token, item.ID)
	requireUnmet(t, s.refuseSubmission(t, token, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET"), missing)
	s.restore(t, s.owner, deletion, "", 204, "")
	if moved, _ := s.submit(t, token, item, edge, "", 200, ""); moved.Status.Name != "Ready to Test" {
		t.Errorf("the work item is in %s, want Ready to Test", moved.Status.Name)
	}
}

func testLinkedKindInUse(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-using", "USE")
	item, other := s.newItem(t, s.list.ID, "One", ""), s.newItem(t, s.list.ID, "Two", "")
	similar, _ := s.kind(t, s.owner, `{"name":"Similar to"}`, 201, "")
	made, _ := s.link(t, s.owner, item.ID, similar, "outward", other.ID, 201, "")
	seen := a.audited(t)
	s.dropKind(t, s.owner, similar.ID, 409, "RELATIONSHIP_KIND_IN_USE")
	requireAudit(t, a, seen, "relationship_kind.delete", "failure RELATIONSHIP_KIND_IN_USE "+s.w.ID+` {"name": "Similar to", "kind_id": "`+similar.ID+`"}`)
	s.unlink(t, s.owner, item.ID, made.ID, 204, "")
	s.dropKind(t, s.owner, similar.ID, 204, "")
}

func testLinkLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-limiting", "MANY")
	item, last := s.newItem(t, s.list.ID, "Hub", ""), s.newItem(t, s.list.ID, "Last", "")
	relates := s.kindNamed(t, "Relates to")
	for i := range 200 {
		spoke := s.newItem(t, s.list.ID, fmt.Sprintf("Spoke %d", i), "")
		s.link(t, s.owner, item.ID, relates, "outward", spoke.ID, 201, "")
	}
	for _, ends := range [][2]string{{item.ID, last.ID}, {last.ID, item.ID}} {
		_, b := s.link(t, s.owner, ends[0], relates, "outward", ends[1], 400, "VALIDATION_FAILED")
		requireFields(t, b, "itemId")
	}
	if got, _ := s.links(t, s.owner, item.ID); len(got.Groups[0].Relationships) != 200 {
		t.Errorf("the work item has %d relationships, want 200", len(got.Groups[0].Relationships))
	}
}

func testLinkRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-racing", "RACE")
	item, other := s.newItem(t, s.list.ID, "One", ""), s.newItem(t, s.list.ID, "Two", "")
	relates, blocks := s.kindNamed(t, "Relates to"), s.kindNamed(t, "Blocks")
	here := sent{"POST", "work-items/" + item.ID + "/relationships", linking(relates.ID, "outward", other.ID)}
	there := sent{"POST", "work-items/" + other.ID + "/relationships", linking(relates.ID, "outward", item.ID)}
	if got := s.race(t, [2]sent{here, there}); got != [2]int{201, 409} {
		t.Errorf("the same link from both ends = %v, want 201 and 409", got)
	}
	s.requireLinks(t, s.owner, item.ID, "relates_to outward Relates to: RACE-2")
	if entries, _ := s.history(t, s.owner, item.ID, ""); len(entries) != 2 {
		t.Errorf("the history has %d entries, want the creation and one link", len(entries))
	}
	remove := sent{"DELETE", "relationship-kinds/" + blocks.ID, ""}
	use := sent{"POST", "work-items/" + item.ID + "/relationships", linking(blocks.ID, "outward", other.ID)}
	if got := s.race(t, [2]sent{use, remove}); got != [2]int{201, 409} {
		t.Errorf("a link and the end of its kind = %v, want 201 and 409", got)
	}
	links, _ := s.links(t, s.owner, item.ID)
	end := sent{"DELETE", "work-items/" + item.ID + "/relationships/" + links.Groups[0].Relationships[0].ID, ""}
	if got := s.race(t, [2]sent{end, end}); got != [2]int{204, 404} {
		t.Errorf("the end of a link twice = %v, want 204 and 404", got)
	}
	if got := s.race(t, [2]sent{remove, use}); got != [2]int{204, 400} {
		t.Errorf("the end of a kind and a link = %v, want 204 and 400", got)
	}
}

// testFailedLinks lets the database fail a change after its first statements.
func testFailedLinks(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "link-failing", "FAIL")
	item, other := s.newItem(t, s.list.ID, "One", ""), s.newItem(t, s.list.ID, "Two", "")
	blocks, relates := s.kindNamed(t, "Blocks"), s.kindNamed(t, "Relates to")
	made, _ := s.link(t, s.owner, item.ID, blocks, "outward", other.ID, 201, "")
	before, there := s.itemState(t, item.ID), s.itemState(t, other.ID)
	links, _ := s.links(t, s.owner, item.ID)
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		s.link(t, s.owner, item.ID, relates, "outward", other.ID, 500, "INTERNAL_ERROR")
		s.unlink(t, s.owner, item.ID, made.ID, 500, "INTERNAL_ERROR")
		repair()
	}
	if s.itemState(t, item.ID) != before || s.itemState(t, other.ID) != there {
		t.Error("the failures changed a work item or its history")
	}
	if got, _ := s.links(t, s.owner, item.ID); !reflect.DeepEqual(got, links) {
		t.Errorf("after the failures the relationships are %+v, want %+v", got, links)
	}
}
