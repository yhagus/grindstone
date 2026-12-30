package data

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type personalToken struct {
	ID, WorkspaceID, UserID, Name, Actions string
	Digest                                 []byte
	CreatedAt, ExpiresAt                   time.Time
	LastUsedAt, RevokedAt                  *time.Time
}

func (t personalToken) credential() biz.APICredential {
	return biz.APICredential{ID: t.ID, WorkspaceID: t.WorkspaceID, UserID: t.UserID, Name: t.Name, Actions: strings.Split(t.Actions, ","), CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt, LastUsedAt: t.LastUsedAt, RevokedAt: t.RevokedAt}
}

func (s *Store) WithPersonalTokenTransaction(ctx context.Context, fn func(biz.PersonalTokenWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) InsertPersonalToken(ctx context.Context, t biz.APICredential, digest []byte) error {
	return w.tx.WithContext(ctx).Create(&personalToken{ID: t.ID, WorkspaceID: t.WorkspaceID, UserID: t.UserID, Name: t.Name, Actions: strings.Join(t.Actions, ","), CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt, Digest: digest}).Error
}

func (s *Store) UsePersonalToken(ctx context.Context, digest []byte, serviceAccount bool) (biz.APICredential, error) {
	var row personalToken
	// Use the same clock as issuance, validation and audit even when PostgreSQL runs remotely.
	now := time.Now().UTC()
	result := s.db.WithContext(ctx).Raw(`UPDATE personal_tokens t SET last_used_at = GREATEST(t.last_used_at, ?::timestamptz)
    FROM user_identities i JOIN users u ON u.id = i.user_id WHERE u.noninteractive = ? AND t.user_id = i.user_id AND i.identity_type = 'staff' AND i.enabled
      AND t.digest = ? AND t.revoked_at IS NULL AND t.expires_at > ?
    RETURNING t.id, t.workspace_id, t.user_id, t.actions, t.expires_at`, now, serviceAccount, digest, now).Scan(&row)
	if result.Error != nil {
		return biz.APICredential{}, result.Error
	}
	if result.RowsAffected == 0 {
		return biz.APICredential{}, biz.Unauthenticated
	}
	return row.credential(), nil
}

func (s *Store) RevokePersonalToken(ctx context.Context, workspaceID, userID, id string) error {
	result := s.db.WithContext(ctx).Model(&personalToken{}).Where("workspace_id=? AND user_id=? AND id=? AND revoked_at IS NULL", workspaceID, userID, id).Update("revoked_at", time.Now().UTC())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return biz.NotFound
	}
	return nil
}

func (s *Store) PersonalTokens(ctx context.Context, workspaceID, userID string, offset, limit int) ([]biz.APICredential, int64, error) {
	return s.credentialPage(ctx, biz.Actor{UserID: userID, Identity: biz.StaffIdentity}, workspaceID, biz.PersonalTokenTarget, offset, limit)
}

func (s *Store) ServiceAccounts(ctx context.Context, actor biz.Actor, workspaceID string, offset, limit int) ([]biz.APICredential, int64, error) {
	return s.credentialPage(ctx, actor, workspaceID, biz.ServiceAccountTarget, offset, limit)
}

func (s *Store) credentialPage(ctx context.Context, actor biz.Actor, workspaceID, target string, offset, limit int) (page []biz.APICredential, total int64, err error) {
	err = s.WithAccessSnapshot(ctx, func(tx *gorm.DB, r *Store) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		q := tx.Model(&personalToken{}).Where("workspace_id=?", workspace.ID)
		if target == biz.ServiceAccountTarget {
			if err := biz.RequireActions(ctx, r, actor, workspace.ID, biz.Resource{ID: workspace.ID, ScopeID: workspace.ID}, biz.Action{Permission: biz.InviteMembers}); err != nil {
				return err
			}
			q = q.Where("user_id IN (SELECT id FROM users WHERE noninteractive)")
		} else {
			q = q.Where("user_id=?", actor.UserID)
		}
		page, total, err = r.credentials(ctx, q, target, offset, limit)
		return err
	})
	return page, total, err
}

func (s *Store) credentials(ctx context.Context, q *gorm.DB, target string, offset, limit int) ([]biz.APICredential, int64, error) {
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []personalToken
	if err := q.Omit("digest").Order("id DESC").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	tokens := make([]biz.APICredential, len(rows))
	ids := make([]string, len(rows))
	for i, row := range rows {
		tokens[i] = row.credential()
		ids[i] = row.ID
	}
	activity, err := s.CredentialActivity(ctx, target, ids)
	if err != nil {
		return nil, 0, err
	}
	for i, id := range ids {
		tokens[i].Activity = activity[id]
	}
	return tokens, count, nil
}

// CredentialActivity reads only safe metadata for a page of already authorized
// credential IDs. Each lookup can stop at five entries in the audit target index.
func (s *Store) CredentialActivity(ctx context.Context, targetType string, ids []string) (map[string][]biz.CredentialActivity, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var events []struct {
		TargetID, Operation, Outcome string
		OccurredAt                   time.Time
	}
	err := s.db.WithContext(ctx).Raw(`SELECT t.id AS target_id, e.* FROM unnest(?::text[]) AS t(id)
    CROSS JOIN LATERAL (
      SELECT id, occurred_at, details->>'operation' AS operation, outcome FROM audit_events
      WHERE target_type = ? AND target_id = t.id AND action = ?
      ORDER BY occurred_at DESC, id DESC LIMIT 5
    ) e ORDER BY e.occurred_at DESC, e.id DESC`, anyOf(ids), targetType, targetType+".use").Scan(&events).Error
	if err != nil {
		return nil, err
	}
	activity := make(map[string][]biz.CredentialActivity, len(ids))
	for _, event := range events {
		activity[event.TargetID] = append(activity[event.TargetID], biz.CredentialActivity{OccurredAt: event.OccurredAt, Operation: event.Operation, Outcome: event.Outcome})
	}
	return activity, nil
}

// Keep a reserved, non-deliverable address for member views. No sign-in provider,
// password or installation roles are attached to this principal.
func (w workspaceWriter) InsertServiceAccount(ctx context.Context, t biz.APICredential, digest []byte) error {
	tx := w.tx.WithContext(ctx)
	if err := tx.Exec("INSERT INTO users(id,name,email,password_digest,noninteractive) VALUES (?,?,?,'',true)", t.ID, t.Name, t.ID+"@service.invalid").Error; err != nil {
		return err
	}
	if err := ensureIdentity(tx, t.ID, biz.StaffIdentity); err != nil {
		return err
	}
	if _, err := w.AddMember(ctx, t.ID, t.WorkspaceID, t.ID); err != nil {
		return err
	}
	return w.InsertPersonalToken(ctx, t, digest)
}

func (w workspaceWriter) RevokeServiceAccount(ctx context.Context, workspaceID, id string) error {
	return (&Store{db: w.tx.Where("user_id IN (SELECT id FROM users WHERE noninteractive)")}).RevokePersonalToken(ctx, workspaceID, id, id)
}
