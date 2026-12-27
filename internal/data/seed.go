package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type user struct {
	ID, Email, Name, PasswordDigest string
	EmailVerified                   bool
	CreatedAt, UpdatedAt            time.Time
}

type seedWriter struct{ roleWriter }

// WithSeedTransaction runs fn in a transaction that no change of roles or of
// their assignments overlaps.
func (s *Store) WithSeedTransaction(ctx context.Context, fn func(biz.SeedWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockSettings(tx, "UPDATE"); err != nil {
			return err
		}
		return fn(seedWriter{roleWriter{tx}})
	})
}

func (w seedWriter) EnsureSystemRole(r biz.Role) (string, error) {
	row := role{ID: r.ID, Name: r.Name, IsSystem: r.IsSystem}
	result := w.tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "workspace_id"}, {Name: "name"}},
		DoNothing: true,
	}).Create(&row)
	if result.Error != nil || result.RowsAffected == 1 {
		return row.ID, result.Error
	}
	var existing role
	err := installationRoles(w.tx).Where("name = ? AND is_system", r.Name).Take(&existing).Error
	return existing.ID, err
}

func (w roleWriter) ReplaceGrants(id string, permissions []string) error {
	if err := w.tx.Where("role_id = ?", id).Delete(&rolePermission{}).Error; err != nil {
		return err
	}
	return w.Grant(w.tx.Statement.Context, id, permissions)
}

func (w seedWriter) EnsureAdministrator(u biz.User, roleID string) error {
	row := user{ID: u.ID, Email: u.Email, Name: u.Name, PasswordDigest: u.PasswordDigest, EmailVerified: u.EmailVerified}
	result := w.tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).Create(&row)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		if err := linkLocal(w.tx, u.ID); err != nil {
			return err
		}
		if err := ensureIdentity(w.tx, u.ID, biz.AdministratorIdentity); err != nil {
			return err
		}
		return w.tx.Create(&userRole{UserID: u.ID, RoleID: roleID, IdentityType: biz.AdministratorIdentity}).Error
	}
	// A pre-registered address must never receive administrator privileges.
	// Only an enabled Administrator identity holding the role counts as one.
	administrators := w.tx.Model(&userRole{}).Select("user_id").
		Joins("JOIN user_identities USING (user_id, identity_type)").
		Where("role_id = ? AND identity_type = ? AND enabled", roleID, biz.AdministratorIdentity)
	var admin user
	result = w.tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
		Where("email = ? AND id IN (?)", u.Email, administrators).
		Limit(1).Find(&admin)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("seed email belongs to a non-administrator")
	}
	return w.tx.Model(&user{}).Where("id = ?", admin.ID).Update("email_verified", true).Error
}
