package biz

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// AutomationUsecase shows and changes the automation rules of a workspace. A place is NotFound
// to whoever does not reach it. Whoever holds ViewAutomations or ManageAutomations there sees
// the rules that apply, also those from above, and ManageAutomations at the place of a rule
// lets them change it. Everybody else who reaches the place gets Forbidden. A change in a
// project that is set aside returns ProjectArchived.
//
// A rule acts with its own grants. So nobody can add a grant to one that they lack at its place
// or in a scope below, and nobody can tell a rule what to do that holds such a grant, turn it on or
// let it into a branch again. All of these return DelegationExceeded.
type AutomationUsecase struct {
	Repo    AutomationRepo
	Outbox  *Outbox
	Catalog WorkspaceCatalog
	Audit   *Auditor
}

// ReachedRule is a rule as one member finds it.
type ReachedRule struct {
	AutomationRule
	// Hidden is set for a rule from a place where the member may not see any. Only its ID and
	// its state count then, and its place if they reach that.
	Hidden bool
	// PlaceHidden is set when they do not reach the place.
	PlaceHidden bool
	// Excluded is set when the rule leaves out the place that the member asked about.
	Excluded bool
	// Withheld are the parts of the definition that name something the member may not view.
	// They are missing there.
	Withheld []QueryPart
	// HiddenExclusions counts the exclusions that the member does not reach. They are missing
	// in Exclusions.
	HiddenExclusions int
	// Problems are why the rule does nothing, without those in a part that is Withheld.
	Problems RefusedQuery
	// Editable is set when the member may change the rule.
	Editable bool
}

// ruleViewer shows rules to one member.
type ruleViewer struct {
	userID          string
	workspace       Workspace
	state           AccessState
	whole, personal ruleChecker
}

// newRuleViewer returns a viewer for rules, which are all that it will show. state holds what
// the actor has in the whole workspace.
func newRuleViewer(ctx context.Context, r ruleReader, state AccessState, userID string, workspace Workspace, rules ...AutomationRule) (ruleViewer, error) {
	var ids []string
	for _, rule := range rules {
		ids = append(ids, rule.Definition.references()...)
	}
	v := ruleViewer{userID: userID, workspace: workspace, state: state}
	var err error
	v.whole, v.personal, err = readRuleCheckers(ctx, r, state, userID, ids)
	return v, err
}

func (v ruleViewer) reaches(p RulePlace) bool {
	return !p.Trashed && (p.Kind == WorkspacePlace || v.state.Decide(v.userID, p.ScopeID).Reaches())
}

// allows reports whether the member holds one of permissions at the place, which they reach.
func (v ruleViewer) allows(p RulePlace, permissions ...string) bool {
	return v.reaches(p) && slices.ContainsFunc(permissions, v.state.Decide(v.userID, p.ScopeID).Allows)
}

// opens reports whether the member may see the rule.
func (v ruleViewer) opens(r AutomationRule) bool {
	return v.allows(r.Place, ViewAutomations, ManageAutomations)
}

// viewsAutomations reports whether d lets the user see automation rules.
func (d Decision) viewsAutomations() bool {
	return d.Allows(ViewAutomations) || d.Allows(ManageAutomations)
}

// reached returns r as the member finds it at the place whose path is given.
func (v ruleViewer) reached(r AutomationRule, path []string) ReachedRule {
	found := ReachedRule{AutomationRule: r, Excluded: r.excludes(path), PlaceHidden: !v.reaches(r.Place)}
	if r.Place.Kind == WorkspacePlace {
		found.Place.Name = v.workspace.Name
	}
	if !v.opens(r) {
		found.Hidden = true
		found.AutomationRule = AutomationRule{ID: r.ID, WorkspaceID: r.WorkspaceID, Enabled: r.Enabled, Place: found.Place}
		if found.PlaceHidden {
			found.Place = RulePlace{Kind: r.Place.Kind}
		}
		return found
	}
	found.Editable = v.allows(r.Place, ManageAutomations)
	found.Exclusions = nil
	for _, e := range r.Exclusions {
		if v.reaches(e) {
			found.Exclusions = append(found.Exclusions, e)
		} else {
			found.HiddenExclusions++
		}
	}
	found.Problems = v.whole.problems(r)
	viewsAll := v.state.Decide(v.userID, r.Place.ScopeID).Permits(Action{Permission: ViewWorkItemField})
	for _, p := range v.personal.problems(r) {
		unseen := p.Failure == UnknownQueryField || p.Failure == UnknownReference
		// Nobody can tell who could view a field that is deleted now, except who views each.
		gone := slices.Contains(found.Problems, p) && (viewsAll || p.Failure != UnknownQueryField)
		if unseen && !gone && !slices.Contains(found.Withheld, p.Part) {
			found.Withheld = append(found.Withheld, p.Part)
		}
	}
	found.Problems = slices.DeleteFunc(found.Problems, func(p QueryProblem) bool { return slices.Contains(found.Withheld, p.Part) })
	for _, part := range found.Withheld {
		switch part {
		case RuleTriggerPart:
			found.Definition.Trigger = RuleTrigger{}
		case RuleFilterPart:
			found.Definition.Filter = nil
		case RuleActionsPart:
			found.Definition.Actions = nil
		}
	}
	return found
}

// readRulePlace returns the place with its project, the zero Project for the workspace. It
// returns AmbiguousPlace, and NotFound for a place that does not exist.
func readRulePlace(ctx context.Context, r ruleReader, workspaceID string, named ViewPlace) (RulePlace, Project, error) {
	named, err := named.canonical()
	if err != nil {
		return RulePlace{}, Project{}, err
	}
	place, projectID := RulePlace{Kind: WorkspacePlace, ID: workspaceID, ScopeID: workspaceID}, named.ProjectID
	if id := named.FolderID + named.ListID; id != "" {
		kind := FolderNode
		if named.ListID != "" {
			kind = ListNode
		}
		n, err := r.Node(ctx, workspaceID, kind, id)
		if err != nil {
			return RulePlace{}, Project{}, err
		}
		place, projectID = placeOfNode(n), n.ProjectID
	}
	if projectID == "" {
		return place, Project{}, nil
	}
	project, err := r.Project(ctx, workspaceID, projectID)
	if named.ProjectID != "" {
		place = RulePlace{Kind: ProjectPlace, ID: project.ID, Name: project.Name, ScopeID: project.ID}
	}
	return place, project, err
}

func placeOfNode(n Node) RulePlace {
	return RulePlace{Kind: PlaceKind(n.Kind), ID: n.ID, Name: n.Name, ScopeID: n.ScopeID()}
}

// named returns p as readRulePlace takes it.
func (p RulePlace) named() ViewPlace {
	switch p.Kind {
	case ProjectPlace:
		return ViewPlace{ProjectID: p.ID}
	case FolderPlace:
		return ViewPlace{FolderID: p.ID}
	case ListPlace:
		return ViewPlace{ListID: p.ID}
	default:
		return ViewPlace{}
	}
}

// read runs find on one snapshot with the workspace and what the actor holds there.
func (uc AutomationUsecase) read(ctx context.Context, actor Actor, workspaceID string, find func(r AutomationSnapshot, workspace Workspace, state AccessState) error) error {
	return uc.Repo.WithAutomationSnapshot(ctx, func(r AutomationSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		return find(r, workspace, state)
	})
}

// Rules returns the rules that apply in the place, from the workspace down and the oldest
// first. A rule from above does not reach into a private project or a restricted folder, and is
// missing there. It returns AmbiguousPlace.
func (uc AutomationUsecase) Rules(ctx context.Context, actor Actor, workspaceID string, named ViewPlace) (found []ReachedRule, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		place, _, err := readRulePlace(ctx, r, workspace.ID, named)
		if err != nil {
			return err
		}
		if err := requireAtPlace(state, actor.UserID, place, ViewAutomations, ManageAutomations); err != nil {
			return err
		}
		_, found, err = rulesReaching(ctx, r, state, actor.UserID, workspace, place)
		return err
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// requireAtPlace returns NotFound unless the user reaches the place, and Forbidden unless they
// hold one of permissions there.
func requireAtPlace(state AccessState, userID string, place RulePlace, permissions ...string) error {
	v := ruleViewer{userID: userID, state: state}
	switch {
	case !v.reaches(place):
		return NotFound
	case !v.allows(place, permissions...):
		return Forbidden
	default:
		return nil
	}
}

// rulesReaching returns the rules that apply in the place, and each of them as the user finds
// it.
func rulesReaching(ctx context.Context, r ruleReader, state AccessState, userID string, workspace Workspace, place RulePlace) ([]AutomationRule, []ReachedRule, error) {
	around := state.inherited(place)
	rules, err := r.AutomationRules(ctx, workspace.ID, RuleQuery{PlaceIDs: around})
	if err != nil {
		return nil, nil, err
	}
	// The path begins with the nearest place.
	slices.SortStableFunc(rules, func(a, b AutomationRule) int {
		return slices.Index(around, b.Place.ID) - slices.Index(around, a.Place.ID)
	})
	v, err := newRuleViewer(ctx, r, state, userID, workspace, rules...)
	if err != nil {
		return nil, nil, err
	}
	path := state.path(place)
	found := make([]ReachedRule, len(rules))
	for i, rule := range rules {
		found[i] = v.reached(rule, path)
	}
	return rules, found, nil
}

// findRule returns the rule with id, or NotFound.
func findRule(ctx context.Context, r automationReader, workspaceID, id string) (AutomationRule, error) {
	rules, err := r.AutomationRules(ctx, workspaceID, RuleQuery{IDs: []string{id}})
	if err != nil {
		return AutomationRule{}, err
	}
	if len(rules) == 0 {
		return AutomationRule{}, NotFound
	}
	return rules[0], nil
}

// Rule returns the rule with id.
func (uc AutomationUsecase) Rule(ctx context.Context, actor Actor, workspaceID, id string) (found ReachedRule, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		rule, err := findRule(ctx, r, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := requireAtPlace(state, actor.UserID, rule.Place, ViewAutomations, ManageAutomations); err != nil {
			return err
		}
		v, err := newRuleViewer(ctx, r, state, actor.UserID, workspace, rule)
		found = v.reached(rule, nil)
		return err
	})
	if err != nil {
		return ReachedRule{}, err
	}
	return found, nil
}

// NewRule describes a rule to create.
type NewRule struct {
	Place      ViewPlace
	Name       string
	Enabled    bool
	Definition RuleDefinition
	Grants     []Grant
	Exclusions []ViewPlace
}

// Create adds a rule with an identity of its own. Without a time zone it counts in that of its
// project, or in UTC for the workspace. Create returns AmbiguousPlace, UnknownTimeZone,
// UnknownGrant, UnstorableDefinition, a RefusedQuery with everything that is wrong,
// DelegationExceeded and ChoiceLimit.
func (uc AutomationUsecase) Create(ctx context.Context, actor Actor, workspaceID string, n NewRule) (_ ReachedRule, err error) {
	event := ruleEvent(AuditAutomationRuleCreate, workspaceID, map[string]any{"name": n.Name, "enabled": n.Enabled, "grants": grantDetails(n.Grants)})
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedRule
	err = uc.Repo.WithAutomationTransaction(ctx, func(w AutomationWriter) error {
		workspace, state, err := lockForRules(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		place, project, err := readRulePlace(ctx, w, workspace.ID, n.Place)
		if err != nil {
			return err
		}
		place.describe(event.Details)
		if err := requireAtPlace(state, actor.UserID, place, ManageAutomations); err != nil {
			return err
		}
		if err := project.requireActive(); err != nil {
			return err
		}
		rule := AutomationRule{WorkspaceID: workspace.ID, Name: n.Name, Place: place, Enabled: n.Enabled, Definition: n.Definition.canonical(), Grants: distinctGrants(n.Grants)}
		if rule.Definition.TimeZone == "" {
			rule.Definition.TimeZone = project.TimeZone
		}
		var misplaced RefusedQuery
		if rule.Exclusions, misplaced, err = readExclusions(ctx, w, state, place, n.Exclusions); err != nil {
			return err
		}
		if err := uc.requireDefinition(ctx, w, state, actor.UserID, rule, misplaced); err != nil {
			return err
		}
		if err := requireDelegated(ctx, w, actor, rule, place, nil); err != nil {
			return err
		}
		present, err := w.AutomationRules(ctx, workspace.ID, RuleQuery{PlaceIDs: []string{place.ID}})
		if err != nil {
			return err
		}
		if len(present) >= maxAutomationRules {
			return ChoiceLimit
		}
		if rule.ID, rule.IdentityID, err = newRuleIDs(); err != nil {
			return err
		}
		if err := w.InsertAutomationRule(ctx, rule); err != nil {
			return err
		}
		event.Details["rule_id"] = rule.ID
		saved, err = storedRule(ctx, w, state, actor.UserID, workspace, rule.ID, nil)
		return err
	})
	if err != nil {
		return ReachedRule{}, err
	}
	return saved, nil
}

func ruleEvent(action AuditAction, workspaceID string, details map[string]any) AuditEvent {
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
}

func newRuleIDs() (ruleID, identityID string, err error) {
	rule, err := uuid.NewV7()
	if err != nil {
		return "", "", err
	}
	identity, err := uuid.NewV7()
	return rule.String(), identity.String(), err
}

// lockForRules is LockForChange with what the actor holds in the whole workspace.
func lockForRules(ctx context.Context, w AutomationWriter, actor Actor, workspaceID string) (Workspace, AccessState, error) {
	workspace, err := LockForChange(ctx, w, actor, workspaceID)
	if err != nil {
		return Workspace{}, AccessState{}, err
	}
	state, err := w.ActorWorkspaceAccess(ctx, actor, workspace.ID)
	return workspace, state, err
}

// storedRule returns the rule with id as the user finds it at the place whose path is given.
func storedRule(ctx context.Context, w AutomationWriter, state AccessState, userID string, workspace Workspace, id string, path []string) (ReachedRule, error) {
	rule, err := findRule(ctx, w, workspace.ID, id)
	if err != nil {
		return ReachedRule{}, err
	}
	v, err := newRuleViewer(ctx, w, state, userID, workspace, rule)
	return v.reached(rule, path), err
}

// readExclusions returns the places, each once, with a problem for every one that does not
// exist or that is not below place.
func readExclusions(ctx context.Context, r ruleReader, state AccessState, place RulePlace, named []ViewPlace) (excluded []RulePlace, problems RefusedQuery, err error) {
	for i, n := range named {
		e, _, err := readRulePlace(ctx, r, state.WorkspaceID, n)
		switch {
		case errors.Is(err, NotFound):
			problems = append(problems, QueryProblem{ExclusionsPart, strconv.Itoa(i), UnknownReference})
		case errors.Is(err, AmbiguousPlace), err == nil && !state.isBelow(e, place):
			problems = append(problems, QueryProblem{ExclusionsPart, strconv.Itoa(i), MisplacedExclusion})
		case err != nil:
			return nil, nil, err
		case !slices.Contains(excluded, e):
			excluded = append(excluded, e)
		}
	}
	return excluded, problems, nil
}

// isBelow reports whether outer contains p and is not p itself.
func (s AccessState) isBelow(p, outer RulePlace) bool {
	return p.ID != outer.ID && slices.Contains(s.path(p), outer.ID)
}

// requireDefinition returns UnknownTimeZone, UnknownGrant, UnstorableDefinition or a
// RefusedQuery with others and everything that the user cannot name in the rule.
func (uc AutomationUsecase) requireDefinition(ctx context.Context, r ruleReader, state AccessState, userID string, rule AutomationRule, others RefusedQuery) error {
	if err := requireTimeZone(rule.Definition.TimeZone); err != nil {
		return err
	}
	if err := requireAutomationGrants(uc.Catalog, rule.Grants); err != nil {
		return err
	}
	if fits, err := storableDocument(rule.Definition, maxRuleDefinition); err != nil {
		return err
	} else if !fits {
		return UnstorableDefinition
	}
	_, personal, err := readRuleCheckers(ctx, r, state, userID, rule.Definition.references())
	if err != nil {
		return err
	}
	if problems := append(personal.problems(rule), others...); len(problems) > 0 {
		return problems
	}
	return nil
}

// requireDelegated returns DelegationExceeded unless the actor holds every grant of the rule
// at the place, which is that of the rule or a branch below, and wherever the rule reaches from
// there. had are grants for which that does not matter.
func requireDelegated(ctx context.Context, w AutomationWriter, actor Actor, rule AutomationRule, place RulePlace, had []Grant) error {
	state, err := w.ActorTrashAccess(ctx, actor, rule.WorkspaceID)
	if err != nil {
		return err
	}
	return state.requireHeld(actor.UserID, place, rule.Grants, had)
}

// RulePatch holds the changes of a rule. Nil leaves a field as it is.
type RulePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From    time.Time
	Name    *string
	Enabled *bool
	// Definition replaces the whole former one, but a time zone that is empty stays.
	Definition *RuleDefinition
	Grants     *[]Grant
}

func (patch RulePatch) details(ruleID string) map[string]any {
	details := map[string]any{"rule_id": ruleID}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Enabled != nil {
		details["enabled"] = *patch.Enabled
	}
	if patch.Definition != nil {
		details["definition_changed"] = true
	}
	if patch.Grants != nil {
		details["grants"] = grantDetails(*patch.Grants)
	}
	return details
}

// Update applies patch to the rule with id. Another definition needs every grant that the rule
// holds afterwards, because whoever writes it uses them, and so does enabling the rule. Without
// either only the grants that are new count, so anybody who manages the rule can take grants away
// and disable it. Then a part of the definition that is no longer covered becomes a problem, and
// the rule does nothing.
//
// Update returns AutomationRuleChanged when the rule is no longer as the patch started from,
// and otherwise fails as Create does. It checks the whole rule for another definition and when
// it enables the rule.
func (uc AutomationUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch RulePatch) (_ ReachedRule, err error) {
	event := ruleEvent(AuditAutomationRuleUpdate, workspaceID, patch.details(strings.ToLower(id)))
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedRule
	err = uc.change(ctx, actor, workspaceID, id, func(w AutomationWriter, state AccessState, workspace Workspace, rule AutomationRule) error {
		if !sameRevision(patch.From, rule.UpdatedAt) {
			return AutomationRuleChanged
		}
		had, enables := rule.Grants, patch.Enabled != nil && *patch.Enabled && !rule.Enabled
		replace(&rule.Name, patch.Name)
		replace(&rule.Enabled, patch.Enabled)
		if patch.Grants != nil {
			rule.Grants = distinctGrants(*patch.Grants)
		}
		redefined := false
		if patch.Definition != nil {
			next := patch.Definition.canonical()
			if next.TimeZone == "" {
				next.TimeZone = rule.Definition.TimeZone
			}
			if redefined, err = differ(rule.Definition, next); err != nil {
				return err
			}
			rule.Definition = next
		}
		if redefined || enables {
			had = nil
			err = uc.requireDefinition(ctx, w, state, actor.UserID, rule, nil)
		} else {
			err = requireAutomationGrants(uc.Catalog, rule.Grants)
		}
		if err != nil {
			return err
		}
		if err := requireDelegated(ctx, w, actor, rule, rule.Place, had); err != nil {
			return err
		}
		// Switching back later must not revive a credential that the editor no longer shows.
		if rule.IncomingID != "" && rule.Definition.Trigger.Kind != OnWebhook {
			if err := w.RevokeIncoming(ctx, rule.ID); err != nil {
				return err
			}
		}
		if err := w.UpdateAutomationRule(ctx, rule); err != nil {
			return err
		}
		saved, err = storedRule(ctx, w, state, actor.UserID, workspace, rule.ID, nil)
		return err
	})
	if err != nil {
		return ReachedRule{}, err
	}
	return saved, nil
}

// differ reports whether two definitions are stored differently.
func differ(a, b RuleDefinition) (bool, error) {
	former, err := json.Marshal(a)
	if err != nil {
		return false, err
	}
	next, err := json.Marshal(b)
	return string(former) != string(next), err
}

// change runs apply on the rule with id, with the workspace locked, if the actor may change it.
func (uc AutomationUsecase) change(ctx context.Context, actor Actor, workspaceID, id string, apply func(w AutomationWriter, state AccessState, workspace Workspace, rule AutomationRule) error) error {
	return uc.Repo.WithAutomationTransaction(ctx, func(w AutomationWriter) error {
		workspace, state, err := lockForRules(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		rule, err := findRule(ctx, w, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := requireAtPlace(state, actor.UserID, rule.Place, ManageAutomations); err != nil {
			return err
		}
		_, project, err := readRulePlace(ctx, w, workspace.ID, rule.Place.named())
		if err != nil {
			return err
		}
		if err := project.requireActive(); err != nil {
			return err
		}
		return apply(w, state, workspace, rule)
	})
}

// Delete removes the rule with id and its identity.
func (uc AutomationUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	event := ruleEvent(AuditAutomationRuleDelete, workspaceID, map[string]any{"rule_id": strings.ToLower(id)})
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.change(ctx, actor, workspaceID, id, func(w AutomationWriter, _ AccessState, _ Workspace, rule AutomationRule) error {
		event.Details["name"] = rule.Name
		return w.DeleteAutomationRule(ctx, rule)
	})
}

// Exclude keeps the rule with id away from the branch, or lets it work there again. Whoever
// holds ManageAutomations at the branch may, without any right to the rule, and so may who
// manages the rule. Letting it work there again needs every grant of the rule at the branch as
// well. It returns AmbiguousPlace, and MisplacedExclusion unless the branch is below
// the place of the rule. A rule that is as asked already keeps its UpdatedAt.
func (uc AutomationUsecase) Exclude(ctx context.Context, actor Actor, workspaceID, id string, branch ViewPlace, excluded bool) (_ ReachedRule, err error) {
	action := AuditAutomationRuleExclude
	if !excluded {
		action = AuditAutomationRuleInclude
	}
	event := ruleEvent(action, workspaceID, map[string]any{"rule_id": strings.ToLower(id)})
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedRule
	err = uc.Repo.WithAutomationTransaction(ctx, func(w AutomationWriter) error {
		workspace, state, err := lockForRules(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		place, project, err := readRulePlace(ctx, w, workspace.ID, branch)
		if err != nil {
			return err
		}
		place.describe(event.Details)
		v := ruleViewer{userID: actor.UserID, state: state}
		if !v.reaches(place) {
			return NotFound
		}
		rule, err := findRule(ctx, w, workspace.ID, id)
		if err != nil {
			return err
		}
		path := state.path(place)
		// The rules that reach the branch are in the list of whoever may see any there.
		listed := slices.Contains(state.inherited(place), rule.Place.ID) && v.allows(place, ViewAutomations, ManageAutomations)
		switch {
		case !listed && !v.opens(rule):
			return NotFound
		case !v.allows(place, ManageAutomations) && !v.allows(rule.Place, ManageAutomations):
			return Forbidden
		case !state.isBelow(place, rule.Place):
			return MisplacedExclusion
		}
		if err := project.requireActive(); err != nil {
			return err
		}
		if slices.ContainsFunc(rule.Exclusions, func(e RulePlace) bool { return e.ID == place.ID }) != excluded {
			if !excluded {
				if err := requireDelegated(ctx, w, actor, rule, place, nil); err != nil {
					return err
				}
			}
			if err := w.SetExclusion(ctx, rule, place, excluded); err != nil {
				return err
			}
		}
		saved, err = storedRule(ctx, w, state, actor.UserID, workspace, rule.ID, path)
		return err
	})
	if err != nil {
		return ReachedRule{}, err
	}
	return saved, nil
}
