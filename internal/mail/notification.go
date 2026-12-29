package mail

import (
	"context"
	"fmt"

	"grindstone/internal/biz"
	"grindstone/internal/notice"
)

// notificationKind is a kind of mail about notifications: the name of its templates, and its
// subject, which contains names of the workspace.
type notificationKind struct {
	name     string
	subject  func(biz.Language, notificationData) string
	versions map[biz.Language]version
}

var (
	notificationMail = notificationKind{name: "notification", subject: func(_ biz.Language, d notificationData) string {
		return d.Items[0].Label
	}}
	digestMail = notificationKind{name: "notification_digest", subject: func(language biz.Language, d notificationData) string {
		if language == biz.Indonesian {
			return "Ringkasan harian " + d.Workspace
		}
		return "Daily digest of " + d.Workspace
	}}
)

func init() {
	for _, k := range []*notificationKind{&notificationMail, &digestMail} {
		k.versions = map[biz.Language]version{}
		for _, language := range biz.Languages() {
			k.versions[language] = parseVersion(language, k.name, "")
		}
	}
}

// notificationData is what the templates about notifications can use.
type notificationData struct {
	Language                        biz.Language
	Subject, Name, Workspace, Inbox string
	Items                           []notificationItem
	More                            int
}

// notificationItem is a work item or a page with a line about each notification.
type notificationItem struct {
	// Label is the key and title of a work item, and the title of a page.
	Label, Link string
	Lines       []notificationLine
	More        int
}

type notificationLine struct{ Text, Link string }

// SendNotification implements biz.NotificationMailer.
func (s *SMTPSender) SendNotification(ctx context.Context, eventID string, m biz.NotificationMail) error {
	return s.sendNotifications(ctx, eventID, notificationMail, m)
}

// SendDigest implements biz.NotificationMailer.
func (s *SMTPSender) SendDigest(ctx context.Context, eventID string, m biz.NotificationMail) error {
	return s.sendNotifications(ctx, eventID, digestMail, m)
}

func (s *SMTPSender) sendNotifications(ctx context.Context, eventID string, k notificationKind, m biz.NotificationMail) error {
	links := notice.Links{Base: s.WebAppURL, Slug: m.WorkspaceSlug}
	data := notificationData{Language: m.Language, Name: m.Name, Workspace: m.WorkspaceName, Inbox: links.Inbox(), More: m.More}
	for _, i := range m.Items {
		item := notificationItem{Label: i.Item.Key + " " + i.Item.Title, Link: links.Item(i.Item), More: i.More}
		if i.Page.ID != "" {
			item.Label, item.Link = i.Page.Name, links.Page(i.Page.ID)
		}
		for _, n := range i.Notifications {
			text, err := notice.Text(m.Language, n)
			if err != nil {
				return err
			}
			item.Lines = append(item.Lines, notificationLine{text, links.Notification(n)})
		}
		data.Items = append(data.Items, item)
	}
	if len(data.Items) == 0 {
		return fmt.Errorf("%s mail without content: %w", k.name, biz.ErrUndeliverable)
	}
	data.Subject = k.subject(m.Language, data)
	v := k.versions[m.Language]
	v.subject = data.Subject
	return s.send(ctx, eventID, k.name, m.Name, m.Address, v, data)
}
