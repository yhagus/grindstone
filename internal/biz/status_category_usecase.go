package biz

import (
	"context"
	"slices"
	"strings"
	"time"
)

// StatusCategoryUsecase shows the categories of a workspace to its members and
// lets those who hold ManageWorkflows there change them. To anyone who is not a
// member, its operations return NotFound, and to a member without the permission
// Forbidden.
type StatusCategoryUsecase struct {
	Repo  StatusCategoryRepo
	Audit *Auditor
}

// Categories returns all categories of the workspace in their order.
func (uc StatusCategoryUsecase) Categories(ctx context.Context, actor Actor, workspaceID string) ([]StatusCategory, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.StatusCategories(ctx, workspace.ID)
}

// Create adds c to the workspace as its last category. It returns
// AmbiguousCategory when c has more than one flag, StatusCategoryNameTaken and
// StatusCategoryLimit.
func (uc StatusCategoryUsecase) Create(ctx context.Context, actor Actor, workspaceID string, c StatusCategory) (_ StatusCategory, err error) {
	event := AuditEvent{Action: AuditStatusCategoryCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": c.Name, "color": c.Color}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if c, err = newStatusCategory(c); err != nil {
		return StatusCategory{}, err
	}
	var saved StatusCategory
	err = uc.manage(ctx, actor, workspaceID, func(w StatusCategoryWriter, workspaceID string) error {
		if err := c.requireOneEffect(); err != nil {
			return err
		}
		event.Details["effect"] = string(c.Effect())
		current, err := w.StatusCategories(ctx, workspaceID)
		if err != nil {
			return err
		}
		if len(current) >= maxStatusCategories {
			return StatusCategoryLimit
		}
		c.WorkspaceID = workspaceID
		if err := w.InsertStatusCategory(ctx, c); err != nil {
			return err
		}
		saved, err = w.StatusCategory(ctx, workspaceID, c.ID)
		return err
	})
	if err != nil {
		return StatusCategory{}, err
	}
	event.Details["category_id"] = saved.ID
	return saved, nil
}

// StatusCategoryPatch holds the changes of a category. Nil leaves a field as it is.
type StatusCategoryPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From                                time.Time
	Name, Color                         *string
	IsStarted, IsCompleted, IsCancelled *bool
}

func (patch StatusCategoryPatch) apply(c *StatusCategory) {
	replace(&c.Name, patch.Name)
	replace(&c.Color, patch.Color)
	replace(&c.IsStarted, patch.IsStarted)
	replace(&c.IsCompleted, patch.IsCompleted)
	replace(&c.IsCancelled, patch.IsCancelled)
}

// details lists the changes that patch requests for the audit trail.
func (patch StatusCategoryPatch) details() map[string]any {
	details := map[string]any{}
	for key, value := range map[string]*string{"name": patch.Name, "color": patch.Color} {
		if value != nil {
			details[key] = *value
		}
	}
	for key, value := range map[string]*bool{"is_started": patch.IsStarted, "is_completed": patch.IsCompleted, "is_cancelled": patch.IsCancelled} {
		if value != nil {
			details[key] = *value
		}
	}
	return details
}

// Update applies patch to the category with id. It returns StatusCategoryChanged
// when the category is no longer as the patch started from, AmbiguousCategory when
// the result has more than one flag, and StatusCategoryNameTaken.
func (uc StatusCategoryUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch StatusCategoryPatch) (_ StatusCategory, err error) {
	id = strings.ToLower(id)
	details := patch.details()
	details["category_id"] = id
	event := AuditEvent{Action: AuditStatusCategoryUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved StatusCategory
	err = uc.manage(ctx, actor, workspaceID, func(w StatusCategoryWriter, workspaceID string) error {
		c, err := w.StatusCategory(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, c.UpdatedAt) {
			return StatusCategoryChanged
		}
		patch.apply(&c)
		if err := c.requireOneEffect(); err != nil {
			return err
		}
		if err := w.UpdateStatusCategory(ctx, c); err != nil {
			return err
		}
		saved, err = w.StatusCategory(ctx, workspaceID, id)
		return err
	})
	if err != nil {
		return StatusCategory{}, err
	}
	return saved, nil
}

// Arrange gives the categories the order of ids and returns them. It returns
// StatusCategoryChanged unless their order is expected now, and
// IncompleteCategoryOrder unless ids name every category once.
func (uc StatusCategoryUsecase) Arrange(ctx context.Context, actor Actor, workspaceID string, ids, expected []string) (_ []StatusCategory, err error) {
	ids, expected = loweredIDs(ids), loweredIDs(expected)
	event := AuditEvent{Action: AuditStatusCategoryReorder, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"category_ids": ids}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var arranged []StatusCategory
	err = uc.manage(ctx, actor, workspaceID, func(w StatusCategoryWriter, workspaceID string) error {
		categories, err := w.StatusCategories(ctx, workspaceID)
		if err != nil {
			return err
		}
		current := make([]string, len(categories))
		for i, c := range categories {
			current[i] = c.ID
		}
		if !slices.Equal(current, expected) {
			return StatusCategoryChanged
		}
		if !nameEachOnce(ids, current) {
			return IncompleteCategoryOrder
		}
		if err := w.ArrangeStatusCategories(ctx, workspaceID, ids); err != nil {
			return err
		}
		arranged, err = w.StatusCategories(ctx, workspaceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return arranged, nil
}

// nameEachOnce reports whether ids are those of current, each once and in any order.
func nameEachOnce(ids, current []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(ids)), slices.Sorted(slices.Values(current)))
}

// loweredIDs returns ids as PostgreSQL writes them, in the same order. A client can
// write them in capitals.
func loweredIDs(ids []string) []string {
	lowered := make([]string, len(ids))
	for i, id := range ids {
		lowered[i] = strings.ToLower(id)
	}
	return lowered
}

// Delete removes the category with id. It returns StatusCategoryInUse while a status
// of any workflow is in it.
func (uc StatusCategoryUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditStatusCategoryDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"category_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w StatusCategoryWriter, workspaceID string) error {
		c, err := w.StatusCategory(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = c.Name
		used, err := w.StatusCategoryInUse(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if used {
			return StatusCategoryInUse
		}
		return w.DeleteStatusCategory(ctx, workspaceID, id)
	})
}

// manage runs change with the workspace locked, if the actor may manage workflows.
func (uc StatusCategoryUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w StatusCategoryWriter, workspaceID string) error) error {
	return uc.Repo.WithStatusCategoryTransaction(ctx, func(w StatusCategoryWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ManageWorkflows)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}
