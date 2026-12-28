package biz

import (
	"context"
	"strings"
	"time"
)

// CycleUsecase plans the work of projects in cycles. Whoever reaches a project finds its
// cycles, and whoever reaches only a part of it finds those with a work item that they may
// view. Everything else is NotFound to them. A change of a cycle needs ManageCycles in the
// project and returns Forbidden without it, and ProjectArchived in a project that is set
// aside.
type CycleUsecase struct {
	Repo   CycleRepo
	Outbox *Outbox
	Audit  *Auditor
}

// read runs find on one snapshot, with the ID of the workspace if the actor is a member.
func (uc CycleUsecase) read(ctx context.Context, actor Actor, workspaceID string, find func(r CycleReader, workspaceID string) error) error {
	return uc.Repo.WithCycleReader(ctx, func(r CycleReader) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		return find(r, workspace.ID)
	})
}

// Cycles returns the cycles of the project that the actor finds, by their dates.
func (uc CycleUsecase) Cycles(ctx context.Context, actor Actor, workspaceID, projectID string) (found []ReachedCycle, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r CycleReader, workspaceID string) error {
		viewer, err := reachCycles(ctx, r, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		cycles, err := r.Cycles(ctx, workspaceID, viewer.project.ID)
		if err != nil {
			return err
		}
		found, err = viewer.reached(ctx, r, cycles...)
		return err
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// Cycle returns the cycle with id.
func (uc CycleUsecase) Cycle(ctx context.Context, actor Actor, workspaceID, projectID, id string) (found ReachedCycle, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r CycleReader, workspaceID string) error {
		found, err = readCycle(ctx, r, actor, workspaceID, projectID, id)
		return err
	})
	if err != nil {
		return ReachedCycle{}, err
	}
	return found, nil
}

// NewCycle describes a cycle to plan.
type NewCycle struct {
	Name, Description string
	// OwnerID is nil for the actor and empty for nobody.
	OwnerID            *string
	StartDate, EndDate string
}

// Create plans a cycle. It returns InvalidStartDate, InvalidEndDate, CycleOwnerIneligible,
// ChoiceLimit and CyclesOverlap.
func (uc CycleUsecase) Create(ctx context.Context, actor Actor, workspaceID, projectID string, n NewCycle) (_ ReachedCycle, err error) {
	owner := actor.UserID
	if n.OwnerID != nil {
		owner = strings.ToLower(*n.OwnerID)
	}
	event := AuditEvent{Action: AuditCycleCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "name": n.Name, "owner_id": owner, "start_date": n.StartDate, "end_date": n.EndDate}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	c, err := newCycle(Cycle{Name: n.Name, Description: n.Description, Owner: NamedReference{ID: owner}, StartDate: n.StartDate, EndDate: n.EndDate})
	if err != nil {
		return ReachedCycle{}, err
	}
	var saved ReachedCycle
	err = uc.manage(ctx, actor, workspaceID, projectID, ManageCycles, named(owner), func(w CycleWriter, p Project) error {
		c.WorkspaceID, c.ProjectID = p.WorkspaceID, p.ID
		if err := c.requireDates(); err != nil {
			return err
		}
		if err := requireEligible(ctx, w, p, owner, CycleOwnerIneligible); err != nil {
			return err
		}
		cycles, err := w.Cycles(ctx, p.WorkspaceID, p.ID)
		if err != nil {
			return err
		}
		open := openCycles(cycles)
		if len(open) >= maxOpenCycles {
			return ChoiceLimit
		}
		if !p.AllowsParallelCycles && c.clashes(open) {
			return CyclesOverlap
		}
		if err := w.InsertCycle(ctx, c); err != nil {
			return err
		}
		saved, err = readCycle(ctx, w, actor, p.WorkspaceID, p.ID, c.ID)
		return err
	})
	if err != nil {
		return ReachedCycle{}, err
	}
	event.Details["cycle_id"] = saved.ID
	return saved, nil
}

// CyclePatch holds the changes of a cycle. Nil leaves a field as it is.
type CyclePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	// OwnerID is empty for nobody.
	OwnerID            *string
	StartDate, EndDate *string
}

// apply changes c.
func (patch CyclePatch) apply(c *Cycle) {
	replace(&c.Name, patch.Name)
	replace(&c.Description, patch.Description)
	replace(&c.Owner.ID, patch.OwnerID)
	replace(&c.StartDate, patch.StartDate)
	replace(&c.EndDate, patch.EndDate)
}

// describe adds the changes that patch requests to details for the audit trail.
func (patch CyclePatch) describe(details map[string]any) {
	for key, value := range map[string]*string{"name": patch.Name, "owner_id": patch.OwnerID, "start_date": patch.StartDate, "end_date": patch.EndDate} {
		if value != nil {
			details[key] = *value
		}
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
}

// Update applies patch to the cycle with id, which is planned or active. It returns
// CycleChanged when the cycle is no longer as the patch started from, CycleClosed, and what
// Create does about the values. The owner is checked only when it changes, so that a cycle
// keeps one who lost access later.
func (uc CycleUsecase) Update(ctx context.Context, actor Actor, workspaceID, projectID, id string, patch CyclePatch) (_ ReachedCycle, err error) {
	patch.OwnerID = lowered(patch.OwnerID)
	event := cycleEvent(AuditCycleUpdate, workspaceID, projectID, id)
	patch.describe(event.Details)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var owner string
	replace(&owner, patch.OwnerID)
	var saved ReachedCycle
	err = uc.manage(ctx, actor, workspaceID, projectID, ManageCycles, named(owner), func(w CycleWriter, p Project) error {
		before, err := w.Cycle(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, before.UpdatedAt) {
			return CycleChanged
		}
		if err := before.requireOpen(); err != nil {
			return err
		}
		after := before
		patch.apply(&after)
		if err := after.requireDates(); err != nil {
			return err
		}
		if after.Owner.ID != before.Owner.ID {
			if err := requireEligible(ctx, w, p, after.Owner.ID, CycleOwnerIneligible); err != nil {
				return err
			}
		}
		cycles, err := w.Cycles(ctx, p.WorkspaceID, p.ID)
		if err != nil {
			return err
		}
		if !p.AllowsParallelCycles && after.clashes(openCycles(cycles)) {
			return CyclesOverlap
		}
		if err := w.UpdateCycle(ctx, after); err != nil {
			return err
		}
		saved, err = readCycle(ctx, w, actor, p.WorkspaceID, p.ID, after.ID)
		return err
	})
	if err != nil {
		return ReachedCycle{}, err
	}
	return saved, nil
}

// Delete removes the cycle with id, which nobody started. Its work items stay as they are. It
// returns CycleNotPlanned.
func (uc CycleUsecase) Delete(ctx context.Context, actor Actor, workspaceID, projectID, id string) (err error) {
	event := cycleEvent(AuditCycleDelete, workspaceID, projectID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, projectID, ManageCycles, nil, func(w CycleWriter, p Project) error {
		c, err := w.Cycle(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = c.Name
		if c.State != CyclePlanned {
			return CycleNotPlanned
		}
		return w.DeleteCycle(ctx, c)
	})
}

// Start makes the planned cycle with id active, whatever its dates are. It returns
// CycleNotPlanned, CycleAlreadyActive, and ActiveElsewhere when another active cycle has one of
// its work items.
func (uc CycleUsecase) Start(ctx context.Context, actor Actor, workspaceID, projectID, id string) (_ ReachedCycle, err error) {
	event := cycleEvent(AuditCycleStart, workspaceID, projectID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedCycle
	err = uc.manage(ctx, actor, workspaceID, projectID, ManageCycles, nil, func(w CycleWriter, p Project) error {
		c, err := w.Cycle(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if c.State != CyclePlanned {
			return CycleNotPlanned
		}
		cycles, err := w.Cycles(ctx, p.WorkspaceID, p.ID)
		if err != nil {
			return err
		}
		for _, other := range cycles {
			if other.State == CycleActive && !p.AllowsParallelCycles {
				return CycleAlreadyActive
			}
		}
		members, err := w.CycleMembers(ctx, c)
		if err != nil {
			return err
		}
		if err := requireNoneActive(ctx, w, actor, c, members); err != nil {
			return err
		}
		if err := w.StartCycle(ctx, c, time.Now().UTC()); err != nil {
			return err
		}
		saved, err = readCycle(ctx, w, actor, p.WorkspaceID, p.ID, c.ID)
		return err
	})
	if err != nil {
		return ReachedCycle{}, err
	}
	return saved, nil
}

// Settings returns how the project, which the actor has to reach, plans its cycles.
func (uc CycleUsecase) Settings(ctx context.Context, actor Actor, workspaceID, projectID string) (settings CycleSettings, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r CycleReader, workspaceID string) error {
		p, err := r.Project(ctx, workspaceID, projectID)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, r, actor, workspaceID, p.ID); err != nil {
			return err
		}
		settings = CycleSettings{AllowsParallel: p.AllowsParallelCycles, ProjectUpdatedAt: p.UpdatedAt}
		return nil
	})
	if err != nil {
		return CycleSettings{}, err
	}
	return settings, nil
}

// AllowParallel stores whether cycles of the project may overlap and several be active, as
// the actor last saw the project at from. It needs UpdateProject there and returns
// ProjectChanged when the project is no longer like that, and ParallelCyclesInUse when the
// cycles do not fit the end of parallel ones.
func (uc CycleUsecase) AllowParallel(ctx context.Context, actor Actor, workspaceID, projectID string, from time.Time, allowed bool) (_ CycleSettings, err error) {
	event := AuditEvent{Action: AuditProjectCycleSettings, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "allows_parallel_cycles": allowed}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved CycleSettings
	err = uc.manage(ctx, actor, workspaceID, projectID, UpdateProject, nil, func(w CycleWriter, p Project) error {
		if !sameRevision(from, p.UpdatedAt) {
			return ProjectChanged
		}
		if !allowed {
			cycles, err := w.Cycles(ctx, p.WorkspaceID, p.ID)
			if err != nil {
				return err
			}
			if areParallel(openCycles(cycles)) {
				return ParallelCyclesInUse
			}
		}
		if err := w.AllowParallelCycles(ctx, p.WorkspaceID, p.ID, allowed); err != nil {
			return err
		}
		after, err := w.Project(ctx, p.WorkspaceID, p.ID)
		saved = CycleSettings{AllowsParallel: after.AllowsParallelCycles, ProjectUpdatedAt: after.UpdatedAt}
		return err
	})
	if err != nil {
		return CycleSettings{}, err
	}
	return saved, nil
}

// cycleEvent returns the event about an action on the cycle with id.
func cycleEvent(action AuditAction, workspaceID, projectID, id string) AuditEvent {
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "cycle_id": strings.ToLower(id)}}
}

// manage runs change with the workspace and the users locked whom the project mentions or
// people names, if the actor holds permission in the project.
func (uc CycleUsecase) manage(ctx context.Context, actor Actor, workspaceID, projectID, permission string, people []string, change func(w CycleWriter, p Project) error) error {
	return uc.Repo.WithCycleTransaction(ctx, func(w CycleWriter) error {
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
