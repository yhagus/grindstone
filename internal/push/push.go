// Package push sends notifications to browsers with Web Push (RFC 8030), encrypted for the browser
// (RFC 8291) and signed with the key of the installation (VAPID, RFC 8292).
package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/SherClockHolmes/webpush-go"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/notice"
)

const (
	// keptFor is how long a push service keeps a message for a browser that is offline.
	keptFor = 24 * time.Hour
	// sendTimeout is below biz.DeliveryTimeout, so the outcome is recorded.
	sendTimeout = 20 * time.Second
	// recordSize is the size to which every message is filled up, so its length tells nothing.
	recordSize = 2048
)

// Sender implements biz.PushSender. It is safe for concurrent use.
type Sender struct {
	client                *http.Client
	publicKey, privateKey string
	subject               string
	webAppURL             string
}

// New returns a Sender for the settings of cfg, which has a key.
func New(cfg *conf.Config) (*Sender, error) {
	key, err := privateKey(cfg)
	if err != nil {
		return nil, err
	}
	allowed := make([]netip.Prefix, len(cfg.PushAllowedNetworks))
	for i, network := range cfg.PushAllowedNetworks {
		if allowed[i], err = netip.ParsePrefix(network); err != nil {
			return nil, fmt.Errorf("invalid PUSH_ALLOWED_NETWORKS: %w", err)
		}
	}
	dialer := &net.Dialer{Timeout: sendTimeout, ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
		return checkAddress(address, allowed)
	}}
	return &Sender{
		client: &http.Client{
			Timeout: sendTimeout,
			// Without a proxy, which would connect to the address in place of the dialer.
			Transport: &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: sendTimeout, IdleConnTimeout: time.Minute, MaxIdleConnsPerHost: 2, ForceAttemptHTTP2: true},
			// Push services answer themselves. A redirect is an answer like any other.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		publicKey:  PublicKey(cfg),
		privateKey: base64.RawURLEncoding.EncodeToString(key.Bytes()),
		// The library puts the scheme of a mail address in front itself.
		subject:   strings.TrimPrefix(cfg.VapidSubject, "mailto:"),
		webAppURL: cfg.WebAppUrl,
	}, nil
}

func privateKey(cfg *conf.Config) (*ecdh.PrivateKey, error) {
	secret, err := hex.DecodeString(cfg.VapidPrivateKey)
	if err != nil {
		return nil, errors.New("invalid VAPID_PRIVATE_KEY")
	}
	key, err := ecdh.P256().NewPrivateKey(secret)
	if err != nil {
		return nil, errors.New("invalid VAPID_PRIVATE_KEY")
	}
	return key, nil
}

// PublicKey returns the key for which browsers subscribe, in URL-safe Base64, and nothing when cfg
// has none.
func PublicKey(cfg *conf.Config) string {
	if cfg.VapidPrivateKey == "" {
		return ""
	}
	key, err := privateKey(cfg)
	if err != nil {
		return "" // conf.Load refuses such a key.
	}
	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
}

// message is what the service worker of the web application gets. It says no more than the inbox
// shows at a glance, because a locked screen can show it.
type message struct {
	// Title is the key of the work item, or the word for a page, whose title would tell what it is about.
	// Body says what happened in Language.
	Title    string       `json:"title"`
	Body     string       `json:"body"`
	Language biz.Language `json:"language"`
	// URL leads to the source.
	URL string `json:"url"`
	// Tag is the ID of the notification. A message with the tag of an earlier one replaces it.
	Tag string `json:"tag"`
}

// Push implements biz.PushSender. Its errors contain neither the endpoint nor the message.
func (s *Sender) Push(ctx context.Context, m biz.PushMessage) error {
	if !strings.HasPrefix(m.Subscription.Endpoint, "https://") {
		return fmt.Errorf("push endpoint without https: %w", biz.ErrUndeliverable)
	}
	n := m.Notification
	text, err := notice.Text(m.Language, n)
	if err != nil {
		return err
	}
	title := n.Item.Key
	if n.Page.ID != "" {
		title = notice.PageWord(m.Language)
	}
	links := notice.Links{Base: s.webAppURL, Slug: m.WorkspaceSlug}
	content, err := json.Marshal(message{Title: title, Body: text, Language: m.Language, URL: links.Notification(n), Tag: n.ID})
	if err != nil {
		return err
	}
	subscription := &webpush.Subscription{Endpoint: m.Subscription.Endpoint, Keys: webpush.Keys{
		P256dh: base64.RawURLEncoding.EncodeToString(m.Subscription.PublicKey), Auth: base64.RawURLEncoding.EncodeToString(m.Subscription.Secret)}}
	res, err := webpush.SendNotificationWithContext(ctx, content, subscription, &webpush.Options{HTTPClient: s.client, RecordSize: recordSize,
		Subscriber: s.subject, VAPIDPublicKey: s.publicKey, VAPIDPrivateKey: s.privateKey, TTL: int(keptFor / time.Second),
		// Of a message that is sent again, the push service keeps only one for an offline browser.
		Topic: strings.ReplaceAll(n.ID, "-", "")})
	if err != nil {
		return sendError(err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return biz.ErrPushGone
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusRequestTimeout || res.StatusCode >= 500:
		return fmt.Errorf("push service answered %d", res.StatusCode)
	default:
		return fmt.Errorf("push service answered %d: %w", res.StatusCode, biz.ErrUndeliverable)
	}
}

// errPrivateAddress refuses a connection before it is made.
var errPrivateAddress = errors.New("push endpoint has a private address")

// sendError returns err without the address of the endpoint, which net/http and net name.
func sendError(err error) error {
	if errors.Is(err, errPrivateAddress) {
		return fmt.Errorf("%w: %w", errPrivateAddress, biz.ErrUndeliverable)
	}
	if errors.Is(err, webpush.ErrMaxPadExceeded) {
		return fmt.Errorf("push message too long: %w", biz.ErrUndeliverable)
	}
	if failed, ok := errors.AsType[*url.Error](err); ok && failed.Timeout() {
		return errors.New("push service timed out")
	}
	return errors.New("push service unreachable")
}

// reserved are addresses that are neither public nor known as private to net/netip.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // this network
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),    // protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarks
	netip.MustParsePrefix("198.51.100.0/24"), // documentation
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved and broadcast
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64, which leads to any IPv4 address
	netip.MustParsePrefix("64:ff9b:1::/48"),  // NAT64 of a site
	netip.MustParsePrefix("2001::/32"),       // Teredo
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("2002::/16"),       // 6to4, which leads to any IPv4 address
	netip.MustParsePrefix("fec0::/10"),       // former site-local
}

// checkAddress refuses the resolved address of a connection unless it is public or in an allowed
// network. It runs right before each connection, so a name that resolves differently
// later gains nothing.
func checkAddress(address string, allowed []netip.Prefix) error {
	to, err := netip.ParseAddrPort(address)
	if err != nil {
		return errPrivateAddress
	}
	ip := to.Addr().Unmap().WithZone("")
	contains := func(network netip.Prefix) bool { return network.Contains(ip) }
	if slices.ContainsFunc(allowed, contains) {
		return nil
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || slices.ContainsFunc(reserved, contains) {
		return errPrivateAddress
	}
	return nil
}
