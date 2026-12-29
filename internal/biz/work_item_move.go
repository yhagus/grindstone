package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// MovedItem names a work item to move. From is the UpdatedAt that the actor saw, and zero
// in a preview, which compares nothing.
type MovedItem struct {
	ID   string
	From time.Time
}

// WorkItemMove asks to move work items to the list with ListID.
type WorkItemMove struct {
	// Revision is that of the MoveImpact that the actor saw.
	Revision, ListID string
	Items            []MovedItem
	// StatusReplacements and TypeReplacements name each status and type of the impact once.
	StatusReplacements []StatusReplacement
	TypeReplacements   []TypeReplacement
	// FieldValues are for the work items that lack one, by the key of a custom field, as
	// encoding/json reads them.
	FieldValues map[string]FieldValue
	// AcceptsLoss accepts what the impact says that work items lose.
	AcceptsLoss bool
}

// TypeReplacement asks to give the work items of one type another one.
type TypeReplacement struct{ TypeID, ReplacementID string }

// canonical returns m with its IDs as PostgreSQL writes them.
func (m WorkItemMove) canonical() WorkItemMove {
	m.ListID, m.Items = strings.ToLower(m.ListID), slices.Clone(m.Items)
	for n := range m.Items {
		m.Items[n].ID = strings.ToLower(m.Items[n].ID)
	}
	m.StatusReplacements, m.TypeReplacements = loweredReplacements(m.StatusReplacements), slices.Clone(m.TypeReplacements)
	for n, t := range m.TypeReplacements {
		m.TypeReplacements[n] = TypeReplacement{strings.ToLower(t.TypeID), strings.ToLower(t.ReplacementID)}
	}
	return m
}

func (m WorkItemMove) itemIDs() []string {
	ids := make([]string, len(m.Items))
	for n, i := range m.Items {
		ids[n] = i.ID
	}
	return ids
}

// movedItemReader reads work items to move.
type movedItemReader interface {
	// DetailedWorkItems returns those with ids of the workspace with their custom fields, in
	// the order of their creation. One in the Trash is not among them. It does not ask
	// whether the caller may see them.
	DetailedWorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
}

// moveReader reads what decides about a move.
type moveReader interface {
	newItemReader
	navigationReader
	movedItemReader
	hierarchyReader
}

// workItemMover changes the place of work items.
type workItemMover interface {
	movedItemReader
	// LeaveSubItems makes each work item top-level that is directly below one of those with
	// ids and is not among them. Each gets a later UpdatedAt and an entry in its history.
	LeaveSubItems(ctx context.Context, workspaceID string, ids []string, actorID string, at time.Time) ([]RecordedActivity, error)
	// LeaveCycles ends the memberships of the work items with ids in cycles that are not
	// closed.
	LeaveCycles(ctx context.Context, workspaceID string, ids []string, actorID string, at time.Time) error
	// MoveWorkItems puts items into the list, as they are to be afterwards except for their
	// custom fields. Their assignees have to be among the present ones, and they lose the
	// labels and modules of another project. In another project each gets its former key there, or else the
	// next one. Their other keys keep leading to them.
	MoveWorkItems(ctx context.Context, to Node, items []WorkItem) error
}

// planMove returns what m means, apart from the decisions in it. The preview and the move
// both start here, so they cannot disagree. It returns what requireMovable and
// findNewItemPlace do, WorkItemChanged, ProjectArchived for either end, WorkItemArchived, ListWithoutWorkflow,
// InvalidMoveTarget and what addSubItems and requireParentsUnarchived do, in this order.
func planMove(ctx context.Context, r moveReader, actor Actor, workspaceID string, m WorkItemMove) (movePlan, error) {
	p := movePlan{actor: actor, moving: map[string]bool{}}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return movePlan{}, err
	}
	named, err := r.DetailedWorkItems(ctx, workspaceID, m.itemIDs())
	if err != nil {
		return movePlan{}, err
	}
	if len(named) < len(m.Items) {
		return movePlan{}, NotFound
	}
	p.access = state
	movable, err := requireMovable(state, actor, named)
	if err != nil {
		return movePlan{}, err
	}
	p.add(movable)
	var unavailable error
	p.to, unavailable = findNewItemPlace(ctx, r, actor, workspaceID, m.ListID, NewWorkItem{})
	if unavailable != nil && !errors.Is(unavailable, ProjectArchived) && !errors.Is(unavailable, ListWithoutWorkflow) {
		return movePlan{}, unavailable
	}
	if !m.startsFrom(named) {
		return movePlan{}, WorkItemChanged
	}
	// One below them that is archived comes along as it is.
	if err := requireChangeable(ctx, r, named...); err != nil {
		return movePlan{}, err
	}
	if unavailable != nil {
		return movePlan{}, unavailable
	}
	if slices.ContainsFunc(named, func(i WorkItem) bool { return i.ListID == p.to.list.ID }) {
		return movePlan{}, InvalidMoveTarget
	}
	if err := p.addSubItems(ctx, r); err != nil {
		return movePlan{}, err
	}
	if err := p.requireParentsUnarchived(ctx, r); err != nil {
		return movePlan{}, err
	}
	return p, p.weigh(ctx, r)
}

// requireParentsUnarchived returns WorkItemArchived when the move would take a sub-item from
// an archived work item that stays, because that is read only.
func (p *movePlan) requireParentsUnarchived(ctx context.Context, r movedItemReader) error {
	var left []string
	for _, i := range p.items {
		if i.ProjectID != p.to.project.ID && i.Parent.ID != "" && !p.moves(i.Parent.ID) {
			left = append(left, i.Parent.ID)
		}
	}
	if len(left) == 0 {
		return nil
	}
	parents, err := r.DetailedWorkItems(ctx, p.to.list.WorkspaceID, left)
	if err != nil {
		return err
	}
	return requireUnarchived(parents...)
}

// addSubItems adds what is below the work items of p that leave their project. It returns
// what requireMovable does about those that the actor may view, and MoveHiddenSubItems when
// there is another one.
func (p *movePlan) addSubItems(ctx context.Context, r moveReader) error {
	below, err := r.Descendants(ctx, p.to.list.WorkspaceID, p.leaving())
	if err != nil {
		return err
	}
	below = slices.DeleteFunc(below, func(id string) bool { return p.moves(id) })
	items, err := r.DetailedWorkItems(ctx, p.to.list.WorkspaceID, below)
	if err != nil {
		return err
	}
	visible := slices.DeleteFunc(slices.Clone(items), func(i WorkItem) bool {
		return !p.access.DecideOn(p.actor.UserID, i.resource()).Allows(ViewWorkItem)
	})
	added, err := requireMovable(p.access, p.actor, visible)
	if err != nil {
		return err
	}
	if len(visible) < len(items) {
		return MoveHiddenSubItems
	}
	p.add(added)
	return nil
}

// startsFrom reports whether items, which m names, are as the actor saw them.
func (m WorkItemMove) startsFrom(items []WorkItem) bool {
	return !slices.ContainsFunc(m.Items, func(seen MovedItem) bool {
		at := slices.IndexFunc(items, func(i WorkItem) bool { return i.ID == seen.ID })
		return !seen.From.IsZero() && !sameRevision(seen.From, items[at].UpdatedAt)
	})
}

// requireMovable returns items with the rights of the actor, who has to view each of them and
// may edit its list. It needs the view, because what a move asks tells what the work items
// have. It returns NotFound when the actor holds neither for one of them, and Forbidden when
// they hold only one of the two.
func requireMovable(state AccessState, actor Actor, items []WorkItem) ([]movingItem, error) {
	leaving := WorkItemChange{Fields: []string{ListField}}.Actions()
	reached := make([]movingItem, len(items))
	var refused error
	for n, i := range items {
		reached[n].ReachedWorkItem = ReachedWorkItem{WorkItem: i, rights: state.DecideOn(actor.UserID, i.resource())}
		err := reached[n].rights.requireAll(leaving)
		switch {
		case err != nil && !reached[n].Viewable():
			return nil, NotFound
		case err != nil || !reached[n].Viewable():
			refused = Forbidden
		}
	}
	return reached, refused
}

// PreviewMove returns what m, of which only the list and the IDs count, would ask for and take
// away. It fails as planMove does.
func (uc WorkItemUsecase) PreviewMove(ctx context.Context, actor Actor, workspaceID string, m WorkItemMove) (impact MoveImpact, err error) {
	m = m.canonical()
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := planMove(ctx, r, actor, workspace.ID, m)
		impact = p.impact
		return err
	})
	if err != nil {
		return MoveImpact{}, err
	}
	return impact, nil
}

// Move puts work items into another list, all of them or none, and returns those that m names
// in their order with the number of all that moved. In another project their sub-items come
// along, and what was above them stays. The actor needs what requireMovable asks for, and
// CreateWorkItem at the destination. The history of each gets one entry, and an outbox event
// announces it. Move returns what requireBounded does, as RefusedMoveValues, what planMove
// and requireFillable do, ImpactChanged, and what decided does.
func (uc WorkItemUsecase) Move(ctx context.Context, actor Actor, workspaceID string, m WorkItemMove) (saved []ReachedWorkItem, count int, err error) {
	m = m.canonical()
	event := AuditEvent{Action: AuditWorkItemMove, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"list_id": m.ListID, "item_ids": m.itemIDs()}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	if refused, oversized := errors.AsType[RefusedValues](requireBounded(m.FieldValues)); oversized {
		return nil, 0, RefusedMoveValues(refused)
	}
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockForMove(ctx, w, actor, workspaceID, m)
		if err != nil {
			return err
		}
		p, err := planMove(ctx, w, actor, workspace.ID, m)
		if err != nil {
			return err
		}
		if err := p.requireFillable(m.FieldValues); err != nil {
			return err
		}
		if m.Revision != p.impact.Revision {
			return ImpactChanged
		}
		after, err := p.decided(ctx, w, m)
		if err != nil {
			return err
		}
		// Only what is in the Trash stays below them, and it belongs to the project.
		now := time.Now().UTC()
		left, err := w.LeaveSubItems(ctx, workspace.ID, p.leaving(), actor.UserID, now)
		if err != nil {
			return err
		}
		if err := announceActivities(ctx, w, uc.Outbox, workspace.ID, left); err != nil {
			return err
		}
		if err := w.LeaveCycles(ctx, workspace.ID, p.leaving(), actor.UserID, now); err != nil {
			return err
		}
		if err := w.MoveWorkItems(ctx, p.to.list, after); err != nil {
			return err
		}
		values := make([]ChangedValues, len(after))
		for n, i := range p.items {
			values[n].Item = after[n]
			for _, c := range customChanges(i.WorkItem, after[n]) {
				values[n].Keys = append(values[n].Keys, c.Field)
			}
		}
		if err := w.SaveFieldValues(ctx, workspace.ID, values...); err != nil {
			return err
		}
		if err := uc.recordMove(ctx, w, actor, p, after); err != nil {
			return err
		}
		count = len(after)
		saved, err = readMoved(ctx, w, actor, workspace.ID, m.itemIDs())
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return saved, count, nil
}

// lockForMove is lockAround for the projects at both ends of a move.
func lockForMove(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID string, m WorkItemMove) (Workspace, error) {
	// A work item that goes elsewhere before the lock fails the comparison with what the
	// actor saw.
	people, err := peopleAroundItems(ctx, w, workspaceID, m.itemIDs())
	if err != nil {
		return Workspace{}, err
	}
	return lockAround(ctx, w, actor, workspaceID, m.ListID, append(people, namedIDs(m.FieldValues)...)...)
}

// peopleAroundItems is peopleLocker.PeopleAround for the projects of the work items with ids.
func peopleAroundItems(ctx context.Context, w WorkItemWriter, workspaceID string, ids []string) ([]string, error) {
	items, err := w.WorkItems(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	var projects, people []string
	for _, i := range items {
		projects = append(projects, i.ProjectID)
	}
	for _, id := range canonicalIDs(projects) {
		around, err := w.PeopleAround(ctx, workspaceID, id)
		if err != nil {
			return nil, err
		}
		people = append(people, around...)
	}
	return people, nil
}

// readMoved returns the work items with ids in this order, with what the actor may do with
// them now.
func readMoved(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID string, ids []string) ([]ReachedWorkItem, error) {
	items, err := w.WorkItems(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(items, func(a, b WorkItem) int { return slices.Index(ids, a.ID) - slices.Index(ids, b.ID) })
	return listWorkItems(ctx, w, actor, workspaceID, items)
}

// recordMove tells the history of the work items of p, which are now like after, and of the
// parents that they left. One entry of a work item has everything that changed.
func (uc WorkItemUsecase) recordMove(ctx context.Context, w WorkItemWriter, actor Actor, p movePlan, after []WorkItem) error {
	workspaceID := p.to.list.WorkspaceID
	places := map[string]itemPlace{}
	stored, err := w.WorkItems(ctx, workspaceID, workItemIDs(after))
	if err != nil {
		return err
	}
	keys := map[string]string{}
	for _, i := range stored {
		keys[i.ID] = i.Key
	}
	var activities []WorkItemActivity
	record := func(kind ActivityKind, i WorkItem, changes []FieldChange) error {
		a, err := newItemActivity(kind, i, actor, changes)
		activities = append(activities, a)
		return err
	}
	var left []string
	for n, was := range p.items {
		from, known := places[was.ListID]
		if !known {
			if from, err = findItemPlace(ctx, w, workspaceID, was.ListID); err != nil {
				return err
			}
			places[was.ListID] = from
		}
		changes := placeChanges(from, p.to.itemPlace)
		if key := keys[was.ID]; key != was.Key {
			changes = append(changes, FieldChange{Field: KeyField, Before: was.Key, After: key})
		}
		if err := record(ItemMoved, after[n], append(changes, itemChanges(was.WorkItem, after[n])...)); err != nil {
			return err
		}
		if was.Parent.ID == after[n].Parent.ID {
			continue
		}
		left = append(left, was.Parent.ID)
		if err := record(ItemParentChanged, WorkItem{ID: was.Parent.ID, WorkspaceID: workspaceID}, []FieldChange{{Field: SubItemsField, Before: was.reference()}}); err != nil {
			return err
		}
	}
	if err := w.TouchWorkItems(ctx, workspaceID, left...); err != nil {
		return err
	}
	if err := uc.recordActivities(ctx, w, workspaceID, actor, activities); err != nil {
		return err
	}
	var elsewhere []string
	for n, was := range p.items {
		if was.Status.ID != after[n].Status.ID {
			elsewhere = append(elsewhere, was.ID)
		}
	}
	if len(elsewhere) == 0 {
		return nil
	}
	// Only a list with another workflow changes the status.
	return dropApprovals(ctx, w, uc.Outbox, workspaceID, actor, StandingQuery{ItemIDs: elsewhere}, TransitionGone, nil)
}

func workItemIDs(items []WorkItem) []string {
	ids := make([]string, len(items))
	for n, i := range items {
		ids[n] = i.ID
	}
	return ids
}

// placeChanges returns the list and, when it is another one, the project.
func placeChanges(from, to itemPlace) []FieldChange {
	changes := []FieldChange{{Field: ListField, Before: NamedReference{from.list.ID, from.list.Name}, After: NamedReference{to.list.ID, to.list.Name}}}
	if from.project.ID != to.project.ID {
		changes = append(changes, FieldChange{Field: ProjectField, Before: NamedReference{from.project.ID, from.project.Name}, After: NamedReference{to.project.ID, to.project.Name}})
	}
	return changes
}
