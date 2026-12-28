package biz

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"time"
)

// localTimeLayout writes a date and time without a time zone.
const localTimeLayout = "2006-01-02T15:04"

// ReminderSourceKind says what a reminder is about.
type ReminderSourceKind string

// A new kind also needs an ID in Reminder and ReminderTarget, a check in requireReminderSource, its
// part of showReminders, a column in the table and members in api/workspace/v1/reminder.proto.
const (
	ItemReminder    ReminderSourceKind = "work_item"
	CommentReminder ReminderSourceKind = "comment"
)

// Reminder is a prompt that a member set for themselves. Nobody else learns that it exists.
type Reminder struct {
	ID, WorkspaceID, UserID string
	// Note is plain text, and can be empty.
	Note string
	// LocalTime is what the user chose, in localTimeLayout, and TimeZone the IANA name of the
	// time zone where it counts.
	LocalTime, TimeZone string
	// DueAt is the moment that the two meant when they were chosen. It stays whatever happens to
	// the preferences of the user.
	DueAt time.Time
	// SourceKind is empty for a reminder that stands alone. ItemID and CommentID name the source as
	// long as it exists.
	SourceKind        ReminderSourceKind
	ItemID, CommentID string
	CreatedAt         time.Time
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
	// Item is empty when the source is out of reach, and Thread and Excerpt unless it is a
	// comment.
	Item              ItemReference
	ThreadID, Excerpt string
}

// Reachable reports whether the owner may view the source now. Otherwise tell them only of what
// kind it is.
func (r ShownReminder) Reachable() bool { return r.Item.ID != "" }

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
	var itemIDs, commentIDs []string
	for _, m := range reminders {
		if m.ItemID != "" {
			itemIDs = append(itemIDs, m.ItemID)
		}
		if m.CommentID != "" {
			commentIDs = append(commentIDs, m.CommentID)
		}
	}
	shown := make([]ShownReminder, len(reminders))
	for i, m := range reminders {
		shown[i].Reminder = m
	}
	if len(itemIDs) == 0 {
		return shown, nil
	}
	items, err := r.ItemReferences(ctx, actor, workspaceID, itemIDs)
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
		at := slices.IndexFunc(items, func(item ItemReference) bool { return item.ID == m.ItemID })
		if at < 0 {
			continue
		}
		if m.SourceKind == CommentReminder {
			said := slices.IndexFunc(comments, func(c ReminderComment) bool { return c.ID == m.CommentID })
			if said < 0 {
				continue
			}
			m.ThreadID = comments[said].ThreadID
			texts[i].Item, texts[i].Text = items[at], comments[said].Body
		}
		m.Item = items[at]
	}
	if err := excerptAll(ctx, r, workspaceID, texts); err != nil {
		return nil, err
	}
	for i := range shown {
		shown[i].Excerpt = texts[i].excerpt
	}
	return shown, nil
}

// momentOf returns the moment of a local time in localTimeLayout in the time zone. It returns
// UnknownTimeZone, and InvalidReminderTime for a date that the calendar does not have.
//
// A time that a clock change skips counts as if the clock had not changed: when it goes from
// 02:00 to 03:00, 02:30 becomes 03:30. Of a time that comes twice the first one counts.
func momentOf(localTime, timeZone string) (time.Time, error) {
	if err := requireTimeZone(timeZone); err != nil {
		return time.Time{}, err
	}
	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		return time.Time{}, err
	}
	wall, err := time.Parse(localTimeLayout, localTime)
	if err != nil {
		return time.Time{}, InvalidReminderTime
	}
	// No two clock changes are within a day of the same time.
	const day = 24 * time.Hour
	_, before := wall.Add(-day).In(zone).Zone()
	_, after := wall.Add(day).In(zone).Zone()
	moment := wall.Add(-time.Duration(before) * time.Second)
	later := wall.Add(-time.Duration(after) * time.Second)
	if moment.In(zone).Format(localTimeLayout) != localTime && later.In(zone).Format(localTimeLayout) == localTime {
		moment = later
	}
	if !datable(moment) {
		return time.Time{}, InvalidReminderTime
	}
	return moment, nil
}

// reminderCursor is what a cursor of reminders holds, which the client could read and change. It
// gives no access: it is only a place to continue from.
type reminderCursor struct {
	At time.Time `json:"at"`
	ID string    `json:"id"`
}

func (c reminderCursor) String() string {
	// Nothing in it can fail to be JSON.
	document, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(document)
}

// readReminderCursor returns the position in what String wrote, or UnknownCursor.
func readReminderCursor(cursor string) (*ReminderPosition, error) {
	document, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, UnknownCursor
	}
	var c reminderCursor
	if json.Unmarshal(document, &c) != nil || !datable(c.At) {
		return nil, UnknownCursor
	}
	if _, valid := canonicalID(c.ID); !valid {
		return nil, UnknownCursor
	}
	return &ReminderPosition{c.At, c.ID}, nil
}
