package biz

import (
	"context"
	"strings"
	"time"
)

// EstimationScaleUsecase shows the estimation scales to the members of a workspace and lets
// those who hold ConfigureWorkItems there change them. To anyone who is not a member, its
// operations return NotFound, and to a member without the permission Forbidden.
type EstimationScaleUsecase struct {
	Repo  EstimationScaleRepo
	Audit *Auditor
}

// Scales returns all scales of the workspace in their order.
func (uc EstimationScaleUsecase) Scales(ctx context.Context, actor Actor, workspaceID string) ([]EstimationScale, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.EstimationScales(ctx, workspace.ID)
}

// Create adds s to the workspace as its last scale. It returns ChoiceLimit,
// EstimationScaleNameTaken and what EstimationScale.valued does.
func (uc EstimationScaleUsecase) Create(ctx context.Context, actor Actor, workspaceID string, s EstimationScale) (_ EstimationScale, err error) {
	event := AuditEvent{Action: AuditEstimationScaleCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": s.Name, "kind": s.Kind, "values": labelsOf(s.Values)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved EstimationScale
	err = uc.manage(ctx, actor, workspaceID, func(w EstimationScaleWriter, workspaceID string) error {
		current, err := w.EstimationScales(ctx, workspaceID)
		if err != nil {
			return err
		}
		if len(current) >= maxEstimationScales {
			return ChoiceLimit
		}
		created, err := newEstimationScale(s, workspaceID)
		if err != nil {
			return err
		}
		if err := w.InsertEstimationScale(ctx, created); err != nil {
			return err
		}
		saved, err = w.EstimationScale(ctx, workspaceID, created.ID)
		return err
	})
	if err != nil {
		return EstimationScale{}, err
	}
	event.Details["scale_id"] = saved.ID
	return saved, nil
}

// EstimationScalePatch holds the changes of a scale. Nil leaves a field as it is.
type EstimationScalePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From time.Time
	Name *string
	// Values are all values after the change. Those without an ID are new.
	Values *[]EstimationValue
}

// Update applies patch to the scale with id. A value keeps its ID, and work items keep the
// value, whatever its label and place are. Update returns EstimationScaleChanged when the
// scale is no longer as the patch started from, EstimationValueInUse when a value goes or
// gets another amount that a work item has, EstimationScaleNameTaken and what
// EstimationScale.valued does.
func (uc EstimationScaleUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch EstimationScalePatch) (_ EstimationScale, err error) {
	id = strings.ToLower(id)
	details := map[string]any{"scale_id": id}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Values != nil {
		details["values"] = labelsOf(*patch.Values)
	}
	event := AuditEvent{Action: AuditEstimationScaleUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved EstimationScale
	err = uc.manage(ctx, actor, workspaceID, func(w EstimationScaleWriter, workspaceID string) error {
		before, err := w.EstimationScale(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, before.UpdatedAt) {
			return EstimationScaleChanged
		}
		after := before
		replace(&after.Name, patch.Name)
		if patch.Values != nil {
			if after, err = after.valued(*patch.Values); err != nil {
				return err
			}
			if err := requireKept(ctx, w, before, after); err != nil {
				return err
			}
		}
		if err := w.UpdateEstimationScale(ctx, after); err != nil {
			return err
		}
		saved, err = w.EstimationScale(ctx, workspaceID, id)
		return err
	})
	if err != nil {
		return EstimationScale{}, err
	}
	return saved, nil
}

// requireKept returns EstimationValueInUse unless after has every value of before that a
// work item has, with the same amount.
func requireKept(ctx context.Context, w EstimationScaleWriter, before, after EstimationScale) error {
	used, err := w.UsedEstimationValues(ctx, before.WorkspaceID, before.ID)
	if err != nil {
		return err
	}
	for _, id := range used {
		was, _ := before.value(id)
		if is, kept := after.value(id); !kept || is.Amount != was.Amount {
			return EstimationValueInUse
		}
	}
	return nil
}

// Delete removes the scale with id. It returns EstimationScaleInUse while a project has the
// scale or a work item has one of its values.
func (uc EstimationScaleUsecase) Delete(ctx context.Context, actor Actor, workspaceID, id string) (err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditEstimationScaleDelete, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"scale_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, func(w EstimationScaleWriter, workspaceID string) error {
		s, err := w.EstimationScale(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = s.Name
		chosen, err := w.IsEstimationScaleChosen(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		used, err := w.UsedEstimationValues(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if chosen || len(used) > 0 {
			return EstimationScaleInUse
		}
		return w.DeleteEstimationScale(ctx, workspaceID, id)
	})
}

// manage runs change with the workspace locked, if the actor may configure work items.
func (uc EstimationScaleUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w EstimationScaleWriter, workspaceID string) error) error {
	return uc.Repo.WithEstimationScaleTransaction(ctx, func(w EstimationScaleWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ConfigureWorkItems)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}

// labelsOf describes values for the audit trail.
func labelsOf(values []EstimationValue) []string {
	labels := make([]string, len(values))
	for i, v := range values {
		labels[i] = v.Label
	}
	return labels
}
