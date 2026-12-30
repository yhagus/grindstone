package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workspaceRole struct {
	ID, WorkspaceID, Name, Description string
	Preset                             *biz.Preset
	CreatedAt, UpdatedAt               time.Time
}

func (workspaceRole) TableName() string { return "roles" }

func (row workspaceRole) entity() biz.WorkspaceRole {
	r := biz.WorkspaceRole{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Description: row.Description,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if row.Preset != nil {
		r.Preset = *row.Preset
	}
	return r
}

type workspaceGrant struct {
	RoleID, Permission string
	Condition          biz.GrantCondition
	Target             string
}

func (workspaceGrant) TableName() string { return "role_permissions" }

type scopedRole struct {
	UserID, RoleID       string
	IdentityType         biz.IdentityType
	WorkspaceID, ScopeID string
}

func (scopedRole) TableName() string { return "user_roles" }

// findWorkspaceRoles returns the roles that query finds, with their grants.
func findWorkspaceRoles(query *gorm.DB) ([]biz.WorkspaceRole, error) {
	var rows []workspaceRole
	if err := query.Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	var stored []workspaceGrant
	db := query.Session(&gorm.Session{NewDB: true})
	if err := db.Where("role_id IN ?", ids).Order("permission, condition, target").Find(&stored).Error; err != nil {
		return nil, err
	}
	grants := make(map[string][]biz.Grant, len(rows))
	for _, g := range stored {
		grants[g.RoleID] = append(grants[g.RoleID], biz.Grant{Permission: g.Permission, Condition: g.Condition, Target: g.Target})
	}
	roles := make([]biz.WorkspaceRole, len(rows))
	for i, row := range rows {
		roles[i] = row.entity()
		roles[i].Grants = grants[row.ID]
	}
	return roles, nil
}

func takeWorkspaceRole(db *gorm.DB, workspaceID, id string) (biz.WorkspaceRole, error) {
	roles, err := findWorkspaceRoles(db.Where("workspace_id = ? AND id = ?", workspaceID, id))
	if err != nil {
		return biz.WorkspaceRole{}, err
	}
	if len(roles) == 0 {
		return biz.WorkspaceRole{}, biz.NotFound
	}
	return roles[0], nil
}

func (s *Store) WorkspaceRole(ctx context.Context, workspaceID, id string) (biz.WorkspaceRole, error) {
	return takeWorkspaceRole(s.db.WithContext(ctx), workspaceID, id)
}

func (s *Store) WorkspaceRoles(ctx context.Context, workspaceID string, offset, limit int) ([]biz.WorkspaceRole, int64, error) {
	db := s.db.WithContext(ctx)
	var count int64
	if err := db.Model(&workspaceRole{}).Where("workspace_id = ?", workspaceID).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	roles, err := findWorkspaceRoles(db.Where("workspace_id = ?", workspaceID).Order("name, id").Limit(limit).Offset(offset))
	return roles, count, err
}

// AllWorkspaceRoles implements the reading of all roles in biz.WorkflowSnapshot.
func (s *Store) AllWorkspaceRoles(ctx context.Context, workspaceID string) ([]biz.WorkspaceRole, error) {
	return findWorkspaceRoles(s.db.WithContext(ctx).Where("workspace_id = ?", workspaceID).Order("name, id"))
}

func (s *Store) ScopeAssignments(ctx context.Context, workspaceID, scopeID string, offset, limit int) ([]biz.ScopeAssignment, int64, error) {
	db := s.db.WithContext(ctx)
	holders := db.Table("users").Where("id IN (SELECT user_id FROM user_roles WHERE workspace_id = ? AND scope_id = ?)", workspaceID, scopeID).
		Session(&gorm.Session{})
	var count int64
	if err := holders.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	assignments, err := findAssignments(holders.Order("name, id").Limit(limit).Offset(offset), scopeID)
	return assignments, count, err
}

// findAssignments returns what the users that query finds hold at the scope.
func findAssignments(query *gorm.DB, scopeID string) ([]biz.ScopeAssignment, error) {
	var users []user
	if err := query.Select("id", "name", "email").Find(&users).Error; err != nil || len(users) == 0 {
		return nil, err
	}
	assignments := make([]biz.ScopeAssignment, len(users))
	index := make(map[string]int, len(users))
	ids := make([]string, len(users))
	for i, u := range users {
		assignments[i] = biz.ScopeAssignment{UserID: u.ID, Name: u.Name, Email: u.Email}
		index[u.ID], ids[i] = i, u.ID
	}
	var held []struct{ UserID, ID, Name string }
	db := query.Session(&gorm.Session{NewDB: true})
	err := db.Table("user_roles").Select("user_roles.user_id, roles.id, roles.name").Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.scope_id = ? AND user_roles.user_id IN ?", scopeID, ids).Order("roles.name, roles.id").Find(&held).Error
	if err != nil {
		return nil, err
	}
	for _, row := range held {
		a := &assignments[index[row.UserID]]
		a.Roles = append(a.Roles, biz.WorkspaceRole{ID: row.ID, Name: row.Name})
	}
	return assignments, nil
}

// UnseededWorkspace implements biz.WorkspaceSeedRepo.
func (s *Store) UnseededWorkspace(ctx context.Context) (biz.Workspace, bool, error) {
	var w biz.Workspace
	found := currentWorkspaces(s.db.WithContext(ctx)).
		Where("workspaces.presets_seeded_at IS NULL OR workspaces.categories_seeded_at IS NULL OR workspaces.work_item_catalogs_seeded_at IS NULL OR workspaces.estimation_scales_seeded_at IS NULL OR NOT EXISTS (SELECT FROM triage_statuses WHERE workspace_id = workspaces.id)").Order("workspaces.id").Limit(1).Find(&w)
	return w, found.RowsAffected == 1, found.Error
}

// WithWorkspaceRoleTransaction runs fn in a transaction covering the roles of a
// workspace and their assignments.
func (s *Store) WithWorkspaceRoleTransaction(ctx context.Context, fn func(biz.WorkspaceRoleWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) WorkspaceRole(ctx context.Context, workspaceID, id string) (biz.WorkspaceRole, error) {
	return takeWorkspaceRole(w.tx.WithContext(ctx), workspaceID, id)
}

func (w workspaceWriter) AllWorkspaceRoles(ctx context.Context, workspaceID string) ([]biz.WorkspaceRole, error) {
	return (&Store{db: w.tx}).AllWorkspaceRoles(ctx, workspaceID)
}

func (w workspaceWriter) InsertWorkspaceRole(ctx context.Context, r biz.WorkspaceRole) error {
	tx := w.tx.WithContext(ctx)
	if err := roleWriteError(tx.Create(newWorkspaceRoleRow(r)).Error); err != nil {
		return err
	}
	return insertGrants(tx, r)
}

func newWorkspaceRoleRow(r biz.WorkspaceRole) *workspaceRole {
	row := &workspaceRole{ID: r.ID, WorkspaceID: r.WorkspaceID, Name: r.Name, Description: r.Description}
	if r.Preset != "" {
		row.Preset = &r.Preset
	}
	return row
}

func insertGrants(tx *gorm.DB, r biz.WorkspaceRole) error {
	if len(r.Grants) == 0 {
		return nil
	}
	rows := make([]workspaceGrant, len(r.Grants))
	for i, g := range r.Grants {
		rows[i] = workspaceGrant{RoleID: r.ID, Permission: g.Permission, Condition: g.Condition, Target: g.Target}
	}
	return tx.Create(&rows).Error
}

func (w workspaceWriter) UpdateWorkspaceRole(ctx context.Context, r biz.WorkspaceRole) error {
	tx := w.tx.WithContext(ctx)
	changes := map[string]any{"name": r.Name, "description": r.Description, "updated_at": nextUpdate()}
	if err := roleWriteError(tx.Model(&workspaceRole{}).Where("workspace_id = ? AND id = ?", r.WorkspaceID, r.ID).Updates(changes).Error); err != nil {
		return err
	}
	if err := tx.Where("role_id = ?", r.ID).Delete(&workspaceGrant{}).Error; err != nil {
		return err
	}
	return insertGrants(tx, r)
}

func (w workspaceWriter) DeleteWorkspaceRole(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&workspaceRole{}).Error
}

func (w workspaceWriter) ReplaceAssignment(ctx context.Context, workspaceID string, to biz.RoleHolder, roleIDs []string) error {
	tx := w.tx.WithContext(ctx)
	if err := tx.Where("scope_id = ? AND user_id = ?", to.ScopeID, to.UserID).Delete(&scopedRole{}).Error; err != nil {
		return err
	}
	for _, id := range roleIDs {
		if err := w.AssignRole(ctx, workspaceID, to, id); err != nil {
			return err
		}
	}
	return nil
}

func (w workspaceWriter) AssignRole(ctx context.Context, workspaceID string, to biz.RoleHolder, roleID string) error {
	return w.tx.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&scopedRole{UserID: to.UserID, RoleID: roleID, IdentityType: biz.StaffIdentity, WorkspaceID: workspaceID, ScopeID: to.ScopeID}).Error
}

func (w workspaceWriter) UnassignRole(ctx context.Context, to biz.RoleHolder, roleID string) error {
	return w.tx.WithContext(ctx).Where("scope_id = ? AND user_id = ? AND role_id = ?", to.ScopeID, to.UserID, roleID).Delete(&scopedRole{}).Error
}

func (w workspaceWriter) ScopeAssignment(ctx context.Context, of biz.RoleHolder) (biz.ScopeAssignment, error) {
	assignments, err := findAssignments(w.tx.WithContext(ctx).Table("users").Where("id = ?", of.UserID), of.ScopeID)
	if err != nil {
		return biz.ScopeAssignment{}, err
	}
	if len(assignments) == 0 {
		return biz.ScopeAssignment{}, errors.New("the user of an assignment is missing")
	}
	return assignments[0], nil
}

func (w workspaceWriter) AddPreset(ctx context.Context, r biz.WorkspaceRole) (bool, error) {
	tx := w.tx.WithContext(ctx)
	created := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "workspace_id"}, {Name: "name"}}, DoNothing: true}).Create(newWorkspaceRoleRow(r))
	if created.Error != nil || created.RowsAffected == 0 {
		return false, created.Error
	}
	return true, insertGrants(tx, r)
}

func (w workspaceWriter) Presets(ctx context.Context, workspaceID string) (map[biz.Preset]string, error) {
	var rows []workspaceRole
	if err := w.tx.WithContext(ctx).Where("workspace_id = ? AND preset IS NOT NULL", workspaceID).Find(&rows).Error; err != nil {
		return nil, err
	}
	presets := make(map[biz.Preset]string, len(rows))
	for _, row := range rows {
		presets[*row.Preset] = row.ID
	}
	return presets, nil
}

func (w workspaceWriter) MarkPresetsSeeded(ctx context.Context, workspaceID string) error {
	return w.tx.WithContext(ctx).Table("workspaces").Where("id = ?", workspaceID).Update("presets_seeded_at", time.Now().UTC()).Error
}
