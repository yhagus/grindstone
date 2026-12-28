package migration_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// testWorkItemFields gives work items values in custom fields on a server of its own.
func testWorkItemFields(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("every type", func(t *testing.T) { testItemFieldTypes(t, a) })
	t.Run("refused values", func(t *testing.T) { testRefusedItemValues(t, a) })
	t.Run("defaults and required values", func(t *testing.T) { testItemFieldDefaults(t, a) })
	t.Run("people", func(t *testing.T) { testPeopleInItems(t, a) })
	t.Run("references to work items", func(t *testing.T) { testItemReferences(t, a) })
	t.Run("how many references", func(t *testing.T) { testItemReferenceLimit(t, a) })
	t.Run("too many entries", func(t *testing.T) { testOversizedValues(t, a) })
	t.Run("who may see and set", func(t *testing.T) { testItemFieldRights(t, a) })
	t.Run("a field that the list gives up", func(t *testing.T) { testDisabledItemFields(t, a) })
	t.Run("values in use", func(t *testing.T) { testItemValuesInUse(t, a) })
}

// fieldValues returns the JSON of each value in the custom fields of a work item reply, by
// the key of the field.
func fieldValues(t *testing.T, reply []byte) map[string]string {
	t.Helper()
	values := map[string]string{}
	for key, value := range decoded[struct{ CustomFields map[string]json.RawMessage }](t, reply).CustomFields {
		values[key] = string(value)
	}
	return values
}

// requireValues requires the custom fields that the owner of token sees in a work item, by
// key, each with the JSON of its value.
func (s team) requireValues(t *testing.T, token, itemID string, want map[string]string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID), "", token, 200, "")
	if got := fieldValues(t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("the custom fields are %v, want %v", got, want)
	}
}

// setting writes the value of one custom field as a JSON member of a request.
func setting(key, value string) string { return `"customFields":{"` + key + `":` + value + `}` }

func testItemFieldTypes(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-typing", "TYPE")
	fields := s.everyField(t)
	fields["work_items"] = s.field(t, "a_work_items", "Related", "work_items", "")
	s.enableEvery(t, "projects/"+s.project.ID)
	other := s.newItem(t, s.list.ID, "Other", "")
	item := s.newItem(t, s.list.ID, "Typed", "")
	one, two := fields["multi_select"].option(t, "One"), fields["multi_select"].option(t, "Two")
	single := fields["select"].option(t, "Two")
	owner := reference(s.w.OwnerID, "value-typing")
	want := map[string]string{}
	for kind := range fields {
		want["a_"+kind] = "null"
	}
	s.requireValues(t, s.owner, item.ID, want)
	events := a.state.CountEvents(t, "work_item.changed")
	cases := []struct{ kind, sent, stored, history string }{
		{"text", `" As it is "`, `" As it is "`, `" As it is "`},
		{"long_text", `"One\nTwo"`, `"One\nTwo"`, `"One\nTwo"`},
		{"url", `"https://example.test/a?b=c"`, `"https://example.test/a?b=c"`, `"https://example.test/a?b=c"`},
		{"email", `"someone@example.test"`, `"someone@example.test"`, `"someone@example.test"`},
		{"number", `"0012.50"`, `"12.5"`, `"12.5"`},
		{"currency", `"123456789012345"`, `"123456789012345"`, `"123456789012345"`},
		{"percentage", `"-33.333333"`, `"-33.333333"`, `"-33.333333"`},
		{"date", `"2028-02-29"`, `"2028-02-29"`, `"2028-02-29"`},
		{"date_time", `"2026-03-01T01:30:00.123456+07:00"`, `"2026-02-28T18:30:00.123456Z"`, `"2026-02-28T18:30:00.123456Z"`},
		{"checkbox", `false`, `false`, `false`},
		{"select", `"` + strings.ToUpper(single) + `"`, `"` + single + `"`, reference(single, "Two")},
		{"multi_select", `["` + two + `","` + one + `"]`, `["` + one + `","` + two + `"]`, "[" + reference(one, "One") + "," + reference(two, "Two") + "]"},
		{"user", `"` + strings.ToUpper(s.w.OwnerID) + `"`, `"` + s.w.OwnerID + `"`, owner},
		{"users", `["` + s.w.OwnerID + `"]`, `["` + s.w.OwnerID + `"]`, "[" + owner + "]"},
		{"work_items", `["` + strings.ToUpper(other.ID) + `"]`, `["` + other.ID + `"]`, `[{"id":"` + other.ID + `","key":"TYPE-1","title":"Other"}]`},
	}
	entriesOfHistory := []string{}
	for _, c := range cases {
		key := "a_" + c.kind
		saved, b := s.editItem(t, s.owner, item, setting(key, c.sent), 200, "")
		want[key] = c.stored
		if got := fieldValues(t, b); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s led to %v, want %v", c.sent, got, want)
		}
		// The present value in either form is no change.
		for _, same := range []string{c.sent, c.stored} {
			if again, _ := s.editItem(t, s.owner, saved, setting(key, same), 200, ""); !again.UpdatedAt.Equal(saved.UpdatedAt) {
				t.Errorf("%s again changed the work item", same)
			}
		}
		item = saved
		entriesOfHistory = slices.Insert(entriesOfHistory, 0, "updated by value-typing: "+key+" null to "+c.history)
	}
	s.requireValues(t, s.owner, item.ID, want)
	for _, c := range cases {
		key, none := "a_"+c.kind, "null"
		if strings.HasPrefix(c.stored, "[") {
			none = "[]"
		}
		item, _ = s.editItem(t, s.owner, item, setting(key, none), 200, "")
		want[key] = "null"
		entriesOfHistory = slices.Insert(entriesOfHistory, 0, "updated by value-typing: "+key+" "+c.history+" to null")
	}
	s.requireValues(t, s.owner, item.ID, want)
	history, _ := s.history(t, s.owner, item.ID, "limit=100")
	for i, entry := range entriesOfHistory {
		if got := history[i].describe(); got != entry {
			t.Errorf("entry %d is %s, want %s", i, got, entry)
		}
	}
	if n := a.state.CountEvents(t, "work_item.changed") - events; n != 30 {
		t.Errorf("30 changes left %d events", n)
	}
	// A creation takes values as an edit does, and a list of work items shows none.
	created, b := s.addItem(t, s.owner, s.list.ID, "Created", `"customFields":{"a_number":"7","a_users":["`+s.w.OwnerID+`"]}`, 201, "")
	want["a_number"], want["a_users"] = `"7"`, `["`+s.w.OwnerID+`"]`
	if got := fieldValues(t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("created with %v, want %v", got, want)
	}
	entry, _ := s.history(t, s.owner, created.ID, "")
	if got := entry[0].describe(); !strings.HasSuffix(got, `; a_number null to "7"; a_users null to [`+owner+`]`) {
		t.Errorf("the creation reads %s, want both values at its end", got)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("work-items"), "", s.owner, 200, "")
	if strings.Contains(string(b), "customFields") {
		t.Errorf("the list holds custom fields: %s", b)
	}
	if got := s.readItem(t, s.owner, created.ID).EditableFields; len(got) != 28 || !slices.Contains(got, "a_work_items") {
		t.Errorf("may edit %v, want the thirteen standard and fifteen custom fields", got)
	}
}

func testRefusedItemValues(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "value-refusing", "DENY"), a.newWorkplace(t, "value-refusing-elsewhere", "FAR")
	fields := s.everyField(t)
	fields["work_items"] = s.field(t, "a_work_items", "Related", "work_items", "")
	s.enableEvery(t, "projects/"+s.project.ID)
	s.field(t, "unused", "Unused", "text", "")
	foreign := elsewhere.newItem(t, elsewhere.list.ID, "Foreign", "")
	kept := s.newItem(t, s.list.ID, "Kept", setting("a_text", `"Kept"`))
	discarded := s.team.list(t, s.project, "Discarded", "")
	trashed := s.newItem(t, discarded.ID, "Trashed", "")
	s.discard(t, s.owner, "list", discarded.ID)
	blank, _ := s.member(t, "value-refusing-blank")
	events := a.state.CountEvents(t, "work_item.changed")
	many := slices.Repeat([]string{unknownID}, 21)
	for _, c := range []struct{ key, value string }{
		{"a_text", `1`}, {"a_text", `"` + strings.Repeat("a", 1001) + `"`}, {"a_text", `{"a":"b"}`}, {"a_long_text", `"` + strings.Repeat("a", 50001) + `"`},
		{"a_url", `"ftp://example.test"`}, {"a_email", `"someone"`}, {"a_number", `12`}, {"a_number", `"1.234"`}, {"a_number", `"1001"`}, {"a_currency", `"1.5"`},
		{"a_percentage", `"5%"`}, {"a_date", `"2026-02-29"`}, {"a_date_time", `"2026-02-01"`}, {"a_checkbox", `"true"`}, {"a_select", `"` + unknownID + `"`},
		{"a_select", `"` + fields["multi_select"].option(t, "One") + `"`}, {"a_multi_select", `["` + unknownID + `"]`}, {"a_user", `"` + unknownID + `"`},
		{"a_user", `"` + elsewhere.w.OwnerID + `"`}, {"a_user", `"` + blank + `"`}, {"a_users", `["` + s.w.OwnerID + `","` + elsewhere.w.OwnerID + `"]`},
		{"a_work_items", `["` + foreign.ID + `"]`}, {"a_work_items", `["` + unknownID + `"]`}, {"a_work_items", `["` + trashed.ID + `"]`}, {"a_work_items", `"` + kept.ID + `"`},
		{"a_work_items", `["` + kept.ID + `","` + strings.ToUpper(kept.ID) + `"]`}, {"a_work_items", jsonList(many)},
		// Neither a field that nobody defined nor one that the list does not have.
		{"unknown", `"Value"`}, {"unknown", `null`}, {"unused", `"Value"`},
	} {
		_, b := s.editItem(t, s.owner, kept, `"title":"Changed",`+setting(c.key, c.value), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields."+c.key)
		_, b = s.addItem(t, s.owner, s.list.ID, "Refused", setting(c.key, c.value), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields."+c.key)
	}
	_, b := s.editItem(t, s.owner, kept, `"dueDate":"soon","customFields":{"a_text":1,"a_number":1}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.a_number", "customFields.a_text", "dueDate")
	for _, members := range []string{setting("Not a key", `"Value"`), setting(strings.Repeat("k", 65), `"Value"`)} {
		_, b := s.editItem(t, s.owner, kept, members, 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields")
	}
	if got := s.readItem(t, s.owner, kept.ID); got.Title != "Kept" || !got.UpdatedAt.Equal(kept.UpdatedAt) {
		t.Errorf("after the refusals it is %+v, want %+v", got, kept)
	}
	if n := a.state.CountEvents(t, "work_item.changed") - events; n != 0 || len(s.foundItems(t, s.owner, "")) != 1 {
		t.Errorf("the refusals left %d events or another work item", n)
	}
}

func testItemFieldDefaults(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-defaulting", "AUTO")
	environment, effort := s.field(t, "environment", "Environment", "text", ""), s.field(t, "effort", "Effort", "number", "")
	reviewer, note := s.field(t, "reviewer", "Reviewer", "user", ""), s.field(t, "note", "Note", "text", "")
	place := "lists/" + s.list.ID
	ada, _ := s.member(t, "value-ada", s.roles(t)["Member"])
	before := s.newItem(t, s.list.ID, "Before", "")
	s.enable(t, place, activation(environment, true, true, ""), activation(effort, true, true, `"3"`), activation(reviewer, true, true, `"`+ada+`"`), activation(note, true, false, `"Default"`))
	_, b := s.addItem(t, s.owner, s.list.ID, "Incomplete", "", 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.environment")
	_, b = s.addItem(t, s.owner, s.list.ID, "Incomplete", `"customFields":{"environment":"  ","effort":null}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.effort", "customFields.environment")
	item, b := s.addItem(t, s.owner, s.list.ID, "Complete", setting("environment", `"Staging"`), 201, "")
	want := map[string]string{"environment": `"Staging"`, "effort": `"3"`, "reviewer": `"` + ada + `"`, "note": `"Default"`}
	if got := fieldValues(t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("created with %v, want %v", got, want)
	}
	// Somebody can go without the default of a field that nothing requires.
	_, b = s.addItem(t, s.owner, s.list.ID, "Without", `"customFields":{"environment":"Live","effort":"1","note":null}`, 201, "")
	if got := fieldValues(t, b); got["note"] != "null" || got["effort"] != `"1"` {
		t.Errorf("created with %v, want no note and an effort of 1", got)
	}
	// An edit does not empty a required field, together with nothing else.
	for _, value := range []string{"null", `" "`} {
		_, b = s.editItem(t, s.owner, item, `"title":"Changed",`+setting("environment", value), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields.environment")
	}
	// What lacked a value before the field was required stays editable, also in that field.
	before, _ = s.editItem(t, s.owner, before, `"title":"Still editable",`+setting("environment", "null"), 200, "")
	before, _ = s.editItem(t, s.owner, before, setting("note", `"Filled"`), 200, "")
	s.requireValues(t, s.owner, before.ID, map[string]string{"environment": "null", "effort": "null", "reviewer": "null", "note": `"Filled"`})
	// A default that nobody could choose any more counts as none.
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	_, b = s.addItem(t, s.owner, s.list.ID, "Incomplete", setting("environment", `"Staging"`), 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.reviewer")
}

// testPeopleInItems requires that a value ends with the membership, but not with the
// access.
func testPeopleInItems(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-people", "FOLK")
	team, reviewer := s.field(t, "crew", "Crew", "users", ""), s.field(t, "reviewer", "Reviewer", "user", "")
	s.enable(t, "projects/"+s.project.ID, activation(team, true, false, ""), activation(reviewer, true, true, ""))
	member := s.roles(t)["Member"]
	ada, _ := s.member(t, "folk-ada", member)
	bob, _ := s.member(t, "folk-bob", member)
	cal, _ := s.member(t, "folk-cal", member)
	item := s.newItem(t, s.list.ID, "Shared", `"customFields":{"crew":["`+bob+`","`+ada+`"],"reviewer":"`+bob+`"}`)
	s.replace(t, s.owner, s.w.ID, ada, nil, []workspaceRole{member}, 200, "")
	// Only who is new has to be somebody who could be assigned.
	item, _ = s.editItem(t, s.owner, item, setting("crew", `["`+cal+`","`+bob+`","`+ada+`"]`), 200, "")
	_, b := s.editItem(t, s.owner, item, setting("reviewer", `"`+ada+`"`), 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.reviewer")
	apiHTTP(t, a.base, "DELETE", s.path("members/"+bob), "", s.owner, 204, "")
	ids := []string{ada, cal}
	slices.Sort(ids)
	s.requireValues(t, s.owner, item.ID, map[string]string{"crew": jsonList(ids), "reviewer": "null"})
	// The history keeps the name.
	entries, _ := s.history(t, s.owner, item.ID, "")
	if got := entries[len(entries)-1].describe(); !strings.Contains(got, "reviewer null to "+reference(bob, "folk-bob")) {
		t.Errorf("the creation reads %s, want Bob as the reviewer", got)
	}
}

// testItemReferences hides the work items that a reader may not see, also in the history.
func testItemReferences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-referring", "LINK")
	related := s.field(t, "related", "Related", "work_items", "")
	s.enable(t, "projects/"+s.project.ID, activation(related, true, true, ""))
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	s.enable(t, "lists/"+inside.ID, activation(related, false, false, ""))
	hidden := s.newItem(t, inside.ID, "Hidden plan", "")
	s.restrict(t, s.owner, secret, true, 200, "")
	_, token := s.member(t, "value-referring-member", s.roles(t)["Member"])
	_, b := s.addItem(t, token, s.list.ID, "Refused", setting("related", `["`+hidden.ID+`"]`), 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.related")
	item := s.newItem(t, s.list.ID, "Referring", setting("related", `["`+hidden.ID+`"]`))
	next := s.newItem(t, s.list.ID, "Open plan", setting("related", `["`+item.ID+`"]`))

	// A field that holds nothing else looks empty.
	s.requireValues(t, token, item.ID, map[string]string{"related": "null"})
	none, _ := s.editItem(t, token, item, setting("related", "[]"), 200, "")
	if !none.UpdatedAt.Equal(item.UpdatedAt) {
		t.Error("what looks empty was emptied")
	}
	// What the editor cannot see stays, and naming it is no way to find out.
	_, b = s.editItem(t, token, item, setting("related", `["`+hidden.ID+`"]`), 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.related")
	item, b = s.editItem(t, token, item, setting("related", `["`+next.ID+`"]`), 200, "")
	if strings.Contains(string(b), hidden.ID) {
		t.Errorf("the reply discloses the hidden work item: %s", b)
	}
	s.requireValues(t, token, item.ID, map[string]string{"related": `["` + next.ID + `"]`})
	s.requireValues(t, s.owner, item.ID, map[string]string{"related": `["` + hidden.ID + `","` + next.ID + `"]`})
	open := `{"id":"` + next.ID + `","key":"LINK-3","title":"Open plan"}`
	entries, _ := s.history(t, token, item.ID, "limit=1")
	if got := entries[0].describe(); got != `updated by value-referring-member: related [{"isHidden":true}] to [{"isHidden":true},`+open+`]` {
		t.Errorf("the entry reads %s, want one hidden work item", got)
	}
	entries, _ = s.history(t, s.owner, item.ID, "limit=1")
	plan := `{"id":"` + hidden.ID + `","key":"LINK-1","title":"Hidden plan"}`
	if got := entries[0].describe(); got != `updated by value-referring-member: related [`+plan+`] to [`+plan+`,`+open+`]` {
		t.Errorf("the owner reads %s, want both work items", got)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+"/activities"), "", token, 200, "")
	for _, leak := range []string{hidden.ID, "Hidden plan", "LINK-1"} {
		if strings.Contains(string(b), leak) {
			t.Errorf("the history discloses %s: %s", leak, b)
		}
	}
}

func testItemFieldRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-rights", "RITE")
	budget, salary := s.field(t, "budget", "Budget", "number", ""), s.field(t, "salary", "Salary", "number", "")
	s.enable(t, "projects/"+s.project.ID, activation(budget, true, false, ""), activation(salary, true, false, ""))
	id, token := s.member(t, "value-reader", s.role(t, "Reader", append(all("folder.view", "work_item.view", "work_item.create"), grant("view_field", "ALL", "budget"),
		grant("view_field", "ASSIGNED_TO_ME", "salary"), grant("edit_field", "ASSIGNED_TO_ME", "budget"))...))
	_, editor := s.member(t, "value-editor", s.role(t, "Editor", append(all("folder.view", "work_item.view", "work_item.edit_field"), grant("view_field", "ALL", "budget"))...))
	mine := s.newItem(t, s.list.ID, "Mine", `"assignees":["`+id+`"],"customFields":{"budget":"1","salary":"900"}`)
	other := s.newItem(t, s.list.ID, "Other", `"customFields":{"budget":"1","salary":"900"}`)
	mine, _ = s.editItem(t, s.owner, mine, setting("salary", `"901"`), 200, "")
	s.requireValues(t, token, mine.ID, map[string]string{"budget": `"1"`, "salary": `"901"`})
	s.requireValues(t, token, other.ID, map[string]string{"budget": `"1"`})
	if got := s.readItem(t, token, mine.ID).EditableFields; !slices.Equal(got, []string{"budget"}) {
		t.Errorf("may edit %v, want the budget", got)
	}
	if got := s.readItem(t, editor, other.ID).EditableFields; !slices.Contains(got, "budget") || slices.Contains(got, "salary") {
		t.Errorf("may edit %v, want nothing about the hidden salary", got)
	}
	entries, _ := s.history(t, editor, mine.ID, "")
	if len(entries) != 1 || strings.Contains(entries[0].describe(), "salary") {
		t.Errorf("the history is %+v, want the creation without the salary", entries)
	}
	seen, events := a.audited(t), a.state.CountEvents(t, "work_item.changed")
	s.editItem(t, token, other, setting("budget", `"2"`), 403, "AUTH_FORBIDDEN")
	s.editItem(t, token, mine, `"customFields":{"budget":"2","salary":"1"}`, 403, "AUTH_FORBIDDEN")
	// Neither a hidden value nor a field that does not exist gives itself away.
	s.editItem(t, token, other, setting("salary", `"900"`), 403, "AUTH_FORBIDDEN")
	s.editItem(t, token, other, setting("missing", `"900"`), 403, "AUTH_FORBIDDEN")
	// The caller creates, but edits only what is assigned to them.
	s.addItem(t, token, s.list.ID, "Refused", setting("budget", `"2"`), 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.update", "failure AUTH_FORBIDDEN "+s.w.ID+` {"fields": ["budget"], "item_id": "`+other.ID+`"}`,
		"failure AUTH_FORBIDDEN "+s.w.ID+` {"fields": ["budget", "salary"], "item_id": "`+mine.ID+`"}`,
		"failure AUTH_FORBIDDEN "+s.w.ID+` {"fields": ["salary"], "item_id": "`+other.ID+`"}`, "failure AUTH_FORBIDDEN "+s.w.ID+` {"fields": ["missing"], "item_id": "`+other.ID+`"}`)
	if n := a.state.CountEvents(t, "work_item.changed") - events; n != 0 {
		t.Errorf("the refusals left %d events", n)
	}
	// The present value in another form needs no right.
	s.editItem(t, token, other, setting("budget", `"1.00"`), 200, "")
	changed, _ := s.editItem(t, token, mine, setting("budget", `"2"`), 200, "")
	s.requireValues(t, s.owner, changed.ID, map[string]string{"budget": `"2"`, "salary": `"901"`})
	// Whoever may view a field of what they create sees it in the form.
	_, author := s.member(t, "value-author", s.role(t, "Author", append(all("folder.view", "work_item.view", "work_item.create"),
		grant("view_field", "CREATED_BY_ME", "salary"), grant("edit_field", "CREATED_BY_ME", "salary"))...))
	b, _ := apiHTTP(t, a.base, "GET", s.path("lists/"+s.list.ID+"/work-item-form"), "", author, 200, "")
	form := decoded[struct {
		Fields         []struct{ Field customField }
		EditableFields []string
	}](t, b)
	if len(form.Fields) != 1 || form.Fields[0].Field.Key != "salary" || !slices.Equal(form.EditableFields, []string{"title", "type", "salary"}) {
		t.Errorf("the form is %+v, want the salary alone", form)
	}
}

func testDisabledItemFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-disabling", "GONE")
	note := s.field(t, "note", "Note", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(note, true, true, ""))
	item := s.newItem(t, s.list.ID, "Kept", setting("note", `"Kept"`))
	s.enable(t, "lists/"+s.list.ID, activation(note, false, false, ""))
	// The value stays until somebody takes it away, and nobody can set another one.
	s.requireValues(t, s.owner, item.ID, map[string]string{"note": `"Kept"`})
	item, _ = s.editItem(t, s.owner, item, `"title":"Renamed",`+setting("note", `"Kept"`), 200, "")
	_, b := s.editItem(t, s.owner, item, setting("note", `"Other"`), 400, "VALIDATION_FAILED")
	requireFields(t, b, "customFields.note")
	item, _ = s.editItem(t, s.owner, item, setting("note", "null"), 200, "")
	s.requireValues(t, s.owner, item.ID, map[string]string{})
}

// testItemValuesInUse keeps what a value needs, also of a work item in the Trash.
func testItemValuesInUse(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-using", "USED")
	const options = `{"options":[{"name":"One","color":"#111111"},{"name":"Two","color":"#222222"}]}`
	stage, tags := s.field(t, "stage", "Stage", "select", options), s.field(t, "tags", "Tags", "multi_select", options)
	effort, price := s.field(t, "effort", "Effort", "number", `{"decimals":3}`), s.field(t, "price", "Price", "currency", `{"currency":"IDR"}`)
	note := s.field(t, "note", "Note", "text", "")
	place, fields := "projects/"+s.project.ID, []customField{stage, tags, effort, price, note}
	entries := make([]string, len(fields))
	for i, f := range fields {
		entries[i] = activation(f, true, false, "")
	}
	s.enable(t, place, entries...)
	gone := s.team.list(t, s.project, "Gone", "")
	s.newItem(t, gone.ID, "Small", setting("effort", `"-2"`))
	s.newItem(t, gone.ID, "Large", setting("effort", `"40"`))
	s.newItem(t, gone.ID, "Exact", `"customFields":{"effort":"1.125","stage":"`+stage.option(t, "One")+`","tags":["`+tags.option(t, "Two")+`"],"price":"5","note":"Used"}`)
	// Without an activation only the values are left.
	s.enable(t, place)
	left := func(f customField, name string) string {
		return `"config":{"options":[{"id":"` + f.option(t, name) + `","name":"` + name + `","color":"#111111"}]}`
	}
	refuse := func() {
		t.Helper()
		s.redefine(t, s.owner, stage, left(stage, "Two"), 409, "CUSTOM_FIELD_IN_USE")
		s.redefine(t, s.owner, tags, left(tags, "One"), 409, "CUSTOM_FIELD_IN_USE")
		for _, config := range []string{`{"decimals":2}`, `{"decimals":3,"min":"-1.999"}`, `{"decimals":3,"max":"39.999"}`} {
			s.redefine(t, s.owner, effort, `"config":`+config, 409, "CUSTOM_FIELD_IN_USE")
		}
		s.redefine(t, s.owner, price, `"config":{"currency":"USD"}`, 409, "CUSTOM_FIELD_IN_USE")
		for _, f := range fields {
			s.undefine(t, s.owner, f.ID, 409, "CUSTOM_FIELD_IN_USE")
		}
	}
	refuse()
	deletion := s.discard(t, s.owner, "list", gone.ID)
	refuse()
	// What every value fits can change, and nothing is left after the purge.
	stage, _ = s.redefine(t, s.owner, stage, left(stage, "One"), 200, "")
	tags, _ = s.redefine(t, s.owner, tags, left(tags, "Two"), 200, "")
	effort, _ = s.redefine(t, s.owner, effort, `"config":{"decimals":3,"min":"-2","max":"40"}`, 200, "")
	s.purge(t, s.owner, deletion, 204, "")
	for _, f := range fields {
		s.undefine(t, s.owner, f.ID, 204, "")
	}
}

// testItemReferenceLimit counts what somebody sends, and not what they cannot see.
func testItemReferenceLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-counting", "MANY")
	related := s.field(t, "related", "Related", "work_items", "")
	s.enable(t, "projects/"+s.project.ID, activation(related, true, false, ""))
	secret := s.folder(t, s.project, "Secret", "")
	inside := s.team.list(t, s.project, "Inside", secret.ID)
	hidden := []string{s.newItem(t, inside.ID, "Hidden one", "").ID, s.newItem(t, inside.ID, "Hidden two", "").ID}
	s.restrict(t, s.owner, secret, true, 200, "")
	open := make([]string, 21)
	for n := range open {
		open[n] = s.newItem(t, s.list.ID, "Open", "").ID
	}
	_, token := s.member(t, "value-counting-member", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Referring", setting("related", jsonList(hidden)))
	item, _ = s.editItem(t, token, item, setting("related", jsonList(open[:20])), 200, "")
	all22 := slices.Concat(hidden, open[:20])
	s.requireValues(t, s.owner, item.ID, map[string]string{"related": jsonList(all22)})

	// Sent back as it is, it is no change, and it can shrink above the limit.
	same, _ := s.editItem(t, s.owner, item, setting("related", jsonList(all22)), 200, "")
	if !same.UpdatedAt.Equal(item.UpdatedAt) {
		t.Error("the present references changed the work item")
	}
	// An addition counts with everything beside it, also instead of another one.
	for _, ids := range [][]string{append(slices.Clone(all22), open[20]), append(slices.Clone(all22[:20]), open[20])} {
		_, b := s.editItem(t, s.owner, item, setting("related", jsonList(ids)), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields.related")
	}
	item, _ = s.editItem(t, s.owner, item, setting("related", jsonList(all22[:21])), 200, "")
	s.requireValues(t, s.owner, item.ID, map[string]string{"related": jsonList(all22[:21])})
	item, _ = s.editItem(t, s.owner, item, setting("related", jsonList(append(slices.Clone(all22[:19]), open[20]))), 200, "")
	s.requireValues(t, s.owner, item.ID, map[string]string{"related": jsonList(append(slices.Clone(all22[:19]), open[20]))})
}

// testOversizedValues refuses a list with more entries than any field holds before anything
// is locked for it, so also to somebody without a right.
func testOversizedValues(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "value-flooding", "HUGE")
	other := s.team.list(t, s.project, "Other", "")
	crew, note := s.field(t, "crew", "Crew", "users", ""), s.field(t, "note", "Note", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(crew, true, false, ""), activation(note, true, false, ""))
	item := s.newItem(t, s.list.ID, "Kept", "")
	_, reader := s.member(t, "value-flooding-reader", s.role(t, "Reader", all("folder.view", "work_item.view", "work_item.create")...))
	flood := func(n int) string { return jsonList(slices.Repeat([]string{unknownID}, n)) }
	for _, key := range []string{"crew", "note", "unknown"} {
		_, b := s.editItem(t, reader, item, setting(key, flood(51)), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields."+key)
		_, b = s.addItem(t, reader, s.list.ID, "Refused", setting(key, flood(51)), 400, "VALIDATION_FAILED")
		requireFields(t, b, "customFields."+key)
		b, _ = apiHTTP(t, a.base, "POST", s.path("work-item-moves"), relocationBody(other.ID, "any", `"fieldValues":{"`+key+`":`+flood(51)+`}`, item), reader, 400, "VALIDATION_FAILED")
		requireFields(t, b, "fieldValues."+key)
	}
	// Up to there the rights come first, as for every value.
	s.editItem(t, reader, item, setting("crew", flood(50)), 403, "AUTH_FORBIDDEN")
	_, b := s.template(t, s.owner, "Refused", `"values":{`+setting("crew", flood(51))+`}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "values.customFields.crew")
	// A draft can hold anything, and the form leaves it out.
	d := s.newDraft(t, s.owner, s.list.ID, `"title":"Kept",`+setting("crew", flood(51)))
	s.requireStart(t, s.owner, s.list.ID, "draftId="+d.ID, `{"title":"Kept","customFields":{}}`, "crew Crew")
}
