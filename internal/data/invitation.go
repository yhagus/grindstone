package data

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type invitation struct {
	ID, Email             string
	Digest                []byte
	CreatedBy             *string
	CreatedAt, ExpiresAt  time.Time
	AcceptedAt, RevokedAt *time.Time
	AcceptedUserID        *string
}

func (row invitation) entity() biz.Invitation {
	i := biz.Invitation{ID: row.ID, Email: row.Email, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
		AcceptedAt: row.AcceptedAt, RevokedAt: row.RevokedAt}
	if row.CreatedBy != nil {
		i.CreatedBy = *row.CreatedBy
	}
	return i
}

func (s *Store) Invitations(ctx context.Context, offset, limit int) ([]biz.Invitation, int64, error) {
	db := s.db.WithContext(ctx).Model(&invitation{})
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []invitation
	// IDs are UUIDv7, so they sort in the order of creation.
	if err := db.Omit("digest").Order("id DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	invitations := make([]biz.Invitation, len(rows))
	for i, row := range rows {
		invitations[i] = row.entity()
	}
	return invitations, count, nil
}

func (s *Store) AddInvitation(ctx context.Context, i biz.Invitation, digest []byte) (int64, error) {
	var replaced int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The invitation refers to its issuer. Deleting the issuer locks them
		// before their invitations, so this lock has to come first here too.
		var issuer user
		found := tx.Clauses(clause.Locking{Strength: "KEY SHARE"}).Select("id").Where("id = ?", i.CreatedBy).Limit(1).Find(&issuer)
		if found.Error != nil {
			return found.Error
		}
		if found.RowsAffected == 0 {
			return biz.Unauthenticated
		}
		// No row represents an address that has no invitation yet, so this lock
		// keeps two Administrators from inviting it at once.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended('invitation:' || ?, 0))", i.Email).Error; err != nil {
			return err
		}
		// Waits for an acceptance in progress, whose account the next query sees.
		revoked := revokeOpen(tx, "email = ?", i.Email)
		if revoked.Error != nil {
			return revoked.Error
		}
		replaced = revoked.RowsAffected
		var accounts int64
		if err := tx.Model(&user{}).Where("email = ?", i.Email).Count(&accounts).Error; err != nil {
			return err
		}
		if accounts > 0 {
			return biz.EmailTaken
		}
		return tx.Create(&invitation{ID: i.ID, Email: i.Email, Digest: digest, CreatedBy: &i.CreatedBy, CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt}).Error
	})
	return replaced, err
}

func (s *Store) RevokeInvitation(ctx context.Context, id string) error {
	revoked := revokeOpen(s.db.WithContext(ctx), "id = ?", id)
	if revoked.Error == nil && revoked.RowsAffected == 0 {
		return biz.NotFound
	}
	return revoked.Error
}

// revokeOpen revokes the open invitations that match the condition.
func revokeOpen(db *gorm.DB, condition string, arg any) *gorm.DB {
	now := time.Now().UTC()
	return db.Model(&invitation{}).Where(condition, arg).
		Where("accepted_at IS NULL AND revoked_at IS NULL AND expires_at > ?", now).Update("revoked_at", now)
}

// JoinedByInvitation reports whether the account was created by accepting an
// invitation.
func (s *Store) JoinedByInvitation(ctx context.Context, userID string) (bool, error) {
	var found int64
	err := s.db.WithContext(ctx).Model(&invitation{}).Where("accepted_user_id = ?", userID).Count(&found).Error
	return found > 0, err
}

// WithInvitationTransaction runs fn in a transaction covering the invitation
// and the account it creates.
func (s *Store) WithInvitationTransaction(ctx context.Context, fn func(biz.InvitationWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(invitationWriter{accountWriter{outboxWriter{tx}, tokenWriter{tx}, tx}})
	})
}

// invitationWriter creates accounts as a registration does.
type invitationWriter struct{ accountWriter }

func (w invitationWriter) LockInvitation(ctx context.Context, digest []byte) (biz.Invitation, bool, error) {
	var row invitation
	result := w.accountWriter.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("digest = ?", digest).Limit(1).Find(&row)
	return row.entity(), result.RowsAffected == 1, result.Error
}

func (w invitationWriter) MarkAccepted(ctx context.Context, id, userID string) error {
	return w.accountWriter.tx.WithContext(ctx).Model(&invitation{}).Where("id = ?", id).
		Updates(map[string]any{"accepted_at": time.Now().UTC(), "accepted_user_id": userID}).Error
}
