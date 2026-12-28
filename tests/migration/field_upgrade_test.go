package migration_test

import (
	"slices"
	"strings"
	"testing"
)

// legacyField is a custom field with the key rounds, in every place that something can name
// it. An upgrade test gives it the key of a new standard field with State.RenameCustomField,
// and the migration has to give it another one.
type legacyField struct {
	item     workItem
	template itemTemplate
	draft    itemDraft
	flow     workflow
	view     itemTab
	narrow   workspaceRole
	// taken is the key that the migration would choose first, which another field has.
	taken string
}

func (s workplace) addLegacyField(t *testing.T, taken string) legacyField {
	t.Helper()
	f := legacyField{taken: taken}
	rounds, other := s.field(t, "rounds", "Rounds", "date", ""), s.field(t, taken, "Taken", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(rounds, true, false, ""), activation(other, true, false, ""))
	f.item = s.newItem(t, s.list.ID, "Legacy", `"customFields":{"rounds":"2027-03-03","`+taken+`":"Kept"}`)
	w, edge := s.draw(t, s.flow, "Pending", "Done")
	f.flow = s.require(t, w, edge, `{"kind":"custom_field","key":"rounds"}`)
	f.template, _ = s.template(t, s.owner, "Legacy", `"projectId":"`+s.project.ID+`","values":{"customFields":{"rounds":"2027-03-02"}}`, 201, "")
	f.draft = s.newDraft(t, s.owner, s.list.ID, `"customFields":{"rounds":"2027-03-01"}`)
	s.display(t, s.owner, s.w.ID, `{"presentation":"page","propertyOrder":["rounds","status"],"collapsedSections":[]}`, `{"presentation":"page","propertyOrder":["rounds","status"],"collapsedSections":[]}`)
	f.view = s.addLegacyView(t, "rounds")
	f.narrow = s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "rounds"), grant("edit_field", "ASSIGNED_TO_ME", "rounds"))...)
	return f
}

// requireRenamedField requires that the custom field has a free key instead of standard, which
// was its key, wherever something names it. The role Planner has a grant for the standard field.
func (s workplace) requireRenamedField(t *testing.T, f legacyField, standard string) {
	t.Helper()
	fresh := f.taken + "_2"
	keys := []string{}
	for _, c := range s.customFields(t, s.owner) {
		keys = append(keys, c.Name+" "+c.Key)
	}
	if !slices.Equal(keys, []string{"Rounds " + fresh, "Taken " + f.taken}) {
		t.Errorf("the custom fields are %q, want a free key for the one called %s", keys, standard)
	}
	s.requireValues(t, s.owner, f.item.ID, map[string]string{fresh: `"2027-03-03"`, f.taken: `"Kept"`})
	entries, _ := s.history(t, s.owner, f.item.ID, "limit=100")
	if got := entries[len(entries)-1].describe(); !strings.Contains(got, fresh+` null to "2027-03-03"`) || strings.Contains(got, standard+" null") {
		t.Errorf("the entry is %s, want the value under the new key", got)
	}
	if got := s.templates(t, s.owner, ""); len(got) != 1 || got[0].ID != f.template.ID {
		t.Errorf("the templates are %+v, want the one from before", got)
	} else {
		requireTemplateValues(t, got[0], `{"customFields":{"`+fresh+`":"2027-03-02"}}`)
	}
	requireDraftValues(t, s.readDraft(t, s.owner, f.draft.ID, 200, ""), `{"customFields":{"`+fresh+`":"2027-03-01"}}`)
	s.requireDisplay(t, s.owner, s.w.ID, `{"presentation":"page","propertyOrder":["`+fresh+`","status"],"collapsedSections":[]}`)
	flow := s.reread(t, f.flow)
	if got := withoutIDs(t, flow.Transitions[0].Requirements); len(got) != 1 || got[0].Key != fresh || got[0].Kind != "custom_field" {
		t.Errorf("the transition requires %+v, want the custom field", got)
	}
	s.requireRenamedView(t, f.view, fresh)
	// Nobody gets a right for the new field from a grant for the old one.
	targets := []string{}
	for _, r := range s.roles(t) {
		for _, g := range r.Grants {
			if g.Target != "" && (r.Name == "Narrow" || r.Name == "Planner") {
				targets = append(targets, r.Name+" "+g.Permission+" "+g.Target)
			}
		}
	}
	slices.Sort(targets)
	if !slices.Equal(targets, []string{"Narrow work_item.edit_field " + fresh, "Narrow work_item.view_field " + fresh}) {
		t.Errorf("the roles grant %q, want only the custom field under its new key", targets)
	}
	s.edit(t, s.owner, f.narrow, `"name":"Stale"`, 409, "ROLE_CHANGED")
}

// addLegacyView saves a view that names the custom field with the key, a date, in every part.
func (s workplace) addLegacyView(t *testing.T, key string) itemTab {
	t.Helper()
	return s.newTab(t, s.owner, "Legacy", shared+`"listId":"`+s.list.ID+`","definition":`+legacyDefinition(key))
}

// legacyDefinition searches for a text too that looks like a field and is none.
func legacyDefinition(key string) string {
	return `{"query":"","archived":false,"filter":` + allOf(condition(key, "is_not_empty"), anyOf(condition(key, "on_or_after", word("2027-03-01")), condition("title", "contains", word(`"field": "estimate", "field": "cycles", "field": "modules"`)))) +
		`,"sorts":[` + sortBy("status", false) + `,` + sortBy(key, true) + `],"groupBy":"` + key + `","properties":["status","` + key + `"],"options":{"spreadsheet":{"columnWidths":{"` + key + `":240,"title":300}}}}`
}

// requireRenamedView requires that the view from before the upgrade names the custom field
// by its new key and still finds the work item with it, and that nobody saves over that.
func (s workplace) requireRenamedView(t *testing.T, before itemTab, fresh string) {
	t.Helper()
	got := s.readTab(t, s.owner, before.ID, 200, "")
	requireDefinition(t, got, legacyDefinition(fresh))
	requireProblems(t, got)
	s.requireShown(t, s.owner, got, "Legacy")
	s.editTab(t, s.owner, before, `"name":"Stale"`, 409, "SAVED_VIEW_CHANGED")
}
