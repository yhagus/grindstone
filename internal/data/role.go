package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// WithRoleTransaction runs fn in a transaction that no other change of roles
// or of their assignments overlaps.
func (s *Store) WithRoleTransaction(ctx context.Context, fn func(biz.RoleWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockSettings(tx, "UPDATE"); err != nil {
			return err
		}
		return fn(roleWriter{tx})
	})
}

type roleWriter struct{ tx *gorm.DB }

// role is a role of the installation. workspaceRole is one of a workspace in the
// same table.
type role struct {
	CreatedAt, UpdatedAt time.Time
	ID                   string
	Name                 string
	Description          string
	IsSystem             bool
}

// installationRoles limits a query on roles to those of the installation, which
// belong to no workspace.
func installationRoles(db *gorm.DB) *gorm.DB { return db.Where("roles.workspace_id IS NULL") }

type rolePermission struct {
	RoleID     string
	Permission string
}

func (w roleWriter) InsertRole(ctx context.Context, r biz.Role) error {
	return roleWriteError(w.tx.WithContext(ctx).Create(&role{ID: r.ID, Name: r.Name, Description: r.Description, IsSystem: r.IsSystem}).Error)
}

func (w roleWriter) Grant(ctx context.Context, id string, permissions []string) error {
	if len(permissions) == 0 {
		return nil
	}
	grants := make([]rolePermission, len(permissions))
	for i, p := range permissions {
		grants[i] = rolePermission{RoleID: id, Permission: p}
	}
	return w.tx.WithContext(ctx).Create(&grants).Error
}

func (s *Store) Roles(ctx context.Context, id string) ([]biz.Role, error) {
	return readRoles(s.db.WithContext(ctx), id)
}

func readRoles(db *gorm.DB, id string) ([]biz.Role, error) {
	q := installationRoles(db.Table("roles")).Select("roles.*, role_permissions.permission").Joins("LEFT JOIN role_permissions ON roles.id = role_permissions.role_id").Order("roles.name, role_permissions.permission")
	if id != "" {
		q = q.Where("roles.id = ?", id)
	}
	var rows []struct {
		ID, Name, Description string
		IsSystem              bool
		CreatedAt, UpdatedAt  time.Time
		Permission            *string
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	var roles []biz.Role
	for _, row := range rows {
		if len(roles) == 0 || roles[len(roles)-1].ID != row.ID {
			roles = append(roles, biz.Role{ID: row.ID, Name: row.Name, Description: row.Description, IsSystem: row.IsSystem, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
		}
		if row.Permission != nil {
			r := &roles[len(roles)-1]
			r.Permissions = append(r.Permissions, *row.Permission)
		}
	}
	if id != "" && len(roles) == 0 {
		return nil, biz.NotFound
	}
	return roles, nil
}

func roleWriteError(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.RoleNameTaken
	}
	return err
}

func (w roleWriter) Role(id string) (biz.Role, error) {
	var row role
	err := installationRoles(w.tx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Role{}, biz.NotFound
	}
	if err != nil {
		return biz.Role{}, err
	}
	var grants []string
	err = w.tx.Model(&rolePermission{}).Where("role_id = ?", id).Order("permission").Pluck("permission", &grants).Error
	return biz.Role{ID: row.ID, Name: row.Name, Description: row.Description, IsSystem: row.IsSystem, Permissions: grants, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, err
}

func (w roleWriter) MoveAssignments(id string, to biz.IdentityType) error {
	return moveAssignments(w.tx, id, to)
}

func (w roleWriter) UpdateRole(r biz.Role) error {
	return roleWriteError(installationRoles(w.tx.Model(&role{})).Where("id = ?", r.ID).Updates(map[string]any{"name": r.Name, "description": r.Description}).Error)
}

func (w roleWriter) DeleteRole(id string) error {
	return installationRoles(w.tx).Where("id = ?", id).Delete(&role{}).Error
}
