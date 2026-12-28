package migration_test

import (
	"slices"
	"strings"
	"testing"
)

// pagedHistory reads a whole history in pages of three, each of which has to be full except
// the last, and returns the entries as describe writes them.
func (s team) pagedHistory(t *testing.T, token, itemID string) []string {
	t.Helper()
	found, cursor := []string{}, ""
	for range 20 {
		query := "limit=3"
		if cursor != "" {
			query += "&cursor=" + cursor
		}
		var page []activityEntry
		page, cursor = s.history(t, token, itemID, query)
		for _, e := range page {
			found = append(found, e.describe())
		}
		if cursor == "" {
			return found
		}
		if len(page) != 3 {
			t.Errorf("a page before the last holds %d entries, want 3", len(page))
		}
	}
	t.Fatal("the pages do not end")
	return nil
}

// testWholeHistory follows one work item through everything that can happen to it, as its
// owner reads it and as somebody does who sees neither every field nor where it was.
func testWholeHistory(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "past-whole", "PAST")
	w, edge := s.draw(t, s.flow, "Pending", "Ready to Test")
	s.permit(t, s.owner, w, []matrixChange{allow(s.roles(t)["Owner"], edge)}, 200, "")
	other := s.team.list(t, s.project, "Other", "")
	next, _ := s.team.project(t, s.owner, "NEXT", selects(w.ID), 201, "")
	there := s.team.list(t, next, "There", "")
	ada, _ := s.member(t, "past-whole-ada", s.roles(t)["Member"])
	id, partial := s.member(t, "past-whole-partial")
	s.assign(t, next.ID, id, s.role(t, "Partial", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "assignees"))...))
	types, priorities, blocks := s.choices(t, typeCatalog), s.choices(t, priorityCatalog), s.kindNamed(t, "Blocks")

	item := s.newItem(t, s.list.ID, "Story", "")
	parent, friend := s.newItem(t, s.list.ID, "Epic", ""), s.newItem(t, s.list.ID, "Friend", "")
	item, _ = s.editItem(t, s.owner, item, `"title":"Tale","priorityId":"`+priorities[0].ID+`"`, 200, "")
	item, _ = s.editItem(t, s.owner, item, `"description":"Once"`, 200, "")
	item, _ = s.editItem(t, s.owner, item, `"assignees":["`+ada+`"]`, 200, "")
	item, _ = s.submit(t, s.owner, item, edge, "", 200, "")
	s.nest(t, s.owner, item, parent.ID, 200, "")
	made, _ := s.link(t, s.owner, item.ID, blocks, "outward", friend.ID, 201, "")
	s.unlink(t, s.owner, item.ID, made.ID, 204, "")
	item = s.moveOne(t, other.ID, s.readItem(t, s.owner, item.ID))
	item = s.moveOne(t, there.ID, item)
	// Other names later leave the earlier entries as they are.
	s.alter(t, s.owner, "PATCH", "/statuses/"+w.status(t, "Ready to Test"), s.reread(t, w), `"name":"Testing"`, 200, "")
	s.editItem(t, s.owner, s.readItem(t, s.owner, parent.ID), `"title":"Saga"`, 200, "")
	later := s.delivery(t, "Later")
	s.patch(t, s.owner, s.refreshed(t, next), mapping(t, w, later, [2]string{"Ready to Test", "Ready to Test"}), 200, "")
	item, _ = s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), true, 200, "")
	s.shelve(t, s.owner, item, false, 200, "")
	s.restore(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), "", 204, "")

	const by, hidden = " by past-whole", `{"isHidden":true}`
	pending, ready := reference(w.status(t, "Pending"), "Pending"), reference(w.status(t, "Ready to Test"), "Ready to Test")
	people := "assignees null to [" + reference(ada, "past-whole-ada") + "]"
	replaced := "status_replaced" + by + ": status " + reference(w.status(t, "Ready to Test"), "Testing") + " to " + reference(later.status(t, "Ready to Test"), "Ready to Test")
	link := func(i string) string { return `{"id":"` + blocks.ID + `","item":` + i + `,"name":"Blocks"}` }
	last := []string{"restored" + by, "deleted" + by, "unarchived" + by, "archived" + by, replaced}
	want := append(slices.Clone(last),
		"moved"+by+": list "+reference(other.ID, "Other")+" to "+reference(there.ID, "There")+"; project "+reference(s.project.ID, "PAST")+" to "+reference(next.ID, "NEXT")+
			`; key "PAST-1" to "NEXT-1"; parent `+itemReference(parent)+" to null",
		"moved"+by+": list "+reference(s.list.ID, "List")+" to "+reference(other.ID, "Other"),
		"unlinked"+by+": relationship "+link(itemReference(friend))+" to null",
		"linked"+by+": relationship null to "+link(itemReference(friend)),
		"parent_changed"+by+": parent null to "+itemReference(parent),
		"transitioned"+by+": status "+pending+" to "+ready,
		"updated"+by+": "+people,
		"updated"+by+`: description null to "Once"`,
		"updated"+by+`: title "Story" to "Tale"; priority `+reference(priorities[4].ID, "None")+" to "+reference(priorities[0].ID, "Urgent"),
		"created"+by+`: title null to "Story"; status null to `+pending+"; type null to "+reference(types[0].ID, "Task")+"; priority null to "+reference(priorities[4].ID, "None"))
	if got := s.pagedHistory(t, s.owner, item.ID); !slices.Equal(got, want) {
		t.Errorf("the owner reads\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	want = append(slices.Clone(last),
		"moved"+by+": list "+hidden+" to "+reference(there.ID, "There")+"; project "+hidden+" to "+reference(next.ID, "NEXT")+`; key "PAST-1" to "NEXT-1"; parent `+hidden+" to null",
		"moved"+by+": list "+hidden+" to "+hidden,
		"unlinked"+by+": relationship "+link(hidden)+" to null",
		"linked"+by+": relationship null to "+link(hidden),
		"parent_changed"+by+": parent null to "+hidden,
		"transitioned"+by+": status "+pending+" to "+ready,
		"updated"+by+": "+people,
		"updated"+by+`: title "Story" to "Tale"`,
		"created"+by+`: title null to "Story"; status null to `+pending)
	if got := s.pagedHistory(t, partial, item.ID); !slices.Equal(got, want) {
		t.Errorf("somebody with fewer rights reads\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// testDeletedFieldHistory gives the key of a deleted field to a new one. A right to view the
// new one opens nothing about the former.
func testDeletedFieldHistory(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "past-field", "KEYS")
	place := "projects/" + s.project.ID
	secret := s.field(t, "salary", "Salary", "number", "")
	s.enable(t, place, activation(secret, true, false, ""))
	reader := s.role(t, "Reader", all("folder.view", "work_item.view")...)
	_, token := s.member(t, "past-field-reader", reader)
	item := s.newItem(t, s.list.ID, "Paid", setting("salary", `"900"`))
	item, _ = s.editItem(t, s.owner, item, `"title":"Hired",`+setting("salary", `"901"`), 200, "")
	item, _ = s.editItem(t, s.owner, item, setting("salary", "null"), 200, "")
	kept, _ := s.template(t, s.owner, "Hire", `"values":{"title":"Hire",`+setting("salary", `"900"`)+`}`, 201, "")
	s.enable(t, place)
	s.undefine(t, s.owner, secret.ID, 204, "")

	next := s.field(t, "salary", "Salary band", "text", "")
	s.enable(t, place, activation(next, true, false, ""))
	s.edit(t, s.owner, s.roles(t)["Reader"], `"grants":`+jsonOf(append(all("folder.view", "work_item.view", "work_item.create"), grant("view_field", "ALL", "salary"))), 200, "")
	s.editItem(t, s.owner, item, setting("salary", `"B"`), 200, "")
	pending, types, priorities := reference(item.StatusID, "Pending"), s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	const by = " by past-field: "
	band := "updated" + by + `salary null to "B"`
	created := "created" + by + `title null to "Paid"; status null to ` + pending
	s.requireItemHistory(t, token, item.ID, band, "updated"+by+`title "Paid" to "Hired"`, created)
	// Who may view every field still reads what the former one held.
	s.requireItemHistory(t, s.owner, item.ID, band, "updated"+by+`salary "901" to null`, "updated"+by+`title "Paid" to "Hired"; salary "900" to "901"`,
		created+"; type null to "+reference(types[0].ID, "Task")+"; priority null to "+reference(priorities[4].ID, "None")+`; salary null to "900"`)
	// A template does not hand the former value to the new field either.
	for _, reading := range []string{token, s.owner} {
		found := s.templates(t, reading, s.list.ID)
		if len(found) != 1 || found[0].ID != kept.ID {
			t.Fatalf("found %+v, want the template", found)
		}
		requireTemplateValues(t, found[0], `{"title":"Hire","customFields":{}}`)
	}
}
