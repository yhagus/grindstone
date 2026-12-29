package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// WorkItemSettingsUsecase shows what the work items of a project can be to everybody who
// reaches the project, and lets those who hold UpdateProject there change it. It returns
// NotFound for a project that the actor does not reach, Forbidden without the permission
// and ProjectArchived for a change in a project that is set aside.
type WorkItemSettingsUsecase struct {
	Repo   WorkItemSettingsRepo
	Outbox *Outbox
	Audit  *Auditor
}

// Settings returns the settings of the project.
func (uc WorkItemSettingsUsecase) Settings(ctx context.Context, actor Actor, workspaceID, projectID string) (settings WorkItemSettings, err error) {
	err = uc.Repo.WithWorkItemSettingsSnapshot(ctx, func(r WorkItemSettingsSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := r.Project(ctx, workspace.ID, projectID)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, r, actor, workspace.ID, p.ID); err != nil {
			return err
		}
		settings, err = readWorkItemSettings(ctx, r, p)
		return err
	})
	if err != nil {
		return WorkItemSettings{}, err
	}
	return settings, nil
}

func readWorkItemSettings(ctx context.Context, r workItemSettingsReader, p Project) (WorkItemSettings, error) {
	settings := WorkItemSettings{ProjectUpdatedAt: p.UpdatedAt}
	var err error
	if settings.Selection, err = r.TypeSelection(ctx, p.WorkspaceID, p.ID); err != nil {
		return WorkItemSettings{}, err
	}
	if settings.Types, err = r.WorkItemChoices(ctx, TypeChoice, p.WorkspaceID); err != nil {
		return WorkItemSettings{}, err
	}
	if settings.Priorities, err = r.WorkItemChoices(ctx, PriorityChoice, p.WorkspaceID); err != nil {
		return WorkItemSettings{}, err
	}
	if settings.Labels, err = r.Labels(ctx, p.WorkspaceID, p.ID); err != nil {
		return WorkItemSettings{}, err
	}
	settings.Scale, err = projectScale(ctx, r, p)
	return settings, err
}

// SelectTypes stores which types the project offers, as the actor last saw the project at
// from. It returns ProjectChanged when the project is no longer like that, and
// InvalidTypeSelection.
func (uc WorkItemSettingsUsecase) SelectTypes(ctx context.Context, actor Actor, workspaceID, projectID string, from time.Time, s TypeSelection) (_ WorkItemSettings, err error) {
	projectID = strings.ToLower(projectID)
	s.TypeIDs = loweredIDs(s.TypeIDs)
	slices.Sort(s.TypeIDs)
	s.TypeIDs = slices.Compact(s.TypeIDs)
	event := AuditEvent{Action: AuditProjectTypesSelect, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": projectID, "restricted": s.Restricted, "type_ids": s.TypeIDs}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved WorkItemSettings
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w WorkItemSettingsWriter, p Project) error {
		if !sameRevision(from, p.UpdatedAt) {
			return ProjectChanged
		}
		types, err := w.WorkItemChoices(ctx, TypeChoice, p.WorkspaceID)
		if err != nil {
			return err
		}
		if err := s.validate(types); err != nil {
			return err
		}
		if err := w.SelectTypes(ctx, p.WorkspaceID, p.ID, s); err != nil {
			return err
		}
		if p, err = w.Project(ctx, p.WorkspaceID, p.ID); err != nil {
			return err
		}
		saved, err = readWorkItemSettings(ctx, w, p)
		return err
	})
	if err != nil {
		return WorkItemSettings{}, err
	}
	return saved, nil
}

// SelectScale lets the project estimate with the scale with scaleID, or not at all when that
// is empty, as the actor last saw the project at from. Work items keep their estimates in the
// former scale, which count again once the project has it again. It returns ProjectChanged when
// the project is no longer like that, and UnknownEstimationScale.
func (uc WorkItemSettingsUsecase) SelectScale(ctx context.Context, actor Actor, workspaceID, projectID string, from time.Time, scaleID string) (_ WorkItemSettings, err error) {
	projectID, scaleID = strings.ToLower(projectID), strings.ToLower(scaleID)
	event := AuditEvent{Action: AuditProjectEstimationSelect, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": projectID, "scale_id": scaleID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved WorkItemSettings
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w WorkItemSettingsWriter, p Project) error {
		if !sameRevision(from, p.UpdatedAt) {
			return ProjectChanged
		}
		p.EstimationScaleID = scaleID
		if _, err := projectScale(ctx, w, p); errors.Is(err, NotFound) {
			return UnknownEstimationScale
		} else if err != nil {
			return err
		}
		if err := w.SelectEstimationScale(ctx, p.WorkspaceID, p.ID, scaleID); err != nil {
			return err
		}
		// Every estimate in the former scale is gone, and those in this one are back.
		if err := reviewApprovals(ctx, w, uc.Outbox, p.WorkspaceID, actor, StandingQuery{ProjectID: p.ID, Fields: []string{EstimateField}}); err != nil {
			return err
		}
		if p, err = w.Project(ctx, p.WorkspaceID, p.ID); err != nil {
			return err
		}
		saved, err = readWorkItemSettings(ctx, w, p)
		return err
	})
	if err != nil {
		return WorkItemSettings{}, err
	}
	return saved, nil
}

// CreateLabel adds l to the project. It returns LabelNameTaken and ChoiceLimit.
func (uc WorkItemSettingsUsecase) CreateLabel(ctx context.Context, actor Actor, workspaceID, projectID string, l Label) (_ Label, err error) {
	event := AuditEvent{Action: AuditLabelCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "name": l.Name, "color": l.Color}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if l, err = newLabel(l); err != nil {
		return Label{}, err
	}
	var saved Label
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w WorkItemSettingsWriter, p Project) error {
		current, err := w.Labels(ctx, p.WorkspaceID, p.ID)
		if err != nil {
			return err
		}
		if len(current) >= maxLabels {
			return ChoiceLimit
		}
		l.WorkspaceID, l.ProjectID = p.WorkspaceID, p.ID
		if err := w.InsertLabel(ctx, l); err != nil {
			return err
		}
		saved, err = w.Label(ctx, p.WorkspaceID, p.ID, l.ID)
		return err
	})
	if err != nil {
		return Label{}, err
	}
	event.Details["label_id"] = saved.ID
	return saved, nil
}

// LabelPatch holds the changes of a label. Nil leaves a field as it is.
type LabelPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From        time.Time
	Name, Color *string
}

// UpdateLabel applies patch to the label with id. It returns LabelChanged when the label
// is no longer as the patch started from, and LabelNameTaken.
func (uc WorkItemSettingsUsecase) UpdateLabel(ctx context.Context, actor Actor, workspaceID, projectID, id string, patch LabelPatch) (_ Label, err error) {
	details := map[string]any{"project_id": strings.ToLower(projectID), "label_id": strings.ToLower(id)}
	for key, value := range map[string]*string{"name": patch.Name, "color": patch.Color} {
		if value != nil {
			details[key] = *value
		}
	}
	event := AuditEvent{Action: AuditLabelUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved Label
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w WorkItemSettingsWriter, p Project) error {
		l, err := w.Label(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, l.UpdatedAt) {
			return LabelChanged
		}
		replace(&l.Name, patch.Name)
		replace(&l.Color, patch.Color)
		if err := w.UpdateLabel(ctx, l); err != nil {
			return err
		}
		saved, err = w.Label(ctx, p.WorkspaceID, p.ID, l.ID)
		return err
	})
	if err != nil {
		return Label{}, err
	}
	return saved, nil
}

// DeleteLabel removes the label with id from the project.
func (uc WorkItemSettingsUsecase) DeleteLabel(ctx context.Context, actor Actor, workspaceID, projectID, id string) (err error) {
	event := AuditEvent{Action: AuditLabelDelete, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "label_id": strings.ToLower(id)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, projectID, func(w WorkItemSettingsWriter, p Project) error {
		l, err := w.Label(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = l.Name
		if err := w.DeleteLabel(ctx, l); err != nil {
			return err
		}
		return reviewApprovals(ctx, w, uc.Outbox, p.WorkspaceID, actor, StandingQuery{ProjectID: p.ID, Fields: []string{LabelsField}})
	})
}

// manage runs change with the workspace locked, if the actor may change the project.
func (uc WorkItemSettingsUsecase) manage(ctx context.Context, actor Actor, workspaceID, projectID string, change func(w WorkItemSettingsWriter, p Project) error) error {
	return uc.Repo.WithWorkItemSettingsTransaction(ctx, func(w WorkItemSettingsWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		p, err := w.Project(ctx, workspace.ID, projectID)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, w, actor, workspace.ID, p.ID, UpdateProject); err != nil {
			return err
		}
		if err := p.requireActive(); err != nil {
			return err
		}
		return change(w, p)
	})
}
