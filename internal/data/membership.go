package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workspaceInvitation struct {
	ID, WorkspaceID, Email               string
	InviteeID, CreatedBy, AcceptedUserID *string
	CreatedAt, ExpiresAt                 time.Time
	AcceptedAt, RevokedAt                *time.Time
}

func (row workspaceInvitation) entity() biz.WorkspaceInvitation {
	i := biz.WorkspaceInvitation{ID: row.ID, WorkspaceID: row.WorkspaceID, Email: row.Email,
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, AcceptedAt: row.AcceptedAt, RevokedAt: row.RevokedAt}
	if row.InviteeID != nil {
		i.InviteeID = *row.InviteeID
	}
	if row.CreatedBy != nil {
		i.CreatedBy = *row.CreatedBy
	}
	return i
}

// receivedInvitations selects the invitations, whatever their status, that are
// meant for the user: those bound to them or accepted by them, and those for
// their address that nobody is bound to. The address counts once it is
// verified, or when the account came from a private invitation to the
// installation for that same address.
func receivedInvitations(db *gorm.DB, userID string) *gorm.DB {
	return db.Model(&workspaceInvitation{}).Where(`(COALESCE(workspace_invitations.invitee_id, workspace_invitations.accepted_user_id) = @user
		OR COALESCE(workspace_invitations.invitee_id, workspace_invitations.accepted_user_id) IS NULL
			AND workspace_invitations.email = (SELECT email FROM users WHERE id = @user
				AND (email_verified OR EXISTS (SELECT FROM invitations
					WHERE invitations.accepted_user_id = users.id AND invitations.email = users.email))))`,
		map[string]any{"user": userID})
}

// openInvitations limits a query on workspace_invitations to those that can
// still be accepted at now.
func openInvitations(db *gorm.DB, now time.Time) *gorm.DB {
	return db.Where("workspace_invitations.accepted_at IS NULL AND workspace_invitations.revoked_at IS NULL AND workspace_invitations.expires_at > ?", now)
}

func (s *Store) Members(ctx context.Context, workspaceID string, offset, limit int) ([]biz.Member, int64, error) {
	db := s.db.WithContext(ctx)
	var count int64
	if err := db.Model(&workspaceMembership{}).Where("workspace_id = ?", workspaceID).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var members []biz.Member
	err := db.Table("workspace_memberships").
		Select("workspace_memberships.id, users.id AS user_id, users.name, users.email, users.id = workspaces.owner_id AS is_owner, workspace_memberships.created_at AS joined_at").
		Joins("JOIN users ON users.id = workspace_memberships.user_id").
		Joins("JOIN workspaces ON workspaces.id = workspace_memberships.workspace_id").
		Where("workspace_memberships.workspace_id = ?", workspaceID).
		Order("users.name, workspace_memberships.id").Limit(limit).Offset(offset).Find(&members).Error
	return members, count, err
}

func (s *Store) WorkspaceInvitations(ctx context.Context, workspaceID string, offset, limit int) ([]biz.WorkspaceInvitation, int64, error) {
	db := s.db.WithContext(ctx).Model(&workspaceInvitation{}).Where("workspace_id = ?", workspaceID).Session(&gorm.Session{})
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []workspaceInvitation
	// IDs are UUIDv7, so they sort in the order of creation.
	if err := db.Order("id DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	invitations := make([]biz.WorkspaceInvitation, len(rows))
	for i, row := range rows {
		invitations[i] = row.entity()
	}
	return invitations, count, nil
}

func (s *Store) ReceivedInvitations(ctx context.Context, userID string, offset, limit int) ([]biz.ReceivedInvitation, int64, error) {
	open := openInvitations(receivedInvitations(s.db.WithContext(ctx), userID), time.Now().UTC()).Session(&gorm.Session{})
	var count int64
	if err := open.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var invitations []biz.ReceivedInvitation
	err := open.Select("workspace_invitations.*, workspaces.name AS workspace_name").
		Joins("JOIN workspaces ON workspaces.id = workspace_invitations.workspace_id").
		Order("workspace_invitations.id DESC").Limit(limit).Offset(offset).Find(&invitations).Error
	return invitations, count, err
}

// WithMembershipTransaction runs fn in a transaction covering the members of a
// workspace and the invitations into it.
func (s *Store) WithMembershipTransaction(ctx context.Context, fn func(biz.MembershipWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) LockUsers(ctx context.Context, ids ...string) error {
	var rows []user
	// In the order in which moveAssignments locks several users.
	return w.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "KEY SHARE"}).Select("id").Where("id IN ?", ids).Order("id").Find(&rows).Error
}

func (w workspaceWriter) LockInvitee(ctx context.Context, issuerID, email string) (string, error) {
	var rows []user
	// In the order in which moveAssignments locks several users.
	err := w.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "KEY SHARE"}).Select("id", "email").
		Where("id = ? OR email = ?", issuerID, email).Order("id").Find(&rows).Error
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.Email == email {
			return row.ID, nil
		}
	}
	return "", nil
}

func (w workspaceWriter) LockReceivedInvitation(ctx context.Context, id, userID string) (biz.WorkspaceInvitation, error) {
	tx := w.tx.WithContext(ctx)
	var locked workspace
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
		Where("id = (SELECT workspace_id FROM workspace_invitations WHERE id = ?)", id).Limit(1).Find(&locked).Error
	if err != nil {
		return biz.WorkspaceInvitation{}, err
	}
	// A query of its own sees the invitation as the lock leaves it.
	var row workspaceInvitation
	err = receivedInvitations(tx, userID).Where("workspace_invitations.id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.WorkspaceInvitation{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) IsMember(ctx context.Context, workspaceID, userID string) (bool, error) {
	var found int64
	err := w.tx.WithContext(ctx).Model(&workspaceMembership{}).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Count(&found).Error
	return found > 0, err
}

func (w workspaceWriter) AddMember(ctx context.Context, membershipID, workspaceID, userID string) error {
	return w.tx.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "workspace_id"}, {Name: "user_id"}}, DoNothing: true}).
		Create(&workspaceMembership{ID: membershipID, WorkspaceID: workspaceID, UserID: userID}).Error
}

func (w workspaceWriter) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	tx := w.tx.WithContext(ctx)
	removed := tx.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Delete(&workspaceMembership{})
	if removed.Error != nil {
		return removed.Error
	}
	if removed.RowsAffected == 0 {
		return biz.NotFound
	}
	// Also those for an address the user has not verified yet.
	return revokeWorkspaceInvitations(tx, workspaceID,
		"(invitee_id = ? OR invitee_id IS NULL AND email = (SELECT email FROM users WHERE id = ?))", userID, userID).Error
}

func (w workspaceWriter) AddWorkspaceInvitation(ctx context.Context, i biz.WorkspaceInvitation) (int64, error) {
	tx := w.tx.WithContext(ctx)
	revoked := revokeWorkspaceInvitations(tx, i.WorkspaceID, "email = ?", i.Email)
	if revoked.Error != nil {
		return 0, revoked.Error
	}
	row := workspaceInvitation{ID: i.ID, WorkspaceID: i.WorkspaceID, Email: i.Email, CreatedBy: &i.CreatedBy, CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt}
	if i.InviteeID != "" {
		row.InviteeID = &i.InviteeID
	}
	return revoked.RowsAffected, tx.Create(&row).Error
}

func (w workspaceWriter) RevokeWorkspaceInvitation(ctx context.Context, workspaceID, id string) error {
	revoked := revokeWorkspaceInvitations(w.tx.WithContext(ctx), workspaceID, "id = ?", id)
	if revoked.Error == nil && revoked.RowsAffected == 0 {
		return biz.NotFound
	}
	return revoked.Error
}

// revokeWorkspaceInvitations revokes the open invitations into the workspace
// that match the condition. Call it with the workspace locked.
func revokeWorkspaceInvitations(tx *gorm.DB, workspaceID, condition string, args ...any) *gorm.DB {
	now := time.Now().UTC()
	return openInvitations(tx.Model(&workspaceInvitation{}), now).
		Where("workspace_id = ?", workspaceID).Where(condition, args...).Update("revoked_at", now)
}

func (w workspaceWriter) MarkWorkspaceInvitationAccepted(ctx context.Context, id, userID string) error {
	return w.tx.WithContext(ctx).Model(&workspaceInvitation{}).Where("id = ?", id).
		Updates(map[string]any{"accepted_at": time.Now().UTC(), "accepted_user_id": userID}).Error
}
