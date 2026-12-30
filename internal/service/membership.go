package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// MembershipService serves the members of a workspace and the invitations
// into it.
type MembershipService struct {
	v1.UnimplementedMembershipServiceServer
	v1.UnimplementedServiceAccountServiceServer
	Memberships biz.MembershipUsecase
}

func (s *MembershipService) ListMembers(ctx context.Context, in *v1.ListMembersRequest) (*v1.ListMembersResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Memberships.Members(ctx, Current(ctx).Profile.ID, in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListMembersResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, m := range items {
		out.Items = append(out.Items, &v1.MemberView{Id: m.ID, IsOwner: m.IsOwner, JoinedAt: timestamppb.New(m.JoinedAt),
			User: &v1.MemberView_User{Id: m.UserID, Name: m.Name, Email: m.Email}})
	}
	return out, nil
}

func (s *MembershipService) RemoveMember(ctx context.Context, in *v1.RemoveMemberRequest) (*v1.RemoveMemberResponse, error) {
	if err := s.Memberships.Remove(ctx, CurrentActor(ctx), in.WorkspaceId, in.UserId); err != nil {
		return nil, err
	}
	return &v1.RemoveMemberResponse{}, nil
}

func (s *MembershipService) LeaveWorkspace(ctx context.Context, in *v1.LeaveWorkspaceRequest) (*v1.LeaveWorkspaceResponse, error) {
	if err := s.Memberships.Leave(ctx, Current(ctx).Profile.ID, in.WorkspaceId); err != nil {
		return nil, err
	}
	return &v1.LeaveWorkspaceResponse{}, nil
}

func (s *MembershipService) ListWorkspaceInvitations(ctx context.Context, in *v1.ListWorkspaceInvitationsRequest) (*v1.ListWorkspaceInvitationsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Memberships.Invitations(ctx, CurrentActor(ctx), in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkspaceInvitationsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, i := range items {
		out.Items = append(out.Items, workspaceInvitationView(i))
	}
	return out, nil
}

func (s *MembershipService) IssueWorkspaceInvitation(ctx context.Context, in *v1.IssueWorkspaceInvitationRequest) (*v1.WorkspaceInvitationView, error) {
	assign := make([]biz.ScopeRoles, len(in.Assignments))
	for i, a := range in.Assignments {
		assign[i] = biz.ScopeRoles{ScopeID: a.GetScopeId(), RoleIDs: a.GetRoleIds()}
	}
	i, err := s.Memberships.Invite(ctx, CurrentActor(ctx), in.WorkspaceId, in.Email, assign)
	if err != nil {
		return nil, err
	}
	return workspaceInvitationView(i), nil
}

func (s *MembershipService) WithdrawWorkspaceInvitation(ctx context.Context, in *v1.WithdrawWorkspaceInvitationRequest) (*v1.WithdrawWorkspaceInvitationResponse, error) {
	if err := s.Memberships.Withdraw(ctx, CurrentActor(ctx), in.WorkspaceId, in.InvitationId); err != nil {
		return nil, err
	}
	return &v1.WithdrawWorkspaceInvitationResponse{}, nil
}

func (s *MembershipService) ListReceivedInvitations(ctx context.Context, in *v1.ListReceivedInvitationsRequest) (*v1.ListReceivedInvitationsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Memberships.Repo.ReceivedInvitations(ctx, Current(ctx).Profile.ID, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListReceivedInvitationsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, i := range items {
		out.Items = append(out.Items, &v1.ReceivedInvitationView{Id: i.ID, CreatedAt: timestamppb.New(i.CreatedAt), ExpiresAt: timestamppb.New(i.ExpiresAt),
			Workspace: &v1.ReceivedInvitationView_Workspace{Id: i.WorkspaceID, Name: i.WorkspaceName}})
	}
	return out, nil
}

func (s *MembershipService) AcceptWorkspaceInvitation(ctx context.Context, in *v1.AcceptWorkspaceInvitationRequest) (*v1.WorkspaceView, error) {
	w, err := s.Memberships.Accept(ctx, Current(ctx).Profile.ID, in.InvitationId)
	if err != nil {
		return nil, err
	}
	return workspaceView(w), nil
}

// workspaceInvitationView leaves out whom the invitation is bound to, which
// would tell whether the address has an account.
func workspaceInvitationView(i biz.WorkspaceInvitation) *v1.WorkspaceInvitationView {
	out := &v1.WorkspaceInvitationView{Id: i.ID, Email: i.Email, Status: string(i.Status(time.Now())),
		CreatedAt: timestamppb.New(i.CreatedAt), ExpiresAt: timestamppb.New(i.ExpiresAt)}
	for _, a := range i.Assignments {
		view := &v1.WorkspaceInvitationView_Assignment{Scope: &v1.WorkspaceInvitationView_Assignment_Scope{Id: a.Scope.ID, Kind: string(a.Scope.Kind)}}
		for _, r := range a.Roles {
			view.Roles = append(view.Roles, &v1.WorkspaceInvitationView_Assignment_Role{Id: r.ID, Name: r.Name})
		}
		slices.SortFunc(view.Roles, func(a, b *v1.WorkspaceInvitationView_Assignment_Role) int { return strings.Compare(a.Name, b.Name) })
		out.Assignments = append(out.Assignments, view)
	}
	if i.AcceptedAt != nil {
		out.AcceptedAt = timestamppb.New(*i.AcceptedAt)
	}
	if i.RevokedAt != nil {
		out.RevokedAt = timestamppb.New(*i.RevokedAt)
	}
	return out
}

func (s *MembershipService) IssueServiceAccount(ctx context.Context, in *v1.IssueServiceAccountRequest) (*v1.IssueServiceAccountResponse, error) {
	assign := make([]biz.ScopeRoles, len(in.Assignments))
	for i, a := range in.Assignments {
		assign[i] = biz.ScopeRoles{ScopeID: a.GetScopeId(), RoleIDs: a.GetRoleIds()}
	}
	token, secret, err := s.Memberships.IssueServiceAccount(ctx, CurrentActor(ctx), biz.APICredential{WorkspaceID: in.WorkspaceId, Name: in.Name, Actions: in.Actions, ExpiresAt: in.ExpiresAt.AsTime()}, assign)
	if err != nil {
		return nil, err
	}
	return &v1.IssueServiceAccountResponse{Token: personalTokenView(token), Secret: secret}, nil
}
func (s *MembershipService) ListServiceAccounts(ctx context.Context, in *v1.ListServiceAccountsRequest) (*v1.ListServiceAccountsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	tokens, count, err := s.Memberships.ServiceAccounts(ctx, CurrentActor(ctx), in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListServiceAccountsResponse{Total: int32(count), Page: page, Limit: limit}
	for _, token := range tokens {
		out.Items = append(out.Items, personalTokenView(token))
	}
	return out, nil
}
func (s *MembershipService) RevokeServiceAccount(ctx context.Context, in *v1.RevokeServiceAccountRequest) (*v1.RevokeServiceAccountResponse, error) {
	return &v1.RevokeServiceAccountResponse{}, s.Memberships.RevokeServiceAccount(ctx, CurrentActor(ctx), in.WorkspaceId, in.Id)
}
