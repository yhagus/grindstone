package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ProjectUsecase shows and changes the projects of a workspace. It returns
// NotFound to anyone who is not a member and for a project that the actor does not
// reach, as Decision.Reaches describes, like one that does not exist. Where the
// actor reaches the project without the permission they need, it returns
// Forbidden.
type ProjectUsecase struct {
	Repo ProjectRepo
	// Catalog names what the actor may do in a project.
	Catalog WorkspaceCatalog
	// Outbox announces the work items that move to other statuses.
	Outbox *Outbox
	Audit  *Auditor
}

// reached returns the project with what the decision permits in it.
func (uc ProjectUsecase) reached(p Project, d Decision) ReachedProject {
	return ReachedProject{Project: p, Permissions: uc.Catalog.unconditional(d, Resource{Kind: ProjectResource, ID: p.ID, ScopeID: p.ID})}
}

// Projects returns limit of the projects that the actor reaches after offset, by
// name, and how many there are. They are the archived ones, or all others.
func (uc ProjectUsecase) Projects(ctx context.Context, actor Actor, workspaceID string, archived bool, offset, limit int) (page []ReachedProject, total int64, err error) {
	err = uc.Repo.WithProjectSnapshot(ctx, func(r ProjectSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		ids := []string{}
		for id, scope := range state.Scopes {
			if scope.Kind == ProjectScope && state.Decide(actor.UserID, id).Reaches() {
				ids = append(ids, id)
			}
		}
		projects, count, err := r.Projects(ctx, workspace.ID, ids, archived, offset, limit)
		if err != nil {
			return err
		}
		total = count
		for _, p := range projects {
			page = append(page, uc.reached(p, state.Decide(actor.UserID, p.ID)))
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}

// Project returns the project with id.
func (uc ProjectUsecase) Project(ctx context.Context, actor Actor, workspaceID, id string) (ReachedProject, error) {
	return uc.find(ctx, actor, workspaceID, func(r ProjectSnapshot, workspaceID string) (Project, error) {
		return r.Project(ctx, workspaceID, id)
	}, false)
}

// ProjectAt returns the project with the current or former identifier, in any
// case. Somebody who does not reach it but may use its intake gets it Limited.
func (uc ProjectUsecase) ProjectAt(ctx context.Context, actor Actor, workspaceID, identifier string) (ReachedProject, error) {
	return uc.find(ctx, actor, workspaceID, func(r ProjectSnapshot, workspaceID string) (Project, error) {
		return r.ProjectAt(ctx, workspaceID, strings.ToUpper(identifier))
	}, true)
}

// find returns the project that take reads. With forIntake it finds one for its intake too.
func (uc ProjectUsecase) find(ctx context.Context, actor Actor, workspaceID string, take func(r ProjectSnapshot, workspaceID string) (Project, error), forIntake bool) (found ReachedProject, err error) {
	err = uc.Repo.WithProjectSnapshot(ctx, func(r ProjectSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		p, err := take(r, workspace.ID)
		if err != nil {
			return err
		}
		state, err := r.ActorAccess(ctx, actor, workspace.ID, p.ID)
		if err != nil {
			return err
		}
		decision := state.Decide(actor.UserID, p.ID)
		if !decision.Reaches() {
			usesIntake := false
			if found, usesIntake = state.intakeProject(actor.UserID, uc.Catalog, p); !usesIntake || !forIntake {
				return NotFound
			}
			return nil
		}
		found = uc.reached(p, decision)
		found.WorkItems, err = r.CountVisibleWorkItems(ctx, actor, workspace.ID, p.ID)
		return err
	})
	if err != nil {
		return ReachedProject{}, err
	}
	return found, nil
}

// NewProject describes a project to create.
type NewProject struct {
	Name, Identifier, Description, Icon string
	Private                             bool
	// LeadID is nil for the creator and empty for nobody.
	LeadID *string
	// DefaultAssigneeID is empty for nobody.
	DefaultAssigneeID string
	// TimeZone is UTC when it is empty.
	TimeZone string
	// ListName is the name of the first list, General when it is empty.
	ListName string
	// WorkflowID is empty for none.
	WorkflowID string
}

// Create stores a project with one list at its root. It needs CreateProject in
// the whole workspace, and AssignWorkspaceRoles there as well for a private one, in
// which the creator holds the roles that decide for them in the workspace. Create
// returns ProjectIdentifierTaken for an identifier that another project of the
// workspace has or had, UnknownTimeZone, and ProjectLeadIneligible or
// ProjectAssigneeIneligible unless these are members with an enabled Staff identity
// who reach the project. UnknownWorkflow tells that the workspace does not have the
// workflow.
func (uc ProjectUsecase) Create(ctx context.Context, actor Actor, workspaceID string, n NewProject) (_ ReachedProject, err error) {
	event := AuditEvent{Action: AuditProjectCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"name": n.Name, "identifier": n.Identifier, "visibility": visibility(n.Private)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	n.WorkflowID = strings.ToLower(n.WorkflowID)
	if n.WorkflowID != "" {
		event.Details["workflow_id"] = n.WorkflowID
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedProject{}, err
	}
	listID, err := uuid.NewV7()
	if err != nil {
		return ReachedProject{}, err
	}
	p := Project{ID: id.String(), Name: n.Name, Identifier: n.Identifier, Description: n.Description, Icon: n.Icon,
		LeadID: actor.UserID, DefaultAssigneeID: strings.ToLower(n.DefaultAssigneeID), TimeZone: "UTC", WorkflowID: n.WorkflowID, CreatedBy: actor.UserID}
	if n.LeadID != nil {
		p.LeadID = strings.ToLower(*n.LeadID)
	}
	if n.TimeZone != "" {
		p.TimeZone = n.TimeZone
	}
	list := Node{ID: listID.String(), ProjectID: p.ID, Kind: ListNode, Name: "General", CreatedBy: actor.UserID}
	if n.ListName != "" {
		list.Name = n.ListName
	}
	var saved ReachedProject
	err = uc.Repo.WithProjectTransaction(ctx, func(w ProjectWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, CreateProject, named(p.LeadID, p.DefaultAssigneeID)...)
		if err != nil {
			return err
		}
		if n.Private {
			if err := requirePermission(ctx, w, actor, workspace.ID, workspace.ID, AssignWorkspaceRoles); err != nil {
				return err
			}
		}
		p.WorkspaceID, list.WorkspaceID = workspace.ID, workspace.ID
		if err := requireTimeZone(p.TimeZone); err != nil {
			return err
		}
		if err := requireWorkflow(ctx, w, workspace.ID, p.WorkflowID); err != nil {
			return err
		}
		if err := w.InsertScope(ctx, workspace.ID, Scope{ID: p.ID, Kind: ProjectScope, ParentID: workspace.ID}); err != nil {
			return err
		}
		if n.Private {
			copied, err := setRestricted(ctx, w, uc.Catalog, actor.UserID, workspace.ID, p.ID, true)
			if err != nil {
				return err
			}
			event.Details["copied_role_ids"] = copied
		}
		if err := requireLead(ctx, w, p); err != nil {
			return err
		}
		if err := requireDefaultAssignee(ctx, w, p); err != nil {
			return err
		}
		if err := w.InsertProject(ctx, p); err != nil {
			return err
		}
		if err := w.InsertNode(ctx, list); err != nil {
			return err
		}
		saved, err = uc.stored(ctx, w, actor, p)
		return err
	})
	if err != nil {
		return ReachedProject{}, err
	}
	event.Details["project_id"] = saved.ID
	return saved, nil
}

// ProjectPatch holds the changes of a project. Nil leaves a field as it is.
type ProjectPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From                                time.Time
	Name, Identifier, Description, Icon *string
	Private                             *bool
	// LeadID and DefaultAssigneeID are empty for nobody.
	LeadID, DefaultAssigneeID *string
	TimeZone                  *string
	// WorkflowID is empty for none.
	WorkflowID *string
	WorkflowSwitch
	// TimeTracking pauses the running timers of the project when it ends.
	TimeTracking *bool
	// Features name every feature once, in the new order.
	Features *[]FeatureSetting
}

// apply changes p. It leaves out whether the project is private, which
// setRestricted changes.
func (patch ProjectPatch) apply(p *Project) {
	replace(&p.Name, patch.Name)
	replace(&p.Identifier, patch.Identifier)
	replace(&p.Description, patch.Description)
	replace(&p.Icon, patch.Icon)
	replace(&p.LeadID, patch.LeadID)
	replace(&p.DefaultAssigneeID, patch.DefaultAssigneeID)
	replace(&p.TimeZone, patch.TimeZone)
	replace(&p.WorkflowID, patch.WorkflowID)
	replace(&p.TimeTracking, patch.TimeTracking)
	replace(&p.FeatureSettings, patch.Features)
}

// details lists the changes that patch requests for the audit trail.
func (patch ProjectPatch) details() map[string]any {
	details := map[string]any{}
	for key, value := range map[string]*string{"name": patch.Name, "identifier": patch.Identifier, "icon": patch.Icon,
		"lead_id": patch.LeadID, "default_assignee_id": patch.DefaultAssigneeID, "time_zone": patch.TimeZone, "workflow_id": patch.WorkflowID} {
		if value != nil {
			details[key] = *value
		}
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.Private != nil {
		details["visibility"] = visibility(*patch.Private)
	}
	if patch.TimeTracking != nil {
		details["time_tracking"] = *patch.TimeTracking
	}
	if patch.Features != nil {
		details["features_changed"] = true
	}
	return details
}

// Update applies patch to the project with id. It needs UpdateProject in the
// project, and AssignWorkspaceRoles there to change whether it is private, which
// setRestricted describes. It returns ProjectArchived, ProjectChanged when the
// project is no longer as the patch started from, UnknownFeatures, what WorkflowSwitch
// describes, and otherwise fails as Create does. The lead and the default assignee are checked when they
// change and when the visibility does, so that a project keeps those who lost
// access later. A former identifier stays with the project, which can return to it.
func (uc ProjectUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch ProjectPatch) (_ ReachedProject, err error) {
	id = strings.ToLower(id)
	patch.LeadID, patch.DefaultAssigneeID, patch.WorkflowID = lowered(patch.LeadID), lowered(patch.DefaultAssigneeID), lowered(patch.WorkflowID)
	details := patch.details()
	details["project_id"] = id
	patch.describe(details)
	event := AuditEvent{Action: AuditProjectUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedProject
	err = uc.Repo.WithProjectTransaction(ctx, func(w ProjectWriter) error {
		var lead, assignee string
		replace(&lead, patch.LeadID)
		replace(&assignee, patch.DefaultAssigneeID)
		workspace, err := lockAround(ctx, w, actor, workspaceID, id, named(lead, assignee)...)
		if err != nil {
			return err
		}
		before, err := w.Project(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		needs := []string{UpdateProject}
		opensOrCloses := patch.Private != nil && *patch.Private != before.Private
		if opensOrCloses {
			needs = append(needs, AssignWorkspaceRoles)
		}
		if _, err := requireReached(ctx, w, actor, workspace.ID, before.ID, needs...); err != nil {
			return err
		}
		if err := before.requireActive(); err != nil {
			return err
		}
		if !sameRevision(patch.From, before.UpdatedAt) {
			return ProjectChanged
		}
		if err := patch.validate(); err != nil {
			return err
		}
		after := before
		patch.apply(&after)
		if after.WorkflowID != before.WorkflowID || patch.asked() {
			if err := requireWorkflow(ctx, w, workspace.ID, after.WorkflowID); err != nil {
				return err
			}
			affected, err := changeDefault(ctx, w, before, after)
			if err != nil {
				return err
			}
			if err := patch.follow(ctx, w, uc.Outbox, actor, affected, details); err != nil {
				return err
			}
		}
		if opensOrCloses {
			copied, err := setRestricted(ctx, w, uc.Catalog, actor.UserID, workspace.ID, before.ID, *patch.Private)
			if err != nil {
				return err
			}
			if len(copied) > 0 {
				details["copied_role_ids"] = copied
			}
		}
		if opensOrCloses || after.LeadID != before.LeadID {
			if err := requireLead(ctx, w, after); err != nil {
				return err
			}
		}
		if opensOrCloses || after.DefaultAssigneeID != before.DefaultAssigneeID {
			if err := requireDefaultAssignee(ctx, w, after); err != nil {
				return err
			}
		}
		if err := w.UpdateProject(ctx, after); err != nil {
			return err
		}
		saved, err = uc.stored(ctx, w, actor, after)
		return err
	})
	if err != nil {
		return ReachedProject{}, err
	}
	return saved, nil
}

// WorkflowImpact returns what choosing the workflow with workflowID, empty for none, as
// the default of the project with id would touch. It changes nothing, needs UpdateProject
// in the project and returns UnknownWorkflow.
func (uc ProjectUsecase) WorkflowImpact(ctx context.Context, actor Actor, workspaceID, id, workflowID string) (impact WorkflowImpact, err error) {
	workflowID = strings.ToLower(workflowID)
	err = uc.Repo.WithProjectSnapshot(ctx, func(r ProjectSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		before, err := r.Project(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, r, actor, workspace.ID, before.ID, UpdateProject); err != nil {
			return err
		}
		if err := requireWorkflow(ctx, r, workspace.ID, workflowID); err != nil {
			return err
		}
		after := before
		after.WorkflowID = workflowID
		affected, err := changeDefault(ctx, r, before, after)
		if err != nil {
			return err
		}
		impact, err = affected.preview(ctx, r, actor)
		return err
	})
	if err != nil {
		return WorkflowImpact{}, err
	}
	return impact, nil
}

// Archive sets the project with id aside, as the actor last saw it at from. It
// needs UpdateProject in the project, and returns ProjectArchived when it is set
// aside already and ProjectChanged as Update does. Nothing expires because of it.
func (uc ProjectUsecase) Archive(ctx context.Context, actor Actor, workspaceID, id string, from time.Time) (ReachedProject, error) {
	now := time.Now().UTC()
	return uc.setArchived(ctx, actor, workspaceID, id, from, AuditProjectArchive, &now)
}

// Unarchive ends the archiving of the project with id. It needs what Archive does,
// and leaves a project that is not set aside as it is.
func (uc ProjectUsecase) Unarchive(ctx context.Context, actor Actor, workspaceID, id string, from time.Time) (ReachedProject, error) {
	return uc.setArchived(ctx, actor, workspaceID, id, from, AuditProjectUnarchive, nil)
}

// setArchived stores since when the project is set aside, nil for not at all.
func (uc ProjectUsecase) setArchived(ctx context.Context, actor Actor, workspaceID, id string, from time.Time, action AuditAction, since *time.Time) (_ ReachedProject, err error) {
	event := AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"project_id": strings.ToLower(id)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedProject
	err = uc.Repo.WithProjectTransaction(ctx, func(w ProjectWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		p, err := w.Project(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := requireReached(ctx, w, actor, workspace.ID, p.ID, UpdateProject); err != nil {
			return err
		}
		if since != nil {
			if err := p.requireActive(); err != nil {
				return err
			}
		}
		if !sameRevision(from, p.UpdatedAt) {
			return ProjectChanged
		}
		if since != nil || p.ArchivedAt != nil {
			p.ArchivedAt = since
			if err := w.UpdateProject(ctx, p); err != nil {
				return err
			}
		}
		saved, err = uc.stored(ctx, w, actor, p)
		return err
	})
	if err != nil {
		return ReachedProject{}, err
	}
	return saved, nil
}

// validate checks what the request rules cannot.
func (patch ProjectPatch) validate() error {
	if patch.TimeZone != nil {
		if err := requireTimeZone(*patch.TimeZone); err != nil {
			return err
		}
	}
	if patch.Features != nil {
		return requireEveryFeature(*patch.Features)
	}
	return nil
}

// stored returns p as it is now, with what the actor may do in it.
func (uc ProjectUsecase) stored(ctx context.Context, w ProjectWriter, actor Actor, p Project) (ReachedProject, error) {
	saved, err := w.Project(ctx, p.WorkspaceID, p.ID)
	if err != nil {
		return ReachedProject{}, err
	}
	state, err := w.ActorAccess(ctx, actor, p.WorkspaceID, p.ID)
	if err != nil {
		return ReachedProject{}, err
	}
	return uc.reached(saved, state.Decide(actor.UserID, p.ID)), nil
}

// requireLead returns ProjectLeadIneligible unless the lead of p is eligible, as
// requireEligible describes.
func requireLead(ctx context.Context, r accessReader, p Project) error {
	return requireEligible(ctx, r, p, p.LeadID, ProjectLeadIneligible)
}

// requireDefaultAssignee returns ProjectAssigneeIneligible unless the default
// assignee of p is eligible, as requireEligible describes.
func requireDefaultAssignee(ctx context.Context, r accessReader, p Project) error {
	return requireEligible(ctx, r, p, p.DefaultAssigneeID, ProjectAssigneeIneligible)
}

// requireEligible returns nil for nobody, which is an empty userID, and for a member
// with an enabled Staff identity who reaches p as it is now. For anyone else it
// returns ineligible, without telling what is missing. Call it after the scope of p
// has its final state and before p is stored.
func requireEligible(ctx context.Context, r accessReader, p Project, userID string, ineligible Failure) error {
	if userID == "" {
		return nil
	}
	_, err := requireReached(ctx, r, Actor{UserID: userID, Identity: StaffIdentity}, p.WorkspaceID, p.ID)
	if errors.Is(err, NotFound) || errors.Is(err, Forbidden) {
		return ineligible
	}
	return err
}

// staffReader reads who can have rights in a workspace, and which.
type staffReader interface {
	workspaceAccessReader
	// StaffMembers returns the members of the workspace with an enabled Staff identity
	// whose name or address contains query in any case, by name.
	StaffMembers(ctx context.Context, workspaceID, query string) ([]Member, error)
}

// findStaff returns limit of those StaffMembers whom listed accepts after offset, by name, and how many
// it accepts. It reads the members and the access of the workspace once, however many there are.
func findStaff(ctx context.Context, r staffReader, workspaceID, query string, offset, limit int, listed func(state AccessState, userID string) bool) ([]Member, int, error) {
	members, err := r.StaffMembers(ctx, workspaceID, query)
	if err != nil || len(members) == 0 {
		return nil, 0, err
	}
	state, err := r.WorkspaceAccess(ctx, workspaceID)
	if err != nil {
		return nil, 0, err
	}
	members = slices.DeleteFunc(members, func(m Member) bool { return !listed(state, m.UserID) })
	start := min(offset, len(members))
	return members[start:min(start+limit, len(members))], len(members), nil
}

// eligiblePeople returns whether a user is eligible in p, for many users at once: a member with
// an enabled Staff identity who reaches the project, as requireEligible asks for one.
func eligiblePeople(ctx context.Context, r staffReader, p Project) (func(userID string) bool, error) {
	state, err := r.WorkspaceAccess(ctx, p.WorkspaceID)
	if err != nil {
		return nil, err
	}
	staff, err := r.StaffMembers(ctx, p.WorkspaceID, "")
	if err != nil {
		return nil, err
	}
	members := make(map[string]bool, len(staff))
	for _, m := range staff {
		members[m.UserID] = true
	}
	return func(userID string) bool { return members[userID] && state.Decide(userID, p.ID).Reaches() }, nil
}

// named returns the IDs that are not empty.
func named(ids ...string) []string {
	var found []string
	for _, id := range ids {
		if id != "" {
			found = append(found, id)
		}
	}
	return found
}

// lowered returns id as PostgreSQL writes it. A client can write it in capitals.
func lowered(id *string) *string {
	if id == nil {
		return nil
	}
	canonical := strings.ToLower(*id)
	return &canonical
}
