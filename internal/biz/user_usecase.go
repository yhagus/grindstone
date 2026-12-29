package biz

import (
	"context"
	"strings"
)

// UserUsecase manages the accounts of other users. Changes that could end
// someone's administration return LastAdministrator when no active
// Administrator would be left. The owner of a workspace can neither be deleted
// nor lose the Staff identity: that returns WorkspaceOwnerProtected until they
// transfer the ownership.
type UserUsecase struct {
	Repo UserRepo
	Auth SessionDenier
	// Verification tells which Administrators can sign in and so are active.
	Verification VerificationRule
	Outbox       *Outbox
	Audit        *Auditor
}

func (uc UserUsecase) Create(ctx context.Context, u User, password string, roles []string) (_ Profile, err error) {
	event := AuditEvent{Action: AuditUserCreate, TargetType: TargetUser, Details: map[string]any{"role_ids": append([]string{}, roles...), "email_verified": u.EmailVerified}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	u, err = newUser(u, password)
	event.TargetID = u.ID
	if err != nil {
		return Profile{}, err
	}
	return uc.Repo.CreateUser(ctx, u, roles)
}

func (uc UserUsecase) Update(ctx context.Context, id string, patch UserPatch, password *string) (_ Profile, err error) {
	event := AuditEvent{Action: AuditUserUpdate, TargetType: TargetUser, TargetID: id, Details: userPatchDetails(patch, password != nil)}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if err := hashPatchPassword(&patch, password); err != nil {
		return Profile{}, err
	}
	p, ids, err := uc.Repo.UpdateUser(ctx, id, patch, uc.Verification)
	if err != nil {
		return Profile{}, err
	}
	return p, denySessions(ctx, uc.Auth, ids)
}

// Delete removes the account with id. The database takes the user out of the work items, which can end
// approvals.
func (uc UserUsecase) Delete(ctx context.Context, actor, id string) (err error) {
	event := AuditEvent{Action: AuditUserDelete, TargetType: TargetUser, TargetID: id}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if strings.EqualFold(actor, id) {
		return CannotDeleteSelf
	}
	ids, err := uc.Repo.DeleteUser(ctx, id, uc.Verification, func(ctx context.Context, w ReferenceKeeper, workspaceID string) error {
		// Nobody of the workspace did it, and its members need not know the administrator.
		return reviewPeople(ctx, w, uc.Outbox, workspaceID, Actor{})
	})
	if err != nil {
		return err
	}
	return denySessions(ctx, uc.Auth, ids)
}

// SetIdentity enables or disables an identity of the user with the given ID
// and adds it when they lack it, auditing the outcome. It keeps the roles
// assigned to the identity. Disabling takes effect on the next request of a
// session that acts under it.
func (uc UserUsecase) SetIdentity(ctx context.Context, id string, kind IdentityType, enabled bool) (_ Profile, err error) {
	event := AuditEvent{Action: AuditUserIdentityUpdate, TargetType: TargetUser, TargetID: id, Details: map[string]any{"identity_type": kind, "enabled": enabled}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.SetIdentity(ctx, id, kind, enabled, uc.Verification)
}
