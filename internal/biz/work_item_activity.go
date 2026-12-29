package biz

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"time"

	"github.com/google/uuid"
)

// ActivityKind says what an entry in the history of a work item is about.
type ActivityKind string

const (
	ItemCreated ActivityKind = "created"
	// ItemCreatedBySchedule is ItemCreated by a RecurringWorkItem, whose responsible person is
	// the actor.
	ItemCreatedBySchedule ActivityKind = "created_by_schedule"
	ItemUpdated           ActivityKind = "updated"
	// ItemTransitioned is a change of the status by a transition, together with the fields
	// that changed in the same request.
	ItemTransitioned ActivityKind = "transitioned"
	// StatusReplaced is a change of the status that came with one of the workflow.
	StatusReplaced ActivityKind = "status_replaced"
	// ItemLinked and ItemUnlinked are about one relationship with another work item, whose
	// history has an entry too.
	ItemLinked   ActivityKind = "linked"
	ItemUnlinked ActivityKind = "unlinked"
	// ItemAttached is a completed file.
	ItemAttached ActivityKind = "attached"
	// ItemParentChanged is another parent, or a sub-item that came or went.
	ItemParentChanged ActivityKind = "parent_changed"
	// ItemMoved is another list, with everything that changed on the way.
	ItemMoved ActivityKind = "moved"
	// ItemArchived, ItemUnarchived, ItemDeleted and ItemRestored have no changes. Each work
	// item that came along has an entry, but not one that went with its list.
	ItemArchived   ActivityKind = "archived"
	ItemUnarchived ActivityKind = "unarchived"
	ItemDeleted    ActivityKind = "deleted"
	ItemRestored   ActivityKind = "restored"
	// ItemCommented is a new thread or reply, and CommentDeleted the end of one. ThreadResolved
	// and ThreadReopened are about a whole thread. They have no changes: the text is only in the
	// discussion.
	ItemCommented  ActivityKind = "commented"
	CommentDeleted ActivityKind = "comment_deleted"
	ThreadResolved ActivityKind = "thread_resolved"
	ThreadReopened ActivityKind = "thread_reopened"
	// CommentAssigned and the next three are about the assignment of a comment, and
	// CommentConverted about a work item created from one. They name neither the comment, the
	// assignee nor the other work item.
	CommentAssigned            ActivityKind = "comment_assigned"
	CommentUnassigned          ActivityKind = "comment_unassigned"
	CommentAssignmentCompleted ActivityKind = "comment_assignment_completed"
	CommentAssignmentReopened  ActivityKind = "comment_assignment_reopened"
	CommentConverted           ActivityKind = "comment_converted"
	// ApprovalRequested and the next three are about an approval request: a submission, the end of
	// one by its reviewers and by whoever withdrew it. They name neither the request nor a reason.
	ApprovalRequested ActivityKind = "approval_requested"
	ApprovalGranted   ActivityKind = "approval_granted"
	ApprovalRejected  ActivityKind = "approval_rejected"
	ApprovalWithdrawn ActivityKind = "approval_withdrawn"
	// ApprovalInvalidated is the end of a submission or an approval by a change of the work item or of the
	// transition. Its actor made that change, and is empty when an account ended.
	ApprovalInvalidated ActivityKind = "approval_invalidated"
)

// WorkItemActivity is an entry in the history of a work item. Nothing changes it later
// but the end of the account of its actor.
type WorkItemActivity struct {
	ID, WorkspaceID, ItemID string
	Kind                    ActivityKind
	// Actor is empty once the user is deleted, and for what a rule did.
	Actor NamedReference
	// Automation is empty for what somebody did themselves.
	Automation AutomationSource
	At         time.Time
	Changes    []FieldChange
}

// FieldChange is one field of a WorkItemActivity.
type FieldChange struct {
	// Field is the key that ViewWorkItemField names, one of shownItemFields,
	// RelationshipField or AttachmentsField.
	Field string
	// FieldID is that of a custom field, and empty for any other one. A later field can have
	// the same key.
	FieldID string
	// Before and After are nil for no value, a string, a bool, a NamedReference, a
	// []NamedReference, an ItemReference, a []ItemReference or a LinkReference. A stored one is
	// what encoding/json reads of these. They hold the names of the time of the change.
	Before, After any
}

// Identity returns what tells the field from every other one, also from those that are gone:
// the ID of a custom field, and otherwise the key.
func (c FieldChange) Identity() string { return cmp.Or(c.FieldID, c.Field) }

// newItemActivity returns the entry about changes for the item, with a new UUIDv7.
func newItemActivity(kind ActivityKind, i WorkItem, actor Actor, changes []FieldChange) (WorkItemActivity, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return WorkItemActivity{}, err
	}
	return WorkItemActivity{ID: id.String(), WorkspaceID: i.WorkspaceID, ItemID: i.ID, Kind: kind, Actor: NamedReference{ID: actor.person()}, Automation: AutomationSource{RunID: actor.RunID},
		At: time.Now().UTC(), Changes: changes}, nil
}

// itemFieldValue reads one field of a work item as FieldChange holds it.
type itemFieldValue struct {
	key   string
	value func(WorkItem) any
}

// itemFieldValues are the fields that the history follows besides custom ones, in the order in which people see
// them. A field without a value is nil.
var itemFieldValues = []itemFieldValue{
	{titleField, func(i WorkItem) any { return textValue(i.Title) }},
	{StatusItemField, func(i WorkItem) any { return referenceValue(NamedReference{i.Status.ID, i.Status.Name}) }},
	{DescriptionField, func(i WorkItem) any { return textValue(i.Description) }},
	{TypeItemField, func(i WorkItem) any { return referenceValue(i.Type) }},
	{PriorityItemField, func(i WorkItem) any { return referenceValue(i.Priority) }},
	{EstimateField, func(i WorkItem) any { return referenceValue(i.Estimate) }},
	{LabelsField, func(i WorkItem) any { return referencesValue(i.Labels) }},
	{CyclesField, func(i WorkItem) any { return referencesValue(i.cycleNames()) }},
	{ModulesField, func(i WorkItem) any { return referencesValue(i.moduleNames()) }},
	{AssigneesField, func(i WorkItem) any { return referencesValue(i.assigned()) }},
	{PrimaryField, func(i WorkItem) any { return referenceValue(i.primary()) }},
	{StartDateField, func(i WorkItem) any { return textValue(i.StartDate) }},
	{DueDateField, func(i WorkItem) any { return textValue(i.DueDate) }},
	{ReviewLinkItemField, func(i WorkItem) any { return textValue(i.ReviewLink) }},
	{ParentField, func(i WorkItem) any {
		if i.Parent.ID == "" {
			return nil
		}
		return i.Parent.ItemReference
	}},
}

func textValue(text string) any {
	if text == "" {
		return nil
	}
	return text
}

func referenceValue(r NamedReference) any {
	if r.ID == "" {
		return nil
	}
	return r
}

func referencesValue(references []NamedReference) any {
	if len(references) == 0 {
		return nil
	}
	return references
}

// itemChanges returns the fields in which after differs from before, the custom ones last.
func itemChanges(before, after WorkItem) []FieldChange {
	var changes []FieldChange
	for _, f := range itemFieldValues {
		if was, is := f.value(before), f.value(after); !reflect.DeepEqual(was, is) {
			changes = append(changes, FieldChange{Field: f.key, Before: was, After: is})
		}
	}
	return append(changes, customChanges(before, after)...)
}

// activityWriter adds to the history of work items.
type activityWriter interface {
	InsertActivities(ctx context.Context, activities []WorkItemActivity) error
}

// ActivityView says which entries of a history a reader may see. An entry about nothing
// but hidden fields is not there for them.
type ActivityView struct {
	// AllFields is set when no field is hidden, also none that is deleted. Otherwise Fields
	// are the visible ones, as FieldChange.Identity returns them.
	AllFields bool
	Fields    []string
}

func (v ActivityView) shows(c FieldChange) bool {
	return v.AllFields || slices.Contains(v.Fields, c.Identity())
}

// activityReader reads the history of work items.
type activityReader interface {
	formerSetReader
	// Activities returns limit entries of the history of the work item that the view shows,
	// the newest first, after the one with the ID after, or from the newest one when that is
	// empty. It returns UnknownCursor when the work item has no such entry.
	Activities(ctx context.Context, workspaceID, itemID string, view ActivityView, after string, limit int) ([]WorkItemActivity, error)
}

// activityView returns what d lets a reader see of the history. defined are the custom fields
// of the workspace. A grant for a key is about the one that has it now, and not about a
// deleted one that had it before.
func (d Decision) activityView(defined []CustomField) ActivityView {
	if d.Permits(Action{Permission: ViewWorkItemField}) {
		return ActivityView{AllFields: true}
	}
	visible := slices.Clone(shownItemFields)
	for _, key := range editableItemFields {
		if d.viewsItemField(key) {
			visible = append(visible, key)
		}
	}
	for _, f := range defined {
		if d.viewsItemField(f.Key) {
			visible = append(visible, f.ID)
		}
	}
	return ActivityView{Fields: visible}
}

// Activities returns limit entries of the history of the work item with id, the newest
// first, after the one with the ID after, and whether there are more. It leaves out the
// changes of fields that the actor may not view now, and the entries that hold no other.
// It returns UnknownCursor when after is no entry of this history.
func (uc WorkItemUsecase) Activities(ctx context.Context, actor Actor, workspaceID, id, after string, limit int) (page []WorkItemActivity, more bool, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		i, err := r.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		reached, err := reachWorkItem(ctx, r, actor, i)
		if err != nil {
			return err
		}
		defined, err := r.CustomFields(ctx, workspace.ID)
		if err != nil {
			return err
		}
		view := reached.rights.activityView(defined)
		page, err = r.Activities(ctx, workspace.ID, i.ID, view, after, limit+1)
		if err != nil {
			return err
		}
		if more = len(page) > limit; more {
			page = page[:limit]
		}
		for n, e := range page {
			// Everybody may know that something was linked. What it was comes below. Whoever may
			// view the work item sees its files.
			if e.Kind == ItemLinked || e.Kind == ItemUnlinked || e.Kind == ItemAttached {
				continue
			}
			page[n].Changes = slices.DeleteFunc(page[n].Changes, func(c FieldChange) bool { return !view.shows(c) })
		}
		if err := hideActivityItems(ctx, r, actor, workspace.ID, page); err != nil {
			return err
		}
		if err := hideActivityPlaces(ctx, r, actor, workspace.ID, page); err != nil {
			return err
		}
		sources := make([]*AutomationSource, len(page))
		for n := range page {
			sources[n] = &page[n].Automation
		}
		if err := hideRules(ctx, r, actor, workspace.ID, sources...); err != nil {
			return err
		}
		return hideActivitySets(ctx, r, actor, i, page)
	})
	if err != nil {
		return nil, false, err
	}
	return page, more, nil
}

// hideActivityItems leaves out of entries what they tell about work items that the actor may
// not view now.
func hideActivityItems(ctx context.Context, r itemReferenceReader, actor Actor, workspaceID string, entries []WorkItemActivity) error {
	var ids []string
	for _, e := range entries {
		for _, c := range e.Changes {
			ids = slices.Concat(ids, itemIDsIn(c.Before), itemIDsIn(c.After))
		}
	}
	hides, err := hiddenItems(ctx, r, actor, workspaceID, ids)
	if err != nil {
		return err
	}
	for _, e := range entries {
		for n, c := range e.Changes {
			e.Changes[n].Before, e.Changes[n].After = withoutItems(c.Before, hides), withoutItems(c.After, hides)
		}
	}
	return nil
}

// placeReader reads the lists of a workspace and what one actor reaches in it.
type placeReader interface {
	navigationReader
	itemPlaceReader
}

// hideActivityPlaces leaves out of entries what they tell about lists and projects that the
// actor does not reach now. Nobody reaches one that is in the Trash or gone.
func hideActivityPlaces(ctx context.Context, r placeReader, actor Actor, workspaceID string, entries []WorkItemActivity) error {
	if !slices.ContainsFunc(entries, func(e WorkItemActivity) bool { return e.Kind == ItemMoved }) {
		return nil
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return err
	}
	lists := map[string]bool{}
	reaches := func(field, id string) (bool, error) {
		if field == ProjectField {
			return state.Decide(actor.UserID, id).Reaches(), nil
		}
		reached, asked := lists[id]
		if asked {
			return reached, nil
		}
		list, err := r.Node(ctx, workspaceID, ListNode, id)
		if err != nil && !errors.Is(err, NotFound) {
			return false, err
		}
		lists[id] = err == nil && state.Decide(actor.UserID, list.ScopeID()).Reaches()
		return lists[id], nil
	}
	for _, e := range entries {
		for n, c := range e.Changes {
			if c.Field != ListField && c.Field != ProjectField {
				continue
			}
			for _, side := range []*any{&e.Changes[n].Before, &e.Changes[n].After} {
				place, _ := (*side).(map[string]any)
				id, _ := place["id"].(string)
				reached, err := reaches(c.Field, id)
				if err != nil {
					return err
				}
				if !reached {
					*side = map[string]any{"isHidden": true}
				}
			}
		}
	}
	return nil
}

// formerSetReader reads where the item sets in the history of a work item belong.
type formerSetReader interface {
	navigationReader
	projectPartReader
	// FormerProjects returns the IDs of the other projects that had the work item, also of
	// those that are gone.
	FormerProjects(ctx context.Context, workspaceID, itemID string) ([]string, error)
	// ItemSetProjects returns the project of each cycle and module among ids, by its ID. It
	// leaves out those that are gone.
	ItemSetProjects(ctx context.Context, workspaceID string, ids []string) (map[string]string, error)
}

// hideActivitySets leaves out of entries, which are of i, the cycles and modules of former
// projects of which the actor reaches nothing now. A deleted one can be of any project that had
// the work item, so it is hidden as soon as the actor does not reach all of them.
func hideActivitySets(ctx context.Context, r formerSetReader, actor Actor, i WorkItem, entries []WorkItemActivity) error {
	var values []*any
	var ids []string
	for _, e := range entries {
		for n, c := range e.Changes {
			if c.FieldID != "" || c.Field != CyclesField && c.Field != ModulesField {
				continue
			}
			for _, side := range []*any{&e.Changes[n].Before, &e.Changes[n].After} {
				values = append(values, side)
				ids = append(ids, storedReferenceIDs(*side)...)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	hidden, err := unreachedProjects(ctx, r, actor, i)
	if err != nil || len(hidden) == 0 {
		return err
	}
	projects, err := r.ItemSetProjects(ctx, i.WorkspaceID, ids)
	if err != nil {
		return err
	}
	for _, value := range values {
		sets, _ := (*value).([]any)
		for n, id := range storedReferenceIDs(*value) {
			if project, exists := projects[id]; !exists || slices.Contains(hidden, project) {
				sets[n] = map[string]any{"isHidden": true}
			}
		}
	}
	return nil
}

// unreachedProjects returns the former projects of i of which the actor reaches nothing now.
func unreachedProjects(ctx context.Context, r formerSetReader, actor Actor, i WorkItem) ([]string, error) {
	former, err := r.FormerProjects(ctx, i.WorkspaceID, i.ID)
	if err != nil || len(former) == 0 {
		return nil, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, i.WorkspaceID)
	if err != nil {
		return nil, err
	}
	var unreached []string
	for _, id := range former {
		reached, err := reachesPart(ctx, r, state, actor, id)
		if err != nil {
			return nil, err
		}
		if !reached {
			unreached = append(unreached, id)
		}
	}
	return unreached, nil
}

// storedReferenceIDs returns the ID of each entry in a stored list of NamedReference.
func storedReferenceIDs(value any) []string {
	entries, _ := value.([]any)
	ids := make([]string, len(entries))
	for n, entry := range entries {
		reference, _ := entry.(map[string]any)
		ids[n], _ = reference["id"].(string)
	}
	return ids
}

// WorkItemChangedEvent tells the consumers of the outbox about a new entry in the history of a
// work item. Read the entry by its ID, under the rights of whoever is to see it.
const WorkItemChangedEvent = "work_item.changed"

// WorkItemEvent is what the consumers of the outbox learn about such an entry.
type WorkItemEvent struct {
	WorkspaceID string `json:"workspaceId"`
	ItemID      string `json:"itemId"`
	ActivityID  string `json:"activityId"`
}

// RecordedActivity names a stored entry in the history of a work item.
type RecordedActivity struct{ ID, ItemID string }

// announceActivities records an event of the kind WorkItemChangedEvent for each of
// activities, inside the transaction that stored them.
func announceActivities(ctx context.Context, w OutboxWriter, outbox *Outbox, workspaceID string, activities []RecordedActivity) error {
	messages := make([]OutboxMessage, len(activities))
	for i, a := range activities {
		payload, err := json.Marshal(WorkItemEvent{WorkspaceID: workspaceID, ItemID: a.ItemID, ActivityID: a.ID})
		if err != nil {
			return err
		}
		messages[i] = OutboxMessage{Kind: WorkItemChangedEvent, Payload: payload}
	}
	return outbox.RecordAll(ctx, w, messages)
}

// recordItemActivity adds an entry about changes to the history of i and announces it.
func (uc WorkItemUsecase) recordItemActivity(ctx context.Context, w WorkItemWriter, kind ActivityKind, i WorkItem, actor Actor, changes []FieldChange) error {
	a, err := newItemActivity(kind, i, actor, changes)
	if err != nil {
		return err
	}
	return uc.recordActivities(ctx, w, i.WorkspaceID, actor, []WorkItemActivity{a})
}

// recordActivities adds activities of the actor, all in one workspace, to the history of their work
// items, announces them and starts the automation rules that wait for them.
func (uc WorkItemUsecase) recordActivities(ctx context.Context, w WorkItemWriter, workspaceID string, actor Actor, activities []WorkItemActivity) error {
	return recordActivities(ctx, w, uc.Outbox, workspaceID, actor, activities)
}

// activityRecorder adds to the history of work items and tells who waits for that.
type activityRecorder interface {
	approvalKeeper
	runPlanner
}

// recordActivities is WorkItemUsecase.recordActivities for other changes of work items. It ends the
// approvals that a change made invalid, so call it once the change is stored.
func recordActivities(ctx context.Context, w activityRecorder, outbox *Outbox, workspaceID string, actor Actor, activities []WorkItemActivity) error {
	if err := w.InsertActivities(ctx, activities); err != nil {
		return err
	}
	recorded := make([]RecordedActivity, len(activities))
	for n, a := range activities {
		recorded[n] = RecordedActivity{a.ID, a.ItemID}
	}
	if err := announceActivities(ctx, w, outbox, workspaceID, recorded); err != nil {
		return err
	}
	if err := startRules(ctx, w, outbox, workspaceID, actor, activities); err != nil {
		return err
	}
	var changed []string
	for _, a := range activities {
		if a.Kind != ItemCreated && len(a.Changes) > 0 {
			changed = append(changed, a.ItemID)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	return reviewApprovals(ctx, w, outbox, workspaceID, actor, StandingQuery{ItemIDs: canonicalIDs(changed)})
}
