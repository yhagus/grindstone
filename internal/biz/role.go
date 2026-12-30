package biz

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

type Role struct {
	CreatedAt, UpdatedAt time.Time
	ID                   string
	Name                 string
	Description          string
	IsSystem             bool
	Permissions          []string
}

// AdminRole is the system role that holds every permission.
const AdminRole = "admin"

// AssignedTo returns the identities that receive r when it is assigned to a
// user, given its grants. A role with a grant that Staff cannot use, or admin,
// belongs to administrator and any other role to staff. The system role user
// always belongs to staff and, while it has such a grant, to administrator too.
// Existing assignments of a custom role follow when it gets its first grant of
// that kind or loses its last one. Those of the system role user stay as they
// are: every registered user holds it, and a grant would make all of them
// Administrators. 00008_user_identities.sql applied the same rule to earlier
// assignments, when Staff could use no permission.
func (r Role) AssignedTo() []IdentityType {
	administrative := slices.ContainsFunc(r.Permissions, func(name string) bool {
		return !permissionWorksUnder(name, StaffIdentity)
	})
	switch {
	case r.IsSystem && r.Name == DefaultRole && administrative:
		return []IdentityType{AdministratorIdentity, StaffIdentity}
	case r.IsSystem && r.Name == DefaultRole:
		return []IdentityType{StaffIdentity}
	case r.IsSystem && r.Name == AdminRole || administrative:
		return []IdentityType{AdministratorIdentity}
	default:
		return []IdentityType{StaffIdentity}
	}
}

// administratorOnly and eitherIdentity are the identities a permission can
// work under.
var (
	administratorOnly = []IdentityType{AdministratorIdentity}
	eitherIdentity    = []IdentityType{AdministratorIdentity, StaffIdentity}
)

// permissionCatalog lists every permission with the identities it works under.
// Another identity cannot exercise it, whatever its roles grant.
var permissionCatalog = []struct {
	name       string
	identities []IdentityType
}{
	{"users:read", administratorOnly},
	{"users:create", administratorOnly},
	{"users:update", administratorOnly},
	{"users:delete", administratorOnly},
	{"roles:read", administratorOnly},
	{"roles:create", administratorOnly},
	{"roles:update", administratorOnly},
	{"roles:delete", administratorOnly},
	{"sessions:read", administratorOnly},
	{"sessions:revoke", administratorOnly},
	{"settings:read", administratorOnly},
	{"settings:update", administratorOnly},
	{"invitations:read", administratorOnly},
	{"invitations:create", administratorOnly},
	{"invitations:revoke", administratorOnly},
	{"workspaces:read", administratorOnly},
	{"workspaces:create", eitherIdentity},
	{"storage:read", administratorOnly},
	{ExportAudit, administratorOnly},
}

// Permissions returns the permission catalog roles grant from.
func Permissions() []string {
	names := make([]string, len(permissionCatalog))
	for i, p := range permissionCatalog {
		names[i] = p.name
	}
	return names
}

func permissionWorksUnder(name string, identity IdentityType) bool {
	for _, p := range permissionCatalog {
		if p.name == name {
			return slices.Contains(p.identities, identity)
		}
	}
	return false
}

// RoleWriter changes roles inside one transaction, which no other change of
// roles or of their assignments overlaps.
type RoleWriter interface {
	// Role returns the role with the given ID and its grants, or NotFound.
	Role(id string) (Role, error)
	// MoveAssignments puts the assignments of the role with the given ID under
	// the identity to. Holders who lack it receive it, and those left without an
	// administrator role lose that identity. A disabled identity stays disabled.
	// Call it before changing the role: users are locked before roles.
	MoveAssignments(id string, to IdentityType) error
	UpdateRole(Role) error
	DeleteRole(string) error
	ReplaceGrants(string, []string) error
	InsertRole(context.Context, Role) error
	Grant(context.Context, string, []string) error
}

type RoleRepo interface {
	Roles(context.Context, string) ([]Role, error)
	WithRoleTransaction(context.Context, func(RoleWriter) error) error
}

func validateGrants(grants []string) error {
	catalog := Permissions()
	for _, p := range grants {
		if !slices.Contains(catalog, p) {
			return UnknownPermission
		}
	}
	return nil
}

type RolePatch struct {
	Name, Description *string
	Permissions       *[]string
}

// newRole validates the grants of a role to create and gives it a new
// UUIDv7.
func newRole(name, description string, permissions []string) (Role, error) {
	if err := validateGrants(permissions); err != nil {
		return Role{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Role{}, err
	}
	return Role{ID: id.String(), Name: name, Description: description, Permissions: permissions}, nil
}

// insertRole stores role with its grants in one transaction and returns it
// as saved.
func insertRole(ctx context.Context, repo RoleRepo, role Role) (Role, error) {
	err := repo.WithRoleTransaction(ctx, func(tx RoleWriter) error {
		if err := tx.InsertRole(ctx, role); err != nil {
			return err
		}
		if err := tx.Grant(ctx, role.ID, role.Permissions); err != nil {
			return err
		}
		saved, err := tx.Role(role.ID)
		role = saved
		return err
	})
	if err != nil {
		return Role{}, err
	}
	return role, nil
}

// updateRole applies patch to the role with the given ID in one
// transaction. System roles keep their names, and the admin role keeps
// every permission. A custom role whose grants move it to the other identity
// takes its holders along, see Role.AssignedTo.
func updateRole(ctx context.Context, repo RoleRepo, id string, patch RolePatch) (Role, error) {
	if patch.Permissions != nil {
		if err := validateGrants(*patch.Permissions); err != nil {
			return Role{}, err
		}
	}
	var saved Role
	err := repo.WithRoleTransaction(ctx, func(tx RoleWriter) error {
		r, err := tx.Role(id)
		if err != nil {
			return err
		}
		if patch.Name != nil {
			if r.IsSystem && *patch.Name != r.Name {
				return RoleProtected
			}
			r.Name = *patch.Name
		}
		if patch.Description != nil {
			r.Description = *patch.Description
		}
		if patch.Permissions != nil {
			before := r.AssignedTo()
			r.Permissions = *patch.Permissions
			if r.IsSystem && r.Name == AdminRole {
				r.Permissions = Permissions()
			}
			// A custom role belongs to exactly one identity.
			if after := r.AssignedTo(); !r.IsSystem && after[0] != before[0] {
				if err := tx.MoveAssignments(id, after[0]); err != nil {
					return err
				}
			}
		}
		if err := tx.UpdateRole(r); err != nil {
			return err
		}
		if patch.Permissions != nil {
			if err := tx.ReplaceGrants(id, r.Permissions); err != nil {
				return err
			}
		}
		saved, err = tx.Role(id)
		return err
	})
	return saved, err
}

// deleteRole removes the role with the given ID unless it is a system role.
func deleteRole(ctx context.Context, repo RoleRepo, id string) error {
	return repo.WithRoleTransaction(ctx, func(tx RoleWriter) error {
		r, err := tx.Role(id)
		if err != nil {
			return err
		}
		if r.IsSystem {
			return RoleProtected
		}
		return tx.DeleteRole(id)
	})
}

// rolePatchDetails lists the changes patch requests for the audit trail.
func rolePatchDetails(patch RolePatch) map[string]any {
	details := map[string]any{}
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.Permissions != nil {
		details["permissions"] = *patch.Permissions
	}
	return details
}
