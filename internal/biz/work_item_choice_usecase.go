package biz

import (
	"context"
	"slices"
	"strings"
	"time"
)

// WorkItemChoiceUsecase shows the choices of one kind to the members of a workspace and
// lets those who hold ConfigureWorkItems there change them. To anyone who is not a
// member, its operations return NotFound, and to a member without the permission
// Forbidden.
type WorkItemChoiceUsecase struct {
	Kind  ChoiceKind
	Repo  WorkItemChoiceRepo
	Audit *Auditor
}

// Choices returns all choices of the workspace in their order.
func (uc WorkItemChoiceUsecase) Choices(ctx context.Context, actor Actor, workspaceID string) ([]WorkItemChoice, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.WorkItemChoices(ctx, uc.Kind, workspace.ID)
}

// Create adds c to the workspace as its last choice. It returns the NameTaken of the
// kind and ChoiceLimit.
func (uc WorkItemChoiceUsecase) Create(ctx context.Context, actor Actor, workspaceID string, c WorkItemChoice) (_ WorkItemChoice, err error) {
	rules := uc.Kind.rules()
	event := AuditEvent{Action: rules.create, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": c.Name, "icon": c.Icon, "color": c.Color}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if c, err = newWorkItemChoice(c); err != nil {
		return WorkItemChoice{}, err
	}
	var saved WorkItemChoice
	err = uc.manage(ctx, actor, workspaceID, func(w WorkItemChoiceWriter, workspaceID string) error {
		current, err := w.WorkItemChoices(ctx, uc.Kind, workspaceID)
		if err != nil {
			return err
		}
		if len(current) >= rules.limit {
			return ChoiceLimit
		}
		c.WorkspaceID = workspaceID
		if err := w.InsertWorkItemChoice(ctx, uc.Kind, c); err != nil {
			return err
		}
		saved, err = w.WorkItemChoice(ctx, uc.Kind, workspaceID, c.ID)
		return err
	})
	if err != nil {
		return WorkItemChoice{}, err
	}
	event.Details[rules.detail] = saved.ID
	return saved, nil
}

// WorkItemChoicePatch holds the changes of a choice. Nil leaves a field as it is.
type WorkItemChoicePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From                           time.Time
	Name, Icon, Color, Description *string
}

func (patch WorkItemChoicePatch) apply(c *WorkItemChoice) {
	replace(&c.Name, patch.Name)
	replace(&c.Icon, patch.Icon)
	replace(&c.Color, patch.Color)
	replace(&c.Description, patch.Description)
}

// details lists the changes that patch requests for the audit trail.
func (patch WorkItemChoicePatch) details() map[string]any {
	details := map[string]any{}
	for key, value := range map[string]*string{"name": patch.Name, "icon": patch.Icon, "color": patch.Color} {
		if value != nil {
			details[key] = *value
		}
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	return details
}

// Update applies patch to the choice with id. When it is no longer as the patch started
// from, Update returns WorkItemTypeChanged or PriorityChanged, and for a name that
// another one has the NameTaken of the kind.
func (uc WorkItemChoiceUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch WorkItemChoicePatch) (_ WorkItemChoice, err error) {
	id = strings.ToLower(id)
	rules := uc.Kind.rules()
	details := patch.details()
	details[rules.detail] = id
	event := AuditEvent{Action: rules.update, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved WorkItemChoice
	err = uc.manage(ctx, actor, workspaceID, func(w WorkItemChoiceWriter, workspaceID string) error {
		c, err := w.WorkItemChoice(ctx, uc.Kind, workspaceID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, c.UpdatedAt) {
			return rules.changed
		}
		patch.apply(&c)
		if err := w.UpdateWorkItemChoice(ctx, uc.Kind, c); err != nil {
			return err
		}
		saved, err = w.WorkItemChoice(ctx, uc.Kind, workspaceID, id)
		return err
	})
	if err != nil {
		return WorkItemChoice{}, err
	}
	return saved, nil
}

// Arrange gives the choices the order of ids and returns them. For priorities that is
// the rank. It returns WorkItemTypeChanged or PriorityChanged unless their order is
// expected now, and IncompleteChoiceOrder unless ids name every choice once.
func (uc WorkItemChoiceUsecase) Arrange(ctx context.Context, actor Actor, workspaceID string, ids, expected []string) (_ []WorkItemChoice, err error) {
	ids, expected = loweredIDs(ids), loweredIDs(expected)
	rules := uc.Kind.rules()
	event := AuditEvent{Action: rules.reorder, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{rules.detail + "s": ids}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var arranged []WorkItemChoice
	err = uc.manage(ctx, actor, workspaceID, func(w WorkItemChoiceWriter, workspaceID string) error {
		choices, err := w.WorkItemChoices(ctx, uc.Kind, workspaceID)
		if err != nil {
			return err
		}
		current := make([]string, len(choices))
		for i, c := range choices {
			current[i] = c.ID
		}
		if !slices.Equal(current, expected) {
			return rules.changed
		}
		if !nameEachOnce(ids, current) {
			return IncompleteChoiceOrder
		}
		if err := w.ArrangeWorkItemChoices(ctx, uc.Kind, workspaceID, ids); err != nil {
			return err
		}
		arranged, err = w.WorkItemChoices(ctx, uc.Kind, workspaceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return arranged, nil
}

// Delete removes the choice with id, unless requireUnused refuses it.
func (uc WorkItemChoiceUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	rules := uc.Kind.rules()
	event := AuditEvent{Action: rules.delete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{rules.detail: id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w WorkItemChoiceWriter, workspaceID string) error {
		c, err := w.WorkItemChoice(ctx, uc.Kind, workspaceID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = c.Name
		if err := uc.requireUnused(ctx, w, c); err != nil {
			return err
		}
		return w.DeleteWorkItemChoice(ctx, uc.Kind, workspaceID, id)
	})
}

// requireUnused returns WorkItemTypeInUse or PriorityInUse for a choice that a work item
// has, and for the only type that a restricted project offers. It is the one place that
// decides whether something still needs a choice.
func (uc WorkItemChoiceUsecase) requireUnused(ctx context.Context, w WorkItemChoiceWriter, c WorkItemChoice) error {
	used, err := w.IsWorkItemChoiceUsed(ctx, uc.Kind, c.WorkspaceID, c.ID)
	if err != nil {
		return err
	}
	if !used && uc.Kind == TypeChoice {
		if used, err = w.IsOnlyTypeOfProject(ctx, c.WorkspaceID, c.ID); err != nil {
			return err
		}
	}
	if used {
		return uc.Kind.rules().inUse
	}
	return nil
}

// manage runs change with the workspace locked, if the actor may configure work items.
func (uc WorkItemChoiceUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w WorkItemChoiceWriter, workspaceID string) error) error {
	return uc.Repo.WithWorkItemChoiceTransaction(ctx, func(w WorkItemChoiceWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ConfigureWorkItems)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}
