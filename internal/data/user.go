package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

func (s *Store) ListUsers(ctx context.Context, filter biz.UserFilter, offset, limit int) ([]biz.Profile, int64, error) {
	db := s.db.WithContext(ctx).Model(&user{}).Where("NOT noninteractive")
	if filter.Search != "" {
		db = db.Where("(POSITION(LOWER(?) IN LOWER(email)) > 0 OR POSITION(LOWER(?) IN LOWER(name)) > 0)", filter.Search, filter.Search)
	}
	if filter.Identity != "" {
		db = db.Where("EXISTS (SELECT FROM user_identities WHERE user_id = users.id AND identity_type = ?)", filter.Identity)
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
	if err := installationAssignments(db.Table("user_roles")).Select("user_id, identity_type, roles.id, roles.name").Joins("JOIN roles ON roles.id=user_roles.role_id").Where("user_id IN ?", ids).Order("roles.name").Find(&roles).Error; err != nil {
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
	if err := installationAssignments(db.Table("user_roles")).Distinct("user_id", "identity_type", "permission").Joins("JOIN role_permissions USING (role_id)").Where("user_id IN ?", ids).Order("permission").Find(&grants).Error; err != nil {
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
		if err := lockSettings(tx, "SHARE"); err != nil {
			return err
		}
		if err := insertUser(tx, u); err != nil {
			return err
		}
		if err := replaceRoles(tx, u.ID, roles); err != nil {
			return err
		}
		var err error
		profile, err = (&Store{db: tx}).Profile(ctx, u.ID)
		return err
	})
	return profile, err
}

func revokeAll(tx *gorm.DB, id string) ([]string, error) {
	return revokeSessions(tx, "user_id = ?", id)
}

func (s *Store) UpdateUser(ctx context.Context, id string, p biz.UserPatch, rule biz.VerificationRule) (biz.Profile, []string, error) {
	var profile biz.Profile
	var revoked []string
	update := func(tx *gorm.DB) error {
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
		result := tx.Model(&user{}).Where("id = ? AND NOT noninteractive", id).Updates(changes)
		if result.Error != nil {
			return userError(result.Error)
		}
		if result.RowsAffected == 0 {
			return biz.NotFound
		}
		if p.Name != nil {
			// Lists show the names of assignees and creators.
			if err := noteWorkspacesOf(tx, id); err != nil {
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
		if p.RoleIDs != nil {
			if err := replaceRoles(tx, id, *p.RoleIDs); err != nil {
				return err
			}
		}
		profile, err = (&Store{db: tx}).Profile(ctx, id)
		return err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Other fields cannot end an administration and need no shared lock.
		if p.RoleIDs == nil && (p.EmailVerified == nil || *p.EmailVerified) {
			return update(tx)
		}
		return keepAdministrator(tx, rule, biz.LastAdministrator, func() error { return update(tx) })
	})
	return profile, revoked, err
}

func (s *Store) DeleteUser(ctx context.Context, id string, rule biz.VerificationRule, follow func(context.Context, biz.ReferenceKeeper, string) error) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return keepAdministrator(tx, rule, biz.LastAdministrator, func() error {
			if err := lockUser(tx, id); err != nil {
				return err
			}
			if err := protectOwner(tx, id); err != nil {
				return err
			}
			var err error
			ids, err = revokeAll(tx, id)
			if err != nil {
				return err
			}
			workspaceIDs, err := lockReviewsOf(tx, id)
			if err != nil {
				return err
			}
			// Their time stays without them.
			if err := pauseTimers(tx, "entry.user_id = @user", map[string]any{"user": id}); err != nil {
				return err
			}
			if err := tx.Where("id = ?", id).Delete(&user{}).Error; err != nil {
				return err
			}
			for _, workspaceID := range workspaceIDs {
				if err := follow(ctx, workspaceWriter{tx}, workspaceID); err != nil {
					return err
				}
			}
			return nil
		})
	})
	return ids, err
}

// lockReviewsOf locks the workspaces that have the user as a member, or their name in an approval request,
// and returns their IDs. It says that they change with the user, whom the database takes out of work
// items and roles by itself, without a statement that tells so. Whoever changes requests holds the workspace and can want several of them,
// while the database takes the name out of them in an order of its own. Call it with the user locked, so
// that no workspace comes in addition.
func lockReviewsOf(tx *gorm.DB, userID string) ([]string, error) {
	var ids []string
	err := tx.Raw(`SELECT id FROM workspaces WHERE id IN (
			SELECT workspace_id FROM workspace_memberships WHERE user_id = @user
			UNION SELECT workspace_id FROM approval_requests WHERE requester_id = @user
			UNION SELECT request.workspace_id FROM approval_requests AS request JOIN approval_submissions AS submission ON submission.request_id = request.id WHERE submission.submitted_by = @user
		) ORDER BY id FOR UPDATE`, map[string]any{"user": userID}).Scan(&ids).Error
	recordOf(tx).noteWide(ids...)
	return ids, err
}

// noteWorkspacesOf says that the workspaces of the user change with them.
func noteWorkspacesOf(tx *gorm.DB, userID string) error {
	var ids []string
	err := tx.Model(&workspaceMembership{}).Where("user_id = ?", userID).Pluck("workspace_id", &ids).Error
	recordOf(tx).noteWide(ids...)
	return err
}

// lockUser locks the user row until tx ends. It returns biz.NotFound when
// there is none.
func lockUser(tx *gorm.DB, id string) error {
	var row user
	return userError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ? AND NOT noninteractive", id).Take(&row).Error)
}

func (s *Store) SetIdentity(ctx context.Context, userID string, kind biz.IdentityType, enabled bool, rule biz.VerificationRule) (biz.Profile, error) {
	var profile biz.Profile
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		set := func() error { return setIdentity(tx, userID, kind, enabled) }
		var err error
		if enabled || kind != biz.AdministratorIdentity {
			err = set()
		} else {
			err = keepAdministrator(tx, rule, biz.LastAdministrator, set)
		}
		if err != nil {
			return err
		}
		profile, err = (&Store{db: tx}).Profile(ctx, userID)
		return err
	})
	return profile, err
}
