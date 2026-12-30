package service

import (
	"cmp"
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// InboxService serves the notifications of the caller in a workspace.
type InboxService struct {
	v1.UnimplementedInboxServiceServer
	Inbox biz.InboxUsecase
}

func (s *InboxService) ListInboxEntries(ctx context.Context, in *v1.ListInboxEntriesRequest) (*v1.ListInboxEntriesResponse, error) {
	page, err := s.Inbox.Entries(ctx, CurrentActor(ctx), in.WorkspaceId, inboxView(in.GetView()), in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListInboxEntriesResponse{NextCursor: optional(page.Next), AsOf: optionalTime(page.AsOf)}
	for _, e := range page.Items {
		entry := &v1.InboxEntry{GroupKey: e.GroupKey, Count: int32(e.Count), UnreadCount: int32(e.Unread)}
		for _, n := range e.Latest {
			entry.Notifications = append(entry.Notifications, notificationView(n))
		}
		out.Items = append(out.Items, entry)
	}
	return out, nil
}

func (s *InboxService) GetInboxCounts(ctx context.Context, in *v1.GetInboxCountsRequest) (*v1.InboxCounts, error) {
	return inboxCounts(s.Inbox.Counts(ctx, CurrentActor(ctx), in.WorkspaceId))
}

func (s *InboxService) UpdateInbox(ctx context.Context, in *v1.UpdateInboxRequest) (*v1.InboxCounts, error) {
	selected := biz.InboxSelection{IDs: in.NotificationIds, GroupKeys: in.GroupKeys, View: inboxView(in.GetView()), Until: timeOf(in.Until)}
	change := biz.InboxChange{Read: in.IsRead, Archived: in.IsArchived}
	if in.Snooze != nil {
		change.Snooze = &biz.InboxSnooze{Until: timeOf(in.Snooze.Until)}
	}
	return inboxCounts(s.Inbox.Change(ctx, CurrentActor(ctx), in.WorkspaceId, selected, change))
}

func (s *InboxService) MarkInboxRead(ctx context.Context, in *v1.MarkInboxReadRequest) (*v1.InboxCounts, error) {
	selected := biz.InboxSelection{All: true, View: inboxView(in.GetView()), Until: timeOf(in.Until)}
	return inboxCounts(s.Inbox.Change(ctx, CurrentActor(ctx), in.WorkspaceId, selected, biz.InboxChange{Read: new(true)}))
}

func inboxView(name string) biz.InboxView { return cmp.Or(biz.InboxView(name), biz.AllInbox) }

// timeOf returns nil for a moment that the request leaves out.
func timeOf(at *timestamppb.Timestamp) *time.Time {
	if at == nil {
		return nil
	}
	return new(at.AsTime())
}

func optionalTime(at *time.Time) *timestamppb.Timestamp {
	if at == nil {
		return nil
	}
	return timestamppb.New(*at)
}

func inboxCounts(counts map[biz.InboxView]int, err error) (*v1.InboxCounts, error) {
	if err != nil {
		return nil, err
	}
	of := func(v biz.InboxView) int32 { return int32(counts[v]) }
	return &v1.InboxCounts{All: of(biz.AllInbox), Unread: of(biz.UnreadInbox), Mentions: of(biz.MentionsInbox), Replies: of(biz.RepliesInbox),
		AssignedComments: of(biz.AssignedCommentsInbox), AssignedWorkItems: of(biz.AssignedItemsInbox), Reminders: of(biz.RemindersInbox),
		Snoozed: of(biz.SnoozedInbox), Archived: of(biz.ArchivedInbox)}, nil
}

func notificationView(n biz.InboxNotification) *v1.Notification {
	view := &v1.Notification{Id: n.ID, Kind: string(n.Kind), Actor: knownPerson(n.Actor), Automation: automationSource(n.Automation), Excerpt: n.Excerpt(), IsRead: n.IsRead, IsArchived: n.IsArchived, SnoozedUntil: optionalTime(n.SnoozedUntil), CreatedAt: timestamppb.New(n.CreatedAt), DueDate: optional(n.DueDate)}
	if n.Item.ID != "" {
		view.Item = &v1.Notification_Item{Id: n.Item.ID, Key: n.Item.Key, Title: n.Item.Title}
	}
	if n.Page.ID != "" {
		view.Page = &v1.Notification_NotifiedPage{Id: n.Page.ID, Title: n.Page.Name}
	}
	if n.CommentID != "" {
		view.Comment = &v1.Notification_Comment{Id: n.CommentID, ThreadId: n.ThreadID}
	}
	if a := n.Approval; a != nil {
		view.Approval = &v1.Notification_Approval{RequestId: a.RequestID, Submission: int32(a.Submission), State: string(a.State), FromStatus: a.From, ToStatus: a.To, CanDecide: a.Decidable}
		if a.Step != nil {
			view.Approval.Step = new(int32(*a.Step))
		}
	}
	if q := n.Request; q != nil {
		view.IntakeRequest = &v1.Notification_IntakeRequest{Id: q.ID, ProjectId: q.ProjectID, Title: q.Title, StatusKind: string(q.Status.Kind), StatusName: q.Status.Name}
	}
	if n.Reminder != nil {
		view.Reminder = reminderView(*n.Reminder)
	}
	if n.Change != "" {
		view.Change = &v1.Notification_Change{Kind: string(n.Change), StatusBefore: optional(n.StatusBefore), StatusAfter: optional(n.StatusAfter)}
		for _, f := range n.ChangedFields() {
			view.Change.Fields = append(view.Change.Fields, &v1.Notification_Change_ChangedField{Key: f.Key, Name: optional(f.Name)})
		}
	}
	return view
}
