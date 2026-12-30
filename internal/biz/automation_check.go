package biz

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The parts of a rule that can be refused, by their names in the API.
const (
	RuleTriggerPart QueryPart = "definition.trigger"
	RuleFilterPart  QueryPart = "definition.filter"
	RuleActionsPart QueryPart = "definition.actions"
	GrantsPart      QueryPart = "grants"
	ExclusionsPart  QueryPart = "exclusions"
)

// automationPermissions are those that a rule can hold. They are what its actions, its filter
// and its trigger need, so no rule can administer anything.
var automationPermissions = []string{ViewWorkItem, ViewWorkItemField, EditWorkItemField, CreateComment}

// untriggeringFields change with something else or never, so no rule can wait for them.
var untriggeringFields = []string{StatusItemField, StatusEffectField, ProjectField, ListField, "created_by", "created_at", "updated_at"}

// requireAutomationGrants returns UnknownGrant unless a rule can hold each of grants. A narrow
// condition never holds for an automation identity.
func requireAutomationGrants(catalog WorkspaceCatalog, grants []Grant) error {
	for _, g := range grants {
		_, known := catalog.permission(g)
		if !known || g.Condition != ConditionAll || !slices.Contains(automationPermissions, g.Permission) {
			return UnknownGrant{g}
		}
	}
	return nil
}

// eachCondition calls visit with every condition of e, which can be nil, and its path as
// QueryProblem.Path writes it.
func (e *WorkItemExpression) eachCondition(path string, visit func(c WorkItemCondition, path string)) {
	if e == nil {
		return
	}
	if e.Condition != nil {
		visit(*e.Condition, below(path, "condition"))
	}
	for i := range e.All {
		e.All[i].eachCondition(below(path, "all", strconv.Itoa(i)), visit)
	}
	for i := range e.Any {
		e.Any[i].eachCondition(below(path, "any", strconv.Itoa(i)), visit)
	}
}

// referenceKinds are the kinds of things that the standard fields hold, where that is not the
// key of the field.
var referenceKinds = map[string]ReferenceKind{AssigneesField: PersonReference, PrimaryField: PersonReference, "created_by": PersonReference, ParentField: ItemReferenceKind}

// refers returns what the values of f are IDs of. known is false for values that are none, and
// for the options of a custom field, which the field itself knows.
func (f QueryField) refers() (kind ReferenceKind, known bool) {
	switch {
	case f.Kind == QueriedPerson:
		return PersonReference, true
	case f.Kind != QueriedChoice || f.words != nil:
		return "", false
	case f.Custom != nil:
		return ItemReferenceKind, f.Custom.Type == WorkItemsField
	}
	if kind, named := referenceKinds[f.Key]; named {
		return kind, true
	}
	return ReferenceKind(f.Key), true
}

// references returns the IDs in the definition, whatever they belong to.
func (d RuleDefinition) references() []string {
	var ids []string
	add := func(text string) {
		if id, valid := canonicalID(text); valid {
			ids = append(ids, id)
		}
	}
	add(d.Trigger.FromStatusID)
	add(d.Trigger.ToStatusID)
	d.Filter.eachCondition("", func(c WorkItemCondition, _ string) {
		for _, o := range c.Operands {
			if o.Text != nil {
				add(*o.Text)
			}
		}
	})
	for _, a := range d.Actions {
		ids = append(ids, a.UserIDs...)
	}
	return ids
}

// ruleChecker finds what is wrong with rules, for somebody or for nobody in particular.
type ruleChecker struct {
	// fields are those that a rule can name, by key.
	fields map[string]QueryField
	// known are the references that exist, with their scopes.
	known map[RuleReference]string
	// reaches reports whether a rule can name what is in the scope.
	reaches func(scopeID string) bool
}

func (c ruleChecker) refers(kind ReferenceKind, id string) bool {
	scopeID, found := c.known[RuleReference{kind, strings.ToLower(id)}]
	return found && c.reaches(scopeID)
}

// filterProblems returns everything that is wrong with the filter of a rule with these grants.
// part is the member of the request that holds it.
func (c ruleChecker) filterProblems(part QueryPart, filter *WorkItemExpression, grants grantSet) RefusedQuery {
	if filter == nil {
		return nil
	}
	// Whether a filter is valid depends neither on the time zone nor on the week.
	_, problems := queryViewer{fields: c.fields, now: time.Now().UTC()}.resolve(*filter)
	for i := range problems {
		problems[i].Part = part
	}
	filter.eachCondition("", func(condition WorkItemCondition, path string) {
		field, known := c.fields[condition.Field]
		if !known {
			return // It is a problem already.
		}
		if !field.open && !grants.covers(Grant{ViewWorkItemField, ConditionAll, field.Key}) {
			problems = append(problems, QueryProblem{part, below(path, "field"), MissingGrant})
		}
		kind, refers := field.refers()
		for i, o := range condition.Operands {
			at := below(path, "operands", strconv.Itoa(i))
			if o.Me {
				problems = append(problems, QueryProblem{part, at, PersonalOperand})
			} else if _, valid := canonicalID(textOf(o.Text)); refers && valid && !c.refers(kind, *o.Text) {
				problems = append(problems, QueryProblem{part, at, UnknownReference})
			}
		}
	})
	return problems
}

func textOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func (c ruleChecker) triggerProblems(t RuleTrigger, grants grantSet) RefusedQuery {
	refuse := func(member string, failure Failure) RefusedQuery {
		return RefusedQuery{{RuleTriggerPart, member, failure}}
	}
	named := map[TriggerKind]bool{
		OnWebhook:       t.ToStatusID == "" && t.FromStatusID == "" && t.Field == "",
		OnItemCreated:   t.ToStatusID == "" && t.FromStatusID == "" && t.Field == "",
		OnStatusEntered: t.ToStatusID != "" && t.ToStatusID != t.FromStatusID && t.Field == "",
		OnFieldChanged:  t.Field != "" && t.ToStatusID == "" && t.FromStatusID == "",
	}
	if !named[t.Kind] {
		return refuse("", MalformedTrigger)
	}
	switch t.Kind {
	case OnStatusEntered:
		var problems RefusedQuery
		if !c.refers(ReferenceKind(StatusItemField), t.ToStatusID) {
			problems = refuse("toStatusId", UnknownReference)
		}
		if t.FromStatusID != "" && !c.refers(ReferenceKind(StatusItemField), t.FromStatusID) {
			problems = append(problems, refuse("fromStatusId", UnknownReference)...)
		}
		return problems
	case OnFieldChanged:
		field, known := c.fields[t.Field]
		switch {
		case !known:
			return refuse("field", UnknownQueryField)
		case slices.Contains(untriggeringFields, t.Field):
			return refuse("field", UntriggeringField)
		case !field.open && !grants.covers(Grant{ViewWorkItemField, ConditionAll, t.Field}):
			return refuse("field", MissingGrant)
		}
	}
	return nil
}

func (c ruleChecker) actionProblems(actions []RuleAction, grants grantSet) RefusedQuery {
	var problems RefusedQuery
	for i, a := range actions {
		at := strconv.Itoa(i)
		if !a.complete() {
			problems = append(problems, QueryProblem{RuleActionsPart, at, MalformedAction})
			continue
		}
		if slices.ContainsFunc(a.needs(), func(g Grant) bool { return !grants.covers(g) }) {
			problems = append(problems, QueryProblem{RuleActionsPart, at, MissingGrant})
		}
		for j, id := range a.UserIDs {
			if !c.refers(PersonReference, id) {
				problems = append(problems, QueryProblem{RuleActionsPart, below(at, "userIds", strconv.Itoa(j)), UnknownReference})
			}
		}
	}
	return problems
}

// problems returns everything that is wrong with the rule. It must not run while there is any.
func (c ruleChecker) problems(r AutomationRule) RefusedQuery {
	grants := newGrantSet(r.Grants)
	problems := c.triggerProblems(r.Definition.Trigger, grants)
	problems = append(problems, c.filterProblems(RuleFilterPart, r.Definition.Filter, grants)...)
	problems = append(problems, c.actionProblems(r.Definition.Actions, grants)...)
	return append(problems, viewProblems(grants)...)
}

// viewProblems is about the grant without which a rule finds no work item.
func viewProblems(grants grantSet) RefusedQuery {
	if grants.covers(Grant{ViewWorkItem, ConditionAll, ""}) {
		return nil
	}
	return RefusedQuery{{GrantsPart, "", MissingGrant}}
}

// readRuleCheckers returns one checker that knows everything in the workspace, for what became of stored rules,
// and one for what the user may name. ids are those that the rules name.
func readRuleCheckers(ctx context.Context, r ruleReader, state AccessState, userID string, ids []string) (whole, personal ruleChecker, err error) {
	custom, err := r.CustomFields(ctx, state.WorkspaceID)
	if err != nil {
		return ruleChecker{}, ruleChecker{}, err
	}
	known, err := r.RuleReferences(ctx, state.WorkspaceID, canonicalIDs(ids))
	if err != nil {
		return ruleChecker{}, ruleChecker{}, err
	}
	whole = ruleChecker{fields: allQueryFields(custom), known: known, reaches: func(scopeID string) bool {
		_, there := state.Scopes[scopeID]
		return there
	}}
	personal = ruleChecker{fields: usableFields(state, userID, custom), known: known, reaches: func(scopeID string) bool {
		return scopeID == state.WorkspaceID || state.Decide(userID, scopeID).Reaches()
	}}
	return whole, personal, nil
}

// requireHeld returns DelegationExceeded unless had or what the user holds covers each of
// grants, at the place and in every scope below it that a rule there reaches. s has to hold
// every scope, also those in the Trash, because they can return.
func (s AccessState) requireHeld(userID string, place RulePlace, grants, had []Grant) error {
	for id := range s.Scopes {
		reached := id == place.ScopeID
		if place.Kind != ListPlace {
			reached = slices.Contains(s.inherited(RulePlace{Kind: FolderPlace, ScopeID: id}), place.ScopeID)
		}
		if !reached {
			continue
		}
		own := rolesGrant(s.assigned(userID, s.decidingScope(userID, id).ID))
		if err := requireCovered(newGrantSet(grants), newGrantSet(had), own); err != nil {
			return err
		}
	}
	return nil
}
