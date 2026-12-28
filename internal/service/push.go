package service

import (
	"context"
	"encoding/base64"
	"strings"

	v1 "grindstone/api/auth/v1"
	"grindstone/internal/biz"
)

// PushService serves the push subscription of the caller's session.
type PushService struct {
	v1.UnimplementedPushServiceServer
	Subscriptions biz.PushSubscriptionUsecase
}

func (s *PushService) SavePushSubscription(ctx context.Context, in *v1.SavePushSubscriptionRequest) (*v1.SavePushSubscriptionResponse, error) {
	subscription := biz.PushSubscription{Endpoint: in.Endpoint, PublicKey: browserKey(in.Keys.P256Dh), Secret: browserKey(in.Keys.Auth)}
	if err := s.Subscriptions.Subscribe(ctx, Current(ctx).SessionID, subscription); err != nil {
		return nil, err
	}
	return &v1.SavePushSubscriptionResponse{}, nil
}

func (s *PushService) DeletePushSubscription(ctx context.Context, _ *v1.DeletePushSubscriptionRequest) (*v1.DeletePushSubscriptionResponse, error) {
	if err := s.Subscriptions.Repo.DeletePushSubscription(ctx, Current(ctx).SessionID); err != nil {
		return nil, err
	}
	return &v1.DeletePushSubscriptionResponse{}, nil
}

// browserKey reads URL-safe Base64 with or without padding. It returns nothing for other text,
// which biz refuses as a key.
func browserKey(text string) []byte {
	key, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(text, "="))
	if err != nil {
		return nil
	}
	return key
}
