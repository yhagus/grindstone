package data

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// Initialized looks for the system role admin. Only a seed creates it, in the
// transaction that also creates the first administrator, and it cannot be
// deleted.
func (s *Store) Initialized(ctx context.Context) (bool, error) {
	var found int64
	err := installationRoles(s.db.WithContext(ctx).Model(&role{})).Where("name = ? AND is_system", biz.AdminRole).Count(&found).Error
	return found > 0, err
}

// WithAccountTransaction runs fn in a transaction covering the account, its
// single-use tokens and its mail.
func (s *Store) WithAccountTransaction(ctx context.Context, fn func(biz.AccountWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(accountWriter{outboxWriter{tx}, tokenWriter{tx}, tx})
	})
}

type accountWriter struct {
	outboxWriter
	tokenWriter
	tx *gorm.DB
}

func (w accountWriter) InsertUser(ctx context.Context, u biz.User, role string) error {
	tx := w.tx.WithContext(ctx)
	if err := insertUser(tx, u); err != nil {
		return err
	}
	if err := ensureIdentity(tx, u.ID, biz.StaffIdentity); err != nil {
		return err
	}
	result := tx.Exec("INSERT INTO user_roles(user_id,role_id,identity_type) SELECT ?,id,? FROM roles WHERE name = ? AND workspace_id IS NULL FOR SHARE", u.ID, biz.StaffIdentity, role)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("role %q is missing: run make db-seed", role)
	}
	return nil
}

func (w accountWriter) LockUserByEmail(ctx context.Context, email string) (biz.User, bool, error) {
	var row user
	result := w.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("email = ? AND NOT noninteractive", email).Limit(1).Find(&row)
	return row.entity(), result.RowsAffected == 1, result.Error
}

func (w accountWriter) LockUser(ctx context.Context, id string) (biz.User, bool, error) {
	var row user
	result := w.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND NOT noninteractive", id).Limit(1).Find(&row)
	return row.entity(), result.RowsAffected == 1, result.Error
}

func (w accountWriter) SetPasswordDigest(ctx context.Context, userID, digest string) error {
	return w.tx.WithContext(ctx).Model(&user{}).Where("id = ?", userID).
		Updates(map[string]any{"password_digest": digest, "updated_at": time.Now().UTC()}).Error
}

func (w accountWriter) RevokeSessions(ctx context.Context, userID, except string) ([]string, error) {
	if except == "" {
		return revokeAll(w.tx.WithContext(ctx), userID)
	}
	return revokeSessions(w.tx.WithContext(ctx), "user_id = ? AND id <> ?", userID, except)
}

func (w accountWriter) MarkEmailVerified(ctx context.Context, userID string) error {
	return w.tx.WithContext(ctx).Model(&user{}).Where("id = ?", userID).
		Updates(map[string]any{"email_verified": true, "updated_at": time.Now().UTC()}).Error
}

func (w accountWriter) Profile(ctx context.Context, userID string) (biz.Profile, error) {
	return (&Store{db: w.tx}).Profile(ctx, userID)
}
