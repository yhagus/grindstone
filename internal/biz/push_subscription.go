package biz

import (
	"context"
	"crypto/ecdh"
	"errors"
	"net/url"
)

// ErrPushGone tells that a browser ended its subscription.
var ErrPushGone = errors.New("push subscription gone")

// PushSubscription is where and how a browser receives messages. Whoever knows the endpoint can
// send to it, so it stays out of logs and errors.
type PushSubscription struct {
	Endpoint string
	// PublicKey is the point on P-256 of the browser, uncompressed, and Secret its 16 bytes
	// for authentication. Only the browser can read what is encrypted for them.
	PublicKey, Secret []byte
}

// check returns InvalidPushEndpoint unless the endpoint is an https address without credentials,
// and InvalidPushKeys for keys that nothing can be encrypted for. Which hosts messages may go to
// is decided by the sender, once it knows their addresses.
func (s PushSubscription) check() error {
	endpoint, err := url.Parse(s.Endpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" {
		return InvalidPushEndpoint
	}
	if _, err := ecdh.P256().NewPublicKey(s.PublicKey); err != nil || len(s.Secret) != 16 {
		return InvalidPushKeys
	}
	return nil
}

// PushSubscriptionRepo stores the subscription of each session until it ends.
type PushSubscriptionRepo interface {
	generalSettingsReader
	// SavePushSubscription replaces that of the session, and ends any other with the endpoint:
	// it is the same browser, where somebody signed in before. It returns Unauthenticated once
	// the session ended.
	SavePushSubscription(ctx context.Context, sessionID string, s PushSubscription) error
	// DeletePushSubscription ends that of the session, if there is one.
	DeletePushSubscription(ctx context.Context, sessionID string) error
}

// PushSubscriptionUsecase lets the browser of a session receive notifications.
type PushSubscriptionUsecase struct {
	Repo     PushSubscriptionRepo
	Channels NotificationChannels
}

// Subscribe makes the browser of the session receive the notifications for which its user chose
// push, until the session ends. It returns PushUnavailable when the installation does not offer
// that, and InvalidPushEndpoint or InvalidPushKeys.
func (uc PushSubscriptionUsecase) Subscribe(ctx context.Context, sessionID string, s PushSubscription) error {
	channels, err := uc.Channels.allowed(ctx, uc.Repo)
	if err != nil {
		return err
	}
	if !channels.push() {
		return PushUnavailable
	}
	if err := s.check(); err != nil {
		return err
	}
	return uc.Repo.SavePushSubscription(ctx, sessionID, s)
}

// Unsubscribe ends the subscription of the session, if there is one. It works without push as
// well, for a browser that subscribed while the installation offered it.
func (uc PushSubscriptionUsecase) Unsubscribe(ctx context.Context, sessionID string) error {
	return uc.Repo.DeletePushSubscription(ctx, sessionID)
}
