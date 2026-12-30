package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

type PersonalTokenService struct {
	v1.UnimplementedPersonalTokenServiceServer
	Tokens biz.PersonalTokenUsecase
}

func (s *PersonalTokenService) IssuePersonalToken(ctx context.Context, in *v1.IssuePersonalTokenRequest) (*v1.IssuePersonalTokenResponse, error) {
	token, secret, err := s.Tokens.Issue(ctx, biz.APICredential{UserID: Current(ctx).Profile.ID, WorkspaceID: in.WorkspaceId, Name: in.Name, Actions: in.Actions, ExpiresAt: in.ExpiresAt.AsTime()})
	if err != nil {
		return nil, err
	}
	return &v1.IssuePersonalTokenResponse{Token: personalTokenView(token), Secret: secret}, nil
}

func (s *PersonalTokenService) ListPersonalTokens(ctx context.Context, in *v1.ListPersonalTokensRequest) (*v1.ListPersonalTokensResponse, error) {
	userID := Current(ctx).Profile.ID
	if _, err := s.Tokens.Repo.MemberWorkspace(ctx, in.WorkspaceId, userID); err != nil {
		return nil, err
	}
	page, limit := in.GetPage(), in.GetLimit()
	tokens, count, err := s.Tokens.Repo.PersonalTokens(ctx, in.WorkspaceId, userID, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListPersonalTokensResponse{Total: int32(count), Page: page, Limit: limit}
	for _, token := range tokens {
		out.Items = append(out.Items, personalTokenView(token))
	}
	return out, nil
}

func (s *PersonalTokenService) RevokePersonalToken(ctx context.Context, in *v1.RevokePersonalTokenRequest) (*v1.RevokePersonalTokenResponse, error) {
	return &v1.RevokePersonalTokenResponse{}, s.Tokens.Revoke(ctx, in.WorkspaceId, Current(ctx).Profile.ID, in.Id)
}

func personalTokenView(token biz.APICredential) *v1.PersonalTokenView {
	view := &v1.PersonalTokenView{Id: token.ID, Name: token.Name, Actions: token.Actions, CreatedAt: timestamppb.New(token.CreatedAt), ExpiresAt: timestamppb.New(token.ExpiresAt), LastUsedAt: optionalTime(token.LastUsedAt), RevokedAt: optionalTime(token.RevokedAt)}
	for _, a := range token.Activity {
		view.Activity = append(view.Activity, &v1.CredentialActivity{OccurredAt: timestamppb.New(a.OccurredAt), Operation: a.Operation, Outcome: a.Outcome})
	}
	return view
}
