package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TrashUsecase deletes projects, folders, lists, work items and pages, brings them back and removes
// them for good. It returns NotFound to anyone who is not a member and for
// something that the actor does not reach, as Decision.Reaches describes. Where
// the actor reaches it without the permission they need, it returns Forbidden. In
// the Trash, the roles decide that were assigned before, as they are now.
type TrashUsecase struct {
	Repo   TrashRepo
	Outbox *Outbox
	Audit  *Auditor
}

// Delete moves the project, folder or list with id to the Trash, with everything
// in it, also what the actor does not reach there. It needs the permission to
// delete the kind. An archived project permits it.
func (uc TrashUsecase) Delete(ctx context.Context, actor Actor, workspaceID string, kind TrashKind, id string) (err error) {
	does := kind.operations()
	details := map[string]any{string(kind) + "_id": strings.ToLower(id)}
	event := AuditEvent{Action: does.auditDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	deletionID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return uc.Repo.WithTrashTransaction(ctx, func(w TrashWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		d := Deletion{ID: deletionID.String(), WorkspaceID: workspace.ID, Kind: kind, DeletedBy: actor.UserID, DeletedAt: time.Now().UTC()}
		var scopeID string
		if kind == TrashedProject {
			p, err := w.Project(ctx, workspace.ID, id)
			if err != nil {
				return err
			}
			d.ProjectID, d.ResourceID, scopeID = p.ID, p.ID, p.ID
		} else {
			n, err := w.Node(ctx, workspace.ID, NodeKind(kind), id)
			if err != nil {
				return err
			}
			d.ProjectID, d.ResourceID, scopeID = n.ProjectID, n.ID, n.ScopeID()
		}
		details["project_id"] = d.ProjectID
		if _, err := requireReached(ctx, w, actor, workspace.ID, scopeID, does.delete); err != nil {
			return err
		}
		if err := w.Trash(ctx, d); err != nil {
			return err
		}
		details["deletion_id"] = d.ID
		return nil
	})
}

// DeleteWorkItem moves the work item with id to the Trash with the sub-items at any depth
// that are not there yet. The actor needs the permission DeleteWorkItem on every one, but no
// view of the work item with id, see ReachedWorkItem.Viewable. An archived work item and an
// archived project permit it. DeleteWorkItem returns NotFound and Forbidden about the work
// item, and then what readAlong does.
func (uc TrashUsecase) DeleteWorkItem(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	details := map[string]any{"item_id": id}
	event := AuditEvent{Action: AuditWorkItemDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	deletionID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return uc.Repo.WithTrashTransaction(ctx, func(w TrashWriter) error {
		workspace, err := lockBranch(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		item, err := w.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		details["project_id"] = item.ProjectID
		if err := RequireActions(ctx, w, actor, workspace.ID, item.resource(), Action{Permission: DeleteWorkItem}); err != nil {
			return err
		}
		along, err := readAlong(ctx, w, actor, workspace.ID, id, DeleteWorkItem, func(BranchItem) bool { return true })
		if err != nil {
			return err
		}
		d := Deletion{ID: deletionID.String(), WorkspaceID: workspace.ID, ProjectID: item.ProjectID, Kind: TrashedWorkItem, ResourceID: item.ID,
			DeletedBy: actor.UserID, DeletedAt: time.Now().UTC()}
		recorded, err := w.TrashWorkItems(ctx, d, append(along, item.ID))
		if err != nil {
			return err
		}
		details["deletion_id"] = d.ID
		return announceActivities(ctx, w, uc.Outbox, workspace.ID, recorded)
	})
}

// DeletePage moves the page with id to the Trash with the pages below it at any depth that are
// not there yet. It needs the permission DeletePage on the page, and returns HiddenSubPages
// unless the actor may also view and delete each one below. An archived project permits it.
func (uc TrashUsecase) DeletePage(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	details := map[string]any{"page_id": id}
	event := AuditEvent{Action: AuditPageDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	deletionID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return uc.Repo.WithTrashTransaction(ctx, func(w TrashWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		page, _, err := RequirePage(ctx, w, actor, workspace.ID, id, DeletePage)
		if err != nil {
			return err
		}
		details["project_id"] = page.ProjectID
		if err := requireDeletableBelow(ctx, w, actor, page); err != nil {
			return err
		}
		details["deletion_id"] = deletionID.String()
		return w.TrashPage(ctx, Deletion{ID: deletionID.String(), WorkspaceID: workspace.ID, ProjectID: page.ProjectID, Kind: TrashedPage,
			ResourceID: page.ID, DeletedBy: actor.UserID, DeletedAt: time.Now().UTC()})
	})
}

// requireDeletableBelow returns HiddenSubPages unless the actor may view and delete every page
// below that is not in the Trash.
func requireDeletableBelow(ctx context.Context, w TrashWriter, actor Actor, page Page) error {
	below, err := w.PagesBelow(ctx, page.WorkspaceID, page.ID)
	if err != nil {
		return err
	}
	state, err := w.ActorWorkspaceAccess(ctx, actor, page.WorkspaceID)
	if err != nil {
		return err
	}
	for _, p := range below {
		// Nobody holds DeletePage without ViewPage.
		if !p.Trashed && !state.DecideOnPage(actor.UserID, p.PageAccess).Allows(DeletePage) {
			return HiddenSubPages
		}
	}
	return nil
}

// Items returns limit of the deletions that the actor may restore or purge after
// offset, the latest first, and how many there are. That needs the permission to
// delete the kind or PurgeTrash.
func (uc TrashUsecase) Items(ctx context.Context, actor Actor, workspaceID string, offset, limit int) (page []TrashItem, total int, err error) {
	err = uc.Repo.WithTrashSnapshot(ctx, func(r TrashSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorTrashAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		days, err := r.TrashRetention(ctx, workspace.ID)
		if err != nil {
			return err
		}
		resources, err := r.TrashedResources(ctx, workspace.ID)
		if err != nil {
			return err
		}
		visible := state.trashItems(actor.UserID, resources, days)
		total = len(visible)
		start := min(offset, total)
		page = visible[start:min(start+limit, total)]
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}

// trashItems returns those of resources that the user reaches and may delete or
// purge. A work item is there even when they lack the right to something that went with it.
// s covers the workspace with its Trash.
func (s AccessState) trashItems(userID string, resources []TrashedResource, days int) []TrashItem {
	// parents tells where the user may restore something to.
	type destination struct {
		projectID string
		kind      TrashKind
	}
	parents := map[destination]bool{}
	for id, scope := range s.Scopes {
		if decision := s.Decide(userID, id); !scope.Trashed && decision.Reaches() {
			for _, kind := range []TrashKind{TrashedFolder, TrashedList, TrashedPage} {
				if decision.Allows(kind.operations().create) {
					parents[destination{s.projectOf(id), kind}] = true
				}
			}
		}
	}
	var items []TrashItem
	for _, r := range resources {
		decision, does := s.decideOnTrashed(userID, r), r.Kind.operations()
		mayDelete, mayPurge := s.mayDelete(userID, r), decision.Allows(PurgeTrash)
		if !s.reaches(userID, r) || !mayDelete && !mayPurge {
			continue
		}
		item := TrashItem{TrashedResource: r, ProjectReached: s.Decide(userID, r.ProjectID).Reaches(), PurgeAt: r.purgeAt(days),
			CanRestore: mayDelete && (r.Kind == TrashedProject || parents[destination{r.ProjectID, r.Kind}]), CanPurge: mayPurge}
		if r.PageAbove != nil && s.DecideOnPage(userID, r.PageAbove.PageAccess).Allows(CreatePage) {
			item.CanRestore = mayDelete
		}
		if r.Kind == TrashedWorkItem {
			item.CanRestore = s.requireTrashedItems(userID, r, does.delete, does.create) == nil
			item.CanPurge = s.requireTrashedItems(userID, r, PurgeTrash) == nil
		}
		items = append(items, item)
	}
	return items
}

// projectOf returns the ID of the project that contains the scope or is it, empty
// for the whole workspace and an unknown scope.
func (s AccessState) projectOf(scopeID string) string {
	// No path is longer than the number of scopes, even if one led in a circle.
	for range s.Scopes {
		scope, found := s.Scopes[scopeID]
		if !found {
			break
		}
		if scope.Kind == ProjectScope {
			return scope.ID
		}
		scopeID = scope.ParentID
	}
	return ""
}

// Restore brings back everything that the deletion took, and nothing else. A
// folder or list returns to its former place, unless parentID names another
// parent: a folder of the same project, or empty for its root. There it becomes the
// last. Its former place is the one between the neighbors that it had, however
// these were ordered since.
//
// Restore needs the permission to delete the kind where it was, and to create it at
// the parent. It returns RestoreParentUnavailable when the parent is in the Trash,
// ProjectArchived, and UnknownParent as Create does and when a project or work item is
// given a parent.
//
// A work item returns to its list with the sub-items that went with it. That needs
// DeleteWorkItem on each and CreateWorkItem at their lists, or fails as requireTrashedItems
// does. It returns RestoreParentUnavailable while the list of one of them is in the Trash.
//
// A page returns as restorePage describes.
func (uc TrashUsecase) Restore(ctx context.Context, actor Actor, workspaceID, deletionID string, parentID *string) (err error) {
	parentID = lowered(parentID)
	return uc.change(ctx, actor, workspaceID, deletionID, AuditTrashRestore, func(w TrashWriter, state AccessState, r TrashedResource, details map[string]any) error {
		if parentID != nil {
			details["parent_id"] = *parentID
		}
		// What a review is about can have changed while the work items were gone.
		returned := StandingQuery{ProjectID: r.ProjectID}
		restore := uc.restorePlace
		if r.Kind == TrashedWorkItem {
			restore, returned = uc.restoreWorkItems, StandingQuery{ItemIDs: r.itemIDs()}
		}
		if r.Kind == TrashedPage {
			// No approval is about a page.
			if !state.mayDelete(actor.UserID, r) {
				return Forbidden
			}
			return uc.restorePage(ctx, w, actor, state, r, parentID)
		}
		if err := restore(ctx, w, actor, state, r, parentID); err != nil {
			return err
		}
		return reviewApprovals(ctx, w, uc.Outbox, r.WorkspaceID, actor, returned)
	})
}

// restorePlace is Restore for a project, a folder and a list. state covers the workspace with its Trash.
func (uc TrashUsecase) restorePlace(ctx context.Context, w TrashWriter, actor Actor, state AccessState, r TrashedResource, parentID *string) error {
	if !state.Decide(actor.UserID, r.scopeID()).Allows(r.Kind.operations().delete) {
		return Forbidden
	}
	if r.Kind == TrashedProject {
		if parentID != nil && *parentID != "" {
			return UnknownParent
		}
		return w.Untrash(ctx, r.Deletion)
	}
	former := r.node()
	returned := former
	if parentID != nil {
		returned.ParentID = *parentID
	}
	if err := state.requireRestorable(actor.UserID, returned); err != nil {
		return err
	}
	project, err := w.Project(ctx, r.WorkspaceID, r.ProjectID)
	if err != nil {
		return err
	}
	if err := project.requireActive(); err != nil {
		return err
	}
	if err := w.Untrash(ctx, r.Deletion); err != nil {
		return err
	}
	if returned.ParentID == former.ParentID {
		return nil
	}
	nodes, err := w.Nodes(ctx, r.WorkspaceID, r.ProjectID)
	if err != nil {
		return err
	}
	var siblings []string
	for _, n := range nodes {
		if n.HolderID() == returned.HolderID() {
			siblings = append(siblings, n.ID)
		}
	}
	return w.PlaceNode(ctx, returned, append(siblings, returned.ID))
}

// restoreWorkItems is Restore for a TrashedWorkItem. state covers the workspace with its
// Trash.
func (uc TrashUsecase) restoreWorkItems(ctx context.Context, w TrashWriter, actor Actor, state AccessState, r TrashedResource, parentID *string) error {
	does := r.Kind.operations()
	if err := state.requireTrashedItems(actor.UserID, r, does.delete, does.create); err != nil {
		return err
	}
	if parentID != nil && *parentID != "" {
		return UnknownParent
	}
	if slices.ContainsFunc(r.Items, func(i TrashedItem) bool { return i.ListTrashed }) {
		return RestoreParentUnavailable
	}
	project, err := w.Project(ctx, r.WorkspaceID, r.ProjectID)
	if err != nil {
		return err
	}
	if err := project.requireActive(); err != nil {
		return err
	}
	recorded, err := w.UntrashWorkItems(ctx, r.Deletion, actor.UserID, time.Now().UTC())
	if err != nil {
		return err
	}
	return announceActivities(ctx, w, uc.Outbox, r.WorkspaceID, recorded)
}

// restorePage is Restore for a TrashedPage, which the actor may delete. The parent can be another
// page or a folder, both of the same project. The page needs the same rights there as
// PageUsecase.Move asks for. state covers the workspace with its Trash.
func (uc TrashUsecase) restorePage(ctx context.Context, w TrashWriter, actor Actor, state AccessState, r TrashedResource, parentID *string) error {
	if state.Scopes[r.ProjectID].Trashed {
		return RestoreParentUnavailable
	}
	inside := r.Page.Place()
	if parentID != nil {
		switch scope, isScope := state.Scopes[*parentID]; {
		case *parentID == "":
			inside = PagePlace{ProjectResource, r.ProjectID}
		case isScope && scope.Kind == FolderScope:
			inside = PagePlace{FolderResource, scope.ID}
		default:
			inside = PagePlace{PageResource, *parentID}
		}
	}
	former, trashed := inside == r.Page.Place(), state.Scopes[inside.ID].Trashed
	if former && inside.Kind == PageResource {
		_, err := w.Page(ctx, r.WorkspaceID, inside.ID)
		trashed = errors.Is(err, NotFound)
		if err != nil && !trashed {
			return err
		}
	}
	if trashed && (former || state.Decide(actor.UserID, inside.ID).Reaches()) {
		return RestoreParentUnavailable
	}
	holder, err := requirePagePlace(ctx, w, actor, r.WorkspaceID, inside)
	switch {
	case errors.Is(err, UnknownPagePlace) && former:
		return Forbidden
	case errors.Is(err, UnknownPagePlace), err == nil && holder.ProjectID != r.ProjectID:
		return UnknownParent
	case err != nil:
		return err
	}
	if err := requireActiveProject(ctx, w, r.WorkspaceID, r.ProjectID); err != nil {
		return err
	}
	returned := r.Page.in(holder)
	rights := state.DecideOnPage(actor.UserID, r.Page.PageAccess)
	if err := requirePageMove(ctx, w, actor, *r.Page, rights, returned.PageAccess); err != nil {
		return err
	}
	if err := w.UntrashPage(ctx, r.Deletion); err != nil {
		return err
	}
	if former {
		return nil
	}
	siblings, err := w.SiblingPages(ctx, r.WorkspaceID, inside)
	if err != nil {
		return err
	}
	var ids []string
	for _, p := range siblings {
		ids = append(ids, p.ID)
	}
	return w.PlacePage(ctx, returned, append(ids, returned.ID))
}

// requireRestorable returns nil when the user may restore n to its ParentID. s
// covers the workspace with its Trash. It fails as TrashUsecase.Restore describes.
func (s AccessState) requireRestorable(userID string, n Node) error {
	if s.Scopes[n.ProjectID].Trashed {
		return RestoreParentUnavailable
	}
	decision := s.Decide(userID, n.HolderID())
	if n.ParentID != "" {
		scope := s.Scopes[n.ParentID]
		if scope.Kind != FolderScope || s.projectOf(scope.ID) != n.ProjectID || !decision.Reaches() {
			return UnknownParent
		}
		if scope.Trashed {
			return RestoreParentUnavailable
		}
	}
	if !decision.Reaches() || !decision.Allows(n.Kind.operations().create) {
		return Forbidden
	}
	return nil
}

// Purge removes what the deletion took for good, and everything else that is
// still in it. It needs PurgeTrash there. With a work item go only the sub-items that went
// to the Trash with it, on which PurgeTrash and the view are needed too, or it fails as
// requireTrashedItems does. A work item elsewhere that loses its parent becomes top-level.
func (uc TrashUsecase) Purge(ctx context.Context, actor Actor, workspaceID, deletionID string) error {
	return uc.change(ctx, actor, workspaceID, deletionID, AuditTrashPurge, func(w TrashWriter, state AccessState, r TrashedResource, _ map[string]any) error {
		if r.Kind == TrashedWorkItem {
			if err := state.requireTrashedItems(actor.UserID, r, PurgeTrash); err != nil {
				return err
			}
		} else if !state.Decide(actor.UserID, r.scopeID()).Allows(PurgeTrash) {
			return Forbidden
		}
		return uc.purge(ctx, w, r.Deletion, actor.UserID)
	})
}

// purge removes what d deleted in the name of the user with actorID, empty for nobody, and
// tells the work items that lose their parent. Others lose what they refer to, which can end approvals.
func (uc TrashUsecase) purge(ctx context.Context, w TrashWriter, d Deletion, actorID string) error {
	freed, err := w.EndParents(ctx, d, actorID, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := announceActivities(ctx, w, uc.Outbox, d.WorkspaceID, freed); err != nil {
		return err
	}
	if err := w.Purge(ctx, d); err != nil {
		return err
	}
	return reviewReferences(ctx, w, uc.Outbox, d.WorkspaceID, Actor{UserID: actorID}, []FieldType{WorkItemsField})
}

// change applies a change to the deletion with id, which the actor reaches, and
// records it as action. apply checks the rights and can add to the details.
func (uc TrashUsecase) change(ctx context.Context, actor Actor, workspaceID, id string, action AuditAction, apply func(TrashWriter, AccessState, TrashedResource, map[string]any) error) (err error) {
	event := AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"deletion_id": strings.ToLower(id)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithTrashTransaction(ctx, func(w TrashWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		r, err := w.TrashedResource(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		event.Details = r.details()
		state, err := w.ActorTrashAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		if !state.reaches(actor.UserID, r) {
			return NotFound
		}
		return apply(w, state, r, event.Details)
	})
}

// Retention returns to a member how many days the workspace keeps what was deleted.
func (uc TrashUsecase) Retention(ctx context.Context, userID, workspaceID string) (days int, err error) {
	err = uc.Repo.WithTrashSnapshot(ctx, func(r TrashSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		days, err = r.TrashRetention(ctx, workspace.ID)
		return err
	})
	return days, err
}

// SetRetention makes the workspace keep what was deleted for days, also what is in
// the Trash already. It needs PurgeTrash in the whole workspace.
func (uc TrashUsecase) SetRetention(ctx context.Context, actor Actor, workspaceID string, days int) (err error) {
	event := AuditEvent{Action: AuditTrashSettingsUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"retention_days": days}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithTrashTransaction(ctx, func(w TrashWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, PurgeTrash)
		if err != nil {
			return err
		}
		return w.SetTrashRetention(ctx, workspace.ID, days)
	})
}

// Expire purges the deletion with id if its retention is over, in nobody's name,
// and reports whether it did. It decides by what is stored when it runs, so running
// it early, twice or for an unknown ID does nothing.
func (uc TrashUsecase) Expire(ctx context.Context, id string) (purged bool, err error) {
	var expired Deletion
	err = uc.Repo.WithTrashTransaction(ctx, func(w TrashWriter) error {
		workspaceID, err := w.DeletionWorkspace(ctx, id)
		if err != nil {
			return err
		}
		people, err := w.PeopleAround(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if err := w.LockUsers(ctx, people...); err != nil {
			return err
		}
		if err := w.LockWorkspaceForCleanup(ctx, workspaceID); err != nil {
			return err
		}
		r, err := w.TrashedResource(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		days, err := w.TrashRetention(ctx, workspaceID)
		if err != nil {
			return err
		}
		if time.Now().Before(r.purgeAt(days)) {
			return nil
		}
		expired, purged = r.Deletion, true
		return uc.purge(ctx, w, r.Deletion, "")
	})
	if errors.Is(err, NotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if purged {
		uc.Audit.Result(ctx, AuditEvent{Action: AuditTrashExpire, TargetType: TargetWorkspace, TargetID: expired.WorkspaceID, Details: expired.details()}, nil)
	}
	return purged, nil
}
