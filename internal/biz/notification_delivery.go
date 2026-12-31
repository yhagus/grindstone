package biz

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Outbox events that carry notifications out of the application. Their payloads name records and
// hold nothing that those contain: the content is read when they leave, as far as the recipient
// may view it then.
const (
	NotificationMailEvent   = "notification.mail"
	NotificationPushEvent   = "notification.push"
	NotificationDigestEvent = "notification.digest"
)

// NotificationEventPayload is the content of a NotificationMailEvent or NotificationPushEvent.
type NotificationEventPayload struct {
	WorkspaceID    string `json:"workspaceId"`
	UserID         string `json:"userId"`
	NotificationID string `json:"notificationId"`
	// SessionID is that of the browser which gets a push message.
	SessionID string `json:"sessionId,omitempty"`
}

// digestEventPayload is the content of a NotificationDigestEvent.
type digestEventPayload struct {
	WorkspaceID string    `json:"workspaceId"`
	UserID      string    `json:"userId"`
	Since       time.Time `json:"since"`
	Until       time.Time `json:"until"`
}

const (
	// digestReach is how many entries of the inbox, and how many notifications of each, are
	// read for a digest.
	digestReach = 200
	// digestItems is how many work items and pages a digest shows, and digestLines how many
	// notifications about each. The mail tells how many more there are.
	digestItems = 50
	digestLines = 5
)

// NotificationMail is one mail about notifications, whose recipient may view all of it.
type NotificationMail struct {
	Name, Address string
	Language      Language
	WorkspaceName string
	WorkspaceSlug string
	Items         []NotifiedItem
	// More is how many work items and pages it leaves out.
	More int
}

// NotifiedItem is a work item or a page with the notifications about it, the newest first. Item or
// Page is empty.
type NotifiedItem struct {
	Item          ItemReference
	Page          NamedReference
	Notifications []InboxNotification
	// More is how many notifications it leaves out.
	More int
}

// NotificationMailer sends mail about notifications. eventID makes repeated mail recognizable.
// The errors are those of an OutboxHandler.
type NotificationMailer interface {
	// SendNotification sends a mail with one notification.
	SendNotification(ctx context.Context, eventID string, m NotificationMail) error
	SendDigest(ctx context.Context, eventID string, m NotificationMail) error
}

// PushMessage is a notification for one browser.
type PushMessage struct {
	Subscription  PushSubscription
	Language      Language
	WorkspaceSlug string
	Notification  InboxNotification
}

// PushSender sends messages to browsers.
type PushSender interface {
	// Push returns ErrPushGone once the browser no longer takes messages. Other errors are
	// those of an OutboxHandler.
	Push(ctx context.Context, m PushMessage) error
}

// DeliverySnapshot reads what may leave the application at one moment.
type DeliverySnapshot interface {
	InboxSnapshot
	notificationSettingsReader
	// Profile returns the user with id, or NotFound.
	Profile(ctx context.Context, id string) (Profile, error)
	// PushSubscription returns that of the session, or NotFound without one or once the
	// session of the user ended.
	PushSubscription(ctx context.Context, sessionID, userID string) (PushSubscription, error)
}

// DeliveryRepo is what NotificationDelivery needs from storage.
type DeliveryRepo interface {
	WithDeliverySnapshot(context.Context, func(DeliverySnapshot) error) error
	// EndPushSubscription removes the subscription of a session unless it has another endpoint
	// by now.
	EndPushSubscription(ctx context.Context, sessionID, endpoint string) error
}

// NotificationDelivery carries notifications to their recipients outside the application. Each
// time it checks anew that they are members with an enabled Staff identity, may view the source,
// want the channel and did not deal with the notification in the inbox.
type NotificationDelivery struct {
	Repo DeliveryRepo
	// Mail and Push are nil for a channel that the installation does not offer.
	Mail NotificationMailer
	Push PushSender
}

// Handlers returns the consumers of the events that carry notifications, by kind.
func (d NotificationDelivery) Handlers() map[string]OutboxHandler {
	// Such an event is left from a time when the installation offered the channel.
	refuse := func(context.Context, OutboxEvent) error { return ErrUndeliverable }
	handlers := map[string]OutboxHandler{NotificationMailEvent: refuse, NotificationDigestEvent: refuse, NotificationPushEvent: refuse}
	if d.Mail != nil {
		handlers[NotificationMailEvent], handlers[NotificationDigestEvent] = d.mail, d.digest
	}
	if d.Push != nil {
		handlers[NotificationPushEvent] = d.push
	}
	return handlers
}

// recipient is who gets something, with what decides about it.
type recipient struct {
	profile   Profile
	workspace Workspace
	settings  NotificationSettings
}

// recipientNow returns the user as a recipient in the workspace, or ErrStale unless they are a
// member with an enabled Staff identity.
func recipientNow(ctx context.Context, r DeliverySnapshot, workspaceID, userID string) (recipient, error) {
	people, err := r.StaffNames(ctx, workspaceID, []string{userID})
	if err != nil {
		return recipient{}, err
	}
	if len(people) == 0 {
		return recipient{}, ErrStale
	}
	var to recipient
	if to.workspace, err = r.MemberWorkspace(ctx, workspaceID, userID); err != nil {
		return recipient{}, err
	}
	if to.profile, err = r.Profile(ctx, userID); err != nil {
		return recipient{}, err
	}
	settings, err := r.NotificationSettings(ctx, workspaceID, []string{userID})
	to.settings = settings[userID]
	return to, err
}

func (to recipient) mail(items ...NotifiedItem) NotificationMail {
	return NotificationMail{Name: to.profile.Name, Address: to.profile.Email, Language: to.settings.language(),
		WorkspaceName: to.workspace.Name, WorkspaceSlug: to.workspace.Slug, Items: items}
}

// immediate returns the notification that the event is about and its recipient. It returns
// ErrStale when it is not to leave any more, and HeldUntil in quiet hours. pace chooses the
// channel.
func immediate(ctx context.Context, r DeliverySnapshot, about NotificationEventPayload, pace func(EventDelivery) DeliveryPace) (recipient, InboxNotification, error) {
	to, err := recipientNow(ctx, r, about.WorkspaceID, about.UserID)
	if err != nil {
		return recipient{}, InboxNotification{}, err
	}
	page := InboxPage{View: UnreadInbox, Limit: 1, Latest: 1, NotificationID: about.NotificationID}
	entries, err := inboxEntries(ctx, r, Actor{UserID: about.UserID, Identity: StaffIdentity}, about.WorkspaceID, page)
	if err != nil {
		return recipient{}, InboxNotification{}, err
	}
	if len(entries) == 0 {
		return recipient{}, InboxNotification{}, ErrStale
	}
	found := entries[0].Latest[0]
	if pace(to.settings.delivery(found.Kind, found.ProjectID)) == NoDelivery {
		return recipient{}, InboxNotification{}, ErrStale
	}
	if until, quiet := to.settings.quietUntil(time.Now()); quiet {
		return recipient{}, InboxNotification{}, HeldUntil{until}
	}
	return to, found, nil
}

func (d NotificationDelivery) mail(ctx context.Context, e OutboxEvent) error {
	return deliver(ctx, d.Repo, e, func(r DeliverySnapshot, about NotificationEventPayload) (NotificationMail, error) {
		to, found, err := immediate(ctx, r, about, func(chosen EventDelivery) DeliveryPace { return chosen.Email })
		return to.mail(NotifiedItem{Item: found.Item, Page: found.Page, Notifications: []InboxNotification{found}}), err
	}, func(m NotificationMail) error { return d.Mail.SendNotification(ctx, e.ID, m) })
}

func (d NotificationDelivery) push(ctx context.Context, e OutboxEvent) error {
	var sessionID string
	return deliver(ctx, d.Repo, e, func(r DeliverySnapshot, about NotificationEventPayload) (PushMessage, error) {
		sessionID = about.SessionID
		to, found, err := immediate(ctx, r, about, func(chosen EventDelivery) DeliveryPace { return chosen.Push })
		if err != nil {
			return PushMessage{}, err
		}
		subscription, err := r.PushSubscription(ctx, about.SessionID, about.UserID)
		return PushMessage{Subscription: subscription, Language: to.settings.language(), WorkspaceSlug: to.workspace.Slug, Notification: found}, err
	}, func(m PushMessage) error {
		err := d.Push.Push(ctx, m)
		if !errors.Is(err, ErrPushGone) {
			return err
		}
		if err := d.Repo.EndPushSubscription(ctx, sessionID, m.Subscription.Endpoint); err != nil {
			return err
		}
		return ErrStale
	})
}

func (d NotificationDelivery) digest(ctx context.Context, e OutboxEvent) error {
	return deliver(ctx, d.Repo, e, func(r DeliverySnapshot, about digestEventPayload) (NotificationMail, error) {
		to, err := recipientNow(ctx, r, about.WorkspaceID, about.UserID)
		if err != nil {
			return NotificationMail{}, err
		}
		// Quiet hours can have begun since the digest was made, or be new.
		if until, quiet := to.settings.quietUntil(time.Now()); quiet {
			return NotificationMail{}, HeldUntil{until}
		}
		page := InboxPage{View: UnreadInbox, Limit: digestReach, Latest: digestReach, Digest: &DigestPeriod{about.Since, about.Until}}
		entries, err := inboxEntries(ctx, r, Actor{UserID: about.UserID, Identity: StaffIdentity}, about.WorkspaceID, page)
		if err != nil {
			return NotificationMail{}, err
		}
		items := to.settings.digested(entries)
		if len(items) == 0 {
			return NotificationMail{}, ErrStale
		}
		m := to.mail(items[:min(len(items), digestItems)]...)
		m.More = len(items) - len(m.Items)
		return m, nil
	}, func(m NotificationMail) error { return d.Mail.SendDigest(ctx, e.ID, m) })
}

// digested returns what the member still wants by mail, by work item and page: those of entries, in
// their order. Each has the notifications of its threads and its own.
func (s NotificationSettings) digested(entries []InboxEntry) []NotifiedItem {
	var items []NotifiedItem
	for _, e := range entries {
		for _, n := range e.Latest {
			if s.delivery(n.Kind, n.ProjectID).Email == NoDelivery {
				continue
			}
			i := slices.IndexFunc(items, func(known NotifiedItem) bool { return known.Item.ID == n.Item.ID && known.Page.ID == n.Page.ID })
			if i < 0 {
				i = len(items)
				items = append(items, NotifiedItem{Item: n.Item, Page: n.Page})
			}
			items[i].Notifications = append(items[i].Notifications, n)
		}
	}
	for i := range items {
		found := items[i].Notifications
		slices.SortStableFunc(found, func(a, b InboxNotification) int { return b.CreatedAt.Compare(a.CreatedAt) })
		items[i].Notifications = found[:min(len(found), digestLines)]
		items[i].More = len(found) - len(items[i].Notifications)
	}
	return items
}

// deliver reads the payload of the event, prepares its content on a snapshot and sends that
// afterwards, so no transaction waits for another server. What is gone is stale.
func deliver[P, M any](ctx context.Context, repo DeliveryRepo, e OutboxEvent, prepare func(DeliverySnapshot, P) (M, error), send func(M) error) error {
	var about P
	if json.Unmarshal(e.Payload, &about) != nil {
		return ErrUndeliverable
	}
	var content M
	err := repo.WithDeliverySnapshot(ctx, func(r DeliverySnapshot) (err error) {
		policy, err := r.GeneralSettings(ctx)
		if err != nil {
			return err
		}
		if e.Kind == NotificationPushEvent && !policy.PushNotifications || e.Kind != NotificationPushEvent && !policy.EmailNotifications {
			return ErrStale
		}
		content, err = prepare(r, about)
		return err
	})
	if errors.Is(err, NotFound) {
		return ErrStale
	}
	if err != nil {
		return err
	}
	return send(content)
}
