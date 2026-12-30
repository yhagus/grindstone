package biz

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Preset names a role that every workspace starts with. It confers nothing by
// itself and stays with the role after a rename.
type Preset string

const (
	OwnerPreset  Preset = "owner"
	AdminPreset  Preset = "admin"
	MemberPreset Preset = "member"
	GuestPreset  Preset = "guest"
)

// WorkspaceRole is a set of grants that a workspace assigns at its scopes.
type WorkspaceRole struct {
	ID, WorkspaceID, Name, Description string
	// Preset is empty for a custom role.
	Preset Preset
	Grants []Grant
	// UpdatedAt is later after every change, so it tells two states apart.
	CreatedAt, UpdatedAt time.Time
}

// newWorkspaceRole gives a role to store a new UUIDv7.
func newWorkspaceRole(workspaceID, name, description string, grants []Grant) (WorkspaceRole, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return WorkspaceRole{}, err
	}
	return WorkspaceRole{ID: id.String(), WorkspaceID: workspaceID, Name: name, Description: description, Grants: distinctGrants(grants)}, nil
}

// ScopeRoles names the roles to assign at one scope.
type ScopeRoles struct {
	ScopeID string
	RoleIDs []string
}

// ScopeAssignment is what one user holds at one scope itself.
type ScopeAssignment struct {
	UserID, Name, Email string
	// Roles are ordered by name and carry no grants.
	Roles []WorkspaceRole
}

// roleAssigner gives a role to one more member.
type roleAssigner interface {
	// AssignRole adds the role to what the user holds at the scope.
	AssignRole(ctx context.Context, workspaceID string, to RoleHolder, roleID string) error
}

// presetWriter stores the roles a workspace starts with.
type presetWriter interface {
	// AddPreset stores r unless the workspace has a role of that name.
	AddPreset(ctx context.Context, r WorkspaceRole) (added bool, err error)
	roleAssigner
	// MarkPresetsSeeded keeps later seeds away from the roles of the workspace.
	MarkPresetsSeeded(ctx context.Context, workspaceID string) error
}

// seedPresets adds the presets to the workspace, which is locked or new, and
// assigns the one for owners to its owner.
func seedPresets(ctx context.Context, w presetWriter, workspace Workspace, catalog WorkspaceCatalog) error {
	member := []string{ViewFolder, CreateFolder, UpdateFolder, CreateList, UpdateList, ViewPage, CreatePage, CommentPage, EditPage, CreateComment, ViewWorkItem, ViewWorkItemField,
		CreateWorkItem, EditWorkItemField, EditItemRelationships, EditSubItems, ArchiveWorkItem, CreateAttachment, TrackTime, RequestApproval, SubmitIntake}
	guest := []string{ViewFolder, ViewPage, CommentPage, CreateComment, ViewWorkItem, ViewWorkItemField}
	var owner, admin []string
	for _, p := range catalog {
		// New transitions have no ordinary grants, see ADR 0006.
		if p.Target == RequiredTarget {
			continue
		}
		owner = append(owner, p.Name)
		if p.Name != ManageWorkspaceRoles {
			admin = append(admin, p.Name)
		}
	}
	for _, preset := range []struct {
		key         Preset
		name        string
		permissions []string
	}{{OwnerPreset, "Owner", owner}, {AdminPreset, "Admin", admin}, {MemberPreset, "Member", member}, {GuestPreset, "Guest", guest}} {
		grants := make([]Grant, len(preset.permissions))
		for i, name := range preset.permissions {
			grants[i] = Grant{Permission: name, Condition: ConditionAll}
			if _, known := catalog.permission(grants[i]); !known {
				return fmt.Errorf("the catalog has no grant %q for the preset %s", grants[i], preset.key)
			}
		}
		role, err := newWorkspaceRole(workspace.ID, preset.name, "", grants)
		if err != nil {
			return err
		}
		role.Preset = preset.key
		added, err := w.AddPreset(ctx, role)
		if err != nil {
			return err
		}
		if added && preset.key == OwnerPreset {
			if err := w.AssignRole(ctx, workspace.ID, RoleHolder{workspace.OwnerID, workspace.ID}, role.ID); err != nil {
				return err
			}
		}
	}
	return w.MarkPresetsSeeded(ctx, workspace.ID)
}

// workspaceRoleReader reads one role of a workspace.
type workspaceRoleReader interface {
	// WorkspaceRole returns the role with id of the workspace, or NotFound.
	WorkspaceRole(ctx context.Context, workspaceID, id string) (WorkspaceRole, error)
}

// WorkspaceRoleRepo stores the roles of workspaces and their assignments.
type WorkspaceRoleRepo interface {
	accessReader
	navigationReader
	memberWorkspaceReader
	workspaceRoleReader
	// WorkspaceRoles returns limit roles of the workspace after offset, by name,
	// and how many there are.
	WorkspaceRoles(ctx context.Context, workspaceID string, offset, limit int) ([]WorkspaceRole, int64, error)
	// ScopeAssignments returns limit users who hold roles at the scope itself
	// after offset, by name, and how many there are.
	ScopeAssignments(ctx context.Context, workspaceID, scopeID string, offset, limit int) ([]ScopeAssignment, int64, error)
	WithWorkflowSnapshot(context.Context, func(WorkflowSnapshot) error) error
	WithWorkspaceRoleTransaction(context.Context, func(WorkspaceRoleWriter) error) error
}

// WorkspaceRoleWriter changes roles and assignments inside one transaction.
type WorkspaceRoleWriter interface {
	workspaceLocker
	workspaceAccessReader
	memberChecker
	workspaceRoleReader
	transitionGrantReader
	// ExistingTransitions returns those of targets, each written as
	// Transition.Target does, that a workflow of the workspace has.
	ExistingTransitions(ctx context.Context, workspaceID string, targets []string) ([]string, error)
	// InsertWorkspaceRole stores r. It returns RoleNameTaken when the workspace
	// has a role of that name.
	InsertWorkspaceRole(ctx context.Context, r WorkspaceRole) error
	// UpdateWorkspaceRole stores the name, description and grants of r. It fails
	// as InsertWorkspaceRole does.
	UpdateWorkspaceRole(ctx context.Context, r WorkspaceRole) error
	// ChangeTransitionGrants removes and adds grants of TransitionWorkItem, and makes
	// the UpdatedAt of each role that they name later. It leaves all other grants alone.
	ChangeTransitionGrants(ctx context.Context, workspaceID string, removed, added []RoleGrant) error
	DeleteWorkspaceRole(ctx context.Context, workspaceID, id string) error
	// ReplaceAssignment makes roleIDs the only roles of the holder.
	ReplaceAssignment(ctx context.Context, workspaceID string, to RoleHolder, roleIDs []string) error
	// ScopeAssignment returns the roles of the holder.
	ScopeAssignment(ctx context.Context, of RoleHolder) (ScopeAssignment, error)
}

// canonicalIDs returns ids as PostgreSQL writes them, in order. A client can
// write them in capitals.
func canonicalIDs(ids []string) []string {
	canonical := make([]string, len(ids))
	for i, id := range ids {
		canonical[i] = strings.ToLower(id)
	}
	slices.Sort(canonical)
	return slices.Compact(canonical)
}
