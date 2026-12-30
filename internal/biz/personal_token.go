package biz

import (
	"context"
	"crypto/sha256"
	"slices"
	"time"

	"github.com/google/uuid"
)

// APICredential limits a caller to selected operations in one workspace.
// Actions never replace a role check.
type APICredential struct {
	ID, WorkspaceID, UserID, Name string
	Actions                       []string
	CreatedAt, ExpiresAt          time.Time
	LastUsedAt, RevokedAt         *time.Time
	Activity                      []CredentialActivity
}

type CredentialActivity struct {
	OccurredAt         time.Time
	Operation, Outcome string
}

type PersonalTokenWriter interface {
	workspaceLocker
	InsertPersonalToken(context.Context, APICredential, []byte) error
}

type PersonalTokenRepo interface {
	WithPersonalTokenTransaction(context.Context, func(PersonalTokenWriter) error) error
	UsePersonalToken(context.Context, []byte, bool) (APICredential, error)
	RevokePersonalToken(ctx context.Context, workspaceID, userID, id string) error
	PersonalTokens(ctx context.Context, workspaceID, userID string, offset, limit int) ([]APICredential, int64, error)
}

type PersonalTokenUsecase struct {
	Repo  PersonalTokenRepo
	Audit *Auditor
}

const (
	PersonalTokenPrefix = "gs_pat_"
	PersonalTokenTarget = "personal_token"
)

func (uc PersonalTokenUsecase) Issue(ctx context.Context, token APICredential) (_ APICredential, _ string, err error) {
	event := AuditEvent{Action: "personal_token.issue", TargetType: PersonalTokenTarget, Details: map[string]any{"workspace_id": token.WorkspaceID, "actions": token.Actions}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return APICredential{}, "", err
	}
	token.ID = id.String()
	token.CreatedAt = time.Now().UTC()
	secret, digest := NewOpaqueToken()
	err = uc.Repo.WithPersonalTokenTransaction(ctx, func(w PersonalTokenWriter) error {
		actor := Actor{UserID: token.UserID, Identity: StaffIdentity}
		workspace, err := LockForChange(ctx, w, actor, token.WorkspaceID)
		if err != nil {
			return err
		}
		token.WorkspaceID = workspace.ID
		return w.InsertPersonalToken(ctx, token, digest)
	})
	if err != nil {
		return APICredential{}, "", err
	}
	event.TargetID = token.ID
	return token, PersonalTokenPrefix + secret, nil
}

func (uc PersonalTokenUsecase) Revoke(ctx context.Context, workspaceID, userID, id string) error {
	err := uc.Repo.RevokePersonalToken(ctx, workspaceID, userID, id)
	uc.Audit.Result(ctx, AuditEvent{Action: "personal_token.revoke", TargetType: PersonalTokenTarget, TargetID: id, Details: map[string]any{"workspace_id": workspaceID}}, err)
	return err
}

// Authenticate accepts only a live credential. A successful authentication
// counts as use even if the requested action is subsequently refused.
func (uc PersonalTokenUsecase) Authenticate(ctx context.Context, secret string, serviceAccount bool) (APICredential, error) {
	digest := sha256.Sum256([]byte(secret))
	return uc.Repo.UsePersonalToken(ctx, digest[:], serviceAccount)
}

func (c APICredential) Allows(workspaceID, action string) bool {
	return action != "" && c.WorkspaceID == workspaceID && slices.Contains(c.Actions, action)
}
