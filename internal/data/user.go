package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

func (s *Store) ListUsers(ctx context.Context, search string, offset, limit int) ([]biz.Profile, int64, error) {
	db := s.db.WithContext(ctx).Model(&user{})
	if search != "" {
		db = db.Where("POSITION(LOWER(?) IN LOWER(email)) > 0 OR POSITION(LOWER(?) IN LOWER(name)) > 0", search, search)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var users []user
	if err := db.Omit("password_digest").Order("email").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	profiles, err := loadProfiles(s.db.WithContext(ctx), users)
	return profiles, count, err
}

func loadProfiles(db *gorm.DB, users []user) ([]biz.Profile, error) {
	profiles := make([]biz.Profile, len(users))
	if len(users) == 0 {
		return profiles, nil
	}
	ids := make([]string, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	var held []userIdentity
	if err := db.Where("user_id IN ?", ids).Order("identity_type").Find(&held).Error; err != nil {
		return nil, err
	}
	identities := make(map[string][]biz.UserIdentity, len(users))
	for _, row := range held {
		identities[row.UserID] = append(identities[row.UserID], biz.UserIdentity{Type: row.IdentityType, Enabled: row.Enabled})
	}
	// identity finds the one an assignment belongs to, which its foreign key
	// guarantees unless the identity was removed or added since the first query.
	identity := func(userID string, kind biz.IdentityType) *biz.UserIdentity {
		for i := range identities[userID] {
			if identities[userID][i].Type == kind {
				return &identities[userID][i]
			}
		}
		return &biz.UserIdentity{}
	}
	var roles []struct {
		UserID, ID, Name string
		IdentityType     biz.IdentityType
	}
	if err := db.Table("user_roles").Select("user_id, identity_type, roles.id, roles.name").Joins("JOIN roles ON roles.id=user_roles.role_id").Where("user_id IN ?", ids).Order("roles.name").Find(&roles).Error; err != nil {
		return nil, err
	}
	for _, r := range roles {
		held := identity(r.UserID, r.IdentityType)
		held.Roles = append(held.Roles, biz.Role{ID: r.ID, Name: r.Name})
	}
	var grants []struct {
		UserID, Permission string
		IdentityType       biz.IdentityType
	}
	if err := db.Table("user_roles").Distinct("user_id", "identity_type", "permission").Joins("JOIN role_permissions USING (role_id)").Where("user_id IN ?", ids).Order("permission").Find(&grants).Error; err != nil {
		return nil, err
	}
	for _, g := range grants {
		held := identity(g.UserID, g.IdentityType)
		held.Permissions = append(held.Permissions, g.Permission)
	}
	for i, u := range users {
		profiles[i] = biz.NewProfile(u.entity(), identities[u.ID])
	}
	return profiles, nil
}

func userError(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.EmailTaken
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.NotFound
	}
	return err
}

func (s *Store) CreateUser(ctx context.Context, u biz.User, roles []string) (biz.Profile, error) {
	var profile biz.Profile
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := insertUser(tx, u); err != nil {
			return err
		}
		if err := replaceRoles(tx, u.ID, roles); err != nil {
			return err
		}
		var err error
		profile, err = (&Store{tx}).Profile(ctx, u.ID)
		return err
	})
	return profile, err
}

func revokeAll(tx *gorm.DB, id string) ([]string, error) {
	return revokeSessions(tx, "user_id = ?", id)
}

func (s *Store) UpdateUser(ctx context.Context, id string, p biz.UserPatch) (biz.Profile, []string, error) {
	var profile biz.Profile
	var revoked []string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		changes := map[string]any{"updated_at": time.Now().UTC()}
		if p.Email != nil {
			changes["email"] = *p.Email
		}
		if p.Name != nil {
			changes["name"] = *p.Name
		}
		if p.EmailVerified != nil {
			changes["email_verified"] = *p.EmailVerified
		}
		if p.PasswordDigest != "" {
			changes["password_digest"] = p.PasswordDigest
		}
		result := tx.Model(&user{}).Where("id = ?", id).Updates(changes)
		if result.Error != nil {
			return userError(result.Error)
		}
		if result.RowsAffected == 0 {
			return biz.NotFound
		}
		if p.RoleIDs != nil {
			if err := replaceRoles(tx, id, *p.RoleIDs); err != nil {
				return err
			}
		}
		var err error
		if p.PasswordDigest != "" {
			revoked, err = revokeAll(tx, id)
			if err != nil {
				return err
			}
		}
		profile, err = (&Store{tx}).Profile(ctx, id)
		return err
	})
	return profile, revoked, err
}

func (s *Store) DeleteUser(ctx context.Context, id string) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row user
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ?", id).Take(&row).Error; err != nil {
			return userError(err)
		}
		var err error
		ids, err = revokeAll(tx, id)
		if err != nil {
			return err
		}
		return tx.Delete(&row).Error
	})
	return ids, err
}
