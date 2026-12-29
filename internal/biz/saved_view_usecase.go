package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SavedViewUsecase shows and changes the saved views of a workspace. A place exists for
// whoever reaches it, as Decision.Reaches describes, and the workspace itself for every
// member. They find its shared views and their own there and can add both. The place, and a
// view there, is NotFound to anybody else, and so is a personal view of somebody else.
//
// The owner changes a view. So does, for a shared one, whoever may update its place. Others
// who find it get Forbidden. A change in a project that is set aside returns ProjectArchived.
// The audit trail records what happens to shared views. A personal one is nobody else's
// business.
type SavedViewUsecase struct {
	Repo  SavedViewRepo
	Audit *Auditor
}

// foundPlace is a ViewPlace that the actor reaches.
type foundPlace struct {
	ViewPlace
	// project is the one around a folder or list too. It is the zero value, which is active,
	// for the workspace.
	project Project
	// manages is set when the actor may update the place.
	manages bool
	viewer  viewReader
}

// findPlace returns NotFound unless the actor, a member, reaches the place.
func findPlace(ctx context.Context, r viewPlaceReader, actor Actor, workspaceID string, place ViewPlace) (foundPlace, error) {
	found := foundPlace{ViewPlace: place}
	projectID, scopeID, permission := place.ProjectID, workspaceID, UpdateWorkspace
	switch {
	case place.ProjectID != "":
		scopeID, permission = place.ProjectID, UpdateProject
	case place.FolderID != "" || place.ListID != "":
		kind, id := FolderNode, place.FolderID
		if place.ListID != "" {
			kind, id = ListNode, place.ListID
		}
		n, err := r.Node(ctx, workspaceID, kind, id)
		if err != nil {
			return foundPlace{}, err
		}
		projectID, scopeID, permission = n.ProjectID, n.ScopeID(), kind.operations().update
	}
	if projectID != "" {
		var err error
		if found.project, err = r.Project(ctx, workspaceID, projectID); err != nil {
			return foundPlace{}, err
		}
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return foundPlace{}, err
	}
	decision := state.Decide(actor.UserID, scopeID)
	if scopeID != workspaceID && !decision.Reaches() {
		return foundPlace{}, NotFound
	}
	found.manages = decision.Allows(permission)
	custom, err := r.CustomFields(ctx, workspaceID)
	if err != nil {
		return foundPlace{}, err
	}
	kinds, err := r.RelationshipKinds(ctx, workspaceID)
	if err != nil {
		return foundPlace{}, err
	}
	// Whether a definition is valid depends neither on the time zone nor on the week.
	viewer := queryViewer{userID: actor.UserID, access: state, fields: usableFields(state, actor.UserID, custom), now: time.Now().UTC()}
	found.viewer = viewReader{queryViewer: viewer, kinds: kinds}
	return found, nil
}

// permits reports whether the actor may change v, which is in p and which they found.
func (p foundPlace) permits(v SavedView) bool {
	return v.OwnerID == p.viewer.userID || v.Shared && p.manages
}

// reached returns v, which is in p, as the actor finds it.
func (p foundPlace) reached(v SavedView) ReachedView {
	return ReachedView{SavedView: v, Problems: p.viewer.problems(v.Definition), Editable: p.permits(v)}
}

// views returns those that the actor finds in p, in their order.
func (p foundPlace) views(ctx context.Context, r savedViewReader, workspaceID string) ([]ReachedView, error) {
	views, err := r.SavedViews(ctx, workspaceID, p.viewer.userID, p.ViewPlace)
	if err != nil {
		return nil, err
	}
	order, err := r.SavedViewOrder(ctx, workspaceID, p.viewer.userID, p.ViewPlace)
	if err != nil {
		return nil, err
	}
	arrange(views, order)
	found := make([]ReachedView, len(views))
	for i, v := range views {
		found[i] = p.reached(v)
	}
	return found, nil
}

// Views returns the views that the actor finds in the place, in their own order. Those that
// they did not arrange come last, the oldest first. It returns AmbiguousPlace and MisplacedMyWork.
func (uc SavedViewUsecase) Views(ctx context.Context, actor Actor, workspaceID string, place ViewPlace) (views []ReachedView, err error) {
	if place, err = place.canonical(); err != nil {
		return nil, err
	}
	err = uc.Repo.WithSavedViewSnapshot(ctx, func(r SavedViewSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := findPlace(ctx, r, actor, workspace.ID, place)
		if err != nil {
			return err
		}
		views, err = p.views(ctx, r, workspace.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return views, nil
}

// View returns the view with id as it was saved, whatever became of what it names.
func (uc SavedViewUsecase) View(ctx context.Context, actor Actor, workspaceID, id string) (ReachedView, error) {
	var found ReachedView
	err := uc.Repo.WithSavedViewSnapshot(ctx, func(r SavedViewSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		v, err := r.SavedView(ctx, workspace.ID, actor.UserID, id)
		if err != nil {
			return err
		}
		p, err := findPlace(ctx, r, actor, workspace.ID, v.Place)
		if err != nil {
			return err
		}
		found = p.reached(v)
		return nil
	})
	if err != nil {
		return ReachedView{}, err
	}
	return found, nil
}

// Create adds v for the actor. Only its place, name, visibility, layout and definition count.
// It returns AmbiguousPlace, MisplacedMyWork, SharedMyWork, ChoiceLimit, UnstorableDefinition and RefusedDefinition.
func (uc SavedViewUsecase) Create(ctx context.Context, actor Actor, workspaceID string, v SavedView) (_ ReachedView, err error) {
	event := AuditEvent{Action: AuditSavedViewCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"name": v.Name}}
	v.Place.describe(event.Details)
	defer func() {
		if v.Shared {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	if v.Place, err = v.Place.canonical(); err != nil {
		return ReachedView{}, err
	}
	if v.Place.MyWork && v.Shared {
		return ReachedView{}, SharedMyWork
	}
	var saved ReachedView
	err = uc.Repo.WithSavedViewTransaction(ctx, func(w SavedViewWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		p, err := findPlace(ctx, w, actor, workspace.ID, v.Place)
		if err != nil {
			return err
		}
		if err := p.project.requireActive(); err != nil {
			return err
		}
		if err := p.viewer.requireUsable(v.Definition, SavedViewDefinition{}); err != nil {
			return err
		}
		v.WorkspaceID = workspace.ID
		saved, err = p.insert(ctx, w, v)
		return err
	})
	if err != nil {
		return ReachedView{}, err
	}
	event.Details["view_id"] = saved.ID
	return saved, nil
}

// insert adds v to p as a view of the actor and returns it. It returns ChoiceLimit.
func (p foundPlace) insert(ctx context.Context, w SavedViewWriter, v SavedView) (ReachedView, error) {
	shared, personal, err := w.CountSavedViews(ctx, v.WorkspaceID, p.viewer.userID, p.ViewPlace)
	if err != nil {
		return ReachedView{}, err
	}
	if shared+personal >= maxSavedViews {
		return ReachedView{}, ChoiceLimit
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedView{}, err
	}
	v.ID, v.OwnerID = id.String(), p.viewer.userID
	if err := w.InsertSavedView(ctx, v); err != nil {
		return ReachedView{}, err
	}
	saved, err := w.SavedView(ctx, v.WorkspaceID, p.viewer.userID, v.ID)
	return p.reached(saved), err
}

// Duplicate adds a personal view of the actor that is like the one with id, for the same
// place. An empty name keeps the former one. A part that the actor cannot use comes along,
// because they could read it already. It returns ChoiceLimit.
func (uc SavedViewUsecase) Duplicate(ctx context.Context, actor Actor, workspaceID, id, name string) (ReachedView, error) {
	var saved ReachedView
	err := uc.Repo.WithSavedViewTransaction(ctx, func(w SavedViewWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		v, err := w.SavedView(ctx, workspace.ID, actor.UserID, id)
		if err != nil {
			return err
		}
		p, err := findPlace(ctx, w, actor, workspace.ID, v.Place)
		if err != nil {
			return err
		}
		if err := p.project.requireActive(); err != nil {
			return err
		}
		v.Shared = false
		if name != "" {
			v.Name = name
		}
		saved, err = p.insert(ctx, w, v)
		return err
	})
	if err != nil {
		return ReachedView{}, err
	}
	return saved, nil
}

// SavedViewPatch holds the changes of a view. Nil leaves a field as it is.
type SavedViewPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From   time.Time
	Name   *string
	Shared *bool
	Layout *ViewLayout
	// Definition replaces the whole former one.
	Definition *SavedViewDefinition
}

// details lists the changes that patch requests for the audit trail.
func (patch SavedViewPatch) details(viewID string) map[string]any {
	details := map[string]any{"view_id": viewID}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Shared != nil {
		details["shared"] = *patch.Shared
	}
	if patch.Layout != nil {
		details["layout"] = string(*patch.Layout)
	}
	if patch.Definition != nil {
		details["definition_changed"] = true
	}
	return details
}

// Update applies patch to the view with id. The view stays that of its owner, so an actor who
// ends the sharing of somebody else's view does not find it any more. Update returns
// SavedViewChanged when the view is no longer as the patch started from, ViewWithoutOwner, SharedMyWork,
// UnstorableDefinition and RefusedDefinition, and ChoiceLimit when the place has no room for
// one more shared view.
func (uc SavedViewUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch SavedViewPatch) (_ ReachedView, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditSavedViewUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: patch.details(id)}
	concernsOthers := patch.Shared != nil && *patch.Shared
	defer func() {
		if concernsOthers {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	var saved ReachedView
	err = uc.change(ctx, actor, workspaceID, id, &concernsOthers, func(w SavedViewWriter, p foundPlace, v SavedView) error {
		if !sameRevision(patch.From, v.UpdatedAt) {
			return SavedViewChanged
		}
		if patch.Shared != nil && *patch.Shared != v.Shared {
			if err := p.requireShareable(ctx, w, v); err != nil {
				return err
			}
		}
		if patch.Definition != nil {
			if err := p.viewer.requireUsable(*patch.Definition, v.Definition); err != nil {
				return err
			}
		}
		replace(&v.Name, patch.Name)
		replace(&v.Shared, patch.Shared)
		replace(&v.Layout, patch.Layout)
		replace(&v.Definition, patch.Definition)
		if err := w.UpdateSavedView(ctx, v); err != nil {
			return err
		}
		finder := actor.UserID
		if !v.Shared {
			finder = v.OwnerID
		}
		stored, err := w.SavedView(ctx, v.WorkspaceID, finder, v.ID)
		saved = p.reached(stored)
		return err
	})
	if err != nil {
		return ReachedView{}, err
	}
	return saved, nil
}

// requireShareable returns ViewWithoutOwner, SharedMyWork or ChoiceLimit when v, which is in p,
// cannot become personal or shared, whichever it is not.
func (p foundPlace) requireShareable(ctx context.Context, w SavedViewWriter, v SavedView) error {
	if !v.Shared {
		if v.Place.MyWork {
			return SharedMyWork
		}
		shared, _, err := w.CountSavedViews(ctx, v.WorkspaceID, v.OwnerID, v.Place)
		if err == nil && shared >= maxSavedViews {
			return ChoiceLimit
		}
		return err
	}
	if v.OwnerID == "" {
		return ViewWithoutOwner
	}
	member, err := w.IsMember(ctx, v.WorkspaceID, v.OwnerID)
	if err == nil && !member {
		return ViewWithoutOwner
	}
	return err
}

// Delete removes the view with id for everybody.
func (uc SavedViewUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditSavedViewDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"view_id": id}}
	concernsOthers := false
	defer func() {
		if concernsOthers {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	return uc.change(ctx, actor, workspaceID, id, &concernsOthers, func(w SavedViewWriter, _ foundPlace, v SavedView) error {
		event.Details["name"] = v.Name
		return w.DeleteSavedView(ctx, v)
	})
}

// change runs apply on the view with id, with its owner and the workspace locked, if the
// actor may change it. It sets shared once it finds a shared view.
func (uc SavedViewUsecase) change(ctx context.Context, actor Actor, workspaceID, id string, shared *bool, apply func(w SavedViewWriter, p foundPlace, v SavedView) error) error {
	return uc.Repo.WithSavedViewTransaction(ctx, func(w SavedViewWriter) error {
		ownerID, err := w.SavedViewOwner(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		var others []string
		if ownerID != "" {
			others = append(others, ownerID)
		}
		workspace, err := LockForChange(ctx, w, actor, workspaceID, others...)
		if err != nil {
			return err
		}
		v, err := w.SavedView(ctx, workspace.ID, actor.UserID, id)
		if err != nil {
			return err
		}
		p, err := findPlace(ctx, w, actor, workspace.ID, v.Place)
		if err != nil {
			return err
		}
		*shared = *shared || v.Shared
		if !p.permits(v) {
			return Forbidden
		}
		if err := p.project.requireActive(); err != nil {
			return err
		}
		return apply(w, p, v)
	})
}

// Arrange saves the order of the views that the actor finds in the place, for them alone, and
// returns them as Views does. It ignores the IDs of all others. A project that is set aside
// takes it too, because it changes nothing there. It returns AmbiguousPlace and MisplacedMyWork.
func (uc SavedViewUsecase) Arrange(ctx context.Context, actor Actor, workspaceID string, place ViewPlace, ids []string) (views []ReachedView, err error) {
	if place, err = place.canonical(); err != nil {
		return nil, err
	}
	err = uc.Repo.WithSavedViewTransaction(ctx, func(w SavedViewWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		p, err := findPlace(ctx, w, actor, workspace.ID, place)
		if err != nil {
			return err
		}
		if views, err = p.views(ctx, w, workspace.ID); err != nil {
			return err
		}
		known := slices.DeleteFunc(loweredIDs(ids), func(id string) bool {
			return !slices.ContainsFunc(views, func(v ReachedView) bool { return v.ID == id })
		})
		if err := w.SaveSavedViewOrder(ctx, workspace.ID, actor.UserID, place, known); err != nil {
			return err
		}
		views, err = p.views(ctx, w, workspace.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return views, nil
}
