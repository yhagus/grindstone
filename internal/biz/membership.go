package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Member is a user who takes part in a workspace.
type Member struct {
	// ID identifies the membership, UserID the person.
	ID, UserID, Name, Email string
	IsOwner                 bool
	JoinedAt                time.Time
}

// WorkspaceInvitation lets one Staff user become a member of a workspace. It
// is meant for the account InviteeID or, when that is empty, for whoever
// proves to hold Email.
type WorkspaceInvitation struct {
	ID, WorkspaceID, Email string
	// InviteeID is the account that had the address when it was issued.
	InviteeID string
	// CreatedBy is the member who issued it, empty once deleted.
	CreatedBy             string
	CreatedAt, ExpiresAt  time.Time
	AcceptedAt, RevokedAt *time.Time
	// Assignments are what the invited user receives on acceptance, by scope ID.
	// A closed invitation loses roles that are deleted later.
	Assignments []InvitationAssignment
}

// InvitationAssignment is what an invitation confers at one scope.
type InvitationAssignment struct {
	Scope Scope
	// Roles are at least one, with no more than their IDs and names.
	Roles []WorkspaceRole
}

// assignmentDetails describes assignments for the audit trail.
func assignmentDetails(assignments []ScopeRoles) []map[string]any {
	details := make([]map[string]any, len(assignments))
	for i, a := range assignments {
		details[i] = map[string]any{"scope_id": a.ScopeID, "role_ids": a.RoleIDs}
	}
	return details
}

// Status returns what became of i by now.
func (i WorkspaceInvitation) Status(now time.Time) InvitationStatus {
	return invitationStatus(i.AcceptedAt, i.RevokedAt, i.ExpiresAt, now)
}

// ReceivedInvitation is an open invitation with the workspace it leads to.
type ReceivedInvitation struct {
	ID, WorkspaceID, WorkspaceName string
	CreatedAt, ExpiresAt           time.Time
}

// MembershipRepo stores who takes part in a workspace and who is invited.
type MembershipRepo interface {
	accessReader
	// MemberWorkspace returns the workspace with id to a member and NotFound to
	// anyone else.
	MemberWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// Members returns limit members of the workspace after offset, by name, and
	// how many there are.
	Members(ctx context.Context, workspaceID string, offset, limit int) ([]Member, int64, error)
	// WorkspaceInvitations returns limit invitations into the workspace after
	// offset, the newest first, and how many there are.
	WorkspaceInvitations(ctx context.Context, workspaceID string, offset, limit int) ([]WorkspaceInvitation, int64, error)
	// ReceivedInvitations returns limit open invitations meant for the user
	// after offset, the newest first, and how many there are.
	ReceivedInvitations(ctx context.Context, userID string, offset, limit int) ([]ReceivedInvitation, int64, error)
	WithMembershipTransaction(context.Context, func(MembershipWriter) error) error
}

// MembershipWriter changes members and invitations inside one transaction.
// Lock users first, then the workspace, before anything else: whoever holds the
// workspace is alone in changing its members and invitations.
type MembershipWriter interface {
	accessReader
	// LockStaff reports whether the user with id has an enabled Staff identity.
	// Neither the user nor the identity can go before the transaction ends.
	LockStaff(ctx context.Context, id string) (eligible bool, err error)
	// LockUsers keeps the users with ids from being deleted or getting another
	// email address before the transaction ends. Deleting a user changes their
	// memberships and invitations in an order that PostgreSQL chooses, so ending
	// a membership starts here.
	LockUsers(ctx context.Context, ids ...string) error
	// LockInvitee is LockUsers for both the issuer of an invitation and the user
	// with the address email, whose ID it returns, empty when there is none.
	LockInvitee(ctx context.Context, issuerID, email string) (id string, err error)
	// LockWorkspace returns the workspace with id to a member, locked until the
	// transaction ends. It returns NotFound to anyone else.
	LockWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// LockReceivedInvitation returns the invitation with id, whatever its
	// status, if it is meant for the user, and NotFound otherwise. It locks the
	// workspace of the invitation until the transaction ends.
	LockReceivedInvitation(ctx context.Context, id, userID string) (WorkspaceInvitation, error)

	// IsMember reports whether the user is a member of the workspace.
	IsMember(ctx context.Context, workspaceID, userID string) (bool, error)
	// AddMember makes the user a member under membershipID. A member stays one
	// as before, and added is false.
	AddMember(ctx context.Context, membershipID, workspaceID, userID string) (added bool, err error)
	// AssignRole adds the role to what the member holds at the scope.
	AssignRole(ctx context.Context, workspaceID string, to Assignee, roleID string) error
	// WorkspaceAccess returns every scope, role and assignment of the workspace,
	// as WorkspaceRoleWriter.WorkspaceAccess does.
	WorkspaceAccess(ctx context.Context, workspaceID string) (AccessState, error)
	// RemoveMember ends the membership of the user with every role they hold in
	// the workspace, and revokes the open invitations into it that name them or
	// their address. It returns NotFound when they are not a member.
	RemoveMember(ctx context.Context, workspaceID, userID string) error

	// AddWorkspaceInvitation stores i with its assignments and revokes the open
	// invitations into the same workspace for its address, whose number it returns.
	AddWorkspaceInvitation(ctx context.Context, i WorkspaceInvitation) (replaced int64, err error)
	// RevokeWorkspaceInvitation ends the open invitation with id into the
	// workspace. It returns NotFound when there is none.
	RevokeWorkspaceInvitation(ctx context.Context, workspaceID, id string) error
	// MarkWorkspaceInvitationAccepted records that the user joined through the
	// invitation with id.
	MarkWorkspaceInvitationAccepted(ctx context.Context, id, userID string) error
}

// MembershipUsecase decides who takes part in a workspace. To anyone who is not
// a member, its operations on a workspace return NotFound, and to a member
// without the permission they need Forbidden.
type MembershipUsecase struct {
	Repo MembershipRepo
	// Catalog tells which grants reach a scope.
	Catalog WorkspaceCatalog
	// TTL is how long an invitation can be accepted.
	TTL   time.Duration
	Audit *Auditor
}

// Members lists the members of a workspace to the member with userID.
func (uc MembershipUsecase) Members(ctx context.Context, userID, workspaceID string, offset, limit int) ([]Member, int64, error) {
	if _, err := uc.Repo.MemberWorkspace(ctx, workspaceID, userID); err != nil {
		return nil, 0, err
	}
	return uc.Repo.Members(ctx, workspaceID, offset, limit)
}

// Invitations lists the invitations into a workspace to those with InviteMembers.
func (uc MembershipUsecase) Invitations(ctx context.Context, actor Actor, workspaceID string, offset, limit int) ([]WorkspaceInvitation, int64, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, 0, err
	}
	if err := requirePermission(ctx, uc.Repo, actor, workspace.ID, workspace.ID, InviteMembers); err != nil {
		return nil, 0, err
	}
	return uc.Repo.WorkspaceInvitations(ctx, workspaceID, offset, limit)
}

// Invite issues an invitation for email that confers the roles in assign, which
// names each scope once. It needs InviteMembers and, for each of these scopes,
// AssignWorkspaceRoles. It replaces an open invitation into the workspace for
// the same address. When an account has the address, only that account can
// accept, whatever address it has by then. Invite returns WorkspaceMemberExists
// when a member has the address, NotFound for a scope as WorkspaceRoleUsecase.Assignments does,
// UnknownRole for a role of another workspace and DelegationExceeded when the
// roles together grant anything, in any scope, that the actor does not hold there.
func (uc MembershipUsecase) Invite(ctx context.Context, actor Actor, workspaceID, email string, assign []ScopeRoles) (_ WorkspaceInvitation, err error) {
	assign = canonicalScopes(assign)
	details := map[string]any{}
	if len(assign) > 0 {
		details["assignments"] = assignmentDetails(assign)
	}
	event := AuditEvent{Action: AuditWorkspaceInvitationIssue, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return WorkspaceInvitation{}, err
	}
	now := time.Now().UTC()
	invitation := WorkspaceInvitation{ID: id.String(), WorkspaceID: workspaceID, Email: NormalizeEmail(email), CreatedBy: actor.UserID, CreatedAt: now, ExpiresAt: now.Add(uc.TTL)}
	var replaced int64
	err = uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		var err error
		if invitation.InviteeID, err = w.LockInvitee(ctx, actor.UserID, invitation.Email); err != nil {
			return err
		}
		if _, err := lockWorkspaceFor(ctx, w, actor, workspaceID, InviteMembers); err != nil {
			return err
		}
		if invitation.InviteeID != "" {
			member, err := w.IsMember(ctx, workspaceID, invitation.InviteeID)
			if err != nil {
				return err
			}
			if member {
				return WorkspaceMemberExists
			}
		}
		if invitation.Assignments, err = uc.confer(ctx, w, actor, workspaceID, invitation.ID, assign); err != nil {
			return err
		}
		replaced, err = w.AddWorkspaceInvitation(ctx, invitation)
		return err
	})
	if err != nil {
		return WorkspaceInvitation{}, err
	}
	details["invitation_id"], details["replaced_invitations"] = invitation.ID, replaced
	return invitation, nil
}

// confer returns what the new invitation with invitationID confers if the actor
// may hand out the roles in assign, and fails as Invite describes. Call it with
// the workspace locked.
func (uc MembershipUsecase) confer(ctx context.Context, w MembershipWriter, actor Actor, workspaceID, invitationID string, assign []ScopeRoles) ([]InvitationAssignment, error) {
	if len(assign) == 0 {
		return nil, nil
	}
	state, err := w.WorkspaceAccess(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	// The owner may assign any role in the whole workspace, so the limit applies
	// to what the invitation adds to that.
	exempt, after := state, state
	var assignments []InvitationAssignment
	for _, a := range assign {
		if err := requireAssigner(ctx, w, uc.Catalog, actor, workspaceID, a.ScopeID); err != nil {
			return nil, err
		}
		if err := state.requireRoles(a.RoleIDs); err != nil {
			return nil, err
		}
		to := Assignee{UserID: invitationID, ScopeID: a.ScopeID}
		after = after.withAssignment(to, a.RoleIDs)
		if state.Decide(actor.UserID, a.ScopeID).Recovery {
			exempt = exempt.withAssignment(to, a.RoleIDs)
		}
		assignments = append(assignments, InvitationAssignment{Scope: state.Scopes[a.ScopeID], Roles: after.assigned(invitationID, a.ScopeID)})
	}
	return assignments, requireDelegable(exempt, after, actor.UserID, []string{invitationID})
}

// canonicalScopes returns assign with canonical IDs, in the order of the scopes.
func canonicalScopes(assign []ScopeRoles) []ScopeRoles {
	canonical := make([]ScopeRoles, len(assign))
	for i, a := range assign {
		canonical[i] = ScopeRoles{ScopeID: strings.ToLower(a.ScopeID), RoleIDs: canonicalIDs(a.RoleIDs)}
	}
	slices.SortFunc(canonical, func(a, b ScopeRoles) int { return strings.Compare(a.ScopeID, b.ScopeID) })
	return canonical
}

// Withdraw ends an open invitation. It needs InviteMembers and returns NotFound
// for any other.
func (uc MembershipUsecase) Withdraw(ctx context.Context, actor Actor, workspaceID, invitationID string) (err error) {
	event := AuditEvent{Action: AuditWorkspaceInvitationWithdraw, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"invitation_id": invitationID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, workspaceID, InviteMembers); err != nil {
			return err
		}
		return w.RevokeWorkspaceInvitation(ctx, workspaceID, invitationID)
	})
}

// Accept makes the user with userID a member of the workspace that invited
// them, with exactly the roles of the invitation. Their grants were checked when
// it was issued and at every change of the roles since, so the issuer may have
// lost their own meanwhile. Accept returns NotFound when the invitation is not
// meant for them, WorkspaceInvitationClosed when it is no longer open and
// Forbidden when they lost their Staff identity meanwhile. A member uses the
// invitation up and keeps exactly the roles they have.
func (uc MembershipUsecase) Accept(ctx context.Context, userID, invitationID string) (_ Workspace, err error) {
	event := AuditEvent{Action: AuditWorkspaceInvitationAccept, TargetType: TargetWorkspace, Details: map[string]any{"invitation_id": invitationID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	membershipID, err := uuid.NewV7()
	if err != nil {
		return Workspace{}, err
	}
	var joined Workspace
	var conferred []ScopeRoles
	err = uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		eligible, err := w.LockStaff(ctx, userID)
		if err != nil {
			return err
		}
		if !eligible {
			return Forbidden
		}
		invitation, err := w.LockReceivedInvitation(ctx, invitationID, userID)
		if err != nil {
			return err
		}
		event.TargetID = invitation.WorkspaceID
		if invitation.Status(time.Now()) != InvitationOpen {
			return WorkspaceInvitationClosed
		}
		added, err := w.AddMember(ctx, membershipID.String(), invitation.WorkspaceID, userID)
		if err != nil {
			return err
		}
		if added {
			conferred = invitation.conferred()
		}
		for _, a := range conferred {
			for _, roleID := range a.RoleIDs {
				if err := w.AssignRole(ctx, invitation.WorkspaceID, Assignee{UserID: userID, ScopeID: a.ScopeID}, roleID); err != nil {
					return err
				}
			}
		}
		if err := w.MarkWorkspaceInvitationAccepted(ctx, invitation.ID, userID); err != nil {
			return err
		}
		joined, err = w.LockWorkspace(ctx, invitation.WorkspaceID, userID)
		return err
	})
	if err != nil {
		return Workspace{}, err
	}
	if len(conferred) > 0 {
		event.Details["assignments"] = assignmentDetails(conferred)
	}
	return joined, nil
}

// conferred returns the assignments of i by their IDs.
func (i WorkspaceInvitation) conferred() []ScopeRoles {
	var conferred []ScopeRoles
	for _, a := range i.Assignments {
		at := ScopeRoles{ScopeID: a.Scope.ID}
		for _, r := range a.Roles {
			at.RoleIDs = append(at.RoleIDs, r.ID)
		}
		conferred = append(conferred, at)
	}
	return conferred
}

// Remove ends the membership of the user with memberID, together with their
// roles and the open invitations that would let them back in. It needs
// RemoveMembers and returns WorkspaceOwnerProtected for the owner and NotFound
// for someone who is not a member.
func (uc MembershipUsecase) Remove(ctx context.Context, actor Actor, workspaceID, memberID string) (err error) {
	event := AuditEvent{Action: AuditWorkspaceMemberRemove, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"user_id": memberID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		if err := w.LockUsers(ctx, memberID); err != nil {
			return err
		}
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, RemoveMembers)
		if err != nil {
			return err
		}
		return endMembership(ctx, w, workspace, memberID)
	})
}

// Leave ends the membership of the user with userID as Remove does.
func (uc MembershipUsecase) Leave(ctx context.Context, userID, workspaceID string) (err error) {
	event := AuditEvent{Action: AuditWorkspaceLeave, TargetType: TargetWorkspace, TargetID: workspaceID}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithMembershipTransaction(ctx, func(w MembershipWriter) error {
		if err := w.LockUsers(ctx, userID); err != nil {
			return err
		}
		workspace, err := w.LockWorkspace(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		return endMembership(ctx, w, workspace, userID)
	})
}

// endMembership removes the user with memberID from the workspace, unless they
// own it. Call it with the user and the workspace locked.
func endMembership(ctx context.Context, w MembershipWriter, workspace Workspace, memberID string) error {
	// The ID may come from a client, which can write it in capitals.
	if strings.EqualFold(workspace.OwnerID, memberID) {
		return WorkspaceOwnerProtected
	}
	return w.RemoveMember(ctx, workspace.ID, memberID)
}
