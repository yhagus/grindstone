package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// maxDrafts is how many a member can have in a workspace.
const maxDrafts = 100

// WorkItemDraft is a work item that its user has not created yet. It gives them no right,
// and nobody else can reach it.
type WorkItemDraft struct {
	ID, WorkspaceID, UserID string
	// ListID and TemplateID are the list for which the draft is meant and the template from
	// which it came, empty for none. They can lead nowhere.
	ListID, TemplateID string
	Values             SavedItemValues
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// draftReader reads one draft.
type draftReader interface {
	// WorkItemDraft returns the draft with id that the user has in the workspace, or
	// NotFound.
	WorkItemDraft(ctx context.Context, workspaceID, userID, id string) (WorkItemDraft, error)
}

// draftEnder ends a draft together with the creation of its work item.
type draftEnder interface {
	draftReader
	// DeleteWorkItemDraft removes d. Call it after LockForChange for its user.
	DeleteWorkItemDraft(ctx context.Context, d WorkItemDraft) error
}

// WorkItemDraftRepo stores the drafts of members until their membership ends.
type WorkItemDraftRepo interface {
	memberWorkspaceReader
	draftReader
	// WorkItemDrafts returns the drafts that the user has in the workspace, the last changed
	// first, without descriptions and custom fields, which can be long.
	WorkItemDrafts(ctx context.Context, workspaceID, userID string) ([]WorkItemDraft, error)
	WithWorkItemDraftTransaction(context.Context, func(WorkItemDraftWriter) error) error
}

// WorkItemDraftWriter changes drafts inside one transaction, after LockForChange for their
// user.
type WorkItemDraftWriter interface {
	workspaceLocker
	draftEnder
	// CountWorkItemDrafts returns how many the user has in the workspace.
	CountWorkItemDrafts(ctx context.Context, workspaceID, userID string) (int, error)
	InsertWorkItemDraft(ctx context.Context, d WorkItemDraft) error
	// UpdateWorkItemDraft stores the list, the template and the values of d.
	UpdateWorkItemDraft(ctx context.Context, d WorkItemDraft) error
}

// WorkItemDraftUsecase keeps the drafts of the actor. Its operations return NotFound to
// anyone who is not a member and for a draft of somebody else. A draft is personal and
// changes nothing for others, so the audit trail does not record it.
type WorkItemDraftUsecase struct {
	Repo WorkItemDraftRepo
}

// Drafts returns the drafts of the actor in the workspace, the last changed first, without
// descriptions and custom fields.
func (uc WorkItemDraftUsecase) Drafts(ctx context.Context, actor Actor, workspaceID string) ([]WorkItemDraft, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.WorkItemDrafts(ctx, workspace.ID, actor.UserID)
}

// Draft returns the draft with id as it was saved, whatever became of its list.
func (uc WorkItemDraftUsecase) Draft(ctx context.Context, actor Actor, workspaceID, id string) (WorkItemDraft, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return WorkItemDraft{}, err
	}
	return uc.Repo.WorkItemDraft(ctx, workspace.ID, actor.UserID, id)
}

// WorkItemDraftPatch holds the changes of a draft. Nil leaves a field as it is.
type WorkItemDraftPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From               time.Time
	ListID, TemplateID *string
	Values             *SavedItemValues
}

// apply changes d. It returns UnstorableValues, and does not ask whether the list or
// anything in the values exists.
func (patch WorkItemDraftPatch) apply(d *WorkItemDraft) error {
	replace(&d.ListID, lowered(patch.ListID))
	replace(&d.TemplateID, lowered(patch.TemplateID))
	replace(&d.Values, patch.Values)
	d.Values = d.Values.canonical()
	return d.Values.validate()
}

// Create saves a new draft with the changes of patch. It returns WorkItemDraftLimit and
// UnstorableValues.
func (uc WorkItemDraftUsecase) Create(ctx context.Context, actor Actor, workspaceID string, patch WorkItemDraftPatch) (WorkItemDraft, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return WorkItemDraft{}, err
	}
	d := WorkItemDraft{ID: id.String(), UserID: actor.UserID}
	return uc.save(ctx, actor, workspaceID, d.ID, func(w WorkItemDraftWriter, workspaceID string) error {
		if err := patch.apply(&d); err != nil {
			return err
		}
		count, err := w.CountWorkItemDrafts(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		if count >= maxDrafts {
			return WorkItemDraftLimit
		}
		d.WorkspaceID = workspaceID
		return w.InsertWorkItemDraft(ctx, d)
	})
}

// Update applies patch to the draft with id. It returns WorkItemDraftChanged when the draft
// is no longer as the patch started from, and UnstorableValues.
func (uc WorkItemDraftUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkItemDraftPatch) (WorkItemDraft, error) {
	return uc.save(ctx, actor, workspaceID, id, func(w WorkItemDraftWriter, workspaceID string) error {
		d, err := w.WorkItemDraft(ctx, workspaceID, actor.UserID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, d.UpdatedAt) {
			return WorkItemDraftChanged
		}
		if err := patch.apply(&d); err != nil {
			return err
		}
		return w.UpdateWorkItemDraft(ctx, d)
	})
}

// save runs change for a member and returns the draft with id as it is then.
func (uc WorkItemDraftUsecase) save(ctx context.Context, actor Actor, workspaceID, id string, change func(w WorkItemDraftWriter, workspaceID string) error) (WorkItemDraft, error) {
	var saved WorkItemDraft
	err := uc.Repo.WithWorkItemDraftTransaction(ctx, func(w WorkItemDraftWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		if err := change(w, workspace.ID); err != nil {
			return err
		}
		saved, err = w.WorkItemDraft(ctx, workspace.ID, actor.UserID, id)
		return err
	})
	if err != nil {
		return WorkItemDraft{}, err
	}
	return saved, nil
}

// Delete removes the draft with id.
func (uc WorkItemDraftUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) error {
	return uc.Repo.WithWorkItemDraftTransaction(ctx, func(w WorkItemDraftWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		d, err := w.WorkItemDraft(ctx, workspace.ID, actor.UserID, id)
		if err != nil {
			return err
		}
		return w.DeleteWorkItemDraft(ctx, d)
	})
}

// submittedDraft returns the draft with id of the actor, the zero value for an empty id, and
// WorkItemDraftUsed when they have no such draft. It says the same about one of somebody
// else.
func submittedDraft(ctx context.Context, r draftReader, actor Actor, workspaceID, id string) (WorkItemDraft, error) {
	if id == "" {
		return WorkItemDraft{}, nil
	}
	d, err := r.WorkItemDraft(ctx, workspaceID, actor.UserID, strings.ToLower(id))
	if errors.Is(err, NotFound) {
		return WorkItemDraft{}, WorkItemDraftUsed
	}
	return d, err
}
