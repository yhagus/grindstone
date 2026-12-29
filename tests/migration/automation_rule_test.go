package migration_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// automationRule is a rule as one reader finds it.
type automationRule struct {
	ID, Name            string
	IsHidden, Enabled   bool
	Place               rulePlace
	IsExcluded, CanEdit bool
	Definition          json.RawMessage
	Withheld, Problems  []string
	Grants              []roleGrant
	Exclusions          []rulePlace
	HiddenExclusions    int
	UpdatedAt           *time.Time
}

type rulePlace struct{ Kind, ID, Name string }

// ruleMatches are the work items that a rule finds.
type ruleMatches struct {
	Items              []struct{ ID, Key, Title string }
	Total              int
	Withheld, Problems []string
}

func testAutomationRules(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a handoff to QA", func(t *testing.T) { testHandoffRule(t, a) })
	t.Run("every place", func(t *testing.T) { testRulePlaces(t, a) })
	t.Run("exclusions", func(t *testing.T) { testRuleExclusions(t, a) })
	t.Run("nested filters", func(t *testing.T) { testRuleFilters(t, a) })
	t.Run("the reach of the identity", func(t *testing.T) { testAutomationReach(t, a) })
	t.Run("nobody new", func(t *testing.T) { testAutomationIsNoUser(t, a) })
	t.Run("edits", func(t *testing.T) { testRuleEdits(t, a) })
	t.Run("refusals", func(t *testing.T) { testRefusedRules(t, a) })
	t.Run("delegation", func(t *testing.T) { testRuleDelegation(t, a) })
	t.Run("who may see and change them", func(t *testing.T) { testRuleAuthority(t, a) })
	t.Run("a hidden field", func(t *testing.T) { testHiddenRuleFields(t, a) })
	t.Run("a deleted field", func(t *testing.T) { testBrokenRules(t, a) })
	t.Run("the impact on a workflow", func(t *testing.T) { testRuleImpact(t, a) })
	t.Run("a project set aside", func(t *testing.T) { testArchivedRules(t, a) })
	t.Run("the most rules", func(t *testing.T) { testRuleLimit(t, a) })
	t.Run("the audit trail", func(t *testing.T) { testAuditedRules(t, a) })
}

const (
	onCreation = `{"kind":"work_item.created"}`
	remark     = `{"kind":"comment","text":"Ready"}`
)

func entering(statusID string) string {
	return `{"kind":"status.entered","toStatusId":"` + statusID + `"}`
}

func onChange(field string) string { return `{"kind":"field.changed","field":"` + field + `"}` }

// acting writes a definition as a JSON member. filter can be empty.
func acting(trigger, filter string, actions ...string) string {
	if filter != "" {
		filter = `"filter":` + filter + `,`
	}
	return `"definition":{"trigger":` + trigger + `,` + filter + `"actions":[` + strings.Join(actions, ",") + `]}`
}

func granting(grants ...roleGrant) string { return `"grants":` + jsonOf(grants) }

// remarking are the grants of a rule that only comments.
func remarking(more ...roleGrant) []roleGrant {
	return append(all("comment.create", "work_item.view"), more...)
}

func ofPlace(kind, id string) string { return `"` + kind + `Id":"` + id + `"` }

// rule asks for a new rule as the owner of token. members are JSON members besides the name.
func (s team) rule(t *testing.T, token, name, members string, status int, code string) (automationRule, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("automation-rules"), fmt.Sprintf(`{"name":%q,%s}`, name, strings.Trim(members, ",")), token, status, code)
	return decoded[automationRule](t, b), b
}

// newRule is a rule of the owner that is there afterwards.
func (s team) newRule(t *testing.T, name string, members ...string) automationRule {
	t.Helper()
	r, _ := s.rule(t, s.owner, name, strings.Join(members, ","), 201, "")
	return r
}

// remarkingRule is an enabled rule of the owner at a place, which is empty for the workspace.
func (s team) remarkingRule(t *testing.T, name, place string) automationRule {
	t.Helper()
	return s.newRule(t, name, strings.Trim(place+`,"enabled":true`, ","), acting(onCreation, "", remark), granting(remarking()...))
}

func (s team) readRule(t *testing.T, token, id string, status int, code string) automationRule {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("automation-rules/"+id), "", token, status, code)
	return decoded[automationRule](t, b)
}

func (s team) editRule(t *testing.T, token string, from automationRule, changes string, status int, code string) (automationRule, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("automation-rules/"+from.ID), `{"updatedAt":"`+written(*from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[automationRule](t, b), b
}

// exclude keeps the rule away from a branch, written by ofPlace, or lets it back with DELETE.
func (s team) exclude(t *testing.T, token, method, ruleID, branch string, status int, code string) (automationRule, []byte) {
	t.Helper()
	path, body := "automation-rules/"+ruleID+"/exclusions", ""
	if method == "PUT" {
		body = "{" + branch + "}"
	} else {
		path += "?" + strings.NewReplacer(`"`, "", ":", "=").Replace(branch)
	}
	b, _ := apiHTTP(t, s.base, method, s.path(path), body, token, status, code)
	return decoded[automationRule](t, b), b
}

// rulesAt returns the rules of a place, which is empty for the workspace or a parameter such as
// "listId=…".
func (s team) rulesAt(t *testing.T, token, place string) []automationRule {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("automation-rules?"+place), "", token, 200, "")
	return decoded[[]automationRule](t, b)
}

// describe writes the rule with where it comes from and what holds it back.
func (r automationRule) describe() string {
	d := r.Name
	if r.IsHidden {
		d = "hidden"
	}
	d += " of " + strings.TrimSpace(r.Place.Kind+" "+r.Place.Name)
	if !r.Enabled {
		d += ", disabled"
	}
	if r.IsExcluded {
		d += ", excluded"
	}
	return d
}

func (s team) requireRules(t *testing.T, token, place string, want ...string) {
	t.Helper()
	got := []string{}
	for _, r := range s.rulesAt(t, token, place) {
		got = append(got, r.describe())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the rules at %q are %q, want %q", place, got, want)
	}
}

// foresees returns what each rule would do about the event of the work item, by the name of the
// rule.
func (s team) foresees(t *testing.T, token, itemID, event string) []string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/automation-preview"), `{"event":`+event+`}`, token, 200, "")
	outcomes := []string{}
	for _, o := range decoded[[]struct {
		Rule    automationRule
		Outcome string
	}](t, b) {
		name := o.Rule.Name
		if o.Rule.IsHidden {
			name = "hidden"
		}
		outcomes = append(outcomes, name+": "+o.Outcome)
	}
	return outcomes
}

func (s team) requireForeseen(t *testing.T, token, itemID, event string, want ...string) {
	t.Helper()
	if got := s.foresees(t, token, itemID, event); !slices.Equal(got, want) {
		t.Errorf("the rules would answer %s with %q, want %q", event, got, want)
	}
}

func (s team) matchesOf(t *testing.T, token, id string) ruleMatches {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("automation-rules/"+id+"/matches"), "", token, 200, "")
	return decoded[ruleMatches](t, b)
}

// tryOut previews a rule that nobody saved.
func (s team) tryOut(t *testing.T, token string, status int, code string, members ...string) (ruleMatches, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("automation-rules/preview"), "{"+strings.Join(members, ",")+"}", token, status, code)
	return decoded[ruleMatches](t, b), b
}

func (m ruleMatches) require(t *testing.T, want ...string) {
	t.Helper()
	got := []string{}
	for _, i := range m.Items {
		got = append(got, i.Title)
	}
	if !slices.Equal(got, append([]string{}, want...)) || m.Total != len(want) {
		t.Errorf("the rule finds %q of %d, want %q", got, m.Total, want)
	}
}

// testHandoffRule configures what the glossary of the product tells: QA takes over urgent bugs.
func testHandoffRule(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-handoff", "HAND")
	bugType, high, low := s.choices(t, typeCatalog)[1].ID, s.choices(t, priorityCatalog)[1].ID, s.choices(t, priorityCatalog)[3].ID
	leadID, _ := s.member(t, "rules-handoff-lead", s.roles(t)["Member"])
	folder := s.folder(t, s.project, "Archive", "")
	left := s.team.list(t, s.project, "Left out", folder.ID)
	bug, urgent := `"typeId":"`+bugType+`"`, `"priorityId":"`+high+`"`
	found := s.newItem(t, s.list.ID, "High bug", bug+","+urgent)
	calm := s.newItem(t, s.list.ID, "Low bug", bug+`,"priorityId":"`+low+`"`)
	excluded := s.newItem(t, left.ID, "Excluded bug", bug+","+urgent)
	s.newItem(t, s.list.ID, "High task", urgent)

	ready := s.flow.status(t, "Ready to Test")
	filter := allOf(condition("type", "is_any_of", word(bugType)), anyOf(condition("priority", "is_any_of", word(high))))
	grants := remarking(grant("view_field", "ALL", ""), grant("edit_field", "ALL", "assignees"), grant("edit_field", "ALL", "due_date"))
	definition := acting(entering(ready), filter, `{"kind":"assign","userIds":["`+leadID+`"]}`, remark, `{"kind":"notify","userIds":["`+leadID+`"]}`, `{"kind":"set_due_date","days":1}`)
	before, outbox, seen := s.everything(t, found.ID, calm.ID, excluded.ID), a.state.LatestOutboxEvent(t), a.audited(t)

	// The draft and the rule find the same, and neither leaves a trace.
	draft, _ := s.tryOut(t, s.owner, 200, "", ofPlace("project", s.project.ID), `"filter":`+filter, granting(grants...), `"exclusions":[{`+ofPlace("folder", folder.ID)+`}]`)
	draft.require(t, "High bug")
	if a.audited(t) != seen {
		t.Error("the preview of a draft reached the audit trail")
	}
	r := s.newRule(t, "Handoff", ofPlace("project", s.project.ID), definition, granting(grants...), `"exclusions":[{`+ofPlace("folder", folder.ID)+`}]`)
	if r.Enabled || !r.CanEdit || r.Place != (rulePlace{"project", s.project.ID, "HAND"}) || !reflect.DeepEqual(r.Exclusions, []rulePlace{{"folder", folder.ID, "Archive"}}) || len(r.Problems)+len(r.Withheld)+r.HiddenExclusions != 0 {
		t.Errorf("created %+v, want it disabled, at the project and without the folder", r)
	}
	if want := `{"trigger":{"kind":"status.entered","toStatusId":"` + ready + `"},"filter":` + filter + `,"timeZone":"UTC","actions":[{"kind":"assign","userIds":["` + leadID + `"]},{"kind":"comment","text":"Ready","userIds":[]},
		{"kind":"notify","userIds":["` + leadID + `"]},{"kind":"set_due_date","days":1,"userIds":[]}]}`; !sameJSON(t, r.Definition, want) {
		t.Errorf("defined as %s, want %s", r.Definition, want)
	}
	if got := s.readRule(t, s.owner, strings.ToUpper(r.ID), 200, ""); !reflect.DeepEqual(got, r) {
		t.Errorf("read %+v, want %+v", got, r)
	}
	seen = a.audited(t)
	s.matchesOf(t, s.owner, r.ID).require(t, "High bug")
	s.requireForeseen(t, s.owner, found.ID, entering(ready), "Handoff: disabled")
	r, _ = s.editRule(t, s.owner, r, `"enabled":true`, 200, "")
	other := s.newRule(t, "On creation", `"enabled":true`, acting(onCreation, "", remark), granting(remarking()...))
	seen += 2

	s.requireForeseen(t, s.owner, found.ID, entering(ready), "On creation: other_event", "Handoff: matched")
	s.requireForeseen(t, s.owner, calm.ID, entering(ready), "On creation: other_event", "Handoff: conditions_not_met")
	s.requireForeseen(t, s.owner, excluded.ID, entering(ready), "On creation: other_event", "Handoff: excluded")
	s.requireForeseen(t, s.owner, found.ID, entering(s.flow.status(t, "Done")), "On creation: other_event", "Handoff: other_event")
	s.requireForeseen(t, s.owner, found.ID, onCreation, "On creation: matched", "Handoff: other_event")
	s.requireEverything(t, before, found.ID, calm.ID, excluded.ID)
	if got := a.state.LatestOutboxEvent(t); got != outbox {
		t.Errorf("the latest outbox event is %s, want %s as before", got, outbox)
	}
	if got := a.audited(t); got != seen {
		t.Errorf("the audit trail has %d events, want %d", got, seen)
	}

	// The former status narrows a trigger.
	s.editRule(t, s.owner, r, acting(`{"kind":"status.entered","fromStatusId":"`+s.flow.status(t, "Done")+`","toStatusId":"`+ready+`"}`, "", remark), 200, "")
	s.requireForeseen(t, s.owner, found.ID, entering(ready), "On creation: other_event", "Handoff: other_event")
	s.requireForeseen(t, s.owner, found.ID, `{"kind":"status.entered","fromStatusId":"`+s.flow.status(t, "Done")+`","toStatusId":"`+ready+`"}`, "On creation: other_event", "Handoff: matched")
	apiHTTP(t, s.base, "DELETE", s.path("automation-rules/"+other.ID), "", s.owner, 204, "")
	s.readRule(t, s.owner, other.ID, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", s.path("automation-rules/"+other.ID), "", s.owner, 404, "NOT_FOUND")
}

func testRulePlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-places", "PLACES")
	folder := s.folder(t, s.project, "Folder", "")
	inside, beside := s.team.list(t, s.project, "Inside", folder.ID), s.team.list(t, s.project, "Beside", folder.ID)
	other, _ := s.team.project(t, s.owner, "OTHER", selects(s.flow.ID), 201, "")
	for name, l := range map[string]node{"Outside": s.list, "Inside": inside, "Beside": beside, "Elsewhere": s.team.list(t, other, "Other", "")} {
		s.newItem(t, l.ID, name, "")
	}
	atList := s.remarkingRule(t, "List rule", ofPlace("list", inside.ID))
	atFolder := s.remarkingRule(t, "Folder rule", ofPlace("folder", strings.ToUpper(folder.ID)))
	atProject := s.remarkingRule(t, "Project rule", ofPlace("project", s.project.ID))
	everywhere := s.remarkingRule(t, "Workspace rule", "")
	if everywhere.Place != (rulePlace{"workspace", s.w.ID, "rules-places"}) {
		t.Errorf("the place is %+v, want the workspace", everywhere.Place)
	}
	for r, want := range map[string]int{atList.ID: 1, atFolder.ID: 2, atProject.ID: 3, everywhere.ID: 4} {
		if got := s.matchesOf(t, s.owner, r); got.Total != want || len(got.Items) != want {
			t.Errorf("the rule %s finds %+v, want %d work items", r, got, want)
		}
	}
	s.matchesOf(t, s.owner, atList.ID).require(t, "Inside")

	const whole, project, inFolder = "Workspace rule of workspace rules-places", "Project rule of project PLACES", "Folder rule of folder Folder"
	s.requireRules(t, s.owner, "", whole)
	s.requireRules(t, s.owner, "projectId="+other.ID, whole)
	s.requireRules(t, s.owner, "projectId="+s.project.ID, whole, project)
	s.requireRules(t, s.owner, "listId="+s.list.ID, whole, project)
	s.requireRules(t, s.owner, "folderId="+folder.ID, whole, project, inFolder)
	s.requireRules(t, s.owner, "listId="+beside.ID, whole, project, inFolder)
	s.requireRules(t, s.owner, "listId="+strings.ToUpper(inside.ID), whole, project, inFolder, "List rule of list Inside")

	// A list that moves takes its rule along, and leaves those of the folder behind.
	moved, _ := s.node(t, s.owner, inside, 200, "")
	apiHTTP(t, s.base, "POST", s.path("lists/"+inside.ID+"/move"), `{"updatedAt":"`+written(moved.UpdatedAt)+`","parentId":""}`, s.owner, 200, "")
	s.requireRules(t, s.owner, "listId="+inside.ID, whole, project, "List rule of list Inside")
	s.matchesOf(t, s.owner, atList.ID).require(t, "Inside")
	s.matchesOf(t, s.owner, atFolder.ID).require(t, "Beside")

	// The Trash takes a rule along and gives it back.
	deletion := s.discard(t, s.owner, "list", inside.ID)
	s.readRule(t, s.owner, atList.ID, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	if got := s.readRule(t, s.owner, atList.ID, 200, ""); got.Name != "List rule" {
		t.Errorf("restored as %+v, want the List rule", got)
	}
}

func testRuleExclusions(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-branches", "BRANCH")
	folder := s.folder(t, s.project, "Folder", "")
	inside := s.team.list(t, s.project, "Inside", folder.ID)
	other, _ := s.team.project(t, s.owner, "OTHER", "", 201, "")
	s.newItem(t, inside.ID, "Inside", "")
	s.newItem(t, s.list.ID, "Outside", "")
	r := s.remarkingRule(t, "Policy", ofPlace("project", s.project.ID))
	branch := ofPlace("folder", folder.ID)

	// The lead of the folder holds nothing at the rule, which they know by its ID alone.
	leadID, lead := s.member(t, "rules-branches-lead")
	s.assign(t, folder.ID, leadID, s.role(t, "Branch lead", all("folder.view", "work_item.view", "automation.manage")...))
	s.requireRules(t, lead, "listId="+inside.ID, "hidden of project")
	if hidden := s.rulesAt(t, lead, "folderId="+folder.ID)[0]; !reflect.DeepEqual(hidden, automationRule{ID: r.ID, IsHidden: true, Enabled: true, Place: rulePlace{Kind: "project"},
		Withheld: []string{}, Problems: []string{}, Grants: []roleGrant{}, Exclusions: []rulePlace{}}) {
		t.Errorf("the lead finds %+v, want nothing but the state and the kind of place", hidden)
	}
	s.readRule(t, lead, r.ID, 404, "NOT_FOUND")
	if got, _ := s.exclude(t, lead, "PUT", r.ID, branch, 200, ""); !got.IsHidden || !got.IsExcluded {
		t.Errorf("the lead gets %+v, want it hidden and excluded", got)
	}
	s.exclude(t, lead, "PUT", r.ID, ofPlace("list", s.list.ID), 404, "NOT_FOUND")
	s.exclude(t, lead, "PUT", r.ID, ofPlace("project", s.project.ID), 404, "NOT_FOUND")
	excluded := s.readRule(t, s.owner, r.ID, 200, "")
	if !excluded.UpdatedAt.After(*r.UpdatedAt) || !reflect.DeepEqual(excluded.Exclusions, []rulePlace{{"folder", folder.ID, "Folder"}}) {
		t.Errorf("the rule is %+v, want the folder left out and a new revision", excluded)
	}
	s.matchesOf(t, s.owner, r.ID).require(t, "Outside")
	s.requireRules(t, s.owner, "listId="+inside.ID, "Policy of project BRANCH, excluded")
	s.requireRules(t, s.owner, "listId="+s.list.ID, "Policy of project BRANCH")
	// Again changes nothing.
	s.exclude(t, lead, "PUT", r.ID, branch, 200, "")
	if again := s.readRule(t, s.owner, r.ID, 200, ""); !reflect.DeepEqual(again, excluded) {
		t.Errorf("the rule is %+v, want %+v as before", again, excluded)
	}
	// Letting it back in lends its grants to the branch, which takes them there.
	s.exclude(t, lead, "DELETE", r.ID, branch, 403, "DELEGATION_EXCEEDED")
	if again := s.readRule(t, s.owner, r.ID, 200, ""); !reflect.DeepEqual(again, excluded) {
		t.Errorf("the rule is %+v, want the folder still left out", again)
	}
	s.exclude(t, lead, "DELETE", r.ID, ofPlace("list", inside.ID), 200, "")
	hostID, host := s.member(t, "rules-branches-host")
	s.assign(t, folder.ID, hostID, s.role(t, "Branch host", all("folder.view", "work_item.view", "comment.create", "automation.manage")...))
	if got, _ := s.exclude(t, host, "DELETE", r.ID, branch, 200, ""); got.IsExcluded {
		t.Errorf("the host gets %+v, want it included", got)
	}
	s.matchesOf(t, s.owner, r.ID).require(t, "Outside", "Inside")

	// Who only sees the rules of the folder changes nothing.
	viewerID, viewer := s.member(t, "rules-branches-viewer")
	s.assign(t, folder.ID, viewerID, s.role(t, "Branch viewer", all("folder.view", "automation.view")...))
	s.exclude(t, viewer, "PUT", r.ID, branch, 403, "AUTH_FORBIDDEN")
	for place, branch := range map[string]string{"the place itself": ofPlace("project", s.project.ID), "another project": ofPlace("project", other.ID)} {
		if _, b := s.exclude(t, s.owner, "PUT", r.ID, branch, 400, "VALIDATION_FAILED"); !strings.Contains(string(b), `"projectId"`) {
			t.Errorf("%s is refused as %s, want projectId", place, b)
		}
	}
	s.exclude(t, s.owner, "PUT", r.ID, branch+","+ofPlace("list", inside.ID), 400, "VALIDATION_FAILED")
	s.exclude(t, s.owner, "PUT", r.ID, "", 400, "VALIDATION_FAILED")
	s.exclude(t, s.owner, "PUT", "01930000-0000-7000-8000-000000000001", branch, 404, "NOT_FOUND")
	if again := s.readRule(t, s.owner, r.ID, 200, ""); len(again.Exclusions) != 0 {
		t.Errorf("the rule leaves out %+v, want nothing", again.Exclusions)
	}
}

func testRuleFilters(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-filters", "FILTER")
	priorities := s.choices(t, priorityCatalog)
	personID, _ := s.member(t, "rules-filters-ada", s.roles(t)["Member"])
	s.newItem(t, s.list.ID, "Alpha", `"priorityId":"`+priorities[1].ID+`",`+assignment(personID, personID))
	s.newItem(t, s.list.ID, "Beta", `"priorityId":"`+priorities[3].ID+`",`+due(time.Now().UTC().AddDate(0, 0, 1)))
	s.newItem(t, s.list.ID, "Gamma", `"priorityId":""`)
	views := granting(remarking(grant("view_field", "ALL", ""))...)
	for _, c := range []struct {
		name, filter string
		want         []string
	}{
		{"everything", "", []string{"Gamma", "Beta", "Alpha"}},
		{"all of any", allOf(anyOf(condition("priority", "is_any_of", word(priorities[1].ID)), condition("priority", "is_empty")), condition("title", "does_not_contain", word("gam"))), []string{"Alpha"}},
		{"any of all", anyOf(allOf(condition("assignees", "is_any_of", word(personID)), condition("status", "is_any_of", word(s.flow.status(t, "Pending")))), condition("title", "equals", word("beta"))), []string{"Beta", "Alpha"}},
		{"a due date", condition("due_date", "is_not_empty"), []string{"Beta"}},
		{"a project", condition("project", "is_any_of", word(s.project.ID)), []string{"Gamma", "Beta", "Alpha"}},
	} {
		members := []string{views}
		if c.filter != "" {
			members = append(members, `"filter":`+c.filter)
		}
		t.Run(c.name, func(t *testing.T) {
			found, _ := s.tryOut(t, s.owner, 200, "", members...)
			found.require(t, c.want...)
		})
	}
	limited, _ := s.tryOut(t, s.owner, 200, "", views, `"limit":1`)
	if len(limited.Items) != 1 || limited.Items[0].Title != "Gamma" || limited.Items[0].Key != "FILTER-3" || limited.Total != 3 {
		t.Errorf("one of the matches is %+v, want FILTER-3 Gamma of 3", limited)
	}
	// Tomorrow is another day in the zones on both sides of the date line, and each has its own.
	steadily(t, func(t *testing.T, early, late time.Time) {
		s.newItem(t, s.list.ID, "Early", due(early.AddDate(0, 0, 1)))
		s.newItem(t, s.list.ID, "Late", due(late.AddDate(0, 0, 1)))
		for zone, want := range map[string]string{earlyZone: "Early", lateZone: "Late"} {
			found, _ := s.tryOut(t, s.owner, 200, "", views, `"timeZone":"`+zone+`"`, `"filter":`+allOf(condition("due_date", "equals", relative("day", 1)), condition("title", "does_not_equal", word("Beta"))))
			found.require(t, want)
		}
	})
}

// testAutomationReach has a rule whose grants stop at a private project and a restricted folder,
// although the owner sees everything.
func testAutomationReach(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-reach", "OPEN")
	private, _ := s.team.project(t, s.owner, "PRIVATE", selects(s.flow.ID), 201, "")
	secret := s.team.list(t, private, "Secret", "")
	closed := s.folder(t, s.project, "Closed", "")
	kept := s.team.list(t, s.project, "Kept", closed.ID)
	s.newItem(t, s.list.ID, "Open", "")
	hidden := s.newItem(t, secret.ID, "Private", "")
	s.newItem(t, kept.ID, "Restricted", "")
	everywhere, atProject := s.remarkingRule(t, "Everywhere", ""), s.remarkingRule(t, "Project", ofPlace("project", s.project.ID))
	s.matchesOf(t, s.owner, everywhere.ID).require(t, "Restricted", "Private", "Open")
	s.patch(t, s.owner, private, `"visibility":"private"`, 200, "")
	closed, _ = s.node(t, s.owner, closed, 200, "")
	s.restrict(t, s.owner, closed, true, 200, "")

	s.matchesOf(t, s.owner, everywhere.ID).require(t, "Open")
	s.matchesOf(t, s.owner, atProject.ID).require(t, "Open")
	draft, _ := s.tryOut(t, s.owner, 200, "", granting(remarking()...))
	draft.require(t, "Open")
	s.requireRules(t, s.owner, "projectId="+private.ID)
	s.requireRules(t, s.owner, "listId="+kept.ID)
	s.requireForeseen(t, s.owner, hidden.ID, onCreation)
	// A rule that belongs there works there.
	own := s.remarkingRule(t, "Own", ofPlace("list", secret.ID))
	s.matchesOf(t, s.owner, own.ID).require(t, "Private")
	s.requireForeseen(t, s.owner, hidden.ID, onCreation, "Own: matched")

	// The caller finds only what they may view themselves.
	readerID, reader := s.member(t, "rules-reach-reader", s.role(t, "Reader", append(all("folder.view", "automation.view"), grant("view", "ASSIGNED_TO_ME", ""))...))
	s.matchesOf(t, reader, everywhere.ID).require(t)
	s.newItem(t, s.list.ID, "Theirs", assignment("", readerID))
	s.matchesOf(t, reader, everywhere.ID).require(t, "Theirs")
}

func testAutomationIsNoUser(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-people", "PEOPLE")
	listed := func() string {
		t.Helper()
		people := ""
		for _, path := range []string{s.path("members?limit=100"), s.path("lists/" + s.list.ID + "/assignable-members?limit=100"), s.path("scopes/" + s.w.ID + "/assignments?limit=100")} {
			b, _ := apiHTTP(t, s.base, "GET", path, "", s.owner, 200, "")
			people += string(b)
		}
		b, _ := apiHTTP(t, s.base, "GET", "users?limit=100&search=ro", "", a.token, 200, "")
		return people + string(b)
	}
	before, users := listed(), a.state.WorkspaceRows(t)
	s.remarkingRule(t, "Robot", "")
	if after := listed(); after != before || strings.Contains(after, "Robot") {
		t.Errorf("the people are %s, want %s as before", after, before)
	}
	if got := a.state.WorkspaceRows(t); got != users {
		t.Errorf("there are %+v, want %+v as before", got, users)
	}
}

func testRuleEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-edits", "EDIT")
	r := s.remarkingRule(t, "Before", ofPlace("list", s.list.ID))
	renamed, _ := s.editRule(t, s.owner, r, `"name":"After","enabled":false`, 200, "")
	if want := r; renamed.Name != "After" || renamed.Enabled || !renamed.UpdatedAt.After(*r.UpdatedAt) || !sameJSON(t, renamed.Definition, string(want.Definition)) || !reflect.DeepEqual(renamed.Grants, want.Grants) {
		t.Errorf("edited to %+v, want another name and state alone", renamed)
	}
	s.editRule(t, s.owner, r, `"name":"Late"`, 409, "AUTOMATION_RULE_CHANGED")
	if got := s.readRule(t, s.owner, r.ID, 200, ""); !reflect.DeepEqual(got, renamed) {
		t.Errorf("the rule is %+v, want %+v as before", got, renamed)
	}
	grants := remarking(grant("view_field", "ALL", "priority"))
	changed, _ := s.editRule(t, s.owner, renamed, acting(onChange("priority"), "", remark)+","+granting(grants...), 200, "")
	requireGrants(t, workspaceRole{Name: "After", Grants: changed.Grants}, grants)
	if !strings.Contains(string(changed.Definition), `"priority"`) {
		t.Errorf("defined as %s, want the change of priority", changed.Definition)
	}

	// Without its grants a rule stays, but does nothing.
	bare, _ := s.editRule(t, s.owner, changed, `"enabled":true,"grants":[]`, 400, "VALIDATION_FAILED")
	if bare.ID != "" {
		t.Errorf("enabled as %+v, want a refusal", bare)
	}
	bare, _ = s.editRule(t, s.owner, changed, `"grants":[]`, 200, "")
	if want := []string{"definition.trigger.field", "definition.actions.0", "grants"}; !slices.Equal(bare.Problems, want) {
		t.Errorf("the problems are %q, want %q", bare.Problems, want)
	}
	if got := s.matchesOf(t, s.owner, r.ID); len(got.Problems) != 3 || got.Total != 0 {
		t.Errorf("the rule finds %+v, want its problems", got)
	}
}

func testRefusedRules(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "rules-refused", "NO"), a.newWorkplace(t, "rules-foreign", "NO")
	strangerID, _ := other.member(t, "rules-foreign-member")
	views := remarking(grant("view_field", "ALL", ""), grant("edit_field", "ALL", ""))
	require := func(name string, status int, code, members string, want ...string) {
		t.Helper()
		_, b := s.rule(t, s.owner, "Refused", members, status, code)
		problem := decoded[struct{ Details []struct{ Field string } }](t, b)
		got := []string{}
		for _, d := range problem.Details {
			got = append(got, d.Field)
		}
		slices.Sort(got)
		if !slices.Equal(got, append([]string{}, want...)) {
			t.Errorf("%s is refused on %q, want %q", name, got, want)
		}
	}
	valid := acting(onCreation, "", remark) + ","
	foreign := other.flow.status(t, "Done")
	require("a foreign status", 400, "VALIDATION_FAILED", acting(entering(foreign), "", remark)+","+granting(views...), "definition.trigger.toStatusId")
	require("everything of another workspace", 400, "VALIDATION_FAILED", acting(entering(s.flow.status(t, "Done")), allOf(condition("status", "is_any_of", word(foreign)), condition("assignees", "is_any_of", word(strangerID)),
		condition("project", "is_any_of", word(other.project.ID)), condition("list", "is_none_of", word(other.list.ID)), condition("type", "is_any_of", word(other.choices(t, typeCatalog)[0].ID)), condition("title", "equals", word("fine"))),
		`{"kind":"assign","userIds":["`+strangerID+`"]}`)+","+granting(views...),
		"definition.actions.0.userIds.0", "definition.filter.all.0.condition.operands.0", "definition.filter.all.1.condition.operands.0", "definition.filter.all.2.condition.operands.0",
		"definition.filter.all.3.condition.operands.0", "definition.filter.all.4.condition.operands.0")
	require("me", 400, "VALIDATION_FAILED", acting(onCreation, condition("assignees", "is_any_of", me), remark)+","+granting(views...), "definition.filter.condition.operands.0")
	require("unknown fields", 400, "VALIDATION_FAILED", acting(onChange("nothing"), condition("nothing", "is_empty"), remark)+","+granting(views...), "definition.filter.condition.field", "definition.trigger.field")
	require("a field that starts nothing", 400, "VALIDATION_FAILED", acting(onChange("status"), "", remark)+","+granting(views...), "definition.trigger.field")
	require("a trigger without its status", 400, "VALIDATION_FAILED", acting(`{"kind":"status.entered"}`, "", remark)+","+granting(views...), "definition.trigger")
	require("a trigger from another kind", 400, "VALIDATION_FAILED", acting(`{"kind":"webhook"}`, "", remark)+","+granting(views...), "definition.trigger.kind")
	require("incomplete actions", 400, "VALIDATION_FAILED", acting(onCreation, "", `{"kind":"assign"}`, `{"kind":"comment","days":1}`, `{"kind":"set_due_date"}`)+","+granting(views...),
		"definition.actions.0", "definition.actions.1", "definition.actions.2")
	require("no action", 400, "VALIDATION_FAILED", acting(onCreation, "")+","+granting(views...), "definition.actions")
	require("missing grants", 400, "VALIDATION_FAILED", acting(onChange("priority"), condition("labels", "is_empty"), remark, `{"kind":"set_due_date","days":0}`)+","+granting(grant("edit_field", "ALL", "due_date")),
		"definition.actions.0", "definition.actions.1", "definition.filter.condition.field", "definition.trigger.field", "grants")
	for name, g := range map[string]roleGrant{"to administer": all("membership.assign_roles")[0], "with a narrow condition": grant("view", "ASSIGNED_TO_ME", ""), "that nobody knows": all("work_item.explode")[0], "to delete": grant("delete", "ALL", "")} {
		require("a grant "+name, 400, "VALIDATION_FAILED", valid+granting(append(views, g)...), "grants")
	}
	require("several places", 400, "VALIDATION_FAILED", ofPlace("list", s.list.ID)+","+ofPlace("project", s.project.ID)+","+valid+granting(views...), "folderId", "listId", "projectId")
	require("a foreign place", 404, "NOT_FOUND", ofPlace("project", other.project.ID)+","+valid+granting(views...))
	require("exclusions elsewhere", 400, "VALIDATION_FAILED", ofPlace("list", s.list.ID)+`,"exclusions":[{`+ofPlace("project", s.project.ID)+`},{`+ofPlace("project", other.project.ID)+`},{}],`+valid+granting(views...), "exclusions.0", "exclusions.1", "exclusions.2")
	require("an unknown time zone", 400, "VALIDATION_FAILED", strings.Replace(valid, `"actions"`, `"timeZone":"Mars/Base","actions"`, 1)+granting(views...), "timeZone")
	s.requireRules(t, s.owner, "")

	item := s.newItem(t, s.list.ID, "Untouched", "")
	apiHTTP(t, s.base, "POST", s.path("work-items/"+item.ID+"/automation-preview"), `{"event":{"kind":"field.changed"}}`, s.owner, 400, "VALIDATION_FAILED")
	apiHTTP(t, s.base, "POST", s.path("work-items/"+strangerID+"/automation-preview"), `{"event":`+onCreation+`}`, s.owner, 404, "NOT_FOUND")
	s.tryOut(t, s.owner, 400, "VALIDATION_FAILED", granting(remarking()...), `"filter":`+condition("assignees", "is_any_of", me))
}

// testRuleDelegation has a designer who holds less than the rules of the owner.
func testRuleDelegation(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-limits", "LIMIT")
	stage := s.field(t, "stage", "Stage", "text", "")
	held := append(all("folder.view", "automation.manage", "comment.create"), grant("view", "ALL", ""), grant("view_field", "ALL", "priority"))
	designerID, designer := s.member(t, "rules-limits-designer", s.role(t, "Designer", held...))
	own, _ := s.rule(t, designer, "Own", acting(onChange("priority"), "", remark)+","+granting(remarking(grant("view_field", "ALL", "priority"))...), 201, "")

	// An action, a grant and a field beyond what the designer holds.
	assign := acting(onCreation, "", `{"kind":"assign","userIds":["`+designerID+`"]}`)
	s.rule(t, designer, "More", assign+","+granting(append(all("work_item.view"), grant("edit_field", "ALL", "assignees"), grant("view_field", "ALL", "primary_assignee"))...), 403, "DELEGATION_EXCEEDED")
	s.rule(t, designer, "More", acting(onCreation, "", remark)+","+granting(remarking(grant("view_field", "ALL", ""))...), 403, "DELEGATION_EXCEEDED")
	for _, field := range []string{stage.Key, "labels"} {
		_, b := s.rule(t, designer, "More", acting(onCreation, condition(field, "is_empty"), remark)+","+granting(remarking(grant("view_field", "ALL", field))...), 400, "VALIDATION_FAILED")
		if !strings.Contains(string(b), `"definition.filter.condition.field"`) {
			t.Errorf("the hidden field %s is refused as %s, want its position", field, b)
		}
	}

	// The designer cannot use what a rule of the owner holds, but can take it away.
	rich := s.newRule(t, "Rich", `"enabled":true`, assign, granting(append(all("work_item.view"), grant("edit_field", "ALL", "assignees"), grant("view_field", "ALL", "primary_assignee"))...))
	for name, change := range map[string]string{
		"other actions": acting(onCreation, "", `{"kind":"assign","userIds":["`+s.w.OwnerID+`"]}`),
		"another event": acting(onChange("priority"), "", `{"kind":"assign","userIds":["`+designerID+`"]}`) + "," + granting(append(rich.Grants, grant("view_field", "ALL", "priority"))...),
		"a new grant":   granting(append(rich.Grants, grant("edit_field", "ALL", "title"))...),
	} {
		if _, b := s.editRule(t, designer, rich, change, 403, "DELEGATION_EXCEEDED"); strings.Contains(string(b), "Rich") {
			t.Errorf("%s is refused as %s", name, b)
		}
	}
	if got := s.readRule(t, s.owner, rich.ID, 200, ""); !reflect.DeepEqual(got, rich) {
		t.Errorf("the rule is %+v, want %+v as before", got, rich)
	}
	// Turning it off takes no right to its grants, but turning it on again does.
	rich, _ = s.editRule(t, designer, rich, `"enabled":false`, 200, "")
	s.editRule(t, designer, rich, `"enabled":true`, 403, "DELEGATION_EXCEEDED")
	if got := s.readRule(t, s.owner, rich.ID, 200, ""); !reflect.DeepEqual(got, rich) {
		t.Errorf("the rule is %+v, want %+v as before", got, rich)
	}
	rich, _ = s.editRule(t, s.owner, rich, `"enabled":true`, 200, "")
	own, _ = s.editRule(t, designer, own, `"enabled":true`, 200, "")
	// The same definition is no change of it, and what a grant narrows is not new.
	rich, _ = s.editRule(t, designer, rich, `"name":"Poor","enabled":false,`+assign, 200, "")
	rich, _ = s.editRule(t, designer, rich, granting(all("work_item.view")...), 200, "")
	s.editRule(t, designer, rich, acting(onCreation, "", remark)+","+granting(remarking()...), 200, "")

	// A grant has to be held wherever the rule reaches, also in a project with other roles.
	narrow, _ := s.team.project(t, s.owner, "NARROW", "", 201, "")
	s.assign(t, narrow.ID, designerID, s.role(t, "Watcher", append(all("folder.view", "automation.manage"), grant("view", "ALL", ""))...))
	s.rule(t, designer, "Wide", acting(onCreation, "", remark)+","+granting(remarking()...), 403, "DELEGATION_EXCEEDED")
	s.rule(t, designer, "Local", ofPlace("project", s.project.ID)+","+acting(onCreation, "", remark)+","+granting(remarking()...), 201, "")
	s.editRule(t, designer, own, `"name":"Still mine"`, 200, "")
}

func testRuleAuthority(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-rights", "RIGHTS")
	r := s.remarkingRule(t, "Policy", "")
	item := s.newItem(t, s.list.ID, "Item", "")
	_, member := s.member(t, "rules-rights-member", s.roles(t)["Member"])
	_, viewer := s.member(t, "rules-rights-viewer", s.role(t, "Viewer", all("folder.view", "work_item.view", "automation.view")...))
	localID, local := s.member(t, "rules-rights-local")
	s.assign(t, s.project.ID, localID, s.role(t, "Lead", all("folder.view", "work_item.view", "comment.create", "automation.manage")...))
	members := acting(onCreation, "", remark) + "," + granting(remarking()...)
	call := func(token string, status int, code string, reads bool) {
		t.Helper()
		if !reads {
			apiHTTP(t, s.base, "GET", s.path("automation-rules"), "", token, status, code)
			apiHTTP(t, s.base, "GET", s.path("automation-rules/"+r.ID+"/matches"), "", token, status, code)
			s.readRule(t, token, r.ID, status, code)
		}
		s.rule(t, token, "Refused", members, status, code)
		s.editRule(t, token, r, `"name":"Refused"`, status, code)
		s.tryOut(t, token, status, code, granting(remarking()...))
		apiHTTP(t, s.base, "DELETE", s.path("automation-rules/"+r.ID), "", token, status, code)
	}
	call(member, 403, "AUTH_FORBIDDEN", false)
	call(viewer, 403, "AUTH_FORBIDDEN", true)
	call(local, 403, "AUTH_FORBIDDEN", false)
	a.create(t, "rules-rights-stranger")
	call(a.signIn(t, "rules-rights-stranger").AccessToken, 404, "NOT_FOUND", false)
	apiHTTP(t, s.base, "GET", s.path("automation-rules?listId="+s.list.ID), "", member, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "POST", s.path("work-items/"+item.ID+"/automation-preview"), `{"event":`+onCreation+`}`, member, 403, "AUTH_FORBIDDEN")
	if got := s.readRule(t, viewer, r.ID, 200, ""); got.CanEdit || got.Name != "Policy" {
		t.Errorf("the viewer reads %+v, want the rule without a right to change it", got)
	}
	s.requireForeseen(t, viewer, item.ID, onCreation, "Policy: matched")

	// The lead of a project keeps rules there and finds the one from above without its details.
	s.rule(t, local, "Local", ofPlace("project", s.project.ID)+`,"enabled":true,`+members, 201, "")
	s.requireRules(t, local, "projectId="+s.project.ID, "hidden of workspace rules-rights", "Local of project RIGHTS")
	s.requireForeseen(t, local, item.ID, onCreation, "hidden: withheld", "Local: matched")
	// A rule names statuses, so who manages one may read the workflows.
	apiHTTP(t, s.base, "GET", s.path("workflows"), "", local, 200, "")
	apiHTTP(t, s.base, "GET", s.path("workflows"), "", viewer, 403, "AUTH_FORBIDDEN")
	if got := s.readRule(t, s.owner, r.ID, 200, ""); !reflect.DeepEqual(got, r) {
		t.Errorf("the rule is %+v, want %+v as before", got, r)
	}
}

// testHiddenRuleFields has a viewer who learns nothing about a field that is hidden from them.
func testHiddenRuleFields(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-hidden", "HIDE")
	high, low := s.choices(t, priorityCatalog)[1].ID, s.choices(t, priorityCatalog)[3].ID
	urgent, calm := s.newItem(t, s.list.ID, "Urgent", `"priorityId":"`+high+`"`), s.newItem(t, s.list.ID, "Calm", `"priorityId":"`+low+`"`)
	views := granting(remarking(grant("view_field", "ALL", "priority"))...)
	r := s.newRule(t, "About priority", `"enabled":true`, acting(onCreation, condition("priority", "is_none_of", word(high)), remark), views)
	s.newRule(t, "On priority", `"enabled":true`, acting(onChange("priority"), "", remark), views)
	basics := all("folder.view", "work_item.view", "automation.view")
	_, blind := s.member(t, "rules-hidden-blind", s.role(t, "Blind", basics...))
	got := s.readRule(t, blind, r.ID, 200, "")
	if !slices.Equal(got.Withheld, []string{"definition.filter"}) || strings.Contains(string(got.Definition), high) || !strings.Contains(string(got.Definition), "Ready") || len(got.Problems) != 0 {
		t.Errorf("the viewer reads %+v with %s, want the rule without its filter", got, got.Definition)
	}
	found := s.matchesOf(t, blind, r.ID)
	if !slices.Equal(found.Withheld, []string{"definition.filter"}) {
		t.Errorf("the viewer finds %+v, want nothing but a withheld filter", found)
	}
	found.require(t)
	for _, i := range []workItem{urgent, calm} {
		s.requireForeseen(t, blind, i.ID, onCreation, "About priority: withheld", "On priority: withheld")
	}

	// Who views the field on their own work items alone learns nothing about the others.
	ownID, own := s.member(t, "rules-hidden-own", s.role(t, "Partly", append(basics, grant("view_field", "ASSIGNED_TO_ME", "priority"))...))
	s.newItem(t, s.list.ID, "Theirs", `"priorityId":"`+low+`",`+assignment("", ownID))
	s.matchesOf(t, s.owner, r.ID).require(t, "Theirs", "Calm")
	s.matchesOf(t, own, r.ID).require(t, "Theirs")
	for _, i := range []workItem{urgent, calm} {
		s.requireForeseen(t, own, i.ID, onCreation, "About priority: withheld", "On priority: other_event")
	}
}

func testBrokenRules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-broken", "BROKEN")
	stage := s.field(t, "stage", "Stage", "text", "")
	item := s.newItem(t, s.list.ID, "Item", "")
	r := s.newRule(t, "About stages", `"enabled":true`, acting(onCreation, condition("stage", "is_empty"), remark), granting(remarking(grant("view_field", "ALL", "stage"))...))
	s.requireForeseen(t, s.owner, item.ID, onCreation, "About stages: matched")
	s.undefine(t, s.owner, stage.ID, 204, "")
	broken := s.readRule(t, s.owner, r.ID, 200, "")
	if !slices.Equal(broken.Problems, []string{"definition.filter.condition.field"}) || !broken.Enabled || !broken.UpdatedAt.After(*r.UpdatedAt) {
		t.Errorf("the rule is %+v, want a problem with its field and a new revision", broken)
	}
	requireGrants(t, workspaceRole{Name: "About stages", Grants: broken.Grants}, remarking())
	s.requireForeseen(t, s.owner, item.ID, onCreation, "About stages: broken")
	s.editRule(t, s.owner, broken, acting(onCreation, "", remark), 200, "")
	s.requireForeseen(t, s.owner, item.ID, onCreation, "About stages: matched")
}

func testRuleImpact(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-impact", "IMPACT")
	next := s.delivery(t, "Next")
	private, _ := s.team.project(t, s.owner, "PRIVATE", selects(s.flow.ID)+`,"visibility":"private"`, 201, "")
	pending, ready := s.flow.status(t, "Pending"), s.flow.status(t, "Ready to Test")
	item := s.newItem(t, s.list.ID, "Item", "")
	entered := s.newRule(t, "Entered", `"enabled":true`, acting(entering(ready), "", remark), granting(remarking()...))
	s.newRule(t, "Filtered", ofPlace("project", private.ID), acting(onCreation, anyOf(condition("status", "is_any_of", word(ready))), remark), granting(remarking()...))
	s.newRule(t, "Another", ofPlace("list", s.list.ID), acting(entering(pending), "", remark), granting(remarking()...))
	type rules struct {
		AutomationRules       []struct{ ID, Name string }
		HiddenAutomationRules int
		ImpactRevision        string
	}
	foresee := func(token string) (rules, impact) {
		t.Helper()
		b, _ := apiHTTP(t, s.base, "POST", s.path("workflows/"+s.flow.ID+"/retirement-preview"), `{"statusIds":["`+ready+`"]}`, token, 200, "")
		return decoded[rules](t, b), s.found(t, b)
	}
	require := func(got rules, hidden int, want ...string) {
		t.Helper()
		names := []string{}
		for _, r := range got.AutomationRules {
			names = append(names, r.Name)
		}
		if got.AutomationRules == nil || !slices.Equal(names, append([]string{}, want...)) || got.HiddenAutomationRules != hidden {
			t.Errorf("the impact names %q and %d, want %q and %d", names, got.HiddenAutomationRules, want, hidden)
		}
	}
	whole, revision := foresee(s.owner)
	require(whole, 0, "Entered", "Filtered")
	if whole.AutomationRules[0].ID != entered.ID {
		t.Errorf("the impact names %+v, want the ID %s", whole.AutomationRules, entered.ID)
	}
	_, designer := s.member(t, "rules-impact-designer", s.role(t, "Designer", all("workflow.manage", "folder.view", "automation.view")...))
	partly, _ := foresee(designer)
	require(partly, 1, "Entered")
	_, lead := s.member(t, "rules-impact-lead", s.role(t, "Lead", all("workflow.manage", "folder.view")...))
	none, _ := foresee(lead)
	require(none, 2)

	// Another workflow for one project leaves the rules elsewhere alone.
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+private.ID+"/workflow-impact?workflowId="+next.ID), "", s.owner, 200, "")
	require(decoded[rules](t, b), 0, "Entered", "Filtered")
	b, _ = apiHTTP(t, s.base, "GET", s.path("lists/"+s.list.ID+"/workflow-impact?workflowId="+next.ID), "", s.owner, 200, "")
	require(decoded[rules](t, b), 0, "Another", "Entered")

	// A new rule counts for the revision, and a retired status breaks its rules.
	s.newRule(t, "Late", acting(entering(ready), "", remark), granting(remarking()...))
	s.retire(t, s.owner, s.flow, revision.ImpactRevision, []string{replacing(ready, pending)}, 409, "IMPACT_CHANGED")
	late, _ := foresee(s.owner)
	require(late, 0, "Entered", "Filtered", "Late")
	s.retire(t, s.owner, s.flow, late.ImpactRevision, []string{replacing(ready, pending)}, 200, "")
	if got := s.readRule(t, s.owner, entered.ID, 200, ""); !slices.Equal(got.Problems, []string{"definition.trigger.toStatusId"}) || !got.Enabled {
		t.Errorf("the rule is %+v, want a problem with its status", got)
	}
	s.requireForeseen(t, s.owner, item.ID, entering(pending), "Entered: broken", "Late: disabled", "Another: disabled")
}

func testArchivedRules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-archived", "OLD")
	r := s.remarkingRule(t, "Old", ofPlace("list", s.list.ID))
	apiHTTP(t, s.base, "POST", s.path("projects/"+s.project.ID+"/archive"), `{"updatedAt":"`+written(s.project.UpdatedAt)+`"}`, s.owner, 200, "")
	s.rule(t, s.owner, "New", ofPlace("project", s.project.ID)+","+acting(onCreation, "", remark)+","+granting(remarking()...), 409, "PROJECT_ARCHIVED")
	s.editRule(t, s.owner, r, `"enabled":false`, 409, "PROJECT_ARCHIVED")
	apiHTTP(t, s.base, "DELETE", s.path("automation-rules/"+r.ID), "", s.owner, 409, "PROJECT_ARCHIVED")
	everywhere := s.remarkingRule(t, "Everywhere", "")
	s.exclude(t, s.owner, "PUT", everywhere.ID, ofPlace("project", s.project.ID), 409, "PROJECT_ARCHIVED")
	if got := s.readRule(t, s.owner, r.ID, 200, ""); !reflect.DeepEqual(got, r) {
		t.Errorf("the rule is %+v, want %+v as before", got, r)
	}
}

func testRuleLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-many", "MANY")
	for n := range 100 {
		s.remarkingRule(t, fmt.Sprintf("Rule %d", n), ofPlace("list", s.list.ID))
	}
	_, b := s.rule(t, s.owner, "One more", ofPlace("list", s.list.ID)+","+acting(onCreation, "", remark)+","+granting(remarking()...), 400, "VALIDATION_FAILED")
	if !strings.Contains(string(b), `"name"`) {
		t.Errorf("refused as %s, want name", b)
	}
	s.remarkingRule(t, "Beside", ofPlace("project", s.project.ID))
}

func testAuditedRules(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "rules-audit", "AUDIT")
	_, member := s.member(t, "rules-audit-member", s.roles(t)["Member"])
	seen := a.audited(t)
	r := s.newRule(t, "Policy", ofPlace("project", s.project.ID), acting(onCreation, "", remark), granting(all("comment.create", "work_item.view")...))
	s.rule(t, member, "Refused", acting(onCreation, "", remark)+","+granting(all("work_item.view")...), 403, "AUTH_FORBIDDEN")
	s.exclude(t, s.owner, "PUT", r.ID, ofPlace("list", s.list.ID), 200, "")
	s.exclude(t, s.owner, "DELETE", r.ID, ofPlace("list", s.list.ID), 200, "")
	r = s.readRule(t, s.owner, r.ID, 200, "")
	s.editRule(t, s.owner, r, `"enabled":true`, 200, "")
	apiHTTP(t, s.base, "DELETE", s.path("automation-rules/"+r.ID), "", s.owner, 204, "")
	requireAudit(t, a, seen, "automation_rule.create",
		"success "+s.w.ID+` {"name": "Policy", "grants": ["comment.create ALL", "work_item.view ALL"], "enabled": false, "rule_id": "`+r.ID+`", "project_id": "`+s.project.ID+`"}`,
		"failure AUTH_FORBIDDEN "+s.w.ID+` {"name": "Refused", "grants": ["work_item.view ALL"], "enabled": false}`)
	requireAudit(t, a, seen, "automation_rule.exclude", "success "+s.w.ID+` {"list_id": "`+s.list.ID+`", "rule_id": "`+r.ID+`"}`)
	requireAudit(t, a, seen, "automation_rule.include", "success "+s.w.ID+` {"list_id": "`+s.list.ID+`", "rule_id": "`+r.ID+`"}`)
	requireAudit(t, a, seen, "automation_rule.update", "success "+s.w.ID+` {"enabled": true, "rule_id": "`+r.ID+`"}`)
	requireAudit(t, a, seen, "automation_rule.delete", "success "+s.w.ID+` {"name": "Policy", "rule_id": "`+r.ID+`"}`)
}
