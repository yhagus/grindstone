package biz

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// WorkflowImpact is what a change of a workflow, or of the choice of one, touches. A
// project or list in the Trash or that the reader does not reach is only counted.
type WorkflowImpact struct {
	// Revision differs as soon as anything that the impact is about does, also what the
	// reader only sees counted.
	Revision string
	// Projects and Lists have only an ID and a name, by which they are ordered.
	Projects, Lists             []ImpactedPlace
	HiddenProjects, HiddenLists int
	// Statuses and Transitions are those that the work in the lists loses.
	Statuses    []ImpactedStatus
	Transitions []ImpactedTransition
	// Rules are the automation rules that name one of Statuses, by name, as far as the reader
	// may see them. A rule about a status that is retired does nothing until somebody repairs it.
	Rules       []ImpactedPlace
	HiddenRules int
}

// ImpactedPlace is a project, a list or an automation rule.
type ImpactedPlace struct{ ID, Name string }

// ImpactedStatus is a status with the number of work items in it, wherever they are.
type ImpactedStatus struct {
	StatusID, Name string
	Items          int
	// ReplacementIDs are the statuses to which the reader may move these work items, in the
	// order of the next workflow, as AccessState.mayReplaceStatus decides.
	ReplacementIDs []string
}

// ImpactedTransition is an edge with the names of the roles that grant it. Roles is empty
// for whoever may not read the grants of the workspace.
type ImpactedTransition struct {
	ID, FromStatusID, ToStatusID string
	Roles                        []string
}

// WorkflowPlaces are the projects and lists that can have a workflow, by name.
type WorkflowPlaces struct {
	// Projects and Lists have no more than their IDs, place, name and workflow.
	Projects []Project
	Lists    []Node
	// Trashed holds the IDs of those in the Trash.
	Trashed map[string]bool
}

// using returns the projects whose default is the workflow with id and the lists where it
// is the effective one.
func (p WorkflowPlaces) using(id string) WorkflowPlaces {
	projects, used := map[string]Project{}, WorkflowPlaces{Trashed: p.Trashed}
	for _, project := range p.Projects {
		projects[project.ID] = project
		if project.WorkflowID == id {
			used.Projects = append(used.Projects, project)
		}
	}
	for _, list := range p.Lists {
		if effective, _ := projects[list.ProjectID].effectiveWorkflowID(list); effective == id {
			used.Lists = append(used.Lists, list)
		}
	}
	return used
}

// impactReader reads what a WorkflowImpact tells.
type impactReader interface {
	navigationReader
	transitionGrantReader
	workItemCounter
	automationReader
	// WorkflowPlaces returns the projects and lists of the workspace, or one project with
	// its lists when projectID is not empty. Unlike other readers it includes the Trash,
	// because what is there can return.
	WorkflowPlaces(ctx context.Context, workspaceID, projectID string) (WorkflowPlaces, error)
}

// impactWriter also moves the work items along.
type impactWriter interface {
	impactReader
	WorkItems
	approvalKeeper
}

// affectedWork is what a change takes from the work in some lists, and what it leaves.
type affectedWork struct {
	workspaceID string
	places      WorkflowPlaces
	// workflow holds only the statuses and transitions that the lists lose.
	workflow Workflow
	// next is the ID of the workflow that the lists have afterwards, empty for none, and
	// statuses are those that it offers then.
	next     string
	statuses []WorkflowStatus
	// retired is set when the lost statuses are gone for good, and not only from these lists.
	retired bool
}

// retire returns what the lists with wf lose with some of its statuses. It returns false
// when one of statusIDs is not of wf.
func (p WorkflowPlaces) retire(wf Workflow, statusIDs []string) (_ affectedWork, found bool) {
	a := affectedWork{workspaceID: wf.WorkspaceID, places: p.using(wf.ID), workflow: wf, next: wf.ID, retired: true}
	a.workflow.Statuses, a.workflow.Transitions = nil, nil
	for _, s := range wf.Statuses {
		if slices.Contains(statusIDs, s.ID) {
			a.workflow.Statuses = append(a.workflow.Statuses, s)
		} else {
			a.statuses = append(a.statuses, s)
		}
	}
	for _, t := range wf.Transitions {
		if slices.Contains(statusIDs, t.FromStatusID) || slices.Contains(statusIDs, t.ToStatusID) {
			a.workflow.Transitions = append(a.workflow.Transitions, t)
		}
	}
	for _, id := range statusIDs {
		if _, known := wf.status(id); !known {
			return affectedWork{}, false
		}
	}
	return a, true
}

// exchange returns what the work in places loses when its effective workflow is no longer
// the one with formerID but the one with nextID. Both are empty for none, and nothing
// changes when they are the same.
func exchange(ctx context.Context, r workflowReader, workspaceID string, places WorkflowPlaces, formerID, nextID string) (affectedWork, error) {
	a := affectedWork{workspaceID: workspaceID, workflow: Workflow{WorkspaceID: workspaceID}, next: nextID}
	if nextID != "" {
		next, err := r.Workflow(ctx, workspaceID, nextID)
		if err != nil {
			return affectedWork{}, err
		}
		a.statuses = next.Statuses
	}
	if formerID == nextID {
		return a, nil
	}
	a.places = places
	if formerID != "" {
		var err error
		if a.workflow, err = r.Workflow(ctx, workspaceID, formerID); err != nil {
			return affectedWork{}, err
		}
	}
	return a, nil
}

// changeDefault returns what a project loses when before becomes after. Only the lists
// that follow the project count.
func changeDefault(ctx context.Context, r impactReader, before, after Project) (affectedWork, error) {
	places, err := r.WorkflowPlaces(ctx, before.WorkspaceID, before.ID)
	if err != nil {
		return affectedWork{}, err
	}
	places.Lists = slices.DeleteFunc(places.Lists, func(list Node) bool {
		_, source := before.effectiveWorkflowID(list)
		return source == WorkflowOfList
	})
	return exchange(ctx, r, before.WorkspaceID, places, before.WorkflowID, after.WorkflowID)
}

// changeOverride returns what a list of p loses when before becomes after.
func changeOverride(ctx context.Context, r workflowReader, p Project, before, after Node) (affectedWork, error) {
	former, _ := p.effectiveWorkflowID(before)
	next, _ := p.effectiveWorkflowID(after)
	return exchange(ctx, r, before.WorkspaceID, WorkflowPlaces{Lists: []Node{before}}, former, next)
}

func (a affectedWork) listIDs() []string {
	ids := make([]string, len(a.places.Lists))
	for i, list := range a.places.Lists {
		ids[i] = list.ID
	}
	return ids
}

// misplaced returns how many work items in the lists are in a status that is no longer
// offered there.
func (a affectedWork) misplaced(ctx context.Context, r workItemCounter) ([]ItemCount, error) {
	if len(a.places.Lists) == 0 {
		return nil, nil
	}
	counts, err := r.CountItems(ctx, a.workspaceID, a.listIDs())
	if err != nil {
		return nil, err
	}
	counts = slices.DeleteFunc(counts, func(c ItemCount) bool {
		_, offered := Workflow{Statuses: a.statuses}.status(c.StatusID)
		return offered
	})
	slices.SortFunc(counts, func(x, y ItemCount) int {
		return cmp.Or(strings.Compare(x.ListID, y.ListID), strings.Compare(x.StatusID, y.StatusID))
	})
	return counts, nil
}

// impact describes a to the actor. counts are those of misplaced.
func (a affectedWork) impact(ctx context.Context, r impactReader, actor Actor, counts []ItemCount) (WorkflowImpact, error) {
	access, err := r.ActorWorkspaceAccess(ctx, actor, a.workspaceID)
	if err != nil {
		return WorkflowImpact{}, err
	}
	granted, err := readTransitionGrants(ctx, r, a.workflow)
	if err != nil {
		return WorkflowImpact{}, err
	}
	var found WorkflowImpact
	var hidden []string
	reached := func(id, scopeID string) bool {
		if !a.places.Trashed[id] && access.Decide(actor.UserID, scopeID).Reaches() {
			return true
		}
		hidden = append(hidden, id)
		return false
	}
	for _, p := range a.places.Projects {
		if reached(p.ID, p.ID) {
			found.Projects = append(found.Projects, ImpactedPlace{p.ID, p.Name})
		} else {
			found.HiddenProjects++
		}
	}
	for _, list := range a.places.Lists {
		if reached(list.ID, list.ScopeID()) {
			found.Lists = append(found.Lists, ImpactedPlace{list.ID, list.Name})
		} else {
			found.HiddenLists++
		}
	}
	for _, s := range a.workflow.Statuses {
		impacted := ImpactedStatus{StatusID: s.ID, Name: s.Name}
		for _, to := range a.statuses {
			if access.mayReplaceStatus(actor.UserID, s, to) {
				impacted.ReplacementIDs = append(impacted.ReplacementIDs, to.ID)
			}
		}
		for _, c := range counts {
			if c.StatusID == s.ID {
				impacted.Items += c.Items
			}
		}
		found.Statuses = append(found.Statuses, impacted)
	}
	grantedBy := map[string][]string{}
	if decision := access.Decide(actor.UserID, a.workspaceID); decision.Allows(ManageWorkspaceRoles) || decision.Allows(ManageWorkflows) {
		names := map[string]string{}
		for _, role := range granted.Roles {
			names[role.ID] = role.Name
		}
		for _, g := range granted.Grants {
			grantedBy[g.TransitionID] = append(grantedBy[g.TransitionID], names[g.RoleID])
		}
	}
	for _, t := range a.workflow.Transitions {
		found.Transitions = append(found.Transitions, ImpactedTransition{ID: t.ID, FromStatusID: t.FromStatusID, ToStatusID: t.ToStatusID, Roles: grantedBy[t.ID]})
	}
	rules, err := a.rules(ctx, r, access)
	if err != nil {
		return WorkflowImpact{}, err
	}
	viewer := ruleViewer{userID: actor.UserID, state: access}
	for _, rule := range rules {
		if viewer.opens(rule) {
			found.Rules = append(found.Rules, ImpactedPlace{rule.ID, rule.Name})
		} else {
			found.HiddenRules++
			hidden = append(hidden, rule.ID)
		}
	}
	// By ID, so that a new name of something hidden does not count.
	slices.Sort(hidden)
	facts, err := json.Marshal([]any{a.next, found, hidden, counts, granted.Grants})
	if err != nil {
		return WorkflowImpact{}, err
	}
	digest := sha256.Sum256(facts)
	found.Revision = hex.EncodeToString(digest[:])
	return found, nil
}

// rules returns the automation rules that name a status that the lists lose, by name. While the
// status stays elsewhere, only those count that apply in one of the lists.
func (a affectedWork) rules(ctx context.Context, r automationReader, access AccessState) ([]AutomationRule, error) {
	var lost []string
	for _, s := range a.workflow.Statuses {
		lost = append(lost, s.ID)
	}
	if len(lost) == 0 {
		return nil, nil
	}
	rules, err := r.AutomationRules(ctx, a.workspaceID, RuleQuery{})
	if err != nil {
		return nil, err
	}
	rules = slices.DeleteFunc(rules, func(rule AutomationRule) bool {
		return !rule.Definition.names(lost) || !a.retired && !slices.ContainsFunc(a.places.Lists, func(list Node) bool { return rule.Place.mayHold(list, access) })
	})
	slices.SortStableFunc(rules, func(x, y AutomationRule) int { return strings.Compare(x.Name, y.Name) })
	return rules, nil
}

// mayHold reports whether the list is in p. For a folder it says yes when one of them is in the
// Trash, whose tree access does not hold.
func (p RulePlace) mayHold(list Node, access AccessState) bool {
	switch p.Kind {
	case WorkspacePlace:
		return true
	case ProjectPlace:
		return list.ProjectID == p.ID
	case ListPlace:
		return list.ID == p.ID
	}
	path := access.path(placeOfNode(list))
	return p.Trashed || len(path) < 2 || slices.Contains(path, p.ID)
}

// mayReplaceStatus reports whether the user may move work items from one status to another
// because their list no longer offers the first: after a retirement, with another workflow
// or in another list. Both have to count the same in reports, so that nobody completes work
// without its transition. Only those who hold ManageWorkflows in the whole workspace, whose
// scope s has to hold, decide otherwise. It is the one place that knows this rule.
func (s AccessState) mayReplaceStatus(userID string, from, to WorkflowStatus) bool {
	return from.Effect == to.Effect || s.Decide(userID, s.WorkspaceID).Allows(ManageWorkflows)
}

// requirePermitted returns StatusEffectMismatch when mapped moves work items to a status
// that is none of their ReplacementIDs. A status without work items is no matter.
func (i WorkflowImpact) requirePermitted(mapped []MappedStatus) error {
	for _, s := range i.Statuses {
		for _, m := range mapped {
			if s.StatusID == m.From.ID && s.Items > 0 && !slices.Contains(s.ReplacementIDs, m.To.ID) {
				return StatusEffectMismatch
			}
		}
	}
	return nil
}

// preview describes a to the actor and changes nothing.
func (a affectedWork) preview(ctx context.Context, r impactReader, actor Actor) (WorkflowImpact, error) {
	counts, err := a.misplaced(ctx, r)
	if err != nil {
		return WorkflowImpact{}, err
	}
	return a.impact(ctx, r, actor, counts)
}

// StatusReplacement asks to move the work items in one status to another. ReplacementID
// is empty when nothing is to be moved.
type StatusReplacement struct{ StatusID, ReplacementID string }

func loweredReplacements(replacements []StatusReplacement) []StatusReplacement {
	canonical := make([]StatusReplacement, len(replacements))
	for i, r := range replacements {
		canonical[i] = StatusReplacement{strings.ToLower(r.StatusID), strings.ToLower(r.ReplacementID)}
	}
	return canonical
}

// mapping returns the statuses that m names, or m.refused unless each replacement leads
// from a status that the work loses to one that it is offered afterwards.
func (a affectedWork) mapping(m statusMove) ([]MappedStatus, error) {
	var mapped []MappedStatus
	for _, r := range m.replacements {
		from, lost := a.workflow.status(r.StatusID)
		if !lost {
			return nil, m.refused
		}
		if r.ReplacementID == "" {
			continue
		}
		to, offered := Workflow{Statuses: a.statuses}.status(r.ReplacementID)
		if !offered {
			return nil, m.refused
		}
		mapped = append(mapped, MappedStatus{From: from, To: to})
	}
	return mapped, nil
}

// statusMove is how the work items of a change get their new statuses.
type statusMove struct {
	replacements []StatusReplacement
	// refused is the Failure for a replacement that does not fit.
	refused Failure
	// revision is the WorkflowImpact.Revision that the actor saw, nil when they name none.
	revision *string
}

// details describes the replacements for the audit trail. lost and offered come from
// the impact and add names and numbers. Without them only the IDs are known.
func (m statusMove) details(lost []ImpactedStatus, offered []WorkflowStatus) []map[string]any {
	details := make([]map[string]any, len(m.replacements))
	for i, r := range m.replacements {
		details[i] = map[string]any{"status_id": r.StatusID}
		for _, s := range lost {
			if s.StatusID == r.StatusID {
				details[i]["name"], details[i]["items"] = s.Name, s.Items
			}
		}
		if r.ReplacementID == "" {
			continue
		}
		details[i]["replacement_id"] = r.ReplacementID
		if to, found := (Workflow{Statuses: offered}).status(r.ReplacementID); found {
			details[i]["replacement_name"] = to.Name
		}
	}
	return details
}

// carryOut moves the work items of a, in the transaction that takes the statuses or the
// workflow away. It returns m.refused, ImpactChanged when the impact is no longer the one
// that the actor saw, StatusReplacementRequired when a work item would stay in a status
// that is gone, and StatusEffectMismatch as mayReplaceStatus decides. The history of each
// work item gets an entry, which outbox announces. record receives the details of m once
// the names are known.
func (a affectedWork) carryOut(ctx context.Context, w impactWriter, outbox *Outbox, actor Actor, m statusMove, record func([]map[string]any)) error {
	mapped, err := a.mapping(m)
	if err != nil {
		return err
	}
	counts, err := a.misplaced(ctx, w)
	if err != nil {
		return err
	}
	now, err := a.impact(ctx, w, actor, counts)
	if err != nil {
		return err
	}
	record(m.details(now.Statuses, a.statuses))
	if m.revision != nil && *m.revision != now.Revision {
		return ImpactChanged
	}
	for _, c := range counts {
		if !slices.ContainsFunc(mapped, func(s MappedStatus) bool { return s.From.ID == c.StatusID }) {
			return StatusReplacementRequired
		}
	}
	if err := now.requirePermitted(mapped); err != nil {
		return err
	}
	if len(counts) == 0 {
		return nil
	}
	replaced, err := w.ReplaceStatuses(ctx, StatusMapping{WorkspaceID: a.workspaceID, ListIDs: a.listIDs(), Statuses: mapped, ActorID: actor.UserID, At: time.Now().UTC()})
	if err != nil {
		return err
	}
	if err := announceActivities(ctx, w, outbox, a.workspaceID, replaced); err != nil || a.retired || len(replaced) == 0 {
		return err
	}
	// The former workflow is gone from these lists, and so are all of its transitions.
	ids := make([]string, len(replaced))
	for i, r := range replaced {
		ids[i] = r.ItemID
	}
	return dropApprovals(ctx, w, outbox, a.workspaceID, actor, StandingQuery{ItemIDs: ids}, TransitionGone, nil)
}

// WorkflowSwitch says how the work items follow when a project or list gets another
// workflow. The change returns ImpactChanged when ImpactRevision is no longer that of the
// impact, InvalidStatusReplacement unless each replacement leads from a status of the
// former workflow to one of the next, StatusReplacementRequired when a work item is in a
// status that has none, and StatusEffectMismatch for a replacement with another effect
// unless the actor holds ManageWorkflows.
type WorkflowSwitch struct {
	// ImpactRevision is the WorkflowImpact.Revision that the actor saw, nil when they did
	// not look.
	ImpactRevision *string
	Replacements   []StatusReplacement
}

func (s WorkflowSwitch) asked() bool { return s.ImpactRevision != nil || len(s.Replacements) > 0 }

func (s WorkflowSwitch) move() statusMove {
	return statusMove{replacements: loweredReplacements(s.Replacements), refused: InvalidStatusReplacement, revision: s.ImpactRevision}
}

// describe adds the replacements to the details of an audit event.
func (s WorkflowSwitch) describe(details map[string]any) {
	if len(s.Replacements) > 0 {
		details["status_replacements"] = s.move().details(nil, nil)
	}
}

// follow moves the work items as s says and completes details.
func (s WorkflowSwitch) follow(ctx context.Context, w impactWriter, outbox *Outbox, actor Actor, affected affectedWork, details map[string]any) error {
	return affected.carryOut(ctx, w, outbox, actor, s.move(), func(named []map[string]any) {
		if len(named) > 0 {
			details["status_replacements"] = named
		}
	})
}
