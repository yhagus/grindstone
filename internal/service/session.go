package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	v1 "grindstone/api/auth/v1"
	"grindstone/internal/biz"
)

type SessionService struct {
	v1.UnimplementedSessionServiceServer
	Auth *biz.AuthUsecase
}

func sessionViews(sessions []biz.Session, current string) []*v1.SessionView {
	var views []*v1.SessionView
	for _, s := range sessions {
		views = append(views, sessionView(s, current))
	}
	return views
}

func sessionView(s biz.Session, current string) *v1.SessionView {
	view := &v1.SessionView{Id: s.ID, Current: s.ID == current, CreatedAt: timestamppb.New(s.CreatedAt), LastUsedAt: timestamppb.New(s.LastUsedAt), ExpiresAt: timestamppb.New(s.ExpiresAt),
		Provider: s.Provider, ActiveIdentity: string(s.ActiveIdentity)}
	if s.UserAgent != nil {
		view.UserAgent = wrapperspb.String(*s.UserAgent)
	}
	if s.IP != nil {
		view.Ip = wrapperspb.String(*s.IP)
	}
	return view
}

func (s *SessionService) ListMySessions(ctx context.Context, _ *v1.ListMySessionsRequest) (*v1.ListMySessionsResponse, error) {
	current := Current(ctx)
	sessions, err := s.Auth.Sessions(ctx, current.Profile.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ListMySessionsResponse{Items: sessionViews(sessions, current.SessionID)}, nil
}

func (s *SessionService) RevokeMySession(ctx context.Context, in *v1.RevokeMySessionRequest) (*v1.RevokeMySessionResponse, error) {
	if err := s.Auth.Revoke(ctx, Current(ctx).Profile.ID, in.Id); err != nil {
		return nil, err
	}
	return &v1.RevokeMySessionResponse{}, nil
}

func (s *SessionService) RevokeOtherSessions(ctx context.Context, _ *v1.RevokeOtherSessionsRequest) (*v1.RevokeOtherSessionsResponse, error) {
	if err := s.Auth.RevokeOthers(ctx, Current(ctx)); err != nil {
		return nil, err
	}
	return &v1.RevokeOtherSessionsResponse{}, nil
}

func (s *SessionService) ListSessions(ctx context.Context, in *v1.ListSessionsRequest) (*v1.ListSessionsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	sessions, total, err := s.Auth.Repo.AllSessions(ctx, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListSessionsResponse{Page: page, Limit: limit, Total: int32(total)}
	current := Current(ctx).SessionID
	for _, held := range sessions {
		view := sessionView(held.Session, current)
		out.Items = append(out.Items, &v1.UserSessionView{Id: view.Id, UserAgent: view.UserAgent, Ip: view.Ip,
			CreatedAt: view.CreatedAt, LastUsedAt: view.LastUsedAt, ExpiresAt: view.ExpiresAt,
			Current: view.Current, Provider: view.Provider, ActiveIdentity: view.ActiveIdentity,
			User: &v1.UserSessionView_User{Id: held.UserID, Name: held.UserName, Email: held.UserEmail}})
	}
	return out, nil
}

func (s *SessionService) ListUserSessions(ctx context.Context, in *v1.ListUserSessionsRequest) (*v1.ListUserSessionsResponse, error) {
	if _, err := s.Auth.Repo.Profile(ctx, in.Id); err != nil {
		return nil, err
	}
	sessions, err := s.Auth.Sessions(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	return &v1.ListUserSessionsResponse{Items: sessionViews(sessions, "")}, nil
}

func (s *SessionService) RevokeUserSession(ctx context.Context, in *v1.RevokeUserSessionRequest) (*v1.RevokeUserSessionResponse, error) {
	if err := s.Auth.Revoke(ctx, in.Id, in.SessionId); err != nil {
		return nil, err
	}
	return &v1.RevokeUserSessionResponse{}, nil
}
