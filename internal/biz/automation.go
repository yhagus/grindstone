package biz

import (
	"context"
	"slices"
	"strings"
	"time"
)

const (
	// maxAutomationRules is how many rules one place can have.
	maxAutomationRules = 100
	// maxRuleDefinition is how many bytes a RuleDefinition can take as JSON.
	maxRuleDefinition = 64 << 10
)

// AutomationRule tells what happens on its own after an event in its place or below. Its
// identity carries out the actions, with the grants of the rule and nothing else.
type AutomationRule struct {
	ID, WorkspaceID string
	// IdentityID is that of the automation identity, which only this rule uses.
	IdentityID string
	Name       string
	// Place never changes, but a folder or list that moves takes its rules along.
	Place      RulePlace
	Enabled    bool
	IncomingID string
	// Definition says when and what. Its parts can name something that is gone.
	Definition RuleDefinition
	// Grants count in the place and below, as those of a role that is assigned there. They end
	// at a private project and a restricted folder below it.
	Grants []Grant
	// Exclusions are the branches below the place where the rule does nothing.
	Exclusions []RulePlace
	CreatedAt  time.Time
	// UpdatedAt is later after every change, an exclusion included, so it tells two states
	// apart.
	UpdatedAt time.Time
}

// PlaceKind tells what a RulePlace is.
type PlaceKind string

const (
	WorkspacePlace PlaceKind = "workspace"
	ProjectPlace   PlaceKind = "project"
	FolderPlace    PlaceKind = "folder"
	ListPlace      PlaceKind = "list"
)

// RulePlace is where a rule applies, with everything below, or where it does not.
type RulePlace struct {
	Kind PlaceKind
	// ID is that of the workspace, project, folder or list.
	ID string
	// Name is empty for the workspace.
	Name string
	// ScopeID is the scope that decides access to the place: its own, or the one that contains
	// a list.
	ScopeID string
	// Trashed is set for a place in the Trash.
	Trashed bool
}

// filter chooses the work items in the place.
func (p RulePlace) filter() WorkItemFilter {
	switch p.Kind {
	case ProjectPlace:
		return WorkItemFilter{ProjectID: p.ID}
	case FolderPlace:
		return WorkItemFilter{FolderID: p.ID}
	case ListPlace:
		return WorkItemFilter{ListID: p.ID}
	default:
		return WorkItemFilter{}
	}
}

// describe adds p to the details of an audit event.
func (p RulePlace) describe(details map[string]any) {
	if p.Kind != WorkspacePlace {
		details[string(p.Kind)+"_id"] = p.ID
	}
}

// path returns the IDs of p and of everything around it, up to the workspace.
func (s AccessState) path(p RulePlace) []string {
	var ids []string
	if p.Kind == ListPlace {
		ids = append(ids, p.ID)
	}
	scope, found := s.Scopes[p.ScopeID]
	for ; found; scope, found = s.Scopes[scope.ParentID] {
		ids = append(ids, scope.ID)
	}
	return ids
}

// inherited returns the part of path from which rules reach p. It ends with a private project
// or a restricted folder, because the grants of a rule above do.
func (s AccessState) inherited(p RulePlace) []string {
	ids := s.path(p)
	for i, id := range ids {
		if s.Scopes[id].Restricted {
			return ids[:i+1]
		}
	}
	return ids
}

// excludes reports whether the rule does nothing in the place whose path is given.
func (r AutomationRule) excludes(path []string) bool {
	return slices.ContainsFunc(r.Exclusions, func(e RulePlace) bool { return slices.Contains(path, e.ID) })
}

// RuleDefinition is stored as encoding/json writes it.
type RuleDefinition struct {
	Trigger RuleTrigger `json:"trigger"`
	// Filter chooses the work items for which the rule does something, nil for all.
	Filter *WorkItemExpression `json:"filter,omitempty"`
	// Actions happen in this order.
	Actions []RuleAction `json:"actions"`
	// TimeZone is the IANA name of that in which the relative dates of the filter and the days
	// of the actions count. A workspace has none.
	TimeZone string `json:"timeZone"`
}

// TriggerKind names an event that can start a rule.
type TriggerKind string

const (
	OnWebhook       TriggerKind = "webhook.received"
	OnItemCreated   TriggerKind = "work_item.created"
	OnStatusEntered TriggerKind = "status.entered"
	OnFieldChanged  TriggerKind = "field.changed"
)

// RuleTrigger is the event that starts a rule.
type RuleTrigger struct {
	Kind TriggerKind `json:"kind"`
	// ToStatusID is the status that an OnStatusEntered is about. FromStatusID is the former one,
	// empty for any.
	FromStatusID string `json:"fromStatusId,omitempty"`
	ToStatusID   string `json:"toStatusId,omitempty"`
	// Field is the key of the field that an OnFieldChanged is about.
	Field string `json:"field,omitempty"`
}

// RuleEvent is something that happened to a work item, or that could.
type RuleEvent struct {
	Kind                            TriggerKind
	FromStatusID, ToStatusID, Field string
}

// startedBy reports whether e is the event that t waits for.
func (t RuleTrigger) startedBy(e RuleEvent) bool {
	return t.Kind == e.Kind && t.ToStatusID == e.ToStatusID && t.Field == e.Field && (t.FromStatusID == "" || t.FromStatusID == e.FromStatusID)
}

// ActionKind names something that a rule can do.
type ActionKind string

const (
	// AssignAction adds the people to the assignees.
	AssignAction ActionKind = "assign"
	// CommentAction starts a thread with the text.
	CommentAction ActionKind = "comment"
	// NotifyAction puts a notification into the Inbox of the people.
	NotifyAction ActionKind = "notify"
	// DueDateAction sets the due date to the day that is Days after that of the event.
	DueDateAction ActionKind = "set_due_date"
)

// RuleAction is one thing that a rule does to the work item.
type RuleAction struct {
	Kind    ActionKind `json:"kind"`
	UserIDs []string   `json:"userIds,omitempty"`
	Text    string     `json:"text,omitempty"`
	Days    *int       `json:"days,omitempty"`
}

// complete reports whether a has what its kind needs and nothing else.
func (a RuleAction) complete() bool {
	people, text, days := len(a.UserIDs) > 0, strings.TrimSpace(a.Text) != "", a.Days != nil
	switch a.Kind {
	case AssignAction, NotifyAction:
		return people && !text && !days
	case CommentAction:
		return text && !people && !days
	case DueDateAction:
		return days && !people && !text
	default:
		return false
	}
}

// needs returns the grants without which the identity cannot take the action. A field is
// judged together with its counterpart, as ReachedWorkItem.viewsCounterpart describes.
func (a RuleAction) needs() []Grant {
	edits := func(key string) []Grant {
		return []Grant{{EditWorkItemField, ConditionAll, key}, {ViewWorkItemField, ConditionAll, counterparts[key]}}
	}
	switch a.Kind {
	case AssignAction:
		return edits(AssigneesField)
	case CommentAction:
		return []Grant{{CreateComment, ConditionAll, ""}}
	case DueDateAction:
		return edits(DueDateField)
	default:
		return nil
	}
}

// canonical returns d with its IDs as PostgreSQL writes them.
func (d RuleDefinition) canonical() RuleDefinition {
	d.Trigger.FromStatusID, d.Trigger.ToStatusID = strings.ToLower(d.Trigger.FromStatusID), strings.ToLower(d.Trigger.ToStatusID)
	d.Actions = slices.Clone(d.Actions)
	for i, a := range d.Actions {
		if len(a.UserIDs) > 0 {
			d.Actions[i].UserIDs = canonicalIDs(a.UserIDs)
		}
	}
	return d
}

// names reports whether d is about one of the statuses.
func (d RuleDefinition) names(statusIDs []string) bool {
	found := slices.Contains(statusIDs, d.Trigger.FromStatusID) || slices.Contains(statusIDs, d.Trigger.ToStatusID)
	d.Filter.eachCondition("", func(c WorkItemCondition, _ string) {
		if c.Field != StatusItemField {
			return
		}
		for _, o := range c.Operands {
			found = found || o.Text != nil && slices.Contains(statusIDs, strings.ToLower(*o.Text))
		}
	})
	return found
}

// RuleReference is something that a rule names by its ID.
type RuleReference struct {
	Kind ReferenceKind
	ID   string
}

// ReferenceKind is the key of the standard field that holds such an ID, or PersonReference or
// ItemReferenceKind.
type ReferenceKind string

const (
	PersonReference   ReferenceKind = "person"
	ItemReferenceKind ReferenceKind = "work_item"
)

// RuleQuery chooses the rules for which each member holds. One that is nil holds for all.
type RuleQuery struct {
	IDs, PlaceIDs []string
	Triggers      []TriggerKind
}

// automationReader reads rules. It does not ask whether anybody may see them.
type automationReader interface {
	// AutomationRules returns the rules of the workspace that q chooses, the oldest first. The rules
	// of places in the Trash are among them.
	AutomationRules(ctx context.Context, workspaceID string, q RuleQuery) ([]AutomationRule, error)
}

// ruleItemReader finds what a rule is about.
type ruleItemReader interface {
	// RuleReferences returns those of ids that belong to something in the workspace outside the
	// Trash, each with the ID of the nearest scope that contains it.
	RuleReferences(ctx context.Context, workspaceID string, ids []string) (map[RuleReference]string, error)
	// ItemsMatchingForAll returns the first q.Limit of the work items that q finds for every one
	// of actors outside excluded, the newest first, and how many there are. Each of the actors
	// has to view every field of the q.Expression on the work item, so the result tells none of
	// them anything about a hidden one.
	ItemsMatchingForAll(ctx context.Context, actors []Actor, workspaceID string, q ResolvedQuery, excluded []RulePlace) (items []ItemReference, total int, err error)
}

// ruleReader reads rules and what decides about them.
type ruleReader interface {
	navigationReader
	ProjectReader
	nodeReader
	customFieldReader
	automationReader
	ruleItemReader
	// WorkItem returns the work item with id of the workspace, or NotFound.
	WorkItem(ctx context.Context, workspaceID, id string) (WorkItem, error)
}

// AutomationSnapshot is a ruleReader at one moment.
type AutomationSnapshot interface {
	memberWorkspaceReader
	ruleReader
	runHistoryReader
}

// AutomationRepo stores the automation rules of workspaces, and shows their runs.
type AutomationRepo interface {
	WithAutomationSnapshot(context.Context, func(AutomationSnapshot) error) error
	WithAutomationTransaction(context.Context, func(AutomationWriter) error) error
}

// AutomationWriter changes rules inside one transaction, with the workspace locked.
type AutomationWriter interface {
	incomingWriter
	workspaceLocker
	ruleReader
	// ActorTrashAccess is ActorWorkspaceAccess with the scopes in the Trash.
	ActorTrashAccess(ctx context.Context, actor Actor, workspaceID string) (AccessState, error)
	// InsertAutomationRule stores r with its identity, its grants and its exclusions.
	InsertAutomationRule(ctx context.Context, r AutomationRule) error
	// UpdateAutomationRule stores the name, the state, the definition and the grants of r.
	UpdateAutomationRule(ctx context.Context, r AutomationRule) error
	// SetExclusion adds the place to those that the rule leaves out, or removes it.
	SetExclusion(ctx context.Context, r AutomationRule, place RulePlace, excluded bool) error
	// DeleteAutomationRule removes r with its identity.
	DeleteAutomationRule(ctx context.Context, r AutomationRule) error
}
