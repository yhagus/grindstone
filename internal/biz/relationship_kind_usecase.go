package biz

import (
	"context"
	"strings"
	"time"
)

// RelationshipKindUsecase shows the kinds of relationships to the members of a workspace
// and lets those who hold ConfigureWorkItems there change them. To anyone who is not a
// member, its operations return NotFound, and to a member without the permission Forbidden.
type RelationshipKindUsecase struct {
	Repo  RelationshipKindRepo
	Audit *Auditor
}

// Kinds returns all kinds of the workspace, the oldest first.
func (uc RelationshipKindUsecase) Kinds(ctx context.Context, actor Actor, workspaceID string) ([]RelationshipKind, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.RelationshipKinds(ctx, workspace.ID)
}

// Create adds k, whose keys it chooses, to the workspace. It returns InvalidInverseName,
// RelationshipKindNameTaken and ChoiceLimit.
func (uc RelationshipKindUsecase) Create(ctx context.Context, actor Actor, workspaceID string, k RelationshipKind) (_ RelationshipKind, err error) {
	event := AuditEvent{Action: AuditRelationshipKindCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": k.Name, "inverse_name": k.InverseName}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if k, err = newRelationshipKind(k); err != nil {
		return RelationshipKind{}, err
	}
	var saved RelationshipKind
	err = uc.manage(ctx, actor, workspaceID, func(w RelationshipKindWriter, workspaceID string) error {
		kinds, err := w.RelationshipKinds(ctx, workspaceID)
		if err != nil {
			return err
		}
		if err := k.requireNames(kinds); err != nil {
			return err
		}
		if len(kinds) >= maxRelationshipKinds {
			return ChoiceLimit
		}
		k.WorkspaceID = workspaceID
		if err := w.InsertRelationshipKind(ctx, k); err != nil {
			return err
		}
		saved, err = w.RelationshipKind(ctx, workspaceID, k.ID)
		return err
	})
	if err != nil {
		return RelationshipKind{}, err
	}
	event.Details["kind_id"] = saved.ID
	return saved, nil
}

// RelationshipKindPatch holds the changes of a kind. Nil leaves a name as it is.
type RelationshipKindPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, InverseName *string
}

// Rename applies patch to the kind with id. When it is no longer as the patch started from,
// Rename returns RelationshipKindChanged. It fails for the names as Create does.
func (uc RelationshipKindUsecase) Rename(ctx context.Context, actor Actor, workspaceID, id string, patch RelationshipKindPatch) (_ RelationshipKind, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditRelationshipKindUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"kind_id": id}}
	for key, name := range map[string]*string{"name": patch.Name, "inverse_name": patch.InverseName} {
		if name != nil {
			event.Details[key] = *name
		}
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved RelationshipKind
	err = uc.manage(ctx, actor, workspaceID, func(w RelationshipKindWriter, workspaceID string) error {
		k, err := w.RelationshipKind(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, k.UpdatedAt) {
			return RelationshipKindChanged
		}
		replace(&k.Name, patch.Name)
		replace(&k.InverseName, patch.InverseName)
		kinds, err := w.RelationshipKinds(ctx, workspaceID)
		if err != nil {
			return err
		}
		if err := k.requireNames(kinds); err != nil {
			return err
		}
		if err := w.RenameRelationshipKind(ctx, k); err != nil {
			return err
		}
		saved, err = w.RelationshipKind(ctx, workspaceID, id)
		return err
	})
	if err != nil {
		return RelationshipKind{}, err
	}
	return saved, nil
}

// Delete removes the kind with id. It returns RelationshipKindInUse while a relationship
// has it or a transition requires it.
func (uc RelationshipKindUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditRelationshipKindDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"kind_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w RelationshipKindWriter, workspaceID string) error {
		k, err := w.RelationshipKind(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = k.Name
		used, err := w.IsRelationshipKindUsed(ctx, k)
		if err != nil {
			return err
		}
		if used {
			return RelationshipKindInUse
		}
		return w.DeleteRelationshipKind(ctx, k)
	})
}

// manage runs change with the workspace locked, if the actor may configure work items.
func (uc RelationshipKindUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w RelationshipKindWriter, workspaceID string) error) error {
	return uc.Repo.WithRelationshipKindTransaction(ctx, func(w RelationshipKindWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ConfigureWorkItems)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}
