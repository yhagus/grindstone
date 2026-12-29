package biz

import (
	"context"
	"slices"
	"time"
)

// LocalTimeLayout writes a date and time without a time zone.
const LocalTimeLayout = "2006-01-02T15:04"

// ReminderSourceKind says what a reminder is about.
type ReminderSourceKind string

// A new kind also needs an ID in Reminder and ReminderTarget, a check in requireReminderSource, its
// part of showReminders, a column in the table and members in api/workspace/v1/reminder.proto.
const (
	ItemReminder ReminderSourceKind = "work_item"
	PageReminder ReminderSourceKind = "page"
	// CommentReminder is about a comment on a work item or a page.
	CommentReminder ReminderSourceKind = "comment"
)

// Reminder is a prompt that a member set for themselves. Nobody else learns that it exists.
type Reminder struct {
	ID, WorkspaceID, UserID string
	// Note is plain text, and can be empty.
	Note string
	// LocalTime is what the user chose, in LocalTimeLayout, and TimeZone the IANA name of the
	// time zone where it counts.
	LocalTime, TimeZone string
	// DueAt is the moment that the two meant when they were chosen. It stays whatever happens to
	// the preferences of the user.
	DueAt time.Time
	// SourceKind is empty for a reminder that stands alone. Subject and CommentID name the source as
	// long as it exists.
	SourceKind ReminderSourceKind
	Subject
	CommentID string
	CreatedAt time.Time
	// DeliveredAt is nil until the reminder is in the inbox.
	DeliveredAt *time.Time
}

func (r Reminder) position() ReminderPosition { return ReminderPosition{r.DueAt, r.ID} }

// ReminderPosition is where a reminder is among others in the order of their moments.
type ReminderPosition struct {
	At time.Time
	ID string
}

// ShownReminder is a reminder with what its owner may see of the source now.
type ShownReminder struct {
	Reminder
	// Item and Page are empty when the source is out of reach, and otherwise one of them, and Thread and
	// Excerpt unless it is a comment.
	Item              ItemReference
	Page              NamedReference
	ThreadID, Excerpt string
}

// Reachable reports whether the owner may view the source now. Otherwise tell them only of what
// kind it is.
func (r ShownReminder) Reachable() bool { return r.Item.ID != "" || r.Page.ID != "" }

// ReminderComment is what a reminder shows of its comment.
type ReminderComment struct {
	ID, ThreadID string
	// Body is Markdown.
	Body string
}

// reminderReader reads the reminders of one member.
type reminderReader interface {
	itemReferenceReader
	// Reminders returns those with ids that the user has in the workspace, delivered or not.
	Reminders(ctx context.Context, workspaceID, userID string, ids []string) ([]Reminder, error)
	// PendingReminders returns limit reminders of the user that were not delivered yet, after the
	// position unless it is nil, the next one first.
	PendingReminders(ctx context.Context, workspaceID, userID string, after *ReminderPosition, limit int) ([]Reminder, error)
	// ReminderComments returns the comments with ids that are not deleted, whoever may view them.
	ReminderComments(ctx context.Context, workspaceID string, ids []string) ([]ReminderComment, error)
}

// showReminders returns the reminders of the actor with their sources, as far as the actor may
// view these now.
func showReminders(ctx context.Context, r InboxSnapshot, actor Actor, workspaceID string, reminders []Reminder) ([]ShownReminder, error) {
	var itemIDs, pageIDs, commentIDs []string
	for _, m := range reminders {
		if m.ItemID != "" {
			itemIDs = append(itemIDs, m.ItemID)
		}
		if m.PageID != "" {
			pageIDs = append(pageIDs, m.PageID)
		}
		if m.CommentID != "" {
			commentIDs = append(commentIDs, m.CommentID)
		}
	}
	shown := make([]ShownReminder, len(reminders))
	for i, m := range reminders {
		shown[i].Reminder = m
	}
	if len(itemIDs)+len(pageIDs) == 0 {
		return shown, nil
	}
	items, err := r.ItemReferences(ctx, actor, workspaceID, itemIDs)
	if err != nil {
		return nil, err
	}
	pages, err := visiblePages(ctx, r, actor, workspaceID, pageIDs)
	if err != nil {
		return nil, err
	}
	comments, err := r.ReminderComments(ctx, workspaceID, commentIDs)
	if err != nil {
		return nil, err
	}
	// The excerpt of a comment is the one that a notification about it has.
	texts := make([]*InboxNotification, len(shown))
	for i := range shown {
		texts[i] = &InboxNotification{}
		m := &shown[i]
		var item ItemReference
		var page NamedReference
		if at := slices.IndexFunc(items, func(i ItemReference) bool { return i.ID == m.ItemID }); at >= 0 {
			item = items[at]
		} else if at := slices.IndexFunc(pages, func(p Page) bool { return p.ID == m.PageID }); at >= 0 {
			page = NamedReference{ID: pages[at].ID, Name: pages[at].Title}
		} else {
			continue
		}
		if m.SourceKind == CommentReminder {
			said := slices.IndexFunc(comments, func(c ReminderComment) bool { return c.ID == m.CommentID })
			if said < 0 {
				continue
			}
			m.ThreadID = comments[said].ThreadID
			texts[i].Item, texts[i].Page, texts[i].CommentID, texts[i].Text = item, page, m.CommentID, comments[said].Body
		}
		m.Item, m.Page = item, page
	}
	if err := excerptAll(ctx, r, workspaceID, texts); err != nil {
		return nil, err
	}
	for i := range shown {
		shown[i].Excerpt = texts[i].excerpt
	}
	return shown, nil
}

// momentOf returns the moment of a local time in LocalTimeLayout in the time zone. It returns
// UnknownTimeZone, and InvalidReminderTime for a date that the calendar does not have.
// Of a time that comes twice the first one counts.
func momentOf(localTime, timeZone string) (time.Time, error) {
	if err := requireTimeZone(timeZone); err != nil {
		return time.Time{}, err
	}
	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		return time.Time{}, err
	}
	wall, err := time.Parse(LocalTimeLayout, localTime)
	if err != nil {
		return time.Time{}, InvalidReminderTime
	}
	moment, _ := momentsOf(wall, zone)
	if !datable(moment) {
		return time.Time{}, InvalidReminderTime
	}
	return moment, nil
}

// momentsOf returns the first and the last moment at which the clock in zone shows the date and
// time that wall has in UTC. They differ only when a clock change repeats it.
//
// A time that a clock change skips counts as if the clock had not changed: when it goes from
// 02:00 to 03:00, 02:30 becomes 03:30.
func momentsOf(wall time.Time, zone *time.Location) (first, last time.Time) {
	// No two clock changes are within a day of the same time.
	const day = 24 * time.Hour
	_, before := wall.Add(-day).In(zone).Zone()
	_, after := wall.Add(day).In(zone).Zone()
	first = wall.Add(-time.Duration(before) * time.Second)
	last = wall.Add(-time.Duration(after) * time.Second)
	shows := func(moment time.Time) bool {
		return moment.In(zone).Format(time.DateTime) == wall.Format(time.DateTime)
	}
	switch {
	case !shows(last):
		return first, first
	case !shows(first):
		return last, last
	default:
		return first, last
	}
}

// reminderCursor is what a cursor of reminders holds.
type reminderCursor struct {
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

func (c reminderCursor) place() (time.Time, string) { return c.At, c.ID }
