package biz

import (
	"context"
	"strings"
	"time"
)

// ModuleUsecase groups the work of projects by deliverable. Whoever reaches a project finds
// its modules, and whoever reaches only a part of it finds those with a work item that they may
// view. Everything else is NotFound to them. A change of a module needs ManageModules in the
// project and returns Forbidden without it, and ProjectArchived in a project that is set
// aside.
type ModuleUsecase struct {
	Repo   ModuleRepo
	Outbox *Outbox
	Audit  *Auditor
}

// read runs find on one snapshot, with the ID of the workspace if the actor is a member.
func (uc ModuleUsecase) read(ctx context.Context, actor Actor, workspaceID string, find func(r ModuleReader, workspaceID string) error) error {
	return uc.Repo.WithModuleReader(ctx, func(r ModuleReader) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		return find(r, workspace.ID)
	})
}

// Modules returns the modules of the project that the actor finds, by name. They are the
// archived ones, or all others.
func (uc ModuleUsecase) Modules(ctx context.Context, actor Actor, workspaceID, projectID string, archived bool) (found []ReachedModule, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r ModuleReader, workspaceID string) error {
		viewer, err := reachModules(ctx, r, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		modules, err := r.Modules(ctx, workspaceID, viewer.project.ID, archived)
		if err != nil {
			return err
		}
		found, err = reachedModules(ctx, r, viewer, modules...)
		return err
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// Module returns the module with id, which can be archived.
func (uc ModuleUsecase) Module(ctx context.Context, actor Actor, workspaceID, projectID, id string) (found ReachedModule, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r ModuleReader, workspaceID string) error {
		found, err = readModule(ctx, r, actor, workspaceID, projectID, id)
		return err
	})
	if err != nil {
		return ReachedModule{}, err
	}
	return found, nil
}

// NewModule describes a module to add.
type NewModule struct {
	Name, Description string
	// LeadID is nil for the actor and empty for nobody.
	LeadID    *string
	MemberIDs []string
	// Status is ModuleBacklog when it is empty.
	Status             ModuleStatus
	StartDate, DueDate string
	Links              []ModuleLink
}

// Create adds a module. It returns what Module.validate and Module.requirePeople do, and
// ChoiceLimit.
func (uc ModuleUsecase) Create(ctx context.Context, actor Actor, workspaceID, projectID string, n NewModule) (_ ReachedModule, err error) {
	lead, members := actor.UserID, canonicalIDs(n.MemberIDs)
	if n.LeadID != nil {
		lead = strings.ToLower(*n.LeadID)
	}
	if n.Status == "" {
		n.Status = ModuleBacklog
	}
	event := AuditEvent{Action: AuditModuleCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "name": n.Name, "lead_id": lead, "member_ids": members,
			"status": n.Status, "start_date": n.StartDate, "due_date": n.DueDate}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	m, err := newModule(Module{Name: n.Name, Description: n.Description, Lead: NamedReference{ID: lead}, Members: unnamed(members), Status: n.Status,
		StartDate: n.StartDate, DueDate: n.DueDate, Links: n.Links})
	if err != nil {
		return ReachedModule{}, err
	}
	var saved ReachedModule
	err = uc.manage(ctx, actor, workspaceID, projectID, append(named(lead), members...), func(w ModuleWriter, p Project) error {
		m.WorkspaceID, m.ProjectID = p.WorkspaceID, p.ID
		if err := m.validate(); err != nil {
			return err
		}
		if err := m.requirePeople(ctx, w, p, Module{}); err != nil {
			return err
		}
		active, err := w.Modules(ctx, p.WorkspaceID, p.ID, false)
		if err != nil {
			return err
		}
		if len(active) >= maxActiveModules {
			return ChoiceLimit
		}
		if err := w.InsertModule(ctx, m); err != nil {
			return err
		}
		saved, err = readModule(ctx, w, actor, p.WorkspaceID, p.ID, m.ID)
		return err
	})
	if err != nil {
		return ReachedModule{}, err
	}
	event.Details["module_id"] = saved.ID
	return saved, nil
}

// unnamed returns references that have only an ID.
func unnamed(ids []string) []NamedReference {
	references := make([]NamedReference, len(ids))
	for i, id := range ids {
		references[i].ID = id
	}
	return references
}

// ModulePatch holds the changes of a module. Nil leaves a field as it is.
type ModulePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From              time.Time
	Name, Description *string
	// LeadID is empty for nobody.
	LeadID             *string
	MemberIDs          *[]string
	Status             *ModuleStatus
	StartDate, DueDate *string
	Links              *[]ModuleLink
}

// apply changes m.
func (patch ModulePatch) apply(m *Module) {
	replace(&m.Name, patch.Name)
	replace(&m.Description, patch.Description)
	replace(&m.Lead.ID, patch.LeadID)
	if patch.MemberIDs != nil {
		m.Members = unnamed(*patch.MemberIDs)
	}
	replace(&m.Status, patch.Status)
	replace(&m.StartDate, patch.StartDate)
	replace(&m.DueDate, patch.DueDate)
	replace(&m.Links, patch.Links)
}

// describe adds the changes that patch requests to details for the audit trail.
func (patch ModulePatch) describe(details map[string]any) {
	for key, value := range map[string]*string{"name": patch.Name, "lead_id": patch.LeadID, "start_date": patch.StartDate, "due_date": patch.DueDate} {
		if value != nil {
			details[key] = *value
		}
	}
	if patch.MemberIDs != nil {
		details["member_ids"] = *patch.MemberIDs
	}
	if patch.Status != nil {
		details["status"] = *patch.Status
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.Links != nil {
		details["links_changed"] = true
	}
}

// Update applies patch to the module with id. It returns ModuleArchived, ModuleChanged when the
// module is no longer as the patch started from, and what Create does about the values.
func (uc ModuleUsecase) Update(ctx context.Context, actor Actor, workspaceID, projectID, id string, patch ModulePatch) (_ ReachedModule, err error) {
	patch.LeadID = lowered(patch.LeadID)
	var people []string
	if patch.LeadID != nil {
		people = named(*patch.LeadID)
	}
	if patch.MemberIDs != nil {
		members := canonicalIDs(*patch.MemberIDs)
		patch.MemberIDs, people = &members, append(people, members...)
	}
	event := moduleEvent(AuditModuleUpdate, workspaceID, projectID, id)
	patch.describe(event.Details)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedModule
	err = uc.manage(ctx, actor, workspaceID, projectID, people, func(w ModuleWriter, p Project) error {
		before, err := w.Module(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if err := before.requireUnarchived(); err != nil {
			return err
		}
		if !sameRevision(patch.From, before.UpdatedAt) {
			return ModuleChanged
		}
		after := before
		patch.apply(&after)
		if err := after.validate(); err != nil {
			return err
		}
		if err := after.requirePeople(ctx, w, p, before); err != nil {
			return err
		}
		if err := w.UpdateModule(ctx, after); err != nil {
			return err
		}
		saved, err = readModule(ctx, w, actor, p.WorkspaceID, p.ID, after.ID)
		return err
	})
	if err != nil {
		return ReachedModule{}, err
	}
	return saved, nil
}

// Archive sets the module with id aside, as the actor last saw it at from. Its work items stay
// as they are, and in it. It returns ModuleArchived when it is set aside already and
// ModuleChanged as Update does.
func (uc ModuleUsecase) Archive(ctx context.Context, actor Actor, workspaceID, projectID, id string, from time.Time) (ReachedModule, error) {
	now := time.Now().UTC()
	return uc.setArchived(ctx, actor, workspaceID, projectID, id, from, AuditModuleArchive, &now)
}

// Unarchive brings the module with id back with its work items. It needs what Archive does,
// and leaves a module that is not set aside as it is.
func (uc ModuleUsecase) Unarchive(ctx context.Context, actor Actor, workspaceID, projectID, id string, from time.Time) (ReachedModule, error) {
	return uc.setArchived(ctx, actor, workspaceID, projectID, id, from, AuditModuleUnarchive, nil)
}

// setArchived stores since when the module is set aside, nil for not at all.
func (uc ModuleUsecase) setArchived(ctx context.Context, actor Actor, workspaceID, projectID, id string, from time.Time, action AuditAction, since *time.Time) (_ ReachedModule, err error) {
	event := moduleEvent(action, workspaceID, projectID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedModule
	err = uc.manage(ctx, actor, workspaceID, projectID, nil, func(w ModuleWriter, p Project) error {
		m, err := w.Module(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if since != nil {
			if err := m.requireUnarchived(); err != nil {
				return err
			}
		}
		if !sameRevision(from, m.UpdatedAt) {
			return ModuleChanged
		}
		if since != nil || m.ArchivedAt != nil {
			if err := w.ArchiveModule(ctx, m, since); err != nil {
				return err
			}
		}
		saved, err = readModule(ctx, w, actor, p.WorkspaceID, p.ID, m.ID)
		return err
	})
	if err != nil {
		return ReachedModule{}, err
	}
	return saved, nil
}

// Delete removes the module with id, which can be archived. Its work items stay as they are.
func (uc ModuleUsecase) Delete(ctx context.Context, actor Actor, workspaceID, projectID, id string) (err error) {
	event := moduleEvent(AuditModuleDelete, workspaceID, projectID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.manage(ctx, actor, workspaceID, projectID, nil, func(w ModuleWriter, p Project) error {
		m, err := w.Module(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		event.Details["name"] = m.Name
		return w.DeleteModule(ctx, m)
	})
}

// moduleEvent returns the event about an action on the module with id.
func moduleEvent(action AuditAction, workspaceID, projectID, id string) AuditEvent {
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "module_id": strings.ToLower(id)}}
}

// manage runs change with the project that lockManaged returns for ManageModules.
func (uc ModuleUsecase) manage(ctx context.Context, actor Actor, workspaceID, projectID string, people []string, change func(w ModuleWriter, p Project) error) error {
	return uc.Repo.WithModuleTransaction(ctx, func(w ModuleWriter) error {
		p, err := lockManaged(ctx, w, actor, workspaceID, projectID, ManageModules, people...)
		if err != nil {
			return err
		}
		return change(w, p)
	})
}
