package data

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type session struct {
	ID, UserID                       string
	UserAgent, IP                    *string
	CreatedAt, LastUsedAt, ExpiresAt time.Time
	RevokedAt                        *time.Time
	RefreshDigest                    []byte
	Provider                         string
	ActiveIdentity                   *biz.IdentityType
	IdentityGeneration               int
}

func sessionRow(s biz.Session) session {
	row := session{ID: s.ID, UserID: s.UserID, UserAgent: s.UserAgent, IP: s.IP,
		CreatedAt: s.CreatedAt, LastUsedAt: s.LastUsedAt, ExpiresAt: s.ExpiresAt,
		RevokedAt: s.RevokedAt, RefreshDigest: s.RefreshDigest,
		Provider: s.Provider, IdentityGeneration: s.IdentityGeneration}
	if s.ActiveIdentity != "" {
		row.ActiveIdentity = &s.ActiveIdentity
	}
	return row
}

func (row session) entity() biz.Session {
	s := biz.Session{ID: row.ID, UserID: row.UserID, UserAgent: row.UserAgent, IP: row.IP,
		CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt, ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt, RefreshDigest: row.RefreshDigest,
		Provider: row.Provider, IdentityGeneration: row.IdentityGeneration}
	if row.ActiveIdentity != nil {
		s.ActiveIdentity = *row.ActiveIdentity
	}
	return s
}

func (row user) entity() biz.User {
	return biz.User{ID: row.ID, Name: row.Name, Email: row.Email, EmailVerified: row.EmailVerified,
		PasswordDigest: row.PasswordDigest, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func (s *Store) Credentials(ctx context.Context, email string) (biz.User, error) {
	var u user
	err := s.db.WithContext(ctx).Table("users").Where("email = ? AND NOT noninteractive", email).Limit(1).Find(&u).Error
	return u.entity(), err
}

func (s *Store) Profile(ctx context.Context, id string) (biz.Profile, error) {
	db := s.db.WithContext(ctx)
	var u user
	if err := db.Omit("password_digest").Where("id = ? AND NOT noninteractive", id).Take(&u).Error; err != nil {
		return biz.Profile{}, userError(err)
	}
	profiles, err := loadProfiles(db, []user{u})
	if err != nil {
		return biz.Profile{}, err
	}
	return profiles[0], nil
}

// Recheck credentials after Argon2id, serializing insertion with password changes and deletion.
func (s *Store) CreateSession(ctx context.Context, session biz.Session, expected biz.User) (bool, error) {
	var created bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current user
		result := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", session.UserID).Limit(1).Find(&current)
		if result.Error != nil {
			return result.Error
		}
		// Verifying the email meanwhile cannot invalidate the checked credentials.
		unverified := expected.EmailVerified && !current.EmailVerified
		if result.RowsAffected == 0 || current.PasswordDigest != expected.PasswordDigest || current.Email != expected.Email || unverified {
			return nil
		}
		row := sessionRow(session)
		created = true
		return tx.Create(&row).Error
	})
	return created, err
}

func (s *Store) ActiveSession(ctx context.Context, userID, sid string) (biz.Session, bool, error) {
	var row session
	result := s.db.WithContext(ctx).Omit("refresh_digest").Where("id = ? AND user_id = ? AND revoked_at IS NULL AND expires_at > CURRENT_TIMESTAMP(6)", sid, userID).Limit(1).Find(&row)
	return row.entity(), result.RowsAffected == 1, result.Error
}

func (s *Store) ChangeIdentity(ctx context.Context, userID, sid string, change func(*biz.Session, []biz.IdentityType) error) (bool, error) {
	var found bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row session
		// The lock orders this change with refreshes, revocations and other
		// changes of the session, so each sees what the one before it committed.
		result := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Omit("refresh_digest").
			Where("id = ? AND user_id = ? AND revoked_at IS NULL AND expires_at > CURRENT_TIMESTAMP(6)", sid, userID).Limit(1).Find(&row)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		found = true
		recordOf(tx).noteSessions(row.ID)
		available, err := availableIdentities(tx, row.UserID, row.Provider)
		if err != nil {
			return err
		}
		updated := row.entity()
		if err := change(&updated, available); err != nil {
			return err
		}
		return tx.Model(&row).Select("ActiveIdentity", "IdentityGeneration").Updates(sessionRow(updated)).Error
	})
	return found, err
}

func (s *Store) RevokeSession(ctx context.Context, userID, sid string) (bool, error) {
	var ids []string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		ids, err = revokeSessions(tx, "id = ? AND user_id = ?", sid, userID)
		return err
	})
	return len(ids) == 1, err
}

func (s *Store) RotateRefresh(ctx context.Context, digest []byte, rotate func(*biz.Session, []biz.IdentityType) error) (string, error) {
	var revoked string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row session
		// Under READ COMMITTED a duplicate waits for the winner, then sees
		// its committed history in the next statement. Commit reuse revocation
		// before reporting the authentication failure.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("refresh_digest = ?", digest).Limit(1).Find(&row).Error; err != nil {
			return err
		}
		if row.ID == "" {
			ids, err := revokeSessions(tx, "id IN (SELECT session_id FROM spent_refresh_tokens WHERE digest = ?)", digest)
			if len(ids) > 0 {
				revoked = ids[0]
			}
			return err
		}
		recordOf(tx).noteSessions(row.ID)
		available, err := availableIdentities(tx, row.UserID, row.Provider)
		if err != nil {
			return err
		}
		updated := row.entity()
		if err := rotate(&updated, available); err != nil {
			return err
		}
		if err := tx.Exec("INSERT INTO spent_refresh_tokens(session_id,digest) VALUES (?,?)", row.ID, digest).Error; err != nil {
			return err
		}
		return tx.Model(&row).Select("RefreshDigest", "LastUsedAt", "ExpiresAt", "RevokedAt", "ActiveIdentity", "IdentityGeneration").Updates(sessionRow(updated)).Error
	})
	return revoked, err
}

func (s *Store) Sessions(ctx context.Context, userID string) ([]biz.Session, error) {
	var rows []session
	err := s.db.WithContext(ctx).Omit("refresh_digest").Where("user_id = ? AND revoked_at IS NULL AND expires_at > CURRENT_TIMESTAMP(6)", userID).Order("created_at DESC, id DESC").Find(&rows).Error
	sessions := make([]biz.Session, len(rows))
	for i, row := range rows {
		sessions[i] = row.entity()
	}
	return sessions, err
}

func (s *Store) AllSessions(ctx context.Context, offset, limit int) ([]biz.UserSession, int64, error) {
	live := s.db.WithContext(ctx).Model(&session{}).Joins("JOIN users ON users.id = sessions.user_id").
		Where("revoked_at IS NULL AND expires_at > CURRENT_TIMESTAMP(6)")
	var count int64
	if err := live.Session(&gorm.Session{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []struct {
		Session  session `gorm:"embedded"`
		UserName string
		Email    string
	}
	err := live.Session(&gorm.Session{}).
		Select("sessions.id, user_id, user_agent, ip, sessions.created_at, last_used_at, expires_at, provider, active_identity, users.name AS user_name, email").
		Order("sessions.created_at DESC, sessions.id DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	sessions := make([]biz.UserSession, len(rows))
	for i, row := range rows {
		sessions[i] = biz.UserSession{Session: row.Session.entity(), UserName: row.UserName, UserEmail: row.Email}
	}
	return sessions, count, err
}

func (s *Store) RevokeOtherSessions(ctx context.Context, userID, except string) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		ids, err = revokeSessions(tx, "user_id = ? AND id <> ?", userID, except)
		return err
	})
	return ids, err
}

// revokeSessions revokes the live sessions matching where and returns their
// IDs. Call it inside a transaction: the rows stay locked until it ends.
func revokeSessions(tx *gorm.DB, where string, args ...any) ([]string, error) {
	ids, err := lockSessions(tx, where, args...)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	recordOf(tx).noteSessions(ids...)
	if err := tx.Where("session_id IN ?", ids).Delete(&pushSubscription{}).Error; err != nil {
		return nil, err
	}
	err = tx.Model(&session{}).Where("id IN ?", ids).
		Updates(map[string]any{"revoked_at": gorm.Expr("CURRENT_TIMESTAMP(6)"), "refresh_digest": nil}).Error
	return ids, err
}

// lockSessions locks the unrevoked sessions matching where until tx ends and
// returns their IDs. The common order keeps two transactions that lock
// sessions of the same user from waiting for each other.
func lockSessions(tx *gorm.DB, where string, args ...any) ([]string, error) {
	var ids []string
	err := tx.Model(&session{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(where, args...).Where("revoked_at IS NULL").Order("id").Pluck("id", &ids).Error
	return ids, err
}
