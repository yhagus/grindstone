package data

import (
	"context"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type userIdentity struct {
	UserID       string
	IdentityType biz.IdentityType
	Enabled      bool
}

// userRole is an assignment for the whole installation. scopedRole is one within
// a workspace in the same table.
type userRole struct {
	UserID, RoleID string
	IdentityType   biz.IdentityType
}

// installationAssignments limits a query on user_roles to assignments for the
// whole installation, which name no workspace.
func installationAssignments(db *gorm.DB) *gorm.DB {
	return db.Where("user_roles.workspace_id IS NULL")
}

func (s *Store) AvailableIdentities(ctx context.Context, userID, provider string) ([]biz.IdentityType, error) {
	return availableIdentities(s.db.WithContext(ctx), userID, provider)
}

// availableIdentities decides which identities a session of the user through
// provider can act under. A disabled or unlinked provider permits none.
func availableIdentities(db *gorm.DB, userID, provider string) ([]biz.IdentityType, error) {
	var available []biz.IdentityType
	err := db.Table("user_identities").
		Joins("JOIN user_provider_links USING (user_id)").
		Joins("JOIN sign_in_providers USING (provider)").
		Joins("JOIN sign_in_provider_identities USING (provider, identity_type)").
		Where("user_id = ? AND provider = ? AND user_identities.enabled AND sign_in_providers.enabled", userID, provider).
		Order("identity_type").Pluck("identity_type", &available).Error
	return available, err
}

// insertUser stores u, who can sign in locally, without an identity yet.
func insertUser(tx *gorm.DB, u biz.User) error {
	row := user{ID: u.ID, Name: u.Name, Email: u.Email, PasswordDigest: u.PasswordDigest, EmailVerified: u.EmailVerified}
	if err := tx.Create(&row).Error; err != nil {
		return userError(err)
	}
	return linkLocal(tx, u.ID)
}

// linkLocal lets the user sign in with the password stored here.
func linkLocal(tx *gorm.DB, userID string) error {
	return tx.Exec("INSERT INTO user_provider_links(provider,subject,user_id) VALUES (?,?,?)", biz.LocalProvider, userID, userID).Error
}

// ensureIdentity gives the user an enabled identity of the kind unless they
// hold one. A disabled one stays disabled.
func ensureIdentity(tx *gorm.DB, userID string, kind biz.IdentityType) error {
	return tx.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&userIdentity{UserID: userID, IdentityType: kind, Enabled: true}).Error
}

// setIdentity enables or disables the user's identity of the kind, adding it
// when it is missing. Disabling voids the access tokens of sessions that act
// under it, so enabling it again revives none of them. The owner of a workspace
// keeps the Staff identity: disabling it returns biz.WorkspaceOwnerProtected.
func setIdentity(tx *gorm.DB, userID string, kind biz.IdentityType, enabled bool) error {
	if err := lockUser(tx, userID); err != nil {
		return err
	}
	if !enabled && kind == biz.StaffIdentity {
		if err := protectOwner(tx, userID); err != nil {
			return err
		}
	}
	if !enabled {
		// A session may be selecting this identity right now. Locking all of
		// them first makes the update below see that choice, and makes a later
		// choice wait and find the identity disabled.
		if _, err := lockSessions(tx, "user_id = ?", userID); err != nil {
			return err
		}
	}
	err := tx.Exec(`INSERT INTO user_identities(user_id, identity_type, enabled) VALUES (?, ?, ?)
		ON CONFLICT (user_id, identity_type) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = now()`, userID, kind, enabled).Error
	if err != nil || enabled {
		return err
	}
	if kind == biz.StaffIdentity {
		if err := pauseTimers(tx, "entry.user_id = @user", map[string]any{"user": userID}); err != nil {
			return err
		}
	}
	return tx.Model(&session{}).Where("user_id = ? AND active_identity = ? AND revoked_at IS NULL", userID, kind).
		Update("identity_generation", gorm.Expr("identity_generation + 1")).Error
}

// replaceRoles makes roleIDs the user's only roles in the installation, each
// under the identities it belongs to. Without an administrator role the user
// stops being an Administrator, but a disabled identity stays on record, so a
// later role cannot bring it back enabled. A user left without an identity
// becomes Staff. Call it with the settings and the user row locked.
func replaceRoles(tx *gorm.DB, userID string, roleIDs []string) error {
	assignments, err := assign(tx, userID, roleIDs)
	if err != nil {
		return err
	}
	if err := installationAssignments(tx).Where("user_id = ?", userID).Delete(&userRole{}).Error; err != nil {
		return err
	}
	if !slices.ContainsFunc(assignments, func(a userRole) bool { return a.IdentityType == biz.AdministratorIdentity }) {
		err := tx.Where("user_id = ? AND identity_type = ? AND enabled", userID, biz.AdministratorIdentity).Delete(&userIdentity{}).Error
		if err != nil {
			return err
		}
	}
	for _, a := range assignments {
		if err := ensureIdentity(tx, userID, a.IdentityType); err != nil {
			return err
		}
	}
	var held int64
	if err := tx.Model(&userIdentity{}).Where("user_id = ?", userID).Count(&held).Error; err != nil {
		return err
	}
	if held == 0 {
		if err := ensureIdentity(tx, userID, biz.StaffIdentity); err != nil {
			return err
		}
	}
	if len(assignments) == 0 {
		return nil
	}
	return tx.Create(&assignments).Error
}

// moveAssignments puts every assignment of a custom role of the installation
// under the identity kind, which its holders receive when they lack it. A
// disabled one stays disabled, and a holder with no enabled identity receives a
// disabled one, so that editing a role reactivates no account. Holders left
// without an administrator role stop being Administrators, as in replaceRoles.
// Call it with the settings locked for update, so that nobody else gets or
// loses the role meanwhile.
func moveAssignments(tx *gorm.DB, roleID string, kind biz.IdentityType) error {
	holders := func() *gorm.DB {
		return installationAssignments(tx.Model(&userRole{})).Select("user_id").Where("role_id = ?", roleID)
	}
	var locked []string
	err := tx.Model(&user{}).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN (?)", holders()).Order("id").Pluck("id", &locked).Error
	if err != nil || len(locked) == 0 {
		return err
	}
	err = tx.Exec(`INSERT INTO user_identities(user_id, identity_type, enabled)
		SELECT user_id, ?, EXISTS (SELECT FROM user_identities AS held WHERE held.user_id = user_roles.user_id AND held.enabled)
		FROM user_roles WHERE role_id = ? AND workspace_id IS NULL
		ON CONFLICT DO NOTHING`, kind, roleID).Error
	if err != nil {
		return err
	}
	if err := installationAssignments(tx.Model(&userRole{})).Where("role_id = ?", roleID).Update("identity_type", kind).Error; err != nil {
		return err
	}
	if kind == biz.AdministratorIdentity {
		return nil
	}
	return tx.Where("identity_type = ? AND enabled AND user_id IN (?)", biz.AdministratorIdentity, holders()).
		Where("NOT EXISTS (SELECT FROM user_roles WHERE user_roles.user_id = user_identities.user_id AND user_roles.identity_type = user_identities.identity_type AND user_roles.workspace_id IS NULL)").
		Delete(&userIdentity{}).Error
}

// assign returns the assignments that give the user roleIDs. A role of a
// workspace is biz.UnknownRole here. The lock on the settings keeps their
// grants until the assignments are stored.
func assign(tx *gorm.DB, userID string, roleIDs []string) ([]userRole, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	var rows []role
	if err := installationRoles(tx.Clauses(clause.Locking{Strength: "SHARE"})).Where("id IN ?", roleIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) != len(roleIDs) {
		return nil, biz.UnknownRole
	}
	var grants []rolePermission
	if err := tx.Where("role_id IN ?", roleIDs).Find(&grants).Error; err != nil {
		return nil, err
	}
	var assignments []userRole
	for _, row := range rows {
		r := biz.Role{ID: row.ID, Name: row.Name, IsSystem: row.IsSystem}
		for _, g := range grants {
			if g.RoleID == r.ID {
				r.Permissions = append(r.Permissions, g.Permission)
			}
		}
		for _, kind := range r.AssignedTo() {
			assignments = append(assignments, userRole{UserID: userID, RoleID: r.ID, IdentityType: kind})
		}
	}
	return assignments, nil
}
