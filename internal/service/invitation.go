package service

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "grindstone/api/auth/v1"
	v1 "grindstone/api/invitation/v1"
	"grindstone/internal/biz"
)

// InvitationService serves the invitations of an installation without mail.
type InvitationService struct {
	v1.UnimplementedInvitationServiceServer
	Invitations biz.InvitationUsecase
}

func (s *InvitationService) ListInvitations(ctx context.Context, in *v1.ListInvitationsRequest) (*v1.ListInvitationsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Invitations.Repo.Invitations(ctx, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListInvitationsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, i := range items {
		out.Items = append(out.Items, invitationView(i))
	}
	return out, nil
}

func (s *InvitationService) IssueInvitation(ctx context.Context, in *v1.IssueInvitationRequest) (*v1.IssueInvitationResponse, error) {
	invitation, token, err := s.Invitations.Issue(ctx, Current(ctx).Profile.ID, in.Email)
	if err != nil {
		return nil, err
	}
	return &v1.IssueInvitationResponse{Invitation: invitationView(invitation), Token: token}, nil
}

func (s *InvitationService) RevokeInvitation(ctx context.Context, in *v1.RevokeInvitationRequest) (*v1.RevokeInvitationResponse, error) {
	if err := s.Invitations.Revoke(ctx, in.Id); err != nil {
		return nil, err
	}
	return &v1.RevokeInvitationResponse{}, nil
}

func (s *InvitationService) AcceptInvitation(ctx context.Context, in *v1.AcceptInvitationRequest) (*authv1.UserView, error) {
	p, err := s.Invitations.Accept(ctx, in.Token, in.Name, in.Password)
	if err != nil {
		return nil, err
	}
	return UserView(p), nil
}

func invitationView(i biz.Invitation) *v1.InvitationView {
	out := &v1.InvitationView{Id: i.ID, Email: i.Email, Status: string(i.Status(time.Now())),
		CreatedAt: timestamppb.New(i.CreatedAt), ExpiresAt: timestamppb.New(i.ExpiresAt)}
	if i.AcceptedAt != nil {
		out.AcceptedAt = timestamppb.New(*i.AcceptedAt)
	}
	if i.RevokedAt != nil {
		out.RevokedAt = timestamppb.New(*i.RevokedAt)
	}
	return out
}
