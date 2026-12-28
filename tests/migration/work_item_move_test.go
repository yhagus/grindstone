package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// moveImpact is what a move of work items asks for and takes away, as one reader sees it.
type moveImpact struct {
	Revision        string
	Statuses        []moveMapping
	Types           []moveMapping
	Fields          []moveEntry
	Discarded       []moveEntry
	HiddenDiscarded int
}

type moveMapping struct {
	StatusID, TypeID, Name string
	Items                  int
	ReplacementIDs         []string
}

type moveEntry struct {
	Key, Name  string
	Items      int
	IsRequired *bool
}

// String describes i in one line, without its revision and the replacements.
func (i moveImpact) String() string {
	parts := []string{}
	for _, s := range i.Statuses {
		parts = append(parts, fmt.Sprintf("status %s %d", s.Name, s.Items))
	}
	for _, k := range i.Types {
		parts = append(parts, fmt.Sprintf("type %s %d", k.Name, k.Items))
	}
	for _, f := range i.Fields {
		parts = append(parts, fmt.Sprintf("field %s %s %d", f.Key, f.Name, f.Items))
	}
	for _, d := range i.Discarded {
		parts = append(parts, strings.Join(strings.Fields(fmt.Sprintf("lost %s %s %d", d.Key, d.Name, d.Items)), " "))
	}
	return strings.Join(append(parts, fmt.Sprintf("hidden %d", i.HiddenDiscarded)), "; ")
}

// moved is the answer to a move.
type moved struct {
	Items      []workItem
	MovedCount int
}

// testWorkItemMoves moves work items between lists and projects on a server of its own.
func testWorkItemMoves(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("keys", func(t *testing.T) { testMovedKeys(t, a) })
	t.Run("several projects at once", func(t *testing.T) { testMoveFromSeveralProjects(t, a) })
	t.Run("rights at both ends", func(t *testing.T) { testMoveRights(t, a) })
	t.Run("refused moves", func(t *testing.T) { testRefusedItemMoves(t, a) })
	t.Run("conflicts", func(t *testing.T) { testMoveConflicts(t, a) })
	t.Run("statuses", func(t *testing.T) { testMovedStatuses(t, a) })
	t.Run("types", func(t *testing.T) { testMovedTypes(t, a) })
	t.Run("required fields", func(t *testing.T) { testMovedRequiredFields(t, a) })
	t.Run("what gets lost", func(t *testing.T) { testMoveLosses(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenMoveLosses(t, a) })
	t.Run("a hierarchy", func(t *testing.T) { testMovedHierarchy(t, a) })
	t.Run("a hierarchy within the project", func(t *testing.T) { testHierarchyWithinProject(t, a) })
	t.Run("an archived parent", func(t *testing.T) { testMoveFromArchivedParent(t, a) })
	t.Run("sub-items in the Trash", func(t *testing.T) { testTrashedSubItemsOfMove(t, a) })
	t.Run("rights on sub-items", func(t *testing.T) { testMovedSubItemRights(t, a) })
	t.Run("hidden places in the history", func(t *testing.T) { testHiddenMovePlaces(t, a) })
	t.Run("a hundred at once", func(t *testing.T) { testLargeMove(t, a) })
	t.Run("hundreds of sub-items", func(t *testing.T) { testLargeHierarchyMove(t, a) })
}

// foreseeMove asks what a move of the work items to the list would take.
func (s team) foreseeMove(t *testing.T, token, listID string, status int, code string, items ...workItem) (moveImpact, []byte) {
	t.Helper()
	ids := make([]string, len(items))
	for n, i := range items {
		ids[n] = i.ID
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-moves/preview"), `{"listId":"`+listID+`","itemIds":`+jsonList(ids)+`}`, token, status, code)
	return decoded[moveImpact](t, b), b
}

// relocationBody writes a move of work items as they were last seen. members are further JSON
// members.
func relocationBody(listID, revision, members string, items ...workItem) string {
	named := make([]string, len(items))
	for n, i := range items {
		named[n] = `{"id":"` + i.ID + `","updatedAt":"` + written(i.UpdatedAt) + `"}`
	}
	return strings.TrimSuffix(`{"listId":"`+listID+`","revision":"`+revision+`","items":[`+strings.Join(named, ",")+`],`+members, ",") + "}"
}

// relocate asks for a move after a look at its impact.
func (s team) relocate(t *testing.T, token, listID, members string, status int, code string, items ...workItem) (moved, []byte) {
	t.Helper()
	impact, _ := s.foreseeMove(t, token, listID, 200, "", items...)
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-moves"), relocationBody(listID, impact.Revision, members, items...), token, status, code)
	return decoded[moved](t, b), b
}

// moveOne has the owner move one work item that needs no decision.
func (s team) moveOne(t *testing.T, listID string, i workItem) workItem {
	t.Helper()
	done, b := s.relocate(t, s.owner, listID, "", 200, "", i)
	if len(done.Items) != 1 || done.Items[0].ID != i.ID || done.Items[0].ListID != listID {
		t.Fatalf("moved as %s, want the work item in the other list", b)
	}
	return done.Items[0]
}

// requireAddress requires that each key leads the owner of token to the work item under its
// current key, and nobody anywhere when current is empty.
func (s team) requireAddress(t *testing.T, token, current string, keys ...string) {
	t.Helper()
	for _, key := range keys {
		status, code := 200, ""
		if current == "" {
			status, code = 404, "NOT_FOUND"
		}
		b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-addresses/"+key), "", token, status, code)
		if got := decoded[workItem](t, b).Key; got != current {
			t.Errorf("%s leads to %q, want %q", key, got, current)
		}
	}
}

func testMovedKeys(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-keys", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	ops, _ := s.team.project(t, s.owner, "OPS", selects(s.flow.ID), 201, "")
	inLab, inOps := s.team.list(t, lab, "Lab list", ""), s.team.list(t, ops, "Ops list", "")
	s.newItem(t, inLab.ID, "First of the lab", "")
	item := s.newItem(t, s.list.ID, "Traveller", "")
	created := s.creation(t, item)
	bystander := s.newItem(t, s.list.ID, "Bystander", "")

	events := a.state.CountEvents(t, "work_item.changed")
	within := s.moveOne(t, other.ID, item)
	if within.Key != "ATL-1" || within.ProjectID != s.project.ID || within.StatusID != item.StatusID || !within.UpdatedAt.After(item.UpdatedAt) {
		t.Errorf("moved to %+v, want ATL-1 in the same project and status with a later update", within)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+1 {
		t.Errorf("the move left %d events, want one", n-events)
	}
	there := s.moveOne(t, inLab.ID, within)
	if there.Key != "LAB-2" || there.ProjectID != lab.ID {
		t.Errorf("moved to %+v, want LAB-2", there)
	}
	s.requireAddress(t, s.owner, "LAB-2", "ATL-1", "atl-1", "LAB-2")
	further := s.moveOne(t, inOps.ID, there)
	s.requireAddress(t, s.owner, "OPS-1", "ATL-1", "LAB-2", "OPS-1")
	// Nobody gets a former key, and the work item has its own again when it returns.
	if next := s.newItem(t, inLab.ID, "Next of the lab", ""); next.Key != "LAB-3" {
		t.Errorf("the next key is %s, want LAB-3", next.Key)
	}
	home := s.moveOne(t, s.list.ID, further)
	if home.Key != "ATL-1" || home.ID != item.ID || home.Title != "Traveller" || !home.CreatedAt.Equal(item.CreatedAt) {
		t.Errorf("returned as %+v, want ATL-1, the same work item", home)
	}
	s.requireAddress(t, s.owner, "ATL-1", "ATL-1", "LAB-2", "OPS-1")
	if next := s.newItem(t, s.list.ID, "Next", ""); next.Key != "ATL-3" {
		t.Errorf("the next key is %s, want ATL-3", next.Key)
	}

	const by = "moved by move-keys: "
	at := func(listID, list, to, toList string) string {
		return "list " + reference(listID, list) + " to " + reference(to, toList)
	}
	from := func(p project, name string, to project, toName string) string {
		return "; project " + reference(p.ID, name) + " to " + reference(to.ID, toName)
	}
	s.requireItemHistory(t, s.owner, item.ID,
		by+at(inOps.ID, "Ops list", s.list.ID, "List")+from(ops, "OPS", s.project, "ATL")+`; key "OPS-1" to "ATL-1"`,
		by+at(inLab.ID, "Lab list", inOps.ID, "Ops list")+from(lab, "LAB", ops, "OPS")+`; key "LAB-2" to "OPS-1"`,
		by+at(other.ID, "Other", inLab.ID, "Lab list")+from(s.project, "ATL", lab, "LAB")+`; key "ATL-1" to "LAB-2"`,
		by+at(s.list.ID, "List", other.ID, "Other"),
		created)
	if got := s.readItem(t, s.owner, bystander.ID); !reflect.DeepEqual(got, bystander) {
		t.Errorf("another work item is %+v, want %+v", got, bystander)
	}

	// A former key outlives the project that gave it.
	away := s.moveOne(t, inLab.ID, home)
	s.purge(t, s.owner, s.discard(t, s.owner, "project", ops.ID), 204, "")
	if away.Key != "LAB-2" {
		t.Errorf("the key is %s, want LAB-2 again", away.Key)
	}
	s.requireAddress(t, s.owner, "LAB-2", "ATL-1", "LAB-2", "OPS-1")
	if got := titles(s.foundItems(t, s.owner, "query=OPS-1")); !slices.Equal(got, []string{"Traveller"}) {
		t.Errorf("a search for the former key finds %q", got)
	}
}

func testMoveFromSeveralProjects(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-several", "ATL")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	near, there := s.team.list(t, lab, "Near", ""), s.team.list(t, lab, "There", "")
	parent := s.newItem(t, near.ID, "Parent", "")
	within, away := s.newItem(t, near.ID, "Within", childOf(parent.ID)), s.newItem(t, s.list.ID, "Away", "")
	done, b := s.relocate(t, s.owner, there.ID, "", 200, "", away, within)
	if len(done.Items) != 2 || done.Items[0].Key != "LAB-3" || done.Items[1].Key != "LAB-2" || !reflect.DeepEqual(done.Items[1].Parent, shownParent(parent)) {
		t.Errorf("moved as %s, want a new key for one, and the key and parent of the other as they were", b)
	}
}

// refuseMove requires that both the preview and the move answer alike and change nothing.
func (s team) refuseMove(t *testing.T, token, listID string, status int, code string, items ...workItem) []byte {
	t.Helper()
	before := s.movedState(t, items...)
	_, preview := s.foreseeMove(t, token, listID, status, code, items...)
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-moves"), relocationBody(listID, "any", "", items...), token, status, code)
	if string(b) != string(preview) {
		t.Errorf("the move answers %s and its preview %s", b, preview)
	}
	if after := s.movedState(t, items...); after != before {
		t.Errorf("after the refusal the work items are\n%s\nwant\n%s", after, before)
	}
	return b
}

// movedState is everything about work items that a refused move has to leave alone.
func (s team) movedState(t *testing.T, items ...workItem) string {
	t.Helper()
	state := fmt.Sprintln(s.state.CountEvents(t, "work_item.changed"))
	for _, i := range items {
		if i.ID != unknownID {
			state += s.itemState(t, i.ID) + "\n"
		}
	}
	return state
}

// mover are the grants of somebody who may move every work item between the places that they
// reach.
func mover() []roleGrant {
	return append(all("folder.view", "work_item.view", "work_item.view_field", "work_item.create"), grant("edit_field", "ALL", "list"))
}

func testMoveRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-rights", "FROM")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	there := s.team.list(t, next, "There", "")
	item, second := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Second", "")
	whole, viewer := s.role(t, "Mover", mover()...), s.role(t, "Viewer", all("folder.view", "work_item.view", "work_item.view_field")...)
	editor := s.role(t, "Editor", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ALL", "title"))...)
	own := s.role(t, "Own", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ASSIGNED_TO_ME", "list"))...)
	blind := s.role(t, "Blind", append(all("folder.view", "work_item.create"), grant("edit_field", "ALL", "list"))...)

	// Rights only at the origin, and then a view of the destination without the right to create.
	id, origin := s.member(t, "move-origin")
	s.assign(t, s.project.ID, id, whole)
	s.refuseMove(t, origin, there.ID, 404, "NOT_FOUND", item)
	s.assign(t, next.ID, id, viewer)
	s.refuseMove(t, origin, there.ID, 403, "AUTH_FORBIDDEN", item)
	s.replace(t, s.owner, next.ID, id, nil, []workspaceRole{viewer}, 200, "")
	// The right to create at the destination, and at the origin only that to edit another field.
	id, destination := s.member(t, "move-destination")
	s.assign(t, next.ID, id, whole)
	s.refuseMove(t, destination, there.ID, 404, "NOT_FOUND", item)
	s.assign(t, s.project.ID, id, editor)
	s.refuseMove(t, destination, there.ID, 403, "AUTH_FORBIDDEN", item)
	s.replace(t, s.owner, s.project.ID, id, nil, []workspaceRole{editor}, 200, "")
	// One of two is enough to refuse both.
	ada, assigned := s.member(t, "move-assigned", own)
	second, _ = s.editItem(t, s.owner, second, assignment("", ada), 200, "")
	seen := a.audited(t)
	s.refuseMove(t, assigned, there.ID, 403, "AUTH_FORBIDDEN", second, item)
	requireAudit(t, a, seen, "work_item.move", "failure AUTH_FORBIDDEN "+s.w.ID+` {"list_id": "`+there.ID+`", "item_ids": ["`+second.ID+`", "`+item.ID+`"]}`)
	// A move needs a view, because it says what gets lost.
	_, unseeing := s.member(t, "move-blind", blind)
	s.refuseMove(t, unseeing, there.ID, 403, "AUTH_FORBIDDEN", item)
	missing := item
	missing.ID = unknownID
	absent := s.refuseMove(t, assigned, there.ID, 404, "NOT_FOUND", second, missing)
	if hidden := s.refuseMove(t, destination, there.ID, 404, "NOT_FOUND", item); string(hidden) != string(absent) {
		t.Errorf("a hidden work item answers %s, want %s", hidden, absent)
	}
	s.refuseMove(t, a.token, there.ID, 403, "AUTH_FORBIDDEN", item)
	s.refuseMove(t, "", there.ID, 401, "AUTH_UNAUTHENTICATED", item)

	// No refusal used up a key.
	done, b := s.relocate(t, assigned, there.ID, "", 200, "", second)
	if len(done.Items) != 1 || done.Items[0].Key != "NEXT-1" || done.MovedCount != 1 {
		t.Errorf("moved as %s, want NEXT-1", b)
	}
	s.moveOne(t, there.ID, item)
	// Who may view the work item now decides, not who could before.
	s.requireAddress(t, destination, "NEXT-2", "FROM-1", "NEXT-2")
	s.requireAddress(t, origin, "", "FROM-1", "NEXT-2")
	for _, path := range []string{"", "/activities", "/sub-items"} {
		apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+path), "", origin, 404, "NOT_FOUND")
	}

	// Whoever may not view it afterwards still learns that it moved, and nothing else.
	id, giving := s.member(t, "move-giving")
	s.assign(t, s.project.ID, id, whole)
	s.assign(t, next.ID, id, s.role(t, "Drop", all("folder.view", "work_item.create")...))
	given := s.newItem(t, s.list.ID, "Given away", "")
	_, b = s.relocate(t, giving, there.ID, "", 200, "", given)
	if left := decoded[struct{ Items []map[string]any }](t, b).Items; len(left) != 1 || len(left[0]) != 2 || left[0]["id"] != given.ID || left[0]["updatedAt"] == nil {
		t.Errorf("the reply is %s, want only the ID and the update", b)
	}
	s.requireAddress(t, giving, "", "FROM-3", "NEXT-3")
}

func testRefusedItemMoves(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "move-refusing", "NO"), a.newWorkplace(t, "move-refusing-elsewhere", "ELSE")
	other := s.team.list(t, s.project, "Other", "")
	item, second := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, other.ID, "Second", "")
	b := s.refuseMove(t, s.owner, other.ID, 400, "VALIDATION_FAILED", item, second)
	requireFields(t, b, "listId")
	outside := foreign.newItem(t, foreign.list.ID, "Outside", "")
	unknown := outside
	unknown.ID = unknownID
	s.refuseMove(t, s.owner, unknownID, 404, "NOT_FOUND", item)
	s.refuseMove(t, s.owner, foreign.list.ID, 404, "NOT_FOUND", item)
	s.refuseMove(t, s.owner, other.ID, 404, "NOT_FOUND", item, unknown)
	s.foreseeMove(t, s.owner, other.ID, 404, "NOT_FOUND", item, outside)

	many := make([]workItem, 101)
	for n := range many {
		many[n] = workItem{ID: fmt.Sprintf("01930000-0000-7000-8000-%012d", n), UpdatedAt: item.UpdatedAt}
	}
	upper := item
	upper.ID = strings.ToUpper(item.ID)
	for name, items := range map[string][]workItem{"none": nil, "too many": many, "one twice": {item, upper}} {
		_, b := s.foreseeMove(t, s.owner, other.ID, 400, "VALIDATION_FAILED", items...)
		requireFields(t, b, "itemIds")
		b, _ = apiHTTP(t, a.base, "POST", s.path("work-item-moves"), relocationBody(other.ID, "any", "", items...), s.owner, 400, "VALIDATION_FAILED")
		requireFields(t, b, "items")
		if t.Failed() {
			t.Fatalf("with %s", name)
		}
	}
	b, _ = apiHTTP(t, a.base, "POST", s.path("work-item-moves"), `{"items":[{"id":"first"}]}`, s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "items.0.id", "items.0.updatedAt", "listId", "revision")

	empty, _ := s.team.project(t, s.owner, "EMPTY", "", 201, "")
	s.refuseMove(t, s.owner, s.team.list(t, empty, "Without", "").ID, 409, "LIST_WITHOUT_WORKFLOW", item)
	old, _ := s.team.project(t, s.owner, "OLD", selects(s.flow.ID), 201, "")
	aside := s.team.list(t, old, "Aside", "")
	kept := s.newItem(t, aside.ID, "Kept", "")
	s.archive(t, s.owner, s.refreshed(t, old), true, 200, "")
	s.refuseMove(t, s.owner, aside.ID, 409, "PROJECT_ARCHIVED", item)
	s.refuseMove(t, s.owner, other.ID, 409, "PROJECT_ARCHIVED", item, kept)

	// What is in the Trash is not there, a work item no more than a list.
	bin := s.team.list(t, s.project, "Bin", "")
	gone := s.newItem(t, bin.ID, "Gone", "")
	deletion := s.discard(t, s.owner, "list", bin.ID)
	s.foreseeMove(t, s.owner, other.ID, 404, "NOT_FOUND", gone)
	s.refuseMove(t, s.owner, bin.ID, 404, "NOT_FOUND", item)
	s.restore(t, s.owner, deletion, "", 204, "")
	if got := s.readItem(t, s.owner, gone.ID); got.ListID != bin.ID || !got.UpdatedAt.Equal(gone.UpdatedAt) {
		t.Errorf("the restored work item is %+v, want it where it was", got)
	}
}

func testMoveConflicts(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-conflicts", "RACE")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(s.flow.ID), 201, "")
	there := s.team.list(t, next, "There", "")
	item, second := s.newItem(t, s.list.ID, "Item", ""), s.newItem(t, s.list.ID, "Second", "")
	send := func(revision string, status int, code string, items ...workItem) {
		t.Helper()
		before := s.movedState(t, item, second)
		apiHTTP(t, a.base, "POST", s.path("work-item-moves"), relocationBody(there.ID, revision, "", items...), s.owner, status, code)
		if after := s.movedState(t, item, second); status != 200 && after != before {
			t.Errorf("after the refusal the work items are\n%s\nwant\n%s", after, before)
		}
	}
	impact, _ := s.foreseeMove(t, s.owner, there.ID, 200, "", item, second)
	if again, _ := s.foreseeMove(t, s.owner, there.ID, 200, "", second, item); again.Revision != impact.Revision {
		t.Error("the same move has another revision")
	}
	// One of two that changed, seen before or after the change.
	stale := second
	second, _ = s.editItem(t, s.owner, second, `"title":"Renamed"`, 200, "")
	send(impact.Revision, 409, "WORK_ITEM_CHANGED", item, stale)
	send(impact.Revision, 409, "IMPACT_CHANGED", item, second)
	impact, _ = s.foreseeMove(t, s.owner, there.ID, 200, "", item, second)
	send(impact.Revision, 409, "IMPACT_CHANGED", item)
	// What the destination asks for counts too, also when nobody lacks it.
	s.enable(t, "lists/"+there.ID, activation(s.field(t, "move_note", "Note", "text", ""), true, false, ""))
	send(impact.Revision, 409, "IMPACT_CHANGED", item, second)

	// Two moves of one work item, of which only the first can happen.
	other := s.team.list(t, s.project, "Other", "")
	away, _ := s.foreseeMove(t, s.owner, there.ID, 200, "", item)
	near, _ := s.foreseeMove(t, s.owner, other.ID, 200, "", item)
	got := s.race(t, [2]sent{{"POST", "work-item-moves", relocationBody(there.ID, away.Revision, "", item)}, {"POST", "work-item-moves", relocationBody(other.ID, near.Revision, "", item)}})
	if got != [2]int{200, 409} {
		t.Errorf("two moves at once = %v, want 200 and 409", got)
	}
	// A move and a creation at the destination, which both need the next key.
	impact, _ = s.foreseeMove(t, s.owner, there.ID, 200, "", second)
	got = s.race(t, [2]sent{{"POST", "work-item-moves", relocationBody(there.ID, impact.Revision, "", second)}, {"POST", "work-items", `{"listId":"` + there.ID + `","title":"New"}`}})
	if got != [2]int{200, 201} {
		t.Errorf("a move beside a creation = %v, want 200 and 201", got)
	}
	keys := map[string]string{}
	for _, i := range s.foundItems(t, s.owner, "projectId="+next.ID) {
		keys[i.Key] = i.Title
	}
	if want := map[string]string{"NEXT-1": "Item", "NEXT-2": "Renamed", "NEXT-3": "New"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("the keys are %v, want %v", keys, want)
	}

	// A failure in the middle leaves everything, the next key included.
	item = s.newItem(t, s.list.ID, "Late", "")
	for _, table := range []string{"work_item_keys", "work_item_activities", "outbox_events"} {
		impact, _ = s.foreseeMove(t, s.owner, there.ID, 200, "", item)
		repair := a.state.FailRows(t, "INSERT", table)
		send(impact.Revision, 500, "INTERNAL_ERROR", item)
		repair()
	}
	if done := s.moveOne(t, there.ID, item); done.Key != "NEXT-4" {
		t.Errorf("moved as %s, want NEXT-4", done.Key)
	}
}

// mapped writes the members for replacements of statuses.
func mapped(replacements ...string) string {
	return `"statusReplacements":[` + strings.Join(replacements, ",") + `]`
}

// retyped writes the members for replacements of types, each a type with the next one.
func retyped(ids ...string) string {
	pairs := []string{}
	for n := 0; n < len(ids); n += 2 {
		pairs = append(pairs, `{"typeId":"`+ids[n]+`","replacementId":"`+ids[n+1]+`"}`)
	}
	return `"typeReplacements":[` + strings.Join(pairs, ",") + `]`
}

const acceptingLoss = `"acceptDiscarded":true`

// refuseMapping requires that a move with a present preview fails and changes nothing.
func (s team) refuseMapping(t *testing.T, token, listID, members string, status int, code string, items ...workItem) []byte {
	t.Helper()
	before := s.movedState(t, items...)
	_, b := s.relocate(t, token, listID, members, status, code, items...)
	if after := s.movedState(t, items...); after != before {
		t.Errorf("after the refusal the work items are\n%s\nwant\n%s", after, before)
	}
	if err := checkValue("body", decoded[any](t, b), *problem); err != nil {
		t.Error(err)
	}
	return b
}

func testMovedStatuses(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-statuses", "ATL")
	other := s.release(t, "Other delivery")
	list, _ := s.change(t, s.owner, s.team.list(t, s.project, "Released", ""), selects(other.ID), 200, "")
	place := func(title, status string) workItem {
		i := s.newItem(t, s.list.ID, title, "")
		a.state.PlaceWorkItem(t, i.ID, s.list.ID, s.flow.status(t, status))
		return s.readItem(t, s.owner, i.ID)
	}
	first, second, done := place("First", "Pending"), place("Second", "Pending"), place("Done", "Done")
	_, member := s.member(t, "move-statuses-member", s.role(t, "Mover", mover()...))
	// The project alone does not make somebody decide across effects.
	id, lead := s.member(t, "move-statuses-lead", s.role(t, "Lead", mover()...))
	s.replace(t, s.owner, s.project.ID, id, []workspaceRole{s.role(t, "Designer", append(mover(), all("workflow.manage")...)...)}, nil, 200, "")

	impact, b := s.foreseeMove(t, member, list.ID, 200, "", first, second, done)
	if got := impact.String(); got != "status Done 1; status Pending 2; hidden 0" {
		t.Errorf("the impact is %s, want one in Done and two in Pending: %s", got, b)
	}
	from := func(name string) string { return s.flow.status(t, name) }
	to := func(name string) string { return other.status(t, name) }
	if impact.Statuses[0].StatusID != from("Done") || !slices.Equal(impact.Statuses[0].ReplacementIDs, []string{to("Done"), to("Released")}) ||
		impact.Statuses[1].StatusID != from("Pending") || !slices.Equal(impact.Statuses[1].ReplacementIDs, []string{to("Pending")}) {
		t.Errorf("the replacements are %s, want those with the same effect", b)
	}
	if impact, _ := s.foreseeMove(t, lead, list.ID, 200, "", first); !slices.Equal(impact.Statuses[0].ReplacementIDs, []string{to("Pending")}) {
		t.Errorf("the lead of the project can choose %q, want Pending", impact.Statuses[0].ReplacementIDs)
	}
	all := []string{to("Pending"), to("Ready to Test"), to("Done"), to("Released"), to("Dropped")}
	if impact, _ := s.foreseeMove(t, s.owner, list.ID, 200, "", first); !slices.Equal(impact.Statuses[0].ReplacementIDs, all) {
		t.Errorf("the owner can choose %q, want every status", impact.Statuses[0].ReplacementIDs)
	}

	unmapped := `{"details":[{"errors":["Name a replacement for each status in the preview"],"field":"statusReplacements"}],"errorCode":"MOVE_MAPPING_REQUIRED","message":"Conflict","statusCode":409}`
	for _, members := range []string{"", mapped(replacing(from("Pending"), to("Pending")))} {
		if b := s.refuseMapping(t, member, list.ID, members, 409, "MOVE_MAPPING_REQUIRED", first, second, done); jsonOf(decoded[any](t, b)) != unmapped {
			t.Errorf("the answer is %s, want %s", b, unmapped)
		}
	}
	for _, replacement := range []string{replacing(from("Pending"), from("Pending")), replacing(from("Pending"), unknownID), replacing(from("Ready to Test"), to("Ready to Test")), replacing(unknownID, to("Done"))} {
		b := s.refuseMapping(t, member, list.ID, mapped(replacement), 400, "VALIDATION_FAILED", first)
		requireFields(t, b, "statusReplacements")
	}
	twice := s.refuseMapping(t, member, list.ID, mapped(replacing(from("Pending"), to("Pending")), replacing(strings.ToUpper(from("Pending")), to("Pending"))), 400, "VALIDATION_FAILED", first)
	requireFields(t, twice, "statusReplacements")
	// Nobody completes work with a move.
	completing := mapped(replacing(from("Pending"), to("Done")))
	s.refuseMapping(t, member, list.ID, completing, 409, "STATUS_EFFECT_MISMATCH", first)
	s.refuseMapping(t, lead, list.ID, completing, 409, "STATUS_EFFECT_MISMATCH", first)

	moved, _ := s.relocate(t, member, list.ID, mapped(replacing(strings.ToUpper(from("Pending")), to("Pending")), replacing(from("Done"), strings.ToUpper(to("Released")))), 200, "", done, first, second)
	got := []string{}
	for _, i := range moved.Items {
		got = append(got, i.Key+" "+i.Status.Name)
	}
	if want := []string{"ATL-3 Released", "ATL-1 Pending", "ATL-2 Pending"}; !slices.Equal(got, want) || moved.MovedCount != 3 {
		t.Errorf("moved to %q, want %q", got, want)
	}
	entries, _ := s.history(t, s.owner, done.ID, "limit=1")
	if got, want := entries[0].describe(), "moved by move-statuses-member: list "+reference(s.list.ID, "List")+" to "+reference(list.ID, "Released")+
		"; status "+reference(from("Done"), "Done")+" to "+reference(to("Released"), "Released"); got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}
	// Whoever manages the workflows of the workspace decides about effects.
	last := place("Last", "Pending")
	if crossed, _ := s.relocate(t, s.owner, list.ID, completing, 200, "", last); crossed.Items[0].Status.Name != "Done" {
		t.Errorf("moved to %s, want Done", crossed.Items[0].Status.Name)
	}
	// A list with the same workflow asks for nothing, whatever the status.
	same := s.team.list(t, s.project, "Same", "")
	ready := place("Ready", "Ready to Test")
	if kept, _ := s.relocate(t, member, same.ID, "", 200, "", ready); kept.Items[0].StatusID != from("Ready to Test") {
		t.Errorf("moved to %s, want Ready to Test", kept.Items[0].Status.Name)
	}
	// Earlier names outlive a new name of the status.
	s.alter(t, s.owner, "PATCH", "/statuses/"+to("Released"), s.reread(t, other), `"name":"Shipped"`, 200, "")
	entries, _ = s.history(t, s.owner, done.ID, "limit=1")
	if got := entries[0].describe(); !strings.Contains(got, `"name":"Released"`) || strings.Contains(got, "Shipped") {
		t.Errorf("the entry is %s, want the name of its time", got)
	}
}

func testMovedTypes(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-types", "ATL")
	types := s.choices(t, typeCatalog)
	task, bug, feature, epic := types[0].ID, types[1].ID, types[2].ID, types[3].ID
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	s.restrictTypes(t, s.owner, lab.ID, lab.UpdatedAt, []string{epic, feature}, 200, "")
	there := s.team.list(t, lab, "There", "")
	typed := func(id string) workItem { return s.newItem(t, s.list.ID, "Typed", `"typeId":"`+id+`"`) }
	one, two, fits := typed(bug), typed(bug), typed(epic)
	impact, b := s.foreseeMove(t, s.owner, there.ID, 200, "", one, two, fits)
	if got := impact.String(); got != "type Bug 2; hidden 0" || impact.Types[0].TypeID != bug || !slices.Equal(impact.Types[0].ReplacementIDs, []string{feature, epic}) {
		t.Errorf("the impact is %s, want two bugs that can become Feature or Epic", b)
	}
	b = s.refuseMapping(t, s.owner, there.ID, "", 409, "MOVE_MAPPING_REQUIRED", one, fits)
	requireFields(t, b, "typeReplacements")
	for _, pair := range [][]string{{bug, task}, {bug, unknownID}, {epic, feature}, {bug, feature, epic, feature}, {bug, feature, bug, epic}} {
		b := s.refuseMapping(t, s.owner, there.ID, retyped(pair...), 400, "VALIDATION_FAILED", one, fits)
		requireFields(t, b, "typeReplacements")
	}
	done, _ := s.relocate(t, s.owner, there.ID, retyped(strings.ToUpper(bug), feature), 200, "", one, two, fits)
	if *done.Items[0].TypeID != feature || *done.Items[1].TypeID != feature || *done.Items[2].TypeID != epic {
		t.Errorf("moved to %+v, want Feature, Feature and Epic", done.Items)
	}
	entries, _ := s.history(t, s.owner, one.ID, "limit=1")
	if got := entries[0].describe(); !strings.HasSuffix(got, `; key "ATL-1" to "LAB-1"; type `+reference(bug, "Bug")+" to "+reference(feature, "Feature")) {
		t.Errorf("the entry is %s, want the key and the type", got)
	}
	// Somebody who may not view the type is only told that something gets lost.
	_, narrow := s.member(t, "move-types-narrow", s.role(t, "Narrow", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ALL", "list"))...))
	hidden := typed(bug)
	if impact, b := s.foreseeMove(t, narrow, there.ID, 200, "", hidden); impact.String() != "hidden 1" || strings.Contains(string(b), "Bug") {
		t.Errorf("the impact is %s, want nothing but one hidden loss", b)
	}
	b = s.refuseMapping(t, narrow, there.ID, retyped(bug, feature)+","+acceptingLoss, 400, "VALIDATION_FAILED", hidden)
	requireFields(t, b, "typeReplacements")
	b = s.refuseMapping(t, narrow, there.ID, "", 409, "MOVE_MAPPING_REQUIRED", hidden)
	requireFields(t, b, "acceptDiscarded")
	s.relocate(t, narrow, there.ID, acceptingLoss, 200, "", hidden)
	if got := s.readItem(t, s.owner, hidden.ID); *got.TypeID != feature {
		t.Errorf("the type is %s, want Feature, the first that the project offers", *got.TypeID)
	}
}

func testMovedRequiredFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-requiring", "ATL")
	environment := s.field(t, "move_environment", "Environment", "text", "")
	stage := s.field(t, "move_stage", "Stage", "number", "")
	reviewer := s.field(t, "move_reviewer", "Reviewer", "user", "")
	s.enable(t, "projects/"+s.project.ID, activation(environment, true, false, ""))
	there := s.team.list(t, s.project, "There", "")
	s.enable(t, "lists/"+there.ID, activation(environment, true, true, ""), activation(stage, true, true, `"3"`), activation(reviewer, true, true, ""))
	filled, lacking := s.newItem(t, s.list.ID, "Filled", setting("move_environment", `"Production"`)), s.newItem(t, s.list.ID, "Lacking", "")
	impact, b := s.foreseeMove(t, s.owner, there.ID, 200, "", filled, lacking)
	if got := impact.String(); got != "field move_environment Environment 1; field move_reviewer Reviewer 2; hidden 0" || impact.Fields[0].IsRequired == nil || !*impact.Fields[0].IsRequired {
		t.Errorf("the impact is %s, want what one or two work items lack and nothing about a default", b)
	}
	given := func(members string) string { return `"fieldValues":{` + members + `}` }
	person := `"move_reviewer":"` + strings.ToUpper(s.w.OwnerID) + `"`
	for _, c := range []struct {
		members, code string
		status        int
		fields        []string
	}{
		{"", "MOVE_MAPPING_REQUIRED", 409, []string{"fieldValues.move_environment", "fieldValues.move_reviewer"}},
		{given(person), "MOVE_MAPPING_REQUIRED", 409, []string{"fieldValues.move_environment"}},
		{given(person + `,"move_environment":" "`), "VALIDATION_FAILED", 400, []string{"fieldValues.move_environment"}},
		{given(person + `,"move_environment":null`), "VALIDATION_FAILED", 400, []string{"fieldValues.move_environment"}},
		{given(`"move_reviewer":"` + unknownID + `","move_environment":7`), "VALIDATION_FAILED", 400, []string{"fieldValues.move_environment", "fieldValues.move_reviewer"}},
		{given(person + `,"move_environment":"Test","move_stage":"4"`), "VALIDATION_FAILED", 400, []string{"fieldValues.move_stage"}},
		{given(person + `,"move_environment":"Test","move_unknown":"4"`), "VALIDATION_FAILED", 400, []string{"fieldValues.move_unknown"}},
		{given(`"Move":"4"`), "VALIDATION_FAILED", 400, []string{"fieldValues"}},
	} {
		b := s.refuseMapping(t, s.owner, there.ID, c.members, c.status, c.code, filled, lacking)
		requireFields(t, b, c.fields...)
	}
	// A value that somebody sends needs the right to edit the field at the destination.
	_, mere := s.member(t, "move-requiring-mover", s.role(t, "Mover", mover()...))
	s.refuseMapping(t, mere, there.ID, given(person+`,"move_environment":"Test"`), 403, "AUTH_FORBIDDEN", filled, lacking)

	s.relocate(t, s.owner, there.ID, given(person+`,"move_environment":"Test"`), 200, "", filled, lacking)
	for id, value := range map[string]string{filled.ID: `"Production"`, lacking.ID: `"Test"`} {
		s.requireValues(t, s.owner, id, map[string]string{"move_environment": value, "move_stage": `"3"`, "move_reviewer": `"` + s.w.OwnerID + `"`})
	}
	entries, _ := s.history(t, s.owner, lacking.ID, "limit=1")
	if got, want := entries[0].describe(), "moved by move-requiring: list "+reference(s.list.ID, "List")+" to "+reference(there.ID, "There")+
		`; move_environment null to "Test"; move_reviewer null to `+reference(s.w.OwnerID, "move-requiring")+`; move_stage null to "3"`; got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}
	// Who may not view a required field learns that there is one, and not which.
	_, narrow := s.member(t, "move-requiring-narrow", s.role(t, "Narrow", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ALL", ""), grant("view_field", "ALL", "move_reviewer"))...))
	late := s.newItem(t, s.list.ID, "Late", "")
	if impact, b := s.foreseeMove(t, narrow, there.ID, 200, "", late); impact.String() != "field move_reviewer Reviewer 1; hidden 0" {
		t.Errorf("the impact is %s, want only the reviewer", b)
	}
	b = s.refuseMapping(t, narrow, there.ID, given(person), 409, "MOVE_MAPPING_REQUIRED", late)
	requireFields(t, b, "fieldValues")
	if strings.Contains(strings.ToLower(string(b)), "environment") {
		t.Errorf("the refusal discloses the field: %s", b)
	}
	for _, key := range []string{"move_environment", "move_unknown"} {
		b = s.refuseMapping(t, narrow, there.ID, given(person+`,"`+key+`":"Test"`), 400, "VALIDATION_FAILED", late)
		requireFields(t, b, "fieldValues."+key)
	}
}

func testMoveLosses(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-losing", "ATL")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there, near := s.team.list(t, lab, "There", ""), s.team.list(t, s.project, "Near", "")
	budget, note := s.field(t, "move_budget", "Budget", "number", ""), s.field(t, "move_remark", "Remark", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(budget, true, false, ""), activation(note, true, false, ""))
	s.enable(t, "projects/"+lab.ID, activation(note, true, false, ""))
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	docs, _ := s.label(t, s.owner, s.project.ID, `{"name":"Docs","color":"#0091ff"}`, 201, "")
	s.label(t, s.owner, lab.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "move-ada")
	s.assign(t, s.project.ID, ada, member)
	bob, _ := s.member(t, "move-bob", member)
	item := s.newItem(t, s.list.ID, "Full", `"labelIds":["`+api.ID+`","`+docs.ID+`"],"dueDate":"2026-05-05","description":"Long","customFields":{"move_budget":"10","move_remark":"Kept"},`+assignment(ada, ada, bob))
	second := s.newItem(t, s.list.ID, "Second", `"labelIds":["`+api.ID+`"]`)

	impact, b := s.foreseeMove(t, s.owner, there.ID, 200, "", item, second)
	if got := impact.String(); got != "lost labels API 2; lost labels Docs 1; lost assignees move-ada 1; lost move_budget Budget 1; hidden 0" {
		t.Errorf("the impact is %s, want what the work items lose", b)
	}
	b = s.refuseMapping(t, s.owner, there.ID, "", 409, "MOVE_MAPPING_REQUIRED", item, second)
	requireFields(t, b, "acceptDiscarded")
	s.refuseMapping(t, s.owner, there.ID, `"acceptDiscarded":false`, 409, "MOVE_MAPPING_REQUIRED", item, second)
	// Within the project nothing gets lost.
	if impact, b := s.foreseeMove(t, s.owner, near.ID, 200, "", item, second); impact.String() != "hidden 0" {
		t.Errorf("the impact within the project is %s, want none", b)
	}
	within := s.moveOne(t, near.ID, item)
	unchanged := item
	unchanged.ListID, unchanged.UpdatedAt = near.ID, within.UpdatedAt
	if got := s.readItem(t, s.owner, item.ID); !reflect.DeepEqual(got, unchanged) {
		t.Errorf("within the project it became %+v, want %+v", got, unchanged)
	}

	// What somebody accepted is what gets lost, also when only the access to the destination
	// changes.
	stale, _ := s.foreseeMove(t, s.owner, there.ID, 200, "", within, second)
	s.assign(t, lab.ID, ada, member)
	apiHTTP(t, a.base, "POST", s.path("work-item-moves"), relocationBody(there.ID, stale.Revision, acceptingLoss, within, second), s.owner, 409, "IMPACT_CHANGED")
	s.replace(t, s.owner, lab.ID, ada, nil, []workspaceRole{member}, 200, "")

	s.link(t, s.owner, second.ID, s.kindNamed(t, "Relates to"), "outward", item.ID, 201, "")
	within, second = s.readItem(t, s.owner, item.ID), s.readItem(t, s.owner, second.ID)
	s.relocate(t, s.owner, there.ID, acceptingLoss, 200, "", within, second)
	s.requireLinks(t, s.owner, item.ID, "relates_to outward Relates to: LAB-2")
	got := s.readItem(t, s.owner, item.ID)
	if got.people() != "move-bob" || len(got.LabelIDs) != 0 || *got.DueDate != "2026-05-05" || *got.Description != "Long" || got.CreatedBy.ID != s.w.OwnerID || *got.PriorityID != *item.PriorityID {
		t.Errorf("moved to %+v, want no label, only Bob and the rest as it was", got)
	}
	s.requireValues(t, s.owner, item.ID, map[string]string{"move_remark": `"Kept"`})
	adaRef, bobRef := reference(ada, "move-ada"), reference(bob, "move-bob")
	want := "moved by move-losing: list " + reference(near.ID, "Near") + " to " + reference(there.ID, "There") + "; project " + reference(s.project.ID, "ATL") + " to " + reference(lab.ID, "LAB") +
		`; key "ATL-1" to "LAB-1"; labels [` + reference(api.ID, "API") + "," + reference(docs.ID, "Docs") + "] to null; assignees [" + adaRef + "," + bobRef + "] to [" + bobRef + "]; primary_assignee " + adaRef + ` to null; move_budget "10" to null`
	// The entry keeps the names of its time.
	s.relabel(t, s.owner, s.project.ID, api, `"name":"Interface"`, 200, "")
	entries, _ := s.history(t, s.owner, item.ID, "limit=1")
	if got := entries[0].describe(); got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}
	s.requireAddress(t, s.owner, "LAB-1", "ATL-1")
	// Neither the label nor the field is in use by them any more.
	s.unlabel(t, s.owner, s.project.ID, docs.ID, 204, "")
	s.enable(t, "projects/"+s.project.ID, activation(note, true, false, ""))
	s.undefine(t, s.owner, budget.ID, 204, "")
}

func testHiddenMoveLosses(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-hiding", "ATL")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	salary, open := s.field(t, "move_salary", "Salary", "number", ""), s.field(t, "move_open", "Open", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(salary, true, false, ""), activation(open, true, false, ""))
	secret, _ := s.label(t, s.owner, s.project.ID, `{"name":"Confidential","color":"#0091ff"}`, 201, "")
	ada, _ := s.member(t, "move-hidden-ada")
	s.assign(t, s.project.ID, ada, s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Item", `"labelIds":["`+secret.ID+`"],"customFields":{"move_salary":"775533","move_open":"Known"},`+assignment(ada, ada))
	second := s.newItem(t, s.list.ID, "Second", `"customFields":{"move_salary":"78"}`)
	_, narrow := s.member(t, "move-hiding-narrow", s.role(t, "Narrow", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ALL", "list"), grant("view_field", "ALL", "move_open"))...))

	impact, b := s.foreseeMove(t, narrow, there.ID, 200, "", item, second)
	if got := impact.String(); got != "lost move_open Open 1; hidden 3" {
		t.Errorf("the impact is %s, want one loss and three hidden fields", b)
	}
	refused := s.refuseMapping(t, narrow, there.ID, "", 409, "MOVE_MAPPING_REQUIRED", item, second)
	done, reply := s.relocate(t, narrow, there.ID, acceptingLoss, 200, "", item, second)
	if len(done.Items) != 2 || done.Items[0].Key != "LAB-1" {
		t.Errorf("moved as %s, want LAB-1 first", reply)
	}
	history, _ := apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+"/activities"), "", narrow, 200, "")
	for _, answer := range [][]byte{b, refused, reply, history} {
		for _, leak := range []string{"salary", "Salary", "775533", "Confidential", secret.ID, "labels", "move-hidden-ada", ada, `"assignees"`} {
			if strings.Contains(string(answer), leak) {
				t.Errorf("the answer discloses %s: %s", leak, answer)
			}
		}
	}
	// The history has what the narrow role does not see.
	entries, _ := s.history(t, s.owner, item.ID, "limit=1")
	if got := entries[0].describe(); !strings.Contains(got, `move_salary "775533" to null`) || !strings.Contains(got, "Confidential") || !strings.Contains(got, "move-hidden-ada") {
		t.Errorf("the entry is %s, want every value that got lost", got)
	}
}

func testMovedHierarchy(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-nesting", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	top := s.newItem(t, s.list.ID, "Top", childOf(parent.ID))
	middle := s.newItem(t, other.ID, "Middle", childOf(top.ID))
	aside := s.newItem(t, s.list.ID, "Aside", childOf(top.ID))
	bottom := s.newItem(t, s.list.ID, "Bottom", childOf(middle.ID))
	s.shelve(t, s.owner, aside, true, 200, "")
	stays := s.newItem(t, s.list.ID, "Stays", childOf(parent.ID))
	parent, top, bottom = s.readItem(t, s.owner, parent.ID), s.readItem(t, s.owner, top.ID), s.readItem(t, s.owner, bottom.ID)
	past := s.creation(t, middle)
	events := a.state.CountEvents(t, "work_item.changed")

	// Another sub-item, or a change of one, is another move.
	impact, _ := s.foreseeMove(t, s.owner, there.ID, 200, "", top)
	s.editItem(t, s.owner, s.readItem(t, s.owner, bottom.ID), `"title":"Lowest"`, 200, "")
	apiHTTP(t, a.base, "POST", s.path("work-item-moves"), relocationBody(there.ID, impact.Revision, "", top), s.owner, 409, "IMPACT_CHANGED")
	bottom = s.readItem(t, s.owner, bottom.ID)

	// Selected together with something below it, everything moves once.
	done, b := s.relocate(t, s.owner, there.ID, "", 200, "", bottom, top)
	if len(done.Items) != 2 || done.Items[0].ID != bottom.ID || done.Items[1].ID != top.ID || done.MovedCount != 4 {
		t.Errorf("moved as %s, want the two in the order of the request and four in all", b)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+6 {
		t.Errorf("the move left %d events, want one for the edit, one for each of four and one for the parent", n-events)
	}
	for id, want := range map[string]struct{ key, title, list string }{
		top.ID: {"LAB-1", "Top", there.ID}, middle.ID: {"LAB-2", "Middle", there.ID}, aside.ID: {"LAB-3", "Aside", there.ID}, bottom.ID: {"LAB-4", "Lowest", there.ID},
		parent.ID: {"ATL-1", "Parent", s.list.ID}, stays.ID: {"ATL-6", "Stays", s.list.ID},
	} {
		if got := s.readItem(t, s.owner, id); got.Key != want.key || got.Title != want.title || got.ListID != want.list {
			t.Errorf("%s is %s in %s, want %+v", got.Title, got.Key, got.ListID, want)
		}
	}
	s.requireParent(t, s.owner, top.ID, nil)
	s.requireParent(t, s.owner, middle.ID, &parentItem{ID: top.ID, Key: "LAB-1", Title: "Top"})
	s.requireParent(t, s.owner, aside.ID, &parentItem{ID: top.ID, Key: "LAB-1", Title: "Top"})
	s.requireParent(t, s.owner, bottom.ID, &parentItem{ID: middle.ID, Key: "LAB-2", Title: "Middle"})
	s.requireSubItems(t, s.owner, parent.ID, 0, 0, "Stays")
	s.requireAddress(t, s.owner, "LAB-4", "ATL-5", "LAB-4")
	s.requireArchived(t, "Aside")

	const by = "moved by move-nesting: "
	project := "; project " + reference(s.project.ID, "ATL") + " to " + reference(lab.ID, "LAB")
	entries, _ := s.history(t, s.owner, top.ID, "limit=1")
	if got, want := entries[0].describe(), by+"list "+reference(s.list.ID, "List")+" to "+reference(there.ID, "There")+project+`; key "ATL-2" to "LAB-1"; parent `+itemReference(parent)+" to null"; got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}
	s.requireItemHistory(t, s.owner, middle.ID, by+"list "+reference(other.ID, "Other")+" to "+reference(there.ID, "There")+project+`; key "ATL-3" to "LAB-2"`,
		"parent_changed by move-nesting: sub_items null to "+itemReference(workItem{ID: bottom.ID, Key: "ATL-5", Title: "Bottom"}), past)
	entries, _ = s.history(t, s.owner, parent.ID, "limit=1")
	if got, want := entries[0].describe(), "parent_changed by move-nesting: sub_items "+itemReference(top)+" to null"; got != want || !s.readItem(t, s.owner, parent.ID).UpdatedAt.After(parent.UpdatedAt) {
		t.Errorf("the former parent says %s, want %s and a later update", got, want)
	}
	// Together they return under their former keys, still top-level.
	s.relocate(t, s.owner, other.ID, "", 200, "", s.readItem(t, s.owner, top.ID))
	s.requireAddress(t, s.owner, "ATL-5", "ATL-5", "LAB-4")
	s.requireParent(t, s.owner, top.ID, nil)
	s.requireParent(t, s.owner, bottom.ID, &parentItem{ID: middle.ID, Key: "ATL-3", Title: "Middle"})
}

func testHierarchyWithinProject(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-within", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	item := s.newItem(t, s.list.ID, "Item", childOf(parent.ID))
	below := s.newItem(t, s.list.ID, "Below", childOf(item.ID))
	item = s.readItem(t, s.owner, item.ID)
	parentBefore, belowBefore := s.itemState(t, parent.ID), below
	moved, b := s.relocate(t, s.owner, other.ID, "", 200, "", item)
	if moved.MovedCount != 1 || !reflect.DeepEqual(moved.Items[0].Parent, shownParent(parent)) {
		t.Errorf("moved as %s, want one below its parent", b)
	}
	if got := s.readItem(t, s.owner, below.ID); !reflect.DeepEqual(got, belowBefore) {
		t.Errorf("the sub-item is %+v, want it where it was as %+v", got, belowBefore)
	}
	if after := s.itemState(t, parent.ID); after != parentBefore {
		t.Errorf("the parent is\n%s\nwant\n%s", after, parentBefore)
	}
}

// testTrashedSubItemsOfMove moves a parent away while a sub-item is in the Trash, which stays
// there in its project.
func testTrashedSubItemsOfMove(t *testing.T, a identityAdmin) {
	l := a.newLineage(t, "move-lineage", "BIN")
	lab, _ := l.team.project(t, l.owner, "LAB", selects(l.flow.ID), 201, "")
	there := l.team.list(t, lab, "There", "")
	deletion := l.discard(t, l.owner, "list", l.bin.ID)
	done, b := l.relocate(t, l.owner, there.ID, "", 200, "", l.readItem(t, l.owner, l.top.ID))
	if done.MovedCount != 1 {
		t.Errorf("moved as %s, want only Top", b)
	}
	l.restore(t, l.owner, deletion, "", 204, "")
	l.requireParent(t, l.owner, l.gone.ID, nil)
	l.requireSubItems(t, l.owner, l.top.ID, 0, 0)
	l.requireSubItems(t, l.owner, l.gone.ID, 0, 0, "Kept", "Inner")
	entries, _ := l.history(t, l.owner, l.gone.ID, "limit=1")
	if got, want := entries[0].describe(), "parent_changed by move-lineage: parent "+itemReference(l.top)+" to null"; got != want {
		t.Errorf("the history says %s, want %s", got, want)
	}
	// One that leaves its parent in the Trash behind needs no right on it.
	deletion = l.discard(t, l.owner, "list", l.bin.ID)
	l.relocate(t, l.owner, there.ID, "", 200, "", l.readItem(t, l.owner, l.kept.ID))
	l.restore(t, l.owner, deletion, "", 204, "")
	l.requireParent(t, l.owner, l.kept.ID, nil)
	l.requireSubItems(t, l.owner, l.gone.ID, 0, 0, "Inner")
}

func testMovedSubItemRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-family", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	id, token := s.member(t, "move-family-member", s.role(t, "Own", append(all("folder.view", "work_item.view", "work_item.create"), grant("edit_field", "ASSIGNED_TO_ME", "list"))...))
	top := s.newItem(t, s.list.ID, "Top", `"assignees":["`+id+`"]`)
	below := s.newItem(t, s.list.ID, "Below", childOf(top.ID))
	top = s.readItem(t, s.owner, top.ID)
	s.refuseMove(t, token, there.ID, 403, "AUTH_FORBIDDEN", top)
	// Within the project it goes alone, so only its own list counts.
	near, _ := s.relocate(t, token, other.ID, "", 200, "", top)
	top = near.Items[0]
	s.editItem(t, s.owner, s.readItem(t, s.owner, below.ID), `"assignees":["`+id+`"]`, 200, "")

	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	hidden := s.newItem(t, inside.ID, "Concealed", childOf(below.ID))
	s.restrict(t, s.owner, secret, true, 200, "")
	b := s.refuseMove(t, token, there.ID, 409, "MOVE_HIDDEN_SUB_ITEMS", top)
	for _, leak := range []string{hidden.ID, "Concealed", hidden.Key} {
		if strings.Contains(string(b), leak) {
			t.Errorf("the refusal discloses %s: %s", leak, b)
		}
	}
	if done, b := s.relocate(t, s.owner, there.ID, "", 200, "", top); done.MovedCount != 3 {
		t.Errorf("moved as %s, want all three", b)
	}
}

// testHiddenMovePlaces reads the history of a move without access to where the work item was.
func testHiddenMovePlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-places", "ATL")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	id, token := s.member(t, "move-places-member")
	s.assign(t, lab.ID, id, s.roles(t)["Member"])
	parent := s.newItem(t, s.list.ID, "Confidential plan", "")
	item := s.newItem(t, s.list.ID, "Item", childOf(parent.ID))
	s.moveOne(t, there.ID, item)
	entries, _ := s.history(t, token, item.ID, "limit=1")
	if got, want := entries[0].describe(), `moved by move-places: list {"isHidden":true} to `+reference(there.ID, "There")+`; project {"isHidden":true} to `+reference(lab.ID, "LAB")+
		`; key "ATL-2" to "LAB-1"; parent {"isHidden":true} to null`; got != want {
		t.Errorf("the entry is %s, want %s", got, want)
	}
	// Who gets access later sees the names of that time.
	s.assign(t, s.project.ID, id, s.roles(t)["Member"])
	entries, _ = s.history(t, token, item.ID, "limit=1")
	if got := entries[0].describe(); !strings.Contains(got, "list "+reference(s.list.ID, "List")) || !strings.Contains(got, "project "+reference(s.project.ID, "ATL")) {
		t.Errorf("the entry is %s, want the former list and project", got)
	}
	// A list in the Trash can be seen by nobody.
	s.discard(t, s.owner, "list", s.list.ID)
	entries, _ = s.history(t, s.owner, item.ID, "limit=1")
	if got := entries[0].describe(); !strings.Contains(got, `list {"isHidden":true} to `) || !strings.Contains(got, "project "+reference(s.project.ID, "ATL")) {
		t.Errorf("the entry is %s, want only the list hidden", got)
	}
}

func testLargeMove(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-many", "ATL")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	items := make([]workItem, 100)
	for n := range items {
		items[n] = s.newItem(t, s.list.ID, fmt.Sprintf("Item %d", n+1), "")
	}
	slices.Reverse(items)
	done, _ := s.relocate(t, s.owner, there.ID, "", 200, "", items...)
	if len(done.Items) != 100 || done.MovedCount != 100 || done.Items[0].Key != "LAB-100" || done.Items[99].Key != "LAB-1" {
		t.Errorf("moved %d of 100 in the order of the request", len(done.Items))
	}
	if next := s.newItem(t, there.ID, "Next", ""); next.Key != "LAB-101" {
		t.Errorf("the next key is %s, want LAB-101", next.Key)
	}
}

// testMoveFromArchivedParent keeps an archived parent as it is, which would lose a sub-item to
// another project.
func testMoveFromArchivedParent(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-shelved", "ATL")
	other := s.team.list(t, s.project, "Other", "")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	parent := s.newItem(t, s.list.ID, "Parent", "")
	item := s.newItem(t, s.list.ID, "Item", childOf(parent.ID))
	parent, _ = s.shelve(t, s.owner, s.readItem(t, s.owner, parent.ID), true, 200, "")
	item, _ = s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), false, 200, "")
	before := s.itemState(t, parent.ID)
	s.refuseMove(t, s.owner, there.ID, 409, "WORK_ITEM_ARCHIVED", item)
	// Within the project the two stay together.
	item = s.moveOne(t, other.ID, item)
	if after := s.itemState(t, parent.ID); after != before {
		t.Errorf("the archived parent is\n%s\nwant\n%s", after, before)
	}
	s.shelve(t, s.owner, parent, false, 200, "")
	s.moveOne(t, there.ID, item)
	s.requireSubItems(t, s.owner, parent.ID, 0, 0)
}

// testLargeHierarchyMove takes hundreds of sub-items to another project, each of which loses a
// value, gets a default and has an entry of its own.
func testLargeHierarchyMove(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "move-branch", "ATL")
	lab, _ := s.team.project(t, s.owner, "LAB", selects(s.flow.ID), 201, "")
	there := s.team.list(t, lab, "There", "")
	lost, kept, needed := s.field(t, "lost", "Lost", "text", ""), s.field(t, "kept", "Kept", "text", ""), s.field(t, "needed", "Needed", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(lost, true, false, ""), activation(kept, true, false, ""))
	s.enable(t, "projects/"+lab.ID, activation(kept, true, false, ""), activation(needed, true, true, `"Default"`))
	top := s.newItem(t, s.list.ID, "Top", `"customFields":{"lost":"Old","kept":"Same"}`)
	a.state.InsertSubItems(t, top.ID, 1200, false)
	events := a.state.CountEvents(t, "work_item.changed")
	done, _ := s.relocate(t, s.owner, there.ID, acceptingLoss, 200, "", top)
	if done.MovedCount != 1201 {
		t.Errorf("moved %d work items, want 1201", done.MovedCount)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+1201 {
		t.Errorf("the move left %d events, want 1201", n-events)
	}
	// The first and the last ones are in different batches.
	for _, key := range []string{"LAB-2", "LAB-1000", "LAB-1201"} {
		i := s.itemAt(t, s.owner, key, 200, "")
		s.requireParent(t, s.owner, i.ID, &parentItem{ID: top.ID, Key: "LAB-1", Title: "Top"})
		s.requireValues(t, s.owner, i.ID, map[string]string{"kept": `"Same"`, "needed": `"Default"`})
		entries, _ := s.history(t, s.owner, i.ID, "")
		if len(entries) != 1 || !strings.HasSuffix(entries[0].describe(), `; key "ATL-`+key[4:]+`" to "`+key+`"; lost "Old" to null; needed null to "Default"`) {
			t.Errorf("the history of %s is %+v, want one move with its key and values", key, entries)
		}
	}
}
