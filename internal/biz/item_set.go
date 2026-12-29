package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// An item set is what a cycle and a module have in common: work items of one project that
// people put together, wherever their lists are. The key of the field that tells which sets
// have a work item, such as CyclesField, also says of which kind a set is.

// itemSetReader reads the item sets of a project and decides who finds them.
type itemSetReader interface {
	ProjectReader
	navigationReader
	estimationScaleReader
	projectPartReader
	// VisibleItemSets returns the IDs of the sets of the project that have a work item of
	// which the actor may view the field, also an archived one. A closed cycle has work items
	// that moved to another project since then.
	VisibleItemSets(ctx context.Context, actor Actor, workspaceID, projectID, field string) ([]string, error)
	// TallyItemSets adds up, by the ID of the set, the work items of which the actor may view
	// the field, without the archived ones.
	TallyItemSets(ctx context.Context, actor Actor, workspaceID, projectID, field string) (map[string]ItemTally, error)
}

// projectPartReader reads what reachesPart asks for.
type projectPartReader interface {
	// ViewsWorkItemOf reports whether the actor may view a work item that the project has now,
	// also an archived one.
	ViewsWorkItemOf(ctx context.Context, actor Actor, workspaceID, projectID string) (bool, error)
}

// reachesPart reports whether the actor reaches the project or something in it: a folder, or a
// work item that they may view. Only then they may learn about its item sets. A work item that
// left the project does not lead there. state covers the workspace.
func reachesPart(ctx context.Context, r projectPartReader, state AccessState, actor Actor, projectID string) (bool, error) {
	isProject := func(s NavigationScope) bool { return s.ID == projectID }
	if slices.ContainsFunc(state.navigation(actor.UserID, nil), isProject) {
		return true, nil
	}
	return r.ViewsWorkItemOf(ctx, actor, state.WorkspaceID, projectID)
}

// itemSetPageReader reads the work items of an item set.
type itemSetPageReader interface {
	itemListReader
	// VisibleSetItems returns limit of the work items that the set with id has and of which the
	// actor may view the field, without the archived ones, after offset, the newest first, and
	// how many there are.
	VisibleSetItems(ctx context.Context, actor Actor, workspaceID, field, id string, offset, limit int) ([]WorkItem, int, error)
}

// itemSetWriter changes which work items an item set has.
type itemSetWriter interface {
	navigationReader
	activityRecorder
	// WorkItems and TouchWorkItems are as relationshipWriter describes them.
	WorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
	TouchWorkItems(ctx context.Context, workspaceID string, ids ...string) error
}

// readAsMember runs find on one snapshot, which read opens, with the ID of the workspace if the
// actor is a member.
func readAsMember[R memberWorkspaceReader](ctx context.Context, read func(context.Context, func(R) error) error, actor Actor, workspaceID string, find func(r R, workspaceID string) error) error {
	return read(ctx, func(r R) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		return find(r, workspace.ID)
	})
}

// itemSetViewer is what decides how one user finds the item sets of one kind in a project.
type itemSetViewer struct {
	actor   Actor
	project Project
	field   string
	// limited is set when the user reaches only a part of the project. visible has then the
	// IDs of the sets that they find, and is nil otherwise.
	limited bool
	visible []string
}

// reachItemSets returns how the actor finds the item sets of the project: all of them when
// they reach the project, and otherwise those with a work item that they may view. It returns
// NotFound unless they reach a part of the project, as reachesPart describes.
func reachItemSets(ctx context.Context, r itemSetReader, actor Actor, workspaceID, projectID, field string) (itemSetViewer, error) {
	p, err := r.Project(ctx, workspaceID, projectID)
	if err != nil {
		return itemSetViewer{}, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return itemSetViewer{}, err
	}
	viewer := itemSetViewer{actor: actor, project: p, field: field}
	if state.Decide(actor.UserID, p.ID).Reaches() {
		return viewer, nil
	}
	viewer.limited = true
	reached, err := reachesPart(ctx, r, state, actor, p.ID)
	if err != nil {
		return itemSetViewer{}, err
	}
	if !reached {
		return itemSetViewer{}, NotFound
	}
	if viewer.visible, err = r.VisibleItemSets(ctx, actor, workspaceID, p.ID, field); err != nil {
		return itemSetViewer{}, err
	}
	return viewer, nil
}

// finds reports whether the user finds the item set with id, which the project has.
func (v itemSetViewer) finds(id string) bool { return !v.limited || slices.Contains(v.visible, id) }

// progress returns how far each item set is for the user, by its ID.
func (v itemSetViewer) progress(ctx context.Context, r itemSetReader) (func(id string) ItemProgress, error) {
	scale, err := projectScale(ctx, r, v.project)
	if err != nil {
		return nil, err
	}
	measure := scale.measure()
	tallies, err := r.TallyItemSets(ctx, v.actor, v.project.WorkspaceID, v.project.ID, v.field)
	if err != nil {
		return nil, err
	}
	return func(id string) ItemProgress { return tallies[id].Progress(measure) }, nil
}

// page returns limit of the work items of the item set with id, which the user finds, after
// offset, the newest first, and how many there are. It leaves out the archived ones and those
// of which the user may not view the field.
func (v itemSetViewer) page(ctx context.Context, r itemSetPageReader, id string, offset, limit int) ([]ReachedWorkItem, int, error) {
	items, total, err := r.VisibleSetItems(ctx, v.actor, v.project.WorkspaceID, v.field, id, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	page, err := listWorkItems(ctx, r, v.actor, v.project.WorkspaceID, items)
	return page, total, err
}

// choose returns the work items with ids in the order of their creation, for a change of the
// item sets that have them. It returns, in this order, UnknownSetItem unless each is one of the
// project that the user may view, Forbidden unless they may edit its field, ProjectArchived,
// what requireOpen says about the set, and WorkItemArchived. It needs no right in the whole
// project.
func (v itemSetViewer) choose(ctx context.Context, w itemSetWriter, ids []string, requireOpen func() error) ([]WorkItem, error) {
	reached, err := readItems(ctx, w, v.actor, v.project.WorkspaceID, ids)
	if err != nil {
		return nil, err
	}
	items := make([]WorkItem, len(reached))
	var refused error
	for n, i := range reached {
		if i.ProjectID != v.project.ID || !i.Viewable() {
			return nil, UnknownSetItem
		}
		if !i.edits(v.field) {
			refused = Forbidden
		}
		items[n] = i.WorkItem
	}
	if len(items) < len(ids) {
		return nil, UnknownSetItem
	}
	if refused != nil {
		return nil, refused
	}
	if err := v.project.requireActive(); err != nil {
		return nil, err
	}
	if err := requireOpen(); err != nil {
		return nil, err
	}
	if err := requireUnarchived(items...); err != nil {
		return nil, err
	}
	return items, nil
}

// readItems returns the work items with ids that are not in the Trash, in the order of their
// creation, with the rights of the actor.
func readItems(ctx context.Context, w itemSetWriter, actor Actor, workspaceID string, ids []string) ([]ReachedWorkItem, error) {
	state, err := w.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	items, err := w.WorkItems(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(items, func(a, b WorkItem) int { return strings.Compare(a.ID, b.ID) })
	reached := make([]ReachedWorkItem, len(items))
	for n, i := range items {
		reached[n] = ReachedWorkItem{WorkItem: i, rights: state.DecideOn(actor.UserID, i.resource())}
	}
	return reached, nil
}

// addSetItems adds those of items to an item set that are not among members, which it has. add
// stores them.
func addSetItems(ctx context.Context, w itemSetWriter, outbox *Outbox, actor Actor, items []WorkItem, members []string, add func(ids []string) error) error {
	added := slices.DeleteFunc(slices.Clone(items), func(i WorkItem) bool { return slices.Contains(members, i.ID) })
	if len(added) == 0 {
		return nil
	}
	if err := add(workItemIDs(added)); err != nil {
		return err
	}
	return recordItemSets(ctx, w, outbox, actor, added)
}

// removeSetItem takes the work item out of an item set, which remove stores. It returns NotFound
// unless i is among members, which the set has.
func removeSetItem(ctx context.Context, w itemSetWriter, outbox *Outbox, actor Actor, i WorkItem, members []string, remove func() error) error {
	if !slices.Contains(members, i.ID) {
		return NotFound
	}
	if err := remove(); err != nil {
		return err
	}
	return recordItemSets(ctx, w, outbox, actor, []WorkItem{i})
}

// recordItemSets makes UpdatedAt of the work items later, whose item sets are no longer as in
// before, and tells their histories.
func recordItemSets(ctx context.Context, w itemSetWriter, outbox *Outbox, actor Actor, before []WorkItem) error {
	workspaceID, ids := before[0].WorkspaceID, workItemIDs(before)
	if err := w.TouchWorkItems(ctx, workspaceID, ids...); err != nil {
		return err
	}
	after, err := w.WorkItems(ctx, workspaceID, ids)
	if err != nil {
		return err
	}
	activities := make([]WorkItemActivity, len(after))
	for n, i := range after {
		was := before[slices.Index(ids, i.ID)]
		if activities[n], err = newItemActivity(ItemUpdated, i, actor, itemChanges(was, i)); err != nil {
			return err
		}
	}
	return recordActivities(ctx, w, outbox, workspaceID, actor, activities)
}

// auditRefusal records the event when err refuses the actor. The histories of the work items
// tell the changes.
func auditRefusal(ctx context.Context, audit *Auditor, event AuditEvent, err error) {
	if errors.Is(err, Forbidden) {
		audit.Result(ctx, event, err)
	}
}

// projectLocker locks a project with the people around it and reads it.
type projectLocker interface {
	peopleLocker
	ProjectReader
}

// changeManaged runs change in a transaction, which write opens, with the project. The workspace
// is locked, and so are the users whom the project mentions or people names. It returns Forbidden
// unless the actor, who has to reach the project, holds permission there, and ProjectArchived.
func changeManaged[W projectLocker](ctx context.Context, write func(context.Context, func(W) error) error, actor Actor, workspaceID, projectID, permission string, people []string, change func(w W, p Project) error) error {
	return write(ctx, func(w W) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, projectID, people...)
		if err != nil {
			return err
		}
		p, err := w.Project(ctx, workspace.ID, projectID)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, w, actor, workspace.ID, p.ID, permission); err != nil {
			return err
		}
		if err := p.requireActive(); err != nil {
			return err
		}
		return change(w, p)
	})
}
