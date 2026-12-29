package store

import (
	"context"
	"fmt"
	"time"
)

// PutDocument creates an empty document unless it exists.
func (s *Store) PutDocument(ctx context.Context, documentID string) error {
	return s.exec(ctx, "INSERT INTO documents (id) VALUES ($1) ON CONFLICT DO NOTHING", documentID)
}

// PutSession creates the session behind a token or changes its user and end.
func (s *Store) PutSession(ctx context.Context, token, userID, userName string, expiresAt time.Time) error {
	return s.exec(ctx, `INSERT INTO sessions (token, user_id, user_name, expires_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (token) DO UPDATE SET user_id = $2, user_name = $3, expires_at = $4`, token, userID, userName, expiresAt)
}

// DeleteSession revokes a session.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	return s.exec(ctx, "DELETE FROM sessions WHERE token = $1", token)
}

// PutAccess gives a user a role on a document.
func (s *Store) PutAccess(ctx context.Context, documentID, userID string, role Role) error {
	return s.exec(ctx, `INSERT INTO access (document_id, user_id, role) VALUES ($1, $2, $3)
		ON CONFLICT (document_id, user_id) DO UPDATE SET role = $3`, documentID, userID, role)
}

// DeleteAccess takes the document away from a user.
func (s *Store) DeleteAccess(ctx context.Context, documentID, userID string) error {
	return s.exec(ctx, "DELETE FROM access WHERE document_id = $1 AND user_id = $2", documentID, userID)
}

// PutDemo creates the document "demo" with the editors Ada and Bo and the reader
// Rae. Their tokens are "ada", "bo" and "rae" and last a day.
func (s *Store) PutDemo(ctx context.Context) error {
	if err := s.PutDocument(ctx, "demo"); err != nil {
		return err
	}
	for _, user := range []struct {
		token, name string
		role        Role
	}{{"ada", "Ada", Editor}, {"bo", "Bo", Editor}, {"rae", "Rae", Reader}} {
		if err := s.PutSession(ctx, user.token, user.name, user.name, time.Now().Add(24*time.Hour)); err != nil {
			return err
		}
		if err := s.PutAccess(ctx, "demo", user.name, user.role); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) exec(ctx context.Context, sql string, args ...any) error {
	if _, err := s.pool.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("change fixture: %w", err)
	}
	return nil
}
