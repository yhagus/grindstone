package biz

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

// NotificationKind says why a notification concerns its recipient.
type NotificationKind string

const (
	AssignedItemNotification    NotificationKind = "assigned_item"
	AssignedCommentNotification NotificationKind = "assigned_comment"
	MentionNotification         NotificationKind = "mention"
	ReplyNotification           NotificationKind = "reply"
	DueNotification             NotificationKind = "due"
	StatusNotification          NotificationKind = "status"
	// SubscribedNotification is any other change of a work item that the recipient follows.
	SubscribedNotification NotificationKind = "subscribed"
	ReminderNotification   NotificationKind = "reminder"
	// AutomationNotification is what a rule wants the recipient to know. The event is not about
	// them otherwise.
	AutomationNotification NotificationKind = "automation"
	// ReviewNotification asks the recipient to decide in a step of an approval request, and
	// ReviewedNotification tells who asked what the reviewers decided.
	ReviewNotification   NotificationKind = "approval_requested"
	ReviewedNotification NotificationKind = "approval_decided"
	// OutdatedNotification tells a reviewer that what they decided, or were asked to, holds no longer.
	OutdatedNotification NotificationKind = "approval_invalidated"
	// IntakeMessageNotification is a message about an intake request, from the other side of its
	// discussion. IntakeDecidedNotification tells the author of a request what the reviewers decided.
	IntakeMessageNotification NotificationKind = "intake_message"
	IntakeDecidedNotification NotificationKind = "intake_decided"
)

// specificKinds has every kind, the most specific one first. An event that concerns somebody
// in several ways becomes the first of these that they did not mute.
var specificKinds = []NotificationKind{ReminderNotification, AutomationNotification, ReviewNotification, ReviewedNotification, OutdatedNotification, AssignedItemNotification, AssignedCommentNotification, MentionNotification, ReplyNotification,
	DueNotification, StatusNotification, SubscribedNotification, IntakeMessageNotification, IntakeDecidedNotification}

// NotificationSource is what a notification is about. It names records and holds nothing that
// they contain.
type NotificationSource struct {
	WorkspaceID string
	// Subject is empty only for a reminder, which knows itself what it is about, and for an intake request.
	Subject
	// CommentID is a comment on the subject in the thread with ThreadID. Both are empty for
	// what is about none.
	CommentID, ThreadID string
	// ReminderID is empty for anything but a reminder.
	ReminderID string
	// ApprovalID is an approval request of the work item and Submission the number of one of its
	// submissions. They are empty for anything else.
	ApprovalID string
	Submission int
	// Step is the position of the step to review, and nil for anything but a ReviewNotification.
	Step *int
	// RequestID is an intake request, and empty for anything else.
	RequestID string
	// ActivityID is an entry in the history of the work item, and Change its kind. An event of
	// the discussion has the kind without the entry.
	ActivityID string
	Change     ActivityKind
	// DueDate is the date as YYYY-MM-DD that a DueNotification is about. The notification
	// shows only while the work item has it.
	DueDate string
	// ActorID is empty for what nobody did. The actor gets no notification.
	ActorID string
	// RunID is the run of a rule that did it, and empty for anything else. Whoever caused the run
	// gets a notification like everybody.
	RunID string
}

// groupKey names the entry of the inbox to which notifications about s belong.
func (s NotificationSource) groupKey() string {
	switch {
	case s.ApprovalID != "":
		return "approval:" + s.ApprovalID
	case s.ThreadID != "":
		return "thread:" + s.ThreadID
	case s.RequestID != "":
		return "request:" + s.RequestID
	case s.ItemID != "":
		return "item:" + s.ItemID
	case s.PageID != "":
		return "page:" + s.PageID
	default:
		return "reminder:" + s.ReminderID
	}
}

// NotificationClaim is a reason to notify somebody.
type NotificationClaim struct {
	UserID string
	Kind   NotificationKind
	// Fields are those of the work item that the notification tells about, as
	// FieldChange.Identity returns them. It concerns only who may view one of them. Without
	// any, everybody who may view the work item may know it.
	Fields []string
	// Change is what the notification says instead of the Change of its source, unless it is
	// empty.
	Change ActivityKind
}

// Notification is what one recipient is told about one event. Source and Fields decide at each
// read whether they may still see it.
type Notification struct {
	ID string
	NotificationClaim
	Source NotificationSource
	// EventKey tells the event from all others of the recipient.
	EventKey string
	GroupKey string
	// Email is what the recipient chose for mail, and Deliveries are the events that carry the
	// notification out of the application. They are recorded together with it.
	Email      DeliveryPace
	Deliveries []OutboxRecord
}

// NotificationReader reads what decides who gets a notification.
type NotificationReader interface {
	workItemReader
	// Page is that of PageAccessReader.
	Page(ctx context.Context, workspaceID, id string) (Page, error)
	intakeRequestReader
	// IntakeReviewers returns the users who took part in the review of the request, its author included.
	IntakeReviewers(ctx context.Context, workspaceID, requestID string) ([]string, error)
	textReferenceReader
	customFieldReader
	notificationSettingsReader
	staffReader
	approvalReader
	// Comment is that of commentReader.
	Comment(ctx context.Context, workspaceID string, on Subject, id string) (Comment, error)
	// Activity returns the entry with id in the history of the work item, or NotFound.
	Activity(ctx context.Context, workspaceID, itemID, id string) (WorkItemActivity, error)
	// Followers returns the users who follow the subject.
	Followers(ctx context.Context, on Subject) ([]string, error)
	// ThreadAuthors returns the users who wrote a comment of the thread that is still there.
	ThreadAuthors(ctx context.Context, threadID string) ([]string, error)
	// PushSessions returns the live sessions of each of the users whose browser takes push
	// messages, by user ID.
	PushSessions(ctx context.Context, userIDs []string) (map[string][]string, error)
}

// NotificationRepo stores notifications.
type NotificationRepo interface {
	WithNotificationSnapshot(context.Context, func(NotificationReader) error) error
	// InsertNotifications stores those that their recipients do not have yet, in one
	// transaction with their Deliveries. It leaves out whoever is no member any more.
	InsertNotifications(ctx context.Context, workspaceID string, notifications []Notification) error
	// FollowMentioned makes the members among the users follow the subject, except those who
	// stopped.
	FollowMentioned(ctx context.Context, workspaceID string, on Subject, userIDs []string) error
}

// Notifier creates notifications. Everything that notifies somebody calls Notify, so one place
// decides who gets what.
type Notifier struct {
	Repo NotificationRepo
	// Outbox records what leaves the application through Channels. A Notifier without channels
	// needs none.
	Outbox   *Outbox
	Channels NotificationChannels
}

// Notify stores one notification about source for each user whom claims name, of the most
// specific kind that they may see and did not mute. eventKey tells the event from any other: a repeated
// call with it adds nothing. The actor of source, those who are no members with an enabled Staff
// identity and those who may not view the source now get nothing. Neither does anybody once
// the source is gone.
func (n Notifier) Notify(ctx context.Context, source NotificationSource, eventKey string, claims []NotificationClaim) error {
	claims = slices.DeleteFunc(slices.Clone(claims), func(c NotificationClaim) bool { return c.UserID == "" || c.UserID == source.ActorID })
	if len(claims) == 0 {
		return nil
	}
	slices.SortStableFunc(claims, func(a, b NotificationClaim) int {
		return cmp.Compare(slices.Index(specificKinds, a.Kind), slices.Index(specificKinds, b.Kind))
	})
	var notifications []Notification
	err := n.Repo.WithNotificationSnapshot(ctx, func(r NotificationReader) error {
		projectID, permits, err := source.permits(ctx, r)
		if err != nil {
			return err
		}
		ids := make([]string, len(claims))
		for i, c := range claims {
			ids[i] = c.UserID
		}
		people, err := r.StaffNames(ctx, source.WorkspaceID, ids)
		if err != nil {
			return err
		}
		settings, err := r.NotificationSettings(ctx, source.WorkspaceID, ids)
		if err != nil {
			return err
		}
		n.Channels, err = n.Channels.allowed(ctx, r)
		if err != nil {
			return err
		}
		sessions := map[string][]string{}
		if n.Channels.push() {
			if sessions, err = r.PushSessions(ctx, ids); err != nil {
				return err
			}
		}
		for _, p := range people {
			i := slices.IndexFunc(claims, func(c NotificationClaim) bool {
				return c.UserID == p.ID && permits(c) && settings[p.ID].delivery(c.Kind, projectID).Inbox
			})
			if i < 0 {
				continue
			}
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			made := Notification{ID: id.String(), NotificationClaim: claims[i], Source: source, EventKey: eventKey, GroupKey: source.groupKey()}
			made.Source.Change = cmp.Or(made.Change, source.Change)
			if err := n.carry(&made, settings[p.ID].delivery(made.Kind, projectID), sessions[p.ID]); err != nil {
				return err
			}
			notifications = append(notifications, made)
		}
		return nil
	})
	if errors.Is(err, NotFound) {
		return nil
	}
	if err != nil || len(notifications) == 0 {
		return err
	}
	return n.Repo.InsertNotifications(ctx, source.WorkspaceID, notifications)
}

// carry adds the events that take made out of the application to its recipient, who chose to.
// Whether they still want that, and may know of it, counts again when each of them leaves.
func (n Notifier) carry(made *Notification, to EventDelivery, sessions []string) error {
	made.Email = NoDelivery
	about := NotificationEventPayload{WorkspaceID: made.Source.WorkspaceID, UserID: made.UserID, NotificationID: made.ID}
	if n.Channels.Email {
		made.Email = to.Email
	}
	if made.Email == ImmediateDelivery {
		if err := n.record(made, NotificationMailEvent, about); err != nil {
			return err
		}
	}
	if to.Push != ImmediateDelivery {
		return nil
	}
	// One event for each browser, so one that is out of reach repeats nothing on the others.
	for _, id := range sessions {
		about.SessionID = id
		if err := n.record(made, NotificationPushEvent, about); err != nil {
			return err
		}
	}
	return nil
}

func (n Notifier) record(made *Notification, kind string, about NotificationEventPayload) error {
	payload, err := json.Marshal(about)
	if err != nil {
		return err
	}
	event, err := n.Outbox.record(OutboxMessage{Kind: kind, Payload: payload})
	if err != nil {
		return err
	}
	made.Deliveries = append(made.Deliveries, event)
	return nil
}

// permits returns what tells whether somebody may see now what a claim is about, and the project
// of the source, which is empty for a reminder. It returns NotFound when the source is gone or
// in the Trash.
func (s NotificationSource) permits(ctx context.Context, r NotificationReader) (projectID string, permits func(NotificationClaim) bool, err error) {
	if s.RequestID != "" {
		return s.permitsRequest(ctx, r)
	}
	if s.Subject == (Subject{}) {
		return "", func(NotificationClaim) bool { return true }, nil
	}
	var i WorkItem
	var p Page
	if s.PageID != "" {
		p, err = r.Page(ctx, s.WorkspaceID, s.PageID)
	} else {
		i, err = r.WorkItem(ctx, s.WorkspaceID, s.ItemID)
	}
	if err != nil {
		return "", nil, err
	}
	if s.DueDate != "" && s.DueDate != i.DueDate {
		return "", nil, NotFound
	}
	if s.CommentID != "" {
		c, err := r.Comment(ctx, s.WorkspaceID, s.Subject, s.CommentID)
		if err != nil {
			return "", nil, err
		}
		if c.deleted() {
			return "", nil, NotFound
		}
	}
	state, err := r.WorkspaceAccess(ctx, s.WorkspaceID)
	if err != nil {
		return "", nil, err
	}
	if s.PageID != "" {
		return p.ProjectID, func(c NotificationClaim) bool { return p.viewableBy(state, c.UserID) }, nil
	}
	defined, err := r.CustomFields(ctx, s.WorkspaceID)
	if err != nil {
		return "", nil, err
	}
	return i.ProjectID, func(c NotificationClaim) bool {
		rights := state.DecideOn(c.UserID, i.resource())
		if !rights.Allows(ViewWorkItem) || len(c.Fields) == 0 {
			return rights.Allows(ViewWorkItem)
		}
		view := rights.activityView(defined)
		return view.AllFields || slices.ContainsFunc(c.Fields, func(f string) bool { return slices.Contains(view.Fields, f) })
	}, nil
}

// permitsRequest is permits for an intake request: its author and those who may review it read it.
func (s NotificationSource) permitsRequest(ctx context.Context, r NotificationReader) (projectID string, permits func(NotificationClaim) bool, err error) {
	q, err := r.IntakeRequest(ctx, s.WorkspaceID, s.RequestID)
	if err != nil {
		return "", nil, err
	}
	state, err := r.WorkspaceAccess(ctx, s.WorkspaceID)
	return q.ProjectID, func(c NotificationClaim) bool {
		return c.UserID == q.SubmittedBy.ID || state.Decide(c.UserID, q.ProjectID).Allows(ViewIntake)
	}, err
}

// InboxView chooses notifications of one recipient.
type InboxView string

const (
	// AllInbox has everything that is neither snoozed nor archived. The views up to
	// RemindersInbox have a part of it.
	AllInbox              InboxView = "all"
	UnreadInbox           InboxView = "unread"
	MentionsInbox         InboxView = "mentions"
	RepliesInbox          InboxView = "replies"
	AssignedCommentsInbox InboxView = "assigned_comments"
	AssignedItemsInbox    InboxView = "assigned_work_items"
	RemindersInbox        InboxView = "reminders"
	SnoozedInbox          InboxView = "snoozed"
	ArchivedInbox         InboxView = "archived"
)

// InboxViews has every view.
var InboxViews = []InboxView{AllInbox, UnreadInbox, MentionsInbox, RepliesInbox, AssignedCommentsInbox, AssignedItemsInbox, RemindersInbox, SnoozedInbox, ArchivedInbox}

// Kind returns the only kind of notifications in v, or nothing when it has all of them.
func (v InboxView) Kind() NotificationKind {
	switch v {
	case MentionsInbox:
		return MentionNotification
	case RepliesInbox:
		return ReplyNotification
	case AssignedCommentsInbox:
		return AssignedCommentNotification
	case AssignedItemsInbox:
		return AssignedItemNotification
	case RemindersInbox:
		return ReminderNotification
	default:
		return ""
	}
}

// InboxNotification is a stored notification as its recipient may see it now.
type InboxNotification struct {
	ID   string
	Kind NotificationKind
	// Actor is empty for what nobody or a rule did, and once the account is deleted.
	Actor NamedReference
	// Automation is empty unless a rule did it.
	Automation AutomationSource
	// ReminderID and Reminder are for a ReminderNotification. The reminder has its source
	// itself, so Item, Page, CommentID and Text are empty then.
	ReminderID string
	Reminder   *ShownReminder
	// Request is the intake request that the notification is about, nil for anything else.
	Request *NotifiedRequest
	// Item or Page is what the notification is about, and the other one is empty. CommentID and ThreadID
	// are empty for what is about no comment.
	Item ItemReference
	Page NamedReference
	// ProjectID is that of the work item or page.
	ProjectID string
	// Approval is nil for what is about no approval request.
	Approval *NotifiedApproval
	// DueDate is the date as YYYY-MM-DD that a DueNotification is about.
	DueDate             string
	CommentID, ThreadID string
	Change              ActivityKind
	// Fields are the identities of the changed fields that the recipient may view, and names
	// those of them that exist, in the same order.
	Fields []string
	names  []ChangedField
	// StatusBefore and StatusAfter are for a StatusNotification.
	StatusBefore, StatusAfter string
	// Text is the Markdown of the comment, or of the description that mentions the recipient. For a mention in
	// the text of a page it is the start of that, which is plain.
	Text    string
	excerpt string
	// SnoozedUntil is the end of being set aside, and nil when it is over.
	SnoozedUntil       *time.Time
	IsRead, IsArchived bool
	CreatedAt          time.Time
}

// NotifiedApproval is a submission of an approval request as it is now.
type NotifiedApproval struct {
	RequestID  string
	Submission int
	// Step is as in NotificationSource.
	Step  *int
	State SubmissionState
	// From and To are the names of the statuses between which the transition leads.
	From, To string
	// Decidable is set while the recipient can decide in the step.
	Decidable bool
}

// NotifiedRequest is an intake request as it is now.
type NotifiedRequest struct {
	IntakeRequestReference
	Status TriageStatus
}

// ChangedField is a field of a work item by its key. Name is empty unless it is a custom one.
type ChangedField struct{ Key, Name string }

// ChangedFields returns the changed fields that the recipient may view and that exist.
func (n InboxNotification) ChangedFields() []ChangedField { return n.names }

// Excerpt returns the start of Text without formatting.
func (n InboxNotification) Excerpt() string { return n.excerpt }

// InboxEntry is the notifications of a view with the same key.
type InboxEntry struct {
	GroupKey      string
	Count, Unread int
	// Latest are the first of them, the newest first.
	Latest []InboxNotification
	// Position is that of the newest one.
	Position InboxPosition
}

// InboxPosition is where a notification is in the inbox: at its creation, or at the end of
// being set aside when that is later.
type InboxPosition struct {
	At time.Time
	ID string
}
