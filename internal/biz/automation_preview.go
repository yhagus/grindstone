package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// actor returns who carries out the actions of a stored rule. What it may do is read at each
// check, so a grant that somebody took away ends at once.
func (r AutomationRule) actor() Actor {
	return Actor{UserID: r.IdentityID, Identity: AutomationIdentity}
}

// drafted returns who would carry out the actions of a rule that nobody stored.
func (r AutomationRule) drafted() (Actor, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return Actor{}, err
	}
	authority := &AutomationAuthority{ScopeID: r.Place.ScopeID, Grants: r.Grants}
	if r.Place.Kind == ListPlace {
		authority.ListID = r.Place.ID
	}
	return Actor{UserID: id.String(), Identity: AutomationIdentity, Draft: authority}, nil
}

// query returns the query for the work items that the place and the filter of r choose at the
// moment now. r has no problems.
func (r AutomationRule) query(fields map[string]QueryField, now time.Time) (ResolvedQuery, error) {
	q := ResolvedQuery{WorkItemFilter: r.Place.filter()}
	if r.Definition.Filter == nil {
		return q, nil
	}
	zone, err := time.LoadLocation(r.Definition.TimeZone)
	if err != nil {
		return ResolvedQuery{}, err
	}
	resolved, problems := queryViewer{fields: fields, now: now.In(zone), firstWeekday: time.Monday}.resolve(*r.Definition.Filter)
	if len(problems) > 0 {
		return ResolvedQuery{}, problems
	}
	q.Expression = &resolved
	return q, nil
}

// chooses reports whether the filter of r, which has no problems, chooses the work item with id
// for each of actors at the moment now. An archived one is never chosen. A runner of rules asks
// this for the actor of the rule alone.
func (r AutomationRule) chooses(ctx context.Context, reader ruleItemReader, fields map[string]QueryField, now time.Time, id string, actors ...Actor) (bool, error) {
	q, err := r.query(fields, now)
	if err != nil {
		return false, err
	}
	q.ItemIDs = []string{id}
	_, total, err := reader.ItemsMatchingForAll(ctx, actors, r.WorkspaceID, q, r.Exclusions)
	return total > 0, err
}

// RuleDraft is what decides which work items a rule finds.
type RuleDraft struct {
	Place      ViewPlace
	Filter     *WorkItemExpression
	TimeZone   string
	Grants     []Grant
	Exclusions []ViewPlace
}

// RuleMatches are the work items that a rule finds now.
type RuleMatches struct {
	// Items are the newest ones, and Total counts all.
	Items []ItemReference
	Total int
	// Withheld and Problems are those of the ReachedRule. While its filter is Withheld or it has
	// any problem there are no items.
	Withheld []QueryPart
	Problems RefusedQuery
}

// PreviewDraft returns the first limit of the work items that a rule like the draft would find.
// It needs ManageAutomations at the place. Only those count that the actor may view as well,
// with every field of the filter. It changes nothing and records nothing. It returns
// AmbiguousPlace, UnknownTimeZone, UnknownGrant, and a RefusedQuery with everything that is
// wrong.
func (uc AutomationUsecase) PreviewDraft(ctx context.Context, actor Actor, workspaceID string, d RuleDraft, limit int) (found RuleMatches, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		place, project, err := readRulePlace(ctx, r, workspace.ID, d.Place)
		if err != nil {
			return err
		}
		if err := requireAtPlace(state, actor.UserID, place, ManageAutomations); err != nil {
			return err
		}
		if d.TimeZone == "" {
			d.TimeZone = project.TimeZone
		}
		if err := requireTimeZone(d.TimeZone); err != nil {
			return err
		}
		if err := requireAutomationGrants(uc.Catalog, d.Grants); err != nil {
			return err
		}
		rule := AutomationRule{WorkspaceID: workspace.ID, Place: place, Grants: d.Grants, Definition: RuleDefinition{Filter: d.Filter, TimeZone: d.TimeZone}}
		var problems RefusedQuery
		if rule.Exclusions, problems, err = readExclusions(ctx, r, state, place, d.Exclusions); err != nil {
			return err
		}
		_, personal, err := readRuleCheckers(ctx, r, state, actor.UserID, rule.Definition.references())
		if err != nil {
			return err
		}
		grants := newGrantSet(d.Grants)
		problems = append(problems, personal.filterProblems(FilterPart, d.Filter, grants)...)
		if problems = append(problems, viewProblems(grants)...); len(problems) > 0 {
			return problems
		}
		automation, err := rule.drafted()
		if err != nil {
			return err
		}
		found, err = matchesOf(ctx, r, rule, personal.fields, limit, actor, automation)
		return err
	})
	if err != nil {
		return RuleMatches{}, err
	}
	return found, nil
}

// PreviewRule is PreviewDraft for the rule with id, whether it is enabled or not. It needs what
// Rule does.
func (uc AutomationUsecase) PreviewRule(ctx context.Context, actor Actor, workspaceID, id string, limit int) (found RuleMatches, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		rule, err := findRule(ctx, r, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := requireAtPlace(state, actor.UserID, rule.Place, ViewAutomations, ManageAutomations); err != nil {
			return err
		}
		v, err := newRuleViewer(ctx, r, state, actor.UserID, workspace, rule)
		if err != nil {
			return err
		}
		reached := v.reached(rule, nil)
		found.Withheld, found.Problems = reached.Withheld, reached.Problems
		if len(v.whole.problems(rule)) > 0 || slices.Contains(found.Withheld, RuleFilterPart) {
			return nil
		}
		matches, err := matchesOf(ctx, r, rule, v.personal.fields, limit, actor, rule.actor())
		found.Items, found.Total = matches.Items, matches.Total
		return err
	})
	if err != nil {
		return RuleMatches{}, err
	}
	return found, nil
}

func matchesOf(ctx context.Context, r ruleItemReader, rule AutomationRule, fields map[string]QueryField, limit int, actors ...Actor) (found RuleMatches, err error) {
	q, err := rule.query(fields, time.Now())
	if err != nil {
		return RuleMatches{}, err
	}
	q.Limit = limit
	found.Items, found.Total, err = r.ItemsMatchingForAll(ctx, actors, rule.WorkspaceID, q, rule.Exclusions)
	return found, err
}

// RuleOutcome says what a rule would do about an event.
type RuleOutcome string

const (
	RuleMatched  RuleOutcome = "matched"
	RuleDisabled RuleOutcome = "disabled"
	RuleExcluded RuleOutcome = "excluded"
	// RuleBroken has a problem, and does nothing until somebody repairs it.
	RuleBroken RuleOutcome = "broken"
	// RuleOtherEvent waits for something else.
	RuleOtherEvent RuleOutcome = "other_event"
	// RuleConditionsNotMet has a filter that leaves the work item out, or no right to view it.
	RuleConditionsNotMet RuleOutcome = "conditions_not_met"
	// RuleOutcomeWithheld depends on something that the viewer may not see.
	RuleOutcomeWithheld RuleOutcome = "withheld"
)

// ForeseenRule is a rule with what it would do.
type ForeseenRule struct {
	ReachedRule
	Outcome RuleOutcome
}

// PreviewEvent returns every rule that applies where the work item is, in the order of Rules,
// with what it would do if e happened to the work item as it is now. It needs what Rules does
// at the list. An empty FromStatusID is the status of the work item. PreviewEvent changes
// nothing and records nothing. It returns NotFound for a work item that the actor may not view,
// and MalformedTrigger.
func (uc AutomationUsecase) PreviewEvent(ctx context.Context, actor Actor, workspaceID, itemID string, e RuleEvent) (found []ForeseenRule, err error) {
	e.FromStatusID, e.ToStatusID = strings.ToLower(e.FromStatusID), strings.ToLower(e.ToStatusID)
	if (e.Kind == OnStatusEntered) != (e.ToStatusID != "") || (e.Kind == OnFieldChanged) != (e.Field != "") || e.Kind != OnStatusEntered && e.FromStatusID != "" {
		return nil, MalformedTrigger
	}
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		item, err := r.WorkItem(ctx, workspace.ID, itemID)
		if err != nil {
			return err
		}
		decision := state.DecideOn(actor.UserID, item.resource())
		if !decision.Allows(ViewWorkItem) {
			return NotFound
		}
		if e.Kind == OnStatusEntered && e.FromStatusID == "" {
			e.FromStatusID = item.Status.ID
		}
		if !decision.viewsAutomations() {
			return Forbidden
		}
		place := RulePlace{Kind: ListPlace, ID: item.ListID, ScopeID: item.ScopeID}
		rules, reached, err := rulesReaching(ctx, r, state, actor.UserID, workspace, place)
		if err != nil {
			return err
		}
		custom, err := r.CustomFields(ctx, workspace.ID)
		if err != nil {
			return err
		}
		f := foresight{reader: r, actor: actor, item: item, decision: decision, event: e, fields: allQueryFields(custom), now: time.Now()}
		found = make([]ForeseenRule, len(reached))
		for i, shown := range reached {
			outcome, err := f.outcome(ctx, rules[i], shown)
			if err != nil {
				return err
			}
			found[i] = ForeseenRule{shown, outcome}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// foresight tells an actor what rules would do about one event.
type foresight struct {
	reader   ruleItemReader
	actor    Actor
	item     WorkItem
	decision Decision
	event    RuleEvent
	fields   map[string]QueryField
	now      time.Time
}

// outcome judges rule, which shown is for the actor. It tells nothing that they may not see: a
// filter about a field that is hidden on the work item gives the same answer whatever is there.
func (f foresight) outcome(ctx context.Context, rule AutomationRule, shown ReachedRule) (RuleOutcome, error) {
	switch {
	case !rule.Enabled:
		return RuleDisabled, nil
	case shown.Excluded:
		return RuleExcluded, nil
	case shown.Hidden || len(shown.Withheld) > 0:
		return RuleOutcomeWithheld, nil
	case len(shown.Problems) > 0:
		return RuleBroken, nil
	case !rule.Definition.Trigger.startedBy(f.event):
		return RuleOtherEvent, nil
	}
	if !f.decision.viewsFilter(rule.Definition.Filter, f.fields) {
		return RuleOutcomeWithheld, nil
	}
	chosen, err := rule.chooses(ctx, f.reader, f.fields, f.now, f.item.ID, rule.actor())
	if err != nil {
		return "", err
	}
	seen, err := rule.chooses(ctx, f.reader, f.fields, f.now, f.item.ID, f.actor)
	switch {
	case err != nil:
		return "", err
	case chosen != seen:
		// The filter refers to a work item that only one of them may view, or the rule may not
		// view this one.
		return f.disputed(rule), nil
	case chosen:
		return RuleMatched, nil
	default:
		return RuleConditionsNotMet, nil
	}
}

// viewsFilter reports whether d, which is about one work item, lets the user view every field there
// that the filter names. Otherwise the result of the filter would tell them about a hidden one.
func (d Decision) viewsFilter(filter *WorkItemExpression, fields map[string]QueryField) bool {
	views := true
	filter.eachCondition("", func(c WorkItemCondition, _ string) {
		views = views && (fields[c.Field].open || d.Permits(Action{Permission: ViewWorkItemField, Target: c.Field}))
	})
	return views
}

// disputed returns the outcome where the rule and the actor judge the filter differently.
func (f foresight) disputed(rule AutomationRule) RuleOutcome {
	refers := false
	rule.Definition.Filter.eachCondition("", func(c WorkItemCondition, _ string) {
		kind, known := f.fields[c.Field].refers()
		refers = refers || known && kind == ItemReferenceKind
	})
	if refers {
		return RuleOutcomeWithheld
	}
	return RuleConditionsNotMet
}
