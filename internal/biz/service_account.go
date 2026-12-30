package biz

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	ServiceAccountPrefix = "gs_svc_"
	ServiceAccountTarget = "service_account"
)

// A service account has one credential. Its public ID is also the principal ID
// used by the normal scope assignment and workflow operations.
func (uc MembershipUsecase) IssueServiceAccount(ctx context.Context, actor Actor, token APICredential, assign []ScopeRoles) (_ APICredential, _ string, err error) {
	assign = canonicalScopes(assign)
	event := AuditEvent{Action: "service_account.issue", TargetType: ServiceAccountTarget, Details: map[string]any{"workspace_id": token.WorkspaceID, "actions": token.Actions, "assignments": assignmentDetails(assign)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return APICredential{}, "", err
	}
	token.ID, token.UserID = id.String(), id.String()
	token.CreatedAt = time.Now().UTC()
	secret, digest := NewOpaqueToken()
	err = uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, token.WorkspaceID, InviteMembers); err != nil {
			return err
		}
		if _, err := uc.confer(ctx, w, actor, token.WorkspaceID, token.ID, assign); err != nil {
			return err
		}
		if err := w.InsertServiceAccount(ctx, token, digest); err != nil {
			return err
		}
		for _, scope := range assign {
			for _, roleID := range scope.RoleIDs {
				if err := w.AssignRole(ctx, token.WorkspaceID, RoleHolder{UserID: token.ID, ScopeID: scope.ScopeID}, roleID); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return APICredential{}, "", err
	}
	event.TargetID = token.ID
	return token, ServiceAccountPrefix + secret, nil
}

func (uc MembershipUsecase) ServiceAccounts(ctx context.Context, actor Actor, workspaceID string, offset, limit int) ([]APICredential, int64, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, 0, err
	}
	if err := requirePermission(ctx, uc.Repo, actor, workspace.ID, workspace.ID, InviteMembers); err != nil {
		return nil, 0, err
	}
	return uc.Repo.ServiceAccounts(ctx, workspace.ID, offset, limit)
}

func (uc MembershipUsecase) RevokeServiceAccount(ctx context.Context, actor Actor, workspaceID, id string) error {
	err := uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, workspaceID, InviteMembers); err != nil {
			return err
		}
		return w.RevokeServiceAccount(ctx, workspaceID, id)
	})
	uc.Audit.Result(ctx, AuditEvent{Action: "service_account.revoke", TargetType: ServiceAccountTarget, TargetID: id, Details: map[string]any{"workspace_id": workspaceID}}, err)
	return err
}
